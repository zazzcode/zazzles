package report

import (
	"html"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/planpage"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// What the plan leaves open is true when its pull requests are merged and hold. The report says so in both places.
func TestReportGivesTheConditionOfThePlan(t *testing.T) {
	stack := remediationplan.Project{Dir: "one", Ecosystem: "python", Shape: remediationplan.ShapeOneStack, Beside: &remediationplan.Beside{}}
	fork := stack
	fork.Shape = remediationplan.ShapeFork
	set := stack
	set.Beside = &remediationplan.Beside{Set: &remediationplan.VersionSet{NotChecked: []remediationplan.SetUnproven{{}}}}
	none := remediationplan.Project{Dir: "three", Ecosystem: "python", Shape: remediationplan.ShapeNone, NoPlan: &remediationplan.Open{}, Beside: set.Beside}
	const merged = "when every planned pull request is merged and holds"
	for name, tc := range map[string]struct {
		projects []remediationplan.Project
		when     string
	}{
		"a plan":                          {[]remediationplan.Project{stack, none}, merged},
		"options":                         {[]remediationplan.Project{fork}, "when every pull request of the option that you choose is merged and holds"},
		"a plan and options":              {[]remediationplan.Project{stack, fork}, "when every planned pull request, or every one of the option that you choose, is merged and holds"},
		"a set that can be refused":       {[]remediationplan.Project{set}, merged + ", and if the package manager accepts the set"},
		"such a set for one of the parts": {[]remediationplan.Project{stack, set}, merged + ", and if the package manager accepts the set"},
	} {
		f, d := twoProjects()
		f.PlanPage = model.NewPlanPage("remediation-plan.html", remediationplan.Record{Projects: tc.projects})
		if n := strings.Count(rendered(t, f, d), "leaves nothing open of what Audit found, "+tc.when+"."); n != 2 {
			t.Errorf("%s: the condition stands %d times", name, n)
		}
	}
}

// What the plan counts as fixed although it is not certain stands with the condition, in the words of the page.
func TestReportSaysWhatTheCountsAssume(t *testing.T) {
	release := remediationplan.UndecidedRelease{Package: "rope", Version: "2.0.4", Severity: "low", Advisory: remediationplan.Advisory{ID: "GHSA-doubt"}}
	p := remediationplan.Project{Dir: "one", Ecosystem: "python", Shape: remediationplan.ShapeOneStack, Ends: []remediationplan.End{{Place: remediationplan.PlaceCommon}},
		Steps:  []remediationplan.Step{{Place: remediationplan.PlaceCommon, Moves: []remediationplan.Move{{Name: "rope", From: "1.0.0", To: "2.0.4"}}}},
		Beside: &remediationplan.Beside{Undecided: []remediationplan.UndecidedRelease{release}}}
	f, d := twoProjects()
	f.PlanPage = model.NewPlanPage("remediation-plan.html", remediationplan.Record{Projects: []remediationplan.Project{p}})
	const said = "leaves nothing else open of what Audit found, when every planned pull request is merged and holds. " +
		"For 1 planned version Audit could not decide about an advisory: <code>rope 2.0.4</code> (<code>GHSA-doubt</code>)."
	if n := strings.Count(rendered(t, f, d), said); n != 2 {
		t.Errorf("the doubt stands %d times", n)
	}
	other := p
	other.Dir = "two"
	const doubt = "For 1 planned version Audit could not decide about an advisory: `rope 2.0.4` (`GHSA-doubt`)."
	view := model.NewPlanPage("remediation-plan.html", remediationplan.Record{Projects: []remediationplan.Project{p, other}})
	if want := "In `one`: " + doubt + " In `two`: " + doubt; view.Doubt != want {
		t.Errorf("two directories with the same doubt: %q, want %q", view.Doubt, want)
	}
}

// The page of each saved plan has the condition of its report in the same words.
func TestConditionIsThatOfThePage(t *testing.T) {
	files, _ := filepath.Glob("../../../internal/planpage/testdata/records/*.json")
	same := 0
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		record, err := remediationplan.Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		var page strings.Builder
		if err := planpage.Write(&page, record); err != nil {
			t.Fatal(err)
		}
		view := model.NewPlanPage("remediation-plan.html", record)
		if view == nil || !strings.Contains(html.UnescapeString(page.String()), "Nothing of what Audit found, ") {
			continue
		}
		same++
		for _, words := range strings.Split(view.When, ", and ") {
			if !strings.Contains(html.UnescapeString(page.String()), words) {
				t.Errorf("%s: the page does not say %q", filepath.Base(file), words)
			}
		}
	}
	if same < 2 {
		t.Errorf("%d saved plans leave nothing open", same)
	}
}

// One version of a package stands once with all its places, also when several records have it, and a package
// without a version has no gap.
func TestUsesStandOnce(t *testing.T) {
	f, d := twoProjects()
	record := func(id, version string, where ...string) digest.Record {
		order := len(d.Records) + 1
		return digest.Record{Schema: digest.Schema, Kind: digest.KindDependency, ID: id, Order: &order, Name: "lib-one", Installed: version, Scope: "prod",
			Project: digest.ProjectRef{Dir: "one", Ecosystem: "python"}, Action: &digest.Action{Class: digest.ClassOverride}, Clears: &digest.Cleared{},
			Usage: &digest.Usage{Status: "referenced", Surfaces: map[string]digest.Surface{"code": {Count: len(where), Files: len(where), Where: where}}}}
	}
	d.Records = append(d.Records, record("a", "1.0.0", "src/a.py:7", "src/b.py:8"))
	d.Records = append(d.Records, record("b", "1.0.0", "src/b.py:8", "src/c.py:9"))
	d.Records = append(d.Records, record("c", "2.0.0", "src/d.py:1"))
	d.Records = append(d.Records, record("d", "", "src/e.py:2"))
	d.Header.Projects[0].CopiesComputed = true
	f.PlanPage = pageWith(model.PlanPageProject{Dir: "one", Ecosystem: "python"})
	_, uses, _ := strings.Cut(rendered(t, f, d), `id="uses"`)
	uses, _, _ = strings.Cut(uses, "</section>")
	for _, want := range []string{"lib-one 1.0.0</strong> · Used at src/a.py:7, src/b.py:8, src/c.py:9<", "lib-one 2.0.0</strong> · Used at src/d.py:1<", "lib-one</strong> · Used at src/e.py:2<"} {
		if strings.Count(uses, want) != 1 {
			t.Errorf("not once: %s\nin %s", want, uses)
		}
	}
	if n := strings.Count(uses, "<li>"); n != 3 {
		t.Errorf("%d entries, want 3", n)
	}
}
