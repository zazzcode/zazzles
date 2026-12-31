package report

import (
	"fmt"
	"html"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/planpage"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

var (
	openRows   = regexp.MustCompile(`(?s)<tr><th scope="row">(.*?)</th><td>`)
	openNames  = regexp.MustCompile(`<code>([^<]*)</code>(?: \((\d+)[^)]*\))?`)
	reportOpen = regexp.MustCompile(`(?s)<details data-record="(?:decision|review)".*?<summary><strong>(.*?)</strong>`)
	reviewSize = regexp.MustCompile(`The remediation plan leaves (\d+) copies of it open`)
)

// openOnThePage reads from the drawn page which packages stay open, and how often each.
func openOnThePage(page string) map[string]int {
	open := map[string]int{}
	for _, table := range strings.Split(page, `<table class="wide">`)[1:] {
		table, _, _ = strings.Cut(table, "</table>")
		if !strings.Contains(table, `<th scope="col">What could be done</th>`) {
			continue
		}
		for _, row := range openRows.FindAllStringSubmatch(table, -1) {
			for _, name := range openNames.FindAllStringSubmatch(row[1], -1) {
				n, err := strconv.Atoi(name[2])
				if err != nil {
					n = 1
				}
				open[strings.Join(strings.Fields(html.UnescapeString(name[1])), " ")] += n
			}
		}
	}
	return open
}

// openInTheReport reads the same from Needs a decision.
func openInTheReport(doc string) map[string]int {
	open := map[string]int{}
	_, section, _ := strings.Cut(doc, `id="decisions"`)
	section, _, _ = strings.Cut(section, "</section>")
	for _, row := range strings.Split(section, `<details data-record="`)[1:] {
		name := reportOpen.FindStringSubmatch(`<details data-record="` + row)
		if name == nil {
			continue
		}
		n := 1
		if size := reviewSize.FindStringSubmatch(row); size != nil {
			n, _ = strconv.Atoi(size[1])
		}
		open[strings.Join(strings.Fields(html.UnescapeString(name[1])), " ")] += n
	}
	return open
}

// Whoever made the plan, the report and the page name the same packages that stay open, equally often. The
// report has nothing but the record to know them from here.
func TestReportAndPageLeaveTheSameOpen(t *testing.T) {
	const records = "../../../internal/planpage/testdata/records"
	files, err := filepath.Glob(filepath.Join(records, "*.json"))
	if err != nil || len(files) < 7 {
		t.Fatalf("%d saved plans: %v", len(files), err)
	}
	some := 0
	for _, file := range files {
		t.Run(strings.TrimSuffix(filepath.Base(file), ".json"), func(t *testing.T) {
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
			f, d := model.Findings{PlanPage: model.NewPlanPage("remediation-plan.html", record)}, &Digest{}
			total := 0
			for _, p := range record.Projects {
				f.Projects = append(f.Projects, model.Project{Dir: p.Dir, Ecosystem: p.Ecosystem, Status: "audited"})
				d.Header.Projects = append(d.Header.Projects, digest.ProjectHeader{Dir: p.Dir, Ecosystem: p.Ecosystem})
				if p.NoPlan == nil {
					total += *p.Affected.Value - *p.Ends[len(p.Ends)-1].Cleared.Value
				}
			}
			doc := rendered(t, f, d)
			want, got := openOnThePage(page.String()), openInTheReport(doc)
			if !maps.Equal(got, want) {
				t.Errorf("the report leaves open\n%v\nand the page\n%v", got, want)
			}
			sum := 0
			for _, n := range got {
				sum += n
			}
			if sum != total {
				t.Errorf("the report leaves %d open, and the numbers of the plan %d", sum, total)
			}
			said := "plan leaves nothing open of what Audit found, " + f.PlanPage.When + "."
			if total > 0 {
				some++
				said = fmt.Sprintf(`plan leaves <a href="#decisions">%d `, total)
				if !strings.Contains(doc, fmt.Sprintf("Needs a decision (%d)", total)) {
					t.Errorf("the link to the decisions does not say %d", total)
				}
			}
			if !strings.Contains(doc, said) {
				t.Errorf("the report does not say %q", said)
			}
		})
	}
	if some < 3 {
		t.Errorf("%d saved plans leave something open", some)
	}
}

func openEntry(source, name, version string, count int) remediationplan.StaysOpen {
	return remediationplan.StaysOpen{Source: source, Packages: []remediationplan.PackageCount{{Name: name, Version: version, Count: count}}, Count: count,
		Reason: remediationplan.Note{Code: "does_not_fit", Text: "the release does not fit"}, Way: remediationplan.Way{Text: "Look at it again."}}
}

// A package stays open with its marks, with one entry for several copies, and with the packages that the
// record only counts.
func TestWhatStaysOpenKeepsItsFacts(t *testing.T) {
	f, d := twoProjects()
	a := &f.Projects[0].Libraries[0].Advisories[0]
	a.Source, a.URL = model.SourcePublisher, "https://github.com/o/r/security/advisories/GHSA-2222-3333-4444"
	a.Publisher, a.Enrichment = &model.PublisherStatement{Repository: "o/r"}, &model.Enrichment{Status: model.SourceStatus{OSV: "not_found"}}
	one := model.PlanPageProject{Dir: "one", Ecosystem: "python", Of: remediationplan.OfPackages, Open: []remediationplan.StaysOpen{
		openEntry("a", "lib-one", "1.0.0", 1), openEntry("b", "many", "3", 4)}}
	one.Open[1].PackagesMore, one.Open[1].Count = 2, 7
	f.PlanPage = pageWith(one, model.PlanPageProject{Dir: "two", Ecosystem: "python", Of: remediationplan.OfPackages})
	doc := rendered(t, f, d)
	for _, want := range []string{"Needs a decision (8)", `<a href="#decisions">8 packages</a> open, when every planned pull request is merged and holds.`, "the release does not fit", "Look at it again.",
		"publisher only</a>", "The remediation plan leaves this package open.", "The remediation plan leaves 4 copies of it open.", "2 more packages"} {
		if !strings.Contains(doc, want) {
			t.Errorf("the report does not say %q", want)
		}
	}
	for _, not := range []string{"open-one", "open-two", "The proposed changes leave"} {
		if strings.Contains(doc, not) {
			t.Errorf("the report says %q", not)
		}
	}
}

// Beside a page the report says what is wrong today. What the plan does it leaves to the page, but for the
// check of a planned version against the affected ranges, which stands nowhere else.
func TestReportStatesOnlyFactsBesideThePage(t *testing.T) {
	f, d := twoProjects()
	for i := range f.Projects {
		p := &f.Projects[i]
		p.Support = &model.ProjectSupport{Packages: []model.PackageSupport{{Name: p.Libraries[0].Name, Version: "1.0.0",
			Proposed: []model.ProposedVersion{{Version: "1.5.0", Role: model.ProposedFix}, {Version: "1.9.0", Role: "another"}}}}}
		c := &f.CandidateReport.Runtimes[i]
		c.Evaluated, c.RecommendedReason = "3.14", "enough_support"
		d.Copies = append(d.Copies, digest.CopyState{Dir: p.Dir, Ecosystem: "python", ID: "c-" + p.Dir, Location: "at-" + p.Dir, Name: p.Libraries[0].Name,
			Version: "1.0.0", Advisories: []string{"GHSA-2222-3333-4444"}, ClearedBy: "row", Target: "1.9.0"})
	}
	page := func(dirs ...string) string {
		steps := []model.PlanPageProject{}
		for _, dir := range dirs {
			steps = append(steps, model.PlanPageProject{Dir: dir, Ecosystem: "python", Of: remediationplan.OfPackages})
		}
		f.PlanPage = pageWith(steps...)
		return rendered(t, f, d)
	}
	none, some, all := page(), page("one"), page("one", "two")
	for _, said := range []string{"Proposed <code>1.9.0"} {
		if a, b, c := strings.Count(none, said), strings.Count(some, said), strings.Count(all, said); c != 0 || a > 0 && b != a/2 {
			t.Errorf("%q stands %d times without steps, %d with those of one project and %d with those of both", said, a, b, c)
		}
	}
	if !strings.Contains(none, "Proposed <code>1.9.0") {
		t.Error("the report without steps has none of these words, so the test shows nothing")
	}
	for _, fact := range []string{"1.5.0", "End of life", "GHSA-2222-3333-4444", "enough_support", "plan installs"} {
		if !strings.Contains(all, fact) {
			t.Errorf("the report lost %q", fact)
		}
	}
	if !strings.Contains(some, "Phase <b>0</b>") && !strings.Contains(some, "Phase 0") || !strings.Contains(some, "Upgrade an unsupported runtime first") {
		t.Error("the project without steps lost its runtime prerequisites")
	}
}

// A plan is of the whole project, also when the report shows the copies of some members only.
func TestLinkSaysThatThePlanIsOfTheWholeProject(t *testing.T) {
	f, d := twoProjects()
	const said = "It is for the whole project, not only for the selected copies."
	for _, dir := range []string{"one", "two"} {
		f.PlanPage = pageWith(model.PlanPageProject{Dir: "one", Ecosystem: "python"})
		d.Header.Selection = &digest.Selection{Projects: []digest.ProjectSelection{{Dir: dir, Ecosystem: "python", Members: []string{"."}}}}
		if got := strings.Contains(rendered(t, f, d), said); got != (dir == "one") {
			t.Errorf("a selection in %s, whose steps are on the page: %t, and the report says so: %t", dir, dir == "one", got)
		}
	}
}

// Single assessments have no order, and the page says so. Without a page they keep the names they had.
func TestNoStepsWithoutAnOrder(t *testing.T) {
	f, d := twoProjects()
	for _, page := range []*model.PlanPageView{nil, pageWith(), pageWith(model.PlanPageProject{Dir: "one", Ecosystem: "python"})} {
		f.PlanPage = page
		doc := rendered(t, f, d)
		for _, word := range []string{"Suggested remediation sequence", "two step 1"} {
			if strings.Contains(strings.ToLower(doc), strings.ToLower(word)) != (page == nil) {
				t.Errorf("the report has %q: %t, and a page: %t", word, page != nil, page != nil)
			}
		}
		if page != nil && !strings.Contains(strings.ToLower(doc), "two recommendation 1") {
			t.Error("the recommendation of the project without steps is lost")
		}
	}
}

// The release of a deprecated package is named whether or not its row leads somewhere.
func TestDeprecatedReleaseIsNamed(t *testing.T) {
	f, d := twoProjects()
	f.CandidateReport.Recommendations = []model.CandidateRecommendationSummary{{Project: "one", Ecosystem: "python", Controller: "old", Scope: "prod", Location: "here",
		InstalledDeprecated: true, Actions: []model.CandidateActionSummary{{Package: "old", Location: "here", Current: "4.2.7"}}}}
	f.PlanPage = pageWith(model.PlanPageProject{Dir: "one", Ecosystem: "python"})
	doc := rendered(t, f, d)
	if !slices.ContainsFunc(strings.Split(doc, "<p"), func(s string) bool {
		return strings.Contains(s, "Installed release deprecated") && strings.Contains(s, "4.2.7")
	}) {
		t.Error("the deprecated release has no version")
	}
}

// Where the code uses a dependency and where its release notes are is a fact. It stays when the steps leave,
// and the report has it once.
func TestUsesStayBesideThePage(t *testing.T) {
	f, d := twoProjects()
	order := 1
	d.Records = []digest.Record{{Schema: digest.Schema, Kind: digest.KindDependency, ID: "dep:lib-one", Order: &order, Name: "lib-one", Installed: "1.0.0", Scope: "prod",
		Project: digest.ProjectRef{Dir: "one", Ecosystem: "python"}, Action: &digest.Action{Class: digest.ClassOverride}, Clears: &digest.Cleared{},
		Usage:      &digest.Usage{Status: "referenced", Surfaces: map[string]digest.Surface{"code": {Count: 1, Files: 1, Where: []string{"src/a.py:7"}}}},
		CodeChange: &digest.CodeChange{Pointers: []digest.Pointer{{Kind: "releases", URL: "https://example.com/releases"}}}}}
	d.Header.Projects[0].CopiesComputed = true
	for _, page := range []*model.PlanPageView{nil, pageWith(model.PlanPageProject{Dir: "one", Ecosystem: "python"})} {
		f.PlanPage = page
		doc := rendered(t, f, d)
		for _, fact := range []string{"src/a.py:7", "https://example.com/releases"} {
			if n := strings.Count(doc, fact); n == 0 || page != nil && n != 1 {
				t.Errorf("a page: %t, and %q stands %d times", page != nil, fact, n)
			}
		}
		if strings.Contains(doc, `id="uses"`) != (page != nil) {
			t.Errorf("a page: %t, and the section for the uses is not where it belongs", page != nil)
		}
	}
}

// What the report plans itself it counts without the copies of the projects on the page.
func TestCoveredCountsOnlyTheOtherProjects(t *testing.T) {
	f, d := twoProjects()
	for i, dir := range []string{"one", "two"} {
		d.Header.Projects[i].CopiesComputed = true
		d.Copies = append(d.Copies, digest.CopyState{Dir: dir, Ecosystem: "python", ID: "c-" + dir, Location: "at-" + dir, Name: "lib-" + dir,
			Version: "1.0.0", Advisories: []string{"GHSA-2222-3333-4444"}, ClearedBy: "row", Target: "1.9.0"})
	}
	for want, page := range map[string]*model.PlanPageView{"2 of 2 covered": nil, "1 of 1 covered": pageWith(model.PlanPageProject{Dir: "one", Ecosystem: "python"})} {
		f.PlanPage = page
		if doc := rendered(t, f, d); !strings.Contains(doc, want) {
			t.Errorf("the report does not say %q", want)
		}
	}
}

// The sentence about the counted copies says when their count is incomplete, so it stays beside a page.
func TestIncompleteCountStaysBesideThePage(t *testing.T) {
	const said = "The count is incomplete."
	projects := []digest.ProjectHeader{{Dir: "one", Ecosystem: "npm"}}
	page := pageWith(model.PlanPageProject{Dir: "one", Ecosystem: "npm"})
	for _, at := range []*model.PlanPageView{nil, page} {
		s := screen{outcomes: []digest.Outcome{{Found: digest.Statement{Text: said}, Counted: true, Projects: projects},
			{Found: digest.Statement{Text: "3 advisories found."}, Open: "All 3 are still open.", Where: digest.Statement{Text: "They are in a file."}, Projects: projects}}}
		s.setOutcomes(nil, at)
		if len(s.Outcomes) != 2 || s.Outcomes[0] != said || strings.Contains(string(s.Outcomes[1]), "in a file") != (at == nil) {
			t.Errorf("a page: %t, and the overview says %q", at != nil, s.Outcomes)
		}
		if want := map[bool]int{true: 2, false: 0}[at == nil]; len(s.LeftOutcomes) != want {
			t.Errorf("a page: %t, and Left open says %q", at != nil, s.LeftOutcomes)
		}
	}
}
