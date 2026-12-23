package analysis

import (
	"fmt"
	"maps"
	"math/rand/v2"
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
		Runs: &def, Placement: placement, Limits: []string{}}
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

// TestRegistrationViewSources is 07.5 on the view: the entries behind a definition come
// from its rows' entry_ids and from a settling model answer only; the entries of its object
// are a count beside them.
func TestRegistrationViewSources(t *testing.T) {
	t.Run("own lines beside the same object", func(t *testing.T) {
		x := newViewFixture()
		routes := x.routes("r", 20)
		def := at("auth.js", 0, 100)
		app := x.object("app", 500, routes...)
		x.row(10, def, "", ObjectTieNone, routes[:3], nil)
		x.row(20, def, app, ObjectTieAll, nil, nil)
		d := x.definition(t, def)
		if len(d.OwnLines) != 3 || len(d.OnObject) != 17 || len(d.Behind) != 3 || d.CountSource() != CountSourceTies || len(d.Model) != 0 {
			t.Fatalf("own %d, on object %d, behind %d (%s), model %d", len(d.OwnLines), len(d.OnObject), len(d.Behind), d.CountSource(), len(d.Model))
		}
	})
	t.Run("a function entry handed to bus beside two routes and another function entry", func(t *testing.T) {
		for _, settled := range []bool{false, true} {
			x := newViewFixture()
			routes := x.routes("r", 2)
			def := at("audit.js", 0, 100)
			x.functionEntry("f-audit", def)
			x.functionEntry("f-other", at("other.js", 0, 50))
			bus := x.object("bus", 500, routes[0], routes[1], "f-other", "f-audit")
			var p *RegistrationPlacement
			if settled {
				p = model(PlacementRunsBefore, PlacementReachTheseEntries, nil)
			}
			x.row(10, def, bus, ObjectTieNotFunctions, nil, p)
			d := x.definition(t, def)
			want := 0
			if settled {
				want = 2
			}
			if len(d.OnObject) != 2 || len(d.Behind) != want || settled && d.CountSource() != CountSourceModel || !settled && d.CountSource() != "" {
				t.Fatalf("settled %v: on object %d, behind %v (%q)", settled, len(d.OnObject), d.Behind, d.CountSource())
			}
		}
	})
	t.Run("answers that settle nothing", func(t *testing.T) {
		for _, p := range []*RegistrationPlacement{
			model(PlacementRunsInsideHandlers, PlacementReachTheseEntries, nil), model(PlacementRunsUnmatched, PlacementReachTheseEntries, nil), model("is_the_handler", PlacementReachTheseEntries, nil),
			model("not_for_requests", PlacementReachTheseEntries, nil), model("cannot_tell", PlacementReachTheseEntries, nil),
			model(PlacementRunsBefore, "cannot_tell", nil),
			{Source: PlacementSourceReader, Runs: PlacementRunsBefore, Reach: PlacementReachTheseEntries},
		} {
			x := newViewFixture()
			routes := x.routes("r", 4)
			def := at("auth.js", 0, 100)
			x.row(10, def, x.object("app", 500, routes...), ObjectTieAll, nil, p)
			if d := x.definition(t, def); len(d.Behind) != 0 || len(d.OnObject) != 4 {
				t.Fatalf("%+v: behind %v, on object %d", *p, d.Behind, len(d.OnObject))
			}
		}
	})
}

// TestRule5ModelPlacements is 07.14 on the scanner's view: the members of a group by object,
// named object and folder, of the group's kind, present entries only, each once, less the
// row's own function entry; the objects handed to the row's object followed to the end. A
// function entry that a line hands over is a member like a route, also for a function
// entry's row; one without such a line, such as a script's, is in no folder group.
func TestRule5ModelPlacements(t *testing.T) {
	build := func(group *PlacementGroup, own bool) (*viewFixture, Location) {
		x := newViewFixture()
		a := x.routes("a", 3)
		b := x.routes("b", 2)
		c := x.routes("c", 2)
		for i, id := range c {
			x.r.Entries[slices.IndexFunc(x.r.Entries, func(e EntryPoint) bool { return e.ID == id })].Location.Span.File = fmt.Sprintf("apps/gateway/src/c%d.js", i)
		}
		def := at("edge.js", 0, 100)
		if own {
			x.functionEntry("f-own", def)
		}
		x.functionEntry("f-other", at("other.js", 0, 50))
		x.functionEntry("f-script", at("scripts/import.js", 0, 50))
		server := x.object("server", 500, append(slices.Clone(a), "f-other")...)
		router := x.object("router", 600, b...)
		admin := x.object("admin", 700, c...)
		x.handed(router, server)
		x.handed(admin, router)
		if group != nil && group.By == PlacementGroupNamedObject {
			group.ObjectID = &router
		}
		x.row(10, def, server, ObjectTieNone, nil, model(PlacementRunsBefore, PlacementReachGroup, group))
		return x, def
	}
	path := func(p string) *string { return &p }
	for _, tc := range []struct {
		name  string
		group PlacementGroup
		own   bool
		want  int
	}{
		{"object, followed to the end", PlacementGroup{By: PlacementGroupObject, Kind: "http"}, false, 7},
		{"object, function entries", PlacementGroup{By: PlacementGroupObject, Kind: FunctionEntryKind}, false, 1},
		{"object, function entries of a function entry's row", PlacementGroup{By: PlacementGroupObject, Kind: FunctionEntryKind}, true, 1},
		{"folder, function entries that a line hands over", PlacementGroup{By: PlacementGroupFolder, Path: path("."), Kind: FunctionEntryKind}, true, 1},
		{"folder, a script's function entry", PlacementGroup{By: PlacementGroupFolder, Path: path("scripts"), Kind: FunctionEntryKind}, true, 0},
		{"named object only", PlacementGroup{By: PlacementGroupNamedObject, Kind: "http"}, false, 2},
		{"folder", PlacementGroup{By: PlacementGroupFolder, Path: path("apps/gateway"), Kind: "http"}, false, 2},
		{"folder of the scan root", PlacementGroup{By: PlacementGroupFolder, Path: path("."), Kind: "http"}, true, 7},
		{"folder that is a prefix of a name only", PlacementGroup{By: PlacementGroupFolder, Path: path("apps/gate"), Kind: "http"}, false, 0},
	} {
		x, def := build(&tc.group, tc.own)
		d := x.definition(t, def)
		if len(d.Model) != tc.want || len(d.Behind) != tc.want {
			t.Errorf("%s: %d members %v, want %d", tc.name, len(d.Model), d.Model, tc.want)
		}
		// The count names the kind of its entries.
		if kinds := (map[string]int{tc.group.Kind: tc.want}); tc.want > 0 && !maps.Equal(d.Kinds, kinds) || tc.want == 0 && d.Kinds != nil {
			t.Errorf("%s: kinds %v, want %v", tc.name, d.Kinds, kinds)
		}
		for seed := range uint64(3) {
			rng := rand.New(rand.NewPCG(seed, 9))
			rng.Shuffle(len(x.r.Entries), func(i, j int) { x.r.Entries[i], x.r.Entries[j] = x.r.Entries[j], x.r.Entries[i] })
			rng.Shuffle(len(x.r.SharedCode.Objects), func(i, j int) {
				x.r.SharedCode.Objects[i], x.r.SharedCode.Objects[j] = x.r.SharedCode.Objects[j], x.r.SharedCode.Objects[i]
			})
			if again := x.definition(t, def); !slices.Equal(again.Model, d.Model) {
				t.Errorf("%s: shuffled members %v, were %v", tc.name, again.Model, d.Model)
			}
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
