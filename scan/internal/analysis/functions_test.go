package analysis

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

const functionTestDigest = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

// functionTestRow is a row of lib/webhook.ts for a test report.
func functionTestRow(name string, start, end, startLine, endLine int) EnclosingFunction {
	at := Span{File: "lib/webhook.ts", StartLine: startLine, EndLine: endLine, StartByte: start, EndByte: end}
	return EnclosingFunction{ID: FunctionID(at.File, functionTestDigest, start, end), Name: name, Span: at, SHA256: functionTestDigest}
}

// functionTestUse is a use whose operation is the given range of
// lib/webhook.ts.
func functionTestUse(id string, start, end, line int, function string) CandidateUse {
	return CandidateUse{ID: id, FunctionID: function, Sink: Evidence{Kind: "call", SHA256: functionTestDigest,
		Span: Span{File: "lib/webhook.ts", StartLine: line, EndLine: line, StartByte: start, EndByte: end}}}
}

// functionTestReport is notify() of lib/webhook.ts, bytes 340 to 1365 and
// lines 14 to 44, with operations at lines 18 and 40, and a nested callback
// format() at lines 30 to 33 with one operation; one operation is at the
// file's top level.
func functionTestReport() *AnalysisReport {
	notify := functionTestRow("notify", 340, 1365, 14, 44)
	format := functionTestRow("format", 800, 900, 30, 33)
	r := &AnalysisReport{
		Files: []Evidence{{Kind: "file", SHA256: functionTestDigest, Span: Span{File: "lib/webhook.ts"}}},
		Uses: []CandidateUse{
			functionTestUse("u1", 500, 540, 18, notify.ID),
			functionTestUse("u2", 1200, 1240, 40, notify.ID),
			functionTestUse("u3", 1200, 1240, 40, notify.ID),
			functionTestUse("u4", 820, 860, 31, format.ID),
			functionTestUse("u5", 10, 40, 2, ""),
		},
	}
	r.Functions = []EnclosingFunction{notify, format}
	if notify.ID > format.ID {
		r.Functions = []EnclosingFunction{format, notify}
	}
	return r
}

func TestFunctionID(t *testing.T) {
	raw := `["function","lib/a\u003cb.ts","` + functionTestDigest + `",340,1365]`
	sum := sha256.Sum256([]byte(raw))
	if got, want := FunctionID("lib/a<b.ts", functionTestDigest, 340, 1365), "fn:v1:"+hex.EncodeToString(sum[:]); got != want {
		t.Fatalf("FunctionID = %s, want %s", got, want)
	}
	if FunctionID("a.ts", functionTestDigest, 1, 2) == FunctionID("b.ts", functionTestDigest, 1, 2) {
		t.Fatal("the same range in two files has one ID")
	}
	// The worked example of docs/scan/findings-schema.md and the schema.
	if got := FunctionID("R&D/lib/relay.ts", "8bd43def1d0a976cc4063aa6083ce66d8343a6c9ed8368e87d4b9a575393b122", 60, 167); got != "fn:v1:15a5a97f09cb2b2d3b6c446b0d20aec3f0b3cb0d1a1df11500292362a9ee09d6" {
		t.Fatalf("worked example: %s", got)
	}
}

// TestValidateFunctions changes one relation at a time of a valid report.
func TestValidateFunctions(t *testing.T) {
	cases := []struct {
		name   string
		change func(r *AnalysisReport)
		valid  bool
	}{
		{"valid", func(r *AnalysisReport) {}, true},
		{"old report without the table", func(r *AnalysisReport) {
			r.Functions = nil
			for i := range r.Uses {
				r.Uses[i].FunctionID = ""
			}
		}, true},
		{"empty table", func(r *AnalysisReport) {
			r.Functions = []EnclosingFunction{}
			for i := range r.Uses {
				r.Uses[i].FunctionID = ""
			}
		}, true},
		{"file not listed", func(r *AnalysisReport) { r.Files = nil }, true},
		{"reference without table", func(r *AnalysisReport) { r.Functions = nil }, false},
		{"unknown ID", func(r *AnalysisReport) { r.Uses[0].FunctionID = "fn:v1:" + strings.Repeat("f", 64) }, false},
		{"unused row", func(r *AnalysisReport) {
			r.Uses[3].FunctionID, r.Uses[3].Sink.Span = "", Span{File: "lib/webhook.ts", StartLine: 50, EndLine: 50, StartByte: 1400, EndByte: 1410}
		}, false},
		{"repeated row", func(r *AnalysisReport) { r.Functions = append(r.Functions, r.Functions[1]) }, false},
		{"unsorted", func(r *AnalysisReport) { r.Functions[0], r.Functions[1] = r.Functions[1], r.Functions[0] }, false},
		{"moved span", func(r *AnalysisReport) { r.Functions[0].Span.StartByte++ }, false},
		{"wrong digest in ID", func(r *AnalysisReport) { r.Functions[0].SHA256 = strings.Repeat("a", 64) }, false},
		{"bad digest", func(r *AnalysisReport) { r.Functions[0].SHA256 = strings.ToUpper(r.Functions[0].SHA256) }, false},
		{"empty span", func(r *AnalysisReport) {
			f := &r.Functions[0]
			f.Span.EndByte = f.Span.StartByte
			f.ID = FunctionID(f.Span.File, f.SHA256, f.Span.StartByte, f.Span.EndByte)
		}, false},
		{"unsafe path", func(r *AnalysisReport) { r.Functions[0].Span.File = "../webhook.ts" }, false},
		{"empty label", func(r *AnalysisReport) { r.Functions[0].Name = "" }, false},
		{"121 letters", func(r *AnalysisReport) { r.Functions[0].Name = strings.Repeat("a", 121) }, false},
		{"line break", func(r *AnalysisReport) { r.Functions[0].Name = "a\nb" }, false},
		{"other file", func(r *AnalysisReport) {
			r.Uses[4].Sink.Span.File, r.Uses[4].FunctionID = "lib/other.ts", r.Uses[0].FunctionID
			r.Uses[4].Sink.Span.StartByte, r.Uses[4].Sink.Span.EndByte = 500, 540
		}, false},
		{"other revision", func(r *AnalysisReport) {
			for i := range r.Uses {
				r.Uses[i].Sink.SHA256 = strings.Repeat("b", 64)
			}
		}, false},
		{"file listed with another digest", func(r *AnalysisReport) { r.Files[0].SHA256 = strings.Repeat("b", 64) }, false},
		{"sink crossing the boundary", func(r *AnalysisReport) { r.Uses[1].Sink.Span.EndByte, r.Uses[2].Sink.Span.EndByte = 1400, 1400 }, false},
		{"sink line outside", func(r *AnalysisReport) { r.Uses[0].Sink.Span.StartLine = 13 }, false},
		{"operation without range", func(r *AnalysisReport) { r.Uses[0].Sink.Span.EndByte = r.Uses[0].Sink.Span.StartByte }, false},
		{"conflicting holders", func(r *AnalysisReport) { r.Uses[2].FunctionID = "" }, false},
		{"not the smallest", func(r *AnalysisReport) {
			for _, f := range r.Functions {
				if f.Name == "notify" {
					r.Uses[3].FunctionID = f.ID
				}
			}
			r.Uses = append(r.Uses, functionTestUse("u6", 850, 860, 32, r.Uses[3].FunctionID))
			for _, f := range r.Functions {
				if f.Name == "format" {
					r.Uses = append(r.Uses, functionTestUse("u7", 801, 810, 30, f.ID))
				}
			}
		}, false},
		{"overlapping rows", func(r *AnalysisReport) {
			other := functionTestRow("other", 1300, 1500, 42, 50)
			r.Functions = append(r.Functions, other)
			r.Uses = append(r.Uses, functionTestUse("u8", 1400, 1410, 46, other.ID))
			slices.SortFunc(r.Functions, compareFunctions)
		}, false},
		{"nested rows apart", func(r *AnalysisReport) {
			other := functionTestRow("other", 1400, 1500, 46, 50)
			r.Functions = append(r.Functions, other)
			r.Uses = append(r.Uses, functionTestUse("u8", 1410, 1420, 47, other.ID))
			slices.SortFunc(r.Functions, compareFunctions)
		}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := functionTestReport()
			c.change(r)
			err := ValidateFunctions(r)
			if c.valid != (err == nil) {
				t.Fatalf("valid %v: %v", c.valid, err)
			}
			if testing.Verbose() && err != nil {
				t.Log(err)
			}
			if err != nil && strings.Contains(err.Error(), "notify") {
				t.Fatalf("the error repeats source text: %v", err)
			}
		})
	}
}

// TestMergeFunctions joins the tables of two language reports: one row for
// each ID, sorted; a nil table changes nothing; two rows under one ID differ.
func TestMergeFunctions(t *testing.T) {
	a, b := functionTestRow("a", 10, 20, 1, 1), functionTestRow("b", 30, 40, 2, 2)
	var r AnalysisReport
	if err := r.MergeFunctions(nil); err != nil || r.Functions != nil {
		t.Fatalf("nil list: %v %v", r.Functions, err)
	}
	if err := r.MergeFunctions([]EnclosingFunction{}); err != nil || r.Functions == nil || len(r.Functions) != 0 {
		t.Fatalf("empty list: %v %v", r.Functions, err)
	}
	if err := r.MergeFunctions([]EnclosingFunction{b, a}); err != nil {
		t.Fatal(err)
	}
	if err := r.MergeFunctions([]EnclosingFunction{a}); err != nil || len(r.Functions) != 2 || r.Functions[0].ID > r.Functions[1].ID {
		t.Fatalf("merge: %v %v", r.Functions, err)
	}
	renamed := a
	renamed.Name = "c"
	if err := r.MergeFunctions([]EnclosingFunction{renamed}); err == nil {
		t.Fatal("two names for one ID were merged")
	}
}

// TestSelectFunctions keeps the rows that a selected entry's use names, and
// an empty table when none does.
func TestSelectFunctions(t *testing.T) {
	r := functionTestReport()
	for i := range r.Uses {
		r.Uses[i].EntryID = "e1"
	}
	r.Uses[3].EntryID = "e2"
	r.SelectEntries(map[string]bool{"e1": true})
	if len(r.Functions) != 1 || r.Functions[0].Name != "notify" || ValidateFunctions(r) != nil {
		t.Fatalf("selected rows: %+v", r.Functions)
	}
	r.SelectEntries(map[string]bool{})
	if r.Functions == nil || len(r.Functions) != 0 {
		t.Fatalf("an empty selection keeps %v", r.Functions)
	}
	var old AnalysisReport
	old.SelectEntries(map[string]bool{})
	if old.Functions != nil {
		t.Fatal("a report without the table gained one")
	}
}

// TestValidateFunctionsGrowth reads 100,000 references to one row, and 2,000
// and 20,000 rows with one use each: the rules sort the rows of each file
// once and look up each operation, so the work grows with the records. The
// times are logged for the step's cost record, not asserted.
func TestValidateFunctionsGrowth(t *testing.T) {
	one := functionTestRow("notify", 0, 1_000_000, 1, 100_000)
	r := &AnalysisReport{Functions: []EnclosingFunction{one}}
	for i := range 100_000 {
		r.Uses = append(r.Uses, functionTestUse(fmt.Sprint("u", i), i*10+1, i*10+5, i+1, one.ID))
	}
	start := time.Now()
	if err := ValidateFunctions(r); err != nil {
		t.Fatal(err)
	}
	t.Logf("100000 references to one row: %v", time.Since(start))
	for _, n := range []int{2_000, 20_000} {
		r := &AnalysisReport{}
		for i := range n {
			row := functionTestRow(fmt.Sprint("f", i), i*100, i*100+90, i*10+1, i*10+9)
			r.Functions = append(r.Functions, row)
			r.Uses = append(r.Uses, functionTestUse(fmt.Sprint("u", i), i*100+10, i*100+20, i*10+2, row.ID))
		}
		slices.SortFunc(r.Functions, compareFunctions)
		start := time.Now()
		if err := ValidateFunctions(r); err != nil {
			t.Fatal(err)
		}
		t.Logf("%d rows, one use each: %v", n, time.Since(start))
	}
}

// TestUnnamedFunctionLabel: a function without a name has the label that a
// function entry without a name has, its file and its line. A place that
// cannot be saved as a label leaves the words that say it has no name, so
// that the function keeps its row; its range gives the place.
func TestUnnamedFunctionLabel(t *testing.T) {
	at := Span{File: "lib/a.js", StartByte: 1, EndByte: 9, StartLine: 12, EndLine: 14}
	entry := NewFunctionEntry("e", "i", "", Evidence{Span: at}, nil, nil)
	for _, c := range []struct{ file, want string }{
		{"lib/a.js", entry.Name},
		{"lib/a.js", "function (no name) (lib/a.js:12)"},
		{strings.Repeat("a", 96), "function (no name) (" + strings.Repeat("a", 96) + ":12)"},
		{strings.Repeat("a", 97), "function (no name)"},
		{"lib/a\u2028.js", "function (no name)"},
	} {
		at.File = c.file
		got := UnnamedFunctionLabel(at)
		if got != c.want || !ValidFunctionLabel(got) || !UnnamedFunction(got) {
			t.Errorf("%q: label %q, want %q", c.file, got, c.want)
		}
	}
	for _, name := range []string{"notify", "function returned by make", "(no name)"} {
		if UnnamedFunction(name) {
			t.Errorf("%q is read as a function without a name", name)
		}
	}
}
