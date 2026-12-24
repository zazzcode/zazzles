package report

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"flag"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/digest"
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
	// Only the constant, bundled icon is allowed. Reject any additional resource.
	icon := regexp.MustCompile(`<link rel="icon" href="data:image/svg\+xml,[^"]+">`)
	if len(icon.FindAllString(doc, -1)) != 1 {
		t.Fatal("missing embedded favicon")
	}
	doc = icon.ReplaceAllString(doc, "")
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
					// 09: the other counting units and the abandoned list stay in the report only.
					if name == "HTML" && !strings.Contains(report, text) {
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
	prodStart := strings.Index(doc, "Production dependencies</h4>")
	devStart := strings.Index(doc, "Development and test dependencies</h4>")
	if prodStart < 0 || devStart <= prodStart {
		t.Fatal("expected production and development headings in that order")
	}
	if !strings.Contains(doc, `href="#dependencies-0-prod"`) || !strings.Contains(doc, `href="#dependencies-0-dev"`) {
		t.Fatal("expected a direct link to each dependency section")
	}
	prodTable := doc[prodStart:devStart]
	noFixStart := strings.Index(doc, "<h3>No fix available</h3>")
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
	if !strings.Contains(doc[strings.Index(doc, `data-section="units"`):], "2 distinct advisory IDs</strong> (advisory ID sets as the tools report them, by ordering band) · 0 critical · 1 high · 1 moderate") {
		t.Fatal("repository-wide severity counts should remain in the other counting units")
	}
	if !strings.Contains(prodTable, "Advisories by severity · 0 critical · 1 high · 0 moderate") ||
		!strings.Contains(devTable, "Advisories by severity · 0 critical · 0 high · 1 moderate") {
		t.Fatal("each section should count only its own advisories")
	}

	noFix := doc[noFixStart:strings.Index(doc, "<h3>Advisory detail</h3>")]
	noFixDev := strings.Index(noFix, `id="no-fix-dev"`)
	if noFixDev < 0 || !strings.Contains(noFix[:noFixDev], "<strong>high</strong> · client · <code>production-library</code>") ||
		strings.Contains(noFix[:noFixDev], "<code>development-library</code>") ||
		!strings.Contains(noFix[noFixDev:], "<strong>moderate</strong> · client · <code>development-library</code>") ||
		strings.Contains(noFix[noFixDev:], "<code>production-library</code>") {
		t.Fatal("expected separate production and development lists with severity in the no-fix section")
	}

	f.Scope = "prod"
	f.Projects[0].Libraries = []model.Library{prod}
	if strings.Contains(htmlOutput(t, f), "Development and test dependencies</h4>") {
		t.Fatal("production-only report showed a development section")
	}
	f.Scope = "dev"
	f.Projects[0].Libraries = []model.Library{dev}
	if strings.Contains(htmlOutput(t, f), "Production dependencies</h4>") {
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
	// 09: the advisory block holds the weakness line, the markers and at most five links; the
	// per-source evidence blocks are gone.
	for _, needed := range []string{
		`Weakness: <a href="https://cwe.mitre.org/data/definitions/22.html">CWE-22</a> · Affected functions: <code>Template.Execute</code>`,
		`<span class="flag">known exploited</span>`, "Explains the issue", "A mechanism without affected symbols"} {
		if !strings.Contains(html, needed) {
			t.Errorf("missing %q", needed)
		}
	}
	if strings.Count(html, "Affected functions:") != 1 || strings.Contains(html, "source-evidence") {
		t.Fatal("affected functions should appear only for the advisory with named evidence, and no source evidence block")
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
	if strings.Count(b.String(), `>NVD CVE-2025-29927</a>`) != 1 {
		t.Fatal("offline report did not show one NVD link for the known CVE")
	}
}

func TestExpandedDetailsSpanTable(t *testing.T) {
	f := fixture()
	f.Projects[0].Libraries[0].Paths = []model.Path{{Workspace: "client", Chain: []string{"client", "library"}}}
	doc := htmlOutput(t, f)
	panel := regexp.MustCompile(`(?s)<tbody>\s*<tr class="library-row"[^>]*>.*?aria-controls="([^"]+)".*?</tr>\s*<tr class="detail-row"><td colspan="6"><details class="library-details" id="([^"]+)">(.*?)</details></td></tr></tbody>`).FindStringSubmatch(doc)
	if len(panel) != 4 || panel[1] != panel[2] || !strings.Contains(panel[3], "Example advisory") ||
		!strings.Contains(panel[3], "Dependency paths") || !strings.Contains(panel[3], "client · client &gt; library") {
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
		"Lowest fix</th>", `<span class="fix-target"><code>library 1.2.0</code></span>`,
		`<strong class="advisory-severity">critical</strong> · Advisory title · CVSS 9.1 (nvd cvss 3.1)`,
		"affected <code>&lt;1.2.0</code>; patched <code>&gt;=1.2.0</code>", "OSV description",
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
	// 09: the abandoned list stays in the report; summary.md no longer carries it.
	for _, doc := range []string{html.UnescapeString(h)} {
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

var tagToken = regexp.MustCompile(`<(/?)([a-zA-Z0-9]+)([^>]*)>`)

// visibleRows counts, for every list and table outside a collapsed element, the rows it shows:
// the items of a ul or ol, and the rows of a table's bodies other than detail rows. A details
// element that is not open, a tbody of class more and an element with the hidden attribute are
// collapsed. It returns the largest count and the count of each list in document order.
func visibleRows(doc string) (largest int, counts []int) {
	type element struct {
		name      string
		collapsed bool
		list      int
	}
	var stack []element
	collapsed := func() bool { return len(stack) > 0 && stack[len(stack)-1].collapsed }
	void := map[string]bool{"input": true, "br": true, "meta": true, "img": true, "hr": true, "col": true}
	for _, m := range tagToken.FindAllStringSubmatch(doc, -1) {
		closing, name, attrs := m[1] == "/", strings.ToLower(m[2]), m[3]
		if void[name] {
			continue
		}
		if closing {
			for i := len(stack) - 1; i >= 0; i-- {
				if stack[i].name == name {
					stack = stack[:i]
					break
				}
			}
			continue
		}
		e := element{name: name, collapsed: collapsed(), list: -1}
		if name == "details" && !strings.Contains(attrs, " open") || name == "tbody" && strings.Contains(attrs, `class="more"`) ||
			strings.Contains(attrs, " hidden") || name == "tbody" && strings.Contains(attrs, ` more"`) {
			e.collapsed = true
		}
		if name == "ul" || name == "ol" || name == "table" || name == "dl" {
			e.list = len(counts)
			counts = append(counts, 0)
		}
		parent := -1
		for i := len(stack) - 1; i >= 0; i-- {
			if stack[i].list >= 0 {
				parent = stack[i].list
				break
			}
		}
		visible := !e.collapsed && parent >= 0
		if name == "li" && visible && len(stack) > 0 && (stack[len(stack)-1].name == "ul" || stack[len(stack)-1].name == "ol") ||
			name == "tr" && visible && len(stack) > 0 && stack[len(stack)-1].name == "tbody" && !strings.Contains(attrs, "detail") ||
			name == "dt" && visible && len(stack) > 0 && stack[len(stack)-1].name == "dl" {
			counts[parent]++
			largest = max(largest, counts[parent])
		}
		stack = append(stack, e)
	}
	return largest, counts
}

// TestReportListCap is 09 AC6: on a fixture that overfills every list and table, no list,
// table or definition list shows more than 30 rows outside a collapsed element; a 45-row list
// shows 30 and a remainder labelled 15.
func TestReportListCap(t *testing.T) {
	f := fixture()
	f.Projects = f.Projects[:1]
	p := &f.Projects[0]
	p.Libraries = nil
	p.Maintenance = &model.Maintenance{AsOf: "2026-11-29"}
	f.Platform = &model.Platform{AsOf: "2026-11-29", ImageOS: &model.ImageOSReport{}}
	var extra []model.Project
	for i := range 45 {
		p.Libraries = append(p.Libraries, model.Library{Name: fmt.Sprintf("capped-%02d", i), Version: "1.0.0", Scope: "prod",
			Advisories: []model.Advisory{{IDs: []string{fmt.Sprintf("example-%02d", i)}, Severity: "high", Title: "Capped advisory"}}},
			model.Library{Name: fmt.Sprintf("old/abandoned-%02d", i), Version: "1.0.0", Scope: "prod", Abandoned: &model.Abandoned{}})
		p.PythonInputs = append(p.PythonInputs, model.PythonInput{Source: fmt.Sprintf("req-%02d.txt", i), Scope: "prod", Status: "parsed"})
		p.Maintenance.Runtime = append(p.Maintenance.Runtime, model.RuntimeHealth{File: fmt.Sprintf("app-%02d/.nvmrc", i), Source: "https://example.org/schedule"})
		f.Limits = append(f.Limits, fmt.Sprintf("limit %02d", i))
		id := fmt.Sprintf("img-%02d", i)
		f.Platform.Images = append(f.Platform.Images, model.PlatformImage{ID: id, File: "Dockerfile", Line: i + 1})
		f.Platform.Services = append(f.Platform.Services, model.PlatformService{Product: "mongodb", Environment: fmt.Sprintf("env-%02d", i)})
		f.Platform.ImageOS.Declarations = append(f.Platform.ImageOS.Declarations, model.ImageOSDeclaration{ImageID: id, Status: "no-report", Reason: "report_not_supplied"})
		f.Platform.ImageOS.Issues = append(f.Platform.ImageOS.Issues, model.ImageOSIssue{ImageID: id, Status: "no-report", Reason: "report_not_supplied"})
		policy := &model.ReleaseAgePolicy{Declared: model.ReleaseAgeValue{Minutes: ageMinutes(60 + i), Source: ".npmrc"}, Effective: model.ReleaseAgeValue{State: "not_applied"}}
		extra = append(extra,
			model.Project{Dir: fmt.Sprintf("app-%02d", i), Name: "app", Ecosystem: "npm", Status: "audited", Tool: model.Tool{Name: "npm"}, Workspaces: []string{"."}, ReleaseAgePolicy: policy},
			model.Project{Dir: fmt.Sprintf("tool-%02d", i), Name: "tool", Ecosystem: "go", Status: "unsupported", Reason: "unsupported ecosystem: go"})
	}
	p.Counts = model.Count(p.Libraries)
	f.Projects = append(f.Projects, extra...)
	res := digest.Build(digest.Input{Findings: f, Projects: make([]digest.ProjectInput, len(f.Projects))})
	var page bytes.Buffer
	if err := WriteHTMLEvidence(&page, f, "", &Digest{Header: res.Header, Records: res.Records}, nil); err != nil {
		t.Fatal(err)
	}
	doc := page.String()
	if largest, counts := visibleRows(doc); largest > 30 {
		t.Fatalf("a list shows %d rows outside a collapsed element: %v", largest, counts)
	}
	for _, want := range []string{"<summary>15 more</summary>", ">15 more libraries</label>", "<summary>15 more limits</summary>",
		">15 more rows</label>", "<summary>15 more abandoned packages</summary>", "<summary>15 more image declarations</summary>",
		"<summary>15 more runtime declarations</summary>", "more conditions</summary>", ">61 more projects</label>"} {
		if !strings.Contains(doc, want) {
			t.Errorf("missing remainder %q", want)
		}
	}
	noFix := doc[strings.Index(doc, "<h3>No fix available</h3>"):]
	if shown := strings.Count(noFix[:strings.Index(noFix, "<details>")], "<li>"); shown != 30 {
		t.Errorf("the no-fix list shows %d rows, want 30", shown)
	}
}

// digestFixture is a one-project digest with one row per name and one residual entry, built
// from records directly, with the copy states given.
func digestFixture(names []string, residual string, copies []digest.CopyState) *Digest {
	h := digest.Header{GeneratedAt: "2026-12-08T12:00:00Z", AuditVersion: "dev", Evaluator: "9", Scope: "all",
		Projects: []digest.ProjectHeader{{Dir: ".", Ecosystem: "npm", Tool: "npm 12.2.0", Manifest: "package.json", State: 1,
			Candidates: "on", Affected: len(names), ByScope: map[string]int{"prod": len(names)},
			Table: map[string]map[string]int{"prod": {"high": len(names)}}}}}
	var records []digest.Record
	for i, name := range names {
		order, zero, open := i+1, 0, len(names)
		r := digest.Record{Schema: digest.Schema, Kind: digest.KindDependency, ID: "dep:package.json:" + name, Order: &order,
			Project: digest.ProjectRef{Dir: ".", Ecosystem: "npm", Manifest: "package.json"}, Name: name, Declared: "^1.0.0", Installed: "1.0.0",
			Scope: "prod", Affected: digest.Counts{Copies: 1, ByBand: map[string]int{"high": 1}},
			Action: &digest.Action{Class: "none", CommandReason: "no_command_for_class"}, StandaloneClears: &zero,
			Clears: &digest.Cleared{ByBand: map[string]int{}}, OpenAfter: &open,
			Leaves:     &digest.Left{Copies: 1, ByBand: map[string]int{"high": 1}, ByReason: map[string]int{"no_clearing_release": 1}},
			Advisories: &digest.AdvisoryRefs{IDs: []string{"GHSA-fixture"}}}
		if i == 0 {
			r.Residual = []digest.ResidualCause{{ID: r.ID + "#no_clearing_release", Reason: "no_clearing_release", Copies: 1, Scope: "prod",
				WorstBand: "high", Packages: []digest.PackageCount{{Name: residual, Version: "1.0.0", Copies: 1}},
				Route: digest.Route{Class: "none", Package: residual}, Refs: []string{"c-0000000001"}}}
		}
		records = append(records, r)
	}
	return &Digest{Header: h, Records: records, Copies: copies}
}

// TestReportAndSummaryUntrustedText is 09 AC9.
func TestReportAndSummaryUntrustedText(t *testing.T) {
	for _, tc := range []struct{ name, value string }{
		{"html", "<b>bold</b><script>alert(1)</script>"},
		{"markdown", "**bold** [link](https://example.org) | cell"},
		{"backtick", "pkg`rm -rf`"},
		{"newline", "line one\nline two\r\n# heading"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := fixture()
			l := &f.Projects[0].Libraries[0]
			l.Name, l.Advisories[0].Title = tc.value, tc.value
			d := digestFixture([]string{tc.value}, tc.value, nil)
			d.Records[0].CodeChange = &digest.CodeChange{Hint: "unknown", Reasons: []string{"no_target"},
				Pointers: []digest.Pointer{{Kind: "repository", URL: "javascript:alert(1)//" + tc.value}}}
			var page, summary bytes.Buffer
			if err := WriteHTMLEvidence(&page, f, "", d, nil); err != nil {
				t.Fatal(err)
			}
			if err := WriteSummaryEvidence(&summary, f, d, nil); err != nil {
				t.Fatal(err)
			}
			doc := page.String()
			for _, raw := range []string{"<b>bold", "<script>alert", "href=\"javascript:", "line one\nline two"} {
				if strings.Contains(doc, raw) {
					t.Errorf("report.html holds unescaped %q", raw)
				}
			}
			md := summary.String()
			if !strings.Contains(md, "`"+strings.ReplaceAll(digest.CodeText(tc.value), "|", "\\|")+"`") || !strings.Contains(doc, html.EscapeString(model.CleanText(tc.value))) {
				t.Fatalf("the value was not rendered at all:\n%s", md)
			}
			if strings.Contains(md, "&#") || strings.Contains(md, "line one\nline two") {
				t.Fatal("summary.md holds an entity or a raw line break from metadata")
			}
			outside := regexp.MustCompile("`[^`\n]*`").ReplaceAllString(md, "")
			for _, word := range []string{"bold", "alert", "rm -rf", "line one", "[link]"} {
				if strings.Contains(tc.value, word) && strings.Contains(outside, word) {
					t.Errorf("summary.md writes %q outside a code span", word)
				}
			}
		})
	}
}

// TestSummaryCollapse checks the summary's own collapse: development rows collapse by the
// digest's overflow rules 1 and 2, then development rows with commands, and the closing line
// states the omitted count; production rows stay.
func TestSummaryCollapse(t *testing.T) {
	var names []string
	for i := range 400 {
		names = append(names, fmt.Sprintf("zz-wide-dependency-with-a-long-name-%03d", i))
	}
	d := digestFixture(names, "zz-left", nil)
	for i := range d.Records {
		if i%2 == 1 {
			d.Records[i].Scope = "dev"
			d.Records[i].Action = &digest.Action{Class: "bump", Target: "2.0.0", Commands: []string{"npm install " + d.Records[i].Name + "@2.0.0"}}
		}
	}
	var summary bytes.Buffer
	if err := WriteSummaryEvidence(&summary, model.Findings{Target: "wide", GeneratedAt: "2026-12-08T12:00:00Z"}, d, nil); err != nil {
		t.Fatal(err)
	}
	md := summary.String()
	if len(md) > SummaryLimit {
		t.Fatalf("summary.md is %d bytes", len(md))
	}
	if !strings.Contains(md, "Omitted to fit 60,000 bytes: 200 development rows") {
		t.Fatalf("closing line does not state the omitted rows:\n%s", md[len(md)-400:])
	}
	for i, name := range names {
		if i%2 == 0 && !strings.Contains(md, "`"+name+"`") {
			t.Fatalf("production row %s collapsed", name)
		}
	}
}

// advisoryDoc renders findings and a digest and returns the advisory block of id.
func advisoryDoc(t *testing.T, f model.Findings, d *Digest, id string) string {
	t.Helper()
	var page bytes.Buffer
	if err := WriteHTMLEvidence(&page, f, "", d, nil); err != nil {
		t.Fatal(err)
	}
	doc := page.String()
	start := strings.Index(doc, `data-advisory="`+id+`"`)
	if start < 0 {
		t.Fatalf("no block for %s", id)
	}
	return doc[start : start+strings.Index(doc[start:], "</article>")]
}

// minimistFindings holds one advisory on minimist 0.0.8 and 1.2.0 with ranges from the
// advisory database, an NVD fixed release, 38 references and two NVD records.
func minimistFindings(nvdFixed string) model.Findings {
	score := 9.8
	refs := []model.Reference{}
	for i := range 34 {
		refs = append(refs, model.Reference{URL: fmt.Sprintf("https://example.org/discussion/%d", i), Type: "WEB"})
	}
	refs = append(refs[:20], append([]model.Reference{{URL: "https://github.com/minimistjs/minimist/commit/38a4d1caead72ef99e824bb420a2528eec03d9ab", Type: "WEB"}}, refs[20:]...)...)
	refs = append(refs, model.Reference{URL: "https://github.com/minimistjs/minimist/pull/11", Type: "WEB"},
		model.Reference{URL: "https://github.com/minimistjs/minimist/releases/tag/v1.2.6", Type: "WEB"},
		model.Reference{URL: "https://vendor.example/bulletin/2022-1", Type: "WEB"})
	osv := &model.OSVDetail{ID: "GHSA-xvch-5gv4-984h", CWE: []string{"CWE-1321"}, References: refs,
		Mechanism: &model.Mechanism{Text: "### Impact Minimist is a parser. Prototype pollution lets an attacker add properties to Object.prototype through a crafted argument. ### Patches Upgrade."},
		CVSS:      []model.CVSSScore{{Version: "3.1", Vector: "CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H", Source: "osv"}},
		Affected: []model.OSVAffected{{Ecosystem: "npm", Package: "minimist", Ranges: []model.OSVRange{{Type: "SEMVER",
			Events: []model.OSVRangeEvent{{Introduced: "0"}, {Fixed: "0.2.4"}, {Introduced: "1.0.0"}, {Fixed: "1.2.6"}}}}}}}
	nvd := []model.NVDDetail{
		{CVE: "CVE-2021-44906", References: []model.Reference{{URL: "https://vendor.example/bulletin/2022-2", Tags: []string{"Patch", "Vendor Advisory"}}},
			CVSS: []model.CVSSScore{{Version: "3.1", Vector: "CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H", Source: "nvd"}}},
		{CVE: "CVE-2020-7598"},
	}
	if nvdFixed != "" {
		nvd[0].FixedRelease = &model.FixedRelease{Version: nvdFixed, SourceField: "configurations"}
	}
	advisory := model.Advisory{IDs: []string{"GHSA-xvch-5gv4-984h", "CVE-2021-44906"}, Title: "Prototype Pollution in minimist", Severity: "critical", Source: "npm",
		Ordering: &model.Ordering{Score: &score, Source: "nvd_cvss_3.1", Band: "critical"},
		Enrichment: &model.Enrichment{Aliases: []string{"CVE-2021-44906", "CVE-2020-7598"}, OSV: osv, NVD: nvd,
			Status: model.SourceStatus{OSV: "fetched", NVD: "fetched", KEV: "fetched", EPSS: "skipped"}}}
	f := fixture()
	f.Projects = f.Projects[:1]
	f.Projects[0].Libraries = []model.Library{
		{Name: "minimist", Version: "0.0.8", Scope: "prod", Advisories: []model.Advisory{advisory}},
		{Name: "minimist", Version: "1.2.0", Scope: "dev", Advisories: []model.Advisory{advisory}},
	}
	f.Projects[0].Counts = model.Count(f.Projects[0].Libraries)
	return f
}

func minimistCopies() []digest.CopyState {
	copy := func(id, version, location, clearedBy, target, reason string) digest.CopyState {
		return digest.CopyState{Dir: ".", Ecosystem: "npm", ID: id, Name: "minimist", Version: version, Location: location, Scope: "prod", Band: "critical",
			Advisories: []string{"GHSA-xvch-5gv4-984h"}, ClearedBy: clearedBy, Target: target, Reason: reason}
	}
	return []digest.CopyState{
		copy("c-1", "0.0.8", "node_modules/mkdirp/node_modules/minimist", "set:.:refresh", "0.2.4", ""),
		copy("c-2", "1.2.0", "node_modules/minimist", "set:.:refresh", "1.2.8", ""),
		copy("c-3", "1.2.0", "node_modules/optimist/node_modules/minimist", "", "", "range_excludes"),
		copy("c-4", "1.2.0", "node_modules/rc/node_modules/minimist", "dep:package.json:rc", "", ""),
	}
}

// TestReportAdvisoryContent is 09 AC13.
func TestReportAdvisoryContent(t *testing.T) {
	t.Run("description", func(t *testing.T) {
		long := strings.Repeat("The parser keeps reading nested input without a bound. ", 6)
		for _, tc := range []struct{ name, title, database, nvd, want string }{
			{"leading label dropped, stop at next heading", "T", "### Impact When a crafted path is passed, the server reads files outside the root. ### Patches Fixed in 1.2.3.", "",
				"When a crafted path is passed, the server reads files outside the root."},
			{"title heading starts at the listed label", "T", "# Path traversal in foo ### Impact The flaw lets attackers read files. ### Patches x", "",
				"The flaw lets attackers read files."},
			{"bold field line starts at the listed label", "T", "**Package**: foo **Affected:** <1.0 ### Details The parser fails on deep input.", "",
				"The parser fails on deep input."},
			{"no split after e.g. or a list number; a version ends a sentence", "T", "Inputs, e.g. Foo values, crash the parser. Step 1. Send it. Fixed in 1.2.3. Users should upgrade.", "",
				"Inputs, e.g. Foo values, crash the parser. Step 1. Send it. Fixed in 1.2.3. Users should upgrade."},
			{"bound at a sentence boundary", "T", long + long, "", ""},
			{"final colon sentence dropped", "T", "The library fails to validate input. Affected functions include:", "", "The library fails to validate input."},
			{"repeat of the title not shown", "Prototype pollution in foo", "Prototype pollution in foo.", "", ""},
			{"marks, code, fences, tags and template questions removed", "T",
				"What kind of vulnerability is it? Who is impacted? Uses `eval` on **untrusted** [input](https://x.example) <b>data</b>. ```js code``` tail", "",
				"Uses eval on untrusted input data."},
			{"NVD only without advisory database text", "T", "", "A crafted header bypasses the middleware.", "A crafted header bypasses the middleware."},
			{"advisory database text wins over NVD", "T", "Database text names a flaw.", "NVD text.", "Database text names a flaw."},
			{"product introduction skipped from the advisory database", "T", "Next.js is a React framework. A crafted header bypasses middleware.", "", "A crafted header bypasses middleware."},
			{"product introduction skipped from NVD", "T", "", "Foo Bar provides parsing. Crafted input crashes it.", "Crafted input crashes it."},
			{"a first sentence with a flaw word is kept", "T", "Foo is vulnerable to ReDoS. More text follows.", "", "Foo is vulnerable to ReDoS. More text follows."},
		} {
			got := describe(tc.title, tc.database, tc.nvd)
			if tc.name == "bound at a sentence boundary" {
				if n := len([]rune(got)); n > 400 || !strings.HasSuffix(got, "bound.") || n < 300 {
					t.Errorf("%s: %d characters: %q", tc.name, n, got)
				}
				continue
			}
			if got != tc.want {
				t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
			}
		}
		single := strings.Repeat("word ", 120)
		if got := describe("T", single, ""); len([]rune(got)) > 400 || !strings.HasSuffix(got, "word…") {
			t.Errorf("a long single sentence was not cut at a word with an ellipsis: %q", got)
		}
		e := &model.Enrichment{NVD: []model.NVDDetail{{CVE: "CVE-2020-0002", Mechanism: &model.Mechanism{Text: "second"}}, {CVE: "CVE-2020-0001", Mechanism: &model.Mechanism{Text: "first"}}}}
		if got := nvdText(e, []string{"CVE-2020-0001", "CVE-2020-0002"}); got != "first" {
			t.Errorf("NVD text from %q, want the first CVE in alias order", got)
		}
		if got, want := strings.Join(flawWords, "|"), strings.Join(specFlawWords(t), "|"); got != want {
			t.Errorf("the flaw word list differs from the specification:\n%s\n%s", got, want)
		}
	})

	t.Run("links", func(t *testing.T) {
		f := minimistFindings("1.2.6")
		a := f.Projects[0].Libraries[0].Advisories[0]
		links := advisoryLinks(a, advisoryCVEs(a))
		var labels []string
		for _, l := range links {
			labels = append(labels, l.Label)
		}
		if strings.Join(labels, ",") != "Advisory database record,NVD CVE-2021-44906,NVD CVE-2020-7598,Commit,Pull request" {
			t.Errorf("links %v", labels)
		}
		// Without CVEs the release link and the bulletin tagged Patch follow the commit and the
		// pull request.
		a.IDs, a.Enrichment.Aliases = []string{"GHSA-xvch-5gv4-984h"}, nil
		labels = nil
		for _, l := range advisoryLinks(a, nil) {
			labels = append(labels, l.Label+" "+l.URL)
		}
		want := []string{"Advisory database record https://github.com/advisories/GHSA-xvch-5gv4-984h",
			"Commit https://github.com/minimistjs/minimist/commit/38a4d1caead72ef99e824bb420a2528eec03d9ab",
			"Pull request https://github.com/minimistjs/minimist/pull/11", "Release https://github.com/minimistjs/minimist/releases/tag/v1.2.6",
			"Fix reference https://vendor.example/bulletin/2022-2"}
		if strings.Join(labels, "\n") != strings.Join(want, "\n") {
			t.Errorf("links:\n%s", strings.Join(labels, "\n"))
		}
	})

	t.Run("block", func(t *testing.T) {
		f := minimistFindings("1.2.7")
		copies := append(minimistCopies(), digest.CopyState{Dir: ".", Ecosystem: "npm", ID: "c-5", Name: "minimist", Version: "1.2.0",
			Location: "node_modules/yargs/node_modules/minimist", Scope: "dev", Band: "critical", Advisories: []string{"GHSA-xvch-5gv4-984h"},
			ClearedBy: "set:.:refresh", Target: "1.2.5"})
		d := digestFixture([]string{"mkdirp"}, "minimist", copies)
		d.Records[0].Action.Target = "1.0.4"
		block := advisoryDoc(t, f, d, "GHSA-xvch-5gv4-984h")
		order := []string{"<h4>GHSA-xvch-5gv4-984h</h4>", "Aliases: CVE-2021-44906, CVE-2020-7598", "<strong class=\"advisory-severity\">critical</strong> · Prototype Pollution in minimist · CVSS 9.8 (nvd cvss 3.1)",
			`class="advisory-description">Prototype pollution lets an attacker add properties to Object.prototype through a crafted argument.</p>`,
			`Weakness: <a href="https://cwe.mitre.org/data/definitions/1321.html">CWE-1321</a>`,
			"Advisory database: affected <code>&lt;0.2.4</code>, <code>&gt;=1.0.0 &lt;1.2.6</code>; first fixed <code>0.2.4</code>, <code>1.2.6</code>",
			"NVD <code>CVE-2021-44906</code>: fixed release <code>1.2.7</code>",
			`<p class="warning">Sources disagree: NVD fixes in <code>1.2.7</code>`,
			`<p class="warning"><code>minimist 1.2.0</code> at <code>node_modules/yargs/node_modules/minimist</code>: plan installs <code>1.2.5</code>, inside the affected range <code>&gt;=1.0.0 &lt;1.2.6</code></p>`,
			"<code>minimist 0.0.8</code> at <code>node_modules/mkdirp/node_modules/minimist</code>: plan installs <code>0.2.4</code>, outside every affected range; at or above the fixed version <code>0.2.4</code>",
			"<code>minimist 1.2.0</code> at <code>node_modules/minimist</code>: plan installs <code>1.2.8</code>, outside every affected range; at or above the fixed version <code>1.2.6</code>",
			"<code>minimist 1.2.0</code> at <code>node_modules/optimist/node_modules/minimist</code>: left open (<code>range_excludes</code>)",
			"<code>minimist 1.2.0</code> at <code>node_modules/rc/node_modules/minimist</code>: cleared by <code>dep:package.json:rc</code>; version not predicted",
			"Affects: <a href=\"#lib-0-minimist_400.0.8_40prod\"><code>minimist 0.0.8</code></a>, <a href=\"#lib-0-minimist_401.2.0_40dev\"><code>minimist 1.2.0</code></a>",
			"Sources: OSV fetched · NVD fetched · KEV fetched · EPSS skipped",
			"<code>audit query advisories --id GHSA-xvch-5gv4-984h</code>"}
		last := -1
		for _, want := range order {
			i := strings.Index(block, want)
			if i <= last {
				t.Fatalf("missing or out of order %q in\n%s", want, block)
			}
			last = i
		}
		for _, banned := range []string{"<code>1.0.4</code>", "source-evidence", "CVSS:3.1/"} {
			if strings.Contains(block, banned) {
				t.Errorf("block holds %q", banned)
			}
		}
		linkLine := block[strings.Index(block, `class="advisory-links"`):]
		if n := strings.Count(linkLine[:strings.Index(linkLine, "</p>")], `<a href="http`); n != 5 {
			t.Errorf("block holds %d links, want 5", n)
		}
		for _, warning := range regexp.MustCompile(`(?s)<p class="warning">.*?</p>`).FindAllStringIndex(block, -1) {
			if open := strings.LastIndex(block[:warning[0]], "<details"); open >= 0 && !strings.Contains(block[open:warning[0]], "</details>") {
				t.Error("a warning is inside a collapsed element")
			}
		}
	})

	t.Run("placement disagrees with the records", func(t *testing.T) {
		f := minimistFindings("1.2.6")
		d := digestFixture([]string{"mkdirp"}, "minimist", minimistCopies())
		d.Mismatch = true
		d.Records[0].Advisories.IDs = []string{"GHSA-xvch-5gv4-984h"}
		d.Records[0].Leaves.Refs = []string{"c-0000000001"}
		block := advisoryDoc(t, f, d, "GHSA-xvch-5gv4-984h")
		if strings.Contains(block, "plan installs") || !strings.Contains(block, "<code>dep:package.json:mkdirp</code>: clears none; leaves <code>c-0000000001</code>") ||
			!strings.Contains(block, "<code>audit query dep dep:package.json:mkdirp</code>") {
			t.Fatalf("confirmation lines were not replaced by the record's list:\n%s", block)
		}
	})

	t.Run("weakness names affected functions", func(t *testing.T) {
		f := minimistFindings("")
		a := &f.Projects[0].Libraries[0].Advisories[0]
		a.Enrichment.OSV.AffectedSymbols = []model.AffectedSymbol{{Name: "setKey", SourceField: "affected[].ecosystem_specific"}}
		f.Projects[0].Libraries[1].Advisories[0] = *a
		block := advisoryDoc(t, f, nil, "GHSA-xvch-5gv4-984h")
		if !strings.Contains(block, "· Affected functions: <code>setKey</code>") {
			t.Fatalf("affected functions missing:\n%s", block)
		}
	})
}

// specFlawWords reads the closed flaw word list from the specification's text block, a quoted
// phrase counting as one entry.
func specFlawWords(t *testing.T) []string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", ".zazz", "specifications", "audit", "13-agent-ready-output", "09-decision-first-report.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, block, _ := strings.Cut(string(data), "substring (`dos` only as a whole word")
	_, block, _ = strings.Cut(block, "```text\n")
	block, _, _ = strings.Cut(block, "```")
	words := regexp.MustCompile(`"[^"]+"|\S+`).FindAllString(block, -1)
	for i, w := range words {
		words[i] = strings.Trim(w, `"`)
	}
	return words
}

// TestShownAdvisoryRecord: an advisory whose link names another of its IDs is shown under that
// ID. Its anchor, which results are matched by, stays the primary ID.
func TestShownAdvisoryRecord(t *testing.T) {
	a := model.Advisory{IDs: []string{"CVE-2026-0001", "GHSA-2222-2222-2222", "GHSA-9999-9999-9999"}, Title: "Wide", Severity: "high"}
	for url, want := range map[string]string{"": "GHSA-2222-2222-2222", model.GitHubAdvisoryURL + "GHSA-9999-9999-9999": "GHSA-9999-9999-9999",
		model.GitHubAdvisoryURL + "GHSA-8888-8888-8888": "GHSA-2222-2222-2222"} {
		a.URL = url
		b := newAdvisoryBlock(a.ID(), []occurrence{{advisory: a}}, nil)
		if b.ID != "GHSA-2222-2222-2222" || b.Anchor != advisoryAnchor(b.ID) || b.Shown != want || slices.Contains(b.Aliases, want) || len(b.Aliases) != 2 {
			t.Errorf("link %q: %+v, want %s", url, b, want)
		}
		if got := advisoryRecordURL(a); got != model.GitHubAdvisoryURL+want {
			t.Errorf("link %q: record page %s", url, got)
		}
	}
}
