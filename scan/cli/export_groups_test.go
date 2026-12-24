package cli

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/report"
)

func TestSavedReportGroupEligibility(t *testing.T) {
	catalog, err := os.ReadFile("../testdata/saved-reports/python-insecure-app/findings.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name     string
		outbound bool
		change   func(*analysis.CandidateUse)
	}{
		{name: "matching log group"},
		{name: "matching outbound group", outbound: true},
		{name: "different status", change: func(u *analysis.CandidateUse) {
			u.Assessment.FindingStatus = "needs_evidence"
			u.Gaps = []analysis.Gap{{Kind: "log_protocol_credential", Detail: "synthetic intact credential", At: u.Sink.Span}}
		}},
		{name: "different kind", change: func(u *analysis.CandidateUse) {
			u.Kind = "command_execution_candidate"
			u.Command = &analysis.CommandFacts{Operation: "synthetic command"}
			u.Sink.Kind = u.Kind
		}},
		{name: "different configured log form", change: func(u *analysis.CandidateUse) {
			source := u.Sink
			source.Kind = analysis.ConfigurationSource
			u.Dependencies = []analysis.Dependency{{Source: source, SinkSlot: analysis.ConfiguredUnknownContent, Transfers: []analysis.Evidence{}}}
		}},
		{name: "different sink file", change: func(u *analysis.CandidateUse) {
			u.Sink.Span.File = "auxiliary.py"
		}},
		{name: "different sink range", change: func(u *analysis.CandidateUse) {
			u.Sink.Span.StartByte++
		}},
		{name: "different outbound proof", outbound: true, change: func(u *analysis.CandidateUse) {
			u.Outbound.Provenance.Origins[0].Source.Span.StartByte++
		}},
		{name: "missing outbound proof", outbound: true, change: func(u *analysis.CandidateUse) {
			u.Outbound.Provenance = nil
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var r analysis.AnalysisReport
			if err := json.Unmarshal(catalog, &r); err != nil {
				t.Fatal(err)
			}
			r.Root = t.TempDir() + "/absent"
			example := r.Uses[0]
			r.Uses = make([]analysis.CandidateUse, 2)
			for i, id := range []string{"representative-use", "member-use"} {
				r.Uses[i] = savedGroupFixtureUse(id, example, tc.outbound)
			}
			if tc.change != nil {
				tc.change(&r.Uses[1])
			}
			report.Enrich(&r)
			representative, member := &r.Findings[0], &r.Findings[1]
			if tc.change == nil {
				if member.GroupedInto != representative.ID || len(representative.GroupedUseIDs) != 1 {
					t.Fatal("equivalent fixture did not form a reciprocal group")
				}
				checkSavedExports(t, marshalSavedGroupFixture(t, &r), true)
				return
			}

			if member.GroupedInto != "" || len(representative.GroupedUseIDs) != 0 {
				t.Fatal("fixture mutation did not make the pair incompatible")
			}
			t.Run("ungrouped control", func(t *testing.T) {
				checkSavedExports(t, marshalSavedGroupFixture(t, &r), true)
			})
			// Both pointers agree. Validation must still check fold eligibility.
			representative.GroupedUseIDs = []string{member.UseID}
			member.GroupedInto = representative.ID
			checkSavedExports(t, marshalSavedGroupFixture(t, &r), false)
		})
	}
	t.Run("original OopsSec Store", func(t *testing.T) {
		raw, err := os.ReadFile("../testdata/saved-reports/oss-oopssec-store/findings.json")
		if err != nil {
			t.Fatal(err)
		}
		checkSavedExports(t, raw, false)
	})
}

func savedGroupFixtureUse(id string, example analysis.CandidateUse, outbound bool) analysis.CandidateUse {
	u := analysis.CandidateUse{
		ID: id, EntryID: example.EntryID, InvocationContextID: example.InvocationContextID,
		Kind: "log_sink_candidate", Sink: example.Sink, Assessment: analysis.Assessment{Status: "not_run"},
		Dependencies: []analysis.Dependency{}, Context: []analysis.Evidence{}, Gaps: []analysis.Gap{},
	}
	if outbound {
		u.Kind = "outbound_http_candidate"
		binding, operand, source := u.Sink, u.Sink, u.Sink
		binding.Kind = "sink_binding"
		operand.Kind = "destination_operand"
		source.Kind = "environment_read"
		u.Outbound = &analysis.OutboundFacts{
			DestinationOrigin: analysis.DestinationEnvironment, Operation: "fetch", ContractID: "synthetic-client",
			Provenance: &analysis.DestinationProvenance{
				Binding: []analysis.Evidence{binding}, Operand: operand,
				Origins: []analysis.DestinationPath{{Origin: analysis.DestinationEnvironment, Source: source}},
			},
		}
	}
	u.Sink.Kind = u.Kind
	u.Sink.Text = "synthetic operation"
	return u
}

func marshalSavedGroupFixture(t *testing.T, r *analysis.AnalysisReport) []byte {
	t.Helper()
	raw, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestSavedOutboundProofEnums(t *testing.T) {
	catalog, err := os.ReadFile("../testdata/saved-reports/python-insecure-app/findings.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		edit func(*analysis.OutboundFacts)
	}{
		{"undeclared origin", func(o *analysis.OutboundFacts) { o.DestinationOrigin = "private-canary" }},
		{"undeclared provenance origin", func(o *analysis.OutboundFacts) { o.Provenance.Origins[0].Origin = "private-canary" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var r analysis.AnalysisReport
			if err := json.Unmarshal(catalog, &r); err != nil {
				t.Fatal(err)
			}
			example := r.Uses[0]
			r.Uses = []analysis.CandidateUse{savedGroupFixtureUse("a", example, true), savedGroupFixtureUse("b", example, true)}
			for i := range r.Uses {
				tc.edit(r.Uses[i].Outbound)
			}
			report.Enrich(&r)
			if len(r.Findings[0].GroupedUseIDs) != 1 {
				t.Fatal("baseline proof key does not form a group")
			}
			checkSavedExports(t, marshalSavedGroupFixture(t, &r), false)
		})
	}
}

func TestSavedRegeneratedLogProtection(t *testing.T) {
	catalog, err := os.ReadFile("../testdata/saved-reports/python-insecure-app/findings.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, valid := range []bool{true, false} {
		name := "missing source"
		if valid {
			name = "supported source"
		}
		t.Run(name, func(t *testing.T) {
			var r analysis.AnalysisReport
			if err := json.Unmarshal(catalog, &r); err != nil {
				t.Fatal(err)
			}
			u := savedGroupFixtureUse("log-use", r.Uses[0], false)
			u.Gaps = []analysis.Gap{{Kind: "log_non_content_only", At: u.Sink.Span}}
			if valid {
				u.Dependencies = []analysis.Dependency{{Source: u.Sink}}
			}
			r.Uses = []analysis.CandidateUse{u}
			report.Enrich(&r)
			if r.Findings[0].Status != "protected_for_claim" {
				t.Fatal("fixture does not regenerate protection")
			}
			r.Findings[0].Status = "needs_review"
			r.Findings[0].RecordType = "analysis"
			// The saved strategy follows the edited status, as a writer's would.
			strategy := report.StrategyFor(u, "needs_review")
			r.Findings[0].Strategy = &strategy
			// So does the answer of its check.
			analysis.SetProtectionAnswers(&r)
			input := marshalSavedGroupFixture(t, &r)
			if _, err := analysis.ReadSaved(input); (err == nil) != valid {
				t.Errorf("reader accepted=%t, want %t (%v)", err == nil, valid, err)
			}
			checkSavedExports(t, input, valid)
		})
	}
}
