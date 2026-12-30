package cli

import (
	"errors"
	"fmt"
	"html"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	depdigest "github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/report"
	"github.com/zazzcode/zazzles/audit/internal/testgraph"
)

// firstScreen holds the byte offsets of the first screen's sections in report.html.
type firstScreen struct {
	verdict, conditions, actions, left, leftEnd, detail int
	rows, lines, projects                               int
}

var (
	sectionStart = regexp.MustCompile(`<section [^>]*data-section="([a-z-]+)"`)
	tagPattern   = regexp.MustCompile(`(?s)<[^>]+>`)
	scriptBlock  = regexp.MustCompile(`(?s)<script>.*?</script>`)
	actionRow    = regexp.MustCompile(`(?s)<tbody class="action[^"]*" data-id="([^"]*)" data-scope="([^"]*)" data-class="([^"]*)"[^>]*>\s*<tr class="action-row">(.*?)</tr>`)
	leftRow      = regexp.MustCompile(`(?s)<tbody class="left[^"]*" data-line="([^"]*)" data-kind="([^"]*)"[^>]*>\s*<tr class="left-row">(.*?)</tr>(.*?)</tbody>`)
	cellPattern  = regexp.MustCompile(`(?s)<td[^>]*>(.*?)</td>`)
	copyItem     = regexp.MustCompile(`data-copy="([^"]+)"`)
)

// screenOffsets finds the first screen's sections and the first advisory or library section.
func screenOffsets(t *testing.T, doc string) firstScreen {
	t.Helper()
	s := firstScreen{verdict: -1, conditions: -1, actions: -1, left: -1, detail: len(doc)}
	for _, m := range sectionStart.FindAllStringSubmatchIndex(doc, -1) {
		name := doc[m[2]:m[3]]
		switch name {
		case "verdict":
			s.verdict = m[0]
		case "run-conditions":
			s.conditions = m[0]
		case "actions":
			s.actions = m[0]
		case "left-open":
			s.left = m[0]
		}
	}
	for _, marker := range []string{`data-section="advisories"`, `class="dependency-table"`, `class="advisory"`} {
		if i := strings.Index(doc, marker); i >= 0 && i < s.detail {
			s.detail = i
		}
	}
	if s.left < 0 {
		t.Fatalf("report has no Left open section")
	}
	s.leftEnd = s.left + strings.Index(doc[s.left:], "</section>") + len("</section>")
	if s.conditions >= 0 && s.actions > s.conditions {
		s.projects = strings.Count(doc[s.conditions:s.actions], `<dt>Project `)
	}
	s.rows = strings.Count(doc[s.actions:s.left], `<tr class="action-row">`)
	s.lines = strings.Count(doc[s.left:s.leftEnd], `<tr class="left-row">`)
	return s
}

// budgetFor is the first-screen budget for the rows and lines the report shows.
func (s firstScreen) budgetFor() int { return report.FirstScreenBudget(s.rows, s.lines, s.projects) }

var inlineTag = regexp.MustCompile(`</?(?:code|strong|a|span|small)\b[^>]*>`)

func text(fragment string) string {
	fragment = inlineTag.ReplaceAllString(fragment, "")
	return strings.Join(strings.Fields(html.UnescapeString(tagPattern.ReplaceAllString(fragment, " "))), " ")
}

// reportDoc is the report of a bundle. Where the plan page has the steps, it is the report that the same
// bundle gets without that page: it keeps the tables and cards that these tests read, and
// report_one_plan_test.go reads the written one.
func reportDoc(t *testing.T, out string) string {
	t.Helper()
	if doc := string(get(t, filepath.Join(out, "report.html"))); !strings.Contains(doc, "What to do, and in which order") {
		return doc
	}
	alone := filepath.Join(t.TempDir(), filepath.Base(out))
	if err := os.CopyFS(alone, os.DirFS(out)); err != nil {
		t.Fatal(err)
	}
	// A record of the work that nobody can read leaves the files of the plan as they are: no page here.
	if err := os.Remove(filepath.Join(alone, planPageName)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	put(t, filepath.Join(alone, planWorkName), []byte("{"))
	expect(t, exitNotClean, testEnv(), "report", "--out", alone)
	return string(get(t, filepath.Join(alone, "report.html")))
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
			if s.verdict < 0 || s.conditions < s.verdict || s.actions < s.conditions || s.left < s.actions || s.leftEnd > s.detail {
				t.Fatalf("first screen out of order: %+v", s)
			}
			if s.leftEnd > s.budgetFor() {
				t.Fatalf("Left open ends at byte %d, over the budget %d for %d action rows and %d left-open lines", s.leftEnd, s.budgetFor(), s.rows, s.lines)
			}
			t.Logf("%s: Left open ends at byte %d of %d (budget %d for %d rows, %d lines)", tc.name, s.leftEnd, len(doc), s.budgetFor(), s.rows, s.lines)
		})
	}
}

// TestFirstScreenBudgetRejectsRowDetail is 09 AC1's other half: the budget scales with the rows
// and lines shown, so a first screen whose rows carry detail that belongs below it (an advisory
// list or every location, written here as twice the per-row allowance) is over the budget.
func TestFirstScreenBudgetRejectsRowDetail(t *testing.T) {
	skipUnderRace(t)
	doc := reportDoc(t, largeGraphBundle(t))
	s := screenOffsets(t, doc)
	if s.rows < 10 {
		t.Fatalf("the large graph shows %d action rows; the check needs a populated first screen", s.rows)
	}
	if got, want := report.FirstScreenBudget(s.rows+1, s.lines, s.projects)-report.FirstScreenBudget(s.rows, s.lines, s.projects), report.FirstScreenPerRow; got != want {
		t.Fatalf("one more row adds %d to the budget, want %d", got, want)
	}
	if got, want := report.FirstScreenBudget(s.rows, s.lines+1, s.projects)-report.FirstScreenBudget(s.rows, s.lines, s.projects), report.FirstScreenPerLine; got != want {
		t.Fatalf("one more line adds %d to the budget, want %d", got, want)
	}
	if grown := growFirstScreen(doc, `<tr class="action-row">`, 2*report.FirstScreenPerRow); !overBudget(t, grown, s) {
		t.Fatalf("action rows that inline an advisory list stay within the budget")
	}
	if overBudget(t, doc, s) {
		t.Fatalf("the ungrown large graph is over the budget")
	}
}

// growFirstScreen puts extra bytes of detail in front of every row that starts with anchor.
func growFirstScreen(doc, anchor string, extra int) string {
	return strings.ReplaceAll(doc, anchor, "<tr><td>"+strings.Repeat("GHSA-xxxx-xxxx-xxxx ", extra/20)+"</td></tr>"+anchor)
}

// overBudget reports whether doc's first screen, which shows as many rows and lines as base, ends over the budget.
func overBudget(t *testing.T, doc string, base firstScreen) bool {
	t.Helper()
	g := screenOffsets(t, doc)
	if g.rows != base.rows || g.lines != base.lines {
		t.Fatalf("the report shows %d rows and %d lines, want %d and %d", g.rows, g.lines, base.rows, base.lines)
	}
	return g.leftEnd > g.budgetFor()
}

// TestReportTableMatchesRecords is 09 AC2.
func TestReportTableMatchesRecords(t *testing.T) {
	parallel(t)
	out := queryTwoControllers(t)
	doc := reportDoc(t, out)
	s := screenOffsets(t, doc)
	var rows []depdigest.Record
	for _, r := range storedDependencyRecords(t, out) {
		if r.Order != nil {
			rows = append(rows, r)
		}
	}
	shown := actionRow.FindAllStringSubmatch(doc[s.actions:s.left], -1)
	if len(shown) != len(rows) || len(rows) == 0 {
		t.Fatalf("%d action rows for %d records", len(shown), len(rows))
	}
	order := map[string]int{}
	for _, r := range rows {
		order[r.ID] = *r.Order
	}
	for i, m := range shown {
		r := rows[i]
		cells := cellPattern.FindAllStringSubmatch(m[4], -1)
		if len(cells) != 16 {
			t.Fatalf("row %s has %d cells", m[1], len(cells))
		}
		cell := func(n int) string { return text(cells[n][1]) }
		target := "-"
		if r.Action != nil && r.Action.Target != "" {
			target = r.Action.Target
		}
		clears := fmt.Sprint(r.Clears.Copies)
		if r.Clears.Copies == 0 && r.Clears.Via != "" {
			clears = fmt.Sprintf("in #%d", order[r.Clears.Via])
		}
		want := []string{fmt.Sprint(*r.Order), r.ID, r.Action.Class, target, clears, fmt.Sprint(r.Leaves.Copies), fmt.Sprint(*r.OpenAfter)}
		got := []string{cell(0), cell(1), cell(8), cell(9), cell(11), cell(12), cell(13)}
		if html.UnescapeString(m[1]) != r.ID || m[3] != r.Action.Class || m[2] != r.Scope || !slices.Equal(got, want) {
			t.Errorf("row %d: got %v (%s %s %s), want %v", i, got, m[1], m[2], m[3], want)
		}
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
	digestText := string(get(t, filepath.Join(out, digestName)))
	_, decision, _ := strings.Cut(digestText, "\nDecision set: ")
	decision, _, _ = strings.Cut(decision, "\n")
	if !strings.Contains(verdict, "affected copies") || !strings.Contains(verdict, "Decision set: "+strings.ReplaceAll(decision, "`", "")) {
		t.Fatalf("verdict lacks the affected-copy total or the decision-set line: %s", verdict)
	}
}

// TestReportFirstScreenWithoutScript is 09 AC3.
func TestReportFirstScreenWithoutScript(t *testing.T) {
	parallel(t)
	out := queryTwoControllers(t)
	doc := reportDoc(t, out)
	if !regexp.MustCompile(`<noscript><style>[^<]*\.action-filter\{display:none\}`).MatchString(doc) {
		t.Fatal("no noscript style rule hides the filter controls")
	}
	s := screenOffsets(t, doc)
	stripped := scriptBlock.ReplaceAllString(doc, "")
	t2 := screenOffsets(t, stripped)
	if text(doc[:s.leftEnd]) != text(stripped[:t2.leftEnd]) {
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
	s := screenOffsets(t, doc)
	lines := leftRow.FindAllStringSubmatch(doc[s.left:s.leftEnd], -1)
	digestLines := leftOpenIDs(t, out)
	if len(lines) != len(digestLines) || len(lines) == 0 {
		t.Fatalf("%d Left open rows for %d digest lines", len(lines), len(digestLines))
	}
	seen := map[string]string{}
	for i, m := range lines {
		if html.UnescapeString(m[1]) != digestLines[i] || m[2] == "" {
			t.Errorf("line %d: %s (%q), want %s", i, m[1], m[2], digestLines[i])
		}
		for _, c := range copyItem.FindAllStringSubmatch(m[4], -1) {
			if prior, ok := seen[c[1]]; ok {
				t.Errorf("copy %s listed in %s and %s", c[1], prior, m[1])
			}
			seen[c[1]] = html.UnescapeString(m[1])
		}
	}
	for _, c := range placementCopies(t, out) {
		if c.ClearedBy == "" && seen[c.ID] != c.Line {
			t.Errorf("left copy %s is in line %q, want %q", c.ID, seen[c.ID], c.Line)
		}
	}

	// The stored records disagree with the in-memory placement: per-copy lines give way to the
	// record's capped list and the query.
	altered := copyBundle(t, out)
	records := storedDependencyRecords(t, altered)
	changed := ""
	for i := range records {
		if records[i].Order != nil && records[i].Clears != nil && records[i].Clears.Copies > 0 {
			records[i].Clears.Copies++
			changed = records[i].ID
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
	doc = reportDoc(t, altered)
	s = screenOffsets(t, doc)
	if copyItem.MatchString(doc) {
		t.Fatal("per-copy lines rendered although the placement disagrees with the stored records")
	}
	if !strings.Contains(doc[s.actions:s.leftEnd], "<code>audit query dep "+changed+"</code>") {
		t.Fatalf("the first screen does not name audit query dep %s", changed)
	}
	advisories := doc[strings.Index(doc, `data-section="advisories"`):]
	if !strings.Contains(advisories, "audit query dep ") || strings.Contains(advisories, "plan installs") {
		t.Fatal("advisory confirmation lines were not replaced by the record's list")
	}
}

// leftOpenIDs lists the IDs of digest.md's Left open lines in order.
func leftOpenIDs(t *testing.T, out string) []string {
	t.Helper()
	_, section, _ := strings.Cut(string(get(t, filepath.Join(out, digestName))), "\n## Left open\n")
	section, _, _ = strings.Cut(section, "\n## ")
	var ids []string
	for _, line := range strings.Split(section, "\n") {
		if strings.HasPrefix(line, "| `") {
			id, _, _ := strings.Cut(strings.TrimPrefix(line, "| `"), "`")
			ids = append(ids, id)
		}
	}
	return ids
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
	conditions := doc[s.conditions:s.actions]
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
	out := queryTwoControllersWith(t, 1, "--fail-on", "high")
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
		firstScreen     bool
	}{
		{name: "nodegoat", report: 1_200_000, summary: 60_000, firstScreen: true},
		{name: "vuln-nextjs", summary: 12_000, firstScreen: true},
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
			t.Logf("%s: report.html %d bytes, Left open ends at %d (budget %d for %d rows, %d lines), summary.md %d bytes", tc.name, len(doc), s.leftEnd, s.budgetFor(), s.rows, s.lines, len(summary))
			if tc.name == "nodegoat" {
				// Detail on each row or line, at twice its allowance, must break the budget.
				if !overBudget(t, growFirstScreen(doc, `<tr class="action-row">`, 2*report.FirstScreenPerRow), s) ||
					!overBudget(t, growFirstScreen(doc, `<tr class="left-row">`, 4*report.FirstScreenPerLine), s) {
					t.Fatalf("a first screen grown by row or line detail is within the budget")
				}
			}
			if tc.report > 0 && len(doc) > tc.report || tc.summary > 0 && len(summary) > tc.summary || tc.firstScreen && s.leftEnd > s.budgetFor() {
				t.Fatalf("over budget: report %d (%d), summary %d (%d), Left open end %d (%d)", len(doc), tc.report, len(summary), tc.summary, s.leftEnd, s.budgetFor())
			}
		})
	}
}
