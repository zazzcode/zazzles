package report

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/evidence"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

func ptr[T any](v T) *T { return &v }

// sampleEvidence holds n rows in every evidence list, with hostile text in a claim's range.
func sampleEvidence(n int) *evidence.Evidence {
	count := func(v int) evidence.Count { return evidence.Count{Value: ptr(v), ProjectsCovered: 1, ProjectsTotal: 1} }
	null := evidence.Count{Reason: ptr("scope_not_audited"), ProjectsTotal: 1}
	e := &evidence.Evidence{Schema: evidence.Schema, Kind: "run", Algorithm: evidence.Algorithm, Limits: []string{"single_detector"},
		Exposure: evidence.Exposure{Units: []evidence.UnitDefinition{{Unit: "affected_copies", Definition: "copies"}, {Unit: "native_records", Definition: "native"}},
			Scopes: evidence.Scopes{All: evidence.ScopeCounts{AffectedCopies: count(7)}, Prod: evidence.ScopeCounts{AffectedCopies: count(6)},
				Dev: evidence.ScopeCounts{AffectedCopies: count(1)}, Unknown: evidence.ScopeCounts{AffectedCopies: null}}},
		Graph: evidence.Graph{UncheckedEdges: map[string]int{"override": 2, "alias_spec": 1}, Gaps: map[string]int{}}}
	for i := range n {
		dir := fmt.Sprintf("app-%02d", i)
		e.Exposure.ExcludedLocks = append(e.Exposure.ExcludedLocks, evidence.ExcludedLock{Owner: ".", Member: dir, Path: dir + "/package-lock.json",
			Size: ptr(int64(10)), SHA256: ptr("ab"), DeclaredNotLocked: []string{"late"}, Reason: "member_lock_not_audited", DeploymentGap: "open",
			NextStep: "audit_member_separately"})
		e.Exposure.Native = append(e.Exposure.Native, evidence.Native{Project: dir, Tool: "npm", ToolVersion: ptr("12.2.0"), PassScope: ptr("all"),
			Unit: ptr("vulnerable_packages"), Value: ptr(8), Reconciliation: &evidence.Reconciliation{AdvisoryEntries: 4, DerivedEntries: 4}})
		e.Exposure.NotCovered = append(e.Exposure.NotCovered, evidence.NotCovered{Project: dir, Reason: "detector_not_complete"})
		e.Exposure.AssociationPrecision = append(e.Exposure.AssociationPrecision, evidence.Precision{Project: dir, Precision: "copy"})
		e.Exposure.Overlap = append(e.Exposure.Overlap, evidence.Overlap{Fact: "copies_shared_by_members", Units: []string{"affected_copies"}, Value: ptr(i)})
		e.Sources = append(e.Sources, evidence.SourceRow{Project: dir, Scope: "all", Source: "detector", Role: "detector", State: "failed",
			Reason: ptr("exit_code"), Feed: evidence.Feed{Identity: "npm-registry-advisories", SnapshotReason: ptr("live_source")}, NextStep: ptr("rerun_source")})
		e.Disagreements = append(e.Disagreements, evidence.Disagreement{ID: fmt.Sprintf("d%02d", i), Project: dir, Package: "vuln", Version: ptr("1.0.0"),
			Claims: []evidence.Claim{{Source: "detector", Advisory: "GHSA-<script>", Range: ptr("<script>alert(1)</script> [local path]"),
				RangeState: "unsupported_syntax", Claim: "affected"}}, AliasBasis: "none", Reason: "alias_unlinked", State: "open", NextStep: "alias_evidence"})
		e.Graph.InconsistentEdges = append(e.Graph.InconsistentEdges, evidence.InconsistentEdge{Project: dir, From: "node_modules/a", Name: "b",
			Range: "^2.0.0", ResolvedVersion: ptr("1.0.0"), Reason: "range_unsatisfied"})
		e.Needs = append(e.Needs, evidence.Need{Need: fmt.Sprintf("need-%02d", i), Status: "not_observed_by_audit", Owner: "framework", Reason: "x"})
	}
	return e
}

func evidencePage(t *testing.T, f model.Findings, d *Digest, e *evidence.Evidence) string {
	t.Helper()
	var page bytes.Buffer
	if err := WriteHTMLEvidence(&page, f, "", d, e); err != nil {
		t.Fatal(err)
	}
	return page.String()
}

func evidenceSummary(t *testing.T, f model.Findings, d *Digest, e *evidence.Evidence) string {
	t.Helper()
	var b bytes.Buffer
	if err := WriteSummaryEvidence(&b, f, d, e); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

var (
	digestAction = digest.Action{Class: "bump", Target: "2.0.0", Commands: []string{"npm install x@2.0.0"}}
	lastLevel    = digest.Cut{Level: digest.CollapseCommands, KeepRows: -1, KeepLines: -1}
)

var evidenceBlockHTML = regexp.MustCompile(`(?s)<div class="evidence-block" data-block="evidence">(.*?)</div>`)

// TestEvidenceSectionListCap holds the evidence section and the native line to 09's 30-row rule
// and escapes the advisory text it shows.
func TestEvidenceSectionListCap(t *testing.T) {
	doc := evidencePage(t, fixture(), nil, sampleEvidence(45))
	if largest, counts := visibleRows(doc); largest > 30 {
		t.Fatalf("a list shows %d rows outside a collapsed element: %v", largest, counts)
	}
	for _, want := range []string{"<summary>15 more excluded locks</summary>", "<summary>15 more sources</summary>",
		"<summary>15 more disagreements</summary>", "<summary>15 more inconsistent edges</summary>", `<a href="#evidence">Run evidence</a>`,
		`data-section="evidence"`, "&lt;script&gt;alert(1)&lt;/script&gt; [local path]",
		"<code>app-00</code> (npm 12.2.0, all pass) · 8 vulnerable_packages · reconciliation: 4 advisory entries, 4 derived entries"} {
		if !strings.Contains(doc, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(doc, "<script>alert(1)") {
		t.Error("advisory text is not escaped")
	}
}

// TestEvidenceBlockLines holds the first-screen block to 8 lines in both views, after the run
// conditions and before the actions, and omits it without evidence.
func TestEvidenceBlockLines(t *testing.T) {
	f := fixture()
	d := digestFixture([]string{"zz"}, "r", nil)
	doc := evidencePage(t, f, d, sampleEvidence(5))
	m := evidenceBlockHTML.FindStringSubmatchIndex(doc)
	if m == nil {
		t.Fatal("no first-screen evidence block")
	}
	block := doc[m[2]:m[3]]
	if lines := strings.Count(block, "<h3>") + strings.Count(block, "<li>"); lines > 8 {
		t.Errorf("the block has %d lines", lines)
	}
	conditions, actions := strings.Index(doc, `data-section="run-conditions"`), strings.Index(doc, `data-section="actions"`)
	if m[0] < conditions || m[0] > actions {
		t.Errorf("block at %d, run conditions at %d, actions at %d", m[0], conditions, actions)
	}
	for _, want := range []string{"Affected copies by scope: all 7 (1/1 projects) · prod 6 (1/1 projects) · dev 1 (1/1 projects) · unknown null <code>scope_not_audited</code> (0/1 projects).",
		"Excluded member locks: 5, not audited: <code>app-00/package-lock.json</code> (owner <code>.</code>)", "; and 2 more.",
		"Sources not final: 5:", "Open disagreements: 5.", "Inconsistent lock edges: 5.", "Evidence complete: no, 1 limit."} {
		if !strings.Contains(block, want) {
			t.Errorf("block lacks %q:\n%s", want, block)
		}
	}
	md := evidenceSummary(t, f, d, sampleEvidence(5))
	start, end := strings.Index(md, "## Run evidence"), strings.LastIndex(md, "Detail: `digest.md`")
	if next := strings.Index(md, "## Support dates"); next > start {
		end = next
	}
	if start < 0 || end < start {
		t.Fatalf("summary.md has no evidence block before its closing line:\n%s", md)
	}
	if lines := strings.Count(strings.TrimSpace(md[start:end]), "\n") + 1 - strings.Count(md[start:end], "\n\n"); lines > 8 {
		t.Errorf("summary block has %d lines:\n%s", lines, md[start:end])
	}
	if plain := evidencePage(t, f, d, nil); strings.Contains(plain, `data-block="evidence"`) || !strings.Contains(plain, "No run evidence was built for this bundle.") {
		t.Error("a report without evidence shows a block or no notice")
	}
}

// TestSummaryEvidenceCutOrder checks that in fittedSummary's cut order the evidence block
// collapses to one line after development rows collapse and before any row is cut.
func TestSummaryEvidenceCutOrder(t *testing.T) {
	e := sampleEvidence(3)
	wide := func(n int) []string {
		var names []string
		for i := range n {
			names = append(names, fmt.Sprintf("zz-wide-dependency-with-a-long-name-%03d", i))
		}
		return names
	}
	f := model.Findings{Target: "wide", GeneratedAt: "2026-12-08T12:00:00Z"}

	// Development rows collapse first: the block stays whole.
	d := digestFixture(wide(400), "zz-left", nil)
	for i := range d.Records {
		if i%4 != 0 {
			d.Records[i].Scope = "dev"
			d.Records[i].Action = &digestAction
		}
	}
	md := evidenceSummary(t, f, d, e)
	if !strings.Contains(md, "## Run evidence") || strings.Contains(md, "collapsed to fit") || len(md) > SummaryLimit ||
		!strings.Contains(md, "Omitted to fit 60,000 bytes: 300 development rows") {
		t.Errorf("development collapse alone: block collapsed or summary %d bytes", len(md))
	}

	// The block collapses before any row is cut: pad the coverage lines so that the whole block
	// is just over the cap at the last collapse level and the one-line block fits.
	d = digestFixture(wide(150), "zz-left", nil)
	pad := model.Project{Dir: "pad", Ecosystem: "npm", Status: "failed"}
	f.Projects = []model.Project{pad}
	full := len(summaryText(f, d, lastLevel, summaryEvidence(f, e, false)+summarySupport(f, false)))
	f.Projects[0].Reason = strings.Repeat("x", SummaryLimit-full+20)
	if over := len(summaryText(f, d, lastLevel, summaryEvidence(f, e, false)+summarySupport(f, false))); over <= SummaryLimit {
		t.Fatalf("padding left the summary at %d bytes", over)
	}
	md = evidenceSummary(t, f, d, e)
	if len(md) > SummaryLimit || strings.Contains(md, "## Run evidence") || !strings.Contains(md, "Run evidence, collapsed to fit 60,000 bytes: Affected copies by scope: all 7") ||
		!strings.Contains(md, "Omitted to fit 60,000 bytes: none.") {
		t.Fatalf("%d bytes; the block did not collapse before rows were cut:\n%s", len(md), md[strings.LastIndex(md, "Run evidence"):])
	}

	// With rows cut, the block stays one line.
	md = evidenceSummary(t, model.Findings{Target: "wide", GeneratedAt: "2026-12-08T12:00:00Z"}, digestFixture(wide(700), "zz-left", nil), e)
	if len(md) > SummaryLimit || !strings.Contains(md, "Run evidence, collapsed to fit") || !strings.Contains(md, "production rows; they are in `digest.md`") {
		t.Fatalf("rows cut without the collapsed block: %d bytes", len(md))
	}
}
