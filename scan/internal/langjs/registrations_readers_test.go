package langjs

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// The fixtures of 06.6 are shared with the captures of scan/cli. express: two guards
// before the routes of the application, one on a router mounted after them, a middleware
// that guards nothing, and a route registered before every app.use. next: a root
// middleware whose matcher covers the admin route only.
const readerFixtures = "../../cli/testdata/registrations/readers"

func readerFixture(t *testing.T, name string) parse.Inventory {
	t.Helper()
	inv, err := testInventory(filepath.Join(readerFixtures, name))
	if err != nil {
		t.Fatal(err)
	}
	return inv
}

func registeredWith(t *testing.T, inv parse.Inventory, readers bool) (*analysis.AnalysisReport, *analysis.SharedCodeReport) {
	t.Helper()
	registrationReaders = readers
	defer func() { registrationReaders = true }()
	r, _, err := RunWithRegistrations(inv, "", nil, parse.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return r, analysis.SharedCode(r)
}

// savedTies are the entries a saved row is tied to (design 2.4): its entry_ids and the
// entries of its object that its object_tie reaches (no function entry in these fixtures).
func savedTies(s *analysis.SharedCodeReport, g analysis.Registration) []string {
	out := slices.Clone(g.EntryIDs)
	for i := range s.Objects {
		if g.ObjectID != nil && s.Objects[i].ID == *g.ObjectID {
			out = append(out, analysis.ObjectTieEntries(g.ObjectTie, &s.Objects[i], func(string) bool { return false })...)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func registeredRow(t *testing.T, s *analysis.SharedCodeReport, name string) analysis.Registration {
	t.Helper()
	for _, g := range s.Registrations {
		if g.Definition != nil && g.Definition.Name != nil && *g.Definition.Name == name {
			return g
		}
	}
	t.Fatalf("no row of %s", name)
	return analysis.Registration{}
}

func entryOf(t *testing.T, r *analysis.AnalysisReport, label string) string {
	t.Helper()
	for _, e := range r.Entries {
		if parse.EntryLabel(e) == label {
			return e.ID
		}
	}
	t.Fatalf("no entry %s", label)
	return ""
}

// TestRegistrationReaders is 06.6. With the readers of the last phase turned off, the
// Express fixture keeps every row and tie and loses only the placements and the entries
// that the readers add. With them on, the order and the reach through a mount equal what
// the access evidence already records. The Next.js project file gives one row of the site
// kind reader. The report itself, its stages and its access included, is the same either
// way.
func TestRegistrationReaders(t *testing.T) {
	inv := readerFixture(t, "express")
	rOff, off := registeredWith(t, inv, false)
	rOn, on := registeredWith(t, inv, true)
	a, _ := json.Marshal(rOff)
	b, _ := json.Marshal(rOn)
	if string(a) != string(b) {
		t.Error("the readers of the last phase changed the report")
	}
	if !slices.EqualFunc(off.Objects, on.Objects, func(x, y analysis.RegistrationObject) bool {
		p, _ := json.Marshal(x)
		q, _ := json.Marshal(y)
		return string(p) == string(q)
	}) {
		t.Error("the objects differ")
	}
	if len(off.Registrations) != len(on.Registrations) {
		t.Fatalf("%d rows without the readers, %d with them", len(off.Registrations), len(on.Registrations))
	}
	for i, g := range off.Registrations {
		h := on.Registrations[i]
		if g.ID != h.ID || g.Placement != nil {
			t.Errorf("row %s: off %s placement %v", h.ID, g.ID, g.Placement)
		}
		for _, id := range savedTies(off, g) {
			if !slices.Contains(savedTies(on, h), id) {
				t.Errorf("row %s: the tie to %s goes with the readers", h.ID, id)
			}
		}
	}

	// The access evidence of each route lists its chain in order: each item is a row
	// whose placement has that order and whose ties hold the route.
	for _, e := range rOn.Entries {
		if e.Access == nil {
			continue
		}
		k := 0
		for _, ev := range e.Access.Sources {
			if ev.Kind != "access_middleware" {
				continue
			}
			at := slices.IndexFunc(on.Registrations, func(g analysis.Registration) bool {
				return g.Placement != nil && within(ev.Span, g.Site.Span) && slices.Contains(savedTies(on, g), e.ID)
			})
			if at < 0 {
				t.Errorf("%s: %s in its access evidence has no row with a placement tied to it", parse.EntryLabel(e), ev.Text)
			} else if o := on.Registrations[at].Placement.Order; o != nil && *o != k {
				t.Errorf("%s: %s is item %d of the access evidence, order %d", parse.EntryLabel(e), ev.Text, k, *o)
			}
			k++
		}
	}
	stats, orders, early := entryOf(t, rOn, "/admin/stats"), entryOf(t, rOn, "/orders"), entryOf(t, rOn, "/early")
	for _, tc := range []struct {
		name, reach string
		order       int
		ties        []string
	}{
		// app.use(requireLogin) stands after /early: the reader records it for /orders
		// and, through the mount, for /admin/stats. Those are its entry_ids, which the
		// reader records every one of; /early stays on the object only (design 2.4).
		{"requireLogin", "these_entries", 0, []string{stats, orders, early}},
		{"adminOnly", "these_entries", 1, []string{stats}},
		{"rateLimit", "these_entries", 1, []string{orders}},
	} {
		g := registeredRow(t, on, tc.name)
		p := g.Placement
		if p == nil || p.Source != "reader" || p.Runs != "before_the_handler" || p.Reach != tc.reach || p.Group != nil || p.Order == nil || *p.Order != tc.order {
			t.Errorf("%s: placement %+v", tc.name, p)
		}
		for _, id := range tc.ties {
			if !slices.Contains(savedTies(on, g), id) {
				t.Errorf("%s: not tied to %s", tc.name, id)
			}
		}
	}
	if g := registeredRow(t, on, "requireLogin"); !slices.Contains(g.EntryIDs, stats) || slices.Contains(savedTies(off, registeredRow(t, off, "requireLogin")), stats) {
		t.Error("requireLogin: the reach through the mount is the further entry of the reader")
	}
	// With the readers on, a row's entry_ids are its own lines and the entries that the
	// reader records the line for, never the rest of its object: /early, before
	// app.use(requireLogin), stays a tie through app (object_tie), with no placement.
	want := []string{orders, stats}
	slices.Sort(want)
	if g := registeredRow(t, on, "requireLogin"); !slices.Equal(g.EntryIDs, want) || g.ObjectTie != analysis.ObjectTieAll {
		t.Errorf("requireLogin: entry_ids %v and object tie %s, want the two entries the reader records and the object's tie", g.EntryIDs, g.ObjectTie)
	}
	for _, g := range on.Registrations {
		if g.Placement != nil && g.Placement.Source == "reader" && g.Placement.Reach == "these_entries" && slices.Contains(g.EntryIDs, early) {
			t.Errorf("%s: the reader's reach lists /early, which no access evidence records", *g.Definition.Name)
		}
	}
	if g := registeredRow(t, on, "audit"); g.Placement != nil {
		t.Errorf("audit, which the access evidence does not record: %+v", g.Placement)
	}

	// Next.js: one row of the site kind reader for the project's middleware, tied to the
	// route its matcher covers; none without the readers.
	inv = readerFixture(t, "next")
	_, nextOff := registeredWith(t, inv, false)
	rNext, nextOn := registeredWith(t, inv, true)
	var readerRows []analysis.Registration
	for _, g := range nextOn.Registrations {
		if g.Site.Kind == analysis.RegistrationSiteReader {
			readerRows = append(readerRows, g)
		}
	}
	if len(readerRows) != 1 || len(nextOn.Registrations) != len(nextOff.Registrations)+1 {
		t.Fatalf("rows of the site kind reader %+v; %d rows with the readers, %d without", readerRows, len(nextOn.Registrations), len(nextOff.Registrations))
	}
	g := readerRows[0]
	admin := entryOf(t, rNext, "/api/admin")
	if g.Definition == nil || g.Definition.Span.File != "middleware.ts" || g.ObjectID != nil || !slices.Equal(g.EntryIDs, []string{admin}) ||
		g.Placement == nil || g.Placement.Source != "reader" || g.Placement.Reach != "these_entries" {
		t.Errorf("the row of middleware.ts: %+v", g)
	}
}
