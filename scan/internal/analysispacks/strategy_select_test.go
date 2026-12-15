package analysispacks_test

import (
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

const strategyCatalogFile = "../../../agent/internal/codescan/strategies.json"

type strategyWant struct {
	primary, basis string
	also           []string
	matched        map[string]string
}

func checkStrategy(t *testing.T, name string, got analysis.StrategyChoice, want strategyWant) {
	t.Helper()
	if got.Primary == nil || *got.Primary != want.primary || got.Basis == nil || *got.Basis != want.basis || got.Reason != nil {
		t.Errorf("%s: primary/basis = %v/%v reason %v, want %s/%s", name, deref(got.Primary), deref(got.Basis), deref(got.Reason), want.primary, want.basis)
	}
	if want.also == nil {
		want.also = []string{}
	}
	if !slices.Equal(got.Also, want.also) {
		t.Errorf("%s: also = %v, want %v", name, got.Also, want.also)
	}
	if want.matched == nil {
		want.matched = map[string]string{}
	}
	if !maps.Equal(got.Matched, want.matched) {
		t.Errorf("%s: matched = %v, want %v", name, got.Matched, want.matched)
	}
}

func deref(s *string) string {
	if s == nil {
		return "<null>"
	}
	return *s
}

// TestSelectStrategy is AC-4: every selector row of section 4.2, the selection
// rules of 4.3, a name finding without bind-values and a contract SQL finding
// that names both strategies.
func TestSelectStrategy(t *testing.T) {
	confirmed := "confirmed_vulnerability"
	t.Run("every row", func(t *testing.T) {
		rows := analysispacks.StrategySelectors()
		for i, s := range rows {
			in := analysispacks.StrategyInput{Kind: s.Kind, Status: confirmed, Answers: map[string]string{}}
			matched := map[string]string{}
			for q, values := range s.Answers {
				in.Answers[q] = values[len(values)-1]
				matched[q] = values[len(values)-1]
			}
			basis := analysis.StrategyBasisAnswer
			if s.Code != "" {
				in.Codes = []string{s.Code}
				basis = analysis.StrategyBasisFact
			}
			got := analysispacks.SelectStrategy(in)
			// A row with the same condition as an earlier row of its kind is
			// listed in also; every other row is primary on its own input.
			same := slices.ContainsFunc(rows[:i], func(e analysispacks.Selector) bool {
				return e.Kind == s.Kind && e.Code == s.Code && slices.Equal(e.Absent, s.Absent) && maps.EqualFunc(e.Answers, s.Answers, slices.Equal)
			})
			if same {
				if !slices.Contains(got.Also, s.Strategy) {
					t.Errorf("%s order %d: %s missing from also %v", s.Kind, s.Order, s.Strategy, got.Also)
				}
				continue
			}
			if got.Primary == nil || *got.Primary != s.Strategy || *got.Basis != basis || !maps.Equal(got.Matched, matched) {
				t.Errorf("%s order %d: got %v/%v %v, want %s/%s %v", s.Kind, s.Order, deref(got.Primary), deref(got.Basis), got.Matched, s.Strategy, basis, matched)
			}
		}
	})
	for _, tt := range []struct {
		name string
		in   analysispacks.StrategyInput
		want strategyWant
	}{
		{"document operator", analysispacks.StrategyInput{Kind: "nosql_query_candidate", Status: confirmed,
			Answers: map[string]string{"operation": "database_query", "request_control": "operator", "injection_protection": "vulnerable"}},
			strategyWant{"build-structure-in-code", "answer", nil, map[string]string{"request_control": "operator"}}},
		{"interpolated $where text beside an injection answer", analysispacks.StrategyInput{Kind: "nosql_query_candidate", Status: confirmed,
			Answers: map[string]string{"injection_protection": "vulnerable"}, Codes: []string{analysispacks.CodeInterpolatedQueryText}},
			strategyWant{"remove-dynamic-code", "fact", []string{"build-structure-in-code"}, nil}},
		{"name finding never gets bind-values", analysispacks.StrategyInput{Kind: "sql_query_candidate", Status: confirmed,
			Answers: map[string]string{"operation": "runs_sql", "request_control": "name", "injection_protection": "vulnerable"}},
			strategyWant{"map-names-to-a-list", "answer", nil, map[string]string{"request_control": "name"}}},
		{"contract SQL names both", analysispacks.StrategyInput{Kind: "sql_query_candidate", Status: confirmed,
			Answers: map[string]string{"validation": "insufficient", "protection": "insufficient", "injection_protection": "vulnerable"}},
			strategyWant{"bind-values", "answer", []string{"map-names-to-a-list"}, map[string]string{"injection_protection": "vulnerable"}}},
		{"credential response first", analysispacks.StrategyInput{Kind: analysis.AuthorizationKind, Status: confirmed,
			Answers: map[string]string{"access_adequacy": "inadequate"}, Codes: []string{analysispacks.CodeDataExposure, analysispacks.CodeResponseFields}},
			strategyWant{"keep-secrets-out-of-output", "fact", []string{"limit-records-to-the-caller"}, nil}},
		{"confirmed census read limits records first", analysispacks.StrategyInput{Kind: analysis.AuthorizationKind, Status: confirmed,
			Answers: map[string]string{"access_adequacy": "inadequate"}, Codes: []string{analysispacks.CodeDataExposure}},
			strategyWant{"limit-records-to-the-caller", "answer", []string{"keep-secrets-out-of-output"}, map[string]string{"access_adequacy": "inadequate"}}},
		{"review census read", analysispacks.StrategyInput{Kind: analysis.AuthorizationKind, Status: "needs_evidence",
			Answers: map[string]string{"access_adequacy": "unknown"}, Codes: []string{analysispacks.CodeDataExposure}},
			strategyWant{"keep-secrets-out-of-output", "fact", nil, nil}},
		{"unknown matches nothing: kind default", analysispacks.StrategyInput{Kind: "open_redirect_candidate", Status: "poor_practice",
			Answers: map[string]string{"destination_control": "unknown", "destination_restriction": "prefix_or_substring"}},
			strategyWant{"restrict-destination", "kind", nil, nil}},
		{"cannot_tell matches nothing", analysispacks.StrategyInput{Kind: "nosql_query_candidate", Status: "needs_evidence",
			Answers: map[string]string{"operation": "cannot_tell", "request_control": "cannot_tell", "injection_protection": "unknown"}},
			strategyWant{"build-structure-in-code", "kind", nil, nil}},
		{"missing answers on a review record", analysispacks.StrategyInput{Kind: "xss_candidate", Status: "needs_review"},
			strategyWant{"encode-for-the-output", "kind", nil, nil}},
		{"practice rule with a matching answer", analysispacks.StrategyInput{Kind: "nosql_query_candidate", Status: "poor_practice", PracticeRule: true,
			Answers: map[string]string{"request_control": "expression_text"}, Codes: []string{analysispacks.CodeInterpolatedQueryText}},
			strategyWant{"remove-dynamic-code", "practice_rule", nil, map[string]string{"request_control": "expression_text"}}},
		{"also lists at most two, never the primary or a repeat", analysispacks.StrategyInput{Kind: "command_execution_candidate", Status: confirmed,
			Answers: map[string]string{"shell_syntax_protection": "vulnerable", "executable_control": "unsafe", "argument_control": "unsafe"}},
			strategyWant{"constrain-the-process-call", "answer", nil, map[string]string{"shell_syntax_protection": "vulnerable"}}},
	} {
		checkStrategy(t, tt.name, analysispacks.SelectStrategy(tt.in), tt.want)
	}
	t.Run("status", func(t *testing.T) {
		for status, established := range map[string]bool{confirmed: true, "poor_practice": true, "needs_review": false, "needs_evidence": false, "supported_potential": false} {
			got := analysispacks.SelectStrategy(analysispacks.StrategyInput{Kind: "path_traversal_candidate", Status: status, Answers: map[string]string{"path_traversal": "vulnerable"}})
			if got.Primary == nil || *got.Primary != "contain-file-paths" || got.Established != established {
				t.Errorf("%s: %+v", status, got)
			}
		}
		for _, status := range []string{"protected_for_claim", "not_applicable"} {
			// The status is checked before the kind.
			for _, kind := range []string{"path_traversal_candidate", "outbound_http_candidate"} {
				got := analysispacks.SelectStrategy(analysispacks.StrategyInput{Kind: kind, Status: status, Answers: map[string]string{"path_traversal": "vulnerable"}})
				if got.Primary != nil || deref(got.Reason) != analysis.StrategyNoRepairForStatus || got.Established || got.Basis != nil || len(got.Also)+len(got.Matched) != 0 {
					t.Errorf("%s %s: %+v", kind, status, got)
				}
			}
		}
		for _, kind := range []string{"outbound_http_candidate", "xss_data_candidate", "account_creation_candidate", "unregistered_candidate"} {
			got := analysispacks.SelectStrategy(analysispacks.StrategyInput{Kind: kind, Status: "needs_review"})
			if got.Primary != nil || deref(got.Reason) != analysis.StrategyNoStrategyForKind {
				t.Errorf("%s: %+v", kind, got)
			}
		}
	})
	t.Run("pure", func(t *testing.T) {
		in := analysispacks.StrategyInput{Kind: "sql_query_candidate", Status: confirmed, Answers: map[string]string{"injection_protection": "vulnerable"}}
		first, second := analysispacks.SelectStrategy(in), analysispacks.SelectStrategy(in)
		a, _ := json.Marshal(first)
		b, _ := json.Marshal(second)
		if !bytes.Equal(a, b) || in.Answers["injection_protection"] != "vulnerable" || len(in.Answers) != 1 {
			t.Errorf("selection is not pure: %s / %s / %v", a, b, in.Answers)
		}
	})
	t.Run("every choice validates", func(t *testing.T) {
		got := analysispacks.SelectStrategy(analysispacks.StrategyInput{Kind: "sql_query_candidate", Status: confirmed, Answers: map[string]string{"injection_protection": "vulnerable"}})
		if err := analysis.ValidateStrategy(&got, confirmed, map[string]string{"injection_protection": "vulnerable"}); err != nil {
			t.Error(err)
		}
	})
}

// TestStrategyCatalogFiles is AC-7: the Agent's embedded strategies.json equals
// the Go catalog. -update rewrites it.
func TestStrategyCatalogFiles(t *testing.T) {
	want, err := json.MarshalIndent(analysispacks.Strategies(), "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	want = append(want, '\n')
	if *updateDocs {
		if err := os.WriteFile(strategyCatalogFile, want, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	got, err := os.ReadFile(strategyCatalogFile)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("%s differs from the Go catalog; run go test ./scan/internal/analysispacks -run TestStrategyCatalogFiles -update", strategyCatalogFile)
	}
}
