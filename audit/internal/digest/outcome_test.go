package digest

import (
	"fmt"
	"regexp"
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

// rendered builds an input without a companion and returns digest.md and its Left open text. The
// check with the publishers is complete, so it adds no note; TestPublisherStateTexts has the others.
func rendered(t *testing.T, in Input) (string, string) {
	t.Helper()
	totals := model.ComputeTotals(in.Findings)
	in.Findings.Totals = &totals
	in.Findings.PublisherAdvisories = &model.PublisherAdvisories{State: "done"}
	res := Build(in)
	if res.Unbalanced != "" {
		t.Fatal(res.Unbalanced)
	}
	checkFacts(t, res)
	data, _ := Render(res.Header, res.Records)
	if _, err := ParseTotals(data); err != nil {
		t.Errorf("audit query cannot read the digest: %v", err)
	}
	_, left, _ := strings.Cut(string(data), "\n## Left open\n\n")
	left, _, _ = strings.Cut(left, "## ")
	return string(data), strings.TrimSpace(left)
}

// planWords are words that only a text about a repair has. A fix target is what the findings record.
var planWords = regexp.MustCompile("(?i)\\bplan(s|ned)?\\b|remediation-plan|recommend|evaluated on|decision set|withheld|contradicting")

// checkFacts checks the parts of the digest that hold only facts: they have no word of a plan, and they
// keep the severity table, the publisher check and a text for each project.
func checkFacts(t *testing.T, res Result) {
	t.Helper()
	s := RenderSections(res.Header, res.Records, CollapseDigest)
	if word := planWords.FindString(s.Found); word != "" {
		t.Errorf("the facts of the verdict speak of a plan (%q):\n%s", word, s.Found)
	}
	if !strings.Contains(s.Found, res.Header.Publisher.Verdict) {
		t.Errorf("the facts of the verdict lack the publisher check:\n%s", s.Found)
	}
	for _, line := range strings.Split(s.Verdict, "\n") {
		if strings.HasPrefix(line, "|") && !strings.Contains(s.Found, line) {
			t.Errorf("the facts of the verdict lack %q", line)
		}
	}
	for _, c := range s.Items {
		if word := planWords.FindString(c.Fact); word != "" {
			t.Errorf("the facts of a run condition speak of a plan (%q): %s", word, c.Fact)
		}
		if c.Project >= 0 && c.Fact == "" {
			t.Errorf("no facts for %s", c.Term)
		}
	}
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
				"It is still open. Audit's recommendations for `web` (php) are in `remediation.json`. All advisories are in `findings.json`."},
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
			"Audit did not cover the whole repository. The limits in the run conditions say what is missing. This is not a clean result.\n\nNo known advisories found in the 1 project that was audited."},
		{"incomplete discovery, production only", Input{Findings: model.Findings{Scope: "prod", DiscoveryIncomplete: true, Projects: []model.Project{project(".", "npm", "audited", "")}}},
			"Audit did not cover the whole repository. The limits in the run conditions say what is missing. This is not a clean result.\n\n" +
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
		{"recommendations for one of two Python projects, production only", Input{Findings: model.Findings{Scope: "prod", Projects: []model.Project{
			project("api", "python", "audited", "", oneLibrary("zz-a", "low")), project("job", "python", "audited", "", oneLibrary("zz-b", "low"))}},
			Candidates: []facts.ProjectCandidates{recommended("api", "python")}},
			"2 advisories found in 2 package versions of `api` (python) and `job` (python): 2 low. Development packages were not requested. " +
				"This report has no step-by-step plan for Python. Both are still open. Audit's recommendations for `api` (python) are in `remediation.json`. All advisories are in `findings.json`."},
		{"clean project, advisories in pnpm's own packages", Input{Findings: model.Findings{Limits: []string{". (pnpm): " + model.ManagerAdvisoriesLimit(2)},
			Projects: []model.Project{project(".", "pnpm", "audited", "")}}},
			"No known advisories found in the projects' packages. Audit also found 2 advisories in the package manager's own packages."},
		{"listed packages only", Input{Findings: model.Findings{Limits: []string{". (python): " + model.LimitUnlisted, ". (python): directness is unknown from flattened requirements pins"},
			Projects: []model.Project{project(".", "python", "audited", "")}}},
			"No known advisories found. Not checked: the packages that the listed ones bring in, if the requirements files do not list them."},
		{"several reasons, the most important one named", Input{Findings: model.Findings{Limits: []string{
			". (yarn): 1" + model.LimitNotLocked, ". (yarn): 2" + model.LimitUnread, ". (yarn): osv-scanner.toml beside yarn.lock" + model.LimitSuppressed},
			Projects: []model.Project{project(".", "yarn", "audited", "")}}},
			"No known advisories found. Not checked: what `osv-scanner.toml` tells OSV-Scanner to ignore. The limits in the run conditions give 2 more reasons."},
		{"a limit of one clean project, others not about coverage", Input{Findings: model.Findings{Limits: []string{
			"repository discovery skipped 1 build, cache, metadata or output directories", "api (python): " + model.LimitUnlisted, "web (yarn): 0" + model.LimitUnread},
			Projects: []model.Project{project("api", "python", "audited", ""), project("web", "yarn", "audited", "")}}},
			"No known advisories found. Not checked: the packages that the listed ones bring in, if the requirements files do not list them, in `api` (python)."},
		{"a limit of a project that is not clean", Input{Findings: model.Findings{Limits: []string{"api (python): " + model.LimitUnlisted},
			Projects: []model.Project{project("api", "python", "failed", "bad"), project("web", "npm", "audited", "")}}},
			"Not audited: `api` (python): `bad`. This is not a clean result.\n\nNo known advisories found in 1 other project."},
		{"scope not known, development only", Input{Findings: model.Findings{Scope: "dev", Limits: []string{
			"api (python): " + model.LimitNoScopeSplit, "web (yarn): 2" + model.LimitUnreached, "web (yarn): 1" + model.LimitNotRegistry, "web (yarn): 1" + model.LimitNotLocked},
			Projects: []model.Project{project("api", "python", "audited", ""), project("job", "npm", "audited", ""), project("web", "yarn", "audited", "")}}},
			"No known advisories found in development packages. Production packages were not requested. Not checked: packages that Audit cannot tell apart from production packages, " +
				"in each of `api` (python) and `web` (yarn). The limits in the run conditions give 1 more reason."},
		{"scope not known, every scope requested", Input{Findings: model.Findings{Scope: "all", Limits: []string{
			". (yarn): 2" + model.LimitUnreached, ". (yarn): 3" + model.LimitNotLocked},
			Projects: []model.Project{project(".", "yarn", "audited", "")}}},
			"No known advisories found. Not checked: 3 entries of `package.json` that Audit does not find in `yarn.lock`."},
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
// A Python project whose only checked file also has a line Audit cannot check has a result for
// the other lines, so it reads "Not fully audited".
func TestOutcomeNamesPartialPythonInput(t *testing.T) {
	p := project(".", "python", "failed", "requirements.txt line 2 is not audited")
	p.PythonInputs = []model.PythonInput{{Source: "requirements.txt", Scope: "prod", Status: "partial"}}
	if got := newProjectOutcome(Input{}, p); !got.some {
		t.Error("a partly checked requirements file counts as not checked at all")
	}
}

// A package that only Packagist marks is no result of the audit, so a failed project with nothing
// else stays "Not audited".
func TestOutcomeIgnoresPackagistOnlyRecord(t *testing.T) {
	p := project(".", "php", "failed", "Composer audit did not return a JSON object")
	p.Libraries = []model.Library{{Name: "a/b", Version: "1.0.0", Scope: "prod", Abandoned: &model.Abandoned{Packagist: model.PackagistAbandoned, NotInLock: true}}}
	if newProjectOutcome(Input{}, p).some {
		t.Error("a mark of Packagist counts as an audit result")
	}
	p.Libraries[0].Abandoned = &model.Abandoned{Packagist: model.PackagistAbandoned}
	if !newProjectOutcome(Input{}, p).some {
		t.Error("a mark of the audit tool is a result")
	}
}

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
	for _, o := range plannedOutcomes(Header{}, []view{header(".", 2, 3), header("web", 4, 0)}, true) {
		texts = append(texts, o.Text())
	}
	if got, want := strings.Join(texts, "\n"), "The plan covers all 4 affected copies of `web` (npm). "+covered+
		"\nThe plan covers all 2 affected copies in the selection of `.` (npm). Outside it, 3 affected copies are still open. "+covered; got != want {
		t.Errorf("selection beside a whole project:\n%s\nwant:\n%s", got, want)
	}

	outside := header(".", 0, 3)
	outside.rows = nil
	if got := plannedOutcomes(Header{}, []view{outside}, false); len(got) != 1 ||
		got[0].Text() != "No affected copy is in the selection. Outside it, 3 affected copies are still open." {
		t.Errorf("selection without an affected copy: %+v", got)
	}

	f := newFixture(t)
	f.declare("zz-solo", "^1.0.0", "prod", "1.0.0")
	f.affected(loc("zz-solo"), "zz-solo", "1.0.0", "prod", "high", "zz-solo")
	in = f.input()
	in.Findings.Scope = "prod"
	text, _ = rendered(t, in)
	if !strings.Contains(text, "1 affected copy in 1 project: 1 production.\n") || strings.Contains(text, "| dev |") {
		t.Errorf("counts development packages, which were not requested:\n%s", text[:min(len(text), 2500)])
	}
	if got := plannedOutcomes(Header{Scope: "prod"}, []view{header(".", 2, 0)}, false); len(got) != 1 ||
		got[0].Text() != "The plan covers all 2 affected copies. Development packages were not requested. "+covered {
		t.Errorf("covered plan, production only: %+v", got)
	}

	selected := header(".", 2, 1).header
	selected.ByScope = map[string]int{"prod": 3}
	const line = "Selection for `.` (npm): **2 affected copies** (2 production). Whole project: **3 affected copies** (3 production), 1 outside selection.\n"
	if md := string(render(Header{Scope: "prod", Projects: []ProjectHeader{selected}}, nil, collapse{}, nil)); !strings.Contains(md, line) {
		t.Errorf("selection, production only:\n%s", md[:min(len(md), 1500)])
	}

	// Copies were computed, but none of them could be matched to the advisory.
	unmatched := jointFixture(t, true).input()
	unmatched.Findings.Projects = []model.Project{project(".", "npm", "audited", "", oneLibrary("zz-unmatched", "high"))}
	h := newHeader(unmatched)
	h.Projects[0].State, h.Projects[0].CopiesComputed = stateCopies, true
	if !h.uncounted() || !strings.Contains(outcomes(h, nil)[0].Text(), "no step-by-step plan for npm (Audit could not tell which installed copies are affected)") {
		t.Errorf("an advisory without a matched copy: %+v", outcomes(h, nil))
	}
	if unit := string(render(h, nil, collapse{}, nil)); !strings.Contains(unit, "Every count uses it, except where the text counts advisories") {
		t.Error("the unit line does not name the other unit")
	}

	_, left = rendered(t, twoControllers(t).input())
	if !strings.HasPrefix(left, "| ID | Left copies |") {
		t.Errorf("a plan that leaves copies: %s", left)
	}
}

// TestConsoleLineWithoutCopies checks that the last line on the console has no zero for copies
// that Audit did not count.
func TestConsoleLineWithoutCopies(t *testing.T) {
	line := func(projects ...model.Project) string {
		f := model.Findings{Projects: projects}
		totals := model.ComputeTotals(f)
		f.Totals = &totals
		return Build(Input{Findings: f}).ConsoleLine("out/digest.md")
	}
	for _, tc := range []struct{ got, want string }{
		{line(project(".", "php", "audited", "", oneLibrary("zz-a", "high", "low"))),
			"2 advisories found in 1 package version: 1 high, 1 low. Audit counted no installed copies for PHP. See out/digest.md"},
		{line(project(".", "python", "audited", "")), "No known advisories found. The packages' own publishers were not asked. See out/digest.md"},
		{line(project(".", "php", "failed", "composer version check failed")),
			"Not audited: `composer version check failed`. This is not a clean result. See out/digest.md"},
		{Header{Projects: []ProjectHeader{
			{Dir: ".", Ecosystem: "npm", State: 1, Affected: 1, ByScope: map[string]int{"prod": 1}},
			{Dir: "a", Ecosystem: "php", State: stateNoCopies, outcome: projectOutcome{status: "audited", advisories: map[string]string{"x": "high"}}},
			{Dir: "b", Ecosystem: "npm", State: stateNoCopies, Reason: "lockfile_unavailable", outcome: projectOutcome{status: "failed"}},
			{Dir: "c", Ecosystem: "python", State: stateNoCopies, outcome: projectOutcome{status: "failed", advisories: map[string]string{"x": "high"}}},
			{Dir: "d", Ecosystem: "yarn", State: stateNoCopies, Reason: "companion_limit", outcome: projectOutcome{status: "audited"}},
			{Dir: "e", Ecosystem: "php", State: stateNoCopies, Reason: "not_requested", outcome: projectOutcome{status: "excluded"}},
			{Dir: "f", Ecosystem: "python", State: stateNoCopies, outcome: projectOutcome{status: "failed", some: true}},
		}}.ConsoleLine(nil, "out/digest.md"),
			"1 affected copy in computed projects (1 prod): 0 planned in 0 rows, 1 left; `a` (php): 1 advisory, copies not counted; `b` (npm) not audited; " +
				"`c` (python): 1 advisory, copies not counted, not fully audited; `d` (yarn): no known advisories, copies not counted (companion_limit); `f` (python): no known advisories, copies not counted, not fully audited. See out/digest.md"},
		// Copies were read, but the audit failed or no copy could be matched to the advisory.
		{Header{Projects: []ProjectHeader{{Dir: ".", Ecosystem: "npm", State: 1, outcome: projectOutcome{status: "failed", reason: "npm audit timed out"}}}}.ConsoleLine(nil, "out/digest.md"),
			"Not audited: `npm audit timed out`. This is not a clean result. See out/digest.md"},
		{Header{Scope: "prod", Projects: []ProjectHeader{
			{Dir: ".", Ecosystem: "npm", State: 1},
			{Dir: "a", Ecosystem: "npm", State: 1, outcome: projectOutcome{status: "audited", advisories: map[string]string{"x": "high"}}},
			{Dir: "b", Ecosystem: "php", State: stateNoCopies, outcome: projectOutcome{status: "audited"}},
		}}.ConsoleLine(nil, "out/digest.md"),
			"0 affected copies in computed projects (0 prod): 0 planned in 0 rows, 0 left; `a` (npm): 1 advisory, copies not counted; " +
				"`b` (php): no known advisories, copies not counted. Development packages were not requested. The packages' own publishers were not asked. See out/digest.md"},
	} {
		if tc.got != tc.want {
			t.Errorf("console line:\n%s\nwant:\n%s", tc.got, tc.want)
		}
	}
}
