package report

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestOutboundObservationGrouping(t *testing.T) {
	sink := analysis.Evidence{Kind: "outbound_http_candidate", Text: "fetch(target)", Span: analysis.Span{File: "lib/client.ts", StartLine: 8, StartByte: 42, EndByte: 55}, SHA256: "snapshot"}
	binding := analysis.Evidence{Kind: "sink_binding", Text: "fetch", Span: sink.Span, SHA256: sink.SHA256}
	operand := analysis.Evidence{Kind: "destination_operand", Text: "target", Span: analysis.Span{File: "lib/client.ts", StartLine: 8, StartByte: 48, EndByte: 54}, SHA256: sink.SHA256}
	source := analysis.Evidence{Kind: "environment_read", Text: "process.env.TARGET", Span: analysis.Span{File: "lib/client.ts", StartLine: 5, StartByte: 6, EndByte: 24}, SHA256: sink.SHA256}
	use := func(id, entry string) analysis.CandidateUse {
		return analysis.CandidateUse{
			ID: id, EntryID: entry, InvocationContextID: "invocation:" + id, Kind: sink.Kind, Sink: sink, Context: []analysis.Evidence{binding},
			Outbound: &analysis.OutboundFacts{DestinationOrigin: analysis.DestinationEnvironment, Operation: "fetch", ContractID: "fetch-url-v1",
				Provenance: &analysis.DestinationProvenance{Operand: operand, Origins: []analysis.DestinationPath{{Origin: analysis.DestinationEnvironment, Source: source}}}},
			Assessment: analysis.Assessment{Status: "not_run"},
		}
	}
	cases := []struct {
		name string
		edit func(*analysis.CandidateUse)
	}{
		{"origin", func(u *analysis.CandidateUse) {
			u.Outbound.DestinationOrigin = analysis.DestinationConstant
			u.Outbound.Provenance.Origins[0].Origin = analysis.DestinationConstant
		}},
		{"another source of same origin", func(u *analysis.CandidateUse) {
			u.Outbound.Provenance.Origins[0].Source.Span.StartByte++
		}},
		{"client binding", func(u *analysis.CandidateUse) {
			u.Context[0].Span.StartByte++
		}},
		{"operation", func(u *analysis.CandidateUse) {
			u.Outbound.Operation = "other"
		}},
		{"control", func(u *analysis.CandidateUse) {
			u.Outbound.Provenance.Origins[0].Transfers = []analysis.Evidence{{Kind: "branch_precondition", Span: source.Span}}
		}},
		{"destination blocker", func(u *analysis.CandidateUse) {
			u.Outbound.Provenance.Gaps = []analysis.Gap{{Kind: "unknown_control_effect", At: source.Span}}
		}},
		{"unknown provenance", func(u *analysis.CandidateUse) { u.Outbound.Provenance = nil }},
		{"unverified call", func(u *analysis.CandidateUse) { u.Context = nil }},
		{"another presented status", func(u *analysis.CandidateUse) {
			u.Assessment = analysis.Assessment{Status: "completed", FindingStatus: "not_applicable"}
		}},
	}
	sharedResult := 0
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := use("a", "first")
			b := use("b", "first")
			b.Gaps = []analysis.Gap{{Kind: "async_response_unresolved", At: sink.Span}}
			c := use("c", "second")
			c.Outbound.Provenance.Origins[0].Transfers = []analysis.Evidence{{Kind: "parameter_binding", Span: source.Span}}
			d := use("d", "second")
			tc.edit(&d)
			r := &analysis.AnalysisReport{Uses: []analysis.CandidateUse{a, b, c, d}}
			Enrich(r)
			for _, i := range []int{1, 2} {
				if r.Findings[i].GroupedInto != r.Findings[0].ID {
					t.Fatalf("equivalent use %s was not grouped", r.Uses[i].ID)
				}
			}
			if r.Findings[3].GroupedInto != "" || !strings.Contains(r.Findings[0].Summary, "3 equivalent observations from 2 distinct entries") {
				t.Fatalf("mixed evidence grouped or coverage miscounted: %+v", r.Findings)
			}
			if len(r.Findings[1].BlockingEvidence) != 0 {
				t.Fatalf("response limitation became a destination blocker: %+v", r.Findings[1].BlockingEvidence)
			}
			var html bytes.Buffer
			if err := HTML(&html, r); err != nil || !strings.Contains(html.String(), "3 equivalent observations from 2 distinct entries") {
				t.Fatalf("HTML missing observation counts: %v", err)
			}
			// SARIF gives one result for each problem: every record stands
			// in one result's members, with the records of its problem.
			sarif, err := json.Marshal(SARIF(r))
			var log struct {
				Runs []struct {
					Results []struct {
						Properties struct {
							Members []struct {
								UseID string `json:"useId"`
								Proof string `json:"outboundProof"`
							} `json:"scan.members"`
						} `json:"properties"`
					} `json:"results"`
				} `json:"runs"`
			}
			if err == nil {
				err = json.Unmarshal(sarif, &log)
			}
			resultOf, proofOf := map[string]int{}, map[string]string{}
			for n, res := range log.Runs[0].Results {
				for _, m := range res.Properties.Members {
					if _, seen := resultOf[m.UseID]; seen {
						t.Fatalf("use %s stands in two results", m.UseID)
					}
					resultOf[m.UseID], proofOf[m.UseID] = n, m.Proof
				}
			}
			// Each member carries its own outbound proof: the three
			// equivalent observations one, and d, a caller with another
			// proof, its own, also in the result it shares with c.
			if proofOf["a"] == "" || proofOf["b"] != proofOf["a"] || proofOf["c"] != proofOf["a"] || proofOf["d"] == proofOf["c"] {
				t.Fatalf("outbound proofs of the members: %v", proofOf)
			}
			if resultOf["d"] == resultOf["c"] {
				sharedResult++
			}
			homes, homesErr := analysis.BuildHomes(r)
			if err != nil || homesErr != nil || len(resultOf) != 4 {
				t.Fatalf("SARIF rows or membership missing: %v %v %v", err, homesErr, resultOf)
			}
			for i := range r.Uses {
				for j := range r.Uses {
					if (resultOf[r.Uses[i].ID] == resultOf[r.Uses[j].ID]) != (homes.ProblemOf[i] == homes.ProblemOf[j]) {
						t.Fatalf("uses %s and %s: results differ from problems %v", r.Uses[i].ID, r.Uses[j].ID, resultOf)
					}
				}
			}
			raw, err := json.Marshal(r)
			if err != nil {
				t.Fatal(err)
			}
			var saved struct {
				Uses     []analysis.CandidateUse `json:"uses"`
				Findings []analysis.Finding      `json:"findings"`
			}
			if err := json.Unmarshal(raw, &saved); err != nil {
				t.Fatal(err)
			}
			if len(saved.Uses) != 4 || saved.Uses[1].ID != "b" || saved.Uses[1].InvocationContextID != "invocation:b" ||
				len(saved.Uses[1].Gaps) != 1 || saved.Uses[1].Gaps[0].Kind != "async_response_unresolved" ||
				len(saved.Findings[0].GroupedUseIDs) != 2 {
				t.Fatal("JSON lost an outbound member or its response evidence")
			}
		})
	}
	// d and c, of one entry at one operation, are one problem; the check
	// above then reads two proofs in one result.
	if sharedResult != len(cases) {
		t.Fatal("no case puts a caller with another proof in the result of the others")
	}
}
