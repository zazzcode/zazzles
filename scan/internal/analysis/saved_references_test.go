package analysis_test

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestSavedReportReferences(t *testing.T) {
	file, err := os.ReadFile("../../testdata/saved-reports/vuln-symfony/findings.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture analysis.AnalysisReport
	if err := json.Unmarshal(file, &fixture); err != nil {
		t.Fatal(err)
	}
	var linked []analysis.Finding
	for _, f := range fixture.Findings {
		if len(f.LinkedUseIDs) == 1 && f.GroupedInto == "" && len(f.GroupedUseIDs) == 0 && len(f.RelatedFindings) == 0 {
			linked = append(linked, f)
			for _, other := range fixture.Findings {
				if other.UseID == f.LinkedUseIDs[0] {
					linked = append(linked, other)
					break
				}
			}
			break
		}
	}
	if len(linked) != 2 || len(linked[1].RelatedFindings) != 0 || len(linked[1].GroupedUseIDs) != 0 || linked[1].GroupedInto != "" {
		t.Fatal("sample no longer supplies the two independent claim records")
	}
	fixture.Findings = linked
	uses := fixture.Uses
	fixture.Uses = nil
	for _, f := range linked {
		for _, u := range uses {
			if u.ID == f.UseID {
				fixture.Uses = append(fixture.Uses, u)
			}
		}
	}
	data, err := json.Marshal(&fixture)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		path string
		edit func(*analysis.AnalysisReport)
	}{
		{"baseline", "", func(_ *analysis.AnalysisReport) {}},
		{"shuffled opaque IDs", "", func(r *analysis.AnalysisReport) {
			r.Findings[1].ID = "opaque-a"
			r.Findings[0].ID = "opaque-b"
			r.Findings[0], r.Findings[1] = r.Findings[1], r.Findings[0]
		}},
		{"wrong reverse namespace", "linked_use_ids", func(r *analysis.AnalysisReport) { r.Findings[1].LinkedUseIDs[0] = r.Findings[0].ID }},
		{"missing reverse claim", "linked_use_ids", func(r *analysis.AnalysisReport) { r.Findings[1].LinkedUseIDs = nil }},
		{"invalid operation claim", "linked_use_ids", func(r *analysis.AnalysisReport) {
			r.Uses[1].Sink.Span.StartByte++
		}},
		{"unknown linked claim kind", "linked_use_ids", func(r *analysis.AnalysisReport) {
			r.Uses[0].Kind = "opaque_candidate"
			r.Uses[0].Assessment = analysis.Assessment{Status: "not_run"}
			r.Findings[0].AssessmentState = "not_run"
			r.Findings[0].Status = "needs_review"
			r.Findings[0].RecordType = "analysis"
		}},
		{"mismatched typed claim", "linked_use_ids", func(r *analysis.AnalysisReport) {
			r.Uses[0].Pollution = &analysis.PollutionFacts{}
		}},
		{"group cycle", "grouped_into", func(r *analysis.AnalysisReport) {
			r.Findings[1].GroupedInto = r.Findings[0].ID
			r.Findings[0].GroupedInto = r.Findings[1].ID
		}},
		{"missing reverse group", "grouped_into", func(r *analysis.AnalysisReport) { r.Findings[1].GroupedInto = r.Findings[0].ID }},
		{"last grouped use crosses namespace", "grouped_use_ids", func(r *analysis.AnalysisReport) {
			r.Findings[1].GroupedInto = r.Findings[0].ID
			r.Findings[0].GroupedUseIDs = []string{r.Findings[1].UseID, r.Findings[1].ID}
		}},
		{"false protection", "status", func(r *analysis.AnalysisReport) {
			r.Findings[1].Status, r.Findings[1].RecordType = "protected_for_claim", "protection"
			r.Findings[1].AssessmentState = "failed"
			r.Uses[1].Assessment = analysis.Assessment{Status: "failed"}
		}},
		{"reuse cycle", "deduplicated_from", func(r *analysis.AnalysisReport) {
			r.Uses[0].Assessment.DeduplicatedFrom = r.Uses[1].ID
			r.Uses[1].Assessment.DeduplicatedFrom = r.Uses[0].ID
		}},
		{"wrong digest", "sha256", func(r *analysis.AnalysisReport) {
			r.Uses[1].Sink.SHA256 = strings.Repeat("b", 64)
		}},
		{"invalid span", "span", func(r *analysis.AnalysisReport) {
			r.Uses[0].Sink.Span.StartLine = r.Uses[0].Sink.Span.EndLine + 1
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var r analysis.AnalysisReport
			if err := json.Unmarshal(data, &r); err != nil {
				t.Fatal(err)
			}
			tc.edit(&r)
			input, err := json.Marshal(&r)
			if err != nil {
				t.Fatal(err)
			}
			_, err = analysis.ReadSaved(input)
			if tc.path == "" && err != nil || tc.path != "" && (err == nil || !strings.Contains(err.Error(), tc.path)) {
				t.Fatalf("expected diagnostic path %q, got %v", tc.path, err)
			}
		})
	}
}

func TestSavedWireBounds(t *testing.T) {
	const prefix = `{"schema_version":4,"presentation_version":7,"uses":[]`
	const synthetic = prefix + `,"findings":[{"id":"f","use_id":"u","entry_id":"e","invocation_context_id":"i","record_type":"analysis","status":"needs_review","assessment_state":"not_run","grouped_use_ids":[`
	const suffix = `"u"]}]}`
	for _, tc := range []struct {
		name, input, path string
	}{
		{"nonempty opaque metadata", prefix + `,"opaque":{"USES":[{"private-canary":{"span":null}}],"practice":0,"source_schema_version":99}}`, ""},
		{"keys no build writes are unknown keys", prefix + `,"practice":[],"client_entries":null}`, ""},
		{"duplicate escaped key", prefix + `,"ext":{"private-canary":0,"private-\u0063anary":1}}`, "duplicate"},
		{"invalid UTF-8", prefix + `,"ext":"` + string([]byte{0xff}) + `"}`, "Unicode"},
		{"unpaired surrogate", prefix + `,"ext":"\ud800"}`, "Unicode"},
		{"paired surrogate", prefix + `,"ext":"\ud800\udc00"}`, ""},
		{"duplicate discriminator downgrade", prefix + `,"schema_vers\u0069on":3}`, "schema_version"},
		{"long s alias", prefix + `,"ſchema_version":3}`, "schema_version"},
		{"alias uses", prefix + `,"USES":[]}`, "uses"},
		{"explicit findings null", prefix + `,"findings":null}`, "findings"},
		{"omitted findings with zero uses", prefix + `}`, ""},
		{"explicit empty findings", prefix + `,"findings":[]}`, ""},
		{"depth boundary", prefix + `,"meta":` + strings.Repeat("[", 79) + "0" + strings.Repeat("]", 79) + "}", ""},
		{"depth exceeds", prefix + `,"meta":` + strings.Repeat("[", 80) + "0" + strings.Repeat("]", 80) + "}", "depth"},
		{"count boundary", synthetic + strings.Repeat(`"u",`, 999998) + suffix, "one finding per use"},
		{"count exceeds", synthetic + strings.Repeat(`"u",`, 999999) + suffix, "indexed"},
		{"depth of another version", `{"schema_version":3,"uses":[],"meta":` + strings.Repeat("[", 80) + "0" + strings.Repeat("]", 80) + "}", "this report has schema_version 3"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := analysis.ReadSaved([]byte(tc.input))
			if tc.path == "" && err != nil || tc.path != "" && (err == nil || !strings.Contains(err.Error(), tc.path) || bytes.Contains([]byte(err.Error()), []byte("private-canary"))) {
				t.Fatalf("expected diagnostic path %q, got %v", tc.path, err)
			}
		})
	}
}

func TestSavedDirectionalRelated(t *testing.T) {
	data, err := os.ReadFile("../../testdata/saved-reports/vuln-symfony/findings.json")
	if err != nil {
		t.Fatal(err)
	}
	r, err := analysis.ReadSaved(data)
	if err != nil {
		t.Fatal(err)
	}
	byUse := make(map[string]*analysis.Finding, len(r.Findings))
	for i := range r.Findings {
		byUse[r.Findings[i].UseID] = &r.Findings[i]
	}
	removed, kept := 0, 0
	for _, u := range r.Uses {
		f := byUse[u.ID]
		if u.Kind == "ssrf_candidate" {
			removed += len(f.RelatedFindings)
			f.RelatedFindings = nil
		} else {
			kept += len(f.RelatedFindings)
		}
	}
	if removed == 0 || kept == 0 {
		t.Fatal("expected opposite directed edges in fixture")
	}
	data, err = json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := analysis.ReadSaved(data); err != nil {
		t.Fatalf("reader rejected directional related finding links: %v", err)
	}
	for _, edit := range []struct {
		name  string
		value func(string) string
	}{
		{"duplicate SSRF use", func(id string) string { return id }},
		{"dangling SSRF use", func(_ string) string { return "private-canary" }},
	} {
		t.Run(edit.name, func(t *testing.T) {
			got, err := analysis.ReadSaved(data)
			if err != nil {
				t.Fatal(err)
			}
			for i := range got.Uses {
				auth := got.Uses[i].Authorization
				if auth != nil && len(auth.ServerSideRequests) > 0 {
					auth.ServerSideRequests = append(auth.ServerSideRequests, edit.value(auth.ServerSideRequests[0]))
					if err := analysis.ValidateSaved(got); err == nil || !strings.Contains(err.Error(), "server_side_requests") || strings.Contains(err.Error(), "private-canary") {
						t.Fatalf("missing sanitized server-side use diagnostic: %v", err)
					}
					return
				}
			}
			t.Fatal("no typed server-side use in fixture")
		})
	}
}

func TestSavedProtectionEvidence(t *testing.T) {
	raw, err := os.ReadFile("../../testdata/saved-reports/vuln-symfony/findings.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, edit := range []struct {
		name   string
		mutate func(*analysis.CandidateUse)
	}{
		{"unsupported required role", func(u *analysis.CandidateUse) {
			role := u.Completeness.Required[0]
			u.Completeness.Evidence[role] = []analysis.Evidence{{Kind: "unavailable"}}
		}},
		{"incompatible completeness claim", func(u *analysis.CandidateUse) { u.Completeness.ClaimKind = "unrelated" }},
		{"contradictory logging evidence", func(u *analysis.CandidateUse) {
			u.Kind = "log_sink_candidate"
			u.Assessment = analysis.Assessment{Status: "not_run"}
			u.Completeness = nil
			u.Dependencies = []analysis.Dependency{{Source: u.Sink}}
			u.Gaps = []analysis.Gap{{Kind: "log_non_content_only"}, {Kind: "log_protocol_credential"}}
		}},
	} {
		t.Run(edit.name, func(t *testing.T) {
			r, err := analysis.ReadSaved(raw)
			if err != nil {
				t.Fatal(err)
			}
			for i := range r.Findings {
				f := &r.Findings[i]
				if f.Status != "protected_for_claim" {
					continue
				}
				for j := range r.Uses {
					u := &r.Uses[j]
					if u.ID != f.UseID {
						continue
					}
					edit.mutate(u)
					f.AssessmentState = u.Assessment.Status
					if err := analysis.ValidateSaved(r); err == nil || !strings.Contains(err.Error(), "status") {
						t.Fatalf("missing protection diagnostic: %v", err)
					}
					return
				}
			}
			t.Fatal("no protected use in fixture")
		})
	}
}
