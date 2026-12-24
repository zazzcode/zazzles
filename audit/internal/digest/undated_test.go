package digest

import (
	"slices"
	"strings"
	"testing"
)

// TestDigestUndatedDependencies: a row that installs a new package without a publish time names
// it in the record and in digest.md; other rows do not.
func TestDigestUndatedDependencies(t *testing.T) {
	f := projectedFixture(t, false)
	f.plan.Actions[len(f.plan.Actions)-1].UndatedDependencies = []string{"zz-d 1.0.0", "zz-a 1.2.0", "zz-c 1.0.0", "zz-b 1.0.0"}
	out := built(t, f.input())
	var noted []string
	for _, r := range out.Records {
		if slices.Contains(r.Notes, NoteDependencyUndated) {
			noted = append(noted, r.ID)
		}
	}
	if !slices.Equal(noted, []string{"dep:package.json:zz-runner"}) {
		t.Fatalf("noted %q", noted)
	}
	markdown, _ := Render(out.Header, out.Records)
	want := "Also installs `zz-a 1.2.0`, `zz-b 1.0.0`, `zz-c 1.0.0` and 1 more with an unknown publish time: check its age"
	if strings.Count(string(markdown), want) != 1 {
		t.Fatalf("want %q once in\n%s", want, markdown)
	}
}

// TestDigestUndatedRefreshStep: a refresh step names its new package without a publish time too.
func TestDigestUndatedRefreshStep(t *testing.T) {
	f := newFixture(t)
	f.confirm = &allConfirmed
	f.declare("zz-top", "^1.0.0", "prod", "1.0.0")
	f.node(loc("zz-top"), loc("zz-leaf"), "zz-leaf", "1.0.0", "^1.0.0")
	f.affected(loc("zz-leaf"), "zz-leaf", "1.0.0", "prod", "high", "zz-top")
	f.rec("rec-top", "zz-top", "unknown")
	refresh := step("refresh", "zz-leaf", loc("zz-leaf"), "1.0.0", "1.0.1", "patch")
	refresh.UndatedDependencies = []string{"zz-new 1.0.0"}
	f.remain(loc("zz-leaf"), "child_routes_unverified", refresh)
	out := built(t, f.input())
	markdown, _ := Render(out.Header, out.Records)
	if want := "Also installs `zz-new 1.0.0` with an unknown publish time"; strings.Count(string(markdown), want) != 1 {
		t.Fatalf("want %q once in\n%s", want, markdown)
	}
}
