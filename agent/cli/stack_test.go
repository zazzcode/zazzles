package cli

import (
	"os"
	"path/filepath"
	"testing"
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
