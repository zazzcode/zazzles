package agent

import (
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The tests in this file pin the digest-first phased plan contract of
// .zazz/specifications/agent/08-digest-first-phased-plans.md.

// section returns the body of the heading line (for example "## Summary") up to the next heading
// of the same or a higher level.
func section(text, heading string) string {
	level := len(heading) - len(strings.TrimLeft(heading, "#"))
	_, body, ok := strings.Cut("\n"+text, "\n"+heading+"\n")
	if !ok {
		return ""
	}
	lines := strings.Split(body, "\n")
	for i, line := range lines {
		hashes := len(line) - len(strings.TrimLeft(line, "#"))
		if hashes > 0 && hashes <= level && strings.HasPrefix(line[hashes:], " ") {
			return strings.Join(lines[:i], "\n")
		}
	}
	return body
}

// tableHeader returns the first table row of a section body.
func tableHeader(body string) string {
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(line, "|") {
			return line
		}
	}
	return ""
}

func subheadings(body string) []string {
	var got []string
	for _, line := range strings.Split(body, "\n") {
		if heading, ok := strings.CutPrefix(line, "### "); ok {
			got = append(got, heading)
		}
	}
	return got
}

var removedPlanFiles = []string{
	"templates/plan-overview.md", "templates/track.md", "plan/00-overview", "plan/tracks", "plan/integration",
}

func TestPlanOutputContract(t *testing.T) {
	plan := readAsset(t, leadSkill, "templates/plan.md")
	checkHeadings(t, plan, []string{"Summary", "Run", "Decisions taken on a default", "Copy ledger", "Revisions"})
	summary := section(plan, "## Summary")
	if got, want := subheadings(summary), []string{"Owner or committer input needed", "Counts", "Left open", "Target line", "Phases", "Pull requests"}; !slices.Equal(got, want) {
		t.Errorf("summary subsections = %q, want %q", got, want)
	}
	for heading, columns := range map[string]string{
		"### Owner or committer input needed": "# | Question | Options | Recommended | Blocks",
		"### Phases":                          "# | Phase | What it does | Audit rows | Clears | Open after | Depends on | Delivery",
	} {
		if got, want := tableHeader(section(plan, heading)), "| "+columns+" |"; got != want {
			t.Errorf("%s columns = %q, want %q", heading, got, want)
		}
	}
	if !strings.Contains(plan, "Affected copies: ") {
		t.Error("the counts section must carry the Affected copies line the lint reads")
	}
	if got := tableHeader(section(plan, "## Copy ledger")); got != "| Line | Kind | Copies | Disposition |" {
		t.Errorf("ledger columns = %q", got)
	}

	for _, want := range []string{"Review status: Self-check: <date>, <n> corrected.", "- Round <n>: <verdict>, material <n>, minor <n>, plan SHA-256 <digest>."} {
		if !strings.Contains(plan, want) {
			t.Errorf("templates/plan.md must carry %q", want)
		}
	}
	if !strings.Contains(examplePlan(t), "Review status: Self-check: ") {
		t.Error("the example plan must record its self-check in Review status")
	}

	phase := readAsset(t, leadSkill, "templates/plan-phase.md")
	if !strings.Contains(phase, "Deciding line: `") {
		t.Error("templates/plan-phase.md must carry the Deciding line sentence")
	}
	checkHeadings(t, phase, []string{"Goal", "Depends on", "Audit rows and copies", "Code weaknesses in touched code", "Steps", "Verify", "If a step fails", "Undo", "Checkpoint"})

	// A skeleton carries no authoring rules; those live in process/03-plan.md.
	for name, text := range map[string]string{"plan": plan, "phase": phase} {
		if len(text) > 3900 {
			t.Errorf("%s skeleton is %d bytes; move authoring rules to process/03-plan.md", name, len(text))
		}
	}
}

func TestNoRemovedTemplateReferences(t *testing.T) {
	for _, file := range []string{"templates/plan-overview.md"} {
		if _, err := os.Stat(filepath.Join(assetRoot, leadSkill, file)); err == nil {
			t.Errorf("%s must be removed", file)
		}
	}
	if _, err := os.Stat(filepath.Join(assetRoot, builderSkill, "templates/track.md")); err == nil {
		t.Error("the spec-builder track template must be removed")
	}
	err := filepath.WalkDir(assetRoot, func(file string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || filepath.Ext(file) != ".md" {
			return err
		}
		contents, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		for _, removed := range removedPlanFiles {
			if strings.Contains(string(contents), removed) {
				t.Errorf("%s refers to the removed %s", file, removed)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// digestGuideText joins the digest guide with its triggered detail file.
func digestGuideText(t *testing.T) string {
	t.Helper()
	text := readAsset(t, leadSkill, "guides/audit-digest.md")
	if detail, err := os.ReadFile(filepath.Join(assetRoot, leadSkill, "guides/audit-digest-detail.md")); err == nil {
		if !strings.Contains(text, "`guides/audit-digest-detail.md`") {
			t.Error("the digest guide must name its detail file with the trigger for loading it")
		}
		text += "\n" + string(detail)
	}
	return strings.Join(strings.Fields(text), " ")
}

// schemaEnum reads an enum from the dependency record schema, so a new value fails the test.
func schemaEnum(t *testing.T, def, property string) []string {
	t.Helper()
	contents, err := os.ReadFile("../audit/schema/zazzles.audit.dependency.v1.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		Defs map[string]struct {
			Properties map[string]struct {
				Enum  []string `json:"enum"`
				Items struct {
					Enum []string `json:"enum"`
				} `json:"items"`
			} `json:"properties"`
		} `json:"$defs"`
	}
	if err := json.Unmarshal(contents, &schema); err != nil {
		t.Fatal(err)
	}
	prop := schema.Defs[def].Properties[property]
	values := slices.Concat(prop.Enum, prop.Items.Enum)
	if len(values) == 0 {
		t.Fatalf("schema has no enum at %s.%s", def, property)
	}
	return values
}

func TestAuditDigestGuide(t *testing.T) {
	if size := len(readAsset(t, leadSkill, "guides/audit-digest.md")); size > 9500 {
		t.Errorf("digest guide is %d bytes, cap 9500; move rare outputs to guides/audit-digest-detail.md", size)
	}
	text := digestGuideText(t)
	var want []string
	for _, class := range schemaEnum(t, "Action", "class") {
		want = append(want, "`"+class+"`")
	}
	for _, reason := range schemaEnum(t, "Action", "command_reason") {
		want = append(want, "`"+reason+"`")
	}
	for _, note := range schemaEnum(t, "DependencyRecord", "notes") {
		want = append(want, "`"+note+"`")
	}
	want = append(want,
		"`Alone`", "`Clears`", "`Leaves`", "`Open`",
		"`code-change`", "`deprecated-target`", "`deprecated-installed`", "`step`", "`joint:#n`", "`needs:#n`",
		"`peers`", "`opaque`", "`usage?`", "`exploited`",
		"`owner-upgrade`", "`owner-override`", "`plan.joint`", "`action.with`", "`joint_clears`",
		"`consolidated_graph_unknown`", "`consolidated_conflict`", "`consolidated_limit`", "`consolidated_identity_ambiguous`",
		"`remaining_selectors`", "`residual-group`", "`release_age_policy`", "`release_too_new`", "`fallback`",
		"audit query validate", "`digest.md`", "`dependencies.jsonl`", "audit query deps --decision",
		"derived by planner", "Audit gap", "Left open",
	)
	for _, term := range want {
		if !strings.Contains(text, term) {
			t.Errorf("digest guide does not name %s", term)
		}
	}
}

// planningSessionFiles are the files a planning session loads or writes from.
var planningSessionFiles = []string{
	"SKILL.md", "process/01-intake.md", "process/02-triage.md", "process/03-plan.md",
	"guides/audit-digest.md", "templates/plan.md", "templates/plan-phase.md",
}

func TestPlanningSessionRoute(t *testing.T) {
	row := routerLine(t, "| Prepare for plan approval ")
	files := skillFiles(t, strings.Split(row, "|")[2])
	for _, file := range []string{"process/01-intake.md", "process/02-triage.md", "process/03-plan.md", "guides/audit-digest.md"} {
		if !slices.Contains(files, file) {
			t.Errorf("the planning session row must load %s", file)
		}
	}
	router := readAsset(t, leadSkill, "SKILL.md")
	if !strings.Contains(router, "`scripts/plan-lint.sh`") {
		t.Error("SKILL.md must name scripts/plan-lint.sh")
	}
	if !strings.Contains(router, "Writing the plan") || !strings.Contains(router, "`templates/plan-phase.md`") {
		t.Error("SKILL.md must route writing the plan to the plan and phase skeletons")
	}
}

func TestDecisionPolicy(t *testing.T) {
	// Questions the owner has settled as standing defaults. No planning file may ask them.
	settled := []string{
		"Are any teaching scenarios explicitly preserved", "Which removals and replacements of dev tooling",
		"Are runtime and service majors", "Are reviewed overrides acceptable", "Will drafts merge in order",
		"Does a code-scan phase follow", "What exactly may be published", "Ask the remaining applicable questions",
		"Prepare the program questions",
	}
	for _, file := range planningSessionFiles {
		text := strings.Join(strings.Fields(readAsset(t, leadSkill, file)), " ")
		for _, question := range settled {
			if strings.Contains(text, question) {
				t.Errorf("%s asks a settled scope question: %q", file, question)
			}
		}
	}
	policy := strings.Join(strings.Fields(readAsset(t, leadSkill, "process/03-plan.md")), " ")
	for _, want := range []string{
		"The only question a plan puts to a person is the size of a refactor",
		"Removal of an unreferenced dependency and a reviewed override apply without asking",
		"known-exploited", "does not carry out a refactor sized large",
		"Anything else listed under owner input is a defect the plan review reports",
	} {
		if !strings.Contains(policy, want) {
			t.Errorf("process/03-plan.md must state %q", want)
		}
	}
	intake := strings.Join(strings.Fields(readAsset(t, leadSkill, "process/01-intake.md")), " ")
	for _, want := range []string{"audit query validate", "never re-runs the audit"} {
		if !strings.Contains(intake, want) {
			t.Errorf("process/01-intake.md must state %q", want)
		}
	}
}

func TestPhaseExecutionContract(t *testing.T) {
	text := strings.Join(strings.Fields(readAsset(t, leadSkill, "process/05-implement.md")), " ")
	for _, want := range []string{
		"applies one phase document exactly", "## If a step fails", "stops that phase and reports",
		"`.zazzles/runs/<run-id>/checkpoints/<nn>-<slug>.md`",
		"gh pr create --draft --repo <owner>/<repository> --base <base-branch> --head <branch>",
		"never defaults to a fork's parent", "local commit and tag",
		"does not carry out a refactor sized large",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("process/05-implement.md must state %q", want)
		}
	}
}

const planReviewSkill = "zazzles-remediation-plan-review"

// Plan review gate (09, AC1, AC2, AC4): plan approval needs a ready review of the plan as it stands.
func TestPlanReviewGate(t *testing.T) {
	plan := readAsset(t, leadSkill, "process/03-plan.md")
	_, checklist, ok := strings.Cut(plan, "## Sign-off checklist")
	if !ok {
		t.Fatal("process/03-plan.md must have a Sign-off checklist")
	}
	selfCheck := strings.Index(checklist, "Self-check:")
	lint := strings.Index(checklist, "`scripts/plan-lint.sh .zazzles/runs/<run-id>` passes")
	if selfCheck < 0 || lint < 0 || selfCheck > lint {
		t.Errorf("the self-check item must come before the lint item (self-check at %d, lint at %d)", selfCheck, lint)
	}
	if !strings.Contains(checklist[selfCheck:lint], "`zazzles-remediation-plan-review`") {
		t.Error("the self-check item must name the plan review skill")
	}
	items := strings.Split(checklist, "- [ ]")
	last := strings.Join(strings.Fields(items[len(items)-1]), " ")
	for _, want := range []string{"`ready`", "plan-review-<n>.md", "SHA-256"} {
		if !strings.Contains(last, want) {
			t.Errorf("the last checklist item must state %q", want)
		}
	}
	mustNotState(t, leadSkill, "process/03-plan.md", "is dispatched")

	mustState(t, leadSkill, "SKILL.md", "At plan sign-off the planner must run the self-check in `process/03-plan.md` on its own plan")
	mustNotState(t, leadSkill, "SKILL.md", "A planner may read")
	if line := routerLine(t, "Load for every session:"); !strings.Contains(line, "`guides/guardrails.md`") ||
		!strings.Contains(line, "`guides/untrusted-input.md`") || strings.Contains(line, planReviewSkill) ||
		len(skillFiles(t, line)) != 2 {
		t.Errorf("the every-session line must name only the guardrails and untrusted-input guides: %q", line)
	}

	checkpoints := readAsset(t, leadSkill, "guides/checkpoints.md")
	var row string
	for _, line := range strings.Split(checkpoints, "\n") {
		if strings.HasPrefix(line, "| Plan approval |") {
			row = strings.Join(strings.Fields(line), " ")
		}
	}
	for _, want := range []string{"`ready`", "SHA-256", "give the committer the open findings"} {
		if !strings.Contains(row, want) {
			t.Errorf("the Plan approval row must state %q", want)
		}
	}
	if !strings.Contains(checkpoints, "## Plan review rounds") {
		t.Fatal("guides/checkpoints.md must have a Plan review rounds section")
	}
	rounds := strings.Join(strings.Fields(section(checkpoints, "## Plan review rounds")), " ")
	for _, want := range []string{
		"wrote neither the plan nor an earlier review of it", "never reads an earlier review", "plan-review-<n>.md",
		"At most three rounds", "only when the reviewer classed every material finding `text`",
		"never approved with a material finding accepted by the Lead",
		"Nothing is written to `plan.md` after the review that approves it",
	} {
		if !strings.Contains(rounds, want) {
			t.Errorf("Plan review rounds must state %q", want)
		}
	}
}

// Plan review gate (09, AC3): the review skill carries the round rules and the finding classes.
func TestPlanReviewRounds(t *testing.T) {
	mustState(t, planReviewSkill, "SKILL.md",
		"wrote neither the plan nor an earlier review of it", "never read an earlier review", "at most three rounds",
		"`text`", "`dry-run`", "no change to any lockfile hash, tree, copy count, phase order or delivery",
		"a prediction changed after `text` findings is a material finding",
		"Name the SHA-256 of the `plan.md` you reviewed",
		"| Deciding line |", "| Push gate |", "| Retirement search |")
}

func TestPlanReviewChecks(t *testing.T) {
	text := strings.Join(strings.Fields(readAsset(t, "zazzles-remediation-plan-review", "SKILL.md")), " ")
	for _, want := range []string{
		"scripts/plan-lint.sh", "`ready`", "`revise`", "`digest.md`", "`dependencies.jsonl`",
		"one disposition", "critical and high", "known-exploited", "order", "contradiction", "unused",
		"refactor size", "owner input", "`release_age_policy`", "`remaining_selectors`", "`joint_clears`",
		"vendored", "predicted", "each finding names a plan line",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("plan review must carry %q", want)
		}
	}
}

// lintRun runs the installed lint script on a run directory.
func lintRun(t *testing.T, dir string) (string, int) {
	t.Helper()
	script, err := filepath.Abs(filepath.Join(assetRoot, leadSkill, "scripts/plan-lint.sh"))
	if err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("sh", script, dir).CombinedOutput()
	code := 0
	if err != nil {
		exit, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatal(err)
		}
		code = exit.ExitCode()
	}
	return string(out), code
}

func copyExample(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("testdata/plan-example")); err != nil {
		t.Fatal(err)
	}
	return dir
}

func edit(t *testing.T, dir, file string, change func(string) string) {
	t.Helper()
	path := filepath.Join(dir, file)
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	updated := change(string(contents))
	if updated == string(contents) {
		t.Fatalf("mutation changed nothing in %s", file)
	}
	if err := os.WriteFile(path, []byte(updated), 0o644); err != nil {
		t.Fatal(err)
	}
}

func replaceOnce(old, replacement string) func(string) string {
	return func(text string) string { return strings.Replace(text, old, replacement, 1) }
}

func TestPlanLint(t *testing.T) {
	info, err := os.Stat(filepath.Join(assetRoot, leadSkill, "scripts/plan-lint.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&0o111 == 0 {
		t.Error("plan-lint.sh must have its executable bit set")
	}
	if out, code := lintRun(t, copyExample(t)); code != 0 {
		t.Fatalf("the example plan must pass the lint, exit %d:\n%s", code, out)
	}

	const phase = "plan/phases/02-refresh-set.md"
	for _, test := range []struct {
		name   string
		check  string
		file   string
		mutate func(t *testing.T, dir string)
	}{
		{"summary not opening with owner input", "summary-input", "plan.md", func(t *testing.T, dir string) {
			edit(t, dir, "plan.md", replaceOnce("### Owner or committer input needed", "### Questions"))
		}},
		{"plan section missing", "plan-sections", "plan.md", func(t *testing.T, dir string) {
			edit(t, dir, "plan.md", replaceOnce("## Revisions", "### Revisions"))
		}},
		{"plan sections reordered", "plan-sections", "plan.md", func(t *testing.T, dir string) {
			edit(t, dir, "plan.md", func(text string) string {
				text = strings.Replace(text, "## Copy ledger", "## @@", 1)
				text = strings.Replace(text, "## Decisions taken on a default", "## Copy ledger", 1)
				return strings.Replace(text, "## @@", "## Decisions taken on a default", 1)
			})
		}},
		{"phase section missing", "phase-sections", phase, func(t *testing.T, dir string) {
			edit(t, dir, phase, replaceOnce("## If a step fails", "### If a step fails"))
		}},
		{"phase sections reordered", "phase-sections", phase, func(t *testing.T, dir string) {
			edit(t, dir, phase, func(text string) string {
				text = strings.Replace(text, "## Verify", "## @@", 1)
				text = strings.Replace(text, "## Undo", "## Verify", 1)
				return strings.Replace(text, "## @@", "## Undo", 1)
			})
		}},
		{"phase link that does not resolve", "phase-link", "plan.md", func(t *testing.T, dir string) {
			edit(t, dir, "plan.md", replaceOnce("plan/phases/02-refresh-set.md", "plan/phases/09-nowhere.md"))
		}},
		{"phase document not listed", "phase-unlisted", "plan/phases/05-extra.md", func(t *testing.T, dir string) {
			contents, err := os.ReadFile(filepath.Join(dir, phase))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "plan/phases/05-extra.md"), contents, 0o644); err != nil {
				t.Fatal(err)
			}
		}},
		{"ledger copies do not sum", "ledger-sum", "plan.md", func(t *testing.T, dir string) {
			edit(t, dir, "plan.md", replaceOnce("Affected copies: 12.", "Affected copies: 13."))
		}},
		{"ledger line with no disposition", "ledger-disposition", "plan.md", func(t *testing.T, dir string) {
			edit(t, dir, "plan.md", regexReplace(axiosLine, "${1}${2}"))
		}},
		{"ledger line with two dispositions", "ledger-disposition", "plan.md", func(t *testing.T, dir string) {
			edit(t, dir, "plan.md", regexReplace(axiosLine, "${1}03, left open${2}"))
		}},
		{"not applied without a row number", "ledger-disposition", "plan.md", func(t *testing.T, dir string) {
			edit(t, dir, "plan.md", replaceOnce("not applied: cleared by row 2", "not applied"))
		}},
		{"not applied and a phase", "ledger-disposition", "plan.md", func(t *testing.T, dir string) {
			edit(t, dir, "plan.md", replaceOnce("not applied: cleared by row 2", "03, not applied: cleared by row 2"))
		}},
		{"unfilled placeholder", "placeholder", "plan.md", func(t *testing.T, dir string) {
			edit(t, dir, "plan.md", replaceOnce("Run `2026-12-09-1`.", "Run <run-id>."))
		}},
		{"unfilled placeholder in a phase", "placeholder", phase, func(t *testing.T, dir string) {
			edit(t, dir, phase, replaceOnce("Expected result: ", "Expected result: <result> "))
		}},
		{"phase with no command or edit", "step-command", phase, func(t *testing.T, dir string) {
			edit(t, dir, phase, func(text string) string {
				return regexp.MustCompile("(?s)```text.*?```").ReplaceAllString(text, "Run the update.")
			})
		}},
		{"phase 00 missing", "phase-order", "plan/phases", func(t *testing.T, dir string) {
			if err := os.Remove(filepath.Join(dir, "plan/phases/00-baseline.md")); err != nil {
				t.Fatal(err)
			}
		}},
		{"last phase is not the final verification", "phase-order", "plan/phases/06-wrap-up.md", func(t *testing.T, dir string) {
			if err := os.Rename(filepath.Join(dir, "plan/phases/06-final-verification.md"), filepath.Join(dir, "plan/phases/06-wrap-up.md")); err != nil {
				t.Fatal(err)
			}
			edit(t, dir, "plan/phases/06-wrap-up.md", replaceOnce("# Phase 06: Final verification", "# Phase 06: Wrap up"))
			edit(t, dir, "plan.md", replaceOnce("plan/phases/06-final-verification.md", "plan/phases/06-wrap-up.md"))
		}},
		{"verify without a dry run line", "verify-dry-run", phase, func(t *testing.T, dir string) {
			edit(t, dir, phase, regexReplace(`(?m)^Dry run: .*\n`, ""))
		}},
		{"run table without the dry-run audit row", "run-dry-run-audit", "plan.md", func(t *testing.T, dir string) {
			edit(t, dir, "plan.md", regexReplace(`(?m)^\| Dry-run audit \|.*\n`, ""))
		}},
		{"empty undo", "undo-empty", phase, func(t *testing.T, dir string) {
			edit(t, dir, phase, regexReplace(`(?s)## Undo\n.*?\n## Checkpoint`, "## Undo\n\n## Checkpoint"))
		}},
		{"deciding line sentence removed", "deciding-line", phase, func(t *testing.T, dir string) {
			edit(t, dir, phase, regexReplace(`(?m)^Deciding line:.*\n`, ""))
		}},
		{"deciding line quoting a version", "deciding-line", phase, func(t *testing.T, dir string) {
			edit(t, dir, phase, replaceOnce("Deciding line: `zazzles/2026-12-09-1`", "Deciding line: `node v24.21.0`"))
		}},
		{"bare git push in a fence", "push-gate", phase, func(t *testing.T, dir string) {
			edit(t, dir, phase, replaceOnce("git status --short", "git push -u origin x"))
		}},
		{"retirement row with an empty disposition", "retirement-hits", phase, func(t *testing.T, dir string) {
			edit(t, dir, phase, replaceOnce("## Code weaknesses in touched code", "Retirement search: `13.x`\n\n| Hit | Disposition |\n| --- | --- |\n| `README.md:4` pinned |  |\n\n## Code weaknesses in touched code"))
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := copyExample(t)
			test.mutate(t, dir)
			out, code := lintRun(t, dir)
			if code == 0 {
				t.Fatalf("lint passed a plan with this defect:\n%s", out)
			}
			var found bool
			for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
				if strings.Contains(line, test.check) && strings.Contains(line, test.file) {
					found = true
				}
			}
			if !found {
				t.Errorf("lint output names neither %s nor %s on one line:\n%s", test.check, test.file, out)
			}
		})
	}
}

// Plan review gate (09, AC5): forms the new checks must accept, and the header that lists them.
func TestPlanLintAcceptsGatedPushAndDispositions(t *testing.T) {
	const phase = "plan/phases/02-refresh-set.md"
	for name, mutate := range map[string]func(string) string{
		"push at the tail of a gate": replaceOnce("git status --short", "sh gate.sh && git push -u origin x"),
		"retirement dispositions":    replaceOnce("## Code weaknesses in touched code", "Retirement search: `13.x`\n\n| Hit | Disposition |\n| --- | --- |\n| `README.md:4` pinned | this phase |\n| `docs/a.md:9` pinned | 03 |\n| `CHANGELOG.md:2` entry | not a statement: a changelog entry |\n\n## Code weaknesses in touched code"),
	} {
		t.Run(name, func(t *testing.T) {
			dir := copyExample(t)
			edit(t, dir, phase, mutate)
			if out, code := lintRun(t, dir); code != 0 {
				t.Errorf("lint must pass, exit %d:\n%s", code, out)
			}
		})
	}
	script := readAsset(t, leadSkill, "scripts/plan-lint.sh")
	header, _, _ := strings.Cut(script, "\nif [")
	for _, check := range []string{"deciding-line", "push-gate", "retirement-hits"} {
		if !strings.Contains(header, check) {
			t.Errorf("the lint header must list %s", check)
		}
	}
}

// Code weaknesses in touched code (10, AC1 to AC3): the section is required, and its table is checked.
func TestPlanLintTouchedCode(t *testing.T) {
	const phase = "plan/phases/01-removals.md"
	const heading = "## Code weaknesses in touched code\n\nnone\n"
	const header = "| Location | Weakness | Known from | Fix size | Disposition |\n| --- | --- | --- | --- | --- |\n"
	table := func(rows string) func(string) string {
		return replaceOnce(heading, "## Code weaknesses in touched code\n\n"+header+rows)
	}
	for name, mutate := range map[string]func(string) string{
		"heading missing":        replaceOnce(heading, ""),
		"heading demoted":        replaceOnce("## Code weaknesses", "### Code weaknesses"),
		"neither none nor table": replaceOnce("\nnone\n", "\nNo weakness.\n"),
		"other disposition":      table("| `a.js`: `x(req.body)` | spread | reading | 2 lines, 1 file | defer |\n"),
		"disposition empty":      table("| `a.js`: `x(req.body)` | spread | reading | 2 lines, 1 file |  |\n"),
		"column missing":         replaceOnce(heading, "## Code weaknesses in touched code\n\n| Location | Weakness | Known from | Disposition |\n| --- | --- | --- | --- |\n| `a.js` | spread | reading | defer to code scan |\n"),
		"table without rows":     table(""),
		"table only in a fence":  replaceOnce(heading, "## Code weaknesses in touched code\n\n```text\n"+header+"| `a.js` | spread | reading | 1 line | defer to code scan |\n```\n"),
	} {
		t.Run("fails: "+name, func(t *testing.T) {
			dir := copyExample(t)
			edit(t, dir, phase, mutate)
			out, code := lintRun(t, dir)
			if code == 0 || !strings.Contains(out, "touched-code") || !strings.Contains(out, "01-removals.md") {
				t.Errorf("want a touched-code failure naming the phase, exit %d:\n%s", code, out)
			}
		})
	}
	for name, mutate := range map[string]func(string) string{
		"table of both dispositions":   table("| `a.js`: `render(\"x\", {...req.body})` | request body spread into options | alert `js/xss` | 2 lines, 1 file | defer to code scan |\n| `b.js`: `a \\| b` | pipe in a quote | reading | 1 line | `fix in this phase` |\n"),
		"table without trailing pipes": replaceOnce(heading, "## Code weaknesses in touched code\n\n| Location | Weakness | Known from | Fix size | Disposition\n| --- | --- | --- | --- | ---\n| `a.js` | spread | reading | 1 line | defer to code scan\n"),
		"header names in backticks":    replaceOnce(heading, "## Code weaknesses in touched code\n\n| `Location` | `Weakness` | `Known from` | `Fix size` | `Disposition` |\n| --- | --- | --- | --- | --- |\n| `a.js` | spread | reading | 1 line | defer to code scan |\n"),
	} {
		t.Run("passes: "+name, func(t *testing.T) {
			dir := copyExample(t)
			edit(t, dir, phase, mutate)
			if out, code := lintRun(t, dir); code != 0 {
				t.Errorf("lint must pass, exit %d:\n%s", code, out)
			}
		})
	}
	// The section's place is checked by phase-sections: after Audit rows and copies in every phase
	// after 00, and absent from phase 00.
	for name, change := range map[string]struct {
		file   string
		mutate func(string) string
	}{
		"section after Steps": {phase, func(text string) string {
			text = replaceOnce(heading+"\n", "")(text)
			return replaceOnce("## Verify", heading+"\n## Verify")(text)
		}},
		"section in phase 00": {"plan/phases/00-baseline.md", replaceOnce("## Steps", heading+"\n## Steps")},
	} {
		t.Run("fails phase-sections: "+name, func(t *testing.T) {
			dir := copyExample(t)
			edit(t, dir, change.file, change.mutate)
			out, code := lintRun(t, dir)
			if code == 0 || !strings.Contains(out, "phase-sections "+change.file) {
				t.Errorf("want a phase-sections failure for %s, exit %d:\n%s", change.file, code, out)
			}
		})
	}
	t.Run("phase 00 needs no section", func(t *testing.T) {
		if out, code := lintRun(t, copyExample(t)); code != 0 || strings.Contains(out, "touched-code") {
			t.Errorf("exit %d:\n%s", code, out)
		}
	})
	header2, _, _ := strings.Cut(readAsset(t, leadSkill, "scripts/plan-lint.sh"), "\nif [")
	if !strings.Contains(header2, "touched-code") {
		t.Error("the lint header must list touched-code")
	}
}

// Code weaknesses in touched code (10, AC7): each rule is in the file the specification names.
func TestCodeWeaknessRules(t *testing.T) {
	mustState(t, leadSkill, "guides/guardrails.md", "Fix a code weakness only under a plan row `fix in this phase` the committer chose")
	mustState(t, leadSkill, "guides/phase-writing.md", "## Code weaknesses in touched code", "the Lead never chooses it on a default",
		"`defer to code scan` or `fix in this phase`", "`alert`", "`target`", "`reading`", "Run no scanner",
		"stays `defer to code scan`", "fails before the edit and passes after it", "`Incidental security effects`")
	mustState(t, leadSkill, "templates/plan-phase.md", "## Code weaknesses in touched code", "| Location | Weakness | Known from | Fix size | Disposition |")
	mustState(t, leadSkill, "templates/plan.md", "code weakness")
	mustState(t, leadSkill, "process/07-pull-request.md", "Left for the code scan")
	mustState(t, prBuilderSkill, "templates/pr-body.md", "Left for the code scan")
	mustState(t, leadSkill, "process/09-closeout.md", "`defer to code scan` rows of every phase")
	mustState(t, leadSkill, "templates/carry-forward.md", "## Left for the code scan")
	mustState(t, leadSkill, "templates/closeout-report.md", "rows left for the code scan")
	mustState(t, planReviewSkill, "SKILL.md", "| Code weaknesses |", "material finding, fix class `text`")

	// The options are the one other kind of owner input: every rule that limits owner input to a
	// refactor size names them, and an option blocks no phase.
	mustState(t, leadSkill, "guides/phase-writing.md", "`Blocks` `none`", "holds no phase")
	mustState(t, planReviewSkill, "SKILL.md", "apart from the code weakness options", "a code weakness option blocks no phase", "with `Blocks` `none`")
	mustState(t, leadSkill, "process/03-plan.md", "it also offers the code weakness options of `guides/phase-writing.md`", "only refactor sizes and weakness options")
	mustState(t, leadSkill, "process/01-intake.md", "Only a refactor size or a code weakness option may reach a person")
	mustState(t, leadSkill, "guides/checkpoints.md", "only refactor sizes and code weakness options")
	mustNotState(t, leadSkill, "process/03-plan.md", "owner input lists only refactor sizes,")
	mustNotState(t, leadSkill, "process/01-intake.md", "The refactor size is the only decision")
}

const axiosLine = "(?m)^(\\| \x60dep:package.json:axios\x60 \\| dependency \\| 2 \\| )03( \\|)$"

func regexReplace(pattern, replacement string) func(string) string {
	re := regexp.MustCompile(pattern)
	return func(text string) string { return re.ReplaceAllString(text, replacement) }
}

// Lead review additions (08 Section 13): each rule is pinned once.
func normalized(t *testing.T, skill, file string) string {
	t.Helper()
	return strings.Join(strings.Fields(readAsset(t, skill, file)), " ")
}

func TestRowsThatClearNothing(t *testing.T) {
	for file, text := range map[string]string{
		"guides/audit-digest.md": normalized(t, leadSkill, "guides/audit-digest.md"),
		"process/03-plan.md":     normalized(t, leadSkill, "process/03-plan.md"),
	} {
		for _, want := range []string{"not applied: cleared by row", "`Clears`"} {
			if !strings.Contains(text, want) {
				t.Errorf("%s must state %q", file, want)
			}
		}
	}
	if !strings.Contains(examplePlan(t), "not applied: cleared by row 2") {
		t.Error("the example plan must carry a not applied ledger line")
	}
}

func TestCheapestRouteFirst(t *testing.T) {
	text := digestGuideText(t)
	for _, want := range []string{"`own_copy_affected: false`", "audit query copy", "audit query release", "in-range refresh",
		"the lockfile refresh of that package", "Audit gap", "fallback"} {
		if !strings.Contains(text, want) {
			t.Errorf("digest guide must state %q", want)
		}
	}
}

func TestDryRunAudit(t *testing.T) {
	plan := normalized(t, leadSkill, "process/03-plan.md")
	for _, want := range []string{"audit command of `## Run` on the disposable copy", "as the prediction",
		"the plan follows the dry-run audit", "the final verification phase compares against this dry-run digest",
		"predictions stay those of the starting digest", "Dry-run audit"} {
		if !strings.Contains(plan, want) {
			t.Errorf("process/03-plan.md must state %q", want)
		}
	}
	if !strings.Contains(readAsset(t, leadSkill, "templates/plan.md"), "| Dry-run audit |") {
		t.Error("the plan skeleton needs a Dry-run audit row in ## Run")
	}
	if !strings.Contains(examplePlan(t), "| Dry-run audit |") {
		t.Error("the example plan needs a Dry-run audit row")
	}
	if !strings.Contains(normalized(t, "zazzles-remediation-plan-review", "SKILL.md"), "dry-run digest") {
		t.Error("the plan review must check the saved dry-run digest")
	}
}

func TestLeftOpenRoutesBeyondNone(t *testing.T) {
	text := digestGuideText(t)
	for _, want := range []string{"`becomes_locked_copy`", "`full-coverage`", "an override of the copy itself", "what was tried"} {
		if !strings.Contains(text, want) {
			t.Errorf("digest guide must state %q", want)
		}
	}
}

func examplePlan(t *testing.T) string {
	t.Helper()
	contents, err := os.ReadFile("testdata/plan-example/plan.md")
	if err != nil {
		t.Fatal(err)
	}
	return string(contents)
}

// Round 1 fixes (08 Section 13): each rule is pinned once, in the file that owns it.
func mustState(t *testing.T, skill, file string, terms ...string) {
	t.Helper()
	text := normalized(t, skill, file)
	for _, term := range terms {
		if !strings.Contains(text, term) {
			t.Errorf("%s must state %q", file, term)
		}
	}
}

func mustNotState(t *testing.T, skill, file string, terms ...string) {
	t.Helper()
	text := normalized(t, skill, file)
	for _, term := range terms {
		if strings.Contains(text, term) {
			t.Errorf("%s must not state %q", file, term)
		}
	}
}

// examplePhase reads a phase document of the example plan.
func examplePhase(t *testing.T, name string) string {
	t.Helper()
	contents, err := os.ReadFile("testdata/plan-example/plan/phases/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(contents)
}

func TestSmallestRuntimeMove(t *testing.T) {
	mustState(t, leadSkill, "guides/audit-digest-detail.md",
		"## Runtime move", "what each runtime-selecting file says", "`target.runtime`", "`runtime_status: needs_recommended`",
		"end-of-life line", "lowest supported line that satisfies every planned target", "raised to state what the project runs",
		"nothing else moves", "recorded under decisions as not taken", "Audit gap")
	mustNotState(t, leadSkill, "guides/audit-digest.md", "in each file that declares it")
	mustState(t, leadSkill, "guides/audit-digest.md", "Runtime move in the detail file")
	mustState(t, leadSkill, "process/01-intake.md", "Only the declarations the plan needs change", "Runtime move")
	mustState(t, leadSkill, "playbooks/runtime-upgrade.md", "Runtime move", "then change only the declarations that are wrong")
	mustNotState(t, leadSkill, "playbooks/runtime-upgrade.md", "The item changes all of them together")
}

func TestOverrideIsOnePlannerRule(t *testing.T) {
	mustState(t, leadSkill, "process/03-plan.md",
		"An override entry (adding, narrowing or removing one) is the planner's decision, never a question to a person",
		"the parents it affects and its dry-run evidence", "dry-run each candidate resolution", "inside the ranges the planned parents declare",
		"An entry the planned parents make redundant is removed in the same phase", "removing it would bring back an affected or otherwise unwanted version",
		"says what it still does", "The route not taken is listed with its dry-run result")
	mustState(t, leadSkill, "guides/guardrails.md", "An override entry follows the decision policy of `process/03-plan.md`")
	mustNotState(t, leadSkill, "guides/guardrails.md", "Add an override or resolution entry")
	mustState(t, leadSkill, "guides/run-authority.md", "An override entry is the planner's decision under `process/03-plan.md`")
	mustState(t, leadSkill, "playbooks/parent-upgrade.md", "An override entry follows the decision policy of `process/03-plan.md`")
	mustNotState(t, leadSkill, "playbooks/parent-upgrade.md", "Obtain committer approval for override changes")
	mustState(t, leadSkill, "guides/audit-digest.md", "Decide it by the override rule of `process/03-plan.md`")
	setup, err := os.ReadFile("install/SETUP.md.in")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(setup), "package-manager override or resolution") || !strings.Contains(string(setup), "An override entry is the planner's decision") {
		t.Error("install/SETUP.md.in must not list an override as a stop, and must say it is the planner's decision")
	}
	mustState(t, leadSkill, "guides/audit-digest-detail.md", "## Predicted copy not moved", "`derived by planner`",
		"the lockfile keeps a version every selector still admits, or an override decides the version", "Audit gap")
	mustState(t, leadSkill, "guides/audit-digest.md", "Predicted copy not moved in the detail file")
}

func TestCommandsRunnableAsWritten(t *testing.T) {
	mustState(t, leadSkill, "process/03-plan.md", "establishes the tools every later command names", "absolute path or variable the executor exports")
	mustState(t, leadSkill, "guides/phase-writing.md",
		"exactly as it is to be typed", "`NVD_API_KEY` is read from the environment", "each audit command in every phase",
		"`test -n \"$NVD_API_KEY\"`", "the operator's wrapper copied exactly", "never appear in a plan document, evidence file or command line")
	mustState(t, leadSkill, "guides/guardrails.md", "Keep every secret out of command arguments, search patterns and file names, self-checks included",
		"compare hashes", "environment or a file descriptor")
	mustState(t, leadSkill, "playbooks/audit-evidence.md", "`NVD_API_KEY`", "`test -n \"$NVD_API_KEY\"`", "exports that path as `ZAZZLES_AUDIT`")
	for _, eco := range []string{"ecosystems/npm.md", "ecosystems/pnpm.md"} {
		mustState(t, leadSkill, eco, "exactly as it is to be typed")
	}
	baseline := examplePhase(t, "00-baseline.md")
	for _, want := range []string{"### Step 1: Check the preconditions and the tools", `test -x "$ZAZZLES_AUDIT"`, `test -n "$NVD_API_KEY"`, "export ZAZZLES_AUDIT="} {
		if !strings.Contains(baseline, want) {
			t.Errorf("example phase 00 must carry %q", want)
		}
	}
	final := examplePhase(t, "06-final-verification.md")
	if !strings.Contains(final, `test -n "$NVD_API_KEY"`) || strings.Contains(final, "NVD_API_KEY=") {
		t.Error("example final verification must check the key's presence without printing or setting it")
	}
}

func TestUndoReturnsToBeforeThePhase(t *testing.T) {
	mustState(t, leadSkill, "guides/phase-writing.md",
		"returns everything a retry needs to its state before the phase", "output folder a verify command requires to be fresh",
		"move it aside, or give each attempt its own folder name", "exist whether or not optional earlier phases ran",
		"the branch's previous commit, never a tag of a phase that may have been skipped")
	mustState(t, leadSkill, "process/03-plan.md",
		"every phase's `## Undo` is run once, and at least one phase's `## Undo` is followed by a second apply (the retry proof)", "say which phase proved the retry path")
	for _, name := range []string{"01-removals.md", "02-refresh-set.md", "03-bumps.md", "04-marked-major.md", "05-overrides.md"} {
		undo := section(examplePhase(t, name), "## Undo")
		if !strings.Contains(undo, "git reset --hard HEAD~1") {
			t.Errorf("%s: Undo must return to the branch's previous commit, got:\n%s", name, undo)
		}
	}
	if undo := section(examplePhase(t, "06-final-verification.md"), "## Undo"); !strings.Contains(undo, "audit-final-attempt-1") {
		t.Error("the final verification Undo must move the output folder aside")
	}
	if !strings.Contains(examplePlan(t), "Proved on phase 02") {
		t.Error("the example plan must say which phase proved the retry path")
	}
}

func TestExpectedResultsAreWhatCommandsPrint(t *testing.T) {
	mustState(t, leadSkill, "guides/phase-writing.md",
		"text or an exit status the shown command prints, copied from the dry-run output, never paraphrased",
		"A comparison (\"compare with phase 00\") is a command with its expected output",
		"A change to a file has one method, the one the dry run used", "applied with `git apply`",
		"not a choice between a hand edit and a helper", "copied from the file byte for byte",
		"A step's heading says what the step does, not why it is believed safe")
}

func TestFinalVerificationComparison(t *testing.T) {
	mustState(t, leadSkill, "process/03-plan.md",
		"compares the copy set (expected empty or the left-open lines) and the package manager's own audit",
		"a digest of zero copies needs no row comparison", "`Copies: partial (<reason>)`")
	final := examplePhase(t, "06-final-verification.md")
	if !strings.Contains(final, "compare.sh") || strings.Contains(final, "row by row") {
		t.Error("the example final verification must compare the copy set with the harness script, not row by row")
	}
}

func TestPlanningRunWrites(t *testing.T) {
	plan := normalized(t, leadSkill, "process/03-plan.md")
	for _, want := range []string{"and nothing else", "context.md", "evidence/", "`evidence/dry-run/`", "`evidence/run/phase-<nn>/`",
		"Run state and the carry-forward list belong to an executing run", "a request for a code phase has `carry-forward.md` seeded at planning"} {
		if !strings.Contains(plan, want) {
			t.Errorf("process/03-plan.md must state %q", want)
		}
	}
	if strings.Contains(plan, "writes exactly this") {
		t.Error("process/03-plan.md must not say a planning run writes exactly two things")
	}
	mustState(t, leadSkill, "guides/gate-evidence.md", "seeded from `evidence/kept-for-code-phase.md` when a code phase is requested")
	mustNotState(t, leadSkill, "guides/gate-evidence.md", "seeded at planning with one row per such check")
	mustState(t, leadSkill, "templates/carry-forward.md", "A request for a code phase has it seeded at planning", "otherwise an executing run writes it")
	mustState(t, leadSkill, "SKILL.md", "An executing run's state, or a code phase's carry-forward seed")
	for _, dir := range []string{assetRoot, "install", "../docs/agent"} {
		_ = filepath.WalkDir(dir, func(file string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			if contents, err := os.ReadFile(file); err == nil && strings.Contains(string(contents), "<run-id>/baseline/") {
				t.Errorf("%s names the baseline/ evidence location; use evidence/run/phase-00/", file)
			}
			return nil
		})
	}
}

func TestTestDispositionsHavePlaceInPhases(t *testing.T) {
	mustState(t, leadSkill, "process/03-plan.md", "The Verify table of phase `00` is the list of checks",
		"expected to fail, or not run, says so in its row with the reason", "`evidence/kept-for-code-phase.md`, which phase `00` links")
	mustState(t, leadSkill, "guides/gate-evidence.md", "the baseline phase's Verify table lists the checks")
	mustState(t, leadSkill, "playbooks/regression-baseline.md", "`evidence/kept-for-code-phase.md`")
}

func TestLegacyPointersAreGone(t *testing.T) {
	mustNotState(t, leadSkill, "guides/guardrails.md", "Follow `process/02-triage.md` on acceptable targets", "phase-timing", "templates/phase-timing")
	mustState(t, leadSkill, "guides/guardrails.md", "A version inside the reviewed ranges that clears the copy stands")
	timing := normalized(t, leadSkill, "templates/phase-timing.md")
	for _, wave := range []string{"Compatible upgrades", "Parent, runtime or service migrations", "Replacements and refactors", "| Wave |"} {
		if strings.Contains(timing, wave) {
			t.Errorf("the timing template names %q, which is not in the phase model", wave)
		}
	}
	mustState(t, leadSkill, "SKILL.md", "| The closeout's timing record | `templates/phase-timing.md` |")
	mustNotState(t, leadSkill, "guides/checkpoints.md", "## Placeholder check")
}

func TestPlanningCardsUsePhaseVocabulary(t *testing.T) {
	legacy := regexp.MustCompile(`\bW0\d\b|\bPR\b|\btier\b|\bTier\b|its own PR|investigation report|implementation approval|specification review|\bitems?\b`)
	entries, err := os.ReadDir(filepath.Join(assetRoot, leadSkill, "playbooks"))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		text := readAsset(t, leadSkill, "playbooks/"+entry.Name())
		start := strings.Index(text, "\n## Planning card\n")
		stop := strings.Index(text[start:], "stops reading here")
		if start < 0 || stop < 0 {
			t.Fatalf("%s has no bounded Planning card", entry.Name())
		}
		card, rest := text[start:start+stop], text[start+stop:]
		if hit := legacy.FindString(card); hit != "" {
			t.Errorf("%s: the Planning card speaks of %q; use the phase vocabulary", entry.Name(), hit)
		}
		// No card points into the body below its stop line.
		for _, line := range strings.Split(rest, "\n") {
			if heading, ok := strings.CutPrefix(line, "#"); ok {
				heading = strings.Trim(heading, "# ")
				if heading != "" && (strings.Contains(card, "under "+heading) || strings.Contains(card, "("+heading+")")) {
					t.Errorf("%s: the Planning card points at %q below its stop line", entry.Name(), heading)
				}
			}
		}
	}
	mustState(t, leadSkill, "playbooks/compatible-major-upgrade.md",
		"The decision policy of `process/03-plan.md` sizes it", "mapped to the call sites", "or to \"not used\"",
		"saved under `evidence/`", "the dry run's checks that reach those call sites")
	mustNotState(t, leadSkill, "playbooks/compatible-major-upgrade.md", "Owner rule: every major crossed")
	mustState(t, leadSkill, "playbooks/regression-baseline.md", "the run on the target is execution")
	mustNotState(t, leadSkill, "playbooks/regression-baseline.md", "Run it only under the run's execution authority")
}

func TestDryRunScope(t *testing.T) {
	mustState(t, leadSkill, "process/03-plan.md",
		"covers each phase's steps (the last one commits), `## Verify` on that commit, the tag in `## Checkpoint` and `## Undo`",
		"starts the project's own declared services when a check needs them, bound to loopback under a run-specific project name and removed afterwards",
		"the dry run in a disposable copy is planning, the baseline on the target is execution")
}

func TestReleaseAgeMechanism(t *testing.T) {
	mustNotState(t, leadSkill, "guides/audit-digest-detail.md", "pass the same policy to every install")
	mustState(t, leadSkill, "guides/audit-digest-detail.md", "no install passes it on the command",
		"check each target's publish time from the record against the floor", "add no flag")
	mustState(t, leadSkill, "ecosystems/npm.md", "`min-release-age` (days)", "`.npmrc`", "publish-time comparison")
	mustState(t, leadSkill, "ecosystems/pnpm.md", "`minimumReleaseAge` (minutes)", "`pnpm-workspace.yaml`", "`minimum-release-age`", "publish-time comparison")
}

func TestEcosystemCommandPrecedence(t *testing.T) {
	for _, eco := range []string{"ecosystems/npm.md", "ecosystems/pnpm.md"} {
		mustState(t, leadSkill, eco, "A digest row's command is copied exactly when present", "a row with no command", "what it does to the manifest range")
	}
	npm := section(readAsset(t, leadSkill, "ecosystems/npm.md"), "## Change")
	for _, line := range strings.Split(npm, "\n") {
		if strings.HasPrefix(line, "| Direct dependency") || strings.HasPrefix(line, "| Transitive") || strings.HasPrefix(line, "| Parent bump") {
			if strings.Contains(line, "--no-save") || strings.Contains(line, "--package-lock-only") {
				t.Errorf("npm Change row must use the digest's plain form: %s", line)
			}
		}
	}
	mustState(t, leadSkill, "ecosystems/npm.md", "`npm update <package>`: the declared range stays", "the declared range becomes `^<target>`")
}

func TestPlanSkeletonDecisionsAndMode(t *testing.T) {
	plan := readAsset(t, leadSkill, "templates/plan.md")
	for _, want := range []string{"| Request mode and publication |", "Decided by the Lead on <date> unless a row names the committer."} {
		if !strings.Contains(plan, want) {
			t.Errorf("plan skeleton must carry %q", want)
		}
	}
	if got := tableHeader(section(plan, "## Decisions taken on a default")); got != "| Decision | Default taken | Reason |" {
		t.Errorf("decisions columns = %q, want three", got)
	}
	mustState(t, leadSkill, "guides/checkpoints.md", "the line above the table says who decided and when")
	mustState(t, leadSkill, "guides/run-authority.md", "`Request mode and publication` row of `## Run`")
	if !strings.Contains(examplePlan(t), "| Request mode and publication |") || !strings.Contains(examplePlan(t), "Decided by the Lead on 2026-12-09") {
		t.Error("the example plan must carry the Request mode row and the decided-by line")
	}
}

func TestRuntimeProseAndSmallRules(t *testing.T) {
	mustState(t, leadSkill, "guides/phase-writing.md", "A phase edits documentation only where a statement would become false by the phase's change, and lists those edits")
	mustState(t, leadSkill, "guides/guardrails.md", "A phase edits documentation only where a statement would become false by its change, and lists those edits")
	mustState(t, leadSkill, "playbooks/teaching-scenario-retirement.md", "When the search finds no dependency-level teaching scenario, save one evidence file with the search terms and its result and add one decisions row")
	intake := normalized(t, leadSkill, "process/01-intake.md")
	if strings.Contains(intake, "whose status is not `audited`") || !strings.Contains(intake, "A project with an actions table in `digest.md` is audited") ||
		!strings.Contains(intake, "copies not computed (<reason>)") {
		t.Error("intake must describe an unaudited project as the digest prints it")
	}
	mustState(t, leadSkill, "SKILL.md", "A planning session runs the dry run itself or gives it to one investigator",
		"Execution gives each phase one executor and uses separate reviewers")
	mustNotState(t, leadSkill, "SKILL.md", "Start separate agents for investigation, baseline")
}

// Tool-format braces inside a fenced block are not a placeholder (08 Section 13, B15).
func TestPlanLintIgnoresToolBraces(t *testing.T) {
	dir := copyExample(t)
	edit(t, dir, "plan/phases/00-baseline.md", replaceOnce("npm --version\n", "npm --version\ndocker ps --format '{{.Names}}'\n"))
	if out, code := lintRun(t, dir); code != 0 {
		t.Fatalf("a Go-template brace in a command must not fail the lint, exit %d:\n%s", code, out)
	}
}

// Round 1 fixes, batch 2 (08 Section 13).
func TestOwnerInputBlocksOnlyDependents(t *testing.T) {
	mustState(t, leadSkill, "process/03-plan.md",
		"`## Depends on` lists only real prerequisites", "The printed order is the default apply order, not a dependency",
		"A phase that waits for a person blocks only the phases that list it",
		"the dry run is run in the order the plan will really execute, with the recommended answer applied",
		"the dry-run audit of that sequence is the prediction", "the plan states both end states",
		"The Summary's Phases table and Counts state the held end state",
		"The Blocks cell lists exactly the phases whose `## Depends on` reaches the blocked phase")
	mustState(t, "zazzles-remediation-plan-review", "SKILL.md", "`## Depends on` lists only real prerequisites", "Blocks")
}

func blocksTable(blocks string) func(string) string {
	return replaceOnce("None. Every decision in this plan has a recorded default.",
		"| # | Question | Options | Recommended | Blocks |\n| --- | --- | --- | --- | --- |\n| 1 | Size of the refactor | small or large | large, specification first | "+blocks+" |")
}

func TestPlanLintBlocksCell(t *testing.T) {
	ok := copyExample(t)
	edit(t, ok, "plan.md", blocksTable("02, 03"))
	if out, code := lintRun(t, ok); code != 0 {
		t.Fatalf("phases 02 and 03 (03 depends on 02) must pass, exit %d:\n%s", code, out)
	}
	for name, blocks := range map[string]string{"a phase that does not exist": "09", "a blocked phase with no blocked prerequisite": "04, 06"} {
		dir := copyExample(t)
		edit(t, dir, "plan.md", blocksTable(blocks))
		out, code := lintRun(t, dir)
		if code == 0 || !strings.Contains(out, "blocks-depends") {
			t.Errorf("%s: want a blocks-depends failure, exit %d:\n%s", name, code, out)
		}
	}
}

func TestRefactorSizeCounts(t *testing.T) {
	mustState(t, leadSkill, "process/03-plan.md", "`guides/refactor-size.md`", "blocks only the phases that list it")
	mustState(t, leadSkill, "guides/refactor-size.md",
		"The size limit counts the files whose change can alter behaviour",
		"Documentation and comment statements that the change makes false are written out as edits in the same phase and do not count toward the limit",
		"a page that must be rewritten is supplied whole as an evidence file the phase copies in",
		"Retiring a teaching scenario edits that scenario's own exploit check and catalog entry; that is not a test rewrite",
		"Generated files regenerated by the project's own command do not count",
		"\"the edits are not written\" is never by itself the reason for a question",
		"the split it would recommend", "the recommended default when the proceeding part is self-consistent")
}

func TestZeroClearsDryRunDecides(t *testing.T) {
	mustState(t, leadSkill, "guides/audit-digest.md",
		"only when the dry-run audit after row n's phase shows its copies gone", "otherwise the row is applied in its place",
		"the members that can move at the set's position are one phase and one command")
	mustNotState(t, leadSkill, "guides/audit-digest.md", "is one phase and one command; member rows")
	mustState(t, leadSkill, "guides/audit-digest-detail.md", "`audit query release <name> <target>` for each member", "`range_excludes`",
		"is ledgered on its own line to the phase whose row moves its parent, with an Audit gap line")
	mustState(t, leadSkill, "process/03-plan.md",
		"the set row's line carries the copies that clear in the set's phase", "a member line carries copies only when that member clears in a different phase",
		"everything else on member lines is 0 with the same disposition as the set")
}

func TestIdentityChangingLeftOpen(t *testing.T) {
	mustState(t, leadSkill, "guides/audit-digest-detail.md", "`becomes_locked_copy`",
		"the phase after which the per-phase dry-run audit no longer lists the group", "names the phase that clears the successor copy")
}

func TestPerPhaseAudits(t *testing.T) {
	mustState(t, leadSkill, "process/03-plan.md",
		"an audit is taken in the disposable copy after each change phase's commit as well as at the end",
		"each saved digest gives that phase's copies open and is what the executor's per-phase Verify compares with",
		"Output folders for the target are named per phase and per attempt")
}

func TestRegeneratedArtefactException(t *testing.T) {
	mustState(t, leadSkill, "process/03-plan.md",
		"unless a phase regenerates, by the project's own documented command, the artefact a baseline check compares",
		"its Verify states the new expected result and why", "the regenerated file is part of the phase's commit")
	mustState(t, leadSkill, "playbooks/tier-1-minor-bump.md", "the exception in `process/03-plan.md`")
}

func TestMoveAndForcedEditsShareAPhase(t *testing.T) {
	mustState(t, leadSkill, "process/03-plan.md",
		"A phase leaves the project's checks in the state its Verify states",
		"share one phase when either order as two phases would leave a commit with a check failing that passed before, or a statement false")
	mustNotState(t, leadSkill, "process/03-plan.md", "belongs in a standalone `refactor` phase, even for a patch or minor")
	mustState(t, leadSkill, "playbooks/teaching-scenario-retirement.md", "shares a phase with the dependency move")
	mustNotState(t, leadSkill, "playbooks/teaching-scenario-retirement.md", "One retirement phase per scenario, or per group sharing a fix and verification.")
}

func TestOverrideMembersCheapestRoute(t *testing.T) {
	mustState(t, leadSkill, "guides/audit-digest-detail.md",
		"Before applying an override to a child, check whether a lockfile refresh of the parent that holds the child removes or moves the affected copy",
		"`audit query why <child>`", "keep the override as the fallback")
}

func TestDeprecatedPeerTarget(t *testing.T) {
	mustState(t, leadSkill, "guides/audit-digest-detail.md",
		"When the peer's admissible target is itself deprecated or on an unsupported line, apply the smallest peer move that satisfies the range",
		"record the deprecation and the supported route not taken under decisions, never silently")
}

func TestSmallFactsBatch2(t *testing.T) {
	mustState(t, leadSkill, "process/01-intake.md", "`command.txt` beside the bundle")
	mustState(t, leadSkill, "guides/audit-digest.md", "prints the record line followed by one line per copy and a trailer line; read the first line as the record")
	mustState(t, leadSkill, "ecosystems/pnpm.md", "for another pinned version the dry run proves the command with the project's pinned tool",
		"is not a reliable probe for flags")
	mustNotState(t, leadSkill, "ecosystems/pnpm.md", "For the checked version, use")
	mustState(t, leadSkill, "playbooks/regression-baseline.md", "the audit binary's SHA-256 equals the one recorded in `## Run`")
	mustNotState(t, leadSkill, "playbooks/regression-baseline.md", "its SHA-256 equals the one recorded.", "version line equals")
	mustState(t, leadSkill, "process/03-plan.md", "`Copies: partial (<reason>)`",
		"cross-checks a zero result with the package manager's own audit in the scopes audited and records the run condition",
		"link an investigation or evidence file in its Kind cell")
	plan := readAsset(t, leadSkill, "templates/plan.md")
	for _, want := range []string{"| Coverage and run conditions |", "| Audit binary |"} {
		if !strings.Contains(plan, want) {
			t.Errorf("plan skeleton must carry %q", want)
		}
	}
	for _, want := range []string{"| Coverage and run conditions |", "| Audit binary |"} {
		if !strings.Contains(examplePlan(t), want) {
			t.Errorf("example plan must carry %q", want)
		}
	}
}

func TestPlanLintMarkupAndPipes(t *testing.T) {
	// A real unfilled hint outside a fence or code span still fails.
	dir := copyExample(t)
	edit(t, dir, "plan.md", replaceOnce("Run `2026-12-09-1`.", "Run <run-id>."))
	if out, code := lintRun(t, dir); code == 0 || !strings.Contains(out, "placeholder") {
		t.Errorf("an unfilled hint in prose must fail, exit %d:\n%s", code, out)
	}
	// Markup in a fence or an inline code span is not a placeholder.
	dir = copyExample(t)
	edit(t, dir, "plan/phases/04-marked-major.md", replaceOnce("before: return marked(source);", "before: return <Marked source={source} />;"))
	edit(t, dir, "plan/phases/03-bumps.md", replaceOnce("Expected result: ", "Expected result: the tag `<Box>` stays. "))
	if out, code := lintRun(t, dir); code != 0 {
		t.Errorf("markup inside a fence or code span must pass, exit %d:\n%s", code, out)
	}
	// A ledger cell may hold an escaped pipe or a code span with a pipe pair.
	dir = copyExample(t)
	edit(t, dir, "plan.md", replaceOnce("| `dep:package.json:left-pad` | dependency | 2 | 01 |", "| `dep:package.json:left-pad` | dependency, `a||b` and x\\|y | 2 | 01 |"))
	if out, code := lintRun(t, dir); code != 0 {
		t.Errorf("a ledger cell with a pipe in a code span or escaped must pass, exit %d:\n%s", code, out)
	}
}

// Round 2 fixes (08 Section 13).
func TestUndoIsNeverTheAnswerToAFailedPrecondition(t *testing.T) {
	mustState(t, leadSkill, "guides/phase-writing.md",
		"Every phase starts with a precondition step that changes nothing: the branch, a clean tree, the previous phase's commit and the tools",
		"A precondition mismatch means stop and report, never `## Undo`",
		"`## If a step fails` names, for each step, whether the checkout has been changed by then",
		"`## Undo` applies only from the first changing step on",
		"`## Undo` first checks that the tree's changes are the phase's own (only the files the phase names differ) before any destructive command, and otherwise stops")
	mustState(t, leadSkill, "process/05-implement.md", "A precondition mismatch means stop and report, never `## Undo`")
	mustState(t, "zazzles-remediation-plan-review", "SKILL.md", "precondition step", "never `## Undo`")
	hint := readAsset(t, leadSkill, "templates/plan-phase.md")
	if !strings.Contains(hint, "### Step 1: Check the preconditions") || !strings.Contains(hint, "never Undo") {
		t.Error("the phase skeleton must open with a precondition step and say a mismatch is never Undo")
	}
	for _, name := range []string{"00-baseline.md", "01-removals.md", "02-refresh-set.md", "03-bumps.md", "04-marked-major.md", "05-overrides.md", "06-final-verification.md"} {
		phase := examplePhase(t, name)
		if !strings.Contains(strings.SplitN(section(phase, "## Steps"), "### Step 2", 2)[0], "precondition") {
			t.Errorf("%s: Step 1 must check the preconditions", name)
		}
	}
	for _, name := range []string{"01-removals.md", "02-refresh-set.md", "03-bumps.md", "04-marked-major.md", "05-overrides.md"} {
		undo := section(examplePhase(t, name), "## Undo")
		if strings.Index(undo, "git status --short") < 0 || strings.Index(undo, "git status --short") > strings.Index(undo, "git reset --hard") {
			t.Errorf("%s: Undo must check the tree before the destructive command", name)
		}
	}
	// The lint requires the precondition step.
	dir := copyExample(t)
	edit(t, dir, "plan/phases/02-refresh-set.md", replaceOnce("### Step 1: Check the preconditions", "### Step 1: Refresh"))
	if out, code := lintRun(t, dir); code == 0 || !strings.Contains(out, "precondition-step") {
		t.Errorf("lint must fail a phase whose first step is not the precondition step, exit %d:\n%s", code, out)
	}
}

func TestCommitVerifyCheckpointOrder(t *testing.T) {
	mustState(t, leadSkill, "guides/phase-writing.md",
		"The last step of a change phase commits the phase's files",
		"`## Verify` runs on that commit and its last row is the audit of that commit compared with the saved per-phase copy list (`copies.txt`)",
		"`## Checkpoint` is the tag, the saved description and, when granted, the push and draft pull request",
		"returns the branch to the previous commit of the branch and removes the tag if made",
		"When Verify fails after the commit: run `## Undo`, then stop and report")
	mustState(t, leadSkill, "process/05-implement.md", "The last step of the phase commits its files", "`## Verify` runs on that commit")
	mustNotState(t, leadSkill, "process/05-implement.md", "Commit the phase with the message in `## Checkpoint`")
	skeleton := readAsset(t, leadSkill, "templates/plan-phase.md")
	if strings.Contains(skeleton, "Commit message:") || !strings.Contains(skeleton, "Audit of this commit") {
		t.Error("the skeleton must put the commit in the last step and the audit of that commit last in Verify")
	}
	for _, name := range []string{"01-removals.md", "02-refresh-set.md", "03-bumps.md", "04-marked-major.md", "05-overrides.md"} {
		phase := examplePhase(t, name)
		steps := section(phase, "## Steps")
		if last := steps[strings.LastIndex(steps, "### Step"):]; !strings.Contains(last, "git commit") {
			t.Errorf("%s: the last step must commit", name)
		}
		if !strings.Contains(section(phase, "## Verify"), "Audit of this commit") || strings.Contains(section(phase, "## Checkpoint"), "Commit message") {
			t.Errorf("%s: Verify must end with the audit of the commit, and Checkpoint must not carry the commit", name)
		}
	}
}

func TestToolAndImageIdentity(t *testing.T) {
	mustState(t, leadSkill, "process/03-plan.md",
		"the version the dry run used and the accepted difference written as a rule the executor can test (exact, or the same major and minor)",
		"otherwise stop and report", "a testable pattern, never \"a newer patch release\"",
		"The audit binary's identity is its SHA-256 and the audit build in the digest header, since its `version` output may be only `dev`")
	mustState(t, leadSkill, "playbooks/regression-baseline.md", "the audit build in the digest header")
}

func TestPlanGoesStale(t *testing.T) {
	mustState(t, leadSkill, "process/03-plan.md",
		"`## Run` records the plan time", "Each expected result that depends on the registry or on advisory data on the day is the dry run's",
		"stops and reports (never \"close enough\")", "the Lead re-runs the dry run and revises the plan",
		"Add no resolution-pinning flag an ecosystem file does not document for the tool version")
	mustState(t, leadSkill, "process/05-implement.md", "a different resolution or a different audit count", "never \"close enough\"", "re-runs the dry run")
	if !strings.Contains(readAsset(t, leadSkill, "templates/plan.md"), "| Plan time |") || !strings.Contains(examplePlan(t), "| Plan time |") {
		t.Error("the plan skeleton and example need a Plan time row")
	}
}

func TestNoHiddenToDos(t *testing.T) {
	mustState(t, leadSkill, "guides/phase-writing.md",
		"Anything someone must still do before a phase is in that phase's `## Depends on` as a named pending step with its owner and the evidence it produces, and in the plan's decisions",
		"evidence files hold evidence only", "cites what was read (release notes, upgrade guide, type declarations) and what was not",
		"says so under `## Depends on` as a pending read", "proceed on the dry-run evidence")
	mustState(t, "zazzles-remediation-plan-review", "SKILL.md", "no pending step outside the plan")
}

func TestEveryAuditChecksTheKey(t *testing.T) {
	mustState(t, "zazzles-remediation-plan-review", "SKILL.md", "each audit command in every phase")
	for _, name := range []string{"02-refresh-set.md", "03-bumps.md", "06-final-verification.md"} {
		if !strings.Contains(examplePhase(t, name), `test -n "$NVD_API_KEY"`) {
			t.Errorf("%s: the audit in this phase must be preceded by the key check", name)
		}
	}
}

func TestUndoAndFailurePathsAreLiteral(t *testing.T) {
	mustState(t, leadSkill, "guides/phase-writing.md",
		"The Undo expected result is the command's output", "equal to the previous phase's commit recorded in the phase",
		"A check that fails silently prints its reason, and the phase adds the command that shows it")
}

func TestWritesOutsideTheRepository(t *testing.T) {
	if !strings.Contains(readAsset(t, leadSkill, "templates/plan.md"), "| Writes outside the checkout |") || !strings.Contains(examplePlan(t), "| Writes outside the checkout |") {
		t.Error("the plan skeleton and example need a Writes outside the checkout row")
	}
	mustState(t, leadSkill, "process/03-plan.md", "what the run writes outside the checkout")
}

func TestOverrideDiscovery(t *testing.T) {
	mustState(t, leadSkill, "process/02-triage.md", "Read the manifest's override declarations", "npm `overrides`", "before forming phases", "the digest may not mention them")
	mustState(t, leadSkill, "process/03-plan.md",
		"each candidate resolution (keep; remove; remove with the parent refreshed), each previewed and audited",
		"may add an in-range refresh of a parent the digest does not move", "`derived by planner`")
}

func TestDependsOnVersusByteExact(t *testing.T) {
	mustState(t, leadSkill, "guides/phase-writing.md",
		"`## Depends on` lists functional prerequisites (what the phase needs to work)",
		"expected results assume phases", "when an earlier independent phase is held, the Lead re-runs the dry run for the held order")
}

func TestLintFenceLength(t *testing.T) {
	mustState(t, leadSkill, "guides/phase-writing.md", "four backticks or tildes", "links the saved output file and gives the deciding line")
	// An inner three-backtick line inside a four-backtick fence does not close the block or open a section.
	dir := copyExample(t)
	edit(t, dir, "plan/phases/03-bumps.md", replaceOnce("Expected result: ", "````text\n```\n## Not a heading\n<Marked/>\n```\n````\n\nExpected result: "))
	if out, code := lintRun(t, dir); code != 0 {
		t.Errorf("a shorter inner fence must not end a longer one, exit %d:\n%s", code, out)
	}
	// A tilde fence is a fence.
	dir = copyExample(t)
	edit(t, dir, "plan/phases/03-bumps.md", replaceOnce("Expected result: ", "~~~text\n## Not a heading\n<Marked/>\n~~~\n\nExpected result: "))
	if out, code := lintRun(t, dir); code != 0 {
		t.Errorf("a tilde fence must hide its content, exit %d:\n%s", code, out)
	}
	// <br> in a table cell is not a placeholder.
	dir = copyExample(t)
	edit(t, dir, "plan/phases/03-bumps.md", replaceOnce("| Version | `npm ls axios` | one entry, 1.7.9 |", "| Version | `npm ls axios` | one entry<br>1.7.9 |"))
	if out, code := lintRun(t, dir); code != 0 {
		t.Errorf("<br> in a table cell must pass, exit %d:\n%s", code, out)
	}
	// A section heading after an unclosed longer fence still counts: a real heading mutation fails.
	dir = copyExample(t)
	edit(t, dir, "plan/phases/03-bumps.md", replaceOnce("## If a step fails", "### If a step fails"))
	if out, code := lintRun(t, dir); code == 0 || !strings.Contains(out, "phase-sections") {
		t.Errorf("a missing section must still fail, exit %d:\n%s", code, out)
	}
	mustState(t, leadSkill, "templates/plan-phase.md", "saved output file")
}

func TestRuntimeFieldNames(t *testing.T) {
	text := digestGuideText(t)
	for _, wrong := range []string{"`current_source`", "`impact_unavailable`"} {
		if strings.Contains(text, wrong) {
			t.Errorf("the digest guides name %s, which the runtime record does not have", wrong)
		}
	}
	mustState(t, leadSkill, "playbooks/runtime-upgrade.md", "companion's `runtime.impact_unavailable`", "companion's `runtime.current_source`", "`runtime.impact_more`")
	mustState(t, leadSkill, "guides/audit-digest.md", "`runtime.impact` in the record")
}

func TestSmallRulesBatch3(t *testing.T) {
	mustState(t, leadSkill, "playbooks/regression-baseline.md",
		"Run an intermittent check on the unchanged tree N times in the dry run, record the failure envelope",
		"a deterministic form of the same checks (same files and assertions, no changed timeout or retry) as the deciding check, recorded as a default")
	mustState(t, leadSkill, "process/03-plan.md", "a project script that cannot meet the loopback rule", "`Not verified as written`",
		"the request reserves the plan review", "stops after the lint and says so")
	mustState(t, leadSkill, "SKILL.md", "then stop (after the lint, saying so, when the request reserves the plan review)", "print no further")
	mustNotState(t, leadSkill, "process/03-plan.md", "`guides/gate-evidence.md`")
	mustNotState(t, leadSkill, "playbooks/teaching-scenario-retirement.md", "`guides/gate-evidence.md`")
	mustState(t, leadSkill, "ecosystems/npm.md", "a copy that has only the manifest and lockfile", "removal rows", "read for affected copies only")
}

// Owner directive: pull request topology (08 Section 13).
func TestPullRequestTopologyRule(t *testing.T) {
	mustState(t, leadSkill, "process/03-plan.md",
		"Decide per change phase how its pull request is delivered",
		"`parallel`: the pull request targets the run's base branch",
		"its `## Depends on` lists nothing but the baseline", "dry-ran it alone on the base",
		"saved under `evidence/dry-run/alone-<nn>/`", "`stacked on <nn>`",
		"A phase stacks on the nearest phase it needs, not on the previous phase by position",
		"never merged by hand", "recommends a merge order", "severity cleared, critical first",
		"stays the verified combined result and the reference for the final audit",
		"Never claim `parallel` without the alone-run", "not proven alone", "the checkpoints are local branches and tags")
	mustState(t, leadSkill, "guides/pr-topology.md",
		"`<run branch>-<nn>-<slug>`", "applying the phase alone", "alone-run expectations", "cut on its predecessor's branch",
		"unmerged prerequisite", "A shared lockfile can conflict at integration", "never retargets", "earlier runs", "new branch names")
	mustNotState(t, leadSkill, "guides/pr-topology.md", "Use an independent draft when an item can pass its specification")
	mustState(t, leadSkill, "process/05-implement.md",
		"`--repo`, `--base` and `--head` written out from the phase's `## Checkpoint`",
		"the base of a stacked draft is its predecessor's branch while that is unmerged", "never retargets",
		"left untouched", "new branch names", "expectations that match how it was cut")
	mustState(t, "zazzles-remediation-plan-review", "SKILL.md", "Delivery", "alone-run evidence", "follows `## Depends on`", "shared files and merge order")
	mustState(t, stackSkill, "SKILL.md", "plan's `Delivery` column")
	mustNotState(t, leadSkill, "process/07-pull-request.md", "the repository's integration branch for the bottom item")
	if size := len(readAsset(t, leadSkill, "guides/pr-topology.md")); size > 4300 {
		t.Errorf("pr-topology is %d bytes, cap 4300", size)
	}
}

func TestPlanTopologySkeleton(t *testing.T) {
	plan := readAsset(t, leadSkill, "templates/plan.md")
	if got := subheadings(section(plan, "## Summary")); !slices.Contains(got, "Pull requests") {
		t.Errorf("plan skeleton summary subsections = %q", got)
	}
	mustState(t, leadSkill, "templates/plan-phase.md", "Pull request branch", "base", "expectations")
}

func TestExampleTopology(t *testing.T) {
	plan := examplePlan(t)
	for _, want := range []string{"### Pull requests", "| parallel |", "| stacked on 02 |", "| none |"} {
		if !strings.Contains(plan, want) {
			t.Errorf("the example plan must carry %q", want)
		}
	}
	for _, nn := range []string{"01", "02", "04", "05"} {
		if _, err := os.Stat("testdata/plan-example/evidence/dry-run/alone-" + nn); err != nil {
			t.Errorf("parallel phase %s needs its alone-run folder: %v", nn, err)
		}
	}
}

func TestPlanLintTopology(t *testing.T) {
	for _, test := range []struct {
		name, check string
		mutate      func(t *testing.T, dir string)
	}{
		{"no Pull requests subsection", "plan-sections", func(t *testing.T, dir string) {
			edit(t, dir, "plan.md", replaceOnce("### Pull requests", "### Publication"))
		}},
		{"no Delivery column", "delivery-column", func(t *testing.T, dir string) {
			edit(t, dir, "plan.md", regexReplace(`\| Depends on \| Delivery \|`, "| Depends on |"))
		}},
		{"invalid delivery value", "delivery-value", func(t *testing.T, dir string) {
			edit(t, dir, "plan.md", replaceOnce("| stacked on 02 |", "| sideways |"))
		}},
		{"stack on a later phase", "delivery-value", func(t *testing.T, dir string) {
			edit(t, dir, "plan.md", replaceOnce("| stacked on 02 |", "| stacked on 05 |"))
		}},
		{"stack on a phase that does not exist", "delivery-value", func(t *testing.T, dir string) {
			edit(t, dir, "plan.md", replaceOnce("| stacked on 02 |", "| stacked on 09 |"))
		}},
		{"parallel without an alone-run folder", "alone-evidence", func(t *testing.T, dir string) {
			if err := os.RemoveAll(filepath.Join(dir, "evidence/dry-run/alone-02")); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := copyExample(t)
			test.mutate(t, dir)
			out, code := lintRun(t, dir)
			if code == 0 || !strings.Contains(out, test.check) {
				t.Errorf("want a %s failure, exit %d:\n%s", test.check, code, out)
			}
		})
	}
}

// Round 3 fixes (08 Section 13).
func TestEveryBranchHasExpectationsFromItsOwnCut(t *testing.T) {
	mustState(t, leadSkill, "guides/pr-topology.md",
		"every pull-request branch is verified with expectations from a dry run of exactly how it is cut",
		"`evidence/dry-run/stacked-<nn>-on-<mm>/`",
		"may use the serial expectations only when its stack parent chain equals the serial apply order up to that phase, and the plan says so")
	mustNotState(t, leadSkill, "guides/pr-topology.md", "verified with the serial expectations")
	mustState(t, leadSkill, "process/03-plan.md", "`evidence/dry-run/stacked-<nn>-on-<mm>/`")
	if _, err := os.Stat("testdata/plan-example/evidence/dry-run/stacked-03-on-02"); err != nil {
		t.Errorf("the example needs the stacked-03-on-02 folder: %v", err)
	}
	dir := copyExample(t)
	if err := os.RemoveAll(filepath.Join(dir, "evidence/dry-run/stacked-03-on-02")); err != nil {
		t.Fatal(err)
	}
	if out, code := lintRun(t, dir); code == 0 || !strings.Contains(out, "stacked-evidence") {
		t.Errorf("a stacked phase with no evidence folder must fail, exit %d:\n%s", code, out)
	}
	edit(t, dir, "plan/phases/03-bumps.md", replaceOnce("## Checkpoint\n\n", "## Checkpoint\n\nIts stack parent chain equals the serial apply order up to this phase.\n\n"))
	if out, code := lintRun(t, dir); code != 0 {
		t.Errorf("the stated serial equivalence must pass, exit %d:\n%s", code, out)
	}
}

func TestPhaseWithNoTrackedChangeOpensNoPullRequest(t *testing.T) {
	mustState(t, leadSkill, "process/03-plan.md",
		"Plan documents, evidence and checkpoint descriptions stay under the ignored `.zazzles/runs/<run-id>/` and are not committed by default",
		"is `Delivery: none` and opens no pull request", "the baseline, since the framework install is committed before planning",
		"A request may ask for the plan documents to be committed; then phase 00 commits them")
	mustNotState(t, leadSkill, "process/03-plan.md", "committed on the run branch in phase 00 and updated per phase")
	mustState(t, leadSkill, "process/05-implement.md", "not committed by default")
	mustNotState(t, leadSkill, "process/05-implement.md", "git add -f")
	mustState(t, leadSkill, "guides/pr-topology.md", "a phase that changes no tracked file opens no pull request", "stay local by default")
	baseline := examplePhase(t, "00-baseline.md")
	if strings.Contains(baseline, "git commit") || strings.Contains(baseline, "git add") {
		t.Error("the example baseline commits nothing")
	}
	if !strings.Contains(baseline, "No commit: this phase changes no tracked file") {
		t.Error("the example baseline must say it has no commit")
	}
	if !strings.Contains(examplePlan(t), "| 00 | none | zazzles/2026-12-09-1 |") {
		t.Error("the example baseline row of the Pull requests table must be none")
	}
	// Phase 00 may also be parallel (the plan documents committed on request).
	dir := copyExample(t)
	edit(t, dir, "plan/phases/00-baseline.md", replaceOnce("## Verify\n\n", "## Verify\n\nSaved list: `copies-00.txt`.\n\n"))
	edit(t, dir, "plan.md", regexReplace(`(?m)^(\| 00 \| \[Baseline\].*\| None \| )none( \|)$`, "${1}parallel${2}"))
	edit(t, dir, "plan/phases/00-baseline.md", replaceOnce("## Checkpoint\n\n", "## Checkpoint\n\nBody `.zazzles/runs/2026-12-09-1/checkpoints/00-baseline.pr.md`, checked by `grep -n -E \"$HOME|/tmp/\"` with no match. "))
	if out, code := lintRun(t, dir); code != 0 {
		t.Errorf("phase 00 parallel must pass, exit %d:\n%s", code, out)
	}
}

func TestPullRequestsTable(t *testing.T) {
	const header = "| Phase | Delivery | Branch | Cut on | Reason | Expectations | Copies open | Files changed |"
	if got := tableHeader(section(readAsset(t, leadSkill, "templates/plan.md"), "### Pull requests")); got != header {
		t.Errorf("skeleton Pull requests table = %q", got)
	}
	if got := tableHeader(section(examplePlan(t), "### Pull requests")); got != header {
		t.Errorf("example Pull requests table = %q", got)
	}
	mustState(t, leadSkill, "process/03-plan.md", "`Clears` and `Open after` in the Phases table hold for the serial run branch only")
	dir := copyExample(t)
	edit(t, dir, "plan.md", replaceOnce("| Phase | Delivery | Branch |", "| Phase | Branch |"))
	if out, code := lintRun(t, dir); code == 0 || !strings.Contains(out, "pr-table") {
		t.Errorf("a wrong Pull requests header must fail, exit %d:\n%s", code, out)
	}
}

func TestMergeOrderRules(t *testing.T) {
	mustState(t, leadSkill, "process/03-plan.md",
		"a parallel phase that clears nothing but is the stack parent of a phase that clears copies is ordered by the highest severity its stack clears",
		"replays the recommended order once in the dry run", "`evidence/dry-run/merge-order/`",
		"other merge orders have no saved expectations", "after any regenerate the phase's Verify decides",
		"equals the serial end state byte for byte")
	if _, err := os.Stat("testdata/plan-example/evidence/dry-run/merge-order"); err != nil {
		t.Errorf("the example needs its merge-order replay: %v", err)
	}
}

func TestCutAndReturnSequence(t *testing.T) {
	mustState(t, leadSkill, "guides/phase-writing.md",
		"After the serial commit, Verify and tag, cut the pull request branch", "parallel from the base, stacked from its parent's branch",
		"verify with that branch's expectations", "return to the serial run branch and restore the installed dependencies to the serial lockfile",
		"removes the phase's pull-request branch as well, children first", "A pull-request branch gets no tag", "the branch itself")
	mustState(t, leadSkill, "templates/plan-phase.md", "cut the pull request branch")
	for _, name := range []string{"02-refresh-set.md", "03-bumps.md"} {
		cp := section(examplePhase(t, name), "## Checkpoint")
		if !strings.Contains(cp, "git switch -c") || !strings.Contains(cp, "git switch zazzles/2026-12-09-1") || !strings.Contains(cp, "npm ci") {
			t.Errorf("%s: the Checkpoint must type out the cut and the return", name)
		}
		if !strings.Contains(section(examplePhase(t, name), "## Undo"), "git branch -D") {
			t.Errorf("%s: Undo must remove the pull-request branch", name)
		}
	}
}

func TestInstallingNotesNewerLint(t *testing.T) {
	text, err := os.ReadFile("../docs/agent/installing.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(strings.Fields(string(text)), " "), "a plan written with the earlier revision may fail the newer lint") {
		t.Error("docs/agent/installing.md must say an older plan may fail the newer lint")
	}
}

func TestRound3SmallRules(t *testing.T) {
	mustState(t, leadSkill, "playbooks/regression-baseline.md", "stops the whole process tree it started", "N is 10, and more when the first ten are mixed")
	mustState(t, leadSkill, "guides/parallel-work.md", "no process it started remains and the port is free", "separate sessions on one host share ports",
		"host-wide lock file", "under the system temp directory", "the process answering is the one it started")
	mustState(t, leadSkill, "process/03-plan.md",
		"re-qualify it against the starting evidence (rerun the starting audit, compare with the saved digest), pin its SHA-256, and rerun the dry run with it",
		"phase 00 stops when the tool on disk differs",
		"a row whose Decision cell starts with `Audit gap:`",
		"every phase's `## Undo` is run once",
		"with `--out` at the same relative path the executor will use",
		"the digests into `evidence/dry-run/`")
	mustState(t, leadSkill, "templates/plan.md", "Audit gap:")
	mustState(t, "zazzles-remediation-plan-review", "SKILL.md", "list for the audit's maintainers")
	mustState(t, leadSkill, "templates/investigation-report.md", "evidence/investigations/<group-id>/report.md")
	mustNotState(t, leadSkill, "templates/investigation-report.md", "`.zazzles/runs/<run-id>/investigations/")
	mustState(t, leadSkill, "playbooks/teaching-scenario-retirement.md",
		"A pin that exists only as statements", "is retired in the phase that moves the dependency", "wording true before and after",
		"listed as retired in that phase, not under kept-for-code-phase")
	mustState(t, leadSkill, "guides/audit-digest-detail.md", "the smallest move that satisfies the declared peer range", "route not taken", "would also remove an override")
	mustState(t, leadSkill, "playbooks/parent-upgrade.md", "a deprecated release inside the declared range")
	mustState(t, leadSkill, "guides/run-authority.md", "Use the digest's target; a lower `minimum` alternative is taken only when the row's own target is blocked")
	mustNotState(t, leadSkill, "guides/run-authority.md", "Prefer the lowest supported release")
	mustNotState(t, leadSkill, "guides/audit-digest-detail.md", "blocked or sized large")
	mustState(t, leadSkill, "templates/plan-phase.md", "No commit: this phase changes no tracked file")
	if !strings.Contains(examplePhase(t, "06-final-verification.md"), "No commit: this phase changes no tracked file") {
		t.Error("the example final verification must say it has no commit")
	}
	mustState(t, leadSkill, "guides/phase-writing.md",
		"the wrapper may come from the request or from the operator's environment notes", "an unkeyed run must be detectable",
		"`grep -c '\"keyed\": *true'` on its `raw/run.json`",
		"commit hashes are captured into a file by the step that creates them and compared from it",
		"print only the deciding lines", "names any line that is the executor's own")
	mustState(t, leadSkill, "templates/plan.md", "Review status")
	mustState(t, leadSkill, "ecosystems/npm.md", "npm pkg delete 'overrides[<name>@<from>]'", "may add a final newline", "prefer a patch file for a hand edit")
	mustState(t, leadSkill, "SKILL.md", "At plan sign-off the planner must run the self-check in `process/03-plan.md` on its own plan")
}

// Owner decision: nothing machine-local is published (08 Section 13).
func TestNothingMachineLocalIsPublished(t *testing.T) {
	mustState(t, leadSkill, "guides/phase-writing.md",
		"The pull request body is the checkpoint description rendered for publication",
		"no absolute local path, user or host name, temp directory, tool binary location, wrapper text, or reference to a credential file",
		"`.zazzles/runs/<run-id>/checkpoints/<nn>-<slug>.pr.md`", "the body does not link to the plan documents",
		"Commit messages follow the same rule", "operator-specific absolute paths",
		"recorded once in `context.md` and in `## Run`", "through variables phase 00's tool check exports and verifies", "`ZAZZLES_AUDIT`")
	mustState(t, leadSkill, "process/05-implement.md", "`.pr.md`", "before `gh pr create --body-file`", "expecting no match")
	mustState(t, leadSkill, "guides/guardrails.md", "Publish a machine-local path, user name or credential-file location", "assume the repository is public")
	mustState(t, leadSkill, "templates/plan-phase.md", ".pr.md")
	for _, name := range []string{"00-baseline.md", "01-removals.md", "02-refresh-set.md", "03-bumps.md", "04-marked-major.md", "05-overrides.md", "06-final-verification.md"} {
		phase := examplePhase(t, name)
		if strings.Contains(phase, "\naudit run") || strings.Contains(phase, "`audit run") {
			t.Errorf("%s: audit must be run through $ZAZZLES_AUDIT", name)
		}
	}
	for _, name := range []string{"01-removals.md", "02-refresh-set.md", "03-bumps.md", "04-marked-major.md", "05-overrides.md"} {
		cp := section(examplePhase(t, name), "## Checkpoint")
		if !strings.Contains(cp, ".pr.md") || !strings.Contains(cp, "grep -n -E") {
			t.Errorf("%s: the Checkpoint must name its .pr.md body and the scrub check", name)
		}
	}
	// The lint requires it of every change phase.
	dir := copyExample(t)
	edit(t, dir, "plan/phases/02-refresh-set.md", func(text string) string { return strings.ReplaceAll(text, ".pr.md", ".md") })
	if out, code := lintRun(t, dir); code == 0 || !strings.Contains(out, "pr-body-check") {
		t.Errorf("a change phase with no .pr.md scrub check must fail, exit %d:\n%s", code, out)
	}
}

// Round 3 fixes, batch 2 (08 Section 13).
func TestPullRequestSequenceFailureRouting(t *testing.T) {
	mustState(t, leadSkill, "guides/phase-writing.md",
		"phase 00's precondition step checks that no local or remote branch and no tag matching the run's names already exists",
		"`git branch --list`", "`git ls-remote --heads`", "and stops otherwise",
		"`## If a step fails` has an entry for each block of the pull-request sequence (cut, apply, verify, return, push, create)",
		"ends with the checkout back on the serial run branch at its tagged commit with the serial lockfile installed",
		"limited to the phase's own files and its own branch",
		"before deleting a branch the phase checks it is the phase's own (its name and the start commit the cut step recorded)",
		"once a branch is pushed or a draft is open, the executor never deletes the remote branch or closes the pull request: it stops and reports the branch and pull request",
		"a failed pull-request branch does not undo the serial commit", "serial verified, pull request not opened", "phases that do not stack on it")
	mustState(t, "zazzles-remediation-plan-review", "SKILL.md", "pull-request sequence", "never deletes a pushed branch", "serial verified, pull request not opened")
	for _, name := range []string{"02-refresh-set.md", "03-bumps.md"} {
		fail := section(examplePhase(t, name), "## If a step fails")
		for _, want := range []string{"cut, apply or verify", "git branch -D", "cut-0", "never deletes", "serial verified, pull request not opened"} {
			if !strings.Contains(fail, want) {
				t.Errorf("%s: If a step fails must carry %q", name, want)
			}
		}
	}
	if cp := section(examplePhase(t, "02-refresh-set.md"), "## Checkpoint"); !strings.Contains(cp, "> .zazzles/ephemeral/") {
		t.Error("the cut step must record the start commit")
	}
	// Phase 00 checks that the run's names are free.
	if !strings.Contains(examplePhase(t, "00-baseline.md"), "git branch --list 'zazzles/2026-12-09-1*'") {
		t.Error("example phase 00 must check that the run's branch names are free")
	}
	dir := copyExample(t)
	edit(t, dir, "plan/phases/00-baseline.md", regexReplace(`git branch --list [^\n]*\n`, ""))
	if out, code := lintRun(t, dir); code == 0 || !strings.Contains(out, "branch-check") {
		t.Errorf("lint must fail a phase 00 with no branch check, exit %d:\n%s", code, out)
	}
}

func TestLaterPreconditionsUsePhase00Rule(t *testing.T) {
	mustState(t, leadSkill, "guides/phase-writing.md",
		"Precondition steps of later phases apply phase 00's tool-acceptance rule (the same command and rule), never literal version strings stricter than it")
	mustState(t, "zazzles-remediation-plan-review", "SKILL.md", "phase 00's tool-acceptance rule")
	for _, name := range []string{"01-removals.md", "03-bumps.md", "06-final-verification.md"} {
		if !strings.Contains(examplePhase(t, name), "phase 00's tool check") {
			t.Errorf("%s: the precondition step must apply phase 00's tool check", name)
		}
	}
}

func TestServicesAndUndoVariants(t *testing.T) {
	mustState(t, leadSkill, "guides/phase-writing.md",
		"Every phase that starts a service checks first that its ports are free and no resource of the run's project name is left over",
		"and tears the services down on a Verify failure before `## Undo`",
		"Undo expected results cover the variants the executor can see (for example \"no tag to remove\" when Undo runs before the tag exists)",
		"the check is on the bundle's run record, not on the environment")
	mustState(t, "zazzles-remediation-plan-review", "SKILL.md", "after every audit command in every phase, including the baseline and the final verification")
	if !strings.Contains(section(examplePhase(t, "02-refresh-set.md"), "## Undo"), "no tag to remove") {
		t.Error("the example Undo must say what the executor sees when no tag exists")
	}
}

func TestExpectedResultsHoldForPlanTime(t *testing.T) {
	if !strings.Contains(readAsset(t, leadSkill, "templates/plan.md"), "| Expected results hold for |") || !strings.Contains(examplePlan(t), "| Expected results hold for |") {
		t.Error("the plan skeleton and example need an Expected results hold for row")
	}
}

// Execution round 1 (08 Section 13).
func TestAttributionPlaces(t *testing.T) {
	mustState(t, leadSkill, "guides/phase-writing.md",
		"plus the executing session's commit trailer, if its instructions require one, as a final paragraph",
		"attribution line of the executing session, if required", "expected results never depend on them",
		"the scrub check runs after they are added")
	mustState(t, leadSkill, "process/05-implement.md", "the executing session's instructions require", "attribution")
	mustState(t, leadSkill, "templates/plan-phase.md", "attribution line of the executing session, if required")
	for _, name := range []string{"01-removals.md", "02-refresh-set.md"} {
		phase := examplePhase(t, name)
		if !strings.Contains(phase, "plus the executing session's commit trailer, if its instructions require one, as a final paragraph") ||
			!strings.Contains(phase, "attribution line of the executing session, if required") {
			t.Errorf("%s must leave the attribution places", name)
		}
	}
}

func TestTimingAndEndState(t *testing.T) {
	mustState(t, leadSkill, "guides/phase-writing.md",
		"the first step writes the time with `date -u +%Y-%m-%dT%H:%M:%SZ` to `evidence/run/phase-<nn>/start.txt` and the last step to `end.txt`",
		"The Checkpoint's last line states the end state: the branch the checkout must be on and a clean tree, with the command and expected output")
	mustState(t, leadSkill, "templates/plan-phase.md", "start.txt", "end.txt", "End state")
	for _, name := range []string{"00-baseline.md", "01-removals.md", "02-refresh-set.md", "03-bumps.md", "06-final-verification.md"} {
		phase := examplePhase(t, name)
		if !strings.Contains(phase, "start.txt") || !strings.Contains(phase, "end.txt") {
			t.Errorf("%s must write its start and end times", name)
		}
		if cp := section(phase, "## Checkpoint"); !strings.Contains(cp, "End state:") {
			t.Errorf("%s: the Checkpoint must end with its end state", name)
		}
	}
}

func TestVerifyRowsAndLooseOutput(t *testing.T) {
	mustState(t, leadSkill, "guides/phase-writing.md",
		"A Verify row that repeats an earlier step's check names that step or repeats the command; no row is left without a command",
		"where a step's output is only displayed, the step says so; where it is evidence, the command writes it to a file under `evidence/run/phase-<nn>/`",
		"a command whose output varies by host or service (a push prints remote hints) prints an exit status line (`...; echo \"push exit $?\"`) and the phase compares that")
}

func TestFinalVerificationListsPullRequests(t *testing.T) {
	mustState(t, leadSkill, "guides/pr-topology.md",
		"The final verification lists the run's pull requests with numbers, draft state, base and head (`gh pr list --json number,isDraft,baseRefName,headRefName`) and checks that the default branch is untouched")
	if final := examplePhase(t, "06-final-verification.md"); !strings.Contains(final, "gh pr list") || !strings.Contains(final, "git rev-parse --short main") {
		t.Error("the example final verification must list the pull requests and check the default branch")
	}
}

func TestSerialCommitBranches(t *testing.T) {
	for _, file := range []string{"guides/pr-topology.md", "guides/phase-writing.md"} {
		mustState(t, leadSkill, file, "may be created at the serial commit (same tree, no re-apply)", "the pull request then shows the serial commit")
	}
	mustState(t, leadSkill, "guides/pr-topology.md", "Branches whose chain differs are cut and re-applied")
}

func TestMergeOrderAcrossStacks(t *testing.T) {
	mustState(t, leadSkill, "process/03-plan.md",
		"order whole stacks and parallel phases by the highest severity each clears, critical first",
		"a parallel phase that is not part of a stack is placed where the serial order applies it when its severity ties or is lower",
		"the recommended order equals the serial apply order whenever that satisfies the severity rule (no replay needed then)",
		"when it differs, the replay rule applies")
}

func TestPullRequestBodiesAtPlanTime(t *testing.T) {
	mustState(t, leadSkill, "guides/phase-writing.md",
		"the planner supplies the body as a template under `evidence/pr-bodies/` and a small renderer or explicit fill-in lines that take the values the run produced (changed files, moved lockfile entries, check and audit results)",
		"a body pre-written with results is allowed only where the executor's Verify has already compared those results and stops on any difference")
}

func TestOperatorVariablesAndServices(t *testing.T) {
	mustState(t, leadSkill, "guides/phase-writing.md",
		"The values are recorded once in `context.md` and in `## Run`; each phase's precondition step and each later command block that needs them begins with the same assignment lines, copied",
		"A wrapper is the operator's keyed-audit form copied exactly, with the key file reached through a variable",
		"(containers: project label; processes: listeners on the run's ports and processes whose working directory is the checkout)",
		"Undo after a push keeps the local branch once its remote exists, so a retry does not meet a taken remote name with no local counterpart; the phase reports and stops",
		"A retry uses a new suffix decided by the Lead")
}

func TestPublicationRehearsal(t *testing.T) {
	mustState(t, leadSkill, "guides/pr-topology.md",
		"rehearse the push and remote checks against a local bare repository standing in for the remote (a bare clone in the disposable area and a URL rewrite for the dry run only)",
		"only the hosting service's own commands (`gh pr create`, `gh pr view`) stay `Not verified`")
}

func TestRuleSourceStability(t *testing.T) {
	text, err := os.ReadFile("../docs/agent/installing.md")
	if err != nil {
		t.Fatal(err)
	}
	flat := strings.Join(strings.Fields(string(text)), " ")
	for _, want := range []string{"do not update the installed skills during a planning run", "the SHA-256 of each rule file used"} {
		if !strings.Contains(flat, want) {
			t.Errorf("docs/agent/installing.md must say %q", want)
		}
	}
	plan := strings.Join(strings.Fields(readAsset(t, leadSkill, "templates/plan.md")), " ")
	for _, want := range []string{"the SHA-256 of each rule file used", "finishes on the revision it started with and says so"} {
		if !strings.Contains(plan, want) {
			t.Errorf("the plan skeleton must say %q", want)
		}
	}
}

func TestRunLocalHarness(t *testing.T) {
	mustState(t, leadSkill, "guides/phase-writing.md",
		"A phase may refer to one run-local script per repeated sequence, kept under `evidence/harness/` with its SHA-256 checked in phase 00, taking the phase number and branch names as arguments, with its expected output in the phase",
		"the failure routing table is stated once in a run-local file under `evidence/harness/` that the phase links, and each phase lists only its own values and deviations")
	mustState(t, "zazzles-remediation-plan-review", "SKILL.md", "report phase document sizes", "flag a phase above 12,000 bytes whose bulk is a sequence repeated in other phases", "not a lint failure")
}

// Execution round 2 (08 Section 13).
func TestCopySetIsTheDecidingComparison(t *testing.T) {
	mustState(t, leadSkill, "process/03-plan.md",
		"The deciding comparison after a phase, on any branch, and in the final verification, is the set of affected copies (package, version, scope and worst severity of each) in the audit of that commit against the list the dry run saved for the same state (`copies.txt` beside the saved digest")
	mustState(t, leadSkill, "guides/phase-writing.md",
		"the planner writes the list from the bundle with `audit query deps` and `audit query dep <ID>`", "a small run-local script kept in the harness",
		"the same script produces the executor's list",
		"The audit's proposals for rows the phase has not applied (targets, set-member versions, commands, alternatives, joint picks) are forward recommendations",
		"printed as a `recommendation drift` block when they differ from the dry run's digest",
		"copied to the phase's notes file by a command the phase gives", "never stop a phase or trigger Undo",
		"A drift that touches a target the plan itself pins for a later phase is reported to the Lead in the final report; the plan's pin stands")
	mustNotState(t, leadSkill, "process/03-plan.md", "Verdict, action and left-open tables of the two digests")
	mustNotState(t, "zazzles-remediation-plan-review", "SKILL.md", "compares row by row")
	if strings.Contains(examplePhase(t, "06-final-verification.md"), "row by row") {
		t.Error("the example final verification must not compare row by row")
	}
	for _, name := range []string{"02-refresh-set.md", "03-bumps.md"} {
		if v := section(examplePhase(t, name), "## Verify"); !strings.Contains(v, "compare.sh") || !strings.Contains(v, "copies-") || !strings.Contains(v, "recommendation drift: none") {
			t.Errorf("%s: Verify must compare the copy set with the harness script and show its three expected lines", name)
		}
	}
	for _, f := range []string{"copies-02.txt", "copies-03.txt", "copies-final.txt"} {
		if _, err := os.Stat("testdata/plan-example/evidence/dry-run/" + f); err != nil {
			t.Errorf("the example needs %s beside its saved digest: %v", f, err)
		}
	}
	for _, f := range []string{"copies.sh", "compare.sh"} {
		if _, err := os.Stat("testdata/plan-example/evidence/harness/" + f); err != nil {
			t.Errorf("the example needs the harness script %s: %v", f, err)
		}
	}
	dir := copyExample(t)
	edit(t, dir, "plan/phases/02-refresh-set.md", func(text string) string {
		return strings.ReplaceAll(strings.ReplaceAll(text, "copies-02.txt", "saved-02.md"), "copies.txt", "saved.md")
	})
	if out, code := lintRun(t, dir); code == 0 || !strings.Contains(out, "copies-check") {
		t.Errorf("a change phase whose Verify names no copy list must fail, exit %d:\n%s", code, out)
	}
}

func TestEarlyResolutionAndStaleMeaning(t *testing.T) {
	mustState(t, leadSkill, "guides/phase-writing.md",
		"immediately after each command that resolves dependencies (refresh, add, install with an edited manifest or override), the phase prints the lockfile hash and compares it with the dry run's, so a different resolution stops the phase before the long checks",
		"a phase stops when (a) the lockfile after a resolving command differs from the dry run's, (b) the set of affected copies differs, or (c) a project check's result differs; it does not stop for recommendation drift",
		"When (a) happens the Lead has the planner re-run the dry run from that phase on and revise the expected values; phases already executed and verified stand")
	mustState(t, leadSkill, "process/05-implement.md", "recommendation drift", "never stops a phase")
	mustState(t, leadSkill, "templates/plan-phase.md", "lockfile hash")
	if !strings.Contains(section(examplePhase(t, "02-refresh-set.md"), "## Steps"), "sha256sum package-lock.json") {
		t.Error("the example must print the lockfile hash right after the resolving command")
	}
}

func TestSelfContainedBlocksAndAdvisories(t *testing.T) {
	mustState(t, leadSkill, "guides/phase-writing.md",
		"Command blocks are self-contained: each block that needs the operator variables begins with the assignment lines",
		"a long-running check is started as the document writes it and waited for; the document gives the completion marker to wait on (a file or a final line)",
		"A new advisory on an already-affected copy does not change the copy set unless it raises the worst severity",
		"the package manager's own audit totals (where the project snapshots them) are a project check under (c)",
		"an unchanged copy set with a changed advisory count is reported as drift")
	mustState(t, "zazzles-remediation-plan-review", "SKILL.md", "no phase's deciding comparison includes forward recommendations",
		"each resolving command has the early hash line", "drift is written by a command")
}

// The tests below pin the owner directive "target line when a major is crossed" (T1 to T13 of 08).

const targetLineGuide = "guides/target-line.md"

func TestTargetLineGuide(t *testing.T) {
	if size := len(readAsset(t, leadSkill, targetLineGuide)); size > 4500 {
		t.Errorf("target-line guide is %d bytes, cap 4500", size)
	}
	text := normalized(t, leadSkill, targetLineGuide)
	if !strings.HasPrefix(text, "# ") || !strings.Contains(strings.SplitN(text, "## ", 2)[0], "Load this from") {
		t.Error("the guide must open with a one-line Load this from sentence")
	}
	mustState(t, leadSkill, targetLineGuide,
		// T1
		"`\"upgrades\": {\"posture\": \"living\"}`", "`living` and `frozen`", "An absent key means `living`",
		"`Upgrade posture` row", "its source",
		// T2
		"the smallest move that clears is the route", "`Cheapest route first` is asked before any major",
		"a `major` row, a runtime move across a major, or a parent-led move whose parent crosses a major",
		// T3
		"`latest`", "`smallest`", "is not a prerelease, is not deprecated, passes the plan's release-age policy and is not the line's first release (`x.0.0`)",
		"For a runtime, the newest line in active long-term support", "the first line that clears",
		"released and moved together", "are one crossing", "one candidate and no comparison", "derived by planner",
		// T4
		"`evidence/target-line/<package>/<candidate>/`", "the copies cleared", "the override entries left",
		"the deprecated packages left", "the refactor size by `guides/refactor-size.md`", "`not published`",
		// T5
		"Choose `latest` when it clears at least every copy `smallest` clears, the project's checks pass and its refactor is not sized large",
		"Otherwise choose `smallest`", "a row under `## Decisions taken on a default`",
		// T6
		"the owner question, with both sizes, `smallest` as the recommended fallback, and only the phases that depend on the answer blocked",
		"nothing waits", "`Later line not taken:`", "closeout report lists it", "The executor never carries out a refactor sized large",
		// T7
		"`frozen`: one candidate, `smallest`",
		// T8
		"The smallest in-range peer move still wins when no major is crossed or the posture is `frozen`",
		"the `latest` candidate takes the peer to its supported line together with the package that admits it")
	mustNotState(t, leadSkill, targetLineGuide, "—", "Next.js", "nextjs")
}

func TestTargetLinePointers(t *testing.T) {
	mustState(t, leadSkill, "guides/audit-digest.md", "`guides/target-line.md`")
	if size := len(readAsset(t, leadSkill, "guides/audit-digest.md")); size > 9500 {
		t.Errorf("digest guide is %d bytes, cap 9500", size)
	}
	mustState(t, leadSkill, "process/03-plan.md", "`guides/target-line.md`", "`### Target line`")
	mustState(t, leadSkill, "guides/audit-digest-detail.md",
		"only when no major is crossed or the posture is `frozen`", "`guides/target-line.md`")
	mustState(t, leadSkill, "guides/refactor-size.md", "A `latest` candidate is sized the same way and is never assumed large")
}

func TestTargetLineSummarySection(t *testing.T) {
	plan := readAsset(t, leadSkill, "templates/plan.md")
	if got, want := subheadings(section(plan, "## Summary")), []string{"Owner or committer input needed", "Counts", "Left open", "Target line", "Phases", "Pull requests"}; !slices.Equal(got, want) {
		t.Errorf("summary subsections = %q, want %q", got, want)
	}
	if got, want := tableHeader(section(plan, "### Target line")), "| Package | Candidate | Target | Copies cleared | Overrides left | Deprecated left | Refactor size | Support end | Chosen |"; got != want {
		t.Errorf("target line columns = %q, want %q", got, want)
	}
	if !strings.Contains(plan, "| Upgrade posture |") {
		t.Error("the plan skeleton needs the Upgrade posture row in the Run table")
	}
	mustState(t, leadSkill, "process/03-plan.md", "`No phase crosses a major.`", "`Posture frozen: smallest clearing move.`", "Target line")
	example, err := os.ReadFile("testdata/plan-example/plan.md")
	if err != nil {
		t.Fatal(err)
	}
	body := section(string(example), "### Target line")
	if !strings.Contains(body, "| `marked` | `latest` |") || !strings.Contains(body, "| yes |") {
		t.Errorf("the example must carry its Target line section:\n%s", body)
	}
	if !regexp.MustCompile(`(?m)^\| Upgrade posture \| .*(config|default)`).Match(example) {
		t.Error("the example Run table needs an Upgrade posture row with its source")
	}
}

func TestTargetLineLint(t *testing.T) {
	row := func(pkg, cand, chosen string) string {
		return "| `" + pkg + "` | `" + cand + "` | 1.0.0 | 2 | 0 | 0 | small | not published | " + chosen + " |\n"
	}
	header := "| Package | Candidate | Target | Copies cleared | Overrides left | Deprecated left | Refactor size | Support end | Chosen |\n| --- | --- | --- | ---: | ---: | ---: | --- | --- | --- |\n"
	setTable := func(rows string) func(*testing.T, string) {
		return func(t *testing.T, dir string) {
			edit(t, dir, "plan.md", func(text string) string {
				return regexp.MustCompile(`(?s)### Target line\n.*?\n### Phases`).ReplaceAllString(text, "### Target line\n\n"+header+rows+"\n### Phases")
			})
		}
	}
	setText := func(sentence string) func(*testing.T, string) {
		return func(t *testing.T, dir string) {
			edit(t, dir, "plan.md", func(text string) string {
				return regexp.MustCompile(`(?s)### Target line\n.*?\n### Phases`).ReplaceAllString(text, "### Target line\n\n"+sentence+"\n\n### Phases")
			})
		}
	}
	pass := []struct {
		name   string
		mutate func(*testing.T, string)
	}{
		{"no crossing", setText("No phase crosses a major.")},
		{"frozen", setText("Posture frozen: smallest clearing move.")},
		{"two candidates", setTable(row("a", "latest", "yes") + row("a", "smallest", "no") + row("b", "latest", "yes"))},
	}
	for _, test := range pass {
		dir := copyExample(t)
		test.mutate(t, dir)
		if out, code := lintRun(t, dir); code != 0 {
			t.Errorf("%s must pass, exit %d:\n%s", test.name, code, out)
		}
	}
	fail := []struct {
		name   string
		mutate func(*testing.T, string)
	}{
		{"section missing", func(t *testing.T, dir string) {
			edit(t, dir, "plan.md", func(text string) string {
				return regexp.MustCompile(`(?s)### Target line\n.*?\n### Phases`).ReplaceAllString(text, "### Phases")
			})
		}},
		{"two yes", setTable(row("a", "latest", "yes") + row("a", "smallest", "yes"))},
		{"no yes", setTable(row("a", "latest", "no") + row("a", "smallest", "no"))},
		{"one row not yes", setTable(row("a", "latest", "no"))},
		{"two rows not latest and smallest", setTable(row("a", "latest", "yes") + row("a", "newest", "no"))},
		{"two latest rows", setTable(row("a", "latest", "yes") + row("a", "latest", "no"))},
		{"loose sentence", setText("The plan crosses a major.")},
	}
	for _, test := range fail {
		dir := copyExample(t)
		test.mutate(t, dir)
		if out, code := lintRun(t, dir); code == 0 || !strings.Contains(out, "target-line") {
			t.Errorf("%s must fail the target-line check, exit %d:\n%s", test.name, code, out)
		}
	}
	mustState(t, leadSkill, "scripts/plan-lint.sh", "target-line")
}

func TestTargetLineReviewAndCloseout(t *testing.T) {
	mustState(t, "zazzles-remediation-plan-review", "SKILL.md", "| Target line |", "folders exist", "the choice follows the target-line rule")
	mustState(t, leadSkill, "templates/closeout-report.md", "`Later line not taken:`")
	mustState(t, leadSkill, "process/09-closeout.md", "`Later line not taken:`")
}

func TestUpgradePostureConfig(t *testing.T) {
	raw, err := os.ReadFile("assets/zazzles/config.json")
	if err != nil {
		t.Fatal(err)
	}
	var config struct {
		Upgrades struct {
			Posture string `json:"posture"`
		} `json:"upgrades"`
	}
	if err := json.Unmarshal(raw, &config); err != nil {
		t.Fatal(err)
	}
	if config.Upgrades.Posture != "living" {
		t.Errorf("the installed config must carry upgrades.posture \"living\", got %q", config.Upgrades.Posture)
	}
	if !strings.Contains(string(raw), `"upgrades": {"posture": "living"}`) {
		t.Error("the key must be on one line so the installer's missing-key note reads it")
	}
	docs, err := os.ReadFile("../docs/agent/running-a-remediation.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"upgrades.posture", "`living`", "`frozen`", "### Target line", "Later line not taken:"} {
		if !strings.Contains(string(docs), want) {
			t.Errorf("docs/agent/running-a-remediation.md must document %q", want)
		}
	}
}
