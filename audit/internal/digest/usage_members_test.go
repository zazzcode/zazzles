package digest

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/usage"
)

// Two declarations of one package in two manifests share the project-wide count and status but
// each lists the samples of its own side first.
func TestDigestUsageSamplesFollowTheDeclaringManifest(t *testing.T) {
	f := newFixture(t)
	f.confirm = &allConfirmed
	f.declareIn("package.json", "zz-dep", "^1.0.0", "prod", "1.0.0", loc("zz-dep"))
	f.declareIn("member/package.json", "zz-dep", "^1.0.0", "prod", "1.0.0", "member/node_modules/zz-dep")
	c := f.affected(loc("zz-dep"), "zz-dep", "1.0.0", "prod", "high", "zz-dep")
	c.Paths = append(c.Paths, facts.Route{Manifest: "member/package.json", Name: "zz-dep", Range: "^1.0.0", Kind: "prod", Scope: "prod",
		Locations: []string{"member/node_modules/zz-dep", loc("zz-dep")}})
	f.usage = &usage.Result{Schema: usage.Schema, Confidence: usage.Confidence, Complete: true, Files: 6, Categories: usage.Categories,
		Dependencies: map[string]usage.DependencyResult{"zz-dep": {Status: usage.StatusReferenced,
			Surfaces: map[string]usage.Surface{"code": {Count: 6, Files: 6, Where: []string{"app/a.js:1", "app/b.js:1", "member/x.js:1"}}},
			Members:  map[string]map[string][]string{"member": {"code": {"member/x.js:1", "member/y.js:1", "member/z.js:1"}}}}}}
	records := byID(built(t, f.input()).Records)
	root, member := records["dep:package.json:zz-dep"], records["dep:member/package.json:zz-dep"]
	if root.Usage == nil || member.Usage == nil {
		t.Fatalf("records: %+v", records)
	}
	if got := root.Usage.Surfaces["code"].Where; !slices.Equal(got, []string{"app/a.js:1", "app/b.js:1", "member/x.js:1"}) {
		t.Fatalf("root samples %v", got)
	}
	if got := member.Usage.Surfaces["code"]; !slices.Equal(got.Where, []string{"member/x.js:1", "member/y.js:1", "member/z.js:1"}) || got.Count != 6 {
		t.Fatalf("member samples %+v", got)
	}
}
