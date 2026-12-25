package parse

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestAssembleListsAFileOnce: readers of several languages can read the same file. A file that
// changed between two reads stays twice, so that the saved report is refused.
func TestAssembleListsAFileOnce(t *testing.T) {
	report := func(files ...string) *analysis.AnalysisReport {
		r := &analysis.AnalysisReport{}
		for _, f := range files {
			r.Files = append(r.Files, analysis.Evidence{SHA256: f[len(f)-1:], Span: analysis.Span{File: f[:len(f)-1]}})
		}
		return r
	}
	out, err := Assemble("", nil, report("a.js1", "page.php1", "changed.html1"), report("a.py1", "page.php1", "both.php1", "changed.html2"), report("page.php1", "both.php1"))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range out.Files {
		got = append(got, f.Span.File+f.SHA256)
	}
	if want := []string{"a.js1", "page.php1", "changed.html1", "a.py1", "both.php1", "changed.html2"}; !slices.Equal(got, want) {
		t.Errorf("%v", got)
	}
}

func TestAssembleRejectsInvalidSingleEntry(t *testing.T) {
	const want = "assemble: a report without JS/TS needs exactly one other entry report"
	for _, tc := range []struct {
		name, entry string
		python, php bool
	}{
		{"neither", "entry", false, false},
		{"both", "entry", true, true},
		{"empty_neither", "", false, false},
		{"empty_python", "", true, false},
		{"empty_php", "", false, true},
		{"empty_both", "", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var py, php *analysis.AnalysisReport
			if tc.python {
				py = singleEntryReport(t, "entry.py", "python-sql:items")
			}
			if tc.php {
				php = singleEntryReport(t, "entry.php", "php-sql:items")
			}
			out, err := Assemble(tc.entry, nil, nil, py, php)
			if out != nil || err == nil || err.Error() != want {
				t.Fatalf("got report %p and error %v, want nil and %q", out, err, want)
			}
			for _, report := range []*analysis.AnalysisReport{py, php} {
				if report != nil && (len(report.Registered.Registrations) != 65 ||
					report.Uses[0].StoredOrigin != nil || report.Uses[1].StoredOrigin == nil) {
					t.Error("rejected report was modified")
				}
			}
		})
	}
}

func TestAssembleSingleEntry(t *testing.T) {
	for _, tc := range []struct {
		name, file, key string
	}{
		{"python", "entry.py", "python-sql:items"},
		{"php", "entry.php", "php-sql:items"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			report := singleEntryReport(t, tc.file, tc.key)
			var py, php *analysis.AnalysisReport
			if tc.name == "python" {
				py = report
			} else {
				php = report
			}
			inputs := analysis.NewInputRecorder(report.Root)
			out, err := Assemble(tc.file, inputs, nil, py, php)
			if err != nil || out != report {
				t.Fatalf("got report %p and error %v, want original report %p and nil", out, err, report)
			}
			if g := out.Registered; len(g.Registrations) != 64 || g.UntiedLeftOut != 1 {
				t.Errorf("registration budget kept %d and omitted %d, want 64 and 1", len(g.Registrations), g.UntiedLeftOut)
			}
			origin := out.Uses[0].StoredOrigin
			if origin == nil || len(origin.Stores) != 1 || origin.Stores[0].Key != tc.key ||
				len(origin.Stores[0].Writes) != 1 || origin.Stores[0].Writes[0].Evidence.Span.File != tc.file {
				t.Errorf("stored write census for %s: %+v", tc.key, origin)
			}
			if got := inputs.Snapshot().Inputs; len(got) != 1 || got[0].Path != tc.file || !slices.Equal(got[0].Roles, []string{"stored_census"}) {
				t.Errorf("census inputs: %+v", got)
			}
			if out.Uses[1].StoredOrigin != nil {
				t.Error("resolved origin retained stale write facts")
			}
		})
	}
}

func singleEntryReport(t *testing.T, file, key string) *analysis.AnalysisReport {
	t.Helper()
	root := t.TempDir()
	src := []byte("INSERT INTO items VALUES (1);")
	if err := os.WriteFile(filepath.Join(root, file), src, 0o600); err != nil {
		t.Fatal(err)
	}
	report := &analysis.AnalysisReport{
		Root:       root,
		Files:      []analysis.Evidence{{Span: analysis.Span{File: file}, SHA256: fmt.Sprintf("%x", sha256.Sum256(src))}},
		Registered: &analysis.RegisteredFunctions{},
		Uses: []analysis.CandidateUse{
			{
				Dependencies: []analysis.Dependency{{StorageKey: key}},
				Completeness: &analysis.Completeness{Blockers: []analysis.Gap{{Kind: "storage_origin_unresolved"}}},
			},
			{StoredOrigin: &analysis.StoredOriginFacts{Stores: []analysis.StoredWriteSet{{Key: key}}}},
		},
	}
	// One untied row beyond the per-file budget.
	for line := 1; line <= 65; line++ {
		report.Registered.Registrations = append(report.Registered.Registrations, analysis.Registration{
			Site:      analysis.Location{Span: analysis.Span{File: file, StartLine: line}},
			ObjectTie: analysis.ObjectTieNone,
		})
	}
	return report
}

func TestAssembleJava(t *testing.T) {
	for mask := 0; mask < 8; mask++ {
		for _, entry := range []string{"", "Main.java"} {
			var reports [3]*analysis.AnalysisReport
			n := 0
			var only *analysis.AnalysisReport
			for i := range reports {
				if mask&(1<<i) != 0 {
					n++
					only = &analysis.AnalysisReport{}
					reports[i] = only
				}
			}
			out, err := Assemble(entry, nil, nil, reports[:]...)
			if entry != "" && n == 1 {
				if out != only || err != nil {
					t.Errorf("mask %d entry %q: got %p %v", mask, entry, out, err)
				}
			} else if out != nil || err != errSingleEntry {
				t.Errorf("mask %d entry %q accepted", mask, entry)
			}
		}
	}
	r := singleEntryReport(t, "entry.py", "python-sql:items")
	src := []byte("class Main { String label = \"INSERT INTO items VALUES (2);\"; }")
	if err := os.WriteFile(filepath.Join(r.Root, "Main.java"), src, 0600); err != nil {
		t.Fatal(err)
	}
	java := &analysis.AnalysisReport{SyntaxOnly: true, Files: []analysis.Evidence{{Kind: "java_source", SHA256: fmt.Sprintf("%x", sha256.Sum256(src)), Span: analysis.Span{File: "Main.java"}}}}
	inputs := analysis.NewInputRecorder(r.Root)
	r.Files = append(r.Files, java.Files...)
	CensusStoredWrites(r, inputs)
	if origin := r.Uses[0].StoredOrigin; origin == nil || len(origin.Stores) != 1 || len(origin.Stores[0].Writes) != 1 {
		t.Fatalf("Java changed write evidence: %+v", origin)
	}
	if got := inputs.Snapshot().Inputs; len(got) != 1 || got[0].Path != "entry.py" {
		t.Fatalf("census inputs %+v", got)
	}
}
