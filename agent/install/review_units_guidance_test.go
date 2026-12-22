package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// The installed guidance plans small review units before implementation,
// re-plans at checkpoints, reflects on slicing before review and keeps slicing
// a finished branch as a last resort.
func TestInstallReviewUnitGuidance(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")

	checks := map[string][]string{
		"/SKILL.md": {"sizing or stacking drafts", "refactor sequence", "plan small",
			"references/stack.md#choose-review-units", "before implementing", "last resort when planning went wrong"},
		"/references/stack.md": {
			"## choose review units", "## check the layers against the plan", "## publish and maintain",
			"## slice an oversized layer", "checks and any planned exception",
			"work record: the lead's plan for the run", "before opening a draft",
			"100 or more counted files without a fitting exception", "a `warn` layer is not sliced",
			"slices supersede it", "leave closing it to the owner",
			"plan review units before writing code", "one independent review agent in one pass", "one review area", "overloads review", "unit table", "estimated counted files",
			"refactor keeps it in its [specification](migration.md)", "work record", "repeat each unit's row",
			"a green checkpoint is a commit where the clean install and focused tests pass",
			"re-plan the remaining work", "own diff against its pinned parent", "including deletions",
			"one file per lockfile", "regeneration command", "reproducibility or parity check",
			"target's own size and atomicity rules govern",
			"when a unit's estimate or checkpoint count reaches 70, consider siblings or a stack",
			"staying under 100 files is desired, but never at the expense of an overcomplicated implementation",
			"at most three dependent layers", "prefer small layers", "never fold caller groups",
			"plan `exception`", "draft pr body", "cannot qualify an unmatched remote draft",
			"group by prerequisites first", "cannot install", "runtime prerequisite first",
			"dual-runtime caller changes", "clean install using the pinned resolver", "same head",
			"interfaces between areas", "build `plan.json` from the unit table",
			"`generated`", "`atomic`, `mechanical`, `generated` or `depth`", "`sizes`", "`counted`",
			"`size_warn` at 70", "`size_exceeds` at 100", "`depth_exceeds` beyond three layers",
			"not rename-aware", "undeclared generated output stays counted",
			"before requesting independent review", "100 or more counted files, reflect on whether it can be sliced",
			"planned estimate and actual counted files",
			"slicing a finished branch is a last resort when planning went wrong", "record the planning miss",
			"leave the original branch untouched", "top slice's tree equals the original head's tree",
			"never force-update a published branch",
			"run the target's own checks on the unchanged base", "never re-record a test or behavior snapshot",
			"never add to a list that makes a check ignore or accept advisories", "its check also fails when an entry disappears",
			"only three kinds of expectation may change", "never when the new behavior accepts, permits or leaves unescaped what the old one did not",
			"may then newly fail only the checks which that draft retires", "exists to keep the vulnerability",
			"owner merges the stacked draft into the fix's branch first", "trial-merge each pair in a disposable checkout",
		},
		"/references/strategy.md": {"show which check loads the moved copy", "only resolution was verified"},
		"/references/behavior.md": {"take each advisory's severity from its own record"},
		"/references/migration.md": {
			"stack.md#choose-review-units", "unit plan", "review areas", "any planned exception",
			"work record and implementation pr", "fit one review pass", "one independent review agent in one pass", "before implementation", "caller inventory",
			"not cutting up a finished branch", "compatibility slice", "temporary adapter",
			"behavior tests before moving callers", "caller groups", "remove the temporary adapter",
			"original baseline and the immediate parent", "integrated final revision",
			"sibling on the original base", "own chained layer", "`depth` exception",
		},
		"/references/dependencies.md": {
			"before implementing, plan the review units", "stack.md#choose-review-units",
			"re-plan and re-trial smaller groups, not a branch to cut up", "100 or more counted files",
			"before opening a draft and before requesting review", "stack.md#publish-and-maintain",
		},
		"/references/recovery.md": {"stack.md#slice-an-oversized-layer", "re-plan the remaining work first", "planning miss"},
	}
	// 70 counted files starts consideration; it is never a hard split rule.
	stale := []string{"starts the next layer", "start the next layer there", "splitting a large finished branch defeats",
		"`warn` without a fitting exception", "split at 70", "must stay under 70", "no more than 70"}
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
				for _, phrase := range stale {
					if strings.Contains(body, phrase) {
						t.Errorf("installed guidance still says %q", phrase)
					}
				}
			})
		}
	}
	for path, want := range map[string][]string{
		setupPath: {"plan small review units before implementing", "slicing a finished branch is a last resort"},
		targetSpecPath + "/README.md": {"plan the implementation as review units before writing code",
			"estimated counted files", "review areas", "any planned exception", "work record", "one independent review agent", "under 70 counted files", "overcomplicate", "review-unit plan",
			"re-plan the remaining work"},
		targetSpecPath + "/specs-index.md": {"review-unit plan"},
	} {
		t.Run(path, func(t *testing.T) {
			body := strings.Join(strings.Fields(strings.ToLower(readFixture(t, target, path))), " ")
			for _, phrase := range want {
				if !strings.Contains(body, phrase) {
					t.Errorf("installed guidance omits %q", phrase)
				}
			}
			for _, phrase := range stale {
				if strings.Contains(body, phrase) {
					t.Errorf("installed guidance still says %q", phrase)
				}
			}
		})
	}
}
