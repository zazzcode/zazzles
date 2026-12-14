package codescan

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func locatorFixture(t *testing.T, id, framework, method, route, file string) report {
	t.Helper()
	var e entry
	if err := json.Unmarshal([]byte(`{"kind":"http","http":{}}`), &e); err != nil {
		t.Fatal(err)
	}
	e.ID = id
	e.HTTP.Framework, e.HTTP.Method, e.HTTP.Path = framework, method, route
	e.Location.Span.File = file
	if framework == "php" {
		e.HTTP.SourcePath = file
	}
	return report{Entries: []entry{e}, Registrations: []registration{{ID: "reg-" + id, EntryID: id, Origin: e.Location}}}
}

func TestLocatorKeys(t *testing.T) {
	for _, tc := range []struct{ framework, method, path, file string }{
		{"flask", "GET", "/hello", "app.py"},
		{"express", "POST", "/hello", "routes.js"},
		{"nextjs-pages", "GET", "/hello", "pages/hello.js"},
		{"php", "", "/hello.php", "hello.php"},
	} {
		t.Run(tc.framework, func(t *testing.T) {
			a := locatorFixture(t, "old", tc.framework, tc.method, tc.path, tc.file)
			b := locatorFixture(t, "fresh", tc.framework, tc.method, tc.path, tc.file)
			id, why := locateEntry("old", indexLocations(a), indexLocations(b))
			if str(id) != "fresh" || why != "" {
				t.Fatalf("lost post-edit hint: %v %s", id, why)
			}
		})
	}
}

func TestLocatorHolds(t *testing.T) {
	fixture := func(id string) report { return locatorFixture(t, id, "express", "GET", "/hello", "routes.js") }
	duplicate := func(r *report, file string) {
		d := fixture("other")
		d.Entries[0].Location.Span.File = file
		r.Entries = append(r.Entries, d.Entries...)
		r.Registrations = append(r.Registrations, d.Registrations...)
	}
	for _, tc := range []struct {
		name, reason string
		edit         func(a, b *report)
	}{
		{"missing", "entry_missing", func(a, b *report) { *b = report{} }},
		{"changed verb", "entry_missing", func(a, b *report) { b.Entries[0].HTTP.Method = "POST" }},
		{"changed path", "entry_missing", func(a, b *report) { b.Entries[0].HTTP.Path = "/changed" }},
		{"changed framework", "entry_missing", func(a, b *report) { b.Entries[0].HTTP.Framework = "other" }},
		{"changed registration file", "entry_missing", func(a, b *report) {
			b.Entries[0].Location.Span.File = "other.js"
			b.Registrations[0].Origin.Span.File = "other.js"
		}},
		{"no registration", "registration_unproved", func(a, b *report) { b.Registrations = nil }},
		{"mismatched origin", "registration_unproved", func(a, b *report) { b.Registrations[0].Origin.Span.File = "other.js" }},
		{"duplicate baseline", "entry_ambiguous", func(a, b *report) { duplicate(a, "routes.js") }},
		{"duplicate current", "entry_ambiguous", func(a, b *report) { duplicate(b, "routes.js") }},
		{"shared origin other handler", "entry_ambiguous", func(a, b *report) { duplicate(b, "other.js") }},
		{"multiple registrations", "entry_ambiguous", func(a, b *report) {
			r := b.Registrations[0]
			r.ID = "other"
			b.Registrations = append(b.Registrations, r)
		}},
		{"unsupported kind", "entry_unsupported", func(a, b *report) { a.Entries[0].Kind = "browser" }},
		{"absent method", "entry_unsupported", func(a, b *report) { a.Entries[0].HTTP.Method = "" }},
		{"missing framework", "entry_unsupported", func(a, b *report) { a.Entries[0].HTTP.Framework = "" }},
		{"php file conflict", "entry_unsupported", func(a, b *report) { *a = locatorFixture(t, "old", "php", "", "/other.php", "hello.php") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, b := fixture("old"), fixture("old")
			tc.edit(&a, &b)
			id, why := locateEntry("old", indexLocations(a), indexLocations(b))
			if id != nil || why != tc.reason {
				t.Fatalf("destination %q, hold %q, want %q", str(id), why, tc.reason)
			}
		})
	}
}

func TestLocatorCoverage(t *testing.T) {
	for _, tc := range []struct {
		name, why string
		change    func(*manifest)
	}{
		{"requested selector", "inventory_incomplete", func(m *manifest) { m.Scope.Requested.Entry = nonempty("example.js") }},
		{"applied family", "inventory_incomplete", func(m *manifest) { m.Scope.Applied.OnlyFamilies = []string{"example"} }},
		{"partial inventory", "inventory_incomplete", func(m *manifest) { m.Limits = append(m.Limits, "entry_inventory_unrecorded") }},
		{"acquisition exclusion", "inventory_incomplete", func(m *manifest) {
			m.Scope.Applied.Exclusions = append(m.Scope.Applied.Exclusions, Exclusion{Stage: "acquisition", Reason: "bounded_text_read"})
		}},
		{"missing judgment configuration", "inventory_incomplete", func(m *manifest) { m.Judgment = nil }},
		{"effective discovery", "inventory_incomplete", func(m *manifest) { m.Judgment.Discovery.Enabled = true }},
		{"discovery", "inventory_incomplete", func(m *manifest) { m.Scope.Requested.DiscoverRoutes = true }},
		{"runner drift", "runner_scope_changed", func(m *manifest) { m.Scope.Applied.Runners = []string{"python"} }},
		{"producer drift", "scanner_changed", func(m *manifest) { m.Producer.Binary = nonempty(strings.Repeat("d", 64)) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, b := comparisonFixtureCapture(t, "before"), comparisonFixtureCapture(t, "before")
			b.pin.RunID = nonempty("new")
			tc.change(b.manifest)
			rows, holds, err := locateEntries(a, b, new(budget))
			if err != nil || len(rows) != 2 || len(holds) != 1 || holds[0].Reason != tc.why {
				t.Fatalf("rows %d, holds %v, err %v", len(rows), holds, err)
			}
			for _, r := range rows {
				if r.Current != nil || len(r.WorkIDs) != 1 {
					t.Fatal("scope loss leaked hint or dropped obligation")
				}
			}
		})
	}
}

func TestLocatorBoundaries(t *testing.T) {
	a, b := comparisonFixtureCapture(t, "before"), comparisonFixtureCapture(t, "before")
	b.pin.RunID = nonempty("fresh")
	a.items[1].EntryID = a.items[0].EntryID
	rows, holds, err := locateEntries(a, b, new(budget))
	if err != nil || len(holds) != 0 || len(rows) != 2 {
		t.Fatalf("unexpected rows or holds %v %v", err, holds)
	}
	for _, row := range rows {
		if row.Original == a.items[0].EntryID {
			if len(row.WorkIDs) != 2 || !slices.IsSorted(row.WorkIDs) {
				t.Fatal("lost work or ordering")
			}
		} else if len(row.WorkIDs) != 0 || row.Current == nil {
			t.Fatal("entry without uses omitted")
		}
	}
	raw, err := encodeLocations(a.pin, b.pin, rows, nil, maxResponse)
	if err != nil || !strings.Contains(string(raw), `"work_ids":[]`) {
		t.Fatalf("missing empty work set %v", err)
	}
	if _, err := encodeLocations(a.pin, b.pin, rows, nil, len(raw)); err != nil {
		t.Fatal(err)
	}
	if partial, err := encodeLocations(a.pin, b.pin, rows, nil, len(raw)-1); err == nil || partial != nil {
		t.Fatal("one-over limit leaked partial output")
	}
	if _, _, err := locateEntries(a, b, &budget{references: maxReferences}); err == nil {
		t.Fatal("unbounded index")
	}
}

func TestLocatorFiveOriginalCallers(t *testing.T) {
	before, after := comparisonFixtureCapture(t, "before"), comparisonFixtureCapture(t, "before")
	after.pin.RunID = nonempty("current")
	for _, side := range []*boundCapture{&before, &after} {
		side.report = report{}
		side.items = nil
		side.manifest.Scope.Applied.SelectedEntries = []string{}
	}
	add := func(side *boundCapture, prefix, caller string) {
		id := prefix + caller
		fixture := locatorFixture(t, id, "flask", "GET", "/"+caller, "app.py")
		side.report.Entries = append(side.report.Entries, fixture.Entries...)
		side.report.Registrations = append(side.report.Registrations, fixture.Registrations...)
		side.items = append(side.items, Item{EntryID: id, WorkID: "work-" + id})
		scope := &side.manifest.Scope.Applied
		scope.SelectedEntries = append(scope.SelectedEntries, id)
		scope.EligibleEntries = scope.SelectedEntries
	}
	for _, name := range []string{"a", "b", "c", "d", "e"} {
		add(&before, "old-", name)
	}
	add(&after, "new-", "a")
	add(&after, "new-", "d")
	rows, holds, err := locateEntries(before, after, new(budget))
	if err != nil || len(rows) != 5 || len(holds) != 3 {
		t.Fatalf("rows %d, holds %v, err %v", len(rows), holds, err)
	}
	for _, row := range rows {
		if !slices.Equal(row.WorkIDs, []string{"work-" + row.Original}) {
			t.Fatalf("lost original work for %s", row.Original)
		}
		if row.Original == "old-a" || row.Original == "old-d" {
			if str(row.Current) != "new-"+strings.TrimPrefix(row.Original, "old-") {
				t.Fatalf("wrong destination for %s", row.Original)
			}
		} else if row.Current != nil || !slices.Contains(holds, Hold{row.Original, "entry_missing"}) {
			t.Fatalf("missing evidence for %s must hold", row.Original)
		}
	}
	// The same two entries in a selected-only result cannot demonstrate uniqueness.
	after.manifest.Scope.Applied.Entry = nonempty("app.py")
	rows, holds, err = locateEntries(before, after, new(budget))
	if err != nil || len(rows) != 5 || !slices.Equal(holds, []Hold{{"after", "inventory_incomplete"}}) {
		t.Fatalf("unexpected narrowed inventory: %v, %v", holds, err)
	}
	for _, row := range rows {
		if row.Current != nil {
			t.Fatal("scope reduction leaked a hint")
		}
	}
}
