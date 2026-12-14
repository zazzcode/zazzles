package codescan

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVerificationCaptureAndResponseLimits(t *testing.T) {
	captured := comparisonFixtureCapture(t, "before")
	base := Request{
		Schema: Schema, Mode: "bind", BundleDir: filepath.Join(t.TempDir(), "bundle"), Repository: filepath.Join(t.TempDir(), "repository"),
		RepositoryID: str(captured.pin.RepositoryID), Revision: str(captured.pin.Revision), Tree: str(captured.pin.Tree),
		FindingsSHA256: captured.pin.FindingsSHA256, ManifestSHA256: str(captured.pin.ManifestSHA256), ScannerSHA256: str(captured.pin.ScannerSHA256),
		ScopeSHA256: str(captured.pin.ScopeSHA256), InputsSHA256: str(captured.pin.InputsSHA256), ObjectiveSHA256: str(captured.pin.ObjectiveSHA256),
		ExpectedScope: &captured.manifest.Scope.Applied,
	}
	req := VerificationRequest{Schema: VerificationSchema, Mode: "final", RepositoryID: base.RepositoryID}
	file := filepath.Join(t.TempDir(), "verify.json")
	for i := 0; i <= maxCaptures; i++ {
		bind := base
		bind.RunID = fmt.Sprintf("bounded-run-%d", i)
		req.Captures = append(req.Captures, bind)
	}
	over := req.Captures
	for _, limit := range []int{maxCaptures, maxCaptures + 1} {
		req.Captures = over[:limit]
		raw, err := canonical(req)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, raw, 0600); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		code, err := RunVerification(file, &out)
		if limit == maxCaptures {
			if code != 2 || err != nil || out.Len() == 0 {
				t.Fatalf("capture limit did not admit diagnostic: %d, %v", code, err)
			}
		} else if code != 1 || err == nil || !strings.Contains(err.Error(), "size_limit") || out.Len() != 0 {
			t.Fatalf("one-over capture limit leaked a response: %d, %v, %d bytes", code, err, out.Len())
		}
	}
	response := newVerification("final")
	response.History = append(response.History, WorkHistory{WorkID: "original", Observations: []HistoryObservation{historyObservation("A", captured.pin)}})
	full, err := encodeVerification(response, maxResponse)
	if err != nil {
		t.Fatal(err)
	}
	equal, err := encodeVerification(response, len(full))
	if err != nil || !bytes.Equal(full, equal) {
		t.Fatalf("exact-fit response including LF did not fit: %v", err)
	}
	partial, err := encodeVerification(response, len(full)-1)
	if err == nil || !strings.Contains(err.Error(), "size_limit") || len(partial) != 0 {
		t.Fatalf("one-over byte response was not atomic: %v", err)
	}
}

func TestVerificationHistoryEdgeLimit(t *testing.T) {
	row := ComparisonRow{WorkID: "original", CandidateIDs: []string{"candidate"}}
	pair := testHistoryComparison("pair", []ComparisonRow{row}, Item{FindingID: "candidate"})
	for _, remaining := range []int{2, 1} {
		h := verificationChain{budget: &budget{references: maxReferences - remaining}}
		obs := historyObservation("after", Pins{})
		err := h.addObservationEdges(&obs, historyRelation{row, pair, 0}, map[string]bool{})
		if remaining == 2 {
			if err != nil || len(obs.CandidateIDs) != 1 || len(obs.ReverseLinks) != 1 || h.budget.references != maxReferences {
				t.Fatalf("exact-fit edge did not preserve candidate and reverse link: %+v, %v", obs, err)
			}
		} else if err == nil || !strings.Contains(err.Error(), "size_limit") || len(obs.CandidateIDs) != 0 || len(obs.ReverseLinks) != 0 {
			t.Fatalf("one-over returned partial edge: %+v, %v", obs, err)
		}
	}
}

func TestVerificationChangeReadiness(t *testing.T) {
	work := func(id, state, action string, start int) trackedScanWork {
		return trackedScanWork{history: WorkHistory{WorkID: id, State: state, Observations: []HistoryObservation{{State: state}}},
			original: Item{Action: action}, start: start, seenRegression: state == "regressed"}
	}
	cases := []struct {
		name                     string
		measured                 bool
		work                     []trackedScanWork
		want                     string
		new, regressed, accepted int
	}{
		{"measured zero", true, nil, "no_findings_in_scope", 0, 0, 0},
		{"unmeasured zero", false, nil, "held", 0, 0, 0},
		{"zero to new", true, []trackedScanWork{work("addition", "open", "repair", 1)}, "held", 1, 0, 0},
		{"accepted and newly observed", true, []trackedScanWork{work("existing", "accepted", "repair", 0), work("addition", "open", "repair", 1)}, "held", 1, 0, 1},
		{"evaluator drift", false, []trackedScanWork{work("observation", "held", "repair", 1)}, "held", 1, 0, 0},
		{"protection lost", true, []trackedScanWork{work("existing", "regressed", "preserve", 0)}, "held", 0, 1, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newVerification("change")
			r.Workflow = "source_only"
			h := verificationChain{req: VerificationRequest{Mode: "change"}, work: tc.work, result: &r,
				captures: []boundCapture{{}, {}}, final: &verificationCompared{Comparison: Comparison{MeasuredCoverage: tc.measured}}}
			if err := h.finish(nil, nil); err != nil {
				t.Fatal(err)
			}
			if r.Source.State != tc.want || r.Combined.State != "unavailable" || len(r.New) != tc.new || len(r.Regressed) != tc.regressed || r.RepairsAccepted != tc.accepted {
				t.Fatalf("wrong change readiness: %+v", r)
			}
		})
	}
}

func TestVerificationCaptureTokenLimitPrecedesTypedDecode(t *testing.T) {
	file := filepath.Join(t.TempDir(), "verify.json")
	for _, count := range []int{maxCaptures, maxCaptures + 1, 100000} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			raw := []byte(`{"captures":[` + strings.Repeat("0,", count-1) + "0]}")
			if err := os.WriteFile(file, raw, 0600); err != nil {
				t.Fatal(err)
			}
			b := new(budget)
			_, err := readVerificationRequest(file, b)
			prefix := "invalid_schema:"
			if count > maxCaptures {
				prefix = "size_limit: verification capture chain"
			}
			if err == nil || !strings.HasPrefix(err.Error(), prefix) || b.references > maxCaptures {
				t.Fatalf("capture count %d charged %d and returned %v, want %q", count, b.references, err, prefix)
			}
		})
	}
}
