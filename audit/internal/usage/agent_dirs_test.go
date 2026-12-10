package usage_test

import (
	"testing"

	. "github.com/zazzcode/zazzles/audit/internal/usage"
)

// The framework's own folder and the agent tool folders at the repository root hold installed
// skills and rules, not application code: a reference there is not application usage. The same
// names deeper in the tree are ordinary directories.
func TestUsageSkipsAgentToolingFolders(t *testing.T) {
	files := map[string]string{
		".agents/skills/zz/scripts/run.sh": "npx zz-dep --all\n",
		".claude/skills/zz/scripts/run.sh": "npx zz-dep\n",
		".codex/hooks.sh":                  "npx zz-dep\n",
		".cursor/rules/a.mdc":              "run zz-dep\n",
		".zazzles/runs/1/notes.md":         "zz-dep\n",
		"app/.claude/hook.js":              "require('zz-nested');\n",
		"src/index.js":                     "require('zz-used');\n",
	}
	res := scanTree(files, named("zz-dep", "zz-nested", "zz-used")...)
	if got := res.Dependencies["zz-dep"].Status; got != StatusNotFound {
		t.Fatalf("a reference only in agent tooling folders is not application usage: %+v", res.Dependencies["zz-dep"])
	}
	for _, name := range []string{"zz-nested", "zz-used"} {
		if got := res.Dependencies[name].Status; got != StatusReferenced {
			t.Fatalf("%s: %+v", name, res.Dependencies[name])
		}
	}
	if !res.Complete {
		t.Fatalf("skipping a folder leaves the scan complete: %+v", res)
	}
}
