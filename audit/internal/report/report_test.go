package report

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"flag"
	"html"
	"regexp"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// The CLI package owns the golden files. Accept its flag in the module-wide test command.
var _ = flag.Bool("update", false, "regenerate audit golden outputs")

func fixture() model.Findings {
	advisory := model.Advisory{Title: "Example advisory", IDs: []string{"example-1"}, Source: "npm", Severity: "high", URL: "https://example.org/one"}
	library := model.Library{Name: "library", Version: "1.0.0", Scope: "prod", Advisories: []model.Advisory{advisory}}
	return model.Findings{Target: "sample", GeneratedAt: "2026-11-29T12:00:00Z", Scope: "all", Layout: "monorepo",
		Projects: []model.Project{
			{Dir: "client", Name: "client", Ecosystem: "npm", Status: "audited", Tool: model.Tool{Name: "npm", Version: "12.2.0"},
				Workspaces: []string{"."}, Libraries: []model.Library{library}, Counts: model.Count([]model.Library{library})},
			{Dir: "service", Name: "service", Ecosystem: "python", Status: "unsupported", Reason: "tool unavailable"},
		}}
}

func htmlOutput(t *testing.T, f model.Findings) string {
	t.Helper()
	var b bytes.Buffer
	if err := WriteHTML(&b, f); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestReportSections(t *testing.T) {
	doc := htmlOutput(t, fixture())
	for _, s := range []string{"Repository overview", "Development-only records", "Production records", "No fix available",
		"Project status", "Scope and limits", "Reachability was not assessed", "an empty report is not a safety verdict",
		`<table class="dependency-table" data-sortable`, `<td colspan="6"><details class="library-details"`, `href="#project-0-npm"`, "npm 12.2.0", "tool unavailable"} {
		if !strings.Contains(strings.ToLower(doc), strings.ToLower(s)) {
			t.Errorf("missing %q", s)
		}
	}
}

func TestReportNoExternalResources(t *testing.T) {
	doc := htmlOutput(t, fixture())
	scripts := regexp.MustCompile(`(?s)<script>(.*?)</script>`).FindAllStringSubmatch(doc, -1)
	if len(scripts) != 1 {
		t.Fatalf("scripts = %d", len(scripts))
	}
	hash := sha256.Sum256([]byte(scripts[0][1]))
	if !strings.Contains(html.UnescapeString(doc), "sha256-"+base64.StdEncoding.EncodeToString(hash[:])) ||
		!strings.Contains(doc, "default-src 'none'") ||
		regexp.MustCompile(`(?i)<(iframe|link|img)\b|\ssrc=`).MatchString(doc) {
		t.Fatal("report loads an external resource or does not pin the bundled script")
	}
}

func TestReportHostileText(t *testing.T) {
	f := fixture()
	attack := "<script>\u202e" + strings.Repeat("z", 5000)
	l := &f.Projects[0].Libraries[0]
	l.Name = attack
	l.Advisories[0].Title = attack
	l.Advisories[0].URL = "https://user:pass@example.org/one"
	var summary bytes.Buffer
	if err := WriteSummary(&summary, f); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{htmlOutput(t, f), summary.String()} {
		if strings.Contains(text, "<script>"+strings.Repeat("z", 10)) || strings.Contains(text, "\u202e") ||
			strings.Contains(text, strings.Repeat("z", 193)) || strings.Contains(text, "user:pass") {
			t.Fatal("rendered hostile input")
		}
	}
}

func TestReportOverview(t *testing.T) {
	f := fixture()
	doc := htmlOutput(t, f)
	head := strings.Index(doc, "Repository overview")
	first := strings.Index(doc, `href="#project-0-npm"`)
	second := strings.Index(doc, `href="#project-1-python"`)
	if head < 0 || head > first || first > second || second > strings.Index(doc, `id="project-0-npm"`) {
		t.Fatal("overview rows are missing, out of order or detached from project sections")
	}
}

func TestReportTotalsMatch(t *testing.T) {
	f := fixture()
	f.Schema, f.AuditVersion = model.Schema, "dev"
	f.Ecosystems, f.Limits = []string{"npm", "php"}, []string{}
	f.AdvisoryDetails = "enabled"
	shared := model.Advisory{IDs: []string{"shared"}, Severity: "low", Source: "npm", Ordering: &model.Ordering{Band: "high"}}
	moderate := model.Advisory{IDs: []string{"separate"}, Severity: "moderate", Source: "npm"}
	development := shared
	development.Ordering = &model.Ordering{Band: "critical"}
	secondProject := shared
	secondProject.Severity = "high"
	f.Projects = []model.Project{
		{Dir: "client", Name: "client", Language: "javascript", Ecosystem: "npm", Status: "audited", Workspaces: []string{"."}, Inputs: []model.Input{}, Libraries: []model.Library{
			{Name: "library", Version: "1.0.0", Scope: "prod", Advisories: []model.Advisory{shared, moderate}, Fix: model.Fix{Available: true}},
			{Name: "library", Version: "2.0.0", Scope: "dev", Advisories: []model.Advisory{development}},
		}},
		{Dir: "service", Name: "service", Language: "javascript", Ecosystem: "npm", Status: "audited", Workspaces: []string{"."}, Inputs: []model.Input{}, Libraries: []model.Library{
			{Name: "library", Version: "1.0.0", Scope: "prod", Advisories: []model.Advisory{secondProject}, Fix: model.Fix{Available: true}},
		}},
		{Dir: "php", Name: "php", Language: "php", Ecosystem: "php", Status: "audited", Workspaces: []string{"."}, Inputs: []model.Input{}, Libraries: []model.Library{
			{Name: "old/package", Version: "1.0.0", Scope: "dev", Abandoned: &model.Abandoned{}},
		}},
	}
	for i := range f.Projects {
		f.Projects[i].Counts = model.Count(f.Projects[i].Libraries)
	}
	totals := model.ComputeTotals(f)
	f.Totals = &totals
	var data bytes.Buffer
	if err := WriteFindings(&data, f); err != nil {
		t.Fatal(err)
	}
	saved, err := ReadFindings(data.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if saved.Totals == nil || saved.Totals.Advisories.Total() != 2 || saved.Totals.Records != 3 || saved.Totals.Occurrences.Total() != 4 {
		t.Fatalf("unexpected saved totals: %+v", saved.Totals)
	}

	for _, tc := range []struct {
		name       string
		totals     *model.Totals
		run        *model.RunRecord
		wantNotice bool
	}{
		{name: "legacy", wantNotice: true},
		{name: "enrichment only", totals: saved.Totals, run: &model.RunRecord{Steps: []model.EnrichStep{{Command: "enrich"}}}, wantNotice: true},
		{name: "known origin", totals: saved.Totals, run: &model.RunRecord{Command: "ingest"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rendered := saved
			rendered.Totals, rendered.Run = tc.totals, tc.run
			var summary bytes.Buffer
			if err := WriteSummary(&summary, rendered); err != nil {
				t.Fatal(err)
			}
			for name, report := range map[string]string{"HTML": htmlOutput(t, rendered), "summary": summary.String()} {
				for _, text := range []string{"2 distinct advisory IDs", "1 critical · 0 high · 1 moderate",
					"3 affected package-version records", "4 advisory occurrences", "Abandoned packages"} {
					if !strings.Contains(report, text) {
						t.Errorf("%s missing %q", name, text)
					}
				}
				if strings.Contains(report, "Original run options were unrecorded.") != tc.wantNotice {
					t.Errorf("%s did not distinguish recorded and missing original options", name)
				}
			}
		})
	}
}

func TestOrderedLegacyCounts(t *testing.T) {
	f := fixture()
	f.Schema, f.AuditVersion = model.Schema, "dev"
	f.Ecosystems, f.Limits = []string{"npm"}, []string{}
	f.AdvisoryDetails = "enabled"
	f.Projects = f.Projects[:1]
	project := &f.Projects[0]
	project.Language, project.Inputs = "javascript", []model.Input{}
	first := &project.Libraries[0]
	first.Advisories[0].Severity = "low"
	second := *first
	second.Version = "2.0.0"
	advisory := first.Advisories[0]
	advisory.Severity = "critical"
	second.Advisories = []model.Advisory{advisory}
	project.Libraries = append(project.Libraries, second)
	project.Counts = model.Count(project.Libraries)
	model.RankFindings(&f)
	if project.Libraries[0].Version != "2.0.0" {
		t.Fatal("fixture did not exercise reordering")
	}
	totals := model.ComputeTotals(f)
	f.Totals = &totals
	var data bytes.Buffer
	if err := WriteFindings(&data, f); err != nil {
		t.Fatal(err)
	}
	saved, err := ReadFindings(data.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if saved.Projects[0].Counts.Low != 1 || saved.Projects[0].Counts.Critical != 0 ||
		saved.Totals.AdvisoriesByToolSeverity.Critical != 1 ||
		saved.Projects[0].Libraries[0].Version != "2.0.0" {
		t.Fatal("legacy counts, repository totals, or order changed")
	}
}

func TestReportSeparatesDependencyScopes(t *testing.T) {
	f := fixture()
	prod := f.Projects[0].Libraries[0]
	prod.Name = "production-library"
	dev := prod
	dev.Name, dev.Scope = "development-library", "dev"
	dev.Advisories = []model.Advisory{{IDs: []string{"example-2"}, Severity: "moderate"}}
	f.Projects[0].Libraries = []model.Library{dev, prod}
	f.Projects[0].Counts = model.Count(f.Projects[0].Libraries)

	doc := htmlOutput(t, f)
	prodStart := strings.Index(doc, "Production dependencies</h3>")
	devStart := strings.Index(doc, "Development and test dependencies</h3>")
	if prodStart < 0 || devStart <= prodStart {
		t.Fatal("expected production and development headings in that order")
	}
	if !strings.Contains(doc, `href="#dependencies-0-prod"`) || !strings.Contains(doc, `href="#dependencies-0-dev"`) {
		t.Fatal("expected a direct link to each dependency section")
	}
	prodTable := doc[prodStart:devStart]
	noFixStart := strings.Index(doc, "<h2>No fix available</h2>")
	if noFixStart <= devStart {
		t.Fatal("no-fix section should follow dependency tables")
	}
	devTable := doc[devStart:noFixStart]
	if !strings.Contains(prodTable, `data-name="production-library"`) ||
		strings.Contains(prodTable, `data-name="development-library"`) ||
		!strings.Contains(devTable, `data-name="development-library"`) ||
		strings.Contains(devTable, `data-name="production-library"`) ||
		strings.Count(doc, `class="dependency-table" data-sortable`) != 2 {
		t.Fatal("expected each scope to have its own independently sortable table")
	}
	if !strings.Contains(doc[:prodStart], "2 distinct advisory IDs</strong> · 0 critical · 1 high · 1 moderate") {
		t.Fatal("repository-wide severity counts should remain visible above the scope tables")
	}
	if !strings.Contains(prodTable, "Advisories by severity · 0 critical · 1 high · 0 moderate") ||
		!strings.Contains(devTable, "Advisories by severity · 0 critical · 0 high · 1 moderate") {
		t.Fatal("each section should count only its own advisories")
	}

	noFix := doc[noFixStart:]
	noFixDev := strings.Index(noFix, `id="no-fix-dev"`)
	if noFixDev < 0 || !strings.Contains(noFix[:noFixDev], "<strong>high</strong> · client · <code>production-library</code>") ||
		strings.Contains(noFix[:noFixDev], "<code>development-library</code>") ||
		!strings.Contains(noFix[noFixDev:], "<strong>moderate</strong> · client · <code>development-library</code>") ||
		strings.Contains(noFix[noFixDev:], "<code>production-library</code>") {
		t.Fatal("expected separate production and development lists with severity in the no-fix section")
	}

	f.Scope = "prod"
	f.Projects[0].Libraries = []model.Library{prod}
	if strings.Contains(htmlOutput(t, f), "Development and test dependencies</h3>") {
		t.Fatal("production-only report showed a development section")
	}
	f.Scope = "dev"
	f.Projects[0].Libraries = []model.Library{dev}
	if strings.Contains(htmlOutput(t, f), "Production dependencies</h3>") {
		t.Fatal("development-only report showed a production section")
	}
}

func TestReportDefaultsToSeverityOrder(t *testing.T) {
	f := fixture()
	for _, scope := range []string{"prod", "dev"} {
		for _, level := range []string{"info", "unknown", "high", "critical", "low"} {
			l := model.Library{Name: scope + "-" + level, Version: "1.0.0", Scope: scope, Advisories: []model.Advisory{
				{IDs: []string{scope + "-" + level}, Severity: level},
			}}
			if level == "critical" {
				l.Advisories = append(l.Advisories, model.Advisory{IDs: []string{scope + "-unrated"}, Severity: "unknown"})
			}
			f.Projects[0].Libraries = append(f.Projects[0].Libraries, l)
		}
	}
	doc := htmlOutput(t, f)
	for _, scope := range []string{"prod", "dev"} {
		last := -1
		for _, level := range []string{"critical", "high", "low", "info", "unknown"} {
			position := strings.Index(doc, `data-name="`+scope+"-"+level+`"`)
			if position <= last {
				t.Fatalf("%s %s finding is missing or out of severity order", scope, level)
			}
			last = position
		}
	}
	if strings.Count(doc, `scope="col" aria-sort="descending"`) != 2 {
		t.Fatal("each scope should identify severity as the active descending sort")
	}
}

func TestEnrichedCVEDetails(t *testing.T) {
	var output bytes.Buffer
	const first = "CVE-2025-29927"
	const second = "CVE-2026-39823"
	f := model.Findings{Scope: "all", AdvisoryDetails: "enabled", Projects: []model.Project{
		{Status: "audited", Ecosystem: "npm", Libraries: []model.Library{
			{Name: "sample", Scope: "prod", Rank: 1, Advisories: []model.Advisory{
				{IDs: []string{first}, Severity: "low", Source: "tool", URL: model.NVDURL(first),
					Ordering: &model.Ordering{Band: "high"},
					Enrichment: &model.Enrichment{
						CVEStatus: []model.CVESources{{CVE: first, NVD: "fetched"}, {CVE: second, NVD: "skipped"}},
						OSV:       &model.OSVDetail{References: []model.Reference{{URL: model.NVDURL(first), Type: "ADVISORY"}}},
						NVD: []model.NVDDetail{{CVE: first, AnalysisStatus: "Deferred", CWE: []string{"CWE-22"}, Mechanism: &model.Mechanism{Text: "Explains the issue", SourceField: "descriptions[lang=en].value"},
							AffectedSymbols: []model.AffectedSymbol{{Name: "Template.Execute", SourceField: "affected[].affectedData[].programRoutines[].name", Provider: "sample provider"}}}},
						KEV: []model.KEVEntry{{CVE: first, Listed: true, DateAdded: "2026-10-01", DueDate: "2026-10-21", RansomwareUse: "Known"}},
					},
				},
				{IDs: []string{"npm-advisory:123"}, Severity: "low", Source: "tool",
					Enrichment: &model.Enrichment{OSV: &model.OSVDetail{Mechanism: &model.Mechanism{Text: "A mechanism without affected symbols", SourceField: "details"}}}},
			}},
		}},
	}}
	if err := WriteHTML(&output, f); err != nil {
		t.Fatal(err)
	}
	html := output.String()
	for _, needed := range []string{
		`<p><strong>Affected functions</strong> <code>Template.Execute</code></p>`,
		`<details class="source-evidence"><summary><strong>NVD ` + first + `</strong> · Deferred · <a href="https://cwe.mitre.org/data/definitions/22.html">CWE-22</a>`,
		"sample provider", "Known exploited", "2026-10-21",
		"NVD record " + second + "</a> · skipped", "A mechanism without affected symbols"} {
		if !strings.Contains(html, needed) {
			t.Errorf("missing %q", needed)
		}
	}
	if strings.Count(html, "<strong>Affected functions</strong>") != 1 ||
		strings.Contains(html, "No affected functions named") {
		t.Fatal("affected functions should appear only for the advisory with named evidence")
	}
	for _, id := range []string{first, second} {
		if strings.Count(html, `href="`+model.NVDURL(id)+`"`) != 1 {
			t.Errorf("expected one direct link to %s", id)
		}
	}
}

func TestOfflineKnownCVE(t *testing.T) {
	f := fixture()
	f.AdvisoryDetails = "offline"
	f.Projects[0].Libraries[0].Advisories[0].IDs = []string{"CVE-2025-29927", "CVE-2025-29927"}
	var b bytes.Buffer
	if err := WriteHTML(&b, f); err != nil {
		t.Fatal(err)
	}
	if strings.Count(b.String(), "NVD record CVE-2025-29927</a> · skipped") != 1 {
		t.Fatal("offline report did not show one skipped NVD link for the known CVE")
	}
}

func TestExpandedDetailsSpanTable(t *testing.T) {
	f := fixture()
	f.Projects[0].Libraries[0].Paths = []model.Path{{Workspace: "client", Chain: []string{"client", "library"}}}
	doc := htmlOutput(t, f)
	panel := regexp.MustCompile(`(?s)<tbody>\s*<tr class="library-row"[^>]*>.*?aria-controls="([^"]+)".*?</tr>\s*<tr class="detail-row"><td colspan="6"><details class="library-details" id="([^"]+)">(.*?)</details></td></tr></tbody>`).FindStringSubmatch(doc)
	if len(panel) != 4 || panel[1] != panel[2] || !strings.Contains(panel[3], "Example advisory") ||
		!strings.Contains(panel[3], "Dependency paths") || !strings.Contains(panel[3], "client &gt; library") {
		t.Fatal("expected a full-width, linked detail panel in the same sortable group as its library row")
	}
}

func TestCompactAdvisoriesAndUpgradeTarget(t *testing.T) {
	f := fixture()
	library := &f.Projects[0].Libraries[0]
	score := 9.1
	library.Advisories[0] = model.Advisory{
		IDs: []string{"GHSA-example"}, Title: "Advisory title", Source: "pnpm", Severity: "critical",
		Affected: "<1.2.0", Patched: ">=1.2.0",
		Ordering:   &model.Ordering{Score: &score, Band: "critical", Source: "nvd_cvss_3.1"},
		Enrichment: &model.Enrichment{OSV: &model.OSVDetail{ID: "GHSA-example", Mechanism: &model.Mechanism{Text: "OSV description"}}},
	}
	library.Fix = model.Fix{Available: true, Package: "library", Target: "1.2.0", Change: "minor"}
	doc := htmlOutput(t, f)
	for _, expected := range []string{
		"Recommended upgrade</th>", `<span class="fix-target"><code>library 1.2.0</code></span>`,
		`<strong class="advisory-severity">critical</strong> <small class="sub">(pnpm)</small>`,
		"<strong>Affected</strong> <code>&lt;1.2.0</code></p>",
		`<details class="source-evidence"><summary>OSV evidence · GHSA-example</summary>`,
		"Ordering score 9.1 · nvd cvss 3.1</p>",
	} {
		if !strings.Contains(doc, expected) {
			t.Errorf("missing %q", expected)
		}
	}
	if strings.Contains(doc, "pnpm severity:") || strings.Contains(doc, "Upgrade to") {
		t.Fatal("the advisory or upgrade cell contains redundant labels")
	}
	library.Fix.Package, library.Fix.Target = "parent", "2.0.0"
	library.Fix.Unresolved = []string{"GHSA-other"}
	doc = htmlOutput(t, f)
	if !strings.Contains(doc, `Candidate <code>parent 2.0.0</code>`) ||
		!strings.Contains(doc, `<span class="fix-note">1 unresolved</span>`) {
		t.Fatal("partial upgrade does not show its parent target and unresolved count")
	}
}

func TestMaintenanceShowsRecentUpdates(t *testing.T) {
	f := fixture()
	f.Projects[0].Maintenance = &model.Maintenance{
		AsOf: "2026-11-29",
		Packages: []model.PackageHealth{{
			Name: "example", Version: "1.0.0", Scope: "prod", Metadata: "fetched",
			LastPublished: "2026-11-26T00:00:00Z", LastPublishedVersion: "3.0.0-beta.1",
			Latest: "2.0.0", UpdateSince: "2026-11-01T00:00:00Z", UpdateStatus: "requires_range_change",
		}},
	}
	doc := htmlOutput(t, f)
	if !strings.Contains(doc, `Available since <time datetime="2026-11-01T00:00:00Z" title="2026-11-01T00:00:00Z">2026-11-01</time>`) ||
		!strings.Contains(doc, `Last published <time datetime="2026-11-26T00:00:00Z" title="2026-11-26T00:00:00Z">2026-11-26</time> · <code>3.0.0-beta.1</code>`) ||
		strings.Contains(doc, `<strong class="maintenance-flag">Update overdue</strong>`) {
		t.Fatal("expected recent update evidence without the overdue indicator")
	}
}

func TestReportAbandoned(t *testing.T) {
	f := fixture()
	p := &f.Projects[0]
	p.Ecosystem = "php"
	p.Tool = model.Tool{Name: "composer", Version: "2.11.3"}
	p.Libraries = append(p.Libraries, model.Library{Name: "old/package", Version: "v1.2.3",
		Scope: "dev", Advisories: []model.Advisory{}, Abandoned: &model.Abandoned{Replacement: "new/package"}})
	p.Counts = model.Count(p.Libraries)
	model.RankFindings(&f)
	if p.Counts.Advisories() != 1 || p.Libraries[1].Rank != 0 {
		t.Fatalf("abandonment counted as an advisory: %+v", p.Libraries)
	}
	if totals := repositoryTotals(f); totals.RecordsDev != 0 || totals.RecordsWithoutFix != 1 {
		t.Fatalf("abandonment affected vulnerability totals: %+v", totals)
	}
	h := htmlOutput(t, f)
	var summary bytes.Buffer
	if err := WriteSummary(&summary, f); err != nil {
		t.Fatal(err)
	}
	for _, doc := range []string{html.UnescapeString(h), html.UnescapeString(summary.String())} {
		for _, expected := range []string{"Abandoned packages", "Publisher status", "old/package", "new/package"} {
			if !strings.Contains(doc, expected) {
				t.Errorf("report omitted %q", expected)
			}
		}
		if strings.Count(doc, "old/package") != 1 {
			t.Error("abandoned package shown outside its section")
		}
	}
}
