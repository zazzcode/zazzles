package codescan

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// strategyVerdictTable is the table of verdicts that the scanner's reader
// holds too (TestStrategyBasisFitsTheTable in scan/internal/analysis).
const strategyVerdictTable = "../../../internal/scanmeaning/testdata/strategy-verdicts.json"

// TestSavedStrategyFitsTheTable: the Agent's reader accepts a saved strategy
// only when its basis and matched answers are the ones that the selector
// table selects for the use as the Agent's own wire types read it, in both
// directions, and a practice rule stands in for the basis only. A strategy
// that the table names is the one the selection gives; an ID the table does
// not name is still accepted.
func TestSavedStrategyFitsTheTable(t *testing.T) {
	raw, err := os.ReadFile(filepath.FromSlash(strategyVerdictTable))
	if err != nil {
		t.Fatal(err)
	}
	var table struct {
		Rows []struct {
			Row    int
			Name   string
			Status string
			Use    scanUse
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
			saved.Strategy["established"] = strategyEstablished(r.Status)
			data, err := json.Marshal(saved.Strategy)
			if err != nil {
				t.Fatal(err)
			}
			var choice savedStrategy
			if err := json.Unmarshal(data, &choice); err != nil {
				t.Fatalf("row %d (%s): %v", r.Row, r.Name, err)
			}
			if got := validSavedStrategy(&choice, r.Use, r.Status); got != saved.Accept {
				t.Errorf("row %d (%s), %s: accepted %v, want %v", r.Row, r.Name, data, got, saved.Accept)
			}
		}
	}
	if choices != 28 {
		t.Errorf("%d saved choices, want 28", choices)
	}
}

// TestStrategyCodesOfASavedUse: each closed code comes from its own saved
// fact as the Agent's wire types read it, and the list is sorted. The cases
// are those of the scanner's TestStrategyCodesOfAUse.
func TestStrategyCodesOfASavedUse(t *testing.T) {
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
		var u scanUse
		if err := json.Unmarshal([]byte(tc.use), &u); err != nil {
			t.Fatal(err)
		}
		if got := strategyCodes(u); got == nil || !slices.Equal(got, tc.want) {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
}
