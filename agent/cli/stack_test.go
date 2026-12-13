package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/agent/internal/intake"
)

func TestStackChecksParentsAndReadback(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	repo := filepath.Join(dir, "project")
	if err := os.Mkdir(repo, 0700); err != nil {
		t.Fatal(err)
	}
	capture := frozenFixture(t, dir, repo)
	base := capture("1.0.0", true).Revision
	first := capture("1.1.0", false).Revision
	last := capture("1.2.0", false).Revision
	layer := func(parent, branch, from, to string) map[string]any {
		return map[string]any{"base": parent, "branch": branch, "base_sha": from, "head": to}
	}
	plan := map[string]any{"repository": "owner/app", "base": "main", "base_sha": base, "layers": []any{layer("main", "bumps", base, first), layer("bumps", "migration", first, last)}}
	check := func(ok bool) {
		t.Helper()
		_, err := execute([]string{"stack", repo, put(t, filepath.Join(dir, "plan.json"), plan)}, nil)
		if ok != (err == nil) {
			t.Fatalf("%v %v", plan, err)
		}
	}
	check(true)
	// Review-unit declarations decode on plan layers; unknown fields and
	// declarations on observed drafts stay rejected.
	top := plan["layers"].([]any)[1].(map[string]any)
	top["exception"] = map[string]any{"class": "atomic", "reason": "lock and manifest", "verification": "clean install"}
	check(true)
	top["size"] = 1
	check(false)
	delete(top, "size")
	delete(top, "exception")
	observed := func(id int, edge map[string]any) map[string]any {
		edge["number"] = id
		edge["repository"] = "owner/app"
		edge["head_repository"] = "owner/app"
		edge["draft"] = true
		edge["state"] = "open"
		return edge
	}
	a, b := observed(1, layer("main", "bumps", base, first)), observed(2, layer("bumps", "migration", first, last))
	plan["observed"] = []any{b, a}
	check(true)
	// An exception changes neither readback nor what an observed draft may carry.
	top["exception"] = map[string]any{"class": "atomic", "reason": "lock and manifest", "verification": "clean install"}
	check(true)
	b["exception"] = top["exception"]
	check(false)
	delete(b, "exception")
	plan["observed"] = []any{a}
	check(false)
	plan["observed"] = []any{b, a}
	delete(top, "exception")
	for key, value := range map[string]any{"number": 1, "repository": "wrong/app", "head_repository": "fork/app", "draft": false, "state": "closed", "base": "main", "head": first, "base_sha": base} {
		keep := b[key]
		b[key] = value
		check(false)
		b[key] = keep
	}
	plan["observed"] = []any{a}
	check(false)
	delete(plan, "observed")
	for _, bad := range []map[string]any{layer("main", "bumps", base, last), layer("missing", "migration", first, last), layer("bumps", "migration", base, last), layer("bumps", "migration", first, base), layer("bumps", "../bad", first, last), layer("bumps", "migration", first, first)} {
		plan["layers"] = []any{layer("main", "bumps", base, first), bad}
		check(false)
	}
}

func TestStackRejectsHiddenPrerequisiteAndTag(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	repo := filepath.Join(dir, "project")
	if err := os.Mkdir(repo, 0700); err != nil {
		t.Fatal(err)
	}
	capture := frozenFixture(t, dir, repo)
	base := capture("1.0.0", true).Revision
	first := capture("1.1.0", false).Revision
	last := capture("1.2.0", false).Revision
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("/usr/bin/git", args...)
		cmd.Dir = repo
		out, err := cmd.Output()
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(string(out))
	}
	sibling := git("commit-tree", git("rev-parse", last+"^{tree}"), "-p", base, "-m", "independent change")
	git("tag", "-a", "candidate", "-m", "annotated", first)
	tag := git("rev-parse", "refs/tags/candidate")
	edge := func(branch, head string) intake.PlanLayer {
		return intake.PlanLayer{Layer: intake.Layer{Base: "main", BaseSHA: base, Branch: branch, Head: head}}
	}
	for _, tc := range []struct {
		a, b  string
		valid bool
	}{{first, sibling, true}, {first, last, false}, {last, first, false}, {first, tag, false}} {
		p := intake.StackPlan{Repository: "owner/app", Base: "main", BaseSHA: base, Layers: []intake.PlanLayer{edge("a", tc.a), edge("b", tc.b)}}
		if _, err := intake.CheckStack(repo, p); (err == nil) != tc.valid {
			t.Errorf("heads %s %s: %v", tc.a, tc.b, err)
		}
	}
}
