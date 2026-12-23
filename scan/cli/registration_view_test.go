package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// The view corpus of step 07 (07.5, 07.14): the registered functions of the rule 4 captures,
// with hand-written placements, grouped by definition by the scanner's view
// (analysis.BuildRegistrationView). The Agent reads the same cases and compares its own
// registration context with the rows written here
// (agent/internal/codescan/registration_context_test.go). Written with
// -update-registrations-capture.

const registrationViewFile = "testdata/registrations/view.json"

// viewCase is one capture with edits under shared_code, and the definitions that the view
// gives for it: the members of each one's registration_context row that both readers count
// (07 section 4, "The packet shape"), the use IDs of the records inside it and whether the page
// calls it registered; for each use the smallest definition that holds its sink; and for each
// object its entries and functions as the page counts them. TestRegistrationNumbersOfPage
// (scan/internal/report) holds the page to the same numbers.
type viewCase struct {
	Name        string             `json:"name"`
	Capture     string             `json:"capture"`
	Edits       []registrationEdit `json:"edits,omitempty"`
	Definitions []viewDefinition   `json:"definitions"`
	In          map[string]string  `json:"registered_in"`
	Objects     []viewObject       `json:"objects"`
}

type viewDefinition struct {
	Row       viewRow  `json:"row"`
	Records   []string `json:"records"`
	Registers bool     `json:"registers"`
}

type viewObject struct {
	ID        string `json:"id"`
	Entries   int    `json:"entries"`
	Functions int    `json:"functions"`
}

// viewRow is a row of registration_context.
type viewRow struct {
	ID              string         `json:"id"`
	Name            *string        `json:"name"`
	Path            string         `json:"path"`
	StartLine       int            `json:"start_line"`
	EndLine         int            `json:"end_line"`
	RegistrationIDs []string       `json:"registration_ids"`
	EntriesOwnLines int            `json:"entries_own_lines"`
	EntriesOnObject int            `json:"entries_on_object"`
	Outcomes        map[string]int `json:"outcomes"`
	Kinds           map[string]int `json:"kinds"`
}

type viewCorpus struct {
	Note  string     `json:"note"`
	Cases []viewCase `json:"cases"`
}

// viewOf gives the definitions and the smallest definition of each use of a report.
func viewOf(r *analysis.AnalysisReport) ([]viewDefinition, map[string]string, []viewObject) {
	v := analysis.BuildRegistrationView(r)
	out := []viewDefinition{}
	for _, d := range v.Definitions {
		row := viewRow{ID: d.ID, Name: d.Name, Path: d.Span.File, StartLine: d.Span.StartLine, EndLine: d.Span.EndLine,
			RegistrationIDs: d.RowIDs, EntriesOwnLines: len(d.OwnLines), EntriesOnObject: len(d.OnObject),
			Outcomes: d.Outcomes.OutcomeKeys(), Kinds: d.Kinds}
		registers := slices.ContainsFunc(d.Rows, func(n int) bool {
			g := v.Saved.Registrations[n]
			return g.ObjectID != nil || g.SiteKind == analysis.RegistrationSiteText || g.SiteKind == analysis.RegistrationSiteReader ||
				g.Placement != nil && g.Placement.Source == analysis.PlacementSourceReader
		})
		records := []string{}
		for _, f := range d.Records {
			records = append(records, r.Findings[f].UseID)
		}
		slices.Sort(records)
		out = append(out, viewDefinition{Row: row, Records: records, Registers: registers})
	}
	in := map[string]string{}
	for f, n := range v.In {
		if n >= 0 {
			in[r.Findings[f].UseID] = v.Definitions[n].ID
		}
	}
	return out, in, viewObjects(r, v)
}

// viewObjects counts, for each object, its entries with a handler by name and line, and the
// definitions that a line hands to it and that the line or the object ties to such an entry.
func viewObjects(r *analysis.AnalysisReport, v *analysis.RegistrationView) []viewObject {
	names, function := map[string]string{}, func(string) bool { return false }
	for _, e := range r.Entries {
		if e.Kind != analysis.FunctionEntryKind {
			names[e.ID] = fmt.Sprint(e.Kind, e.Name, e.Location.Span.File, e.Location.Span.StartLine)
		}
	}
	lines := func(ids []string) int {
		seen := map[string]bool{}
		for _, id := range ids {
			if names[id] != "" {
				seen[names[id]] = true
			}
		}
		return len(seen)
	}
	out := []viewObject{}
	for i := range v.Saved.Objects {
		o := &v.Saved.Objects[i]
		row := viewObject{ID: o.ID, Entries: lines(o.EntryIDs)}
		for _, d := range v.Definitions {
			if slices.ContainsFunc(d.Rows, func(n int) bool {
				g := v.Saved.Registrations[n]
				return g.ObjectID != nil && *g.ObjectID == o.ID && lines(g.EntryIDs)+lines(analysis.ObjectTieEntries(g.ObjectTie, o, function)) > 0
			}) {
				row.Functions++
			}
		}
		out = append(out, row)
	}
	slices.SortFunc(out, func(a, b viewObject) int { return strings.Compare(a.ID, b.ID) })
	return out
}

// decodeView reads a capture with edits as the view reads it: the saved fields, without the
// reader's checks, which a report with a hand-written model placement and the cards of
// another rule would not pass.
func decodeView(t *testing.T, raw []byte) *analysis.AnalysisReport {
	t.Helper()
	var r analysis.AnalysisReport
	if err := json.Unmarshal(raw, &r); err != nil {
		t.Fatal(err)
	}
	return &r
}

// shuffleView reorders every list that the view reads.
func shuffleView(r *analysis.AnalysisReport, seed uint64) {
	rng := rand.New(rand.NewPCG(seed, seed+1))
	shuffle := func(n int, swap func(i, j int)) { rng.Shuffle(n, swap) }
	shuffle(len(r.Entries), func(i, j int) { r.Entries[i], r.Entries[j] = r.Entries[j], r.Entries[i] })
	shuffle(len(r.Uses), func(i, j int) { r.Uses[i], r.Uses[j] = r.Uses[j], r.Uses[i] })
	shuffle(len(r.Findings), func(i, j int) { r.Findings[i], r.Findings[j] = r.Findings[j], r.Findings[i] })
	shuffle(len(r.Files), func(i, j int) { r.Files[i], r.Files[j] = r.Files[j], r.Files[i] })
	if s := r.SharedCode; s != nil {
		shuffle(len(s.Registrations), func(i, j int) { s.Registrations[i], s.Registrations[j] = s.Registrations[j], s.Registrations[i] })
		shuffle(len(s.Objects), func(i, j int) { s.Objects[i], s.Objects[j] = s.Objects[j], s.Objects[i] })
		for k := range s.Objects {
			o := &s.Objects[k]
			shuffle(len(o.EntryIDs), func(i, j int) { o.EntryIDs[i], o.EntryIDs[j] = o.EntryIDs[j], o.EntryIDs[i] })
			shuffle(len(o.HandedTo), func(i, j int) { o.HandedTo[i], o.HandedTo[j] = o.HandedTo[j], o.HandedTo[i] })
		}
	}
}

// viewCases are the captures and rows with a placement of each source. A
// placement is a fact of its row and moves no entry between the counts.
func viewCases(t *testing.T) []viewCase {
	t.Helper()
	set := func(value any, path ...any) registrationEdit {
		raw, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		// A path reads as JSON does: an index is a number.
		for i, step := range path {
			if n, ok := step.(int); ok {
				path[i] = float64(n)
			}
		}
		return registrationEdit{Op: "set", Path: path, Value: raw}
	}
	model := func(runs, reach string, group any) map[string]any {
		return map[string]any{"source": "model", "runs": runs, "reach": reach, "group": group, "order": nil}
	}
	folder := map[string]any{"by": "folder", "object_id": nil, "path": ".", "kind": "http"}
	return []viewCase{
		{Name: "JavaScript capture, offline", Capture: "js"},
		{Name: "Python capture, offline", Capture: "py"},
		{Name: "PHP capture, offline", Capture: "php"},
		{Name: "Express capture, the placements of the reader", Capture: "express"},
		{Name: "Next.js capture, a row of the site kind reader", Capture: "next"},
		{Name: "registered functions with a helper, a method and a returned function", Capture: "functions"},
		{Name: "registered functions without a name", Capture: "inline"},
		{Name: "callbacks, and a class handed over beside one of its methods", Capture: "blocks"},
		{Name: "functions handed over, and the results of calls", Capture: "handed"},
		{Name: "a method that is handed over, in an included file", Capture: "pages"},
		{Name: "forms of a route line, and a function around a registered one", Capture: "routes"},
		{Name: "placements of the model", Capture: "js", Edits: []registrationEdit{
			set(model("before_the_handler", "these_entries", nil), "registrations", 1, "placement"),
			set(model("after_the_handler", "group", folder), "registrations", 4, "placement"),
			set(model("called_inside_handlers", "these_entries", nil), "registrations", 5, "placement"),
			set(model("cannot_tell", "cannot_tell", nil), "registrations", 6, "placement")}},
	}
}

// TestRegistrationViewCorpus is 07.5 and 07.14 for the scanner: it writes the corpus of the
// view with -update-registrations-capture, and checks that shuffled input gives the same
// view. The Agent compares its own registration context with the same rows.
func TestRegistrationViewCorpus(t *testing.T) {
	corpus := viewCorpus{Note: "The registered functions of the rule 4 captures under testdata/registrations/capture, with hand-written placements, grouped by definition by the scanner's view (analysis.BuildRegistrationView): for each definition the members of its registration_context row that both readers count, the use IDs inside it and whether the page calls it registered, for each use the smallest definition that holds its sink, and for each object its entries and functions as the page counts them. The Agent's registration context gives the same rows. Written by TestRegistrationViewCorpus with -update-registrations-capture."}
	for _, c := range viewCases(t) {
		raw := applyRegistrationEdits(t, registrationCaptureBytes(t, c.Capture), c.Edits)
		c.Definitions, c.In, c.Objects = viewOf(decodeView(t, raw))
		for seed := range uint64(4) {
			r := decodeView(t, raw)
			shuffleView(r, seed)
			definitions, in, objects := viewOf(r)
			a, _ := json.Marshal([]any{c.Definitions, c.In, c.Objects})
			b, _ := json.Marshal([]any{definitions, in, objects})
			if !bytes.Equal(a, b) {
				t.Fatalf("%s: shuffled input (seed %d) gives another view:\n%s\n%s", c.Name, seed, a, b)
			}
		}
		corpus.Cases = append(corpus.Cases, c)
	}
	encoded, err := json.MarshalIndent(corpus, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	encoded = append(encoded, '\n')
	if *updateRegistrationsCapture {
		if err := os.WriteFile(registrationViewFile, encoded, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if saved, err := os.ReadFile(registrationViewFile); err != nil || !bytes.Equal(saved, encoded) {
		t.Fatalf("%s differs from the view; run go test ./scan/cli -run TestRegistrationViewCorpus -update-registrations-capture", registrationViewFile)
	}
}
