package parse

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestRegistrationFileImporters is 06c.5, the fact alone: the importers that the reader gave, sorted
// and each once, with those of them that are files of tests. Only-tests needs an importer;
// without importers from the reader the lists are empty, never nil.
func TestRegistrationFileImporters(t *testing.T) {
	tests := map[string]bool{"tests/a.test.js": true, "tests/b.test.js": true}
	importers := map[string][]string{
		"support/fake.js": {"tests/b.test.js", "tests/a.test.js", "tests/b.test.js"},
		"lib/live.js":     {"tests/a.test.js", "main.js"},
	}
	s := fileImporters{test: func(f string) bool { return tests[f] }, importers: func(f string) []string { return importers[f] }}
	for file, want := range map[string]string{
		"support/fake.js": "[tests/a.test.js tests/b.test.js] [tests/a.test.js tests/b.test.js] true false",
		"lib/live.js":     "[main.js tests/a.test.js] [tests/a.test.js] false false",
		"main.js":         "[] [] false false",
	} {
		v := s.of(file)
		if got := fmt.Sprintf("%v %v %v %v", v.Files, v.Tests, v.OnlyTests(), v.FilesUnread); got != want || v.Files == nil || v.Tests == nil {
			t.Errorf("%s: %s, want %s", file, got, want)
		}
	}
	none := fileImporters{test: func(f string) bool { return tests[f] }, unread: true}
	if v := none.of("support/fake.js"); v.Files == nil || len(v.Files) != 0 || v.OnlyTests() || !v.FilesUnread {
		t.Errorf("without importers from the reader: %+v", v)
	}
}

// TestRegistrationCandidatesBrowser is 06c.1 and the sets of 06c section 4 for browser
// entries, on the data of TestRegistrationBrowserOnly: a line tied by its object to
// browser entries only is no candidate, an untied line in a manifest unit whose entries
// are all browser entries is none, and a browser entry is a member of no set.
func TestRegistrationCandidatesBrowser(t *testing.T) {
	span := func(file string, start, end int) analysis.Span {
		return analysis.Span{File: file, StartLine: start/10 + 1, EndLine: end/10 + 1, StartByte: start, EndByte: end}
	}
	clickHandler, clickOrigin := span("web/main.js", 50, 100), span("web/main.js", 30, 110)
	routeHandler, routeOrigin := span("server/app.js", 50, 100), span("server/app.js", 30, 110)
	web, server := span("web/main.js", 0, 10), span("server/app.js", 0, 10)
	webFeed, serverFeed := span("web/main.js", 11, 20), span("server/app.js", 11, 20)
	track, audit := span("web/track.js", 0, 20), span("server/audit.js", 0, 20)
	r := &analysis.AnalysisReport{
		Entries: []analysis.EntryPoint{
			{ID: "click", Kind: browserEntryKind, Location: analysis.Evidence{Span: clickOrigin}},
			{ID: "route", Kind: "http", HTTP: &analysis.HTTPEntryMetadata{Path: "/a"}, Location: analysis.Evidence{Span: routeOrigin}},
		},
		Callables:        []analysis.Callable{{ID: "c1", Definition: analysis.Evidence{Span: clickHandler}}, {ID: "c2", Definition: analysis.Evidence{Span: routeHandler}}},
		DispatchBindings: []analysis.DispatchBinding{{EntryID: "click", CallableID: "c1"}, {EntryID: "route", CallableID: "c2"}},
		Registrations:    []analysis.EntryRegistration{{EntryID: "click", Origin: analysis.Evidence{Span: clickOrigin}}, {EntryID: "route", Origin: analysis.Evidence{Span: routeOrigin}}},
	}
	uses := &ValueUses{Uses: []ValueUse{
		{Definition: clickHandler, DefinitionKind: ValueInline, Site: SiteInline, HandedTo: HandedCall, Line: clickOrigin, Value: clickHandler, Receiver: "el", ReceiverAt: &web},
		{Definition: routeHandler, DefinitionKind: ValueInline, Site: SiteInline, HandedTo: HandedCall, Line: routeOrigin, Value: routeHandler, Receiver: "app", ReceiverAt: &server},
		{Definition: track, DefinitionKind: ValueFunction, Site: SiteValue, HandedTo: HandedCall, Line: span("web/main.js", 200, 220), Value: span("web/main.js", 210, 215), Receiver: "el", ReceiverAt: &web},
		{Definition: audit, DefinitionKind: ValueFunction, Site: SiteValue, HandedTo: HandedCall, Line: span("server/app.js", 200, 220), Value: span("server/app.js", 210, 215), Receiver: "app", ReceiverAt: &server},
		{Definition: track, DefinitionKind: ValueFunction, Site: SiteValue, HandedTo: HandedCall, Line: span("web/main.js", 300, 320), Value: span("web/main.js", 310, 315), Receiver: "feed", ReceiverAt: &webFeed},
		{Definition: audit, DefinitionKind: ValueFunction, Site: SiteValue, HandedTo: HandedCall, Line: span("server/app.js", 300, 320), Value: span("server/app.js", 310, 315), Receiver: "feed", ReceiverAt: &serverFeed},
	}}
	unit := func(file string) string { return file[:strings.Index(file, "/")] }
	g := CollectRegistrations(r, uses, RegistrationFacts{Called: func(_, _ analysis.Span) bool { return false }, Unit: unit})
	var got []string
	for _, c := range g.CollectedCandidates {
		s := fmt.Sprintf("%s:%d", c.Row.Line.File, c.Row.Line.StartLine)
		for _, set := range c.Sets {
			s += fmt.Sprintf(" %s:%s:%s%v", set.By, set.Path, set.Kind, set.Entries)
		}
		got = append(got, s)
	}
	slices.Sort(got)
	// Entry 1 is the route; entry 0, the browser entry, is in no set, the root's included.
	want := []string{"server/app.js:21 object::http[1]", "server/app.js:31 named_object::http[1]"}
	if !slices.Equal(got, want) {
		t.Fatalf("candidates %q, want %q", got, want)
	}
}

// TestRegistrationSavedCandidatesLocationRule is the location rule of 06c section 4: a candidate whose
// line, definition or object lies in a file without a digest is left out, a set of a named
// object in such a file or of a folder outside the scan root is left out of its candidate,
// and a line that a reader placed is left out. The rest is kept with its digests.
func TestRegistrationSavedCandidatesLocationRule(t *testing.T) {
	at := func(file string, line int) analysis.Span {
		return analysis.Span{File: file, StartLine: line, EndLine: line, StartByte: line * 10, EndByte: line*10 + 5}
	}
	ptr := func(s analysis.Span) *analysis.Span { return &s }
	row := func(line analysis.Span, definition analysis.Span, object *analysis.Span) RegistrationRow {
		return RegistrationRow{Definition: &definition, DefinitionKind: ValueFunction, Site: SiteValue, Line: line, Tie: TieNone, ObjectAt: object}
	}
	sets := []EntrySet{
		{By: analysis.EntrySetNamedObject, Object: ptr(at("app.js", 1)), Kind: "http", Entries: []int{0}},
		{By: analysis.EntrySetNamedObject, Object: ptr(at("gone.js", 1)), Kind: "http", Entries: []int{0}},
		{By: analysis.EntrySetFolder, Path: "../up", Kind: "http", Entries: []int{0}},
		{By: analysis.EntrySetFolder, Path: ".", Kind: "http", Entries: []int{0}},
	}
	g := Registrations{
		Rows: []RegistrationRow{{Definition: ptr(at("hooks.js", 1)), Line: at("app.js", 9), Placement: &analysis.RegistrationPlacement{}}},
		CollectedCandidates: []RegistrationCandidate{
			{Row: row(at("app.js", 5), at("hooks.js", 1), nil), Sets: sets},
			{Row: row(at("gone.js", 5), at("hooks.js", 1), nil)},                  // the line has no digest
			{Row: row(at("app.js", 6), at("gone.js", 1), nil)},                    // the definition has none
			{Row: row(at("app.js", 7), at("hooks.js", 1), ptr(at("gone.js", 2)))}, // the object has none
			{Row: row(at("app.js", 9), at("hooks.js", 1), nil)},                   // a reader placed the line
		},
	}
	digest := func(file string) (string, bool) { return "sha-" + file, file != "gone.js" }
	ids := func(indexes []int) []string { return []string{"e0"} }
	got := savedCandidates(g, digest, func(analysis.Span) *string { return nil }, ids)
	if len(got) != 1 || got[0].Site.Span != at("app.js", 5) || got[0].Site.SHA256 != "sha-app.js" || got[0].Definition.SHA256 != "sha-hooks.js" {
		t.Fatalf("candidates %+v, want the one of app.js:5 with its digests", got)
	}
	var kept []string
	for _, s := range got[0].Sets {
		where := ""
		if s.Path != nil {
			where = *s.Path
		}
		kept = append(kept, s.By+":"+where)
	}
	if want := []string{"named_object:", "folder:."}; !slices.Equal(kept, want) {
		t.Errorf("sets %q, want %q", kept, want)
	}
}
