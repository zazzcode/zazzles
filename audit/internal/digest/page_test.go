package digest

import (
	"fmt"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// pageFor is the page of a plan that has the steps of the projects given.
func pageFor(projects ...model.PlanPageProject) *model.PlanPageView {
	return &model.PlanPageView{File: "remediation-plan.html", Steps: projects}
}

// A project without steps on the page is named by its folder when another of its language has them.
func TestMissingPlanNamesTheProject(t *testing.T) {
	const page = "`remediation-plan.html` says what the plan leaves open"
	php := func(dir string) model.PlanPageProject { return model.PlanPageProject{Dir: dir, Ecosystem: "php"} }
	for _, tc := range []struct {
		name string
		page *model.PlanPageView
		with []facts.ProjectCandidates
		want string
	}{
		{"no page", nil, []facts.ProjectCandidates{recommended("a", "php"), recommended("b", "php")},
			"This report has no step-by-step plan for PHP. Both are still open. Audit's recommendations are in `remediation.json`."},
		{"steps for one of two", pageFor(php("a")), []facts.ProjectCandidates{recommended("a", "php"), recommended("b", "php")},
			"This report has no step-by-step plan for `b` (php). Both are still open. " + page + " for `a` (php). " +
				"Audit's recommendations for `b` (php) are in `remediation.json`. All advisories are in `findings.json`."},
		{"steps for one of two, and no recommendation for the other", pageFor(php("a")), []facts.ProjectCandidates{recommended("a", "php")},
			"This report has no step-by-step plan for `b` (php). Both are still open. " + page + " for `a` (php). " +
				"Audit recorded no recommendation for `b` (php). The advisories are in `findings.json`."},
		{"steps for both", pageFor(php("a"), php("b")), []facts.ProjectCandidates{recommended("a", "php"), recommended("b", "php")},
			"Both are still open. " + page + ". The advisories are in `findings.json`."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := Input{Findings: model.Findings{Projects: []model.Project{
				project("a", "php", "audited", "", oneLibrary("zz-a", "high")), project("b", "php", "audited", "", oneLibrary("zz-b", "low"))}}, Candidates: tc.with}
			totals := model.ComputeTotals(in.Findings)
			in.Findings.Totals = &totals
			res := Build(in)
			res.Header.Page = tc.page
			checkFacts(t, res)
			data, _ := Render(res.Header, res.Records)
			want := "2 advisories found in 2 package versions of `a` (php) and `b` (php): 1 high, 1 low. " + tc.want + "\n"
			if n := strings.Count(string(data), want); n != 2 {
				t.Errorf("want in Verdict and in Left open, found %d times: %s\n%s", n, want, data)
			}
		})
	}
}

// The projects without a plan are named once, and the limit holds for them.
func TestMissingPlanNamesFewProjects(t *testing.T) {
	var projects []model.Project
	for i := range 60 {
		projects = append(projects, project(fmt.Sprintf("p%02d", i), "php", "audited", "", oneLibrary("zz-a", "high")))
	}
	in := Input{Findings: model.Findings{Projects: projects}}
	totals := model.ComputeTotals(in.Findings)
	in.Findings.Totals = &totals
	res := Build(in)
	res.Header.Page = pageFor(model.PlanPageProject{Dir: "p00", Ecosystem: "php"})
	data, _ := Render(res.Header, res.Records)
	const want = "This report has no step-by-step plan for `p01` (php), `p02` (php), `p03` (php), `p04` (php), `p05` (php) and 54 more projects. "
	if n := strings.Count(string(data), want); n != 2 {
		t.Errorf("want in Verdict and in Left open, found %d times: %s\n%s", n, want, data)
	}
}

// The warnings of rows stand after the verdict for the projects on the page only, five at most.
func TestWarningsOfRowsOnThePage(t *testing.T) {
	const script = "Not known: whether the package has an install script. Read `scripts` in its published `package.json` before you remove it."
	const undated = "Also installs `zz-new 1.0.0` with an unknown publish time: check its age against the minimum release age."
	removal := func(dir, name string) Record {
		return Record{Kind: KindDependency, Name: name, Project: ProjectRef{Dir: dir, Ecosystem: "npm"},
			Usage: &Usage{Status: "not-found"}, Notes: []string{NoteInstallScriptUnknown}}
	}
	installs := func(dir, name string) Record {
		r := Record{Kind: KindDependency, Name: name, Project: ProjectRef{Dir: dir, Ecosystem: "npm"}}
		addUndated(&r, &row{undated: []string{"zz-new 1.0.0"}})
		return r
	}
	set := func(own ...string) Record {
		r := Record{Kind: KindSet, ID: "set:refresh", Project: ProjectRef{Dir: "a", Ecosystem: "npm"}, Set: &SetInfo{Packages: 3}}
		addUndated(&r, &row{undated: own})
		return r
	}
	member := func(name, of string, undated ...string) Record {
		r := Record{Kind: KindPackage, ID: "package:" + name, Project: ProjectRef{Dir: "a", Ecosystem: "npm"}, Package: &PackageMove{Name: name, SetID: of}}
		addUndated(&r, &row{undated: undated})
		return r
	}
	both := removal("a", "zz-both")
	addUndated(&both, &row{undated: []string{"zz-new 1.0.0"}})
	var many, family []Record
	for i := range 7 {
		family = append(family, member(fmt.Sprintf("zz-kid%d", i), "set:refresh", "zz-new 1.0.0"))
		many = append(many, removal("a", fmt.Sprintf("zz-%d", i)))
	}
	npm := func(dir string) ProjectHeader { return ProjectHeader{Dir: dir, Ecosystem: "npm"} }
	page := func(dir string) model.PlanPageProject { return model.PlanPageProject{Dir: dir, Ecosystem: "npm"} }
	for _, tc := range []struct {
		name     string
		projects []ProjectHeader
		page     *model.PlanPageView
		records  []Record
		want     []string
	}{
		{"one project", []ProjectHeader{npm("a")}, pageFor(page("a")), []Record{both, removal("a", "zz-a"), installs("a", "zz-b")},
			[]string{"- `zz-both`: " + script + " " + undated, "- `zz-a`: " + script, "- `zz-b`: " + undated}},
		{"one project on the page and one with a table", []ProjectHeader{npm("a"), npm("b")}, pageFor(page("a")),
			[]Record{removal("a", "zz-a"), removal("b", "zz-c"), installs("b", "zz-d")}, []string{"- `zz-a`, `a` (npm): " + script}},
		{"a set names its packages with the warning", []ProjectHeader{npm("a")}, pageFor(page("a")),
			[]Record{set("zz-new 1.0.0"), removal("a", "zz-a"), member("zz-d", "set:refresh", "zz-new 1.0.0"), member("zz-c", "set:refresh"),
				member("zz-b", "set:refresh", "zz-new 1.0.0"), member("zz-e", "set:override", "zz-new 1.0.0")},
			[]string{"- `zz-b`: " + undated, "- `zz-d`: " + undated, "- `zz-a`: " + script}},
		{"a set whose packages do not have it", []ProjectHeader{npm("a")}, pageFor(page("a")), []Record{set("zz-new 1.0.0"), member("zz-c", "set:refresh")},
			[]string{"- refresh set: " + undated}},
		{"more than five", []ProjectHeader{npm("a")}, pageFor(page("a")), many,
			[]string{"- `zz-0`: " + script, "- `zz-1`: " + script, "- `zz-2`: " + script, "- `zz-3`: " + script, "- `zz-4`: " + script,
				"- and 2 more: `audit query deps --kind dependency,package,runtime,set --bundle <this folder>`"}},
		{"more than five of one set", []ProjectHeader{npm("a")}, pageFor(page("a")), append([]Record{set("zz-new 1.0.0")}, family...),
			[]string{"- `zz-kid0`: " + undated, "- `zz-kid1`: " + undated, "- `zz-kid2`: " + undated, "- `zz-kid3`: " + undated, "- `zz-kid4`: " + undated,
				"- and 2 more: `audit query deps --kind dependency,package,runtime,set --bundle <this folder>`"}},
		{"no page", []ProjectHeader{npm("a")}, nil, []Record{both}, nil},
		{"no such row", []ProjectHeader{npm("a")}, pageFor(page("a")), []Record{{Kind: KindDependency, Name: "zz-a", Project: ProjectRef{Dir: "a", Ecosystem: "npm"}}}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := Header{Projects: tc.projects, Page: tc.page}
			var got strings.Builder
			writeChecks(&got, h, buildViews(h, tc.records))
			want := ""
			if tc.want != nil {
				want = "## Check before you follow the page\n\n" + strings.Join(tc.want, "\n") + "\n\n"
			}
			if got.String() != want {
				t.Errorf("got\n%s\nwant\n%s", got.String(), want)
			}
		})
	}
}

// What did not fit is counted from the rows that the file would have had.
func TestCutsCountOnlyShownRows(t *testing.T) {
	in, other := overflowFixture(t, 10, 90, 1), overflowFixture(t, 10, 90, 1)
	in.Findings.Projects = append(in.Findings.Projects, other.Findings.Projects...)
	in.Findings.Projects[1].Dir = "web"
	in.Copies = append(in.Copies, other.Copies...)
	in.Copies[1].Dir = "web"
	in.Findings.Remediation.Projects = append(in.Findings.Remediation.Projects, other.Findings.Remediation.Projects...)
	in.Findings.Remediation.Projects[1].Dir = "web"
	in.Projects = append(in.Projects, other.Projects...)
	res := Build(in)
	if res.Unbalanced != "" {
		t.Fatal(res.Unbalanced)
	}
	web, root := model.PlanPageProject{Dir: "web", Ecosystem: "npm"}, model.PlanPageProject{Dir: ".", Ecosystem: "npm"}
	for _, tc := range []struct {
		name string
		page *model.PlanPageView
		rows string
		// kept and hidden are the rows of summary.md when it keeps 5, and those that digest.md hid.
		kept, omitted, hidden int
	}{
		{"no page", nil, "- 180 development rows of class `none` collapsed", 5, 15, 180},
		{"one project on the page", pageFor(web), "- 90 development rows of class `none` collapsed", 5, 5, 90},
		{"both on the page", pageFor(web, root), "", 0, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := res.Header
			h.Page = tc.page
			data, _ := Render(h, res.Records)
			_, cut, _ := strings.Cut(string(data), "## Not shown\n")
			if tc.rows == "" && (strings.Contains(cut, "development row") || strings.Contains(cut, "set line")) || !strings.Contains(cut, tc.rows) {
				t.Errorf("Not shown, want %q:\n%s", tc.rows, cut)
			}
			s := RenderSectionsCut(h, res.Records, Cut{Level: CollapseDigest, KeepRows: 5, KeepLines: -1})
			left := RenderSectionsCut(h, nil, Cut{KeepRows: -1, KeepLines: -1}).DigestHidden
			rows := 0
			for _, p := range s.Projects {
				rows += len(p.Rows)
			}
			lines := len(leftLines(buildViews(h, res.Records))) - len(s.Left)
			if rows != tc.kept || s.OmittedProd != tc.omitted || s.DigestHidden-lines != tc.hidden || left != 0 {
				t.Errorf("summary.md keeps %d rows and omits %d, and digest.md hid %d", rows, s.OmittedProd, s.DigestHidden-lines)
			}
		})
	}
}
