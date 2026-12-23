package cli

import (
	"bytes"
	"cmp"
	"encoding/json"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/reportversion"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	reportpkg "github.com/zazzcode/zazzles/scan/internal/report"
)

var updateRegistrationsCapture = flag.Bool("update-registrations-capture", false, "rewrite the rule 4 captures of testdata/registrations/capture and the corpus of their changes")

// registrationCaptures are the rule 4 captures that both readers read: a free scan of each
// blind fixture of step 06, whose rows are listed in its expected-rows.json.
var registrationCaptures = []struct{ root, language, file string }{
	{"blind", "js", "testdata/registrations/capture/js/findings.json"},
	{"blind", "py", "testdata/registrations/capture/py/findings.json"},
	{"blind", "php", "testdata/registrations/capture/php/findings.json"},
	// The fixtures of the readers of the last phase (06.6): placements and a row of the
	// site kind reader.
	{"readers", "express", "testdata/registrations/capture/express/findings.json"},
	{"readers", "next", "testdata/registrations/capture/next/findings.json"},
	// One card per function (07.15): a registered function with two problems, a helper that it
	// calls, a method, a returned function, and a helper whose two lines two routes reach.
	{"readers", "functions", "testdata/registrations/capture/functions/findings.json"},
	// The same for functions written in the call, which have no name, in JavaScript,
	// TypeScript, Python and PHP.
	{"readers", "inline", "testdata/registrations/capture/inline/findings.json"},
	// The block of a function (07.16): a callback belongs to the function around it, in
	// JavaScript, TypeScript, Python and PHP, and a class that is handed over gives its
	// routes to no method (07.15).
	{"readers", "blocks", "testdata/registrations/capture/blocks/findings.json"},
	// Who gets the entries of a registration (07.15): one function for each row of the table
	// in contract 07 section 4.
	{"readers", "handed", "testdata/registrations/capture/handed/findings.json"},
	// Which function a row proves to run (06, "runs"): marks in Python and TypeScript, their
	// order, and functions that return one of their own in a form that proves nothing.
	{"readers", "runs", "testdata/registrations/capture/runs/findings.json"},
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

// registrationMutation is one change of a rule 4 capture that both readers accept (valid) or
// refuse (invalid): testdata/registrations/mutations.json, which the Agent's reader test
// reads too. Each edit sets, deletes or appends at a path under shared_code; rescan marks
// an invalid case that both readers answer with the rescan message.
type registrationMutation struct {
	Name    string             `json:"name"`
	Capture string             `json:"capture"`
	Edits   []registrationEdit `json:"edits,omitempty"`
	Rescan  bool               `json:"rescan,omitempty"`
}

type registrationEdit struct {
	Op    string          `json:"op"`
	Path  []any           `json:"path"`
	Value json.RawMessage `json:"value,omitempty"`
}

type registrationCorpus struct {
	Note    string                 `json:"note"`
	Valid   []registrationMutation `json:"valid"`
	Invalid []registrationMutation `json:"invalid"`
	// IDs are the registration IDs that the scanner's reader derives for the rows of each
	// capture, in row order: the Agent's reader derives them again and compares (review
	// pass 2 of PR 450, P1). No saved byte holds an ID.
	IDs map[string][]string `json:"ids"`
}

const registrationCorpusFile = "testdata/registrations/mutations.json"

// applyRegistrationEdits applies the edits of one case to a report, as the Agent's test
// does on its own.
func applyRegistrationEdits(t *testing.T, raw []byte, edits []registrationEdit) []byte {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	for _, e := range edits {
		var value any
		if len(e.Value) > 0 {
			if err := json.Unmarshal(e.Value, &value); err != nil {
				t.Fatal(err)
			}
		}
		var parent any = doc["shared_code"]
		for _, step := range e.Path[:len(e.Path)-1] {
			switch p := parent.(type) {
			case map[string]any:
				parent = p[step.(string)]
			case []any:
				parent = p[int(step.(float64))]
			}
		}
		last := e.Path[len(e.Path)-1]
		switch p := parent.(type) {
		case map[string]any:
			key := last.(string)
			switch e.Op {
			case "set":
				p[key] = value
			case "delete":
				delete(p, key)
			case "append":
				p[key] = append(p[key].([]any), value)
			}
		case []any:
			p[int(last.(float64))] = value
		}
	}
	out, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func registrationCaptureBytes(t *testing.T, name string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "registrations", "capture", name, "findings.json"))
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// TestSharedCodeRegistrations is 06.5 for the scanner: it writes the corpus from the captures
// with -update-registrations-capture, then reads each case. A valid case is read, an
// invalid one refused, with the rescan message only for a report of another rule.
func TestSharedCodeRegistrations(t *testing.T) {
	corpus := buildRegistrationCorpus(t)
	encoded, err := json.MarshalIndent(corpus, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	encoded = append(encoded, '\n')
	if *updateRegistrationsCapture {
		if err := os.WriteFile(registrationCorpusFile, encoded, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if saved, err := os.ReadFile(registrationCorpusFile); err != nil || !bytes.Equal(saved, encoded) {
		t.Fatalf("%s differs from the cases; run go test ./scan/cli -run 'TestRegistrationCapture|TestSharedCodeRegistrations' -update-registrations-capture", registrationCorpusFile)
	}
	// The cases are read as the Agent reads them, from the file.
	corpus = registrationCorpus{}
	if err := json.Unmarshal(encoded, &corpus); err != nil {
		t.Fatal(err)
	}
	for _, c := range corpus.Valid {
		if _, err := analysis.ReadSaved(applyRegistrationEdits(t, registrationCaptureBytes(t, c.Capture), c.Edits)); err != nil {
			t.Errorf("%s refused: %v", c.Name, err)
		}
	}
	for _, c := range corpus.Invalid {
		_, err := analysis.ReadSaved(applyRegistrationEdits(t, registrationCaptureBytes(t, c.Capture), c.Edits))
		switch {
		case err == nil:
			t.Errorf("%s accepted", c.Name)
		case reportversion.IsRescan(err) != c.Rescan:
			t.Errorf("%s: rescan message %v, want %v: %v", c.Name, !c.Rescan, c.Rescan, err)
		case testing.Verbose():
			t.Logf("%s: %v", c.Name, err)
		}
	}
}

// buildRegistrationCorpus lists the cases of 06.5 on the JavaScript capture, the richest:
// the empty and the saved rule 4, each kind of valid row, and each mutation of ID, digest,
// reference, order, duplicate, unknown kind, unknown limit, stray field and placement.
func buildRegistrationCorpus(t *testing.T) registrationCorpus {
	t.Helper()
	saved, err := analysis.ReadSaved(registrationCaptureBytes(t, "js"))
	if err != nil {
		t.Fatal(err)
	}
	s := saved.SharedCode
	raw := func(v any) json.RawMessage {
		out, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	set := func(value any, path ...any) registrationEdit {
		return registrationEdit{Op: "set", Path: path, Value: raw(value)}
	}
	del := func(path ...any) registrationEdit { return registrationEdit{Op: "delete", Path: path} }
	// rows gives the rows after a change of one row, the list sorted again in source order
	// (by site, site kind, definition, result handed over and object), as a writer saves
	// them.
	rows := func(change func(rows []analysis.Registration) []analysis.Registration) registrationEdit {
		out := slices.Clone(s.Registrations)
		for i := range out {
			out[i].EntryIDs, out[i].Limits = slices.Clone(out[i].EntryIDs), slices.Clone(out[i].Limits)
		}
		out = change(out)
		object := func(id *string) string {
			if id == nil {
				return ""
			}
			return *id
		}
		slices.SortFunc(out, func(a, b analysis.Registration) int {
			return cmp.Or(compareRegistrationSpans(a.Site.Span, b.Site.Span), strings.Compare(a.SiteKind, b.SiteKind),
				compareRegistrationSpans(a.Definition.Span, b.Definition.Span), strings.Compare(fmt.Sprint(a.ResultHanded), fmt.Sprint(b.ResultHanded)),
				strings.Compare(object(a.ObjectID), object(b.ObjectID)))
		})
		return set(out, "registrations")
	}
	// The rows used by the cases: one tied by the same object, one by its own lines.
	byObject := slices.IndexFunc(s.Registrations, func(g analysis.Registration) bool {
		return g.ObjectTie == analysis.ObjectTieAll && len(g.EntryIDs) == 0
	})
	own := slices.IndexFunc(s.Registrations, func(g analysis.Registration) bool { return len(g.EntryIDs) > 0 })
	withEntries := slices.IndexFunc(s.Objects, func(o analysis.RegistrationObject) bool { return len(o.EntryIDs) > 1 })
	if byObject < 0 || own < 0 || withEntries < 0 || len(s.Objects) < 2 {
		t.Fatal("the JavaScript capture lacks a row of each tie")
	}
	// The PHP capture has the row of a function entry tied by its object to the entries
	// that are no function entry: on the object with routes and function entries.
	php, err := analysis.ReadSaved(registrationCaptureBytes(t, "php"))
	if err != nil {
		t.Fatal(err)
	}
	ofFunction := slices.IndexFunc(php.SharedCode.Registrations, func(g analysis.Registration) bool { return g.ObjectTie == analysis.ObjectTieNotFunctions })
	if ofFunction < 0 {
		t.Fatal("the PHP capture lacks the row of a function entry tied by its object")
	}
	ofFunctionObject := slices.IndexFunc(php.SharedCode.Objects, func(o analysis.RegistrationObject) bool {
		return o.ID == *php.SharedCode.Registrations[ofFunction].ObjectID
	})
	row := s.Registrations[byObject]
	object := s.Objects[withEntries]
	other := s.Objects[(withEntries+1)%len(s.Objects)]
	placement := func(p any) registrationEdit { return set(p, "registrations", byObject, "placement") }
	reader := map[string]any{"source": "reader", "runs": "before_the_handler", "reach": "these_entries", "group": nil, "order": 0}
	group := func(g map[string]any) map[string]any {
		return map[string]any{"source": "model", "runs": "before_the_handler", "reach": "group", "group": g, "order": nil}
	}
	line := row.Site
	// sameFile is a row whose definition is in the file of its site, saved without the file.
	sameFile := slices.IndexFunc(s.Registrations, func(g analysis.Registration) bool { return g.Definition.File == g.Site.File })
	if sameFile < 0 {
		t.Fatal("the JavaScript capture lacks a definition in the file of its site")
	}
	// spare is a location in a file that files does not list: valid with its digest in
	// file_digests, invalid without.
	spare := analysis.Location{Span: analysis.Span{File: "config/extra.yaml", StartLine: 1, EndLine: 1, StartByte: 0, EndByte: 4}}
	hex := strings.Repeat("ab", 32)
	// untied adds n untied rows in the file of the row tied by its object, each at its own
	// byte, with a definition of its own; inFile are the untied rows already there.
	inFile := 0
	for _, g := range s.Registrations {
		if g.Site.Span.File == row.Site.Span.File && len(g.EntryIDs) == 0 && g.ObjectTie == analysis.ObjectTieNone {
			inFile++
		}
	}
	untied := func(n int) registrationEdit {
		return rows(func(out []analysis.Registration) []analysis.Registration {
			for i := range n {
				g := out[byObject]
				g.Runs, g.ObjectID, g.ObjectTie, g.EntryIDs, g.Limits = nil, nil, analysis.ObjectTieNone, []string{}, []string{}
				g.Site.Span.StartByte, g.Site.Span.EndByte = i, i+1
				g.Definition.Span.StartByte, g.Definition.Span.EndByte = i, i+1
				out = append(out, g)
			}
			return out
		})
	}
	// lines adds n lines of the definition of the row tied by its object, each at its own
	// byte, tied by the same object.
	lines := func(n int) registrationEdit {
		return rows(func(out []analysis.Registration) []analysis.Registration {
			for i := range n {
				g := out[byObject]
				g.Site.Span.StartByte, g.Site.Span.EndByte = i, i+1
				out = append(out, g)
			}
			return out
		})
	}
	c := registrationCorpus{Note: "Changes of the rule 4 captures under testdata/registrations/capture that both saved-report readers accept (valid) or refuse (invalid). Each edit sets, deletes or appends a member at a path under shared_code; rescan marks an invalid case that both readers answer with the rescan message, and every other invalid case is malformed. ids are the registration IDs that a reader derives for the rows of each capture, in row order. Written by TestSharedCodeRegistrations with -update-registrations-capture."}
	c.IDs = map[string][]string{}
	for _, capture := range []string{"js", "py", "php", "express", "next", "functions", "inline", "blocks", "handed", "runs"} {
		saved, err := analysis.ReadSaved(registrationCaptureBytes(t, capture))
		if err != nil {
			t.Fatal(err)
		}
		ids := []string{}
		for _, g := range saved.SharedCode.Registrations {
			ids = append(ids, g.ID)
		}
		c.IDs[capture] = ids
	}
	// twins gives the row tied by its object and a copy of it on another object, both tied
	// to none of their entries: two rows that differ only in object_id, in source order, or
	// with swapped written in the other order.
	twins := func(swapped bool) registrationEdit {
		out := slices.Clone(s.Registrations)
		a := out[byObject]
		a.ObjectTie, a.EntryIDs = analysis.ObjectTieNone, []string{}
		b := a
		alt := slices.IndexFunc(s.Objects, func(o analysis.RegistrationObject) bool { return o.ID != *a.ObjectID })
		b.ObjectID = &s.Objects[alt].ID
		if *b.ObjectID < *a.ObjectID {
			a, b = b, a
		}
		if swapped {
			a, b = b, a
		}
		out = slices.Concat(out[:byObject], []analysis.Registration{a, b}, out[byObject+1:])
		return set(out, "registrations")
	}
	invalidJS := func(name string, edits ...registrationEdit) registrationMutation {
		return registrationMutation{Name: name, Capture: "js", Edits: edits}
	}
	// bounds is the span of each file that files lists: a location in such a file lies
	// within its lines and bytes (review pass 3 of PR 450).
	bounds := map[string]analysis.Span{}
	for _, f := range saved.Files {
		bounds[f.Span.File] = f.Span
	}
	// past gives at with its end byte (endByte) or end line past the end of its file.
	past := func(at analysis.Span, endByte bool) analysis.Span {
		f, ok := bounds[at.File]
		if !ok || f.EndByte == 0 || f.EndLine == 0 {
			t.Fatalf("files lists no bounds of %s", at.File)
		}
		if endByte {
			at.EndByte = f.EndByte + 1
		} else {
			at.EndLine = f.EndLine + 1
		}
		return at
	}
	// toEnd gives at ending at the last line and byte of its file.
	toEnd := func(at analysis.Span) analysis.Span {
		at.EndByte, at.EndLine = bounds[at.File].EndByte, bounds[at.File].EndLine
		return at
	}
	// rebind gives the object with entries a binding at at, its ID derived again, and every
	// reference to it changed, the objects and rows sorted again.
	rebind := func(at analysis.Span) []registrationEdit {
		id := analysis.ObjectID(at, object.Binding.SHA256)
		swap := func(p *string) *string {
			if p != nil && *p == object.ID {
				return &id
			}
			return p
		}
		objects := slices.Clone(s.Objects)
		for i := range objects {
			objects[i].HandedTo = slices.Clone(objects[i].HandedTo)
			for j := range objects[i].HandedTo {
				objects[i].HandedTo[j].ObjectID = *swap(&objects[i].HandedTo[j].ObjectID)
			}
		}
		objects[withEntries].ID, objects[withEntries].Binding.Span = id, at
		slices.SortFunc(objects, func(a, b analysis.RegistrationObject) int { return strings.Compare(a.ID, b.ID) })
		return []registrationEdit{set(objects, "objects"), rows(func(out []analysis.Registration) []analysis.Registration {
			for i := range out {
				out[i].ObjectID = swap(out[i].ObjectID)
				if p := out[i].Placement; p != nil && p.Group != nil {
					group := *p.Group
					group.ObjectID = swap(group.ObjectID)
					placement := *p
					placement.Group = &group
					out[i].Placement = &placement
				}
			}
			return out
		})}
	}
	// pastFile gives the cases of each kind of location past the end of its file, by its
	// end byte and by its end line.
	var pastFile []registrationMutation
	for _, endByte := range []bool{true, false} {
		by := map[bool]string{true: "end byte", false: "end line"}[endByte]
		pastFile = append(pastFile,
			invalidJS(fmt.Sprintf("site %s past its file", by), rows(func(out []analysis.Registration) []analysis.Registration {
				out[byObject].Site.Span = past(out[byObject].Site.Span, endByte)
				return out
			})),
			invalidJS(fmt.Sprintf("definition %s past its file", by), rows(func(out []analysis.Registration) []analysis.Registration {
				out[byObject].Definition.Span = past(out[byObject].Definition.Span, endByte)
				return out
			})),
			invalidJS(fmt.Sprintf("binding %s past its file", by), rebind(past(object.Binding.Span, endByte))...),
			invalidJS(fmt.Sprintf("package line %s past its file", by),
				set(map[string]any{"total": 1, "lines": []any{analysis.Location{Span: past(line.Span, endByte)}}}, "objects", withEntries, "package_values")),
			invalidJS(fmt.Sprintf("handed_to line %s past its file", by),
				set([]any{map[string]any{"object_id": other.ID, "line": analysis.Location{Span: past(line.Span, endByte)}}}, "objects", withEntries, "handed_to")),
		)
	}
	// twinID gives the row tied by its object and a copy of it that differs only in the end
	// line of its site or of its definition: the two rows derive one ID (review pass 3 of
	// PR 450).
	twinID := func(definition bool) registrationEdit {
		return rows(func(out []analysis.Registration) []analysis.Registration {
			g := out[byObject]
			at := &g.Site.Span
			if definition {
				at = &g.Definition.Span
			}
			if at.EndLine+1 > bounds[at.File].EndLine {
				t.Fatalf("the row tied by its object ends at the last line of %s", at.File)
			}
			at.EndLine++
			return append(out, g)
		})
	}
	c.Valid = []registrationMutation{
		{Name: "JavaScript capture", Capture: "js"},
		{Name: "Python capture", Capture: "py"},
		{Name: "PHP capture", Capture: "php"},
		{Name: "Express capture, the placements of the reader", Capture: "express"},
		{Name: "Next.js capture, a row of the site kind reader", Capture: "next"},
		{Name: "empty rule 4", Capture: "js", Edits: []registrationEdit{set([]any{}, "registrations"), set([]any{}, "objects")}},
		{Name: "untied row without an object", Capture: "js", Edits: []registrationEdit{rows(func(out []analysis.Registration) []analysis.Registration {
			out[byObject].ObjectID, out[byObject].ObjectTie = nil, analysis.ObjectTieNone
			return out
		})}},
		{Name: "row on an object with entries, tied to none of them", Capture: "js", Edits: []registrationEdit{set("none", "registrations", byObject, "object_tie")}},
		{Name: "every limit, lines left out counted", Capture: "js", Edits: []registrationEdit{rows(func(out []analysis.Registration) []analysis.Registration {
			g := &out[byObject]
			g.LinesLeftOut = 3
			g.Limits = []string{"conditional", "entries_left_out", "files_unread", "lines_left_out", "object_unresolved"}
			return out
		})}},
		{Name: "placement from a reader", Capture: "js", Edits: []registrationEdit{placement(reader)}},
		{Name: "placement of a group by object", Capture: "js", Edits: []registrationEdit{placement(group(map[string]any{"by": "object", "object_id": nil, "path": nil, "kind": "http"}))}},
		{Name: "placement of a group by a named object", Capture: "js", Edits: []registrationEdit{placement(group(map[string]any{"by": "named_object", "object_id": other.ID, "path": nil, "kind": "function"}))}},
		{Name: "placement of a group by folder", Capture: "js", Edits: []registrationEdit{placement(group(map[string]any{"by": "folder", "object_id": nil, "path": "src/routes", "kind": "http"}))}},
		{Name: "placement cannot tell", Capture: "js", Edits: []registrationEdit{placement(map[string]any{"source": "model", "runs": "cannot_tell", "reach": "cannot_tell", "group": nil, "order": nil})}},
		{Name: "package values with a line", Capture: "js", Edits: []registrationEdit{set(map[string]any{"total": 3, "lines": []any{line}}, "objects", withEntries, "package_values")}},
		{Name: "object handed to another object", Capture: "js", Edits: []registrationEdit{set([]any{map[string]any{"object_id": other.ID, "line": row.Site}}, "objects", withEntries, "handed_to")}},
		{Name: "a package value in a file that files does not list, with its digest", Capture: "js", Edits: []registrationEdit{
			set(map[string]any{"total": 1, "lines": []any{spare}}, "objects", withEntries, "package_values"),
			set([]any{map[string]any{"file": spare.File, "sha256": hex}}, "file_digests"),
		}},
		{Name: "counts of the scan and of the selection", Capture: "js", Edits: []registrationEdit{
			set(4, "untied_left_out"), set(7, "untied_without_object"), set(2, "objects", withEntries, "entries_outside_selection"),
			set(1, "objects", withEntries, "entries_left_out"), set(2, "objects", withEntries, "unresolved_values"),
		}},
		{Name: "object without a label", Capture: "js", Edits: []registrationEdit{set(nil, "objects", withEntries, "label")}},
		{Name: "64 untied rows in one file", Capture: "js", Edits: []registrationEdit{untied(64 - inFile)}},
		{Name: "64 lines of one definition", Capture: "js", Edits: []registrationEdit{lines(63)}},
		{Name: "two rows that differ only in object_id", Capture: "js", Edits: []registrationEdit{twins(false)}},
		{Name: "definition that ends at the end of its file", Capture: "js", Edits: []registrationEdit{rows(func(out []analysis.Registration) []analysis.Registration {
			out[byObject].Definition.Span = toEnd(out[byObject].Definition.Span)
			return out
		})}},
		{Name: "object bound at another span of its file", Capture: "js", Edits: rebind(analysis.Span{File: object.Binding.File, StartLine: object.Binding.StartLine,
			EndLine: object.Binding.EndLine, StartByte: object.Binding.StartByte, EndByte: object.Binding.EndByte - 1})},
	}
	// runs is the definition of the row tied by its object as runs writes it, moved.
	runs := func(start, end, line int) string {
		at := row.Definition
		return fmt.Sprintf("%d-%d@%d-%d", at.StartLine, at.EndLine+line, at.StartByte+start, at.EndByte+end)
	}
	invalid := func(name string, edits ...registrationEdit) registrationMutation {
		return registrationMutation{Name: name, Capture: "js", Edits: edits}
	}
	c.Invalid = []registrationMutation{
		{Name: "rule 3, before the registered functions", Capture: "js", Rescan: true, Edits: []registrationEdit{set(3, "version"), del("registrations"), del("objects"), del("file_digests"), del("untied_left_out"), del("untied_without_object")}},
		{Name: "rule 4, before the cards of registered functions", Capture: "js", Rescan: true, Edits: []registrationEdit{set(4, "version")}},
		{Name: "rule 6", Capture: "js", Rescan: true, Edits: []registrationEdit{set(6, "version")}},
		invalid("registrations missing", del("registrations")),
		invalid("objects missing", del("objects")),
		invalid("untied count missing", del("untied_left_out")),
		invalid("count of untied candidates missing", del("untied_without_object")),
		invalid("file digests missing", del("file_digests")),
		invalid("null file digests", set(nil, "file_digests")),
		invalid("null registrations", set(nil, "registrations")),
		invalid("negative untied count", set(-1, "untied_left_out")),
		invalid("a saved registration ID, which a reader derives", set("reg:v1:"+hex, "registrations", byObject, "id")),
		invalid("duplicate registration", registrationEdit{Op: "append", Path: []any{"registrations"}, Value: raw(row)}),
		invalid("registrations out of order", set(s.Registrations[1], "registrations", 0), set(s.Registrations[0], "registrations", 1)),
		invalid("two rows that differ only in object_id, out of order", twins(true)),
		invalid("a saved site digest", set(hex, "registrations", byObject, "site_sha256")),
		invalid("site in a file without a digest", set(spare, "registrations", byObject, "site")),
		invalid("definition in a file without a digest", set(spare, "registrations", byObject, "definition"), set(nil, "registrations", byObject, "runs")),
		invalid("site path escapes the root", set("../"+row.Site.String(), "registrations", byObject, "site")),
		invalid("site saved as an object", set(map[string]any{"kind": row.SiteKind, "span": row.Site.Span}, "registrations", byObject, "site")),
		invalid("site without its bytes", set(fmt.Sprintf("%s:%d-%d", row.Site.File, row.Site.StartLine, row.Site.EndLine), "registrations", byObject, "site")),
		invalid("site lines reversed", set(fmt.Sprintf("%s:%d-%d@%d-%d", row.Site.File, row.Site.StartLine+1, row.Site.StartLine, row.Site.StartByte, row.Site.EndByte), "registrations", byObject, "site")),
		invalid("site of no byte", set(fmt.Sprintf("%s:%d-%d@%d-%d", row.Site.File, row.Site.StartLine, row.Site.EndLine, row.Site.StartByte, row.Site.StartByte), "registrations", byObject, "site")),
		invalid("site line with a leading zero", set(fmt.Sprintf("%s:0%d-%d@%d-%d", row.Site.File, row.Site.StartLine, row.Site.EndLine, row.Site.StartByte, row.Site.EndByte), "registrations", byObject, "site")),
		invalid("definition that repeats the file of its site", set(s.Registrations[sameFile].Definition.String(), "registrations", sameFile, "definition")),
		invalid("site without a file", set(fmt.Sprintf("%d-%d@%d-%d", row.Site.StartLine, row.Site.EndLine, row.Site.StartByte, row.Site.EndByte), "registrations", byObject, "site")),
		invalid("file digest of a file that files lists", set([]any{map[string]any{"file": row.Site.File, "sha256": hex}}, "file_digests")),
		invalid("file digest that no location uses", set([]any{map[string]any{"file": spare.File, "sha256": hex}}, "file_digests")),
		invalid("file digest malformed", set(map[string]any{"total": 1, "lines": []any{spare}}, "objects", withEntries, "package_values"),
			set([]any{map[string]any{"file": spare.File, "sha256": "ABC"}}, "file_digests")),
		invalid("file digests out of order", set(map[string]any{"total": 2, "lines": []any{spare, analysis.Location{Span: analysis.Span{File: "config/a.yaml", StartLine: 1, EndLine: 1, StartByte: 0, EndByte: 4}}}}, "objects", withEntries, "package_values"),
			set([]any{map[string]any{"file": spare.File, "sha256": hex}, map[string]any{"file": "config/a.yaml", "sha256": hex}}, "file_digests")),
		invalid("stray member of a file digest", set(map[string]any{"total": 1, "lines": []any{spare}}, "objects", withEntries, "package_values"),
			set([]any{map[string]any{"file": spare.File, "sha256": hex, "bytes": 4}}, "file_digests")),
		invalid("unknown site kind", set("call", "registrations", byObject, "site_kind")),
		invalid("unknown limit", set([]string{"guessed"}, "registrations", byObject, "limits")),
		invalid("limits out of order", set([]string{"object_unresolved", "conditional"}, "registrations", byObject, "limits")),
		invalid("repeated limit", set([]string{"conditional", "conditional"}, "registrations", byObject, "limits")),
		invalid("null limits", set(nil, "registrations", byObject, "limits")),
		invalid("null definition", set(nil, "registrations", byObject, "definition")),
		invalid("limit definition_unresolved, which is not in the list", set([]string{"definition_unresolved"}, "registrations", byObject, "limits")),
		invalid("lines left out without their limit", set(2, "registrations", byObject, "lines_left_out")),
		invalid("limit lines_left_out without a count", set([]string{"lines_left_out"}, "registrations", byObject, "limits")),
		invalid("definition name of two lines", set("check\nToken", "registrations", byObject, "name")),
		invalid("unknown object of a row", set("obj:v1:"+hex, "registrations", byObject, "object_id")),
		invalid("unknown entry of a row", set([]string{"entry:v1:" + hex}, "registrations", own, "entry_ids")),
		invalid("repeated entry of a row", set(slices.Concat(s.Registrations[own].EntryIDs, s.Registrations[own].EntryIDs), "registrations", own, "entry_ids")),
		invalid("stray member of a row", set(true, "registrations", byObject, "tied")),
		invalid("row without its name member", del("registrations", byObject, "name")),
		invalid("row without its result_handed member", del("registrations", byObject, "result_handed")),
		invalid("row without its runs member", del("registrations", byObject, "runs")),
		invalid("runs that names its file", set(row.Definition.String(), "registrations", byObject, "runs")),
		invalid("runs one byte before the definition", set(runs(-1, 0, 0), "registrations", byObject, "runs")),
		invalid("runs one byte past the definition", set(runs(0, 1, 0), "registrations", byObject, "runs")),
		invalid("runs one line past the definition", set(runs(0, 0, 1), "registrations", byObject, "runs")),
		invalid("runs of no byte", set(runs(row.Definition.EndByte-row.Definition.StartByte, 0, 0), "registrations", byObject, "runs")),
		invalid("runs without its bytes", set(fmt.Sprintf("%d-%d", row.Definition.StartLine, row.Definition.EndLine), "registrations", byObject, "runs")),
		invalid("runs with a leading zero", set("0"+runs(0, 0, 0), "registrations", byObject, "runs")),
		invalid("empty runs", set("", "registrations", byObject, "runs")),
		invalid("runs saved as an object", set(map[string]any{"start_line": 1}, "registrations", byObject, "runs")),
		invalid("row without its placement member", del("registrations", byObject, "placement")),
		invalid("row without its object member", del("registrations", byObject, "object_id")),
		invalid("row without its object tie", del("registrations", byObject, "object_tie")),
		invalid("unknown object tie", set("some_entries", "registrations", byObject, "object_tie")),
		invalid("null object tie", set(nil, "registrations", byObject, "object_tie")),
		invalid("object tie without an object", rows(func(out []analysis.Registration) []analysis.Registration {
			out[byObject].ObjectID = nil
			return out
		})),
		{Name: "row of a function entry tied by an object whose roster keeps function entries only", Capture: "php", Edits: []registrationEdit{
			set(functionEntriesOf(php, php.SharedCode.Objects[ofFunctionObject]), "objects", ofFunctionObject, "entry_ids"),
		}},
		invalid("malformed object ID", set("obj:v1:xyz", "objects", withEntries, "id")),
		invalid("object ID not derived from its place", set(row.Site, "objects", withEntries, "binding")),
		invalid("a saved object digest", set(hex, "objects", withEntries, "sha256")),
		invalid("object binding saved as an object", set(map[string]any{"span": object.Binding.Span}, "objects", withEntries, "binding")),
		invalid("duplicate object", set(object, "objects", (withEntries+1)%len(s.Objects))),
		invalid("unknown entry of an object", set([]string{"entry:v1:" + hex}, "objects", withEntries, "entry_ids")),
		invalid("entries of an object out of order", set([]string{object.EntryIDs[1], object.EntryIDs[0]}, "objects", withEntries, "entry_ids")),
		invalid("object handed to an unknown object", set([]any{map[string]any{"object_id": "obj:v1:" + hex, "line": row.Site}}, "objects", withEntries, "handed_to")),
		invalid("object handed to itself", set([]any{map[string]any{"object_id": object.ID, "line": row.Site}}, "objects", withEntries, "handed_to")),
		invalid("object handed over at a line in a file without a digest", set([]any{map[string]any{"object_id": other.ID, "line": spare}}, "objects", withEntries, "handed_to")),
		invalid("null handed_to", set(nil, "objects", withEntries, "handed_to")),
		invalid("object label of 121 characters", set(strings.Repeat("a", 121), "objects", withEntries, "label")),
		invalid("stray member of an object", set(1, "objects", withEntries, "entries")),
		invalid("object without its label member", del("objects", withEntries, "label")),
		invalid("package value lines above their total", set(map[string]any{"total": 0, "lines": []any{line}}, "objects", withEntries, "package_values")),
		invalid("package value in a file without a digest", set(map[string]any{"total": 1, "lines": []any{spare}}, "objects", withEntries, "package_values")),
		invalid("package values without a line", set(map[string]any{"total": 2, "lines": []any{}}, "objects", withEntries, "package_values")),
		invalid("negative unresolved values", set(-1, "objects", withEntries, "unresolved_values")),
		invalid("object with entries that no row names", registrationEdit{Op: "append", Path: []any{"objects"}, Value: raw(map[string]any{
			"id": analysis.ObjectID(row.Site.Span, row.Site.SHA256), "label": "spare", "binding": row.Site, "entry_ids": object.EntryIDs,
			"entries_left_out": 0, "entries_outside_selection": 0, "handed_to": []any{}, "package_values": map[string]any{"total": 0, "lines": []any{}}, "unresolved_values": 0,
		})}),
		invalid("object without a use", registrationEdit{Op: "append", Path: []any{"objects"}, Value: raw(map[string]any{
			"id": analysis.ObjectID(row.Site.Span, row.Site.SHA256), "label": "spare", "binding": row.Site, "entry_ids": []any{},
			"entries_left_out": 0, "entries_outside_selection": 0, "handed_to": []any{}, "package_values": map[string]any{"total": 0, "lines": []any{}}, "unresolved_values": 0,
		})}),
		invalid("unknown placement source", placement(map[string]any{"source": "guess", "runs": "before_the_handler", "reach": "these_entries", "group": nil, "order": nil})),
		invalid("unknown placement runs", placement(map[string]any{"source": "reader", "runs": "first", "reach": "these_entries", "group": nil, "order": nil})),
		invalid("unknown placement reach", placement(map[string]any{"source": "reader", "runs": "before_the_handler", "reach": "all", "group": nil, "order": nil})),
		invalid("group with reach not group", placement(map[string]any{"source": "model", "runs": "before_the_handler", "reach": "these_entries", "group": map[string]any{"by": "object", "object_id": nil, "path": nil, "kind": "http"}, "order": nil})),
		invalid("reach group without a group", placement(map[string]any{"source": "model", "runs": "before_the_handler", "reach": "group", "group": nil, "order": nil})),
		invalid("group from a reader", placement(map[string]any{"source": "reader", "runs": "before_the_handler", "reach": "group", "group": map[string]any{"by": "object", "object_id": nil, "path": nil, "kind": "http"}, "order": nil})),
		invalid("group by an unknown way", placement(group(map[string]any{"by": "route", "object_id": nil, "path": nil, "kind": "http"}))),
		invalid("group of an unknown entry kind", placement(group(map[string]any{"by": "object", "object_id": nil, "path": nil, "kind": "queue"}))),
		invalid("group naming an unknown object", placement(group(map[string]any{"by": "named_object", "object_id": "obj:v1:" + hex, "path": nil, "kind": "http"}))),
		invalid("group by folder without a path", placement(group(map[string]any{"by": "folder", "object_id": nil, "path": nil, "kind": "http"}))),
		invalid("group by folder with an unsafe path", placement(group(map[string]any{"by": "folder", "object_id": nil, "path": "../src", "kind": "http"}))),
		invalid("group by object with a path", placement(group(map[string]any{"by": "object", "object_id": nil, "path": "src", "kind": "http"}))),
		invalid("order from the model", placement(map[string]any{"source": "model", "runs": "before_the_handler", "reach": "these_entries", "group": nil, "order": 1})),
		invalid("negative order", placement(map[string]any{"source": "reader", "runs": "before_the_handler", "reach": "these_entries", "group": nil, "order": -1})),
		invalid("stray member of a placement", placement(map[string]any{"source": "reader", "runs": "before_the_handler", "reach": "these_entries", "group": nil, "order": nil, "why": "x"})),
		invalid("placement without its order member", placement(map[string]any{"source": "reader", "runs": "before_the_handler", "reach": "these_entries", "group": nil})),
		invalid("65 untied rows in one file", untied(65-inFile)),
		invalid("65 lines of one definition", lines(64)),
		invalid("two rows of one derived ID, the copy's site one line longer", twinID(false)),
		invalid("two rows of one derived ID, the copy's definition one line longer", twinID(true)),
	}
	c.Invalid = append(c.Invalid, pastFile...)
	valid, invalid5 := rule5Cases(t, set, del)
	c.Valid = append(c.Valid, valid...)
	c.Invalid = append(c.Invalid, invalid5...)
	return c
}

// rule5Cases are the cases of rule 5 (07.12, 07.14): a model answer that settles the
// entries of a registered definition puts its operation on a card, which names the sources
// of its count. The places and cards of a valid case are those the scanner computes for the
// edited report, saved with it as a writer saves them.
func rule5Cases(t *testing.T, set func(any, ...any) registrationEdit, del func(...any) registrationEdit) (valid, invalid []registrationMutation) {
	t.Helper()
	py, err := analysis.ReadSaved(registrationCaptureBytes(t, "py"))
	if err != nil {
		t.Fatal(err)
	}
	row := func(name string) int {
		n := slices.IndexFunc(py.SharedCode.Registrations, func(g analysis.Registration) bool { return g.Name != nil && *g.Name == name })
		if n < 0 {
			t.Fatalf("the Python capture lacks the row of %s", name)
		}
		return n
	}
	model := func(runs, reach string, group map[string]any) map[string]any {
		return map[string]any{"source": "model", "runs": runs, "reach": reach, "group": group, "order": nil}
	}
	// settled gives the edits and the places, cards and included pages that the scanner
	// computes for the report with them.
	settled := func(edits ...registrationEdit) ([]registrationEdit, *analysis.SharedCodeReport) {
		// The edits are applied as read from the corpus file, their indexes JSON numbers.
		var read []registrationEdit
		if encoded, err := json.Marshal(edits); err != nil || json.Unmarshal(encoded, &read) != nil {
			t.Fatal("the edits do not encode")
		}
		var r analysis.AnalysisReport
		if err := json.Unmarshal(applyRegistrationEdits(t, registrationCaptureBytes(t, "py"), read), &r); err != nil {
			t.Fatal(err)
		}
		s := analysis.SharedCode(&r)
		return append(slices.Clone(edits), set(s.Places, "places"), set(s.Cards, "cards"), set(s.IncludedPages, "included_pages")), s
	}
	audit := set(model("before_the_handler", "these_entries", nil), "registrations", row("audit_request"), "placement")
	auditSettled, s := settled(audit)
	if len(s.Cards) != 1 || len(s.Places) != 1 || len(s.Places[0].Entries) != 1 {
		t.Fatalf("a settled function entry's row gives %d cards and %d places, want one card of one place that one entry reaches", len(s.Cards), len(s.Places))
	}
	folder, _ := settled(set(model("after_the_handler", "group", map[string]any{"by": "folder", "object_id": nil, "path": ".", "kind": "http"}), "registrations", row("rate_limit"), "placement"))
	both, _ := settled(audit, set(model("before_the_handler", "group", map[string]any{"by": "object", "object_id": nil, "path": nil, "kind": "http"}), "registrations", row("rate_limit"), "placement"))
	// unsettled keeps the place and card of a settled case without the answer that puts
	// them there: a tie by the same object alone counts for no home.
	unsettled := slices.Clone(auditSettled[1:])
	card := func(edits []registrationEdit, value any, member ...any) []registrationEdit {
		return append(slices.Clone(edits), set(value, append([]any{"cards", 0}, member...)...))
	}
	py5 := func(name string, edits []registrationEdit) registrationMutation {
		return registrationMutation{Name: name, Capture: "py", Edits: edits}
	}
	valid = []registrationMutation{
		py5("rule 5: a function entry's row settled before the routes of its object, its operation on a card that one entry reaches", auditSettled),
		py5("rule 5: an untied row settled by the folder group of the scan root", folder),
		py5("rule 5: two settled definitions", both),
		py5("rule 5: a row called inside the handlers settles nothing", []registrationEdit{set(model("called_inside_handlers", "these_entries", nil), "registrations", row("audit_request"), "placement")}),
		py5("rule 5: a row that answers unmatched requests settles nothing", []registrationEdit{set(model("answers_unmatched_requests", "these_entries", nil), "registrations", row("audit_request"), "placement")}),
		{Name: "rule 5: one card per function", Capture: "functions"},
		{Name: "rule 5: one card per function written in the call", Capture: "inline"},
		{Name: "rule 5: a callback on the card of the function around it", Capture: "blocks"},
		{Name: "rule 5: who gets the entries of a registration", Capture: "handed"},
		{Name: "rule 5: which function a row proves to run", Capture: "runs"},
	}
	invalid = []registrationMutation{
		py5("rule 5: a settled operation without its place and card", []registrationEdit{audit}),
		py5("rule 5: a card for an operation that only its object ties", unsettled),
		py5("rule 5: a place that one entry reaches on no card", append(slices.Clone(unsettled), set([]any{}, "cards"))),
		py5("rule 5: a card's place left out", append(slices.Clone(auditSettled), set([]any{}, "cards"))),
		py5("rule 5: count_sources without the model", card(auditSettled, []string{"roster"}, "count_sources")),
		py5("rule 5: count_sources out of order", card(auditSettled, []string{"roster", "model"}, "count_sources")),
		py5("rule 5: an unknown source", card(auditSettled, []string{"model", "object", "roster"}, "count_sources")),
		py5("rule 5: a count of the model one below the settled entries", card(auditSettled, s.Cards[0].EntriesBySource[analysis.CountSourceModel]-1, "entries_by_source", "model")),
		py5("rule 5: a count of a source not in count_sources", card(auditSettled, 1, "entries_by_source", "ties")),
		py5("rule 5: a card without count_sources", append(slices.Clone(auditSettled), del("cards", 0, "count_sources"))),
		py5("rule 5: a card without entries_by_source", append(slices.Clone(auditSettled), del("cards", 0, "entries_by_source"))),
		py5("rule 5: null count_sources", card(auditSettled, nil, "count_sources")),
		py5("rule 5: null entries_by_source", card(auditSettled, nil, "entries_by_source")),
	}
	for _, runs := range []string{"called_inside_handlers", "answers_unmatched_requests"} {
		reader := model(runs, "these_entries", nil)
		reader["source"] = "reader"
		invalid = append(invalid, py5("rule 5: a placement "+runs+" from a reader", []registrationEdit{set(reader, "registrations", row("audit_request"), "placement")}))
	}
	return valid, slices.Concat(invalid, functionCardCases(t, set), inlineCardCases(t, set), blockCardCases(t, set), handedCardCases(t, set))
}

// functionCards gives the capture of one card per function and the index of the card of each
// function in it, by name.
func functionCards(t *testing.T) (*analysis.AnalysisReport, map[string]int) {
	t.Helper()
	r, err := analysis.ReadSaved(registrationCaptureBytes(t, "functions"))
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]string{}
	for _, f := range r.Functions {
		names[f.ID] = f.Name
	}
	cards := map[string]int{}
	for i, c := range r.SharedCode.Cards {
		cards[names[c.FunctionID]] = i
	}
	return r, cards
}

// functionCardCases are the forged cards of functions (07.15) that both readers refuse.
func functionCardCases(t *testing.T, set func(any, ...any) registrationEdit) []registrationMutation {
	t.Helper()
	r, at := functionCards(t)
	lookup, token, session := at["lookup"], at["check_token"], at["read_session"]
	saved := r.SharedCode.Cards
	without := func(n int) []analysis.SharedCard { return slices.Delete(slices.Clone(saved), n, n+1) }
	one := func(name string, edits ...registrationEdit) registrationMutation {
		return registrationMutation{Name: "rule 5: " + name, Capture: "functions", Edits: edits}
	}
	split := saved[lookup]
	split.PlaceIDs = split.PlaceIDs[:1]
	// alone puts one place of the function on a card of its own, as rule 4 did for a line
	// without a function.
	alone := analysis.SharedCard{ID: analysis.CardID("", saved[lookup].PlaceIDs[1]), PlaceIDs: saved[lookup].PlaceIDs[1:], CountSources: []string{"roster"},
		EntriesBySource: map[string]int{"roster": 1}}
	two := without(lookup)
	two = append(two, split, alone)
	slices.SortFunc(two, func(a, b analysis.SharedCard) int { return strings.Compare(a.ID, b.ID) })
	return []registrationMutation{
		one("a place of one entry left off the card of its function", set(split.PlaceIDs, "cards", lookup, "place_ids")),
		one("a place of a function on a card of its own", set(two, "cards")),
		one("a function that two entries stand behind without a card", set(without(lookup), "cards")),
		one("a helper of a registered function without the entries behind its caller",
			set([]string{"roster"}, "cards", session, "count_sources"), set(map[string]int{"roster": 1}, "cards", session, "entries_by_source")),
		one("a helper of a registered function without a card", set(without(session), "cards")),
		one("a card that counts the entries behind it once for each problem", set(map[string]int{"roster": 2, "ties": 6}, "cards", token, "entries_by_source")),
	}
}

// TestRule5FunctionCards is 07.15 end to end: the scan of the fixture readers/functions gives
// one card for each function that two or more entries stand behind, with every operation
// inside it, and none for a function that one route reaches. The problem keys are those of
// the same scan without cards for a problem that one entry reaches.
func TestRule5FunctionCards(t *testing.T) {
	r, at := functionCards(t)
	places := map[string]analysis.SharedPlace{}
	for _, p := range r.SharedCode.Places {
		places[p.ID] = p
	}
	want := map[string]struct {
		lines   []int
		sources map[string]int
	}{
		"lookup":                       {[]int{6, 7}, map[string]int{"roster": 2}},
		"check_token":                  {[]int{8, 9}, map[string]int{"roster": 1, "ties": 3}},
		"read_session":                 {[]int{6}, map[string]int{"roster": 1, "ties": 3}},
		"SessionGuard.open":            {[]int{16}, map[string]int{"roster": 1, "ties": 2}},
		"function returned by limiter": {[]int{21}, map[string]int{"roster": 1, "ties": 2}},
	}
	if len(at) != len(want) || len(r.SharedCode.Cards) != len(want) {
		t.Fatalf("cards of %v, want %d", at, len(want))
	}
	for name, w := range want {
		n, ok := at[name]
		if !ok {
			t.Errorf("no card of %s", name)
			continue
		}
		var lines []int
		for _, id := range r.SharedCode.Cards[n].PlaceIDs {
			lines = append(lines, places[id].Location.StartLine)
			if len(places[id].Entries) != 1 {
				t.Errorf("%s: a place with %d entries, want each line reached by one", name, len(places[id].Entries))
			}
		}
		slices.Sort(lines)
		if got := r.SharedCode.Cards[n].EntriesBySource; !slices.Equal(lines, w.lines) || !maps.Equal(got, w.sources) {
			t.Errorf("%s: lines %v from %v, want %v from %v", name, lines, got, w.lines, w.sources)
		}
	}
	h, err := analysis.BuildHomes(r)
	if err != nil {
		t.Fatal(err)
	}
	for i, home := range h.Of {
		u, p := r.Uses[h.Use[i]], h.Problems[h.ProblemOf[i]]
		if (home.Kind == analysis.HomeCard) != (u.Sink.Span.File != "store.py" || u.Sink.Span.StartLine < 10) {
			t.Errorf("%s:%d is at %v", u.Sink.Span.File, u.Sink.Span.StartLine, home)
		}
		if key := analysis.ProblemKey(p.File, p.StartByte, p.EndByte, p.Type, u.EntryID); p.Key != key || len(p.Callers) != 1 {
			t.Errorf("%s:%d: key %s, want the key at its entry %s", p.File, p.StartLine, p.Key, key)
		}
	}
}

// inlineCard is the card of a function written in the call, or its operations when no card
// holds them: the function by its label, the lines of the operations on the card and the
// entries behind it by source.
type inlineCard struct {
	function string
	lines    []int
	sources  map[string]int
}

// inlineCards gives the capture of functions written in the call and its cards in the order
// of their functions in the source.
func inlineCards(t *testing.T) (*analysis.AnalysisReport, []inlineCard) {
	t.Helper()
	return captureCards(t, "inline")
}

// captureCards is inlineCards for any capture.
func captureCards(t *testing.T, capture string) (*analysis.AnalysisReport, []inlineCard) {
	t.Helper()
	r, err := analysis.ReadSaved(registrationCaptureBytes(t, capture))
	if err != nil {
		t.Fatal(err)
	}
	rows, places := map[string]analysis.EnclosingFunction{}, map[string]analysis.SharedPlace{}
	for _, f := range r.Functions {
		rows[f.ID] = f
	}
	for _, p := range r.SharedCode.Places {
		places[p.ID] = p
	}
	saved := slices.Clone(r.SharedCode.Cards)
	slices.SortFunc(saved, func(a, b analysis.SharedCard) int {
		return compareRegistrationSpans(rows[a.FunctionID].Span, rows[b.FunctionID].Span)
	})
	var out []inlineCard
	for _, c := range saved {
		card := inlineCard{function: rows[c.FunctionID].Name, sources: c.EntriesBySource}
		for _, id := range c.PlaceIDs {
			card.lines = append(card.lines, places[id].Location.StartLine)
		}
		slices.Sort(card.lines)
		out = append(out, card)
	}
	return r, out
}

// inlineCardCases are the forged cards of a function without a name (07.15) that both
// readers refuse.
func inlineCardCases(t *testing.T, set func(any, ...any) registrationEdit) []registrationMutation {
	t.Helper()
	r, _ := inlineCards(t)
	saved := r.SharedCode.Cards
	n := slices.IndexFunc(saved, func(c analysis.SharedCard) bool { return len(c.PlaceIDs) == 2 && c.EntriesBySource["ties"] == 2 })
	if n < 0 {
		t.Fatal("no card with two operations of one function without a name")
	}
	card := saved[n]
	lines := slices.Delete(slices.Clone(saved), n, n+1)
	for _, id := range card.PlaceIDs {
		lines = append(lines, analysis.SharedCard{ID: analysis.CardID("", id), PlaceIDs: []string{id}, CountSources: card.CountSources, EntriesBySource: card.EntriesBySource})
	}
	slices.SortFunc(lines, func(a, b analysis.SharedCard) int { return strings.Compare(a.ID, b.ID) })
	return []registrationMutation{
		{Name: "rule 5: one card for each line of a function without a name", Capture: "inline", Edits: []registrationEdit{set(lines, "cards")}},
		{Name: "rule 5: a line of a function without a name left off its card", Capture: "inline", Edits: []registrationEdit{set(card.PlaceIDs[:1], "cards", n, "place_ids")}},
	}
}

// TestRule5InlineFunctionCards is 07.15 for functions without a name, written in the call that
// registers them (contract 02 section 4): in JavaScript, TypeScript, Python and PHP the two
// operations of one such function stand on its one card, two functions on one line have a
// card each under one label, and the named function around one of them has none. The label
// is that of the function's own entry, and each problem of one entry keeps its key.
func TestRule5InlineFunctionCards(t *testing.T) {
	r, got := inlineCards(t)
	want := []inlineCard{
		{"function (no name) (api/app.py:16)", []int{17, 18}, map[string]int{"roster": 1, "ties": 2}},
		{"function (no name) (node/server.js:5)", []int{6, 7}, map[string]int{"roster": 1, "ties": 2}},
		{"function (no name) (node/server.js:12)", []int{12}, map[string]int{"roster": 1, "ties": 2}},
		{"function (no name) (node/server.js:12)", []int{12}, map[string]int{"roster": 1, "ties": 2}},
		{"function (no name) (site/index.php:6)", []int{7, 8}, map[string]int{"roster": 2}},
		{"function (no name) (web/server.ts:6)", []int{7, 8}, map[string]int{"roster": 1, "ties": 2}},
	}
	if !slices.EqualFunc(got, want, func(a, b inlineCard) bool {
		return a.function == b.function && slices.Equal(a.lines, b.lines) && maps.Equal(a.sources, b.sources)
	}) {
		t.Fatalf("cards %v, want %v", got, want)
	}
	entries := map[string]analysis.EntryPoint{}
	for _, e := range r.Entries {
		entries[e.ID] = e
	}
	rows := map[string]analysis.EnclosingFunction{}
	for _, f := range r.Functions {
		rows[f.ID] = f
		// Only the function around the Python one has a name.
		if !analysis.UnnamedFunction(f.Name) && f.Name != "install" {
			t.Errorf("row %s: the operations are inside functions without a name", f.Name)
		}
	}
	for _, u := range r.Uses {
		if e := entries[u.EntryID]; e.Kind == analysis.FunctionEntryKind && rows[u.FunctionID].Name != e.Name {
			t.Errorf("%s:%d: function %q, its entry is %q", u.Sink.Span.File, u.Sink.Span.StartLine, rows[u.FunctionID].Name, e.Name)
		}
	}
	h, err := analysis.BuildHomes(r)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range h.Problems {
		if len(p.Callers) == 1 && p.Key != analysis.ProblemKey(p.File, p.StartByte, p.EndByte, p.Type, p.Callers[0].EntryID) {
			t.Errorf("%s:%d: key %s is not the key at its entry", p.File, p.StartLine, p.Key)
		}
	}
	// The page and the text print the label as the entry does, without the parentheses of a call.
	var page, text bytes.Buffer
	if err := reportpkg.HTML(&page, r); err != nil {
		t.Fatal(err)
	}
	reportpkg.Text(&text, r)
	if !strings.Contains(page.String(), `<span class="source">Function</span><span class="signature">function (no name) (node/server.js:5)<`) ||
		!strings.Contains(text.String(), `place Function "function (no name) (node/server.js:5)" card=`) ||
		strings.Contains(page.String()+text.String(), ":5)()") {
		t.Error("the page or the text does not print the label of a function without a name")
	}
}

// blockCardCases are the forged cards and functions of blocks (07.16) and of a class that is
// handed over (07.15) that both readers refuse.
func blockCardCases(t *testing.T, set func(any, ...any) registrationEdit) []registrationMutation {
	t.Helper()
	r, _ := captureCards(t, "blocks")
	saved := r.SharedCode.Cards
	row := func(name string, line int) analysis.EnclosingFunction {
		n := slices.IndexFunc(r.Functions, func(f analysis.EnclosingFunction) bool { return f.Name == name && f.Span.StartLine == line })
		if n < 0 {
			t.Fatalf("no row of %s at line %d", name, line)
		}
		return r.Functions[n]
	}
	card := func(id string) int {
		return slices.IndexFunc(saved, func(c analysis.SharedCard) bool { return c.FunctionID == id })
	}
	place := func(line int, file string) string {
		n := slices.IndexFunc(r.SharedCode.Places, func(p analysis.SharedPlace) bool {
			return p.Role == analysis.SharedRoleOperation && p.Location.File == file && p.Location.StartLine == line
		})
		return r.SharedCode.Places[n].ID
	}
	audit, callback, class, method := row("audit", 6), row("function (no name) (guard.py:8)", 8), row("Guard.export", 30), row("Guard.check", 25)
	one := func(name string, edits ...registrationEdit) registrationMutation {
		return registrationMutation{Name: "rule 5: " + name, Capture: "blocks", Edits: edits}
	}
	sorted := func(cards ...analysis.SharedCard) registrationEdit {
		slices.SortFunc(cards, func(a, b analysis.SharedCard) int { return strings.Compare(a.ID, b.ID) })
		return set(cards, "cards")
	}
	at := card(audit.ID)
	split := slices.Clone(saved)
	split[at].PlaceIDs = []string{place(7, "guard.py")}
	alone := analysis.SharedCard{ID: analysis.CardID(callback.ID, ""), FunctionID: callback.ID, PlaceIDs: []string{place(8, "guard.py")},
		CountSources: saved[at].CountSources, EntriesBySource: saved[at].EntriesBySource}
	exported := analysis.SharedCard{ID: analysis.CardID(class.ID, ""), FunctionID: class.ID, PlaceIDs: []string{analysis.SharedPlaceID(analysis.SharedRoleOperation,
		analysis.Span{File: "guard.py", StartByte: 1, EndByte: 2}, class.SHA256)}, CountSources: []string{"roster", "ties"}, EntriesBySource: map[string]int{"roster": 1, "ties": 2}}
	return []registrationMutation{
		one("a callback on a card of its own beside the function around it", sorted(append(split, alone)...)),
		one("a callback left off the card of the function around it", set([]string{place(7, "guard.py")}, "cards", at, "place_ids")),
		one("the only place of a card that one entry reaches taken off it", sorted(slices.Delete(slices.Clone(saved), card(method.ID), card(method.ID)+1)...)),
		one("a method with the routes of the class that is handed over", sorted(append(slices.Clone(saved), exported)...)),
		one("a method counted with the routes of its class", set(map[string]int{"roster": 1, "ties": 2}, "cards", card(method.ID), "entries_by_source")),
		one("a method counted with its own routes and those of its class", set(map[string]int{"roster": 1, "ties": 5}, "cards", card(method.ID), "entries_by_source")),
	}
}

// handedCardCases are the reports that a reader without the rule of runs would write: the
// places and cards of a capture as if the rows of one definition named the definition itself,
// or no function.
func handedCardCases(t *testing.T, set func(any, ...any) registrationEdit) []registrationMutation {
	t.Helper()
	var out []registrationMutation
	for _, tc := range []struct{ capture, name string }{{"handed", "quota"}, {"handed", "limiter"}, {"handed", "guarded"},
		{"handed", "trail"}, {"runs", "audited"}, {"runs", "clean"}, {"runs", "audit"}, {"runs", "check"}} {
		for _, itself := range []bool{true, false} {
			r, _ := captureCards(t, tc.capture)
			changed := false
			for i := range r.SharedCode.Registrations {
				g := &r.SharedCode.Registrations[i]
				if g.Name == nil || *g.Name != tc.name {
					continue
				}
				var runs *analysis.Location
				if itself {
					runs = &g.Definition
				}
				changed = changed || (runs == nil) != (g.Runs == nil) || runs != nil && runs.Span != g.Runs.Span
				g.Runs = runs
			}
			if !changed {
				continue
			}
			s := analysis.SharedCode(r)
			if raw, err := json.Marshal([]any{s.Places, s.Cards}); err != nil {
				t.Fatal(err)
			} else if saved, err := json.Marshal([]any{r.SharedCode.Places, r.SharedCode.Cards}); err != nil || bytes.Equal(raw, saved) {
				t.Fatalf("%s: the cards do not depend on its runs (%v)", tc.name, err)
			}
			as := map[bool]string{true: "the definition itself", false: "no function"}[itself]
			out = append(out, registrationMutation{Name: "rule 5: the rows of " + tc.name + " read as running " + as, Capture: tc.capture,
				Edits: []registrationEdit{set(s.Places, "places"), set(s.Cards, "cards")}})
		}
	}
	return out
}

// TestRule5HandedOver is the table of contract 07 section 4, "Who gets the entries of a
// registration", end to end: the scans of the fixtures readers/handed and readers/runs have
// one place for each row. ties counts the routes of the registration that stand behind the
// function, 0 when it has no card. TestSharedCodeRegistrations of the Agent accepts the same
// cards and no other.
func TestRule5HandedOver(t *testing.T) {
	type place struct {
		row, at string
		ties    int
	}
	for capture, places := range map[string][]place{"handed": {
		{"a function that is handed over", "app.py:16", 2},
		{"a helper that it calls", "rules.py:10", 2},
		{"the function that a called one returns, by its helper", "rules.py:31", 2},
		{"the function that a called one returns", "node/server.js:9", 2},
		{"the function that a called one returns", "site/index.php:10", 2},
		{"the code of the called one", "rules.py:17", 0},
		{"the code of the called one", "node/server.js:8", 0},
		{"the code of the called one", "site/index.php:9", 0},
		{"a helper that only this code calls", "rules.py:27", 0},
		{"a function inside it that it does not return", "node/server.js:17", 0},
		{"the code of the called one, whose returned function has no row", "node/server.js:27", 0},
		{"a helper that only this code calls, the same", "node/server.js:25", 0},
		{"the code of the called one, whose returned function has no row", "rules.py:89", 0},
		{"a helper that only this code calls, by the function entry of the called one", "rules.py:99", 0},
		{"a method of a base class", "rules.py:73", 0},
		{"the setup code of a mark, @guarded", "rules.py:38", 0},
		{"the function that a mark returns, @guarded", "rules.py:41", 2},
		{"a middleware that returns a function of its own", "rules.py:78", 0},
		{"the function that a middleware returns", "rules.py:81", 0},
		{"the setup code of a mark that is a call, @limited(\"c\")", "rules.py:50", 0},
		{"the mark that this call gives", "rules.py:53", 0},
		{"the function that this mark returns", "rules.py:56", 2},
		{"one of two that a called one returns", "rules.py:66", 0},
		{"one of two that a called one returns", "rules.py:67", 0},
	}, "runs": {
		{"a mark that returns the marked function", "marks.py:6", 0},
		{"a mark below it, its setup code", "marks.py:11", 0},
		{"a mark below it, what it returns", "marks.py:15", 2},
		{"a mark whose function returns one too, its setup code", "marks.py:22", 0},
		{"a mark whose function returns one too, that function", "marks.py:25", 2},
		{"a mark whose function returns one too, the further one, reached by the entry of that function", "marks.py:27", 0},
		{"a mark that is a call, below that one", "marks.py:37", 0},
		{"a mark that never uses the function below it", "marks.py:46", 2},
		{"the mark below that one, and an argument of a mark that returns a function", "marks.py:56", 0},
		{"the same, its setup code", "marks.py:53", 0},
		{"a mark whose function returns a named one", "marks.py:66", 2},
		{"that named one", "marks.py:69", 0},
		{"a mark that returns the result of a call", "marks.py:77", 0},
		{"a mark that returns the result of a call, the function in it", "marks.py:80", 0},
		{"a middleware that hands its function to a call and returns the result", "plain.py:7", 0},
		{"the function in that call", "plain.py:10", 0},
		{"a middleware that returns its function by a second name", "plain.py:16", 0},
		{"that function", "plain.py:19", 0},
		{"a middleware that returns a list with a function", "plain.py:26", 0},
		{"that function", "plain.py:27", 0},
		{"a called one that returns a function or nothing", "plain.py:33", 0},
		{"LIMIT: a middleware that returns the result of a call, by a plain line and as an argument of a mark", "plain.py:42", 4},
		{"a decorator", "node/server.ts:9", 0},
		{"the function in a decorator", "node/server.ts:11", 0},
		{"a decorator that is a call", "node/server.ts:14", 0},
		{"the function that this call returns", "node/server.ts:15", 0},
		{"a function in the arguments of a decorator", "node/server.ts:19", 2},
		{"an async function that is called", "node/server.ts:40", 0},
		{"what an awaited call returns", "node/server.ts:41", 2},
	}} {
		t.Run(capture, func(t *testing.T) {
			r, _ := captureCards(t, capture)
			recorded := map[string]bool{}
			for _, u := range r.Uses {
				recorded[fmt.Sprintf("%s:%d", u.Sink.Span.File, u.Sink.Span.StartLine)] = true
			}
			lines := map[string]string{}
			for _, p := range r.SharedCode.Places {
				lines[p.ID] = fmt.Sprintf("%s:%d", p.Location.File, p.Location.StartLine)
			}
			ties := map[string]int{}
			for _, c := range r.SharedCode.Cards {
				for _, id := range c.PlaceIDs {
					ties[lines[id]] = c.EntriesBySource["ties"]
				}
			}
			for _, tc := range places {
				if !recorded[tc.at] {
					t.Errorf("%s: no operation at %s", tc.row, tc.at)
				}
				if ties[tc.at] != tc.ties {
					t.Errorf("%s: %d routes behind %s, want %d", tc.row, ties[tc.at], tc.at, tc.ties)
				}
			}
		})
	}
	// NO, LIMIT (07 section 4): a callback handed to an object with routes has a card of its
	// own beside the middleware around it, by rule (b) of the block.
	_, cards := captureCards(t, "handed")
	apart := map[string][]int{}
	for _, c := range cards {
		if c.function == "note" || c.function == "function (no name) (app.py:17)" {
			apart[c.function] = c.lines
		}
	}
	if !maps.EqualFunc(apart, map[string][]int{"note": {16}, "function (no name) (app.py:17)": {17}}, slices.Equal) {
		t.Errorf("NO, LIMIT: a callback handed to an object with routes: cards %v", apart)
	}
}

// TestRule5BlockCards is 07.16 end to end: the scan of the fixture readers/blocks gives one
// card for a function with everything inside its callbacks, in JavaScript, TypeScript, Python
// and PHP: a middleware, a shared helper, a function whose only problems are in the callbacks
// of a driver, a returned function and a class method. Two functions that one setup function
// hands over are two functions, and so are two handlers of routes in one; a callback with no function around it is one, and so is a named
// function inside another that does not return it. A class that is handed over gives its routes
// to no method, and a method that is handed over beside it has its own (07.15).
func TestRule5BlockCards(t *testing.T) {
	r, got := captureCards(t, "blocks")
	want := []inlineCard{
		{"audit", []int{7, 8}, map[string]int{"roster": 2, "ties": 2}},
		{"hit", []int{14, 15}, map[string]int{"roster": 1, "ties": 2}},
		{"Guard.check", []int{26}, map[string]int{"roster": 1, "ties": 3}},
		{"readUser", []int{8, 9}, map[string]int{"roster": 2, "ties": 2}},
		{"audit", []int{11, 12}, map[string]int{"roster": 2}},
		{"function returned by limiter", []int{23, 24}, map[string]int{"roster": 1, "ties": 2}},
		{"function (no name) (node/server.js:32)", []int{32}, map[string]int{"roster": 1, "ties": 6}},
		{"function (no name) (node/server.js:33)", []int{33}, map[string]int{"roster": 1, "ties": 6}},
		{"Session.open", []int{42, 43, 44}, map[string]int{"roster": 2}},
		{"audit", []int{8, 9}, map[string]int{"roster": 2}},
		{"archive", []int{6, 7}, map[string]int{"roster": 3}},
		// Its own lambda and itself reach one problem together: it has one card, as any
		// problem that several entries reach, since it has no one entry to stay at.
		{"rebuild", []int{12}, map[string]int{"roster": 2}},
		{"audit", []int{8, 9, 11}, map[string]int{"roster": 2}},
	}
	if !slices.EqualFunc(got, want, func(a, b inlineCard) bool {
		return a.function == b.function && slices.Equal(a.lines, b.lines) && maps.Equal(a.sources, b.sources)
	}) {
		t.Fatalf("cards %v, want %v", got, want)
	}
	h, err := analysis.BuildHomes(r)
	if err != nil {
		t.Fatal(err)
	}
	// Each weakness on a card is a problem of its own, and the rest stays at its entry.
	stay := map[string]bool{}
	for i, home := range h.Of {
		u := r.Uses[h.Use[i]]
		if home.Kind == analysis.HomeEntry {
			stay[fmt.Sprintf("%s:%d", u.Sink.Span.File, u.Sink.Span.StartLine)] = true
		}
	}
	if !maps.Equal(stay, map[string]bool{"guard.py:18": true, "guard.py:31": true, "node/relay.js:17": true, "node/relay.js:18": true, "node/server.js:38": true, "node/server.js:53": true, "node/server.js:54": true}) {
		t.Errorf("at their entries: %v", stay)
	}
	raw, err := json.Marshal(reportpkg.SARIF(r))
	if err != nil {
		t.Fatal(err)
	}
	var sarif struct {
		Runs []struct {
			Results []struct {
				PartialFingerprints map[string]string
				Properties          map[string]any
			}
		}
	}
	if err := json.Unmarshal(raw, &sarif); err != nil {
		t.Fatal(err)
	}
	cardOf := map[string][]any{}
	for _, result := range sarif.Runs[0].Results {
		key := result.PartialFingerprints["zazzlesProblem/v1"]
		cardOf[key] = append(cardOf[key], result.Properties["scan.cardId"])
	}
	for _, c := range h.Cards {
		if places := len(c.Operations); len(c.Problems) != places {
			t.Errorf("%s: %d problems at %d places", c.FunctionName, len(c.Problems), places)
		}
		for _, p := range c.Problems {
			if got := cardOf[h.Problems[p].Key]; len(got) != 1 || got[0] != c.ID {
				t.Errorf("%s line %d: SARIF results on cards %v, want one on %s", c.FunctionName, h.Problems[p].StartLine, got, c.ID)
			}
		}
	}
}

// TestRule5BlockRepair repairs one of the two weaknesses of the JavaScript audit, the command
// in the callback, then the other, the query: the open one keeps its key and its status on the
// card, and the closed one is gone. Two routes reach both, so no entry is in their keys; the
// key of a problem that one entry reaches names that entry, whose ID follows its file.
func TestRule5BlockRepair(t *testing.T) {
	problems := func(edit func(string) string) map[int]string {
		dir := t.TempDir()
		copyTree(t, filepath.Join("testdata", "registrations", "readers", "blocks"), filepath.Join(dir, "blocks"))
		file := filepath.Join(dir, "blocks", "node", "server.js")
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		changed := edit(string(raw))
		if err := os.WriteFile(file, []byte(changed), 0o644); err != nil {
			t.Fatal(err)
		}
		wd, err := os.Getwd()
		if err != nil {
			t.Fatal(err)
		}
		r, err := analysis.ReadSaved(scanRegistrationFixture(t, dir, "blocks"))
		if err != nil {
			t.Fatal(err)
		}
		t.Chdir(wd)
		h, err := analysis.BuildHomes(r)
		if err != nil {
			t.Fatal(err)
		}
		out := map[int]string{}
		for _, c := range h.Cards {
			if c.FunctionName != "audit" || h.Problems[c.Problems[0]].File != "node/server.js" {
				continue
			}
			for _, p := range c.Problems {
				out[h.Problems[p].StartLine] = h.Problems[p].Key + " " + h.Problems[p].Worst.Key()
			}
		}
		return out
	}
	// Each repair keeps the length of its line, so that the other line stays where it is.
	const own, inside = `"SELECT id FROM users WHERE name = '" + req.query.user + "'"`, `"logger " + req.query.user`
	safe := func(line string) func(string) string {
		return func(s string) string {
			if strings.Count(s, line) != 1 {
				t.Fatalf("the fixture has no single %s", line)
			}
			return strings.Replace(s, line, `"`+strings.Repeat("x", len(line)-2)+`"`, 1)
		}
	}
	both := problems(func(s string) string { return s })
	if len(both) != 2 || both[11] == "" || both[12] == "" || both[11] == both[12] {
		t.Fatalf("problems of audit: %v", both)
	}
	if got := problems(safe(inside)); got[11] != both[11] || got[12] != "" {
		t.Errorf("after the repair in the callback: %v, want line 11 of %v", got, both)
	}
	if got := problems(safe(own)); got[12] != both[12] || got[11] != "" {
		t.Errorf("after the repair outside the callback: %v, want line 12 of %v", got, both)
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

// savedTies reads the entries of a saved row as a reader of the report does (design 2.4):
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
