package cli

import (
	"bytes"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/evidence"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/report"
	"github.com/zazzcode/zazzles/audit/internal/testgraph"
)

// Hostile advisory text: markup and a local absolute path a detector could print.
const (
	hostileMarkup = "<script>alert(1)</script>"
	pathSentinel  = "/Users/zz-evidence-sentinel/private.key"
)

var (
	evidenceSection = regexp.MustCompile(`(?s)<section class="scope" id="evidence" data-section="evidence">.*?</section>`)
	evidenceBlockRe = regexp.MustCompile(`(?s)<div class="evidence-block" data-block="evidence">.*?</div>`)
	summaryBlock    = regexp.MustCompile("(?s)## Run evidence\n\n.*?\n\n")
)

// evidenceViews returns a bundle's evidence section, first-screen block and summary.md block.
func evidenceViews(t *testing.T, out string) (section, block, summary string) {
	t.Helper()
	doc := reportDoc(t, out)
	section, block = evidenceSection.FindString(doc), evidenceBlockRe.FindString(doc)
	summary = summaryBlock.FindString(string(get(t, filepath.Join(out, "summary.md"))))
	if section == "" || block == "" || summary == "" {
		t.Fatalf("missing evidence view: section %t, block %t, summary %t", section != "", block != "", summary != "")
	}
	return section, block, summary
}

// countView is how the views write a count.
func countView(c evidence.Count) (cell, line string) {
	covered := fmt.Sprintf(" (%d/%d projects)", c.ProjectsCovered, c.ProjectsTotal)
	if c.Value == nil {
		return "null: " + deref(c.Reason) + covered, "null " + deref(c.Reason) + covered
	}
	return fmt.Sprint(*c.Value) + covered, fmt.Sprint(*c.Value) + covered
}

// TestEvidenceParityAndDisclosure is 18A AC 9: evidence.json, the report's evidence section,
// its first-screen block and summary.md show the same values; a relocated bundle rebuilds and
// re-renders byte for byte; hostile advisory text is escaped and a local path redacted in every
// view. It also holds the first screen to its 13.09 budget.
func TestEvidenceParityAndDisclosure(t *testing.T) {
	fakeTools(t, "npm", "pnpm")
	out, _ := evidenceRun(t, "units/npm", "")
	retouchFindings(t, out, func(f *model.Findings) {
		l := &f.Projects[0].Libraries[0]
		a := &l.Advisories[0]
		a.Affected = hostileMarkup
		a.Enrichment = &model.Enrichment{Aliases: []string{}, Status: model.SourceStatus{OSV: "fetched"}, OSV: &model.OSVDetail{ID: a.ID(),
			Affected: []model.OSVAffected{{Ecosystem: "npm", Package: l.Name, Ranges: []model.OSVRange{{Type: "SEMVER", Events: []model.OSVRangeEvent{{Introduced: "0"}, {Fixed: pathSentinel}}}}}}}}
		if f.Totals != nil {
			totals := model.ComputeTotals(*f)
			f.Totals = &totals
		}
	})
	expect(t, 0, testEnv(), "report", "--out", out)
	e := savedEvidence(t, out)
	saved := string(get(t, filepath.Join(out, evidenceName)))
	section, block, summary := evidenceViews(t, out)
	text := func(s string) string { return strings.ReplaceAll(text(s), "`", "") }

	if len(e.Disagreements) == 0 || !strings.Contains(saved, "[local path]") {
		t.Fatalf("the hostile advisory gives no redacted disagreement: %d rows\n%s", len(e.Disagreements), saved[strings.Index(saved, `"disagreements"`):][:800])
	}
	s := e.Exposure.Scopes
	for _, scope := range []struct {
		name   string
		counts evidence.ScopeCounts
	}{{"all", s.All}, {"prod", s.Prod}, {"dev", s.Dev}, {"unknown", s.Unknown}} {
		for unit, c := range map[string]evidence.Count{"affected_copies": scope.counts.AffectedCopies, "advisory_associations": scope.counts.AdvisoryAssociations,
			"affected_records": scope.counts.AffectedRecords, "distinct_advisories": scope.counts.DistinctAdvisories} {
			cell, _ := countView(c)
			if want := fmt.Sprintf(`data-count="%s.%s">%s<`, scope.name, unit, cell); !strings.Contains(section, want) {
				t.Errorf("section lacks %s", want)
			}
		}
		_, line := countView(scope.counts.AffectedCopies)
		for view, got := range map[string]string{"block": text(block), "summary.md": text(summary)} {
			if !strings.Contains(got, scope.name+" "+line) {
				t.Errorf("%s lacks %s %s: %s", view, scope.name, line, got)
			}
		}
	}
	pending := 0
	for _, row := range e.Sources {
		if !row.Final() {
			pending++
		}
	}
	facts := []string{fmt.Sprintf("Open disagreements: %d.", len(e.Disagreements)), fmt.Sprintf("Inconsistent lock edges: %d.", len(e.Graph.InconsistentEdges)),
		fmt.Sprintf("Sources not final: %d:", pending), "Excluded member locks: none.", fmt.Sprintf("Evidence complete: no, %d limits.", len(e.Limits))}
	if pending == 0 {
		facts[2] = "Sources not final: none."
	}
	for _, want := range facts {
		for view, got := range map[string]string{"block": text(block), "summary.md": text(summary)} {
			if !strings.Contains(got, want) {
				t.Errorf("%s lacks %q: %s", view, want, got)
			}
		}
	}
	for name, n := range map[string][2]int{"data-disagreement": {strings.Count(section, "data-disagreement="), len(e.Disagreements)},
		"data-source-state": {strings.Count(section, "data-source-state="), len(e.Sources)},
		"data-edge":         {strings.Count(section, "data-edge="), len(e.Graph.InconsistentEdges)}} {
		if n[0] != n[1] {
			t.Errorf("section shows %d %s rows, evidence.json %d", n[0], name, n[1])
		}
	}

	// Disclosure: markup is escaped in the HTML views, the path redacted everywhere.
	views := map[string]string{"evidence.json": saved, "section": section, "block": block, "summary.md": string(get(t, filepath.Join(out, "summary.md")))}
	for name, view := range views {
		if strings.Contains(view, "zz-evidence-sentinel") {
			t.Errorf("%s discloses the local path", name)
		}
		if name != "evidence.json" && strings.Contains(view, hostileMarkup) {
			t.Errorf("%s writes the advisory markup unescaped", name)
		}
	}
	if !strings.Contains(section, "detector GHSA-ev04-aaaa-aaaa &lt;script&gt;alert(1)&lt;/script&gt; (unsupported_syntax) affected") ||
		!strings.Contains(section, "osv GHSA-ev04-aaaa-aaaa introduced:0 fixed:[local path] (unsupported_syntax) unknown") {
		t.Error("the section does not show the escaped markup and the redacted range")
	}

	// A relocated bundle rebuilds evidence.json and re-renders both views byte for byte.
	moved := copyBundle(t, out)
	if rebuilt := queryOK(t, "evidence", "--bundle", moved); rebuilt != saved {
		t.Error("the relocated rebuild differs from the saved evidence.json")
	}
	expect(t, 0, testEnv(), "report", "--out", moved)
	for _, name := range []string{evidenceName, "report.html", "summary.md"} {
		if string(get(t, filepath.Join(moved, name))) != string(get(t, filepath.Join(out, name))) {
			t.Errorf("relocated %s differs", name)
		}
	}

	// First screen: the block sits in the run conditions, and the first screen keeps its budget.
	for name, doc := range map[string]string{"fixture": reportDoc(t, out), "golden": string(get(t, "../testdata/golden/vuln-nextjs.report.html")),
		"enriched golden": string(get(t, "../testdata/enrich/vuln-nextjs.enriched.report.html"))} {
		screen := screenOffsets(t, doc)
		at := evidenceBlockRe.FindStringIndex(doc)
		if at == nil || at[0] < screen.conditions || at[0] > screen.actions {
			t.Errorf("%s: the evidence block is not inside the run conditions: %v", name, at)
		}
		if screen.leftEnd > screen.budgetFor() || screen.leftEnd > 60_000 {
			t.Errorf("%s: Left open ends at %d, budget %d", name, screen.leftEnd, screen.budgetFor())
		}
		t.Logf("%s: Left open ends at byte %d (budget %d)", name, screen.leftEnd, screen.budgetFor())
	}
}

// TestEvidenceNativeReportLine is 18A AC 2's report part: the native tool count line shows the
// tool's own figure in its unit, with npm's reconciliation, not Audit's recount by band.
func TestEvidenceNativeReportLine(t *testing.T) {
	fakeTools(t, "npm", "pnpm")
	for _, tc := range []struct{ fixture, want string }{
		{"units/npm", `<li data-native="."><code>.</code> (npm 12.2.0, all pass) · 8 vulnerable_packages · reconciliation: 4 advisory entries, 4 derived entries</li>`},
		{"units/pnpm", `<li data-native="."><code>.</code> (pnpm 11.25.0, all pass) · 2 advisories · native_unit_unreconciled</li>`},
	} {
		t.Run(tc.fixture, func(t *testing.T) {
			out, _ := evidenceRun(t, tc.fixture, "")
			doc := reportDoc(t, out)
			if !strings.Contains(doc, tc.want) {
				i := strings.Index(doc, "Native tool count")
				t.Fatalf("native line:\n%s", doc[i:min(len(doc), i+400)])
			}
			if strings.Contains(doc, "as the audit tool reports it") {
				t.Error("the report still shows Audit's recount as the native count")
			}
		})
	}
}

// TestEvidenceScale is 18A AC 10: evidence for a target of several generated projects stays
// within the 2 MiB cap; past it, sections are cut in the §4.8 order and the report renders the
// cut evidence. Size and build time are logged for the run log.
func TestEvidenceScale(t *testing.T) {
	skipUnderRace(t)
	fakeTools(t, "npm")
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	graph := testgraph.Build(120, 600, 240)
	const projects = 4
	for i := range projects {
		project := filepath.Join(target, fmt.Sprintf("services/svc-%d", i))
		put(t, filepath.Join(project, "package.json"), graph.Manifest)
		put(t, filepath.Join(project, "package-lock.json"), graph.Lockfile)
		put(t, filepath.Join(project, "all.json"), graph.Audit)
		put(t, filepath.Join(project, "prod.json"), graph.Audit)
	}
	out := filepath.Join(dir, "out")
	invoke(testEnv(), "run", "--target", target, "--out", out, "--no-input")
	q, err := openQuery(out)
	if err != nil {
		t.Fatal(err)
	}
	defer q.close()
	start := time.Now()
	built, err := q.evidence("")
	if err != nil {
		t.Fatal(err)
	}
	fitted, data, err := evidence.Fit(built)
	elapsed := time.Since(start)
	if err != nil {
		t.Fatal(err)
	}
	if len(built.Exposure.Native) != projects || len(built.Locations.Rows) < 2*projects*100 {
		t.Fatalf("%d projects, %d location rows", len(built.Exposure.Native), len(built.Locations.Rows))
	}
	if len(data) > evidence.FileLimit || string(data) != string(get(t, filepath.Join(out, evidenceName))) {
		t.Fatalf("evidence.json is %d bytes or differs from the rebuild", len(data))
	}
	checkCutOrder(t, fitted)
	t.Logf("%d projects, %d location rows: evidence.json %d bytes, built in %s", projects, len(built.Locations.Rows), len(data), elapsed)

	// Past the cap: grow the locations and disagreements until the file must be cut.
	grown := built
	for len(grown.Locations.Rows) < 12_000 {
		grown.Locations.Rows = append(grown.Locations.Rows, built.Locations.Rows...)
	}
	for i := range 8_000 {
		grown.Disagreements = append(grown.Disagreements, evidence.Disagreement{ID: fmt.Sprintf("%064d", i), Project: "services/svc-0",
			Package: strings.Repeat("p", 150), Claims: []evidence.Claim{}, AliasBasis: "none", Reason: "alias_unlinked", State: "open", NextStep: "alias_evidence"})
	}
	start = time.Now()
	cut, data, err := evidence.Fit(grown)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) > evidence.FileLimit || cut.Complete || cut.Locations.Cut != len(grown.Locations.Rows) || cut.DisagreementsCut == 0 ||
		len(cut.Disagreements) == 0 {
		t.Fatalf("grown evidence: %d bytes, complete %v, locations cut %d, disagreements cut %d", len(data), cut.Complete, cut.Locations.Cut, cut.DisagreementsCut)
	}
	checkCutOrder(t, cut)
	var page bytes.Buffer
	if err := report.WriteHTMLEvidence(&page, findings(t, out), "", nil, &cut); err != nil {
		t.Fatal(err)
	}
	if want := fmt.Sprintf("%d more cut to fit <code>evidence.json</code>", cut.DisagreementsCut); !strings.Contains(page.String(), want) {
		t.Errorf("the report does not render the cut evidence: no %q", want)
	}
	t.Logf("grown evidence: %d bytes after cutting %d locations and %d disagreements in %s", len(data), cut.Locations.Cut, cut.DisagreementsCut, time.Since(start))
}

// checkCutOrder requires that the cut sections are a prefix of locations, disagreements, graph,
// each cut one wholly cut before the next is touched.
func checkCutOrder(t *testing.T, e evidence.Evidence) {
	t.Helper()
	cuts := []struct {
		name      string
		kept, cut int
	}{{"locations", len(e.Locations.Rows), e.Locations.Cut}, {"disagreements", len(e.Disagreements), e.DisagreementsCut},
		{"graph", len(e.Graph.InconsistentEdges), e.Graph.Cut}}
	for i, c := range cuts {
		limited := strings.Contains(strings.Join(e.Limits, " "), "section_cut:"+c.name)
		if (c.cut > 0) != limited {
			t.Errorf("%s: %d cut, limit %v", c.name, c.cut, limited)
		}
		if c.cut > 0 && i > 0 && cuts[i-1].kept > 0 {
			t.Errorf("%s cut while %s keeps %d rows", c.name, cuts[i-1].name, cuts[i-1].kept)
		}
	}
}
