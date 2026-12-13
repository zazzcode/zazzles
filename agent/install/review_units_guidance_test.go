package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// The installed cards teach target-app review units: advisory size and depth,
// prerequisite grouping, the refactor sequence and the stack report fields.
func TestInstallReviewUnitGuidance(t *testing.T) {
	target := t.TempDir()
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")

	checks := map[string][]string{
		"/SKILL.md": {"sizing or stacking drafts", "refactor sequence"},
		"/references/stack.md": {
			"own diff against its pinned parent", "including deletions", "one file per lockfile",
			"regeneration command", "reproducibility or parity check", "target's own size and atomicity rules govern",
			"at 70 counted files, consider siblings or a stack",
			"staying under 100 files is desired, but never at the expense of an overcomplicated implementation",
			"at most three dependent layers", "plan `exception`", "draft pr body",
			"cannot qualify an unmatched remote draft", "group by prerequisites first", "cannot install",
			"one atomic unit and record why", "runtime prerequisite first", "dual-runtime caller changes",
			"clean install using the pinned resolver", "same head", "interfaces between areas",
			"`generated`", "`atomic`, `mechanical`, `generated` or `depth`", "`sizes`", "`counted`",
			"`size_warn` at 70", "`size_exceeds` at 100", "`depth_exceeds` beyond three layers",
			"not rename-aware", "undeclared generated output stays counted",
			"size or depth advisory with its exception",
		},
		"/references/migration.md": {
			"stack.md#size-and-split-review-units", "compatibility slice", "temporary adapter",
			"behavior tests before moving callers", "caller groups", "remove the temporary adapter",
			"original baseline and the immediate parent", "integrated final revision",
			"sibling on the original base", "`depth` exception",
		},
	}
	for _, dir := range []string{skillDir, guidesDir} {
		for file, want := range checks {
			path := dir + file
			t.Run(path, func(t *testing.T) {
				body := strings.Join(strings.Fields(strings.ToLower(readFixture(t, target, path))), " ")
				for _, phrase := range want {
					if !strings.Contains(body, phrase) {
						t.Errorf("installed guidance omits %q", phrase)
					}
				}
			})
		}
	}
}
