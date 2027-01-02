package cli

import (
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	depdigest "github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/report"
	"github.com/zazzcode/zazzles/audit/internal/testgraph"
)

// firstScreen holds the byte offsets of the first screen's sections in report.html, and where it ends.
type firstScreen struct {
	verdict, conditions, end, detail int
	projects                         int
}

var (
	tagPattern  = regexp.MustCompile(`(?s)<[^>]+>`)
	scriptBlock = regexp.MustCompile(`(?s)<script>.*?</script>`)
	instanceRow = regexp.MustCompile(`(?s)<details data-record="instance" id="instance-([^"]+)">.*?<h4>Installed location.*?</h4><pre>(.*?)</pre>`)
	usesList    = regexp.MustCompile(`(?s)<section class="scope" id="uses">.*?</section>`)
)

// screenOffsets finds the first screen's sections, and the first list of findings below them.
func screenOffsets(t *testing.T, doc string) firstScreen {
	t.Helper()
	s := firstScreen{verdict: strings.Index(doc, `data-section="verdict"`), conditions: strings.Index(doc, `data-section="run-conditions"`), detail: len(doc)}
	if s.verdict < 0 || s.conditions < 0 {
		t.Fatalf("report has no verdict or no run conditions: %+v", s)
	}
	for _, marker := range []string{`id="ledger"`, `<h2 id="findings">`, `data-section="advisories"`, `class="dependency-table"`, `class="advisory"`} {
		if i := strings.Index(doc, marker); i >= 0 && i < s.detail {
			s.detail = i
		}
	}
	for _, next := range []string{`<details class="ledger`, "\n<style>"} {
		if i := strings.Index(doc[s.conditions:], next); i >= 0 && (s.end == 0 || s.conditions+i < s.end) {
			s.end = s.conditions + i
		}
	}
	if s.end == 0 {
		t.Fatal("nothing follows the run conditions")
	}
	s.projects = strings.Count(doc[s.conditions:s.end], `<dt>Project `)
	return s
}

// budgetFor is the first-screen budget for the projects the report shows.
func (s firstScreen) budgetFor() int { return report.FirstScreenBudget(s.projects) }

var inlineTag = regexp.MustCompile(`</?(?:code|strong|a|span|small)\b[^>]*>`)

func text(fragment string) string {
	fragment = inlineTag.ReplaceAllString(fragment, "")
	return strings.Join(strings.Fields(html.UnescapeString(tagPattern.ReplaceAllString(fragment, " "))), " ")
}

// reportDoc is the report of a bundle.
func reportDoc(t *testing.T, out string) string {
	t.Helper()
	return string(get(t, filepath.Join(out, "report.html")))
}

func storedDependencyRecords(t *testing.T, out string) []depdigest.Record {
	t.Helper()
	records, err := depdigest.Decode(get(t, filepath.Join(out, dependenciesName)))
	if err != nil {
		t.Fatal(err)
	}
	return records
}

// placementCopies is the in-memory placement build without trials, as report runs it.
func placementCopies(t *testing.T, out string) []depdigest.CopyState {
	t.Helper()
	b, err := readBundle(filepath.Join(out, "raw"))
	if err != nil {
		t.Fatal(err)
	}
	f := findings(t, out)
	return depdigest.Build(b.digestInputWithoutTrials(f, reportCompanion(out, f))).Copies
}

// TestReportFirstScreenOrderAndBudget is 09 AC1.
func TestReportFirstScreenOrderAndBudget(t *testing.T) {
	skipUnderRace(t)
	for _, tc := range []struct {
		name string
		out  string
	}{
		{"two-controller", queryTwoControllers(t)},
		{"large graph", largeGraphBundle(t)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := reportDoc(t, tc.out)
			s := screenOffsets(t, doc)
			if s.conditions < s.verdict || s.end > s.detail {
				t.Fatalf("first screen out of order: %+v", s)
			}
			if s.end > s.budgetFor() {
				t.Fatalf("the run conditions end at byte %d, over the budget %d for %d projects", s.end, s.budgetFor(), s.projects)
			}
			t.Logf("%s: the run conditions end at byte %d of %d (budget %d for %d projects)", tc.name, s.end, len(doc), s.budgetFor(), s.projects)
		})
	}
}

// TestFirstScreenBudgetRejectsDetail is 09 AC1's other half: a first screen that carries detail that
// belongs below it is over the budget, here the IDs of the advisories of a large graph.
func TestFirstScreenBudgetRejectsDetail(t *testing.T) {
	skipUnderRace(t)
	doc := reportDoc(t, largeGraphBundle(t))
	if s := screenOffsets(t, doc); s.end > s.budgetFor() {
		t.Fatalf("the large graph is over the budget: %d of %d", s.end, s.budgetFor())
	}
	grown := strings.Replace(doc, `<dl class="conditions">`, "<p>"+strings.Repeat("GHSA-xxxx-xxxx-xxxx ", 220)+`</p><dl class="conditions">`, 1)
	if s := screenOffsets(t, grown); s.end <= s.budgetFor() {
		t.Fatalf("a first screen with 220 advisory IDs stays within the budget: %d of %d", s.end, s.budgetFor())
	}
}

// TestReportUsesMatchRecords is 09 AC2: the list of direct dependencies has the facts of the stored records, and the
// verdict one unit.
func TestReportUsesMatchRecords(t *testing.T) {
	parallel(t)
	out := queryTwoControllers(t)
	doc := reportDoc(t, out)
	s := screenOffsets(t, doc)
	list := text(usesList.FindString(doc))
	rows := 0
	for _, r := range storedDependencyRecords(t, out) {
		if r.Order == nil || r.Kind != depdigest.KindDependency {
			continue
		}
		rows++
		want := r.Name
		if r.Installed != "" {
			want += " " + r.Installed
		}
		if r.Name == "" || !strings.Contains(list, want) || !strings.Contains(list, r.Declared) {
			t.Errorf("the list lacks %q declared as %q: %s", want, r.Declared, list)
		}
	}
	if rows == 0 {
		t.Fatal("the fixture has no direct dependency that brings in an affected package")
	}
	verdict := text(doc[s.verdict:s.conditions])
	// The line on the publishers' own advisories names its unit; the rest counts affected copies.
	before, publishers, found := strings.Cut(verdict, "Publishers' own advisories: ")
	_, after, _ := strings.Cut(publishers, "Scope ")
	if !found {
		t.Errorf("verdict does not say whether the publishers were asked: %s", verdict)
	}
	for _, unit := range []string{"advisory", "advisories", "occurrence", "package version", "affected package"} {
		if strings.Contains(strings.ToLower(before+after), unit) {
			t.Errorf("verdict uses another unit %q: %s", unit, verdict)
		}
	}
	if !strings.Contains(verdict, "affected copies") {
		t.Fatalf("verdict lacks the affected-copy total: %s", verdict)
	}
}

// TestReportFirstScreenWithoutScript is 09 AC3.
func TestReportFirstScreenWithoutScript(t *testing.T) {
	parallel(t)
	out := queryTwoControllers(t)
	doc := reportDoc(t, out)
	if !regexp.MustCompile(`<noscript><style>[^<]*tbody\.more\{display:table-row-group!important\}`).MatchString(doc) {
		t.Fatal("no noscript style rule shows the further rows")
	}
	s := screenOffsets(t, doc)
	stripped := scriptBlock.ReplaceAllString(doc, "")
	t2 := screenOffsets(t, stripped)
	if text(doc[:s.end]) != text(stripped[:t2.end]) {
		t.Fatal("the first screen's text changes when the script is removed")
	}
	script := scriptBlock.FindString(doc)
	for _, r := range storedDependencyRecords(t, out) {
		if strings.Contains(script, r.ID) || r.Name != "" && strings.Contains(script, r.Name) {
			t.Fatalf("the script holds first-screen text %q", r.ID)
		}
	}
}

// TestReportRendersOnce is 09 AC4.
func TestReportRendersOnce(t *testing.T) {
	parallel(t)
	out := copyBundle(t, queryTwoControllers(t))
	// The shared advisory also affects zq-common, so it affects two libraries.
	retouchFindings(t, out, func(f *model.Findings) {
		var shared model.Advisory
		for _, l := range f.Projects[0].Libraries {
			if l.Name == "zq-shared" {
				shared = l.Advisories[0]
			}
		}
		for i := range f.Projects[0].Libraries {
			if l := &f.Projects[0].Libraries[i]; l.Name == "zq-common" {
				l.Advisories = append(l.Advisories, shared)
			}
		}
		f.Projects[0].Counts = model.Count(f.Projects[0].Libraries)
		totals := model.ComputeTotals(*f)
		f.Totals = &totals
	})
	expect(t, 0, testEnv(), "report", "--out", out)
	doc := reportDoc(t, out)
	for _, id := range []string{"GHSA-zq00-0000-0001", "GHSA-zq00-0000-0002", "GHSA-zq00-0000-0003", "GHSA-zq00-0000-0004"} {
		if n := strings.Count(doc, `data-advisory="`+id+`"`); n != 1 {
			t.Errorf("%s detail block appears %d times", id, n)
		}
	}
	block := doc[strings.Index(doc, `data-advisory="GHSA-zq00-0000-0001"`):]
	block = block[:strings.Index(block, "</article>")]
	if !strings.Contains(block, "<code>zq-shared 1.0.0</code>") || !strings.Contains(block, "<code>zq-common 1.0.0</code>") {
		t.Fatalf("the shared advisory does not list both libraries: %s", block)
	}
	ids := map[string]bool{}
	for _, m := range regexp.MustCompile(` id="([^"]+)"`).FindAllStringSubmatch(doc, -1) {
		ids[m[1]] = true
	}
	for _, m := range regexp.MustCompile(`href="#([^"]*)"`).FindAllStringSubmatch(doc, -1) {
		if !ids[m[1]] {
			t.Errorf("link to missing anchor #%s", m[1])
		}
	}
	// Every affected copy of the placement is an instance, once, with its location.
	seen := map[string]string{}
	for _, m := range instanceRow.FindAllStringSubmatch(doc, -1) {
		if _, twice := seen[m[1]]; twice {
			t.Errorf("copy %s is listed twice", m[1])
		}
		seen[m[1]] = html.UnescapeString(m[2])
	}
	copies := placementCopies(t, out)
	if len(copies) == 0 || len(seen) != len(copies) {
		t.Errorf("%d instances for %d affected copies", len(seen), len(copies))
	}
	for _, c := range copies {
		if seen[c.ID] != c.Location {
			t.Errorf("copy %s is at %q, want %q", c.ID, seen[c.ID], c.Location)
		}
	}

	// The stored records disagree with the in-memory placement: the page lists no copies and says why.
	altered := copyBundle(t, out)
	records := storedDependencyRecords(t, altered)
	for i := range records {
		if records[i].Order != nil && records[i].Clears != nil && records[i].Clears.Copies > 0 {
			records[i].Clears.Copies++
			break
		}
	}
	data, err := depdigest.Encode(records)
	if err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(altered, dependenciesName), data)
	m := runManifest(t, altered)
	m.Dependencies.SHA256 = digest(data)
	if err := writeRunManifest(altered, m); err != nil {
		t.Fatal(err)
	}
	expect(t, 0, testEnv(), "report", "--out", altered)
	expectNoCopies(t, reportDoc(t, altered))
}

// expectNoCopies requires that a report whose stored records disagree with the placement lists no copies, and says so.
func expectNoCopies(t *testing.T, doc string) {
	t.Helper()
	if instanceRow.MatchString(doc) {
		t.Error("copies are listed although the placement disagrees with the stored records")
	}
	if !strings.Contains(doc, "Saved evidence unavailable or inconsistent. Installed copies are not listed.") {
		t.Error("the report does not say why it lists no copies")
	}
}

// TestReleaseAgeInsideRunConditions is 09 AC5: the release-age block sits in the run-conditions
// section of both files, which follows the verdict.
func TestReleaseAgeInsideRunConditions(t *testing.T) {
	parallel(t)
	out := queryTwoControllers(t)
	doc := reportDoc(t, out)
	s := screenOffsets(t, doc)
	if s.conditions < s.verdict {
		t.Fatal("the run-conditions section does not follow the verdict")
	}
	conditions := doc[s.conditions:s.end]
	if strings.Count(doc, "Release age: ") != strings.Count(conditions, "Release age: ") || !strings.Contains(conditions, "Release age: declared ") {
		t.Fatalf("release-age block outside the run-conditions section:\n%s", conditions)
	}
	summary := string(get(t, filepath.Join(out, "summary.md")))
	_, md, ok := strings.Cut(summary, "\n## Run conditions\n")
	md, _, _ = strings.Cut(md, "\n## ")
	if !ok || !strings.Contains(md, "Release age: declared ") || strings.Count(summary, "Release age: ") != strings.Count(md, "Release age: ") {
		t.Fatalf("summary release-age lines are not under the run-conditions heading:\n%s", summary)
	}
}

// markdownSections splits a Markdown file at its level-two headings; a section also ends at
// the order line, which summary.md writes after the run conditions and the threshold.
func markdownSections(doc string) map[string]string {
	out := map[string]string{}
	parts := strings.Split(doc, "\n## ")
	for _, part := range parts[1:] {
		heading, _, _ := strings.Cut(part, "\n")
		part, _, _ = strings.Cut(part, "\nOrder: canonical (")
		out[heading] = strings.TrimRight("## "+part, "\n")
	}
	return out
}

// TestSummaryContentAndSharedSections is 09 AC7.
func TestSummaryContentAndSharedSections(t *testing.T) {
	parallel(t)
	// Without the page of the plan the two files have the tables.
	out := withoutItsPage(t, queryTwoControllersWith(t, 1, "--fail-on", "high"))
	summary := string(get(t, filepath.Join(out, "summary.md")))
	digestText := string(get(t, filepath.Join(out, digestName)))
	last := -1
	for _, marker := range []string{"# Dependency audit summary\n", "\n## Verdict\n", "\n## Run conditions\n", "\n## Failure threshold\n",
		"\nOrder: canonical (", "\n## Actions in order: ", "\n## Left open\n", "\nDetail: `digest.md`"} {
		i := strings.Index(summary, marker)
		if i <= last {
			t.Fatalf("summary section %q missing or out of order:\n%s", marker, summary)
		}
		last = i
	}
	if strings.Contains(summary, "&#") {
		t.Fatal("summary holds an HTML entity")
	}
	for _, removed := range []string{"### Commands and notes", "Critical and high advisories", "Known exploited", "EPSS",
		"Remediation candidates", "Consolidated plan", "GHSA-", "Covered "} {
		if strings.Contains(summary, removed) {
			t.Errorf("summary holds removed content %q", removed)
		}
	}
	outside := regexp.MustCompile("`[^`]*`").ReplaceAllString(summary, "")
	for _, word := range []string{"zq-", "1.0.0", "1.1.0", "2.0.0", "npm install", "package.json", "node_modules"} {
		if strings.Contains(outside, word) {
			t.Errorf("%q appears outside a code span", word)
		}
	}
	if !strings.Contains(summary, "Threshold `high`: reached") {
		t.Errorf("summary lacks the threshold result:\n%s", summary)
	}
	got, want := markdownSections(summary), markdownSections(digestText)
	for _, heading := range []string{"Verdict", "Run conditions", "Left open"} {
		if got[heading] != want[heading] {
			t.Errorf("%s differs from digest.md:\n%s\n---\n%s", heading, got[heading], want[heading])
		}
	}
	for heading, section := range want {
		if !strings.HasPrefix(heading, "Actions in order: ") {
			continue
		}
		table, _, _ := strings.Cut(section, "### Commands and notes")
		if table = strings.TrimRight(table, "\n"); got[heading] != table {
			t.Errorf("%s differs from digest.md:\n%s\n---\n%s", heading, got[heading], table)
		}
	}
	if !strings.Contains(summary, "\nOrder: "+strings.SplitN(strings.SplitN(digestText, "\nOrder: ", 2)[1], "\n", 2)[0]+"\n") {
		t.Error("summary lacks the digest's order line")
	}
}

// summaryRows counts the production and development rows of summary.md's action tables.
func summaryRows(summary string) (prod, dev int) {
	for _, line := range strings.Split(summary, "\n") {
		if !strings.HasPrefix(line, "| ") || strings.HasPrefix(line, "| #") {
			continue
		}
		cells := strings.Split(line, " | ")
		if len(cells) < 16 {
			continue
		}
		switch cells[5] {
		case "prod":
			prod++
		case "dev":
			dev++
		}
	}
	return prod, dev
}

// TestSummaryCap is 09 AC8.
func TestSummaryCap(t *testing.T) {
	skipUnderRace(t)
	wide := ingestGraph(t, testgraph.Build(120, 600, 240), nil)
	for name, out := range map[string]string{"large graph": largeGraphBundle(t), "120 dependencies": wide} {
		out = withoutItsPage(t, out) // Only then the summary has the rows.
		summary := string(get(t, filepath.Join(out, "summary.md")))
		if len(summary) > 60_000 {
			t.Errorf("%s: summary.md is %d bytes", name, len(summary))
		}
		prodRecords := 0
		for _, r := range storedDependencyRecords(t, out) {
			if r.Order != nil && r.Scope == "prod" {
				prodRecords++
			}
		}
		prod, _ := summaryRows(summary)
		if prod != prodRecords {
			t.Errorf("%s: %d production rows of %d", name, prod, prodRecords)
		}
		if !regexp.MustCompile(`Omitted to fit 60,000 bytes: (none|\d+ development rows?)`).MatchString(summary) {
			t.Errorf("%s: the closing line does not state the omitted count", name)
		}
		t.Logf("%s: summary.md %d bytes, %d production rows", name, len(summary), prod)
	}
}

// ingestGraph ingests a generated graph with its advisories served by advisories, or none.
func ingestGraph(t *testing.T, graph testgraph.Fixture, advisories *testgraph.Fixture) string {
	t.Helper()
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	put(t, filepath.Join(target, "package.json"), graph.Manifest)
	put(t, filepath.Join(target, "package-lock.json"), graph.Lockfile)
	audit := filepath.Join(dir, "audit.json")
	put(t, audit, graph.Audit)
	env := testEnv()
	env.advisoryTransport = adviceTransport(noAdvisoryLookup)
	if advisories != nil {
		env.advisoryTransport = advisories.Advisories()
	}
	env.packageTransport = graph.Registry()
	out := filepath.Join(dir, "out")
	expect(t, 0, env, "ingest", "--target", target, "--out", out, "--sources", "osv", "--remediation-facts", "--min-release-age=0",
		"--no-cache", "--npm-all", audit, "--npm-prod", audit)
	return out
}

// TestReportSizeBudget is 09 AC10.
func TestReportSizeBudget(t *testing.T) {
	skipUnderRace(t)
	graph := testgraph.BuildAdvisories(30, 190, 700, testgraph.Advisories{Count: 220, Occurrences: 1.65, References: 38})
	out := ingestGraph(t, graph, &graph)
	f := findings(t, out)
	if f.Totals == nil || f.Totals.Occurrences.Total() < 300 {
		t.Fatalf("the extended graph has too few advisory occurrences: %+v", f.Totals)
	}
	references := 0
	for _, l := range f.Projects[0].Libraries {
		for _, a := range l.Advisories {
			if a.Enrichment != nil && a.Enrichment.OSV != nil {
				references += len(a.Enrichment.OSV.References)
			}
		}
	}
	if references < 300*38 {
		t.Fatalf("the extended graph carries %d references", references)
	}
	info, err := os.Stat(filepath.Join(out, "report.html"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() > 1_200_000 {
		t.Fatalf("report.html is %d bytes, over 1.2 MB", info.Size())
	}
	t.Logf("report.html %d bytes for %d occurrences and %d references", info.Size(), f.Totals.Occurrences.Total(), references)
}

// TestSavedBundleReports is 09 AC12.
func TestSavedBundleReports(t *testing.T) {
	root := os.Getenv(savedBundlesEnv)
	if root == "" {
		t.Skip(savedBundlesEnv + " is not set")
	}
	fakeTools(t)
	env := testEnv()
	env.packageTransport, env.advisoryTransport = failingTransport(t), failingTransport(t)
	for _, tc := range []struct {
		name            string
		report, summary int
	}{
		{name: "nodegoat", report: 1_200_000, summary: 60_000},
		{name: "vuln-nextjs", summary: 12_000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := filepath.Join(t.TempDir(), "out")
			result := invoke(ownEnv(t, env), "ingest", "--raw", filepath.Join(root, tc.name), "--reevaluate", "--out", out)
			if result.code != 0 && result.code != 1 {
				t.Fatalf("replay exited %d: %s", result.code, result.stderr)
			}
			doc := reportDoc(t, out)
			summary := get(t, filepath.Join(out, "summary.md"))
			s := screenOffsets(t, doc)
			t.Logf("%s: report.html %d bytes, the run conditions end at %d (budget %d for %d projects), summary.md %d bytes", tc.name, len(doc), s.end, s.budgetFor(), s.projects, len(summary))
			if tc.report > 0 && len(doc) > tc.report || len(summary) > tc.summary || s.end > s.budgetFor() {
				t.Fatalf("over budget: report %d (%d), summary %d (%d), run conditions end %d (%d)", len(doc), tc.report, len(summary), tc.summary, s.end, s.budgetFor())
			}
		})
	}
}
