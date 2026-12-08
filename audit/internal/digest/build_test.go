package digest

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

// twoControllers is AC1's graph: two declared dependencies, a shared child, a private child
// each, a runtime move, an unknown-status copy and one copy left with a replace step.
func twoControllers(t *testing.T) *fixture {
	f := newFixture(t)
	f.declare("zz-ctl-a", "^1.0.0", "prod", "1.0.0")
	f.declare("zz-ctl-b", "^2.0.0", "dev", "2.0.0")
	f.affected(loc("zz-shared"), "zz-shared", "1.0.0", "prod", "high", "zz-ctl-a", "zz-ctl-b")
	f.affected(loc("zz-ctl-a/node_modules/zz-priv-a"), "zz-priv-a", "1.0.0", "prod", "critical", "zz-ctl-a")
	f.affected(loc("zz-ctl-b/node_modules/zz-priv-b"), "zz-priv-b", "1.0.0", "dev", "moderate", "zz-ctl-b")
	f.affected(loc("zz-ctl-b/node_modules/zz-left-b"), "zz-left-b", "1.0.0", "dev", "low", "zz-ctl-b")
	f.unknownCopy(loc("zz-unk"), "zz-unk", "1.0.0")
	f.runtime("", "24.x")
	f.rec("rec-a", "zz-ctl-a", "candidate-found", loc("zz-ctl-a/node_modules/zz-priv-a"), loc("zz-shared"))
	f.rec("rec-b", "zz-ctl-b", "unknown")
	f.action("parent-upgrade", "zz-ctl-a", loc("zz-ctl-a"), "1.0.0", "1.2.0", "minor", "rec-a")
	f.action("child-refresh", "zz-priv-a", loc("zz-ctl-a/node_modules/zz-priv-a"), "1.0.0", "1.0.5", "patch", "rec-a")
	f.action("child-refresh", "zz-shared", loc("zz-shared"), "1.0.0", "1.0.3", "patch", "rec-a")
	f.cover(loc("zz-ctl-a/node_modules/zz-priv-a"), loc("zz-shared"))
	f.remain(loc("zz-ctl-b/node_modules/zz-left-b"), "no_clearing_release",
		facts.RecommendationStep{Action: "replace", Package: "zz-left-b", Location: loc("zz-ctl-b/node_modules/zz-left-b"), Reason: "no_clearing_release"})
	f.remain(loc("zz-ctl-b/node_modules/zz-priv-b"), "range_excludes",
		step("parent-upgrade", "zz-ctl-b", loc("zz-ctl-b"), "2.0.0", "3.0.0", "major"))
	return f
}

func TestDigestTwoControllersSharedChild(t *testing.T) {
	res := built(t, twoControllers(t).input())
	var got []string
	for _, r := range res.Records {
		line := r.Kind + " " + r.ID
		if r.Action != nil {
			line += " " + r.Action.Class + " " + r.Action.Target
		}
		if r.Order != nil {
			line += " #" + strconv.Itoa(*r.Order)
		}
		got = append(got, line)
	}
	want := []string{
		"runtime rt:.:node runtime-prerequisite 24.x #1",
		"set set:.:refresh refresh-in-range  #2",
		"dependency dep:package.json:zz-ctl-b major 3.0.0 #3",
		"dependency dep:package.json:zz-ctl-a parent-led 1.2.0 #4",
		"package pkg:.:refresh:zz-priv-a refresh-in-range 1.0.5",
		"package pkg:.:refresh:zz-shared refresh-in-range 1.0.3",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("records:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	records := byID(res.Records)
	b, a, set := records["dep:package.json:zz-ctl-b"], records["dep:package.json:zz-ctl-a"], records["set:.:refresh"]
	if *set.StandaloneClears != 2 || set.Clears.Copies != 2 || *set.OpenAfter != 2 {
		t.Errorf("set: alone %d clears %d open %d", *set.StandaloneClears, set.Clears.Copies, *set.OpenAfter)
	}
	if b.Basis != basisStep || b.Clears.Copies != 1 || b.Leaves.Copies != 1 || b.Leaves.ByReason["no_clearing_release"] != 1 || *b.OpenAfter != 1 {
		t.Errorf("zz-ctl-b: %+v %+v", b.Clears, b.Leaves)
	}
	if len(b.Residual) != 1 || b.Residual[0].ID != "dep:package.json:zz-ctl-b#no_clearing_release" || b.Residual[0].Route.Class != ClassReplace ||
		!slices.Contains(b.Notes, NotePartialReplace) {
		t.Errorf("zz-ctl-b residual: %+v notes %v", b.Residual, b.Notes)
	}
	if *a.StandaloneClears != 2 || a.Clears.Copies != 0 || a.Leaves.Copies != 0 || a.Basis != basisPlan {
		t.Errorf("zz-ctl-a: alone %d clears %d leaves %d", *a.StandaloneClears, a.Clears.Copies, a.Leaves.Copies)
	}
	if res.Header.Projects[0].Unknown != 1 {
		t.Errorf("unknown copies %d", res.Header.Projects[0].Unknown)
	}
	md, _ := Render(res.Header, res.Records)
	text := string(md)
	for _, want := range []string{"Copies of unknown status: 1.", "| `dep:package.json:zz-ctl-b#no_clearing_release` |",
		"4 affected copies in 1 project: 2 production, 2 development.", "`Leaves` is what stays open after every row."} {
		if !strings.Contains(text, want) {
			t.Errorf("digest.md lacks %q", want)
		}
	}
	if strings.Contains(text, "zz-unk") {
		t.Error("the unknown-status copy is counted in digest.md")
	}
	golden(t, "two-controllers", res)
}
