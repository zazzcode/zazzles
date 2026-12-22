package report

import (
	"html"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

func TestRuntimeChecksWithoutPlan(t *testing.T) {
	for status, label := range map[string]string{"ending": "Support ending", "supported": "Supported", "eol": "End of life", "unknown": "Verification required"} {
		if runtimeStatus(status) != label {
			t.Errorf("wrong label for %s", status)
		}
	}
	f := model.Findings{Projects: []model.Project{{Dir: ".", Ecosystem: "npm"}}}
	if p := newResults(f, nil, nil); p.Planned || len(p.Badges)+len(p.Changes)+len(p.Decisions) != 0 {
		t.Fatal("absent evidence became a plan")
	}
	f.Runtimes = &model.Runtimes{Summary: []model.RuntimeRow{
		{Project: ".", Ecosystem: "npm", Runtime: "node", Environment: "development", Governing: "floor", Status: "ending"},
	}}
	p := newResults(f, nil, nil)
	if p.Planned || len(p.Badges) != 2 || p.Badges[1].Status != "unknown" {
		t.Fatal("a declared minimum cannot verify deployment")
	}
	f.Runtimes.Summary = append(f.Runtimes.Summary, model.RuntimeRow{Project: ".", Ecosystem: "npm", Runtime: "node", Environment: "observed:production", Status: "supported"})
	p = newResults(f, nil, nil)
	if len(p.Badges) != 2 || len(p.Guidance) != 1 || !strings.Contains(p.Guidance[0], "declared floor") {
		t.Fatal("expected only a floor review", p)
	}
	f.Runtimes.Summary[1].Status = "eol"
	p = newResults(f, nil, nil)
	if len(p.Guidance) != 2 || !strings.Contains(p.Guidance[1], "upgrade the measured runtime") {
		t.Fatal("missing independent deployment check", p)
	}
}

func TestRefactorCreditRequiresSelectedMove(t *testing.T) {
	order := 2
	d := &Digest{Records: []digest.Record{{
		ID: "group", Project: digest.ProjectRef{Dir: ".", Ecosystem: "npm"}, Order: &order,
		Action: &digest.Action{Class: digest.ClassOverride}, Clears: &digest.Cleared{Copies: 2},
	}}}
	f := model.Findings{Projects: []model.Project{{Dir: ".", Ecosystem: "npm"}}, CandidateReport: &model.CandidateOverview{}}
	for _, loc := range []string{"a", "b"} {
		d.Copies = append(d.Copies, digest.CopyState{Dir: ".", Ecosystem: "npm", Name: "lib", Version: "1", ID: loc, Location: loc, Target: "2", ClearedBy: "group"})
		f.CandidateReport.Recommendations = append(f.CandidateReport.Recommendations, model.CandidateRecommendationSummary{
			Project: ".", Ecosystem: "npm", Remaining: []model.CandidateLocationSummary{{Location: loc, Package: "lib", Version: "1", RefactorTargets: []string{"3"}}},
		})
	}
	if p := newResults(f, d, nil); p.Refactors != 0 || p.Covered != 2 || len(p.Decisions) != 0 {
		t.Fatalf("unselected alternative changed projection %+v", p)
	}
	for i := range d.Copies {
		d.Copies[i].Target = "3"
	}
	p := newResults(f, d, nil)
	if len(p.Changes) != 1 || len(p.Changes[0].Flags) != 2 || p.Phases[2].Flagged != 1 || p.Refactors != 1 || p.Covered != 2 {
		t.Fatalf("two selected members must flag their group once %+v", p)
	}
	d.Mismatch = true
	if p := newResults(f, d, nil); p.Planned || p.Covered != 0 {
		t.Fatal("mismatched records became a plan")
	}
}

func TestPackageReviewsAcrossProjects(t *testing.T) {
	f := model.Findings{
		Projects: []model.Project{{Dir: ".", Ecosystem: "npm"}, {Dir: "service", Ecosystem: "python"}},
		CandidateReport: &model.CandidateOverview{Unresolved: []model.CandidateAssessmentSummary{
			{Project: "service", Ecosystem: "python", Package: "unresolved", Version: "1", Status: "unknown"},
		}},
	}
	for _, mixed := range []bool{false, true} {
		d := &Digest{}
		if mixed {
			d.Header.Projects = []digest.ProjectHeader{{Dir: ".", Ecosystem: "npm", CopiesComputed: true, Candidates: "on"}}
			f.CandidateReport.Groups = []model.CandidateGroupSummary{
				{Project: ".", Ecosystem: "npm", Package: "already-projected"},
				{Project: "service", Ecosystem: "python", Package: "proposed", Current: "1", Target: "2"},
			}
		}
		p := newResults(f, d, nil)
		if p.PackagePlan == nil || len(p.PackagePlan.Reviews) != 1 || p.PackagePlan.Reviews[0].Package != "unresolved" || p.Planned != mixed {
			t.Errorf("lost unresolved assessment, mixed=%t", mixed)
			continue
		}
		if mixed && (len(p.PackagePlan.Actions) != 1 || p.PackagePlan.Actions[0].Package != "proposed" || p.Covered != 0) {
			t.Error("package action changed installation credit")
		}
		var page strings.Builder
		if err := WriteHTMLEvidence(&page, f, "", d, nil); err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{`id="changes"`, `id="decisions"`, `data-record="review"`} {
			if strings.Count(page.String(), want) != 1 {
				t.Errorf("missing or duplicate %s", want)
			}
		}
		if mixed && strings.Count(page.String(), `data-record="proposal"`) != 1 {
			t.Error("mixed plan dropped package action")
		}
	}
}

func TestInvestigationRetainsEveryRecordedReason(t *testing.T) {
	f := model.Findings{Projects: []model.Project{{Dir: ".", Ecosystem: "python"}}, CandidateReport: &model.CandidateOverview{
		Unresolved: []model.CandidateAssessmentSummary{{Project: ".", Ecosystem: "python", Status: "unknown", Reason: "action_evidence_incomplete", ResultReasons: []string{"metadata_missing", "release_limit", "additional_gap"}}},
	}}
	r := newResults(f, nil, nil).PackagePlan.Reviews[0]
	for _, want := range []string{"Release metadata is missing", "release limit", "additional gap", "saved assessment"} {
		if !strings.Contains(r.Detail, want) {
			t.Errorf("omitted %q from investigation guidance %q", want, r.Detail)
		}
	}
}

// Phase 0 shows one badge per project, runtime and status, worst first, with its declaration
// count. Every row that is not supported is listed with where it was found; supported rows are
// only counted.
func TestRuntimeBadgesAggregate(t *testing.T) {
	line := func(v, status string) []model.RuntimeLine { return []model.RuntimeLine{{Line: v, Status: status}} }
	f := model.Findings{Projects: []model.Project{{Dir: ".", Ecosystem: "npm"}, {Dir: "frontend", Ecosystem: "npm"}}}
	f.Runtimes = &model.Runtimes{Summary: []model.RuntimeRow{
		{Project: ".", Ecosystem: "npm", Runtime: "node", Environment: "ci", Context: ".github/workflows/ci.yml#test", Status: "supported", Lines: line("24", "supported")},
		{Project: ".", Ecosystem: "npm", Runtime: "node", Environment: "runtime", Context: "Dockerfile", Status: "eol", Lines: line("18", "eol")},
		{Project: ".", Ecosystem: "npm", Runtime: "node", Environment: "ci", Context: ".github/workflows/ci.yml#lint", Status: "supported", Lines: line("24", "supported")},
		{Project: "frontend", Ecosystem: "npm", Runtime: "node", Environment: "project", Status: "unknown", Reasons: []string{"no_declaration"}},
	}}
	p := newResults(f, nil, nil)
	var got []string
	for _, b := range p.Badges {
		got = append(got, b.Scope+"="+b.Status)
	}
	want := []string{"Root · Node.js · 1 place checked=eol", "Root · Node.js · 2 places checked=supported",
		"Frontend · Node.js · 1 place checked=unknown", "Frontend · deployed version=unknown"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("badges\n got %q\nwant %q", got, want)
	}
	if p.Supported != 2 || len(p.Attention) != 2 {
		t.Fatalf("supported %d, attention %d; want 2 and 2", p.Supported, len(p.Attention))
	}
	if a := p.Attention[0]; a.Project != "Root" || a.Where != "runtime image Dockerfile" || a.Lines == "" || a.Status != "eol" {
		t.Fatalf("attention row lost its place: %+v", a)
	}
	if a := p.Attention[1]; a.Project != "Frontend" || len(a.Reasons) != 1 || a.Reasons[0] != (runtimeReason{"no version declared", "no_declaration"}) {
		t.Fatalf("attention row lost its reason: %+v", a)
	}
	if projectLabel("packages/api") != "packages/api" || projectLabel(".") != "Root" {
		t.Fatal("project labels changed")
	}
}

// A package Audit could not decide keeps the audit tool's own fix and the advisories that fix
// leaves open. An enrichment fix or a fix of another package is not the tool's.
func TestToolFixNote(t *testing.T) {
	tool := func(target string, open ...string) model.Fix {
		return model.Fix{Target: target, Source: "tool", Unresolved: open}
	}
	enriched := model.Fix{Target: "9.9.9", Source: "osv"}
	original := tool("2.15.0", "CVE-2025-45768")
	p := model.Project{Libraries: []model.Library{
		{Name: "pyjwt", Version: "2.8.0", Fix: tool("2.15.0", "CVE-2025-45768")},
		{Name: "requests", Version: "2.32.3", Fix: tool("2.33.0")},
		{Name: "jinja2", Version: "3.0.0"},
		{Name: "many", Version: "1.0.0", Fix: tool("2.0.0", "CVE-1", "CVE-2")},
		{Name: "nofix", Version: "1.0.0", Fix: tool("", "CVE-3", "CVE-4")},
		{Name: "enriched", Version: "1.0.0", Fix: enriched},
		{Name: "restored", Version: "1.0.0", Fix: enriched, ToolFix: &original},
		{Name: "child", Version: "1.0.0", Fix: model.Fix{Target: "3.0.0", Source: "tool", Package: "parent"}},
		{Name: "uncertain", Version: "1.0.0", Fix: model.Fix{Available: true, Source: "tool", Unresolved: []string{"GHSA-1"}}},
	}}
	for _, tc := range []struct{ name, version, want string }{
		{"pyjwt", "2.8.0", "The audit tool names 2.15.0 as its fix. That release leaves CVE-2025-45768 open."},
		{"requests", "2.32.3", "The audit tool names 2.33.0 as its fix."},
		{"jinja2", "3.0.0", ""},
		{"many", "1.0.0", "The audit tool names 2.0.0 as its fix. That release leaves CVE-1, CVE-2 open."},
		{"nofix", "1.0.0", "The audit tool lists no fixed release for CVE-3, CVE-4."},
		{"enriched", "1.0.0", ""},
		{"restored", "1.0.0", "The audit tool names 2.15.0 as its fix. That release leaves CVE-2025-45768 open."},
		{"child", "1.0.0", ""},
		{"uncertain", "1.0.0", "The audit tool reports a fix but names no release."},
		{"pyjwt", "2.9.0", ""},
	} {
		if got := toolFixNote(p, tc.name, tc.version); got != tc.want {
			t.Errorf("%s %s: got %q, want %q", tc.name, tc.version, got, tc.want)
		}
	}
}

// A runtime image or any measured environment counts as a deployment, as lifecycle's
// deployment_unobserved does; an end-of-life measurement asks for the upgrade first.
func TestMeasuredEnvironmentObserved(t *testing.T) {
	f := model.Findings{Projects: []model.Project{{Dir: ".", Ecosystem: "npm"}}}
	f.Runtimes = &model.Runtimes{Summary: []model.RuntimeRow{
		{Project: ".", Ecosystem: "npm", Runtime: "node", Environment: "observed:staging", Status: "eol"},
	}}
	p := newResults(f, nil, nil)
	for _, b := range p.Badges {
		if strings.Contains(strings.ToLower(b.Scope), "deployed version") {
			t.Fatal("a staging measurement left the deployment unobserved")
		}
	}
	if len(p.Guidance) != 1 || !strings.Contains(p.Guidance[0], "measured staging") || !strings.Contains(p.Guidance[0], "upgrade the measured runtime") {
		t.Fatalf("guidance %q", p.Guidance)
	}
}

// A project whose only deployment evidence is its runtime image is not left unobserved.
func TestRuntimeImageObserved(t *testing.T) {
	f := model.Findings{Projects: []model.Project{{Dir: ".", Ecosystem: "npm"}}}
	f.Runtimes = &model.Runtimes{Summary: []model.RuntimeRow{
		{Project: ".", Ecosystem: "npm", Runtime: "node", Environment: "runtime", Context: "Dockerfile", Status: "supported"},
	}}
	badges := newResults(f, nil, nil).Badges
	if len(badges) == 0 {
		t.Fatal("no runtime badges")
	}
	for _, b := range badges {
		if strings.Contains(strings.ToLower(b.Scope), "deployed version") {
			t.Fatal("a runtime image left the deployment unobserved")
		}
	}
}

// TestPlanSetCommandNotes: a set in the plan names the packages its commands leave out, and says
// when its commands were cut from the record, so neither reads as the whole set.
func TestPlanSetCommandNotes(t *testing.T) {
	render := func(commands []string, more int, members ...*digest.Action) string {
		order := 1
		project := digest.ProjectRef{Dir: ".", Ecosystem: "npm"}
		d := &Digest{Records: []digest.Record{
			{Kind: digest.KindSet, ID: "set:.:override", Project: project, Order: &order, Clears: &digest.Cleared{Copies: 1}, Leaves: &digest.Left{},
				Action: &digest.Action{Class: digest.ClassOverride, Commands: commands, CommandsMore: more}},
		}}
		for i, member := range members {
			name := []string{"zz-x", "zz-y"}[i]
			d.Records = append(d.Records, digest.Record{Kind: digest.KindPackage, ID: "pkg:.:override:" + name, Project: project, Action: member,
				Package: &digest.PackageMove{SetID: "set:.:override", Name: name}})
		}
		p := newResults(model.Findings{Projects: []model.Project{{Dir: ".", Ecosystem: "npm"}}, CandidateReport: &model.CandidateOverview{}}, d, nil)
		if len(p.Changes) != 1 {
			t.Fatalf("changes %+v", p.Changes)
		}
		var b strings.Builder
		if err := htmlReport.ExecuteTemplate(&b, "change", p.Changes[0]); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	const partial, cut, none = "No command for 1 of its 1 packages: zz-x (template_unverified).", "Commands cut to fit the record: 3.", "No command recorded"
	without := &digest.Action{CommandReason: "template_unverified"}
	with := &digest.Action{Commands: []string{"zz-command"}}
	for _, tc := range []struct {
		name     string
		commands []string
		more     int
		member   *digest.Action
		want     []string
	}{
		{"whole", []string{"zz-command"}, 0, with, nil},
		{"a member without a command", []string{"zz-command"}, 0, without, []string{partial}},
		{"cut", []string{"zz-command"}, 3, with, []string{cut}},
		{"cut to nothing", nil, 3, without, []string{partial, cut}},
		{"no command", nil, 0, without, []string{none}},
	} {
		html := render(tc.commands, tc.more, tc.member)
		for _, text := range []string{partial, cut, none} {
			if got, want := strings.Contains(html, text), slices.Contains(tc.want, text); got != want {
				t.Errorf("%s: %q shown %v, want %v", tc.name, text, got, want)
			}
		}
		if note, list := strings.Index(html, partial), strings.LastIndex(html, "</pre>"); note >= 0 && note < list {
			t.Errorf("%s: the note stands before the commands it is about", tc.name)
		}
	}
	// No command for the set because of one member: the other keeps its own.
	withheld := render(nil, 0, without, with)
	if !strings.Contains(withheld, "No command for the set, because the command of zz-x was withheld (template_unverified). Its other packages keep their own commands in their records.") ||
		strings.Contains(withheld, none) || strings.Contains(withheld, "one after another") {
		t.Errorf("withheld set: %s", withheld)
	}
	// No command at all, for two reasons.
	html := render(nil, 0, without, &digest.Action{CommandReason: "command_conflicts_earlier_row"})
	if !strings.Contains(html, "No command for any of its 2 packages: zz-y (command_conflicts_earlier_row); zz-x (template_unverified).") || strings.Contains(html, none) {
		t.Errorf("two reasons: %s", html)
	}
}

// TestPrintableCommandsRenderUnchanged: the report prints every command digest.PrintableCommand
// accepts, in a plan entry and in the saved assessment, exactly as its record holds it once the
// browser decodes the HTML.
func TestPrintableCommandsRenderUnchanged(t *testing.T) {
	command := ""
	for c := rune(' '); c <= '~'; c++ {
		if digest.PrintableCommand(string(c)) {
			command += string(c)
		}
	}
	for _, text := range []string{command, command + "** ||" + command} {
		if !digest.PrintableCommand(text) {
			t.Fatalf("%q is not printable", text)
		}
		if got := html.UnescapeString(string(inline("`" + text + "`"))); got != "<code>"+text+"</code>" {
			t.Errorf("entry %q", got)
		}
		order := 1
		p := newResults(model.Findings{Projects: []model.Project{{Dir: ".", Ecosystem: "npm"}}, CandidateReport: &model.CandidateOverview{}}, &Digest{Records: []digest.Record{
			{Kind: digest.KindDependency, ID: "dep", Project: digest.ProjectRef{Dir: ".", Ecosystem: "npm"}, Order: &order, Clears: &digest.Cleared{Copies: 1},
				Leaves: &digest.Left{}, Action: &digest.Action{Class: digest.ClassBump, Commands: []string{text}}}}}, nil)
		var b strings.Builder
		if err := htmlReport.ExecuteTemplate(&b, "change", p.Changes[0]); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(html.UnescapeString(b.String()), "<pre>"+text+"</pre>") {
			t.Errorf("the saved assessment does not print %q", text)
		}
	}
}
