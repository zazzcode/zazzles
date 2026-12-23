package parse

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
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

// TestRegistrationOfItsOwnInsideTheHandler: an origin inside the handler is a registration
// of the entry's own only when it stands in a mark on the handler. A mark on another
// definition written in the handler, and a line of the handler's body that hands the handler
// over, are the handler's code.
func TestRegistrationOfItsOwnInsideTheHandler(t *testing.T) {
	span := func(start, end int) analysis.Span {
		return analysis.Span{File: "a.php", StartLine: start / 10, EndLine: end / 10, StartByte: start, EndByte: end}
	}
	handler, inner, line, origin := span(0, 200), span(50, 150), span(60, 90), span(62, 80)
	for name, c := range map[string]struct {
		definition analysis.Span
		site       string
		own        bool
	}{
		"a mark on the handler":                   {handler, SiteMark, true},
		"a mark on a definition in the handler":   {inner, SiteMark, false},
		"a line of the body that hands it over":   {handler, SiteValue, false},
		"a function handed over in the same body": {inner, SiteValue, false},
	} {
		t.Run(name, func(t *testing.T) {
			r := &analysis.AnalysisReport{
				Entries:          []analysis.EntryPoint{{ID: "a", Kind: "http"}},
				Callables:        []analysis.Callable{{ID: "ca", Definition: analysis.Evidence{Span: handler}}},
				DispatchBindings: []analysis.DispatchBinding{{EntryID: "a", CallableID: "ca"}},
				Registrations:    []analysis.EntryRegistration{{EntryID: "a", Origin: analysis.Evidence{Span: origin}}},
			}
			uses := &ValueUses{Uses: []ValueUse{{Definition: c.definition, Site: c.site, Line: line}}}
			if got := registrationEntries(r, uses)[0].own; got != c.own {
				t.Errorf("own %v, want %v", got, c.own)
			}
		})
	}
}

// TestRegistrationBrowserOnly (06 revision V7): a row tied to browser entries only is not
// kept, and an untied row is not kept in a manifest unit whose entries are all browser
// entries; the unit of a server entry keeps its untied row. By entry kind and manifest unit
// only.
func TestRegistrationBrowserOnly(t *testing.T) {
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
		// the registrations of the two entries name their objects
		{Definition: clickHandler, DefinitionKind: ValueInline, Site: SiteInline, HandedTo: HandedCall, Line: clickOrigin, Value: clickHandler, Receiver: "el", ReceiverAt: &web},
		{Definition: routeHandler, DefinitionKind: ValueInline, Site: SiteInline, HandedTo: HandedCall, Line: routeOrigin, Value: routeHandler, Receiver: "app", ReceiverAt: &server},
		// tied by the same object, to the browser entry only, and to the route
		{Definition: track, DefinitionKind: ValueFunction, Site: SiteValue, HandedTo: HandedCall, Line: span("web/main.js", 200, 220), Value: span("web/main.js", 210, 215), Receiver: "el", ReceiverAt: &web},
		{Definition: audit, DefinitionKind: ValueFunction, Site: SiteValue, HandedTo: HandedCall, Line: span("server/app.js", 200, 220), Value: span("server/app.js", 210, 215), Receiver: "app", ReceiverAt: &server},
		// untied: on objects with no entry, one in each unit
		{Definition: track, DefinitionKind: ValueFunction, Site: SiteValue, HandedTo: HandedCall, Line: span("web/main.js", 300, 320), Value: span("web/main.js", 310, 315), Receiver: "feed", ReceiverAt: &webFeed},
		{Definition: audit, DefinitionKind: ValueFunction, Site: SiteValue, HandedTo: HandedCall, Line: span("server/app.js", 300, 320), Value: span("server/app.js", 310, 315), Receiver: "feed", ReceiverAt: &serverFeed},
	}}
	unit := func(file string) string { return file[:strings.Index(file, "/")] }
	g := CollectRegistrations(r, uses, RegistrationFacts{Called: func(_, _ analysis.Span) bool { return false }, Unit: unit})
	var got []string
	for _, row := range g.Rows {
		if *row.Definition == track || *row.Definition == audit {
			got = append(got, fmt.Sprintf("%s:%d %s", row.Line.File, row.Line.StartLine, row.Tie))
		}
	}
	slices.Sort(got)
	if want := []string{"server/app.js:21 same object", "server/app.js:31 none"}; !slices.Equal(got, want) {
		t.Fatalf("rows %q, want %q", got, want)
	}
}

// TestRegistrationBudget (06 revision V9): the budgets apply after the narrowing, tied rows
// first, then untied rows with an object, then full names in text, each in source order;
// per definition and per file; each cut is counted. The budget of the scan holds for the
// languages together (analysis.TestRegistrationScanBudgetMerged): one language keeps every
// untied row within the budgets of its files.
func TestRegistrationBudget(t *testing.T) {
	span := func(file string, line int) analysis.Span {
		return analysis.Span{File: file, StartLine: line, EndLine: line, StartByte: line * 100, EndByte: line*100 + 50}
	}
	var rows []RegistrationRow
	row := func(file string, line int, tie string, object bool, definition analysis.Span) {
		r := RegistrationRow{Definition: &definition, Line: span(file, line), Tie: tie}
		if object {
			at := span(file, 0)
			r.ObjectAt, r.Object = &at, "bus"
		}
		rows = append(rows, r)
	}
	// One file: a full name in text first in source order, 66 rows with an object, one tied
	// row last. The file keeps the tied row and 64 with an object.
	row("a.js", 1, TieNone, false, span("d.js", 1))
	for i := range 66 {
		row("a.js", 10+i, TieNone, true, span("d.js", 10+i))
	}
	row("a.js", 900, TieSameObject, true, span("d.js", 900))
	// One definition handed over 70 times, tied: 64 lines kept, the last kept counts 6.
	for i := range 70 {
		row("b.js", 10+i, TieSameObject, true, span("d.js", 2000))
	}
	// Nine files of 60 rows with an object and one of 5 full names: 609 untied rows in all,
	// past the scan's 512, and all kept by the language.
	for f := range 9 {
		for i := range 60 {
			row(fmt.Sprintf("c%d.js", f), 10+i, TieNone, true, span(fmt.Sprintf("e%d.js", f), 10+i))
		}
	}
	for i := range 5 {
		row("t.yaml", 10+i, TieNone, false, span("f.js", 10+i))
	}
	var out Registrations
	kept := budget(rows, &out)
	count := map[string]int{}
	for _, r := range kept {
		count[r.Line.File]++
		if r.LinesLeftOut > 0 && (r.LinesLeftOut != 6 || r.Line.StartLine != 73 || !slices.Contains(r.Limits, LimitLinesLeftOut)) {
			t.Errorf("lines left out %+v", r)
		}
	}
	// a.js: 1 tied + 64 with an object; b.js: 64 tied of one definition; c0..c8: 60 each;
	// t.yaml: 5.
	want := map[string]int{"a.js": 65, "b.js": 64, "c0.js": 60, "c1.js": 60, "c2.js": 60, "c3.js": 60, "c4.js": 60, "c5.js": 60, "c6.js": 60, "c7.js": 60, "c8.js": 60, "t.yaml": 5}
	if fmt.Sprint(count) != fmt.Sprint(want) {
		t.Errorf("kept by file %v, want %v", count, want)
	}
	// Cut: a.js 2 with an object and its full name.
	if out.UntiedLeftOut != 3 {
		t.Errorf("untied left out %d", out.UntiedLeftOut)
	}
	if !slices.IsSortedFunc(kept, func(a, b RegistrationRow) int { return compareSpan(a.Line, b.Line) }) {
		t.Error("kept rows are not in source order")
	}
}

// unsafePaths fail the readers' path rule (analysis.SafeInputPath): a colon, a backslash, a
// control character and bytes that are not UTF-8.
var unsafePaths = []string{"Dockerfile.web:prod", "Dockerfile.web\\prod", "Dockerfile.web\x01prod", "Dockerfile.web\xffprod"}

// TestFullNameLinesSafePaths (review pass 2 of PR 450): the full-name search reads only the
// configuration and deploy files whose paths pass the walk's path rule, as the walk does for
// its own records. A file that fails it gives no line and no digest.
func TestFullNameLinesSafePaths(t *testing.T) {
	root := t.TempDir()
	text := []byte("FROM python:3.12\nENV HOOK=myapp.hooks.trace_request\n")
	for _, name := range append([]string{"Dockerfile"}, unsafePaths...) {
		// A file system may refuse a name (bytes that are not UTF-8): the path is still listed.
		_ = os.WriteFile(filepath.Join(root, name), text, 0o644)
	}
	hook := analysis.Span{File: "myapp/hooks.py", StartLine: 1, EndLine: 2, StartByte: 0, EndByte: 40}
	var uses ValueUses
	inv := Inventory{Root: root, Config: unsafePaths[:2], Deploy: append([]string{"Dockerfile"}, unsafePaths[2:]...)}
	digests := AddFullNameLines(&uses, map[string]FullName{"myapp.hooks.trace_request": {At: hook, Kind: ValueFunction}}, inv)
	var files []string
	for _, u := range uses.Uses {
		files = append(files, u.Line.File)
	}
	if !slices.Equal(files, []string{"Dockerfile"}) {
		t.Errorf("lines in %q; want Dockerfile only", files)
	}
	if _, ok := digests["Dockerfile"]; !ok || len(digests) != 1 {
		t.Errorf("digests of %v; want Dockerfile only", slices.Sorted(func(yield func(string) bool) {
			for f := range digests {
				if !yield(f) {
					return
				}
			}
		}))
	}
}

// TestRegistrationPackageValuesSafePaths (review pass 3 of PR 450): a package value whose
// line fails the readers' path rule is neither counted nor kept, so it does not take one of
// the first lines of its object either.
func TestRegistrationPackageValuesSafePaths(t *testing.T) {
	bus := analysis.Span{File: "app/main.py", StartLine: 1, EndLine: 1, StartByte: 0, EndByte: 10}
	uses := &ValueUses{}
	for i := range 10 {
		file := unsafePaths[i%len(unsafePaths)]
		if i == 9 {
			file = "app/main.py"
		}
		line := analysis.Span{File: file, StartLine: i + 2, EndLine: i + 2, StartByte: i * 20, EndByte: i*20 + 10}
		uses.Values = append(uses.Values, CallValue{Kind: CallValuePackage, Value: line, Line: line, Receiver: "bus", ReceiverAt: &bus})
	}
	g := CollectRegistrations(&analysis.AnalysisReport{}, uses, RegistrationFacts{Called: func(_, _ analysis.Span) bool { return false }})
	if len(g.Objects) != 1 || g.Objects[0].PackageValues != 1 || len(g.Objects[0].PackageLines) != 1 || g.Objects[0].PackageLines[0].File != "app/main.py" {
		t.Fatalf("objects %+v; want bus with the one value of the safe file", g.Objects)
	}
}

// TestSavedRegistrationsSafePaths (review pass 2 of PR 450): every location that rule 4
// saves passes the readers' path rule, whatever source gave it. A row whose site or
// definition fails it, and an object whose binding fails it, give nothing, and neither does
// a row on that object; a line that hands an object over and a package line that fail it
// are left out. None is counted: the contract has no count for a line the readers could not
// check, so a package line left out leaves the total too, and its object keeps its rows
// (review pass 3).
func TestSavedRegistrationsSafePaths(t *testing.T) {
	span := func(file string, line int) analysis.Span {
		return analysis.Span{File: file, StartLine: line, EndLine: line, StartByte: line * 100, EndByte: line*100 + 50}
	}
	safe := "app/main.py"
	var g Registrations
	row := func(site, definition analysis.Span, object *analysis.Span) {
		g.Rows = append(g.Rows, RegistrationRow{Definition: &definition, DefinitionKind: ValueFunction, Site: SiteValue, Line: site, ObjectAt: object, Object: "bus", Tie: TieNone})
	}
	bus, cut, lonely := span(safe, 1), span(unsafePaths[0], 1), span(safe, 2)
	g.Objects = []RegistrationObject{
		{Name: "bus", At: bus, PackageValues: 2, PackageLines: []analysis.Span{span(safe, 3), span(unsafePaths[1], 3)},
			HandedTo: []HandedObject{{To: lonely, Line: span(safe, 4)}, {To: lonely, Line: span(unsafePaths[2], 4)}}},
		{Name: "cut", At: cut},
		{Name: "lonely", At: lonely, PackageValues: 1, PackageLines: []analysis.Span{span(unsafePaths[3], 5)}},
	}
	row(span(safe, 10), span(safe, 20), &bus)
	for _, p := range unsafePaths {
		row(span(p, 11), span(safe, 21), &bus) // the site fails the rule
		row(span(safe, 12), span(p, 22), &bus) // the definition fails it
	}
	row(span(safe, 13), span(safe, 23), &cut)    // the object fails it
	row(span(safe, 14), span(safe, 24), &lonely) // the object keeps no package line
	r := &analysis.AnalysisReport{}
	SavedRegistrations(r, g, RegistrationFacts{Digest: func(string) (string, bool) { return "ab", true }})
	saved := r.Registered
	var lines []int
	for _, g := range saved.Registrations {
		if g.Site.File != safe {
			t.Errorf("row in %q", g.Site.File)
		}
		lines = append(lines, g.Site.StartLine)
	}
	if !slices.Equal(lines, []int{10, 14}) {
		t.Errorf("rows at lines %v; want 10 and 14", lines)
	}
	if len(saved.Objects) != 2 {
		t.Fatalf("objects %+v; want bus and lonely", saved.Objects)
	}
	for _, o := range saved.Objects {
		switch o.Binding.Span {
		case bus:
			if len(o.PackageValues.Lines) != 1 || o.PackageValues.Lines[0].File != safe || o.PackageValues.Total != 1 || len(o.HandedTo) != 1 || o.HandedTo[0].Line.File != safe {
				t.Errorf("bus %+v; want one package line of one value and the safe handed_to line", o)
			}
		case lonely:
			if len(o.PackageValues.Lines) != 0 || o.PackageValues.Total != 0 {
				t.Errorf("lonely %+v; want no package value", o)
			}
		default:
			t.Errorf("object %+v", o)
		}
	}
	if saved.UntiedLeftOut != 0 || saved.UntiedWithoutObject != 0 {
		t.Errorf("counts %d, %d; want none", saved.UntiedLeftOut, saved.UntiedWithoutObject)
	}
}
