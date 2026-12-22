package parse

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestRegistrationTiesWholeClassOrigin: a reader can record a whole class as the
// registration origin of each route of the class. A mark on one method is then no own line
// of the route of another method: a mark ties through the marks whose target holds the
// handler, and by a registration only when the mark holds the origin. A mark on the class
// holds both handlers and ties to both routes.
func TestRegistrationTiesWholeClassOrigin(t *testing.T) {
	span := func(file string, start, end int) analysis.Span {
		return analysis.Span{File: file, StartLine: start / 10, EndLine: end / 10, StartByte: start, EndByte: end}
	}
	class := span("c.ts", 0, 300)
	methodA := span("c.ts", 50, 100)
	bodyA, bodyB := span("c.ts", 60, 100), span("c.ts", 160, 200)
	classMark, markA := span("c.ts", 0, 10), span("c.ts", 40, 49)
	guardA, guardAll := span("g.ts", 0, 50), span("g.ts", 60, 100)
	r := &analysis.AnalysisReport{
		Entries:          []analysis.EntryPoint{{ID: "a", Kind: "http", HTTP: &analysis.HTTPEntryMetadata{Path: "/a"}}, {ID: "b", Kind: "http", HTTP: &analysis.HTTPEntryMetadata{Path: "/b"}}},
		Callables:        []analysis.Callable{{ID: "ca", Definition: analysis.Evidence{Span: bodyA}}, {ID: "cb", Definition: analysis.Evidence{Span: bodyB}}},
		DispatchBindings: []analysis.DispatchBinding{{EntryID: "a", CallableID: "ca"}, {EntryID: "b", CallableID: "cb"}},
		Registrations:    []analysis.EntryRegistration{{EntryID: "a", Origin: analysis.Evidence{Span: class}}, {EntryID: "b", Origin: analysis.Evidence{Span: class}}},
	}
	uses := &ValueUses{Uses: []ValueUse{
		{Definition: class, DefinitionKind: ValueClass, Site: SiteMark, HandedTo: HandedMark, Line: classMark, Receiver: "Guards", ReceiverPackage: true},
		{Definition: methodA, DefinitionKind: ValueMethod, Site: SiteMark, HandedTo: HandedMark, Line: markA, Receiver: "Guards", ReceiverPackage: true},
		{Definition: guardAll, DefinitionKind: ValueClass, Site: SiteValue, HandedTo: HandedMark, Line: classMark, Receiver: "Guards", ReceiverPackage: true},
		{Definition: guardA, DefinitionKind: ValueClass, Site: SiteValue, HandedTo: HandedMark, Line: markA, Receiver: "Guards", ReceiverPackage: true},
	}}
	g := CollectRegistrations(r, uses, RegistrationFacts{Called: func(_, _ analysis.Span) bool { return false }})
	got := map[analysis.Span][]int{}
	for _, row := range g.Rows {
		if row.Tie != TieOwnLine {
			t.Errorf("row %+v: tie %s", row.Line, row.Tie)
		}
		got[*row.Definition] = row.Tied
	}
	if len(g.Rows) != 2 || !slices.Equal(got[guardA], []int{0}) || !slices.Equal(got[guardAll], []int{0, 1}) {
		t.Fatalf("rows %+v", g.Rows)
	}
}

// TestRegistrationTiesMarkedDefinition (06 revision V1): a mark or a base on a definition
// ties at a mark line of an entry only when the definition holds the entry's handler. A
// mark that a reader keeps on a method beside the handler, at the line of the handler's
// own mark, gives that method no tie.
func TestRegistrationTiesMarkedDefinition(t *testing.T) {
	span := func(start, end int) analysis.Span {
		return analysis.Span{File: "c.ts", StartLine: start / 10, EndLine: end / 10, StartByte: start, EndByte: end}
	}
	handler, sibling, mark, origin := span(50, 100), span(150, 200), span(40, 49), span(30, 39)
	r := &analysis.AnalysisReport{
		Entries:          []analysis.EntryPoint{{ID: "a", Kind: "http", HTTP: &analysis.HTTPEntryMetadata{Path: "/a"}}},
		Callables:        []analysis.Callable{{ID: "ca", Definition: analysis.Evidence{Span: handler}}},
		DispatchBindings: []analysis.DispatchBinding{{EntryID: "a", CallableID: "ca"}},
		Registrations:    []analysis.EntryRegistration{{EntryID: "a", Origin: analysis.Evidence{Span: origin}}},
	}
	uses := &ValueUses{Uses: []ValueUse{
		{Definition: handler, DefinitionKind: ValueMethod, Site: SiteMark, HandedTo: HandedMark, Line: mark, Receiver: "bus", ReceiverAt: &origin},
		{Definition: sibling, DefinitionKind: ValueMethod, Site: SiteMark, HandedTo: HandedMark, Line: mark, Receiver: "bus", ReceiverAt: &origin},
	}}
	g := CollectRegistrations(r, uses, RegistrationFacts{Called: func(_, _ analysis.Span) bool { return false }})
	for _, row := range g.Rows {
		if *row.Definition == sibling && row.Tie == TieOwnLine {
			t.Fatalf("the sibling is tied by the handler's mark: %+v", row)
		}
	}
}
