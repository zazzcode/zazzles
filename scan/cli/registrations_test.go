package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/langjs"
	"github.com/zazzcode/zazzles/scan/internal/langphp"
	"github.com/zazzcode/zazzles/scan/internal/langpy"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// Step 06, registered functions (.zazz/specifications/report-shared-code-middleware/
// 06-middleware.md): the collector of registration rows. The rows are only listed for now
// (ZAZZLES_DEBUG_REGISTRATIONS); no report carries them.

// registrationRunners run one language with the collector.
var registrationRunners = map[string]func(inv parse.Inventory, entry string) (*analysis.AnalysisReport, parse.Registrations, error){
	"js": func(inv parse.Inventory, entry string) (*analysis.AnalysisReport, parse.Registrations, error) {
		return langjs.RunWithRegistrations(inv, entry, nil, parse.Options{})
	},
	"py": func(inv parse.Inventory, entry string) (*analysis.AnalysisReport, parse.Registrations, error) {
		return langpy.RunWithRegistrations(inv, entry, nil)
	},
	"php": func(inv parse.Inventory, entry string) (*analysis.AnalysisReport, parse.Registrations, error) {
		return langphp.RunWithRegistrations(inv, entry, nil)
	},
}

// blindRow is a row as expected-rows.json of a blind fixture writes it, and as the test
// renders a row of the collector.
type blindRow struct {
	Line          string   `json:"line"`
	DefinedAt     string   `json:"defined_at"`
	Object        *string  `json:"object"`
	ObjectBoundAt *string  `json:"object_bound_at"`
	Tie           string   `json:"tie"`
	TiedEntries   []string `json:"tied_entries"`
	// TiedFunctionEntries are the tied function entries, matched by the place of their
	// definition (lead amendment C1).
	TiedFunctionEntries []struct {
		DefinedAt string `json:"defined_at"`
	} `json:"tied_function_entries,omitempty"`
	Limits []string `json:"limits"`
}

// blindObject is an object as expected-rows.json writes it.
type blindObject struct {
	Name          string  `json:"name"`
	Entries       int     `json:"entries"`
	HandedTo      *string `json:"handed_to"`
	PackageValues int     `json:"package_values"`
}

type blindExpected struct {
	Rows    []blindRow    `json:"rows"`
	NoRow   []blindRow    `json:"no_row"`
	Objects []blindObject `json:"objects"`
}

// renderBlindRow renders a row of the collector as a row of expected-rows.json. A line is
// the first line of the call or mark; a definition is its first line.
func renderBlindRow(r *analysis.AnalysisReport, row parse.RegistrationRow) string {
	at := func(s analysis.Span) string { return fmt.Sprintf("%s:%d", s.File, s.StartLine) }
	b := blindRow{Line: at(row.Line), Tie: row.Tie, Limits: slices.Clone(row.Limits), TiedEntries: []string{}}
	if row.Definition != nil {
		b.DefinedAt = at(*row.Definition)
	}
	if row.Object != "" {
		b.Object = &row.Object
		// object_bound_at is compared only for an object that the reader resolves.
		if row.ObjectAt != nil {
			s := at(*row.ObjectAt)
			b.ObjectBoundAt = &s
		}
	}
	for _, e := range row.Tied {
		b.TiedEntries = append(b.TiedEntries, blindEntryLabel(r, e))
	}
	return blindKey(b)
}

// blindEntryLabel names a tied entry as expected-rows.json does: a route by its path, a
// function entry as "function@<file>:<line>" of its definition.
func blindEntryLabel(r *analysis.AnalysisReport, e int) string {
	entry := r.Entries[e]
	if entry.Kind != analysis.FunctionEntryKind {
		return parse.EntryLabel(entry)
	}
	callables := map[string]analysis.Span{}
	for _, c := range r.Callables {
		callables[c.ID] = c.Definition.Span
	}
	for _, b := range r.DispatchBindings {
		if at, ok := callables[b.CallableID]; ok && b.EntryID == entry.ID {
			return fmt.Sprintf("function@%s:%d", at.File, at.StartLine)
		}
	}
	return "function@?"
}

func blindKey(b blindRow) string {
	b.TiedEntries = slices.Clone(b.TiedEntries)
	for _, f := range b.TiedFunctionEntries {
		b.TiedEntries = append(b.TiedEntries, "function@"+f.DefinedAt)
	}
	b.TiedFunctionEntries = nil
	if b.Limits == nil {
		b.Limits = []string{}
	}
	if slices.Contains(b.Limits, parse.LimitObjectUnresolved) {
		b.ObjectBoundAt = nil
	}
	slices.Sort(b.TiedEntries)
	slices.Sort(b.Limits)
	out, _ := json.Marshal(b)
	return string(out)
}

// knownDifferences is testdata/registrations/blind/known-differences.json: the
// differences between the expected rows and the collector, each with its clauses.
type knownDifferences struct {
	Clauses   map[string]string `json:"clauses"`
	Languages map[string]struct {
		Rows []struct {
			Difference string   `json:"difference"`
			Clauses    []string `json:"clauses"`
			Row        blindRow `json:"row"`
		} `json:"rows"`
		Objects []struct {
			Name            string   `json:"name"`
			Entries         int      `json:"entries"`
			ExpectedEntries int      `json:"expected_entries"`
			Clauses         []string `json:"clauses"`
		} `json:"objects"`
	} `json:"languages"`
}

// TestRegistrationsBlindFixtures is 06.1: the three blind fixtures, written before the
// collector from section 0 alone and frozen, give their expected rows and objects. Each
// difference between them and the collector is listed, with the clause that explains it,
// in testdata/registrations/blind/known-differences.json; any other difference fails, and
// so does a listed one that no longer occurs.
func TestRegistrationsBlindFixtures(t *testing.T) {
	blind := filepath.Join("testdata", "registrations", "blind")
	var known knownDifferences
	data, err := os.ReadFile(filepath.Join(blind, "known-differences.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &known); err != nil {
		t.Fatal(err)
	}
	for _, language := range []string{"py", "js", "php"} {
		t.Run(language, func(t *testing.T) {
			dir := filepath.Join(blind, language)
			data, err := os.ReadFile(filepath.Join(dir, "expected-rows.json"))
			if err != nil {
				t.Fatal(err)
			}
			var want blindExpected
			if err := json.Unmarshal(data, &want); err != nil {
				t.Fatal(err)
			}
			r, got, err := registrationRunners[language](valueInventory(t, dir), "")
			if err != nil {
				t.Fatal(err)
			}
			var gotRows, wantRows []string
			for _, row := range got.Rows {
				gotRows = append(gotRows, renderBlindRow(r, row))
			}
			for _, row := range want.Rows {
				wantRows = append(wantRows, blindKey(row))
			}
			var differences []string
			for _, row := range wantRows {
				if !slices.Contains(gotRows, row) {
					differences = append(differences, "missing "+row)
				}
			}
			for _, row := range gotRows {
				if !slices.Contains(wantRows, row) {
					differences = append(differences, "extra "+row)
				}
			}
			gotObjects := map[string]parse.RegistrationObject{}
			for _, o := range got.Objects {
				gotObjects[o.Name] = o
			}
			for _, w := range want.Objects {
				o, ok := gotObjects[w.Name]
				switch {
				case !ok:
					differences = append(differences, "missing object "+w.Name)
				case len(o.Entries) != w.Entries:
					differences = append(differences, fmt.Sprintf("object %s entries %d, expected %d", w.Name, len(o.Entries), w.Entries))
				}
				if ok && ((len(o.HandedTo) > 0) != (w.HandedTo != nil) || o.PackageValues != w.PackageValues) {
					differences = append(differences, fmt.Sprintf("object %s handed_to %d, package_values %d", w.Name, len(o.HandedTo), o.PackageValues))
				}
				delete(gotObjects, w.Name)
			}
			for name := range gotObjects {
				differences = append(differences, "extra object "+name)
			}
			var listed []string
			for _, d := range known.Languages[language].Rows {
				for _, c := range d.Clauses {
					if known.Clauses[c] == "" {
						t.Errorf("%s: clause %s is not written", d.Row.Line, c)
					}
				}
				listed = append(listed, d.Difference+" "+blindKey(d.Row))
			}
			for _, d := range known.Languages[language].Objects {
				listed = append(listed, fmt.Sprintf("object %s entries %d, expected %d", d.Name, d.Entries, d.ExpectedEntries))
			}
			slices.Sort(differences)
			slices.Sort(listed)
			if !slices.Equal(differences, listed) {
				t.Errorf("differences that known-differences.json does not list:\n%s\nlisted that no longer occur:\n%s",
					strings.Join(without(differences, listed), "\n"), strings.Join(without(listed, differences), "\n"))
			}
			for _, w := range want.NoRow {
				for _, row := range got.Rows {
					if at := fmt.Sprintf("%s:%d", row.Line.File, row.Line.StartLine); at == w.Line && !slices.ContainsFunc(listed, func(l string) bool { return strings.Contains(l, `"line":"`+at+`"`) }) {
						t.Errorf("no row expected at %s", w.Line)
					}
				}
			}
		})
	}
}

// without returns the items of a that b does not hold.
func without(a, b []string) []string {
	var out []string
	for _, x := range a {
		if !slices.Contains(b, x) {
			out = append(out, x)
		}
	}
	return out
}

// registrationsOf runs one language with the collector on files written to a new folder.
func registrationsOf(t *testing.T, language string, files map[string]string) (*analysis.AnalysisReport, parse.Registrations) {
	t.Helper()
	dir := t.TempDir()
	for name, text := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r, g, err := registrationRunners[language](valueInventory(t, dir), "")
	if err != nil {
		t.Fatal(err)
	}
	return r, g
}

// renderRegistrationRows writes each row as "<file>:<line> <kind>@<file>:<line> [result]
// <object>|- <tie> [<entries>] [<limits>]".
func renderRegistrationRows(r *analysis.AnalysisReport, g parse.Registrations) []string {
	out := []string{}
	for _, row := range g.Rows {
		s := fmt.Sprintf("%s:%d ", row.Line.File, row.Line.StartLine)
		if row.Definition != nil {
			s += fmt.Sprintf("%s@%s:%d", row.DefinitionKind, row.Definition.File, row.Definition.StartLine)
		} else {
			s += "-"
		}
		if row.ResultHanded {
			s += " result"
		}
		object := "-"
		if row.Object != "" {
			object = row.Object
		}
		var labels []string
		for _, e := range row.Tied {
			labels = append(labels, parse.EntryLabel(r.Entries[e]))
		}
		slices.Sort(labels)
		s += fmt.Sprintf(" %s %s %v", object, row.Tie, labels)
		if len(row.Limits) > 0 {
			s += fmt.Sprintf(" %v", row.Limits)
		}
		out = append(out, s)
	}
	slices.Sort(out)
	return out
}

// TestRegistrationCollectorNamesNothing is 06.8: the collector and the files of the
// collection name no framework, queue or library. The list is the one of
// TestValueUsesNameNothing (328 A.4): the packages that the fixtures of the readers import
// and the frameworks that the readers record.
func TestRegistrationCollectorNamesNothing(t *testing.T) {
	files := []string{"../internal/parse/registrations.go", "../internal/langjs/registrations.go", "../internal/langpy/registrations.go", "../internal/langphp/registrations.go",
		"../internal/parse/value_uses.go", "../internal/langjs/value_uses.go", "../internal/langpy/value_uses.go", "../internal/langphp/value_uses.go"}
	names := packageNamesOfFixtures(t)
	for name := range readerFrameworks(t) {
		names[name] = true
	}
	if len(names) < 20 {
		t.Fatalf("only %d names: the fixtures were not read", len(names))
	}
	word := regexp.MustCompile(`[A-Za-z][A-Za-z0-9_-]*`)
	for _, file := range files {
		for _, text := range textsAndComments(t, file) {
			for _, w := range word.FindAllString(text, -1) {
				if names[strings.ToLower(w)] {
					t.Errorf("%s names %q: %q", file, w, text)
				}
			}
		}
	}
}
