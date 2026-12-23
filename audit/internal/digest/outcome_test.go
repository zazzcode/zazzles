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
	totals := model.ComputeTotals(in.Findings)
	in.Findings.Totals = &totals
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
		{"incomplete discovery, production only", Input{Findings: model.Findings{Scope: "prod", DiscoveryIncomplete: true, Projects: []model.Project{project(".", "npm", "audited", "")}}},
			"Audit could not search the whole repository, so projects may be missing here. This is not a clean result.\n\n" +
				"No known advisories found in production packages of the 1 project that was audited. Development packages were not requested."},
		{"one not audited, one partly audited", Input{Findings: model.Findings{Projects: []model.Project{
			project("api", "python", "failed", "pip-audit not found"), project("web", "php", "failed", "exit 2", oneLibrary("zz-a", "low", "low"))}}},
			"2 advisories found in 1 package version of `web` (php): 2 low. This report has no step-by-step plan for PHP. Both are still open. " +
				"Audit recorded no recommendation for them. The advisories are in `findings.json`.\n\n" +
				"Not audited: `api` (python): `pip-audit not found`. Not fully audited: `web` (php): `exit 2`. This is not a clean result."},
		{"scope and excluded project beside one not audited", Input{Findings: model.Findings{Scope: "prod", Projects: []model.Project{
			project("api", "python", "failed", "bad"), project("web", "npm", "audited", ""), project("z", "php", "excluded", "")}}},
			"Not audited: `api` (python): `bad`. This is not a clean result.\n\nNo known advisories found in production packages of 1 other project. " +
				"Development packages were not requested. 1 project is outside the requested ecosystems and not audited."},
		{"remediation.json not readable", Input{Findings: model.Findings{Remediation: &model.Remediation{Path: "remediation.json"}, Projects: []model.Project{
			project(".", "php", "audited", "", oneLibrary("zz-a", "low"))}}},
			"1 advisory found in 1 package version: 1 low. This report has no step-by-step plan for PHP. It is still open. " +
				"Audit's recommendations could not be read: `remediation.json` is missing or was changed. The advisories are in `findings.json`."},
		{"clean packages, image finding", Input{Findings: model.Findings{Projects: []model.Project{project(".", "npm", "audited", "")},
			Platform: &model.Platform{ImageOS: &model.ImageOSReport{Subjects: []model.ImageOSAssessment{{Status: model.ImageOSAssessed, Findings: make([]model.ImageOSFinding, 1)}}}}}},
			"No known advisories found in the projects' packages. The image check lists 1 finding in OS packages, in `findings.json`."},
		{"clean packages, incomplete image check", Input{Findings: model.Findings{Projects: []model.Project{project(".", "npm", "audited", "")},
			Platform: &model.Platform{ImageOS: &model.ImageOSReport{Issues: make([]model.ImageOSIssue, 1)}}}},
			"No known advisories found in the projects' packages. The image check is incomplete. This is not a clean result."},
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
			if strings.HasPrefix(tc.want, "Not audited") && strings.Contains(text, " 0 advisories") {
				t.Error("counts the advisories of a project that was not audited")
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

	header := func(dir string, affected, outside int) view {
		p := ProjectHeader{Dir: dir, Ecosystem: "npm", CopiesComputed: true, Affected: affected}
		if outside > 0 {
			p.Selection = &ProjectSelection{Counts: &MemberTotals{Prod: map[string]int{"high": affected}}, Outside: outside}
			p.Affected += outside
		}
		return view{header: p, rows: []Record{{Clears: &Cleared{Copies: affected}}}}
	}
	var texts []string
	for _, o := range plannedOutcomes([]view{header(".", 2, 3), header("web", 4, 0)}, true) {
		texts = append(texts, o.Text())
	}
	if got, want := strings.Join(texts, "\n"), "The plan covers all 4 affected copies of `web` (npm). "+covered+
		"\nThe plan covers all 2 affected copies in the selection of `.` (npm). Outside it, 3 affected copies are still open. "+covered; got != want {
		t.Errorf("selection beside a whole project:\n%s\nwant:\n%s", got, want)
	}

	_, left = rendered(t, twoControllers(t).input())
	if !strings.HasPrefix(left, "| ID | Left copies |") {
		t.Errorf("a plan that leaves copies: %s", left)
	}
}
