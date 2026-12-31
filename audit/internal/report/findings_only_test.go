package report

import (
	"html"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

var anyTag = regexp.MustCompile(`<[^>]*>`)

// The report says what is wrong today, and the same with and without a page of the plan. A saved proposal,
// its target and what stops it are not in it.
func TestReportStatesOnlyFacts(t *testing.T) {
	f, d := twoProjects()
	for i := range f.Projects {
		p := &f.Projects[i]
		p.Support = &model.ProjectSupport{Packages: []model.PackageSupport{{Name: p.Libraries[0].Name, Version: "1.0.0",
			Proposed: []model.ProposedVersion{{Version: "1.5.0", Role: model.ProposedFix}, {Version: "1.9.0", Role: "another"}}}}}
		c := &f.CandidateReport.Runtimes[i]
		c.CurrentEOL, c.Evaluated, c.RecommendedReason = "2024-10-07", "3.14", "enough_support"
		c.Blockers = []model.CandidateRuntimeImpact{{Package: "blocks-" + p.Dir, Version: "1.0.0", Requires: "<3.9", Reason: "excludes_line"}}
		d.Copies = append(d.Copies, digest.CopyState{Dir: p.Dir, Ecosystem: "python", ID: "c-" + p.Dir, Location: "at-" + p.Dir, Name: p.Libraries[0].Name,
			Version: "1.0.0", Advisories: []string{"GHSA-2222-3333-4444"}, ClearedBy: "row", Target: "1.9.0"})
	}
	one, two := model.PlanPageProject{Dir: "one", Ecosystem: "python"}, model.PlanPageProject{Dir: "two", Ecosystem: "python"}
	var first string
	for name, page := range map[string]*model.PlanPageView{"no page": nil, "no steps": pageWith(), "some": pageWith(one), "all": pageWith(one, two)} {
		f.PlanPage = page
		doc := rendered(t, f, d)
		for _, dir := range []string{"one", "two"} {
			for _, fact := range []string{"lib-" + dir, "at-" + dir} {
				if !strings.Contains(doc, fact) {
					t.Errorf("%s: the report lost %q", name, fact)
				}
			}
			for _, advice := range []string{"other-" + dir, "open-" + dir, "blocks-" + dir} {
				if strings.Contains(doc, advice) {
					t.Errorf("%s: the report still has %q", name, advice)
				}
			}
		}
		for _, fact := range []string{"Fix target <code>1.5.0", "End of life", "GHSA-2222-3333-4444", "3.8", "support ends 2024-10-07"} {
			if strings.Count(doc, fact) < 2 {
				t.Errorf("%s: the report lost %q", name, fact)
			}
		}
		for _, advice := range []string{"1.9.0", "3.14", "enough_support", "cleared", "plan installs"} {
			if strings.Contains(doc, advice) {
				t.Errorf("%s: the report still has %q", name, advice)
			}
		}
		_, rest, _ := strings.Cut(doc, `<div class="metrics">`)
		if first == "" {
			first = rest
		}
		if rest != first {
			t.Errorf("%s: a page of the plan changes more than the sentence at the top", name)
		}
	}
}

// The packages of an image that an advisory affects are findings, with the revision that has the fix.
func TestImagePackagesStayInTheReport(t *testing.T) {
	f, d := twoProjects()
	one := 1
	f.Platform = &model.Platform{ImageOS: &model.ImageOSReport{Subjects: []model.ImageOSAssessment{{Status: model.ImageOSAssessed, FindingCount: &one,
		Findings: []model.ImageOSFinding{{Package: model.ImageOSPackage{Name: "openssl-in-image", Revision: "3.0.1-r2"}, AdvisoryID: "CVE-2026-0001",
			FixedRevision: "3.0.1-r9", Severity: "high", Source: "vendor"}}}}}}
	doc := rendered(t, f, d)
	for _, fact := range []string{"openssl-in-image", "3.0.1-r2", "CVE-2026-0001", "3.0.1-r9"} {
		if !strings.Contains(doc, fact) {
			t.Errorf("the report lost %q of the image", fact)
		}
	}
}

// Each case is written by hand: what the lockfile has, what a recommendation adds, and what the page then says.
func TestRequiredRangesSayWhatTheyLack(t *testing.T) {
	copies := func(edges ...facts.Edge) []digest.CopyState {
		return []digest.CopyState{{Dir: "one", Ecosystem: "python", ID: "c-1", Name: "lib-one", Version: "1.0.0", Scope: "prod", Dependents: edges}}
	}
	saved := func(from, text string, moved bool) model.CandidateRequirement {
		return model.CandidateRequirement{Project: "one", Ecosystem: "python", Package: "lib-one", Version: "1.0.0", From: from, Range: text, Kind: "prod", Moved: moved}
	}
	const none, more = "This page has none. Another package can still require it.", " This list can be incomplete."
	for name, tc := range map[string]struct {
		copies   []digest.CopyState
		saved    []model.CandidateRequirement
		mismatch bool
		want     string
	}{
		"the lockfile has both": {copies: copies(facts.Edge{Range: "^1"}, facts.Edge{From: "a@2.0.0(peer@1)", Range: "^1.0", Kind: "prod"}, facts.Edge{From: "node_modules/<b>", Range: "<2", Kind: "peer"}),
			saved: []model.CandidateRequirement{saved("a@2.0.0(peer@1)", "^3.0", true), saved("z", "^9", false)},
			want:  "Packages that require it a@2.0.0 requires ^1.0 (prod) node_modules/<b> requires <2 (peer)" + more},
		"members of the workspace": {copies: copies(facts.Edge{From: "importer:libs/common", Range: "1.0.0", Kind: "prod"}, facts.Edge{From: "packages/b", Range: "^1.0.0", Kind: "dev"}),
			want: "Packages that require it libs/common requires 1.0.0 (prod) packages/b requires ^1.0.0 (dev)" + more},
		"the lockfile has no ranges": {copies: copies(facts.Edge{From: "a", Kind: "prod"}, facts.Edge{From: "b", Kind: "prod"}), saved: []model.CandidateRequirement{saved("a", "~1.0", false), saved("b", "^3.0", true)},
			want: "Packages that require it a requires ~1.0 (prod) b · range not recorded (prod)" + more},
		"only the project requires it":                {copies: copies(facts.Edge{Range: "^1"}), saved: []model.CandidateRequirement{saved("z", "^9", false)}, want: none},
		"no counted copy":                             {saved: []model.CandidateRequirement{saved("a", "~1.0", false), saved("b", "^3.0", true)}, want: "Packages that require it a requires ~1.0 (prod)" + more},
		"no counted copy, and all of them move":       {saved: []model.CandidateRequirement{saved("b", "^3.0", true)}, want: none},
		"nothing is saved":                            {want: none},
		"the copies do not belong to the saved audit": {copies: copies(facts.Edge{From: "a", Range: "^1", Kind: "prod"}), mismatch: true, want: none},
	} {
		t.Run(name, func(t *testing.T) {
			f, d := twoProjects()
			// The path names a package that brings it in, so no sentence may say that there is none.
			f.Projects[0].Libraries[0].Paths = []model.Path{{Workspace: "app", Chain: []string{"parent", "lib-one"}}}
			f.CandidateReport.Required, d.Copies, d.Mismatch = tc.saved, tc.copies, tc.mismatch
			_, row, _ := strings.Cut(rendered(t, f, d), ` data-name="lib-one"`)
			row, _, _ = strings.Cut(row, "</tbody>")
			got := ""
			if _, list, found := strings.Cut(row, "<h5>Required ranges</h5>"); found {
				list, _, _ = strings.Cut(list, "</section>")
				list = strings.NewReplacer("</summary>", " ", "</li>", " ").Replace(list)
				got = strings.TrimSpace(html.UnescapeString(anyTag.ReplaceAllString(list, "")))
			}
			if !strings.Contains(html.UnescapeString(row), "parent > lib-one") {
				t.Error("the page does not show the path")
			}
			if got != tc.want {
				t.Errorf("the page says %q, want %q", got, tc.want)
			}
		})
	}
}

// The release of a deprecated package is named.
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

// What a project declares, where the code uses a dependency and where its release notes are are facts. The
// report has them once, for every project, with and without a page.
func TestDirectDependenciesKeepTheirFacts(t *testing.T) {
	f, d := twoProjects()
	yes := true
	record := func(dir, id, version string, usage *digest.Usage) digest.Record {
		order := len(d.Records) + 1
		return digest.Record{Schema: digest.Schema, Kind: digest.KindDependency, ID: id, Order: &order, Name: "lib-" + dir, Declared: ">=1,<2", DeclaredIn: "dependencies",
			Installed: version, Scope: "prod", Project: digest.ProjectRef{Dir: dir, Ecosystem: "python"}, Affected: digest.Counts{Copies: 1},
			Action: &digest.Action{Class: digest.ClassOverride, Target: "1.9.0", Commands: []string{"uv lock --upgrade-package lib"}}, Clears: &digest.Cleared{}, Usage: usage}
	}
	places := func(count int, where ...string) *digest.Usage {
		return &digest.Usage{Status: "referenced", Surfaces: map[string]digest.Surface{"code": {Count: count, Files: count, Where: where}}}
	}
	a := record("one", "dep:a", "1.0.0", places(5, "src/a.py:7", "src/b.py:8"))
	a.CodeChange = &digest.CodeChange{Pointers: []digest.Pointer{{Kind: "releases", URL: "https://example.com/releases"}}}
	b := record("one", "dep:b", "1.0.0", places(1, "src/c.py:9"))
	b.Declared, b.InstalledDeprecated = "1.0.0", &yes
	c := record("two", "dep:c", "", &digest.Usage{Status: "inconclusive", Mentions: []string{"src/d.py:1"}})
	c.Declared, c.DeclaredIn, c.Affected.Copies = "", "", 2
	d.Records = []digest.Record{a, b, c, record("two", "dep:d", "2.0.0", &digest.Usage{Status: "not-found"}), record("two", "dep:e", "3.0.0", nil)}
	for _, page := range []*model.PlanPageView{nil, pageWith(model.PlanPageProject{Dir: "one", Ecosystem: "python"})} {
		f.PlanPage = page
		doc := rendered(t, f, d)
		_, uses, _ := strings.Cut(doc, `id="uses"`)
		uses, _, _ = strings.Cut(uses, "</section>")
		for _, want := range []string{
			"lib-one 1.0.0</strong> · prod · declared <code>&gt;=1,&lt;2</code> in dependencies · 1 affected copy · Used at src/a.py:7, src/b.py:8 and 3 more · <a href=\"https://example.com/releases\">",
			"lib-one 1.0.0</strong> · prod · declared <code>1.0.0</code> in dependencies · installed release deprecated · 1 affected copy · Used at src/c.py:9 · <code>dep:b</code>",
			"lib-two</strong> · prod · 2 affected copies · Used at src/d.py:1 ·",
			"lib-two 2.0.0</strong> · prod · declared <code>&gt;=1,&lt;2</code> in dependencies · 1 affected copy · No reference found ·",
			"lib-two 3.0.0</strong> · prod · declared <code>&gt;=1,&lt;2</code> in dependencies · 1 affected copy · Use not assessed ·",
		} {
			if strings.Count(uses, want) != 1 {
				t.Errorf("not once: %s\nin %s", want, uses)
			}
		}
		if n := strings.Count(uses, "<li>"); n != len(d.Records) {
			t.Errorf("%d entries, want %d", n, len(d.Records))
		}
		if strings.Contains(doc, "1.9.0") || strings.Contains(doc, "uv lock") {
			t.Error("the target or the command of a row is in the report")
		}
	}
}

// Without counted copies the saved recommendations are the only place that names the direct dependency behind
// an affected package. The report takes that from them, and nothing of what they propose.
func TestDirectDependenciesWithoutRecords(t *testing.T) {
	f, d := twoProjects()
	order := 1
	d.Records = []digest.Record{{Schema: digest.Schema, Kind: digest.KindDependency, ID: "dep:a", Order: &order, Name: "lib-one", Installed: "1.0.0", Scope: "prod",
		Project: digest.ProjectRef{Dir: "one", Ecosystem: "python"}, Action: &digest.Action{Class: digest.ClassOverride}, Clears: &digest.Cleared{}}}
	saved := func(dir string) model.CandidateRecommendationSummary {
		return model.CandidateRecommendationSummary{Project: dir, Ecosystem: "python", Controller: "parent", Location: "at", Manifest: "pyproject.toml", Declaration: ">=4,<5", Scope: "dev",
			InstalledDeprecated: true, Actions: []model.CandidateActionSummary{{Package: "parent", Location: "at", Current: "4.1.0", Target: "4.9.9"}},
			Covered:   []model.CandidateLocationSummary{{Package: "child", Version: "1.0.0", Target: "1.9.9", Location: "x"}, {Package: "child", Version: "1.0.0", Location: "y"}},
			Remaining: []model.CandidateLocationSummary{{Package: "other", Version: "2.0.0"}}}
	}
	idle := saved("two")
	idle.Controller, idle.Covered, idle.Remaining = "idle", nil, nil
	f.CandidateReport.Recommendations = []model.CandidateRecommendationSummary{saved("one"), saved("two"), idle}
	doc := rendered(t, f, d)
	_, uses, _ := strings.Cut(doc, `id="uses"`)
	uses, _, _ = strings.Cut(uses, "</section>")
	const want = "<li><code>two</code> · <strong>parent 4.1.0</strong> · dev · declared <code>&gt;=4,&lt;5</code> in pyproject.toml · installed release deprecated · " +
		"brings in <code>child 1.0.0</code>, <code>other 2.0.0</code> · Use not assessed</li>"
	if strings.Count(uses, want) != 1 || strings.Count(uses, "<li>") != 2 {
		t.Errorf("want once, beside the one record: %s\nin %s", want, uses)
	}
	if strings.Contains(doc, "4.9.9") || strings.Contains(doc, "1.9.9") {
		t.Error("a proposed release is in the report")
	}
}

// The first screen shows the facts of each paragraph of the digest: that a count is incomplete, and never how
// much of it a plan covers.
func TestIncompleteCountStays(t *testing.T) {
	f, d := twoProjects()
	h := &d.Header
	h.Projects = []digest.ProjectHeader{{Dir: "one", Ecosystem: "npm", State: 1, CopiesComputed: true, Affected: 3, Candidates: "on"}}
	h.DiscoveryIncomplete = true
	doc := rendered(t, f, d)
	if !strings.Contains(doc, "Audit did not cover the whole repository.") {
		t.Error("the report does not say that Audit did not cover the whole repository")
	}
	for _, advice := range []string{"plan covers", "step-by-step"} {
		if strings.Contains(doc, advice) {
			t.Errorf("the report says %q", advice)
		}
	}
}

// Audit names a fixed release per package when the sources of its advisories do, whatever the form.
func TestFixedReleasesOfAPackage(t *testing.T) {
	stated := func(affected, patched string) model.Advisory {
		return model.Advisory{IDs: []string{"GHSA-" + affected + patched}, Affected: affected, Patched: patched}
	}
	database := stated("", "")
	database.Enrichment = &model.Enrichment{OSV: &model.OSVDetail{Affected: []model.OSVAffected{{Package: "pack", Ranges: []model.OSVRange{{Events: []model.OSVRangeEvent{{Introduced: "0"}, {Fixed: "2.0.0"}}}}}}}}
	open := stated("", "")
	open.Enrichment = &model.Enrichment{OSV: &model.OSVDetail{Affected: []model.OSVAffected{{Package: "pack", Ranges: []model.OSVRange{{Events: []model.OSVRangeEvent{{Introduced: "0"}, {LastAffected: "2.0.0"}}}}}}}}
	tool := stated("", "")
	tool.FixVersions = []string{"2.0.0"}
	for _, tc := range []struct {
		name       string
		advisories []model.Advisory
		want       string
	}{
		{"a range that ends before a release", []model.Advisory{stated("<5.14.2", "")}, "1 of 1 advisory names a fixed release"},
		{"a Composer range", []model.Advisory{stated(">=2.0,<2.13.1|>=3.0,<3.0.1", "")}, "1 of 1 advisory names a fixed release"},
		{"a patched range", []model.Advisory{stated("<=2.13.0", ">=2.13.1")}, "1 of 1 advisory names a fixed release"},
		{"a fixed version of the tool", []model.Advisory{tool}, "1 of 1 advisory names a fixed release"},
		{"a fixed version of the database", []model.Advisory{database}, "1 of 1 advisory names a fixed release"},
		{"a range that ends where the next starts", []model.Advisory{stated(">=1.0.0 <2.0.0 || >=2.0.0 <=2.13.0", "")}, "No advisory names a fixed release"},
		{"a range that holds its last release", []model.Advisory{stated("<=2.13.0", "")}, "No advisory names a fixed release"},
		{"a last affected version", []model.Advisory{open}, "No advisory names a fixed release"},
		{"one advisory of two", []model.Advisory{stated("<=2.13.0", ""), stated("<5.14.2", "")}, "1 of 2 advisories names a fixed release"},
		{"both", []model.Advisory{database, stated("<5.14.2", "")}, "2 of 2 advisories name a fixed release"},
		{"no statement", []model.Advisory{stated("", "")}, "No advisory names a fixed release"},
	} {
		if got := fixedReleases("npm", model.Library{Name: "pack", Version: "1.0.0", Advisories: tc.advisories}); got != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}

// The report names the packages that do not accept the release in use, and not those that a proposed line would meet.
func TestRuntimeRowNamesWhatRefusesTheRelease(t *testing.T) {
	refused := model.CandidateRuntimeImpact{Package: "zz-modern", Version: "1.0.0", Requires: ">=26", Reason: "requires_newer"}
	projected := model.CandidateRuntimeImpact{Package: "zz-patch", Requires: "==3.9.18", Reason: "project_requires_python", ProjectionLine: "3.11"}
	old := model.CandidateRuntimeImpact{Package: "zz-old", Version: "1.0.0", Requires: "<20"}
	for _, tc := range []struct {
		name, evaluated string
		blockers        []model.CandidateRuntimeImpact
		want            []string
	}{
		{"the release in use", "24.11.1", []model.CandidateRuntimeImpact{refused, projected}, []string{"zz-modern 1.0.0 requires >=26 (requires_newer)"}},
		{"another line", "26.x", []model.CandidateRuntimeImpact{refused}, nil},
		{"a record without the line", "24.11.1", []model.CandidateRuntimeImpact{old}, nil},
	} {
		f := model.Findings{Runtimes: &model.Runtimes{Summary: []model.RuntimeRow{{Project: ".", Runtime: "node", Status: "supported"}}},
			CandidateReport: &model.CandidateOverview{Runtimes: []model.CandidateRuntimeSummary{
				{Project: ".", Runtime: "node", Current: "24.11.1", Evaluated: tc.evaluated, Blockers: tc.blockers}}}}
		if got := newRuntimeSection(f).Rows.Shown[0].Refused.Shown; !slices.Equal(got, tc.want) {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}
