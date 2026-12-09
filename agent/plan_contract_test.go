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
	if got, want := subheadings(summary), []string{"Owner or committer input needed", "Counts", "Left open", "Phases"}; !slices.Equal(got, want) {
		t.Errorf("summary subsections = %q, want %q", got, want)
	}
	for heading, columns := range map[string]string{
		"### Owner or committer input needed": "# | Question | Options | Recommended | Blocks",
		"### Phases":                          "# | Phase | What it does | Audit rows | Clears | Open after | Depends on",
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

	phase := readAsset(t, leadSkill, "templates/plan-phase.md")
	checkHeadings(t, phase, []string{"Goal", "Depends on", "Audit rows and copies", "Steps", "Verify", "If a step fails", "Undo", "Checkpoint"})

	// A skeleton carries no authoring rules; those live in process/03-plan.md.
	for name, text := range map[string]string{"plan": plan, "phase": phase} {
		if len(text) > 2500 {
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
			edit(t, dir, "plan.md", replaceOnce("Run `2026-12-09-1`.", "Run `<run-id>`."))
		}},
		{"unfilled placeholder in a phase", "placeholder", phase, func(t *testing.T, dir string) {
			edit(t, dir, phase, replaceOnce("Expected result: ", "Expected result: <result> "))
		}},
		{"phase with no command or edit", "step-command", phase, func(t *testing.T, dir string) {
			edit(t, dir, phase, func(text string) string {
				return regexp.MustCompile("(?s)```text.*?```").ReplaceAllString(text, "Run the update.")
			})
		}},
		{"empty undo", "undo-empty", phase, func(t *testing.T, dir string) {
			edit(t, dir, phase, regexReplace(`(?s)## Undo\n.*?\n## Checkpoint`, "## Undo\n\n## Checkpoint"))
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
