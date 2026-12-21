package scanmeaning

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// TestSelectStrategy holds the selection of the strategy-index specification,
// section 4.3, on the values a reader has: the kind, the answers of a
// completed assessment and the closed codes.
func TestSelectStrategy(t *testing.T) {
	type answers = map[string]string
	for _, tc := range []struct {
		name, kind string
		answers    answers
		codes      []string
		primary    string
		basis      string
		also       []string
		matched    answers
	}{
		{"an answer row", "log_sink_candidate", answers{"log_exposure": "vulnerable", "data_class": "credential"}, nil,
			"keep-secrets-out-of-output", StrategyBasisAnswer, nil, answers{"log_exposure": "vulnerable"}},
		{"only the primary's answer is matched", "sql_query_candidate", answers{"request_control": "statement_text", "injection_protection": "vulnerable"}, nil,
			"bind-values", StrategyBasisAnswer, nil, answers{"request_control": "statement_text"}},
		{"an absent question lets the later rows match", "sql_query_candidate", answers{"injection_protection": "vulnerable"}, nil,
			"bind-values", StrategyBasisAnswer, []string{"map-names-to-a-list"}, answers{"injection_protection": "vulnerable"}},
		{"a saved answer bars the rows that need it absent", "sql_query_candidate", answers{"request_control": "none", "injection_protection": "vulnerable"}, nil,
			"bind-values", StrategyBasisKind, nil, nil},
		{"a code row before an answer row", "authorization_candidate", answers{"access_adequacy": "inadequate"}, []string{StrategyCodeResponseFields},
			"keep-secrets-out-of-output", StrategyBasisFact, []string{"limit-records-to-the-caller"}, nil},
		{"an answer row before a later code row", "authorization_candidate", answers{"access_adequacy": "inadequate"}, []string{StrategyCodeDataExposure},
			"limit-records-to-the-caller", StrategyBasisAnswer, []string{"keep-secrets-out-of-output"}, answers{"access_adequacy": "inadequate"}},
		{"a code row alone", "nosql_query_candidate", nil, []string{StrategyCodeInterpolatedQueryText},
			"remove-dynamic-code", StrategyBasisFact, nil, nil},
		{"a code of another row selects nothing", "nosql_query_candidate", nil, []string{StrategyCodeResponseFields},
			"build-structure-in-code", StrategyBasisKind, nil, nil},
		{"the lower order is primary", "nosql_query_candidate", answers{"request_control": "expression_text"}, []string{StrategyCodeInterpolatedQueryText},
			"remove-dynamic-code", StrategyBasisAnswer, nil, answers{"request_control": "expression_text"}},
		{"also never repeats the primary", "command_execution_candidate", answers{"shell_syntax_protection": "vulnerable", "executable_control": "unsafe", "argument_control": "unsafe"}, nil,
			"constrain-the-process-call", StrategyBasisAnswer, nil, answers{"shell_syntax_protection": "vulnerable"}},
		{"unknown matches nothing", "open_redirect_candidate", answers{"destination_control": "unknown"}, nil,
			"restrict-destination", StrategyBasisKind, nil, nil},
		{"cannot_tell matches nothing", "nosql_query_candidate", answers{"request_control": "cannot_tell", "injection_protection": "unknown"}, nil,
			"build-structure-in-code", StrategyBasisKind, nil, nil},
		{"no answers: the kind default", "xss_candidate", nil, nil,
			"encode-for-the-output", StrategyBasisKind, nil, nil},
		{"an explicit kind default", "authorization_candidate", nil, nil,
			"limit-records-to-the-caller", StrategyBasisKind, nil, nil},
		{"an answer of another kind's question", "xss_candidate", answers{"log_exposure": "vulnerable"}, nil,
			"encode-for-the-output", StrategyBasisKind, nil, nil},
	} {
		got, ok := SelectStrategy(tc.kind, tc.answers, tc.codes)
		if tc.also == nil {
			tc.also = []string{}
		}
		if tc.matched == nil {
			tc.matched = answers{}
		}
		if !ok || got.Primary != tc.primary || got.Basis != tc.basis || got.Also == nil || !slices.Equal(got.Also, tc.also) || got.Matched == nil || !maps.Equal(got.Matched, tc.matched) {
			t.Errorf("%s: %+v (ok %v), want %s by %s, also %v, matched %v", tc.name, got, ok, tc.primary, tc.basis, tc.also, tc.matched)
		}
	}
	for _, kind := range []string{"outbound_http_candidate", "xss_data_candidate", "account_creation_candidate", "unregistered_candidate", ""} {
		got, ok := SelectStrategy(kind, map[string]string{"log_exposure": "vulnerable"}, ClosedStrategyCodes())
		if ok || got.Primary != "" || got.Basis != "" || KindDefaultStrategy(kind) != "" {
			t.Errorf("%q has no strategy, got %+v (ok %v)", kind, got, ok)
		}
	}
	// Also lists each other strategy once, in order, and at most two. The
	// table of 4.2 has no kind with a repeat or with three others, so the rule
	// is held on a table of its own.
	original := selectors
	t.Cleanup(func() { selectors = original })
	selectors = nil
	for i, id := range []string{"first", "second", "second", "first", "third", "fourth"} {
		selectors = append(selectors, StrategySelector{Kind: "a_kind", Order: 10 + i, Code: StrategyCodeDataExposure, Strategy: id})
	}
	listed, _ := SelectStrategy("a_kind", nil, []string{StrategyCodeDataExposure})
	if listed.Primary != "first" || !slices.Equal(listed.Also, []string{"second", "third"}) || StrategyMaxAlso != 2 {
		t.Errorf("also = %v beside %s, want second and third beside first", listed.Also, listed.Primary)
	}
	selectors = original
	// The input is read, never kept or changed.
	in := map[string]string{"injection_protection": "vulnerable"}
	first, _ := SelectStrategy("sql_query_candidate", in, nil)
	first.Matched["injection_protection"], first.Also[0] = "changed", "changed"
	second, _ := SelectStrategy("sql_query_candidate", in, nil)
	if len(in) != 1 || in["injection_protection"] != "vulnerable" || second.Matched["injection_protection"] != "vulnerable" || second.Also[0] != "map-names-to-a-list" {
		t.Errorf("selection is not pure: %v, %+v", in, second)
	}
}

// TestStrategyTable holds the table's own shape: the copy a caller gets is
// its own, each kind has its orders once, a kind without a default row names
// one strategy, and a default is one of the kind's strategies.
func TestStrategyTable(t *testing.T) {
	copied := StrategySelectors()
	if len(copied) != len(selectors) {
		t.Fatalf("%d rows copied of %d", len(copied), len(selectors))
	}
	orders, strategiesOf := map[string]map[int]bool{}, map[string]map[string]bool{}
	for i, s := range copied {
		if s.Answers == nil {
			t.Errorf("%s order %d: answers of a copied row are never nil", s.Kind, s.Order)
		}
		if orders[s.Kind] == nil {
			orders[s.Kind], strategiesOf[s.Kind] = map[int]bool{}, map[string]bool{}
		}
		if orders[s.Kind][s.Order] {
			t.Errorf("%s: order %d is not unique", s.Kind, s.Order)
		}
		orders[s.Kind][s.Order], strategiesOf[s.Kind][s.Strategy] = true, true
		if len(s.Answers) == 0 && s.Code == "" {
			t.Errorf("%s order %d: a selector names an answer or a code", s.Kind, s.Order)
		}
		if s.Code != "" && !slices.Contains(ClosedStrategyCodes(), s.Code) {
			t.Errorf("%s order %d: code %s is not closed", s.Kind, s.Order, s.Code)
		}
		for q := range s.Answers {
			copied[i].Answers[q][0] = "changed"
		}
		copied[i].Strategy = "changed"
	}
	for i, s := range StrategySelectors() {
		for q, values := range s.Answers {
			if values[0] == "changed" || s.Strategy == "changed" {
				t.Fatalf("row %d (%s): a caller changed the table through its copy", i, q)
			}
		}
	}
	for kind, ids := range strategiesOf {
		if _, explicit := kindDefaults[kind]; !explicit && len(ids) != 1 {
			t.Errorf("%s: a kind without a default row names one strategy, got %v", kind, ids)
		}
	}
	for kind, id := range kindDefaults {
		if !strategiesOf[kind][id] || KindDefaultStrategy(kind) != id {
			t.Errorf("%s: default %s is not one of its strategies", kind, id)
		}
	}
}

// TestStrategyNamed: the table names the strategy of each selector and each
// kind default, and no other ID.
func TestStrategyNamed(t *testing.T) {
	for _, row := range specRows {
		if !StrategyNamed(row.strategy) {
			t.Errorf("%s is a selector's strategy", row.strategy)
		}
	}
	for kind, id := range specDefaults {
		if !StrategyNamed(id) {
			t.Errorf("%s is the default of %s", id, kind)
		}
	}
	for _, id := range []string{"", "a-new-strategy", "bind-value", "log_sink_candidate", "kind"} {
		if StrategyNamed(id) {
			t.Errorf("the table does not name %q", id)
		}
	}
	original, defaults := selectors, kindDefaults
	t.Cleanup(func() { selectors, kindDefaults = original, defaults })
	selectors, kindDefaults = nil, map[string]string{"a_kind": "only-a-default"}
	if !StrategyNamed("only-a-default") || StrategyNamed("bind-values") {
		t.Error("a kind default is named, a strategy of no row is not")
	}
}

// TestStrategyCodes: the closed codes, sorted, each from its own fact.
func TestStrategyCodes(t *testing.T) {
	for _, tc := range []struct {
		text, fields, facet bool
		want                []string
	}{
		{false, false, false, []string{}},
		{true, false, false, []string{"interpolated_query_text"}},
		{false, true, false, []string{"response_fields"}},
		{false, false, true, []string{"data_exposure"}},
		{true, true, true, []string{"data_exposure", "interpolated_query_text", "response_fields"}},
	} {
		if got := StrategyCodesFrom(tc.text, tc.fields, tc.facet); got == nil || !slices.Equal(got, tc.want) {
			t.Errorf("%v %v %v: %v, want %v", tc.text, tc.fields, tc.facet, got, tc.want)
		}
	}
	if got := ClosedStrategyCodes(); !slices.Equal(got, []string{"data_exposure", "interpolated_query_text", "response_fields"}) {
		t.Errorf("the closed codes are %v", got)
	}
}

// TestStrategyVerdictTable holds the selections that the shared table of
// reader verdicts states, so both readers' tests stand on what this package
// selects. The readers' own tests give the verdicts.
func TestStrategyVerdictTable(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "strategy-verdicts.json"))
	if err != nil {
		t.Fatal(err)
	}
	var table struct {
		Rows []struct {
			Row  int
			Name string
			Use  struct {
				Kind          string
				Gaps          []struct{ Kind string }
				Authorization *struct {
					Facets         []string
					ResponseFields []any `json:"response_fields"`
				}
				Assessment struct {
					Status  string
					Answers map[string]string
				}
			}
			Selects *struct {
				Primary string
				Also    []string
				Basis   string
				Matched map[string]string
			}
		}
	}
	if err := json.Unmarshal(raw, &table); err != nil {
		t.Fatal(err)
	}
	if len(table.Rows) != 17 {
		t.Fatalf("%d rows, want 17", len(table.Rows))
	}
	for i, r := range table.Rows {
		answers := map[string]string{}
		if r.Use.Assessment.Status == "completed" {
			answers = r.Use.Assessment.Answers
		}
		interpolated := slices.ContainsFunc(r.Use.Gaps, func(g struct{ Kind string }) bool { return g.Kind == "query_text_interpolated" })
		a := r.Use.Authorization
		codes := StrategyCodesFrom(interpolated, a != nil && len(a.ResponseFields) > 0, a != nil && slices.Contains(a.Facets, "data_exposure"))
		got, ok := SelectStrategy(r.Use.Kind, answers, codes)
		switch {
		case r.Row != i+1:
			t.Errorf("row %d is numbered %d", i+1, r.Row)
		case r.Selects == nil:
			if ok {
				t.Errorf("row %d (%s): selects %+v, want none", r.Row, r.Name, got)
			}
		case !ok || got.Primary != r.Selects.Primary || r.Selects.Also == nil || !slices.Equal(got.Also, r.Selects.Also) || got.Basis != r.Selects.Basis || !maps.Equal(got.Matched, r.Selects.Matched):
			t.Errorf("row %d (%s): selects %+v (ok %v), want %+v", r.Row, r.Name, got, ok, *r.Selects)
		}
	}
}
