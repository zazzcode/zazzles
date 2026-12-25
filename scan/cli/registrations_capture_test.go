package cli

import (
	"bytes"
	"cmp"
	"flag"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

var updateRegistrationsCapture = flag.Bool("update-registrations-capture", false, "rewrite the rule 4 captures of testdata/registrations/capture and the corpus of their changes")

// registrationCaptures are the rule 4 captures that both readers read: a free scan of each
// blind fixture, whose rows are listed in its expected-rows.json.
var registrationCaptures = []struct{ root, language, file string }{
	{"blind", "js", "testdata/registrations/capture/js/findings.json"},
	{"blind", "py", "testdata/registrations/capture/py/findings.json"},
	{"blind", "php", "testdata/registrations/capture/php/findings.json"},
	// Placements and a row of the
	// site kind reader.
	{"readers", "express", "testdata/registrations/capture/express/findings.json"},
	{"readers", "next", "testdata/registrations/capture/next/findings.json"},
	// One card per function: a registered function with two problems, a helper that it
	// calls, a method, a returned function, and a helper whose two lines two routes reach.
	{"readers", "functions", "testdata/registrations/capture/functions/findings.json"},
	// The same for functions written in the call, which have no name, in JavaScript,
	// TypeScript, Python and PHP.
	{"readers", "inline", "testdata/registrations/capture/inline/findings.json"},
	// The block of a function: a callback belongs to the function around it, in
	// JavaScript, TypeScript, Python and PHP, and a class that is handed over gives its
	// routes to no method.
	{"readers", "blocks", "testdata/registrations/capture/blocks/findings.json"},
	// Who gets the entries of a registration.
	{"readers", "handed", "testdata/registrations/capture/handed/findings.json"},
	// A method in a file that one page includes and that a request can open directly, which is
	// handed over too: its own function entry reaches the operation beside the page's two.
	{"readers", "pages", "testdata/registrations/capture/pages/findings.json"},
	// Two routes with an optional part on one line, in JavaScript and PHP, which are two
	// entries; a line with a handler on each side of a check; and a function that two routes
	// call and no line registers, around one that a line does.
	{"readers", "routes", "testdata/registrations/capture/routes/findings.json"},
}

// scanRegistrationFixture scans one blind fixture, under the absolute folder blind, with
// the families whose operations make its function entries.
func scanRegistrationFixture(t *testing.T, blind, language string) []byte {
	t.Helper()
	old := sharedFixtureRoot
	sharedFixtureRoot = blind
	t.Cleanup(func() { sharedFixtureRoot = old })
	raw, _ := scanSharedCodeFixture(t, language, "sql,xss,command")
	return raw
}

// TestRegistrationCapture pins the rule 4 captures. Each is a report that both readers
// accept, with rows of each tie.
func TestRegistrationCapture(t *testing.T) {
	roots := map[string]string{}
	for _, root := range []string{"blind", "readers"} {
		abs, err := filepath.Abs(filepath.Join("testdata", "registrations", root))
		if err != nil {
			t.Fatal(err)
		}
		roots[root] = abs
	}
	var err error
	paths := map[string]string{}
	for _, c := range registrationCaptures {
		if paths[c.file], err = filepath.Abs(c.file); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range registrationCaptures {
		path := paths[c.file]
		raw := scanRegistrationFixture(t, roots[c.root], c.language)
		saved, err := analysis.ReadSaved(raw)
		if err != nil {
			t.Fatalf("%s: %v", c.file, err)
		}
		if saved.SharedCode == nil || len(saved.SharedCode.Registrations) == 0 || len(saved.SharedCode.Objects) == 0 && c.language != "next" {
			t.Fatalf("%s: no registered function", c.file)
		}
		if *updateRegistrationsCapture {
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, raw, 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if want, err := os.ReadFile(path); err != nil || !bytes.Equal(want, raw) {
			t.Fatalf("%s differs from the scanner's output; run go test ./scan/cli -run 'TestRegistrationCapture|TestSharedCodeRegistrations' -update-registrations-capture", c.file)
		}
	}
}

// functionEntriesOf gives the entries of the object o that are of the kind function.
func functionEntriesOf(r *analysis.AnalysisReport, o analysis.RegistrationObject) []string {
	out := []string{}
	for _, e := range r.Entries {
		if e.Kind == analysis.FunctionEntryKind && slices.Contains(o.EntryIDs, e.ID) {
			out = append(out, e.ID)
		}
	}
	slices.Sort(out)
	return out
}

// savedTies reads the entries of a saved row as a reader of the report does:
// the entries the row states, its entry_ids and the entries of its object that its
// object_tie reaches: all of them, or those that are not of the kind function. A reader
// infers no tie from the roster for a row whose object_tie is none.
func savedTies(r *analysis.AnalysisReport, s *analysis.SharedCodeReport, g analysis.Registration) []string {
	out := slices.Clone(g.EntryIDs)
	if g.ObjectID == nil {
		return out
	}
	function := map[string]bool{}
	for _, e := range r.Entries {
		function[e.ID] = e.Kind == analysis.FunctionEntryKind
	}
	for i := range s.Objects {
		if s.Objects[i].ID == *g.ObjectID {
			out = append(out, analysis.ObjectTieEntries(g.ObjectTie, &s.Objects[i], func(id string) bool { return function[id] })...)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// TestRegistrationSavedTies: on each blind fixture, the entries that a reader reads from a
// saved row are the entries that the collector tied, and a row that the collector left
// untied reads as untied.
func TestRegistrationSavedTies(t *testing.T) {
	for _, language := range []string{"py", "js", "php"} {
		t.Run(language, func(t *testing.T) {
			r, g, err := registrationRunners[language](valueInventory(t, filepath.Join("testdata", "registrations", "blind", language)), "")
			if err != nil {
				t.Fatal(err)
			}
			s := analysis.SharedCode(r)
			if len(s.Registrations) != len(g.Rows) {
				t.Fatalf("%d saved rows, %d collected", len(s.Registrations), len(g.Rows))
			}
			for _, row := range g.Rows {
				at := slices.IndexFunc(s.Registrations, func(x analysis.Registration) bool {
					return x.Site.Span == row.Line && row.Definition != nil && x.Definition.Span == *row.Definition
				})
				if at < 0 {
					t.Fatalf("%s:%d: not saved", row.Line.File, row.Line.StartLine)
				}
				var want []string
				for _, i := range row.Tied {
					want = append(want, r.Entries[i].ID)
				}
				slices.Sort(want)
				got := slices.Sorted(slices.Values(savedTies(r, s, s.Registrations[at])))
				if !slices.Equal(got, want) {
					t.Errorf("%s:%d (%s): a reader reads %d entries, the collector tied %d", row.Line.File, row.Line.StartLine, row.Tie, len(got), len(want))
				}
			}
		})
	}
}

// compareRegistrationSpans orders two spans as a saved list of rule 4 does: file, start
// byte, end byte, start line, end line.
func compareRegistrationSpans(a, b analysis.Span) int {
	return cmp.Or(strings.Compare(a.File, b.File), cmp.Compare(a.StartByte, b.StartByte), cmp.Compare(a.EndByte, b.EndByte),
		cmp.Compare(a.StartLine, b.StartLine), cmp.Compare(a.EndLine, b.EndLine))
}
