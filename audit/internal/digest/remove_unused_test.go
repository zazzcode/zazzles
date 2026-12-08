package digest

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/usage"
)

// removeUnused is AC6's fixture: two not-found dependencies (one with its own bump, one whose
// private copy a refresh-set member also clears) sharing a copy, a referenced dependency
// sharing a copy with a removed one, an inconclusive one with a major move, one referenced
// only from scripts and one referenced on three surfaces.
func removeUnused(t *testing.T) *fixture {
	f := newFixture(t)
	f.confirm = &allConfirmed
	f.declare("zz-gone", "^1.0.0", "prod", "1.0.0")
	f.declare("zz-gone-too", "^2.0.0", "dev", "2.0.0")
	f.declare("zz-kept", "^3.0.0", "prod", "3.0.0")
	f.declare("zz-held", "^1.0.0", "dev", "1.0.0")
	f.declare("zz-tool", "^1.0.0", "dev", "1.0.0")
	f.declare("zz-multi", "^1.0.0", "prod", "1.0.0")
	f.affected(loc("zz-gone"), "zz-gone", "1.0.0", "prod", "high", "zz-gone")
	f.affected(loc("zz-gone/node_modules/zz-priv"), "zz-priv", "1.0.0", "prod", "critical", "zz-gone")
	f.affected(loc("zz-shared"), "zz-shared", "1.0.0", "prod", "moderate", "zz-gone", "zz-kept")
	f.affected(loc("zz-both"), "zz-both", "1.0.0", "dev", "high", "zz-gone", "zz-gone-too")
	f.affected(loc("zz-gone-too/node_modules/zz-tp"), "zz-tp", "1.0.0", "dev", "low", "zz-gone-too")
	f.affected(loc("zz-kept"), "zz-kept", "3.0.0", "prod", "high", "zz-kept")
	f.affected(loc("zz-held"), "zz-held", "1.0.0", "dev", "critical", "zz-held")
	f.affected(loc("zz-tool/node_modules/zz-tc"), "zz-tc", "1.0.0", "dev", "low", "zz-tool")
	f.affected(loc("zz-multi/node_modules/zz-mc"), "zz-mc", "1.0.0", "prod", "moderate", "zz-multi")
	f.rec("rec-gone", "zz-gone", "candidate-found", loc("zz-gone"), loc("zz-shared"))
	f.rec("rec-kept", "zz-kept", "candidate-found", loc("zz-kept"))
	f.rec("rec-held", "zz-held", "candidate-found", loc("zz-held"))
	f.rec("rec-too", "zz-gone-too", "candidate-found", loc("zz-gone-too/node_modules/zz-tp"))
	f.action("parent-upgrade", "zz-gone", loc("zz-gone"), "1.0.0", "1.0.5", "patch", "rec-gone")
	f.action("parent-upgrade", "zz-kept", loc("zz-kept"), "3.0.0", "3.1.0", "minor", "rec-kept")
	f.action("parent-upgrade", "zz-held", loc("zz-held"), "1.0.0", "2.0.0", "major", "rec-held")
	f.action("child-refresh", "zz-tp", loc("zz-gone-too/node_modules/zz-tp"), "1.0.0", "1.0.1", "patch", "rec-too")
	f.cover(loc("zz-gone"), loc("zz-shared"), loc("zz-kept"), loc("zz-held"), loc("zz-gone-too/node_modules/zz-tp"))
	f.usage = &usage.Result{Schema: usage.Schema, Confidence: usage.Confidence, Complete: true, Files: 12, Categories: usage.Categories,
		Dependencies: map[string]usage.DependencyResult{
			"zz-gone":     {Status: usage.StatusNotFound},
			"zz-gone-too": {Status: usage.StatusNotFound},
			"zz-kept": {Status: usage.StatusReferenced, Surfaces: map[string]usage.Surface{
				"code": {Count: 2, Files: 1, Where: []string{"src/a.js:1", "src/a.js:4"}, Categories: []string{"import"}}}},
			"zz-held": {Status: usage.StatusInconclusive, Guards: []string{usage.GuardMentionOnly, usage.GuardConventionLoaded},
				Mentions: []string{"README.md:3"}},
			"zz-tool": {Status: usage.StatusReferenced, Surfaces: map[string]usage.Surface{
				"scripts": {Count: 1, Files: 1, Where: []string{"package.json:5"}, Categories: []string{"bin"}}}},
			"zz-multi": {Status: usage.StatusReferenced, Surfaces: map[string]usage.Surface{
				"ci":     {Count: 1, Files: 1, Where: []string{".github/workflows/ci.yml:9"}, Categories: []string{"argument"}},
				"config": {Count: 2, Files: 2, Where: []string{"jest.config.js:2", "webpack.config.js:7"}, Categories: []string{"loader"}},
				"code":   {Count: 5, Files: 4, Where: []string{"src/a.js:2", "src/b.js:1", "src/c.js:9"}, Categories: []string{"import"}}}},
		}}
	return f
}

func TestDigestRemoveUnused(t *testing.T) {
	res := built(t, removeUnused(t).input())
	var got []string
	for _, r := range res.Records {
		if r.Order == nil {
			continue
		}
		got = append(got, r.ID+" "+r.Action.Class+" alone "+strconv.Itoa(*r.StandaloneClears)+" clears "+strconv.Itoa(r.Clears.Copies)+
			" open "+strconv.Itoa(*r.OpenAfter))
	}
	want := []string{
		"dep:package.json:zz-gone remove-unused alone 2 clears 2 open 7",
		"dep:package.json:zz-gone-too remove-unused alone 1 clears 2 open 5",
		"set:.:refresh refresh-in-range alone 1 clears 0 open 5",
		"dep:package.json:zz-kept bump alone 1 clears 1 open 4",
		"dep:package.json:zz-held major alone 1 clears 1 open 3",
		"dep:package.json:zz-multi none alone 0 clears 0 open 3",
		"dep:package.json:zz-tool none alone 0 clears 0 open 3",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("rows:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	records := byID(res.Records)
	gone := records["dep:package.json:zz-gone"]
	if gone.Basis != basisUsage || gone.Action.Target != "" || !slices.Equal(gone.Action.Commands, []string{"npm uninstall zz-gone"}) ||
		!gone.Action.ManifestEdit || gone.Usage.Status != usage.StatusNotFound || gone.Usage.Confidence != usage.Confidence ||
		gone.CodeChange == nil || gone.CodeChange.Hint != hintUnlikely || !slices.Equal(gone.CodeChange.Reasons, []string{"removal"}) {
		t.Errorf("zz-gone record: %+v %+v %+v", gone.Action, gone.Usage, gone.CodeChange)
	}
	if fb := gone.Fallback; fb == nil || fb.Class != ClassBump || fb.Target != "1.0.5" || fb.Change != "patch" ||
		!slices.Equal(fb.Commands, []string{"npm install zz-gone@1.0.5"}) {
		t.Errorf("zz-gone fallback: %+v", gone.Fallback)
	}
	if fb := records["dep:package.json:zz-gone-too"].Fallback; fb == nil || fb.Class != ClassRefresh || fb.CommandReason != commandNoClass {
		t.Errorf("zz-gone-too fallback: %+v", fb)
	}
	if gone.Leaves.Copies != 1 || gone.Leaves.ByReason[ReasonOwnActionRemoved] != 1 {
		t.Errorf("the copy zz-gone shares with zz-kept is cleared by the removal: %+v", gone.Leaves)
	}
	shared := records["res:.:shared:zz-shared"]
	if shared.Group == nil || shared.Group.ByReason[ReasonOwnActionRemoved] != 1 {
		t.Errorf("shared copy left: %+v", shared.Group)
	}
	held := records["dep:package.json:zz-held"]
	if !slices.Contains(held.Notes, NoteUsageInconclusive) || !slices.Equal(held.Usage.Guards, []string{"mention_only", "convention_loaded"}) ||
		held.CodeChange.Hint != hintLikely || !slices.Contains(held.CodeChange.Reasons, "usage_inconclusive") {
		t.Errorf("zz-held: notes %v usage %+v code change %+v", held.Notes, held.Usage, held.CodeChange)
	}
	if tool := records["dep:package.json:zz-tool"]; !slices.Contains(tool.Notes, NoteToolingOnly) {
		t.Errorf("zz-tool notes %v", tool.Notes)
	}
	if multi := records["dep:package.json:zz-multi"]; len(multi.Notes) != 0 || len(multi.Usage.Surfaces["code"].Where) != 3 ||
		len(multi.Usage.Surfaces["config"].Where) != 1 || len(multi.Usage.Surfaces["ci"].Where) != 1 || multi.Usage.Surfaces["code"].Count != 5 {
		t.Errorf("zz-multi: notes %v usage %+v", multi.Notes, multi.Usage)
	}
	// fallback changes no count: the totals equal a build without usage minus nothing.
	without := removeUnused(t)
	without.usage = nil
	plain := built(t, without.input())
	if len(plain.Records) == 0 || plain.Header.Projects[0].Affected != res.Header.Projects[0].Affected {
		t.Fatal("affected totals differ without usage")
	}
	md, _ := Render(res.Header, res.Records)
	text := string(md)
	for _, line := range []string{
		"| `dep:package.json:zz-gone` | `zz-gone` | `^1.0.0` | `1.0.0` | prod | no |",
		"| `dep:package.json:zz-held` | `zz-held` | `^1.0.0` | `1.0.0` | dev | ? |",
		"| `dep:package.json:zz-tool` | `zz-tool` | `^1.0.0` | `1.0.0` | dev | script |",
		"| `dep:package.json:zz-multi` | `zz-multi` | `^1.0.0` | `1.0.0` | prod | code |",
		"`npm uninstall zz-gone`. No reference found in any of 7 categories. If a reference is found: bump to `1.0.5` (`npm install zz-gone@1.0.5`).",
		"Used at `src/a.js:2` and 7 more.",
		"Usage inconclusive: `mention_only`, `convention_loaded`. Mentioned at `README.md:3`.",
		"- Usage scan: complete, 12 files, 7 categories.",
	} {
		if !strings.Contains(text, line) {
			t.Errorf("digest.md lacks %q", line)
		}
	}
	golden(t, "remove-unused", res)
}

// TestDigestRemovalRouteLimit: a project whose paths were cut by the route budget counts no
// copy as cleared by a removal.
func TestDigestRemovalRouteLimit(t *testing.T) {
	f := removeUnused(t)
	f.copies.Status, f.copies.Reasons, f.copies.Complete = "partial", []string{"route_limit"}, false
	res := built(t, f.input())
	for _, id := range []string{"dep:package.json:zz-gone", "dep:package.json:zz-gone-too"} {
		r := byID(res.Records)[id]
		if r.Action.Class != ClassRemove || *r.StandaloneClears != 0 || r.Clears.Copies != 0 {
			t.Errorf("%s: class %s alone %d clears %d", id, r.Action.Class, *r.StandaloneClears, r.Clears.Copies)
		}
	}
}
