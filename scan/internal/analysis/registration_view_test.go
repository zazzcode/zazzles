package analysis

import (
	"maps"
	"slices"
	"testing"
)

// viewFixture adds saved rows and objects to a home fixture.
type viewFixture struct {
	*homeFixture
}

func newViewFixture() *viewFixture {
	x := &viewFixture{newHomeFixture()}
	x.r.SharedCode = &SharedCodeReport{Version: SharedCodeRuleVersion, Places: []SharedPlace{}}
	return x
}

func at(file string, start, end int) Location {
	return Location{Span: Span{File: file, StartLine: 1 + start/10, EndLine: 1 + end/10, StartByte: start, EndByte: end}, SHA256: homeDigest}
}

// object adds an object with its roster and returns its ID.
func (x *viewFixture) object(label string, binding int, entries ...string) string {
	b := at("app.js", binding, binding+1)
	id := ObjectID(b.Span, homeDigest)
	x.r.SharedCode.Objects = append(x.r.SharedCode.Objects, RegistrationObject{ID: id, Label: &label, Binding: b, EntryIDs: sortedSet(entries),
		HandedTo: []ObjectHandedTo{}, PackageValues: PackageValues{Lines: []Location{}}})
	return id
}

// handed records that the object from is handed to the object to.
func (x *viewFixture) handed(from, to string) {
	for i := range x.r.SharedCode.Objects {
		if x.r.SharedCode.Objects[i].ID == from {
			x.r.SharedCode.Objects[i].HandedTo = append(x.r.SharedCode.Objects[i].HandedTo, ObjectHandedTo{ObjectID: to, Line: at("app.js", 900, 901)})
		}
	}
}

// row adds a row at site byte site, for the definition def, on object (or none).
func (x *viewFixture) row(site int, def Location, object, tie string, entries []string, placement *RegistrationPlacement) {
	g := Registration{SiteKind: RegistrationSiteValue, Site: at("app.js", site, site+1), Definition: def, ObjectTie: tie, EntryIDs: sortedSet(entries),
		Placement: placement, Limits: []string{}}
	if object != "" {
		g.ObjectID = &object
	}
	x.r.SharedCode.Registrations = append(x.r.SharedCode.Registrations, g)
}

func model(runs, reach string, group *PlacementGroup) *RegistrationPlacement {
	return &RegistrationPlacement{Source: PlacementSourceModel, Runs: runs, Reach: reach, Group: group}
}

// functionEntry adds an entry of the kind function whose function is the span def.
func (x *viewFixture) functionEntry(id string, def Location) {
	x.r.Entries = append(x.r.Entries, EntryPoint{ID: id, Kind: FunctionEntryKind, Location: Evidence{Span: def.Span, SHA256: homeDigest}})
}

func (x *viewFixture) definition(t *testing.T, def Location) RegisteredDefinition {
	t.Helper()
	v := BuildRegistrationView(x.r)
	for _, d := range v.Definitions {
		if d.Span == def.Span {
			return d
		}
	}
	t.Fatalf("no definition at %v", def.Span)
	return RegisteredDefinition{}
}

// TestRegistrationViewEntries is 07.5 on the view: the entries of a definition's own lines and
// the further ones on its object are two counts, without function entries, an object handed to
// it, and a second entry with the same name and line. No placement moves one.
func TestRegistrationViewEntries(t *testing.T) {
	root := "."
	for name, p := range map[string]*RegistrationPlacement{
		"no placement":            nil,
		"these entries":           model(PlacementRunsBefore, "these_entries", nil),
		"a group":                 model(PlacementRunsAfter, PlacementReachGroup, &PlacementGroup{By: "folder", Path: &root, Kind: "http"}),
		"unmatched requests only": model(PlacementRunsUnmatched, "these_entries", nil),
	} {
		x := newViewFixture()
		routes, admin := x.routes("r", 20), x.routes("a", 4)
		def := at("auth.js", 0, 100)
		x.functionEntry("f-own", def)
		x.functionEntry("f-other", at("other.js", 0, 50))
		app := x.object("app", 500, append(slices.Clone(routes), "f-own", "f-other")...)
		x.handed(x.object("admin", 600, append(admin, routes[0], routes[9])...), app)
		x.row(10, def, "", ObjectTieNone, append(slices.Clone(routes[:3]), "f-own"), nil)
		x.row(20, def, app, ObjectTieAll, nil, p)
		again := x.r.Entries[0]
		again.ID = "r-again"
		x.r.Entries = append(x.r.Entries, again)
		x.r.SharedCode.Objects[0].EntryIDs = sortedSet(append(x.r.SharedCode.Objects[0].EntryIDs, again.ID))
		d := x.definition(t, def)
		if !slices.Equal(d.OwnLines, routes[:3]) || len(d.OnObject) != 17 || !d.Tied {
			t.Errorf("%s: own lines %v, on the object %v", name, d.OwnLines, d.OnObject)
		}
		if !maps.Equal(d.Kinds, map[string]int{"http": 3}) {
			t.Errorf("%s: kinds %v", name, d.Kinds)
		}
	}
}

// TestRegistrationViewRecords: a record belongs to a registered definition when its sink lies
// inside the span in the same file and digest; its smallest definition is the method of a
// registered class, not the class.
func TestRegistrationViewRecords(t *testing.T) {
	x := newViewFixture()
	routes := x.routes("r", 2)
	class := at("guard.js", 0, 400)
	method := at("guard.js", 100, 200)
	x.row(10, class, "", ObjectTieNone, routes[:1], nil)
	x.row(20, method, "", ObjectTieNone, routes[1:], nil)
	inMethod := x.add(routes[0], op{file: "guard.js", line: 12, start: 120, end: 130}, "sql_injection", "needs_review")
	inClass := x.add(routes[0], op{file: "guard.js", line: 31, start: 300, end: 310}, "sql_injection", "confirmed_vulnerability")
	outside := x.add(routes[0], op{file: "guard.js", line: 45, start: 450, end: 460}, "sql_injection", "needs_review")
	other := x.add(routes[1], op{file: "guard.js", line: 12, start: 120, end: 130}, "sql_injection", "needs_review", func(u *CandidateUse, _ *Finding) {
		u.Sink.SHA256 = "b" + homeDigest[1:]
	})
	v := BuildRegistrationView(x.r)
	if len(v.Definitions) != 2 {
		t.Fatalf("definitions %d", len(v.Definitions))
	}
	c, m := v.Definitions[0], v.Definitions[1]
	if c.Span != class.Span || m.Span != method.Span {
		t.Fatal("definitions are not in file and byte order")
	}
	if v.In[inMethod] != 1 || v.In[inClass] != 0 || v.In[outside] != -1 || v.In[other] != -1 {
		t.Fatalf("smallest definitions %v", v.In)
	}
	if !slices.Equal(c.Records, []int{inMethod, inClass}) || !slices.Equal(m.Records, []int{inMethod}) {
		t.Fatalf("records class %v, method %v", c.Records, m.Records)
	}
	if c.Outcomes.Vulnerable != 1 || c.Outcomes.Review != 1 || m.Outcomes.Review != 1 || c.ID != FunctionID("guard.js", homeDigest, 0, 400) {
		t.Fatalf("outcomes class %+v, method %+v", c.Outcomes, m.Outcomes)
	}
}
