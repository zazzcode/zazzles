package report

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestSARIFStatusAndRouteEvidence(t *testing.T) {
	for _, tt := range []struct{ status, kind, level string }{{"supported_potential", "review", "note"}, {"protected_for_claim", "pass", "none"}, {"needs_evidence", "review", "note"}} {
		t.Run(tt.status, func(t *testing.T) {
			e := analysis.Evidence{Kind: "input_source", Text: "req.body.email", Span: analysis.Span{File: "routes/session handler.ts", StartLine: 4, EndLine: 4, StartByte: 10, EndByte: 24}, SHA256: "snapshot"}
			use := analysis.CandidateUse{ID: "use", EntryID: "r", Check: &analysis.Check{ID: "email-sql", Method: "POST", Path: "/session", Kind: "sql_query", Fields: []string{"email"}}, Sink: e, Dependencies: []analysis.Dependency{{Source: e, Transfers: []analysis.Evidence{}}}, Context: []analysis.Evidence{e, e}, Assessment: analysis.Assessment{Status: "completed", FindingStatus: tt.status, Protection: "insufficient"}, Completeness: &analysis.Completeness{Evidence: map[string][]analysis.Evidence{"sink_binding": {e}}}}
			report := &analysis.AnalysisReport{Entries: []analysis.EntryPoint{testHTTPEntry(analysis.Route{ID: "r", Method: "POST", PathPattern: "/session", Registration: e.Span})}, Uses: []analysis.CandidateUse{use}, Files: []analysis.Evidence{}}
			doc := SARIF(report)
			runs := doc["runs"].([]any)
			run := runs[0].(map[string]any)
			result := run["results"].([]any)[0].(map[string]any)
			if result["kind"] != tt.kind || result["level"] != tt.level {
				t.Fatalf("result=%+v", result)
			}
			if _, ok := result["fixes"]; ok {
				t.Fatal("illustrative example was mislabeled as an edit")
			}
			if _, ok := result["codeFlows"]; !ok {
				t.Fatal("source-to-use evidence missing")
			}
			if len(result["relatedLocations"].([]any)) != 1 {
				t.Fatal("duplicate related locations")
			}
			data, _ := json.Marshal(doc)
			if !bytes.Contains(data, []byte("session%20handler.ts")) || !bytes.Contains(data, []byte("POST /session")) || !bytes.Contains(data, []byte("example_status")) {
				t.Fatalf("missing route/escaped source/example status: %s", data)
			}
		})
	}
}

func TestSARIFPreservesIncompleteAssessments(t *testing.T) {
	for _, status := range []string{"not_run", "failed"} {
		report := &analysis.AnalysisReport{Uses: []analysis.CandidateUse{{Kind: "sql_query_candidate", Assessment: analysis.Assessment{Status: status}}}, Gaps: []analysis.Gap{}, Files: []analysis.Evidence{}}
		doc := SARIF(report)
		run := doc["runs"].([]any)[0].(map[string]any)
		result := run["results"].([]any)[0].(map[string]any)
		if result["kind"] != "review" {
			t.Fatal("incomplete result was called safe or a vulnerability")
		}
		inv := run["invocations"].([]any)[0].(map[string]any)
		if len(inv["toolExecutionNotifications"].([]any)) != 1 {
			t.Fatal("assessment omission hidden")
		}
	}
}

func TestSARIFDoesNotInventRegistrationValueFlow(t *testing.T) {
	use := analysis.CandidateUse{Kind: "account_creation_candidate", Check: &analysis.Check{Method: "POST", Path: "/accounts", Kind: "account_creation"}, Assessment: analysis.Assessment{Status: "completed", FindingStatus: "supported_potential"}}
	run := SARIF(&analysis.AnalysisReport{Uses: []analysis.CandidateUse{use}})["runs"].([]any)[0].(map[string]any)
	result := run["results"].([]any)[0].(map[string]any)
	if _, ok := result["codeFlows"]; ok {
		t.Fatal("fabricated a value-flow path for a modeled persistence mapping")
	}
}

// TestSARIFRule5Cards is 07.12 for the texts of a card: in the capture of readers/functions two
// routes reach lookup(), each of its two operations by one of them. Each problem is a result on
// the one card, and its related location gives the operation's own count beside that of the
// function. The terminal line says of the function, not of the places, that several reach it.
func TestSARIFRule5Cards(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "cli", "testdata", "registrations", "capture", "functions", "findings.json"))
	if err != nil {
		t.Fatal(err)
	}
	r, err := analysis.ReadSaved(raw)
	if err != nil {
		t.Fatal(err)
	}
	p, err := PrepareSaved(r)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(SARIFPrepared(p))
	if err != nil {
		t.Fatal(err)
	}
	var log struct {
		Runs []struct {
			Results []struct {
				Properties       map[string]any
				RelatedLocations []struct {
					Message    struct{ Text string }
					Properties map[string]string
				}
			}
		}
	}
	if err := json.Unmarshal(encoded, &log); err != nil {
		t.Fatal(err)
	}
	var texts []string
	for _, result := range log.Runs[0].Results {
		for _, loc := range result.RelatedLocations {
			if loc.Properties["scan.sharedPlaceId"] == "" {
				continue
			}
			texts = append(texts, loc.Message.Text)
			if result.Properties["scan.home"] != "shared" || result.Properties["scan.cardId"] != r.SharedCode.Cards[0].ID {
				t.Errorf("a result with a shared place is at %v, card %v", result.Properties["scan.home"], result.Properties["scan.cardId"])
			}
		}
	}
	const place = "Shared code: operation, reached by 1 of the 2 entries that reach its function, vulnerable=0 exposed=0 poor-practice=0"
	if !slices.Equal(texts, []string{place, place}) {
		t.Errorf("related locations %q, want two of %q", texts, place)
	}
	var line strings.Builder
	SharedCodeConsoleLinePrepared(&line, p)
	if want := "scan: shared code and middleware: 2 places on 1 card, one card for each function that 2+ entries reach, hold 2 problems to check "; !strings.HasPrefix(line.String(), want) {
		t.Errorf("terminal line %q, want it to begin %q", line.String(), want)
	}
}
