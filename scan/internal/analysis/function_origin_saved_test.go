package analysis_test

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// formRouteSaved is a judged report of the scanner whose routes are made routes known only
// by their form, with each record changed by edit.
func formRouteSaved(t *testing.T, edit func(use, finding map[string]any)) []byte {
	t.Helper()
	raw, err := os.ReadFile("../../testdata/remediation/shared-helper/reference/before/findings.json")
	if err != nil {
		t.Fatal(err)
	}
	var r map[string]any
	if err := json.Unmarshal(raw, &r); err != nil {
		t.Fatal(err)
	}
	for _, e := range r["entries"].([]any) {
		e := e.(map[string]any)
		e["http"].(map[string]any)["framework"] = "unknown"
		e["gaps"] = []any{map[string]any{"kind": "framework_unknown", "detail": "the route is known by its shape only", "at": e["location"].(map[string]any)["span"]}}
	}
	uses := map[string]map[string]any{}
	for _, u := range r["uses"].([]any) {
		uses[u.(map[string]any)["id"].(string)] = u.(map[string]any)
	}
	status := map[string]string{}
	for _, f := range r["findings"].([]any) {
		f := f.(map[string]any)
		edit(uses[f["use_id"].(string)], f)
		status[f["use_id"].(string)] = f["status"].(string)
	}
	restateSharedPlaces(t, r, status)
	out, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// restateSharedPlaces gives each saved shared place the final statuses and
// counts of its listed uses after an edit, in the scanner's order of places.
func restateSharedPlaces(t *testing.T, r map[string]any, status map[string]string) {
	t.Helper()
	raw, err := json.Marshal(r["shared_code"])
	if err != nil {
		t.Fatal(err)
	}
	var shared analysis.SharedCodeReport
	if err := json.Unmarshal(raw, &shared); err != nil {
		t.Fatal(err)
	}
	for i := range shared.Places {
		p := &shared.Places[i]
		for j := range p.Entries {
			e := &p.Entries[j]
			e.Statuses = []string{}
			for _, id := range e.UseIDs {
				if !slices.Contains(e.Statuses, status[id]) {
					e.Statuses = append(e.Statuses, status[id])
				}
			}
			slices.Sort(e.Statuses)
		}
		p.Counts = analysis.SharedCountsOf(p.Entries, status)
	}
	analysis.SortSharedPlaces(shared.Places)
	if raw, err = json.Marshal(&shared); err != nil {
		t.Fatal(err)
	}
	var restated any
	if err := json.Unmarshal(raw, &restated); err != nil {
		t.Fatal(err)
	}
	r["shared_code"] = restated
}

// originAnswer adds an answer about who can set the values, as the scanner saves it.
func originAnswer(use map[string]any, answer, version string) {
	a := use["assessment"].(map[string]any)
	var at analysis.Span
	raw, _ := json.Marshal(use["sink"].(map[string]any)["span"])
	_ = json.Unmarshal(raw, &at)
	gap := analysis.Gap{Kind: "framework_unknown", Detail: "the route is known by its shape only", At: at}
	raw, _ = json.Marshal(analysis.Resolution{Question: analysis.FunctionOriginQuestion, QuestionVersion: version, Blocker: &gap, Answer: answer, Provider: "gemini", Model: "m"})
	var r map[string]any
	_ = json.Unmarshal(raw, &r)
	resolutions, _ := a["resolutions"].([]any)
	a["resolutions"] = append(resolutions, r)
}

func closeRecord(use, finding map[string]any) {
	const reason = analysis.NotFromOutside + ": only code of the project sets the values of this function."
	finding["status"], finding["record_type"] = "not_applicable", "analysis"
	finding["strategy"] = map[string]any{"primary": nil, "also": []any{}, "established": false, "basis": nil,
		"matched": map[string]any{}, "reason": analysis.StrategyNoRepairForStatus}
	a := use["assessment"].(map[string]any)
	a["finding_status"], a["reason"] = "not_applicable", reason
}

// A record of a route known only by its form is checked like one of a function once it has
// an answer about who can set its values, or the reason that such an answer closed it. A
// record that was never asked stays as it was saved (review 1 of pull request 309; the
// Agent's reader has the same table, TestFormRouteRecordsInTheReport).
func TestSavedFormRouteRecords(t *testing.T) {
	for _, tc := range []struct {
		name  string
		edit  func(use, finding map[string]any)
		valid bool
	}{
		{"open, never asked", func(map[string]any, map[string]any) {}, true},
		{"confirmed with outside", func(u, _ map[string]any) { originAnswer(u, "outside", "function-origin-v4") }, true},
		{"confirmed with outside, saved with the fourth wording", func(u, _ map[string]any) { originAnswer(u, "outside", "function-origin-v3") }, true},
		{"confirmed with cannot_tell", func(u, _ map[string]any) { originAnswer(u, "cannot_tell", "function-origin-v4") }, false},
		// The record shows the registration only, not the other uses of its handler, so a
		// closing answer cannot close it (issue 328).
		{"closed by project_code_only without the uses of the handler", func(u, f map[string]any) {
			closeRecord(u, f)
			originAnswer(u, "project_code_only", "function-origin-v4")
		}, false},
		{"closed by operator without the uses of the handler", func(u, f map[string]any) {
			closeRecord(u, f)
			originAnswer(u, "operator", "function-origin-v4")
		}, false},
		{"closed without an answer", closeRecord, false},
		{"closed with outside", func(u, f map[string]any) { closeRecord(u, f); originAnswer(u, "outside", "function-origin-v4") }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, err := analysis.ReadSaved(formRouteSaved(t, tc.edit))
			if err != nil {
				if tc.valid {
					t.Fatal(err)
				}
				if !strings.Contains(err.Error(), "who can set the values") {
					t.Fatalf("refused for another reason: %v", err)
				}
				return
			}
			err = analysis.ValidateSaved(r)
			if tc.valid && err != nil || !tc.valid && (err == nil || !strings.Contains(err.Error(), "who can set the values")) {
				t.Errorf("valid %v: %v", tc.valid, err)
			}
		})
	}
}
