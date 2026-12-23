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
				g.ObjectID, g.ObjectTie, g.EntryIDs, g.Limits = nil, analysis.ObjectTieNone, []string{}, []string{}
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
	for _, capture := range []string{"js", "py", "php", "express", "next", "functions", "inline", "blocks", "handed", "pages"} {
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
		invalid("definition in a file without a digest", set(spare, "registrations", byObject, "definition")),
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
	valid, invalid5 := rule5Cases(t, set)
	c.Valid = append(c.Valid, valid...)
	c.Invalid = append(c.Invalid, invalid5...)
	return c
}

// rule5Cases are the cases of rule 5 (07.12, 07.14): a placement of any kind leaves the places
// and cards of a report as they are, and a card holds the entries that reach its places. A
// card for a function that only a registration gives entries is refused.
func rule5Cases(t *testing.T, set func(any, ...any) registrationEdit) (valid, invalid []registrationMutation) {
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
	placed := func(name string, value map[string]any) registrationEdit {
		return set(value, "registrations", row(name), "placement")
	}
	group := func(by string, path any) map[string]any {
		return map[string]any{"by": by, "object_id": nil, "path": path, "kind": "http"}
	}
	py5 := func(name string, edits ...registrationEdit) registrationMutation {
		return registrationMutation{Name: "rule 5: " + name, Capture: "py", Edits: edits}
	}
	audit := placed("audit_request", model("before_the_handler", "these_entries", nil))
	valid = []registrationMutation{
		py5("a model answer before these entries gives no card", audit),
		py5("a model answer for the folder group of the scan root gives no card", placed("rate_limit", model("after_the_handler", "group", group("folder", ".")))),
		py5("model answers for two functions give no card", audit, placed("rate_limit", model("before_the_handler", "group", group("object", nil)))),
		py5("a model answer called inside the handlers gives no card", placed("audit_request", model("called_inside_handlers", "these_entries", nil))),
		py5("a model answer for unmatched requests gives no card", placed("audit_request", model("answers_unmatched_requests", "these_entries", nil))),
		{Name: "rule 5: one card per function", Capture: "functions"},
		{Name: "rule 5: functions written in the call", Capture: "inline"},
		{Name: "rule 5: a callback on the card of the function around it", Capture: "blocks"},
		{Name: "rule 5: no entry from a registration", Capture: "handed"},
		{Name: "rule 5: a function of an included page that its own function entry reaches too", Capture: "pages"},
	}
	placedCard := forgedCard(t, set, "a card for a function that a model answer places before its object's routes", "py", "audit_request")
	placedCard.Edits = append([]registrationEdit{audit}, placedCard.Edits...)
	// alone is a place of a function that one entry reaches, listed without a card.
	alone := forgedCard(t, set, "a place that one entry reaches on no card", "functions", "archive")
	alone.Edits = alone.Edits[:1]
	invalid = []registrationMutation{
		placedCard,
		alone,
		{Name: "rule 5: a function of an included page that its own function entry reaches too, on no card", Capture: "pages",
			Edits: []registrationEdit{set([]any{}, "cards")}},
		forgedCard(t, set, "a card for a function that only its object ties", "py", "audit_request"),
		forgedCard(t, set, "a card for a function that the lines of its routes name", "functions", "check_token"),
		forgedCard(t, set, "a card for a helper of a registered function", "functions", "read_session"),
		forgedCard(t, set, "a card for a method of a class that is handed over", "blocks", "Guard.export"),
		forgedCard(t, set, "a card for a function that a called one returns", "blocks", "hit"),
		forgedCard(t, set, "a card for a function without a name that a line hands over", "inline", "function (no name) (node/server.js:5)"),
		forgedCard(t, set, "a card for the function that the call of a line returns", "handed", "mark"),
		forgedCard(t, set, "a card for a function that another one drops", "handed", "screen"),
	}
	for _, runs := range []string{"called_inside_handlers", "answers_unmatched_requests"} {
		reader := model(runs, "these_entries", nil)
		reader["source"] = "reader"
		invalid = append(invalid, py5("a placement "+runs+" from a reader", placed("audit_request", reader)))
	}
	return valid, slices.Concat(invalid, functionCardCases(t, set), inlineCardCases(t, set), blockCardCases(t, set))
}

// forgedCard is a capture with a card for a function that has none, as a reader that counted
// the entries of a registration would write it: the places of its operations, each with the
// entries that reach it, and the card that holds them.
func forgedCard(t *testing.T, set func(any, ...any) registrationEdit, name, capture, function string) registrationMutation {
	t.Helper()
	r, err := analysis.ReadSaved(registrationCaptureBytes(t, capture))
	if err != nil {
		t.Fatal(err)
	}
	n := slices.IndexFunc(r.Functions, func(f analysis.EnclosingFunction) bool { return f.Name == function })
	if n < 0 {
		t.Fatalf("the capture %s has no row of %s", capture, function)
	}
	status := map[string]string{}
	for _, f := range r.Findings {
		status[f.UseID] = f.Status
	}
	card := analysis.SharedCard{ID: analysis.CardID(r.Functions[n].ID, ""), FunctionID: r.Functions[n].ID}
	places := slices.Clone(r.SharedCode.Places)
	for _, u := range r.Uses {
		if u.FunctionID != card.FunctionID || status[u.ID] == "" {
			continue
		}
		p := analysis.SharedPlace{ID: analysis.SharedPlaceID(analysis.SharedRoleOperation, u.Sink.Span, u.Sink.SHA256), Role: analysis.SharedRoleOperation,
			EvidenceKind: u.Sink.Kind, Location: u.Sink.Span, SHA256: u.Sink.SHA256, Title: analysis.SharedTitle(u.Sink.Text), SiblingsWithout: []string{},
			Entries: []analysis.SharedPlaceEntry{{EntryID: u.EntryID, UseIDs: []string{u.ID}, Statuses: []string{status[u.ID]}}}}
		if slices.Contains(card.PlaceIDs, p.ID) {
			t.Fatalf("%s: two uses at %s:%d", function, p.Location.File, p.Location.StartLine)
		}
		p.Counts = analysis.SharedCountsOf(p.Entries, status)
		card.PlaceIDs, places = append(card.PlaceIDs, p.ID), append(places, p)
	}
	if len(card.PlaceIDs) == 0 || slices.ContainsFunc(r.SharedCode.Cards, func(c analysis.SharedCard) bool { return c.ID == card.ID }) {
		t.Fatalf("%s of the capture %s: %d operations, or a card of its own", function, capture, len(card.PlaceIDs))
	}
	slices.Sort(card.PlaceIDs)
	analysis.SortSharedPlaces(places)
	cards := append(slices.Clone(r.SharedCode.Cards), card)
	slices.SortFunc(cards, func(a, b analysis.SharedCard) int { return strings.Compare(a.ID, b.ID) })
	return registrationMutation{Name: "rule 5: " + name, Capture: capture, Edits: []registrationEdit{set(places, "places"), set(cards, "cards")}}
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
	lookup := at["lookup"]
	saved := r.SharedCode.Cards
	without := func(n int) []analysis.SharedCard { return slices.Delete(slices.Clone(saved), n, n+1) }
	one := func(name string, edits ...registrationEdit) registrationMutation {
		return registrationMutation{Name: "rule 5: " + name, Capture: "functions", Edits: edits}
	}
	split := saved[lookup]
	split.PlaceIDs = split.PlaceIDs[:1]
	// alone puts one place of the function on a card of its own, as rule 4 did for a line
	// without a function.
	alone := analysis.SharedCard{ID: analysis.CardID("", saved[lookup].PlaceIDs[1]), PlaceIDs: saved[lookup].PlaceIDs[1:]}
	two := without(lookup)
	two = append(two, split, alone)
	slices.SortFunc(two, func(a, b analysis.SharedCard) int { return strings.Compare(a.ID, b.ID) })
	return []registrationMutation{
		one("a place of one entry left off the card of its function", set(split.PlaceIDs, "cards", lookup, "place_ids")),
		one("a place of a function on a card of its own", set(two, "cards")),
		one("a function that two entries reach without a card", set(without(lookup), "cards")),
	}
}

// TestRule5FunctionCards is 07.15 end to end: the scan of the fixture readers/functions gives
// a card to the one function that two routes reach, with both of its operations, and none to
// the registered functions, their helper, the method or the returned function: their problems
// stay at their own function entries, as that of a function that one route reaches does. The
// key of a problem that one entry reaches is the same on a card and at its entry.
func TestRule5FunctionCards(t *testing.T) {
	r, at := functionCards(t)
	places := map[string]analysis.SharedPlace{}
	for _, p := range r.SharedCode.Places {
		places[p.ID] = p
	}
	lookup, ok := at["lookup"]
	if !ok || len(at) != 1 || len(r.SharedCode.Cards) != 1 {
		t.Fatalf("cards of %v, want one of lookup", at)
	}
	var lines []int
	for _, id := range r.SharedCode.Cards[lookup].PlaceIDs {
		lines = append(lines, places[id].Location.StartLine)
		if len(places[id].Entries) != 1 {
			t.Errorf("a place of lookup with %d entries, want each line reached by one", len(places[id].Entries))
		}
	}
	if slices.Sort(lines); !slices.Equal(lines, []int{6, 7}) {
		t.Errorf("lookup: lines %v", lines)
	}
	h, err := analysis.BuildHomes(r)
	if err != nil {
		t.Fatal(err)
	}
	for i, home := range h.Of {
		u, p := r.Uses[h.Use[i]], h.Problems[h.ProblemOf[i]]
		if lookup := u.Sink.Span.File == "store.py" && u.Sink.Span.StartLine < 10; !lookup && home != (analysis.Home{Kind: analysis.HomeEntry, ID: u.EntryID}) || lookup && home.Kind != analysis.HomeCard {
			t.Errorf("%s:%d is at %v", u.Sink.Span.File, u.Sink.Span.StartLine, home)
		}
		if key := analysis.ProblemKey(p.File, p.StartByte, p.EndByte, p.Type, u.EntryID); p.Key != key || len(p.Callers) != 1 {
			t.Errorf("%s:%d: key %s, want the key at its entry %s", p.File, p.StartLine, p.Key, key)
		}
	}
}

// inlineCard is a card: its function by its label, the lines of its operations and the number
// of distinct entries that reach them.
type inlineCard struct {
	function string
	lines    []int
	entries  int
}

func sameCard(a, b inlineCard) bool {
	return a.function == b.function && slices.Equal(a.lines, b.lines) && a.entries == b.entries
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
		card, entries := inlineCard{function: rows[c.FunctionID].Name}, map[string]bool{}
		for _, id := range c.PlaceIDs {
			card.lines = append(card.lines, places[id].Location.StartLine)
			for _, e := range places[id].Entries {
				entries[e.EntryID] = true
			}
		}
		card.entries = len(entries)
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
	n := slices.IndexFunc(saved, func(c analysis.SharedCard) bool { return len(c.PlaceIDs) == 2 })
	if n < 0 {
		t.Fatal("no card with two operations of one function without a name")
	}
	card := saved[n]
	lines := slices.Delete(slices.Clone(saved), n, n+1)
	for _, id := range card.PlaceIDs {
		lines = append(lines, analysis.SharedCard{ID: analysis.CardID("", id), PlaceIDs: []string{id}})
	}
	slices.SortFunc(lines, func(a, b analysis.SharedCard) int { return strings.Compare(a.ID, b.ID) })
	return []registrationMutation{
		{Name: "rule 5: one card for each line of a function without a name", Capture: "inline", Edits: []registrationEdit{set(lines, "cards")}},
		{Name: "rule 5: a line of a function without a name left off its card", Capture: "inline", Edits: []registrationEdit{set(card.PlaceIDs[:1], "cards", n, "place_ids")}},
	}
}

// TestRule5InlineFunctionCards is 07.15 for functions without a name, written in the call that
// registers them (contract 02 section 4): in JavaScript, TypeScript, Python and PHP the two
// operations of one such function name its one row, and two functions on one line have a row
// each under one label. The one that two routes reach has a card with both operations; the
// problems of the others stay at their function's own entry, which has the same label. Each
// problem of one entry has the key of that entry.
func TestRule5InlineFunctionCards(t *testing.T) {
	r, got := inlineCards(t)
	want := []inlineCard{{"function (no name) (site/index.php:6)", []int{7, 8}, 2}}
	if !slices.EqualFunc(got, want, sameCard) {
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
	stay := map[string]int{}
	for i, home := range h.Of {
		if home.Kind == analysis.HomeEntry {
			if entries[home.ID].Kind != "function" {
				continue
			}
			stay[entries[home.ID].Name+" "+r.Uses[h.Use[i]].FunctionID]++
		}
	}
	apart := map[string][]int{}
	for at, n := range stay {
		name, _, _ := strings.Cut(at, " fn:v1:")
		apart[name] = append(apart[name], n)
	}
	if !maps.EqualFunc(apart, map[string][]int{"function (no name) (api/app.py:16)": {2}, "function (no name) (node/server.js:5)": {2},
		"function (no name) (node/server.js:12)": {1, 1}, "function (no name) (web/server.ts:6)": {2}}, slices.Equal) {
		t.Errorf("problems at the entry of each function: %v", apart)
	}
	for _, p := range h.Problems {
		if len(p.Callers) == 1 && p.Key != analysis.ProblemKey(p.File, p.StartByte, p.EndByte, p.Type, p.Callers[0].EntryID) {
			t.Errorf("%s:%d: key %s is not the key at its entry", p.File, p.StartLine, p.Key)
		}
	}
	// The page and the text print the label as the entry does, without the parentheses of a call.
	var page, text bytes.Buffer
	p, err := reportpkg.PrepareSaved(r)
	if err != nil {
		t.Fatal(err)
	}
	if err := reportpkg.HTMLPrepared(&page, p, nil); err != nil {
		t.Fatal(err)
	}
	reportpkg.TextPrepared(&text, p)
	if !strings.Contains(page.String(), `<span class="source">Registered function</span><span class="signature">function (no name) (site/index.php:6)<`) ||
		!strings.Contains(text.String(), `place Registered function "function (no name) (site/index.php:6)" card=`) ||
		strings.Contains(page.String()+text.String(), ":6)()") {
		t.Error("the page or the text does not print the label of a function without a name")
	}
}

// blockCardCases are the forged cards of blocks (07.16) that both readers refuse.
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
	audit, callback, session := row("audit", 6), row("function (no name) (guard.py:8)", 8), row("Session.open", 41)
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
	alone := analysis.SharedCard{ID: analysis.CardID(callback.ID, ""), FunctionID: callback.ID, PlaceIDs: []string{place(8, "guard.py")}}
	// swapped has a place of audit on the card of Session.open and one of Session.open on that
	// of audit: each card keeps its number of places.
	swapped := slices.Clone(saved)
	swapped[at].PlaceIDs = []string{place(7, "guard.py"), place(42, session.Span.File)}
	swapped[card(session.ID)].PlaceIDs = []string{place(8, "guard.py"), place(43, session.Span.File), place(44, session.Span.File)}
	slices.Sort(swapped[at].PlaceIDs)
	slices.Sort(swapped[card(session.ID)].PlaceIDs)
	return []registrationMutation{
		one("a callback on a card of its own beside the function around it", sorted(append(split, alone)...)),
		one("a callback left off the card of the function around it", set([]string{place(7, "guard.py")}, "cards", at, "place_ids")),
		one("a place on the card of another function, and one of that function in its stead", sorted(swapped...)),
		one("the places of a method that two entries reach on no card", sorted(slices.Delete(slices.Clone(saved), card(session.ID), card(session.ID)+1)...)),
	}
}

// TestRule5HandedOver is the short rule of contract 07 section 4, end to end: no registration
// gives an entry to a card. In the fixture readers/handed the lines of routes and of an object
// hand over functions, the results of calls, marks and classes. The three cards are those of
// functions that traces of two entries reach; every other problem is at the entry that reaches
// it, which for a function that no route's trace reaches is the function's own entry.
func TestRule5HandedOver(t *testing.T) {
	r, cards := captureCards(t, "handed")
	if want := []inlineCard{
		{"function (no name) (app.py:18)", []int{18}, 2},
		{"make", []int{36, 36}, 2},
		{"function returned by limiter", []int{10}, 3},
	}; !slices.EqualFunc(cards, want, sameCard) {
		t.Errorf("cards %+v, want %+v", cards, want)
	}
	h, err := analysis.BuildHomes(r)
	if err != nil {
		t.Fatal(err)
	}
	kinds, onCard := map[string]string{}, map[string]bool{"app.py:18": true, "node/server.js:36": true, "site/index.php:10": true}
	for _, e := range r.Entries {
		kinds[e.ID] = e.Kind
	}
	at := map[string]string{}
	for i, home := range h.Of {
		u := r.Uses[h.Use[i]]
		line := fmt.Sprintf("%s:%d", u.Sink.Span.File, u.Sink.Span.StartLine)
		if at[line] = kinds[u.EntryID]; onCard[line] != (home.Kind == analysis.HomeCard) || !onCard[line] && home.ID != u.EntryID {
			t.Errorf("%s of the entry %s is at %v", line, u.EntryID, home)
		}
	}
	for name, tc := range map[string]struct{ line, kind string }{
		"a middleware": {"rules.py:10", "function"},
		"code that runs once, its result handed over":       {"rules.py:16", "function"},
		"a helper of the function that a call returns":      {"rules.py:30", "function"},
		"a decorator, its own code":                         {"rules.py:36", "function"},
		"a decorator, the function that it returns":         {"rules.py:39", "function"},
		"one of two returned functions":                     {"rules.py:64", "function"},
		"a method of a class that is handed over":           {"rules.py:71", "function"},
		"handed over, and returns a function beside it":     {"rules.py:102", "function"},
		"handed over, and returns a list of functions":      {"rules.py:107", "function"},
		"given to a function that drops it, in a call":      {"rules.py:133", "function"},
		"given to a function that drops it, in a mark":      {"rules.py:137", "function"},
		"given to a function that drops it, by a new name":  {"rules.py:141", "function"},
		"a mark that runs once, called by one other route":  {"rules.py:149", "http"},
		"a JavaScript call whose result a route hands over": {"node/server.js:9", "function"},
	} {
		if at[tc.line] != tc.kind {
			t.Errorf("%s: %s is shown at an entry of the kind %q, want %q", name, tc.line, at[tc.line], tc.kind)
		}
	}
}

// TestRule5BlockCards is 07.16 end to end: the scan of the fixture readers/blocks gives one
// card for a function with everything inside its callbacks, in JavaScript, TypeScript, Python
// and PHP: a middleware, a shared helper and a class method. A function that only a registration gives routes has none,
// and its problems stay at its own entry: a returned function, a method that is handed over
// alone or by its class, each of two functions that one setup function hands over,
// and a middleware whose only problems are in the callbacks of a driver.
func TestRule5BlockCards(t *testing.T) {
	r, got := captureCards(t, "blocks")
	want := []inlineCard{
		{"audit", []int{7, 8}, 2},
		{"audit", []int{11, 12}, 2},
		{"Session.open", []int{42, 43, 44}, 2},
		{"audit", []int{8, 9}, 2},
		{"archive", []int{6, 7}, 3},
		// Its own lambda and itself reach one problem together: it has one card, as any
		// problem that several entries reach, since it has no one entry to stay at.
		{"rebuild", []int{12}, 2},
		{"audit", []int{8, 9, 11}, 2},
	}
	if !slices.EqualFunc(got, want, sameCard) {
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
	if !maps.Equal(stay, map[string]bool{"guard.py:14": true, "guard.py:15": true, "guard.py:18": true, "guard.py:26": true, "guard.py:31": true, "node/relay.js:8": true, "node/relay.js:9": true,
		"node/relay.js:17": true, "node/relay.js:18": true, "node/server.js:23": true, "node/server.js:24": true, "node/server.js:32": true, "node/server.js:33": true, "node/server.js:38": true,
		"node/server.js:53": true, "node/server.js:54": true}) {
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
