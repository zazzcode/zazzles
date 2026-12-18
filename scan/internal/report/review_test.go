package report

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestGroupedCallerNavigation(t *testing.T) {
	// A source-backed operation reached by two entries: the two records stand
	// on one card, one problem with one evidence group.
	sink := analysis.Evidence{Kind: "sql_query_candidate", Text: "shared operation", SHA256: strings.Repeat("a", 64), Span: analysis.Span{File: "helper.py", StartLine: 8, EndLine: 8, StartByte: 30, EndByte: 46}}
	r := &analysis.AnalysisReport{
		SchemaVersion: analysis.ReportSchemaVersion,
		Entries: []analysis.EntryPoint{
			testHTTPEntry(analysis.Route{ID: "entry-one", Method: "GET", PathPattern: "/one", Registration: analysis.Span{File: "caller-one.py", StartLine: 3}}),
			testHTTPEntry(analysis.Route{ID: "entry-two", Method: "GET", PathPattern: "/two", Registration: analysis.Span{File: "caller-two.py", StartLine: 5}}),
		},
		Uses: []analysis.CandidateUse{
			{ID: "use-one", EntryID: "entry-one", InvocationContextID: "invocation-one", Kind: "sql_query_candidate", Sink: sink, Assessment: analysis.Assessment{Status: "not_run"}},
			{ID: "use-two", EntryID: "entry-two", InvocationContextID: "invocation-two", Kind: "sql_query_candidate", Sink: sink, Assessment: analysis.Assessment{Status: "not_run"}},
		},
	}
	Enrich(r)
	if len(r.Findings) != 2 || r.Findings[1].GroupedInto != r.Findings[0].ID {
		t.Fatal("fixture must contain two contextual findings in one display group")
	}
	r.Findings[0].BlockingEvidence = []analysis.BlockingReason{{Kind: "one_blocker", Detail: "First caller remains open", Source: "scanner"}}
	r.Findings[1].BlockingEvidence = []analysis.BlockingReason{{Kind: "two_blocker", Detail: "Second caller remains open", Source: "scanner"}}
	r.Findings[0].LinkedUseIDs = []string{r.Uses[1].ID}
	r.Findings[1].LinkedUseIDs = []string{r.Uses[0].ID}

	before, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	var rendered bytes.Buffer
	if err := HTMLSaved(&rendered, r, nil); err != nil {
		t.Fatal(err)
	}
	html := rendered.String()
	for i, f := range r.Findings {
		marker := `data-caller-finding="` + f.ID + `"`
		if count := strings.Count(html, marker); count != 1 {
			t.Fatalf("group disclosure must contain Finding ID %s exactly once, got %d", f.ID, count)
		}
		caller := html[strings.Index(html, marker):]
		card, _, _ := strings.Cut(caller, `</article>`)
		for _, text := range []string{r.Uses[i].ID, r.Uses[i].InvocationContextID, f.BlockingEvidence[0].Kind, r.Entries[i].Location.Span.File,
			`href="#` + reviewAnchor("entry", f.EntryID) + `"`, `href="#` + reviewAnchor("finding", r.Findings[1-i].ID) + `"`} {
			if !strings.Contains(card, text) {
				t.Errorf("caller %s lost %s", f.ID, text)
			}
		}
	}
	// Each entry row leads to the problem on the card, counted once as shown
	// elsewhere; the old group anchor stays on the page.
	h, err := analysis.BuildHomes(r)
	if err != nil || len(h.Cards) != 1 || len(h.Problems) != 1 {
		t.Fatalf("fixture must hold one card with one problem: %v", err)
	}
	for _, id := range []string{"entry-one", "entry-two"} {
		row := html[strings.Index(html, `id="`+reviewAnchor("entry", id)+`"`):]
		row, _, _ = strings.Cut(row, "</details>\n")
		if !strings.Contains(row, `data-elsewhere="1"`) || !strings.Contains(row, `href="#`+problemAnchor(&h.Problems[0], 0)+`"`) {
			t.Fatalf("entry %s lost its link to the shared problem", id)
		}
	}
	if !strings.Contains(html, `id="`+reviewAnchor("group", reviewAnchor("finding", r.Findings[0].ID))+`"`) {
		t.Error("the old group anchor is gone")
	}
	// On the card the two callers are one origin group: one line with
	// each record under it, and one reason and repair.
	if strings.Count(html, `<details class="evgroup"`) != 1 || strings.Count(html, `<article class="finding record"`) != 2 || strings.Count(html, `<div class="reason"`) != 1 {
		t.Fatalf("a caller changed the displayed-group total: %d groups, %d records, %d reasons", strings.Count(html, `<details class="evgroup"`), strings.Count(html, `<article class="finding record"`), strings.Count(html, `<div class="reason"`))
	}
	after, err := json.Marshal(r)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatalf("renderer mutated saved report: %v", err)
	}
	slices.Reverse(r.Uses)
	slices.Reverse(r.Findings)
	slices.Reverse(r.Entries)
	var shuffled bytes.Buffer
	if err := HTMLSaved(&shuffled, r, nil); err != nil || shuffled.String() != html {
		t.Fatalf("independently reordered arrays changed the rendered review: %v", err)
	}

}

func TestReviewSampleCounts(t *testing.T) {
	for _, sample := range []struct {
		name   string
		counts map[string]int
	}{
		// One saved fold of juice-shop has members at two homes: each part
		// is a displayed group of its own (210 before homes). A group whose
		// records give different reasons is a line under each, and is still
		// counted once: the mass assignment of 12 models, for one.
		{"juice-shop", map[string]int{"contextual-records": 347, "displayed-groups": 211, "confirmed-records": 51, "confirmed-groups": 40}},
		{"vuln-nextjs", map[string]int{"contextual-records": 54, "displayed-groups": 54, "report-gaps": 0, "uses-with-gaps": 44, "practice-observations": 5}},
	} {
		t.Run(sample.name, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "samples", sample.name, "findings.json"))
			if err != nil {
				t.Fatal(err)
			}
			report, err := analysis.ReadSaved(data)
			if err != nil {
				t.Fatal(err)
			}
			var html bytes.Buffer
			if err := HTML(&html, report); err != nil {
				t.Fatal(err)
			}
			for label, v := range sample.counts {
				want := fmt.Sprintf(`data-review-count="%s">%d</`, label, v)
				if !strings.Contains(html.String(), want) {
					t.Errorf("missing review count %s=%d", label, v)
				}
			}
		})
	}
}

func TestReviewPairedClaimAndJudgmentEvidence(t *testing.T) {
	r := &analysis.AnalysisReport{SchemaVersion: 4, PresentationVersion: 7}
	run := &analysis.RunManifest{Profile: analysis.RunCoverageProfile, Producer: analysis.RunProducer{BinarySHA256: new("original-binary")}, Judgment: &analysis.Judgment{}}
	for i := range 3 {
		id := fmt.Sprintf("use-%d", i)
		f := analysis.Finding{ID: "finding:" + id, UseID: id, Status: "needs_review", RecordType: "analysis",
			BlockingEvidence: []analysis.BlockingReason{{Kind: "resolved-" + id, Detail: "old open-looking reason"}}}
		if i == 0 {
			f.GroupedUseIDs = []string{"use-1"}
		}
		if i == 1 {
			f.GroupedInto = "finding:use-0"
		}
		u := analysis.CandidateUse{ID: id, EntryID: fmt.Sprintf("entry-%d", i), Kind: "sql_query_candidate",
			Completeness: &analysis.Completeness{
				Blockers: []analysis.Gap{{Kind: "resolved-" + id}, {Kind: "active-" + id}},
				Coverage: []analysis.Gap{{Kind: "coverage-" + id}},
			},
			Gaps: []analysis.Gap{{Kind: "unclassified-" + id}},
			Assessment: analysis.Assessment{Status: "not_run", PathGroups: []analysis.PathGroupResult{{Group: 1, Status: "not_run", Reason: "path-cap-" + id}},
				EvidenceOmissions: []analysis.EvidenceOmission{{Kind: "omitted-" + id, Bytes: 24}}},
		}
		r.Uses = append(r.Uses, u)
		r.Findings = append(r.Findings, f)
		run.Claims = append(run.Claims, analysis.RunClaim{FindingID: f.ID, UseID: id,
			Blockers:         []analysis.ClaimGapRef{{Ledger: "completeness_blockers", Index: 1}},
			ResolvedGaps:     []analysis.ClaimGapRef{{Ledger: "completeness_blockers", Index: 0}},
			CoverageGaps:     []analysis.ClaimGapRef{{Ledger: "completeness_coverage", Index: 0}},
			UnclassifiedGaps: []analysis.ClaimGapRef{{Ledger: "use_gaps", Index: 0}},
		})
		run.Judgment.Uses = append(run.Judgment.Uses, analysis.JudgmentUse{UseID: id, Outcome: "skipped", Reason: new("skip-" + id)})
	}
	slices.Reverse(r.Uses)
	slices.Reverse(run.Claims)
	slices.Reverse(run.Judgment.Uses)
	var b bytes.Buffer
	if err := HTMLSaved(&b, r, run); err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{`data-review-producer-binary`, `data-review-renderer-binary`, `data-review-presentation="saved"`, "path-cap-use-1", "omitted-use-1", "skip-use-1", "skip-use-2"} {
		if !strings.Contains(b.String(), expected) {
			t.Errorf("paired view lost %q", expected)
		}
	}
	for i := range 3 {
		for _, group := range []string{"active", "resolved", "coverage", "unclassified"} {
			want := fmt.Sprintf(`data-claim-gap="%s"><code>%s-use-%d</code>`, group, group, i)
			if !strings.Contains(b.String(), want) {
				t.Errorf("wrong or absent claim partition %s", want)
			}
		}
	}
	if strings.Contains(b.String(), "<h4>Claim blockers</h4>") || strings.Contains(b.String(), "old open-looking reason") {
		t.Error("paired view presented superseded blockers from the findings fallback")
	}
}

type reviewCountingWriter struct {
	bytes.Buffer
	size int
}

func (w *reviewCountingWriter) Write(p []byte) (int, error) {
	n, err := w.Buffer.Write(p)
	w.size += n
	return n, err
}

func (w *reviewCountingWriter) WriteString(s string) (int, error) {
	n, err := w.Buffer.WriteString(s)
	w.size += n
	return n, err
}

func TestReviewBoundsRepeatedLookupLabels(t *testing.T) {
	long := strings.Repeat("long-metadata-", 5000)
	r := &analysis.AnalysisReport{SchemaVersion: 4, PresentationVersion: 7,
		Entries: []analysis.EntryPoint{testHTTPEntry(analysis.Route{ID: "entry", Method: "GET", PathPattern: "/" + long, Registration: analysis.Span{File: long, StartLine: 1}})},
	}
	for i := range 48 {
		id := fmt.Sprintf("use-%d", i)
		u := analysis.CandidateUse{ID: id, EntryID: "entry", InvocationContextID: fmt.Sprintf("invocation-%d", i), Kind: "sql_query_candidate",
			Sink: analysis.Evidence{Span: analysis.Span{File: long, StartLine: 9}}}
		f := analysis.Finding{ID: "finding:" + id, UseID: id, Status: "needs_review", RecordType: "analysis"}
		if i > 0 {
			f.GroupedInto = "finding:use-0"
			r.Findings[0].GroupedUseIDs = append(r.Findings[0].GroupedUseIDs, id)
		}
		r.Uses = append(r.Uses, u)
		r.Findings = append(r.Findings, f)
	}
	var output reviewCountingWriter
	if err := HTMLSaved(&output, r, nil); err != nil {
		t.Fatal(err)
	}
	if output.size != output.Len() {
		t.Fatal("writer byte accounting incomplete")
	}
	if output.size > len(long)*8+150000 {
		t.Errorf("repeated full-length lookup metadata inflated output to %d bytes", output.size)
	}
	for _, expected := range []string{long, "…", "finding:use-47", "use-47"} {
		if !strings.Contains(output.String(), expected) {
			t.Errorf("lookup or authoritative ID absent (length %d)", len(expected))
		}
	}
}

func TestReviewHistoricalPresentationMarked(t *testing.T) {
	r := &analysis.AnalysisReport{SchemaVersion: 3, PresentationVersion: 5}
	var html bytes.Buffer
	if err := HTML(&html, r); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(html.String(), `data-review-presentation="regenerated"`) || r.PresentationVersion != 5 {
		t.Fatal("historical presentation lacks a visible regeneration marker or was mutated")
	}
}

func TestReviewBoundsSharedCallableMetadata(t *testing.T) {
	name, kind := strings.Repeat("shared-callable-name-", 1400), strings.Repeat("shared-callable-kind-", 1400)
	call := analysis.Callable{ID: "callable:shared", Name: name, Definition: analysis.Evidence{Kind: kind, Span: analysis.Span{File: "shared.py", StartLine: 17}}}
	r := &analysis.AnalysisReport{SchemaVersion: 4, PresentationVersion: 7, Callables: []analysis.Callable{call}}
	for i := range 48 {
		entry := fmt.Sprintf("entry-%02d", i)
		r.Entries = append(r.Entries, testHTTPEntry(analysis.Route{ID: entry, Method: "GET", PathPattern: "/" + entry}))
		r.DispatchBindings = append(r.DispatchBindings, analysis.DispatchBinding{ID: "binding-" + entry, EntryID: entry, CallableID: call.ID})
	}
	var output reviewCountingWriter
	if err := HTMLSaved(&output, r, nil); err != nil {
		t.Fatal(err)
	}
	body := output.String()
	for _, full := range []string{name + " " + call.ID, kind} {
		if n := strings.Count(body, full); n != 1 {
			t.Errorf("full callable metadata occurs %d times, want one", n)
		}
	}
	t.Logf("48 entries sharing a callable rendered in %d bytes", output.size)
	if output.size > len(name)+len(kind)+230000 {
		t.Errorf("shared callable metadata inflated output to %d bytes", output.size)
	}
	if got := strings.Count(body, `<strong>Callable</strong>`); got != len(r.Entries) {
		t.Errorf("callable navigation retained for %d entries", got)
	}
}
