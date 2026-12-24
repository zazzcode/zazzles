package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestSavedProtectionConsistency(t *testing.T) {
	for sample, vectors := range map[string][]struct {
		name  string
		index int
		valid bool
		edit  func(map[string]any, map[string]any)
	}{
		"juice-shop": {
			{"NoSQL protocol without the document contract", 178, false, func(u, _ map[string]any) {
				a := savedAnswers(u)
				a["guard_coverage"] = "no"
				a["request_control"] = "data_only"
				a["operation"] = "database_query"
				savedObject(u, "assessment")["question_version"] = "document-operation-v2"
			}},
			{"document contract without the document protocol", 178, false, func(u, _ map[string]any) {
				savedObject(u, "api_model")["id"] = "mongodb-document-query-v1"
			}},
			{"document protocol missing operation", 178, false, func(u, _ map[string]any) {
				a := savedAnswers(u)
				a["request_control"] = "data_only"
				savedObject(u, "api_model")["id"] = "mongodb-document-query-v1"
				savedObject(u, "assessment")["question_version"] = "document-operation-v2"
			}},
			{"document protocol with matching operation and contract", 178, true, func(u, _ map[string]any) {
				a := savedAnswers(u)
				a["request_control"] = "data_only"
				a["operation"] = "database_query"
				savedObject(u, "api_model")["id"] = "mongodb-document-query-v1"
				savedObject(u, "assessment")["question_version"] = "document-operation-v2"
			}},
			{"document protocol v3 with matching operation and contract", 178, true, func(u, _ map[string]any) {
				a := savedAnswers(u)
				a["request_control"] = "data_only"
				a["operation"] = "database_query"
				savedObject(u, "api_model")["id"] = "mongodb-document-query-v1"
				savedObject(u, "assessment")["question_version"] = "document-operation-v3"
			}},
			{"document protocol v3 missing operation", 178, false, func(u, _ map[string]any) {
				a := savedAnswers(u)
				a["request_control"] = "data_only"
				savedObject(u, "api_model")["id"] = "mongodb-document-query-v1"
				savedObject(u, "assessment")["question_version"] = "document-operation-v3"
			}},
			{"NoSQL protocol v3 without the document contract", 178, false, func(u, _ map[string]any) {
				a := savedAnswers(u)
				a["guard_coverage"] = "no"
				a["request_control"] = "data_only"
				a["operation"] = "database_query"
				savedObject(u, "assessment")["question_version"] = "document-operation-v3"
			}},
			{"authorization guard missing", 289, false, func(u, _ map[string]any) { delete(savedObject(u, "authorization"), "guards") }},
			{"authorization guard denied by answer", 289, false, func(u, _ map[string]any) { savedAnswers(u)["guard_adequacy"] = "none" }},
			{"NoSQL coverage cannot borrow operation answers", 178, false, func(u, _ map[string]any) {
				a := savedAnswers(u)
				a["guard_coverage"] = "no"
				a["request_control"] = "data_only"
			}},
		},
		"vuln-nextjs/reports/prototype-pollution": {
			{"registration cited as key guard", 11, false, func(u, _ map[string]any) { savedFirst(savedObject(u, "pollution"), "paths")["controls"] = []int{0} }},
		},
		"vuln-nextjs": {
			{"missing mandatory SSRF operand role", 33, false, func(u, _ map[string]any) {
				c := savedObject(u, "completeness")
				delete(savedObject(c, "evidence"), "destination_operand")
				c["required"] = []string{"input_source"}
			}},
			{"different SSRF API contract", 33, false, func(u, _ map[string]any) { savedObject(u, "api_model")["id"] = "private-canary" }},
			{"non-request SSRF destination", 33, false, func(u, _ map[string]any) { savedObject(u, "outbound")["destination_origin"] = "environment" }},
			{"SSRF registration used as guard", 33, false, func(u, _ map[string]any) { savedFirst(savedObject(u, "outbound"), "paths")["controls"] = []int{0} }},
		},
		"vuln-symfony": {
			{"supported authorization entry access", 2, true, func(u, r map[string]any) {}},
			{"missing authorization entry authentication", 2, false, func(u, r map[string]any) {
				delete(savedEntryAccess(u, r), "authentication")
			}},
			{"null authorization entry authentication", 2, false, func(u, r map[string]any) {
				savedEntryAccess(u, r)["authentication"] = nil
			}},
			{"unresolved authorization entry authentication", 2, false, func(u, r map[string]any) {
				savedEntryAccess(u, r)["authentication"] = "unresolved"
			}},
			{"contradictory authorization entry access", 2, false, func(u, r map[string]any) {
				for _, raw := range r["entries"].([]any) {
					entry := raw.(map[string]any)
					if entry["id"] == u["entry_id"] {
						savedObject(entry, "access")["authentication"] = "none"
						return
					}
				}
			}},
		},
		"ThreatByte": {
			{"SQL text protocol without text contract", 0, false, func(u, _ map[string]any) {
				a := savedAnswers(u)
				a["operation"] = "runs_sql"
				a["request_control"] = "data_only"
				savedObject(u, "assessment")["question_version"] = "sql-text-operation-v1"
			}},
			{"SQL text contract without text protocol", 0, false, func(u, _ map[string]any) {
				savedObject(u, "api_model")["id"] = "sql-text-v1"
			}},
			{"SQL text expects execution operation", 0, false, func(u, _ map[string]any) {
				savedObject(u, "api_model")["id"] = "sql-text-v1"
				savedObject(u, "assessment")["question_version"] = "sql-text-operation-v1"
				a := savedAnswers(u)
				a["operation"] = "database_query"
				a["request_control"] = "data_only"
			}},
			{"affirmative protected path group", 27, true, func(u, _ map[string]any) { savedSetGroup(u, "completed", "protected_for_claim") }},
			{"confirmed path group", 27, false, func(u, _ map[string]any) { savedSetGroup(u, "completed", "confirmed_vulnerability") }},
			{"unjudged path group", 27, false, func(u, _ map[string]any) { savedSetGroup(u, "not_run", "") }},
			{"protected group omits dependencies", 27, false, func(u, _ map[string]any) {
				savedSetGroup(u, "completed", "protected_for_claim")
				savedFirst(savedObject(u, "assessment"), "path_groups")["dependencies"] = []int{0}
			}},
			{"failed path group", 27, false, func(u, _ map[string]any) { savedSetGroup(u, "failed", "needs_evidence") }},
		},
	} {
		t.Run(sample, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join("../testdata/saved-reports", sample, "findings.json"))
			if err != nil {
				t.Fatal(err)
			}
			for _, v := range vectors {
				t.Run(v.name, func(t *testing.T) {
					var r map[string]any
					if err := json.Unmarshal(raw, &r); err != nil {
						t.Fatal(err)
					}
					u := r["uses"].([]any)[v.index].(map[string]any)
					if savedObject(u, "assessment")["finding_status"] != "protected_for_claim" {
						t.Fatal("fixture lacks the protected assessment")
					}
					v.edit(u, r)
					input, err := json.Marshal(r)
					if err != nil {
						t.Fatal(err)
					}
					checkSavedProtectionExports(t, input, v.valid)
				})
			}
		})
	}
}

func TestSavedRedirectProtectionModelFacts(t *testing.T) {
	raw, err := os.ReadFile("../testdata/saved-reports/python-insecure-app/findings.json")
	if err != nil {
		t.Fatal(err)
	}
	var r analysis.AnalysisReport
	if err := json.Unmarshal(raw, &r); err != nil {
		t.Fatal(err)
	}
	example := r.Uses[1]
	u := savedGroupFixtureUse("redirect-use", example, false)
	u.Kind = "open_redirect_candidate"
	u.Dependencies = []analysis.Dependency{{Source: u.Sink, SinkSlot: "destination"}}
	guard := u.Sink
	guard.Kind = "terminating_guard"
	u.Context = []analysis.Evidence{guard}
	u.Redirect = &analysis.RedirectFacts{Operation: "example", ContractID: "synthetic", DestinationOrigin: "request", Paths: []analysis.CommandPath{{Dependency: 0, Operand: "destination", Protection: "guarded", Controls: []int{0}}}}
	u.APIModel = &analysis.APIModel{ID: "synthetic"}
	u.Completeness = &analysis.Completeness{ClaimKind: "redirect", Required: []string{"guard"}, Evidence: map[string][]analysis.Evidence{"guard": {guard}}}
	u.Assessment = analysis.Assessment{Status: "completed", FindingStatus: "protected_for_claim", Protection: "sufficient",
		Answers: map[string]string{"protection_coverage": "complete", "destination_control": "full_url", "destination_restriction": "same_site_relative"}}
	r.Uses = []analysis.CandidateUse{u}
	r.Findings = []analysis.Finding{{ID: "f", UseID: u.ID, EntryID: u.EntryID, InvocationContextID: u.InvocationContextID,
		Status: "protected_for_claim", RecordType: "protection", AssessmentState: "completed"}}
	for _, tc := range []struct {
		fact  string
		valid bool
	}{
		{"redirect_predicate_other: bounded", true},
		{"redirect_predicate_bypass", false},
		{"redirect_predicate_bypass: recorded witness", false},
	} {
		t.Run(tc.fact, func(t *testing.T) {
			r.Uses[0].Completeness.ModelFacts = []string{tc.fact}
			input, err := json.Marshal(&r)
			if err != nil {
				t.Fatal(err)
			}
			checkSavedProtectionExports(t, input, tc.valid)
		})
	}
}

func checkSavedProtectionExports(t *testing.T, input []byte, valid bool) {
	t.Helper()
	if _, err := analysis.ReadSaved(input); (err == nil) != valid || err != nil && strings.Contains(err.Error(), "private-canary") {
		t.Errorf("strict reader accepted=%t, want %t: %v", err == nil, valid, err)
	}
	checkSavedExports(t, input, valid)
}

func savedObject(v map[string]any, key string) map[string]any { return v[key].(map[string]any) }
func savedFirst(v map[string]any, key string) map[string]any {
	return v[key].([]any)[0].(map[string]any)
}
func savedAnswers(u map[string]any) map[string]any {
	return savedObject(savedObject(u, "assessment"), "answers")
}
func savedSetGroup(u map[string]any, state, outcome string) {
	savedObject(u, "assessment")["path_groups"] = []any{map[string]any{"group": 0, "key": "a", "dependencies": []int{0, 1, 2}, "status": state, "finding_status": outcome}}
}

func savedEntryAccess(u, r map[string]any) map[string]any {
	for _, raw := range r["entries"].([]any) {
		entry := raw.(map[string]any)
		if entry["id"] == u["entry_id"] {
			return savedObject(entry, "access")
		}
	}
	return nil
}
