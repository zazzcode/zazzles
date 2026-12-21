package analysis_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// strategyVerdictTable is the table of verdicts that the Agent's reader holds
// too (TestSavedStrategyFitsTheTable in agent/internal/codescan).
const strategyVerdictTable = "../../../internal/scanmeaning/testdata/strategy-verdicts.json"

// TestStrategyBasisFitsTheTable: the scanner's reader accepts a saved
// strategy only when its basis and matched answers are the ones that the
// selector table selects for the use, in both directions, and a practice rule
// stands in for the basis only. A strategy that the table names is the one
// the selection gives; an ID the table does not name is still accepted.
func TestStrategyBasisFitsTheTable(t *testing.T) {
	raw, err := os.ReadFile(filepath.FromSlash(strategyVerdictTable))
	if err != nil {
		t.Fatal(err)
	}
	var table struct {
		Rows []struct {
			Row    int
			Name   string
			Status string
			Use    analysis.CandidateUse
			Saved  []struct {
				Strategy map[string]any
				Accept   bool
			}
		}
	}
	if err := json.Unmarshal(raw, &table); err != nil {
		t.Fatal(err)
	}
	if len(table.Rows) != 17 {
		t.Fatalf("%d rows, want 17", len(table.Rows))
	}
	choices := 0
	for _, r := range table.Rows {
		for _, saved := range r.Saved {
			choices++
			saved.Strategy["established"] = analysis.StrategyEstablished(r.Status)
			data, err := json.Marshal(saved.Strategy)
			if err != nil {
				t.Fatal(err)
			}
			var choice analysis.StrategyChoice
			if err := json.Unmarshal(data, &choice); err != nil {
				t.Fatalf("row %d (%s): %v", r.Row, r.Name, err)
			}
			err = analysis.ValidateStrategy(&choice, r.Use, r.Status)
			if (err == nil) != saved.Accept {
				t.Errorf("row %d (%s), %s: %v, want accepted %v", r.Row, r.Name, data, err, saved.Accept)
			}
			if err != nil && !strings.HasPrefix(err.Error(), "strategy.") {
				t.Errorf("row %d (%s): the refusal %q names no member", r.Row, r.Name, err)
			}
			// Each refusal of the table is a choice that this build's selector
			// table does not give: it names the cause and the remedy.
			if err != nil && !strings.HasSuffix(err.Error(), "; a build with another selector table, or an edit, wrote this choice: scan the project again") {
				t.Errorf("row %d (%s): the refusal %q does not say to scan again", r.Row, r.Name, err)
			}
		}
	}
	if choices != 27 {
		t.Errorf("%d saved choices, want 27", choices)
	}
}

// TestStrategyCodesOfAUse: each closed code comes from its own saved fact of
// the use, and the list is sorted.
func TestStrategyCodesOfAUse(t *testing.T) {
	for _, tc := range []struct {
		name, use string
		want      []string
	}{
		{"no fact", `{"kind":"authorization_candidate","gaps":[{"kind":"middleware_unresolved"}],"authorization":{"facets":["access"]}}`, []string{}},
		{"interpolated query text", `{"gaps":[{"kind":"middleware_unresolved"},{"kind":"query_text_interpolated"}]}`, []string{"interpolated_query_text"}},
		{"response fields", `{"authorization":{"facets":["access"],"response_fields":[{"storage_key":"users.password","path":["password"]}]}}`, []string{"response_fields"}},
		{"the data-exposure facet", `{"authorization":{"facets":["access","data_exposure"]}}`, []string{"data_exposure"}},
		{"all three", `{"gaps":[{"kind":"query_text_interpolated"}],"authorization":{"facets":["data_exposure"],"response_fields":[{"storage_key":"users.password","path":["password"]}]}}`,
			[]string{"data_exposure", "interpolated_query_text", "response_fields"}},
	} {
		var u analysis.CandidateUse
		if err := json.Unmarshal([]byte(tc.use), &u); err != nil {
			t.Fatal(err)
		}
		if got := analysis.StrategyCodes(u); got == nil || !slices.Equal(got, tc.want) {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
}
