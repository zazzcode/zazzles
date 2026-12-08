package facts

import (
	"maps"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func TestStableCopyIDs(t *testing.T) {
	project := flaggedProject("a", "1.0.0", "<=2.0.0")
	project.Dir = "apps/web"
	project.Libraries = append(project.Libraries, model.Library{Name: "p", Version: "1.0.0", Scope: "prod",
		Advisories: []model.Advisory{{IDs: []string{"tool-p"}, Affected: "<=2.0.0"}}})
	graph := func(version string) Graph {
		return Graph{Nodes: map[string]Node{
			"node_modules/a":      {Name: "a", Version: version},
			"node_modules/b":      {Name: "a", Version: version},
			"node_modules/q":      {Name: "q", Version: "1.0.0"},
			"node_modules/q/n/a":  {Name: "a", Version: version},
			"node_modules/p1":     {Name: "p", Version: "1.0.0"},
			"node_modules/p2":     {Name: "p", Version: "1.0.0"},
			"node_modules/orphan": {Name: "a", Version: version},
		}, Edges: []Edge{
			{To: "node_modules/a", Name: "a", Range: "^1.0.0", Kind: "prod", Manifest: "package.json"},
			// An alias: the parent's name for the dependency is b, the package is a.
			{To: "node_modules/b", Name: "b", Range: "npm:a@1.0.0", Kind: "prod", Manifest: "package.json"},
			{To: "node_modules/q", Name: "q", Range: "1.0.0", Kind: "prod", Manifest: "package.json"},
			{From: "node_modules/q", To: "node_modules/q/n/a", Name: "a", Range: "*", Kind: "prod"},
			// Two declarations of p that resolve to different copies share an anchor.
			{To: "node_modules/p1", Name: "p", Range: "1.0.0", Kind: "prod", Manifest: "package.json"},
			{To: "node_modules/p2", Name: "p", Range: "1.0.0", Kind: "optional", Manifest: "package.json"},
		}}
	}
	first := Assess(graph("1.0.0"), project, "all", nil, fixtureMatch)
	anchors := map[string]Copy{}
	for _, c := range first.Copies {
		anchors[c.Location] = c
	}
	want := map[string]struct {
		anchor   string
		fallback bool
	}{
		"node_modules/a":      {"apps/web/package.json>a", false},
		"node_modules/b":      {"apps/web/package.json>b", false},
		"node_modules/q/n/a":  {"apps/web/package.json>q>a", false},
		"node_modules/p1":     {"apps/web/package.json>p#node_modules/p1", true},
		"node_modules/p2":     {"apps/web/package.json>p#node_modules/p2", true},
		"node_modules/orphan": {"unattributed>node_modules/orphan", true},
	}
	if !slices.Equal(slices.Sorted(maps.Keys(anchors)), slices.Sorted(maps.Keys(want))) {
		t.Fatalf("copies %v", slices.Sorted(maps.Keys(anchors)))
	}
	ids := map[string]bool{}
	for location, expected := range want {
		c := anchors[location]
		if c.Anchor != expected.anchor || c.AnchorFallback != expected.fallback {
			t.Errorf("%s: anchor %q fallback %v, want %q %v", location, c.Anchor, c.AnchorFallback, expected.anchor, expected.fallback)
		}
		if c.ID != CopyID("apps/web", "npm", c.Anchor, 10) || len(c.ID) != 12 || ids[c.ID] {
			t.Errorf("%s: ID %q is not the unique 10-digit hash of its anchor", location, c.ID)
		}
		ids[c.ID] = true
	}
	// Equal across runs and across an upgrade of every copy of a.
	for _, again := range []ProjectCopies{Assess(graph("1.0.0"), project, "all", nil, fixtureMatch), Assess(graph("1.5.0"), project, "all", nil, fixtureMatch)} {
		for i, c := range again.Copies {
			if c.ID != first.Copies[i].ID || c.Anchor != first.Copies[i].Anchor {
				t.Errorf("%s changed ID: %s -> %s", c.Location, first.Copies[i].ID, c.ID)
			}
		}
	}
	// Copies whose 10-digit IDs collide both use 16 digits; the others keep 10.
	copies := []Copy{{Anchor: "x"}, {Anchor: "y"}, {Anchor: "z"}}
	assignIDs(copies, func(anchor string, digits int) string {
		if digits == 10 && anchor != "z" {
			return "c-0000000000"
		}
		return CopyID(".", "npm", anchor, digits)
	})
	if copies[0].ID != CopyID(".", "npm", "x", 16) || copies[1].ID != CopyID(".", "npm", "y", 16) || copies[2].ID != CopyID(".", "npm", "z", 10) {
		t.Fatalf("collision handling: %+v", copies)
	}
}
