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
