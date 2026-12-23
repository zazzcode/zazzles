package digest

import (
	"fmt"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// oneLibrary is an affected package version with one advisory per severity given.
func oneLibrary(name string, severities ...string) model.Library {
	l := model.Library{Name: name, Version: "1.0.0", Scope: "prod"}
	for i, severity := range severities {
		l.Advisories = append(l.Advisories, model.Advisory{IDs: []string{fmt.Sprintf("GHSA-%s-%d", name, i)}, Severity: severity, Source: "test"})
	}
	return l
}

func project(dir, ecosystem, status, reason string, libraries ...model.Library) model.Project {
	return model.Project{Dir: dir, Ecosystem: ecosystem, Status: status, Reason: reason, Libraries: libraries}
}

// rendered builds an input without a companion and returns digest.md and its Left open text.
func rendered(t *testing.T, in Input) (string, string) {
	t.Helper()
	res := Build(in)
	if res.Unbalanced != "" {
		t.Fatal(res.Unbalanced)
	}
	data, _ := Render(res.Header, res.Records)
	if _, err := ParseTotals(data); err != nil {
		t.Errorf("audit query cannot read the digest: %v", err)
	}
	_, left, _ := strings.Cut(string(data), "\n## Left open\n\n")
	left, _, _ = strings.Cut(left, "## Not shown")
	return string(data), strings.TrimSpace(left)
}

func recommended(dir, ecosystem string) facts.ProjectCandidates {
	return facts.ProjectCandidates{Dir: dir, Ecosystem: ecosystem, Groups: []facts.CandidateGroup{{}}}
}

// TestOutcomesWithoutCopies checks what a report says of projects without counted copies: the
// advisories found, what was not audited, and the clean statement only for a complete audit.
func TestOutcomesWithoutCopies(t *testing.T) {
	const pin = "requirements.txt: requirements not pinned; use pip-compile or uv pip compile (requirements.txt line 47)"
	shared := oneLibrary("zz-shared", "high")
	for _, tc := range []struct {
		name string
		in   Input
		want string
	}{
		{"python with recommendations", Input{Findings: model.Findings{Projects: []model.Project{
			project(".", "python", "audited", "", oneLibrary("zz-a", "critical", "high", "medium"), oneLibrary("zz-b", "high", "", "info"))}},
			Candidates: []facts.ProjectCandidates{recommended(".", "python")}},
			"6 advisories found in 2 package versions: 1 critical, 2 high, 1 moderate, 1 low, 1 of unknown severity. " +
				"This report has no step-by-step plan for Python. All 6 are still open. Audit's recommendations are in `remediation.json`."},
		{"one advisory, no remediation.json", Input{Findings: model.Findings{Projects: []model.Project{
			project(".", "php", "audited", "", oneLibrary("zz-a", "low"))}}},
			"1 advisory found in 1 package version: 1 low. This report has no step-by-step plan for PHP. It is still open. " +
				"Audit recorded no recommendation for it. The advisories are in `findings.json`."},
		{"an advisory of two projects counts once", Input{Findings: model.Findings{Projects: []model.Project{
			project("api", "python", "audited", "", shared), project("job", "python", "audited", "", shared), project("web", "php", "audited", "", shared)}},
			Candidates: []facts.ProjectCandidates{recommended("web", "php")}},
			"1 advisory found in 2 package versions of `api` (python), `job` (python) and `web` (php): 1 high. This report has no step-by-step plan for Python and PHP. " +
				"It is still open. Audit's recommendations for PHP are in `remediation.json`. The other advisories are in `findings.json`."},
		{"clean", Input{Findings: model.Findings{Scope: "all", Projects: []model.Project{project(".", "python", "audited", "")}}},
			"No known advisories found."},
		{"clean, production only", Input{Findings: model.Findings{Scope: "prod", Projects: []model.Project{project(".", "npm", "audited", "")}}},
			"No known advisories found in production packages. Development packages were not requested."},
		{"clean with an excluded project", Input{Findings: model.Findings{Projects: []model.Project{
			project(".", "npm", "audited", ""), project("api", "python", "excluded", "excluded by --ecosystems")}}},
			"No known advisories found. 1 project is outside the requested ecosystems and not audited."},
		{"stopped at a line", Input{Findings: model.Findings{Projects: []model.Project{project(".", "python", "failed", pin)}}},
			"Not audited: `" + pin + "`. This is not a clean result."},
		{"stopped after a part", Input{Findings: model.Findings{Projects: []model.Project{project(".", "php", "failed", "exit 2", oneLibrary("zz-a", "high"))}}},
			"1 advisory found in 1 package version: 1 high. This report has no step-by-step plan for PHP. It is still open. " +
				"Audit recorded no recommendation for it. The advisories are in `findings.json`.\n\nNot fully audited: `exit 2`. This is not a clean result."},
		{"one project not audited, one clean", Input{Findings: model.Findings{Projects: []model.Project{
			project("api", "python", "failed", "a `tick`"), project("web", "npm", "audited", "")}}},
			"Not audited: `api` (python): `a 'tick'`. This is not a clean result.\n\nNo known advisories found in 1 other project."},
		{"incomplete discovery", Input{Findings: model.Findings{DiscoveryIncomplete: true, Projects: []model.Project{project(".", "npm", "audited", "")}}},
			"Audit could not search the whole repository, so projects may be missing here. This is not a clean result.\n\nNo known advisories found in the 1 project that was audited."},
		{"no project", Input{}, "Not audited: Audit found no project to audit. This is not a clean result."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			text, left := rendered(t, tc.in)
			if left != tc.want {
				t.Errorf("Left open:\n%s\nwant:\n%s", left, tc.want)
			}
			verdict, _, _ := strings.Cut(text, "## Run conditions")
			if !strings.Contains(verdict, tc.want) {
				t.Errorf("the verdict lacks the same text:\n%s", verdict)
			}
			for _, zero := range []string{"0 affected copies", "| Scope |", "Left: 0", "Nothing is left open"} {
				if strings.Contains(text, zero) {
					t.Errorf("states %q for copies that were not counted", zero)
				}
			}
		})
	}
}

// TestOutcomesNameFewProjects checks that the paragraphs stay short with many projects and a
// long reason.
func TestOutcomesNameFewProjects(t *testing.T) {
	var projects []model.Project
	for i := range 200 {
		projects = append(projects, project(fmt.Sprintf("p%03d", i), "python", "failed", strings.Repeat("é", 1000)))
	}
	_, left := rendered(t, Input{Findings: model.Findings{Projects: projects}})
	if !strings.HasSuffix(left, "; 195 more projects. This is not a clean result.") || len(left) > 6000 {
		t.Fatalf("%d bytes: %s", len(left), left)
	}
}

// TestOutcomesWithCopies checks the covered plan, an incomplete count, a plan that leaves
// copies and a project beside one without copies.
func TestOutcomesWithCopies(t *testing.T) {
	const covered = "Nothing has been changed yet. Run Audit again after the work to confirm."
	_, left := rendered(t, jointFixture(t, true).input())
	if left != "The plan covers all 4 affected copies. "+covered {
		t.Errorf("covered plan: %s", left)
	}

	in := jointFixture(t, true).input()
	in.Copies[0].Status, in.Copies[0].Reasons = "partial", []string{"unresolved_dependency"}
	_, left = rendered(t, in)
	if left != "The plan covers all 4 affected copies that Audit could count. The count is incomplete: some copies could not be checked (`unresolved_dependency`). "+covered {
		t.Errorf("partial copies: %s", left)
	}

	in = jointFixture(t, true).input()
	in.Findings.Projects = append(in.Findings.Projects, project("api", "python", "audited", "", oneLibrary("zz-py", "critical")))
	in.Projects = append(in.Projects, ProjectInput{})
	text, left := rendered(t, in)
	if !strings.HasPrefix(left, "1 advisory found in 1 package version of `api` (python): 1 critical.") ||
		!strings.HasSuffix(left, "\n\nThe plan covers all 4 affected copies of `.` (npm). "+covered) {
		t.Errorf("mixed projects: %s", left)
	}
	if !strings.Contains(text, "4 affected copies in computed projects") {
		t.Error("the counted copies lost their numbers")
	}

	_, left = rendered(t, twoControllers(t).input())
	if !strings.HasPrefix(left, "| ID | Left copies |") {
		t.Errorf("a plan that leaves copies: %s", left)
	}
}
