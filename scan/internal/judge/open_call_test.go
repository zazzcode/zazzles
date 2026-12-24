package judge

import (
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/pipeline"
	"github.com/zazzcode/zazzles/scan/internal/report"
	"os"
	"path/filepath"
	"testing"
)

func openExample(t *testing.T) analysis.CandidateUse {
	t.Helper()
	r := openReport(t)
	for _, u := range r.Uses {
		if u.OpenCall() {
			return u
		}
	}
	t.Fatal("missing open operation")
	return analysis.CandidateUse{}
}

func openReport(t *testing.T) *analysis.AnalysisReport {
	t.Helper()
	d := t.TempDir()
	code := "<?php\n$read = 'readfile';\n$name = $_GET['name'];\n$read($name);\n$read('notes.txt');\n"
	if err := os.WriteFile(filepath.Join(d, "page.php"), []byte(code), 0600); err != nil {
		t.Fatal(err)
	}
	r, err := pipeline.Analyze(d, "")
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestOpenOperationOutcomes(t *testing.T) {
	for answer, want := range map[string]string{"unsafe_flow": "confirmed_vulnerability", "no_flow": "needs_evidence", "unclear": "needs_evidence"} {
		r := openReport(t)
		count := 0
		for i, u := range r.Uses {
			if !u.OpenCall() {
				continue
			}
			count++
			if _, fixed := resolutionGate(u); fixed || u.Sink.Span.StartLine != 4 {
				t.Fatal("unexpected operation or fixed outcome", u.Sink)
			}
			a := analysis.Assessment{Status: "completed", Answers: map[string]string{analysispacks.OpenQuestion: answer}, QuestionVersion: protocolVersion(u)}
			applyPolicy(u, &a)
			if a.FindingStatus != want {
				t.Fatalf("%s: %s", answer, a.FindingStatus)
			}
			r.Uses[i].Assessment = a
			report.Enrich(r)
			if r.Findings[i].Status != want {
				t.Fatalf("%s: report %s", answer, r.Findings[i].Status)
			}
			if err := analysis.ValidateSaved(r); err != nil {
				t.Fatal(err)
			}
		}
		if count != 1 {
			t.Fatalf("got %d open operations", count)
		}
	}
}

func TestOperationRequiresCompleteSourceAndFixedOutcome(t *testing.T) {
	u := openExample(t)
	u.OperationSource = u.Completeness.Evidence[analysis.OpenCall]
	u.Completeness = &analysis.Completeness{Blockers: []analysis.Gap{{Kind: "callee_by_name", At: u.Sink.Span}}}
	analysispacks.Attach(&u)
	if _, fixed := resolutionGate(u); !fixed {
		t.Fatal("binding without source should stay held")
	}
	missing := u
	missing.Completeness = &analysis.Completeness{Blockers: append([]analysis.Gap{{Kind: "unknown_transfer", At: analysis.Span{File: "elsewhere", EndByte: 1}}}, u.Completeness.Blockers...)}
	selectOperation(&missing)
	if missing.OpenCall() {
		t.Fatal("opened with an unseen transfer")
	}
	limited := u
	limited.Completeness = &analysis.Completeness{Blockers: []analysis.Gap{{Kind: "work_limit", At: u.Sink.Span}}}
	selectOperation(&limited)
	if limited.OpenCall() {
		t.Fatal("a work limit needs additional evidence")
	}
	selectOperation(&u)
	if _, fixed := resolutionGate(u); fixed || !u.OpenCall() {
		t.Fatal("question could not settle a visible binding")
	}
	if u.Completeness.Blockers[0].Kind != "callee_by_name" {
		t.Fatal("lost the original limit")
	}
}
