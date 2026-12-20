package codescan

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

// formRouteReport is a judged report of the scanner whose routes are made routes known only
// by their form, with each record changed by edit.
func formRouteReport(t *testing.T, edit func(use, finding map[string]any)) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "scan", "testdata", "remediation", "shared-helper", "reference", "before", "findings.json"))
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
	statuses := map[string]string{}
	for _, f := range r["findings"].([]any) {
		f := f.(map[string]any)
		edit(uses[f["use_id"].(string)], f)
		statuses[f["use_id"].(string)] = f["status"].(string)
	}
	restateSharedPlaces(r, statuses)
	out, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// restateSharedPlaces gives each shared place the statuses and counts of its
// listed uses after an edit, as the scanner lists them.
func restateSharedPlaces(r map[string]any, status map[string]string) {
	for _, p := range sharedPlacesOf(r) {
		p := p.(map[string]any)
		counts := map[string]any{"entries": float64(len(p["entries"].([]any))), "entries_to_repair": 0.0,
			"vulnerable": 0.0, "exposed": 0.0, "poor_practice": 0.0, "review": 0.0, "protected": 0.0, "not_applicable": 0.0}
		for _, e := range p["entries"].([]any) {
			e := e.(map[string]any)
			listed := []string{}
			repair := false
			for _, id := range e["use_ids"].([]any) {
				s := status[id.(string)]
				if !slices.Contains(listed, s) {
					listed = append(listed, s)
				}
				o, _, _ := scanmeaning.FinalStatus(s)
				counts[o.Key()] = counts[o.Key()].(float64) + 1
				repair = repair || o.Repair()
			}
			if repair {
				counts["entries_to_repair"] = counts["entries_to_repair"].(float64) + 1
			}
			slices.Sort(listed)
			e["statuses"] = listed
		}
		p["counts"] = counts
	}
	resortSharedPlaces(r)
}

func formRouteAnswer(use map[string]any, answer, version string) {
	a := use["assessment"].(map[string]any)
	resolutions, _ := a["resolutions"].([]any)
	a["resolutions"] = append(resolutions, map[string]any{"question": "resolve_function_origin", "question_version": version, "answer": answer, "provider": "gemini", "model": "m",
		"blocker":  map[string]any{"kind": "framework_unknown", "detail": "the route is known by its shape only", "at": use["sink"].(map[string]any)["span"]},
		"citation": []any{}, "cited_spans": []any{}, "verified": false, "discharged": false})
}

// closeFormRoute closes a record as the scanner does, with the strategy it
// saves for a status that needs no repair.
func closeFormRoute(use, finding map[string]any) {
	finding["status"], finding["record_type"] = "not_applicable", "analysis"
	finding["strategy"] = map[string]any{"primary": nil, "also": []any{}, "established": false, "basis": nil,
		"matched": map[string]any{}, "reason": "no_repair_for_status"}
	a := use["assessment"].(map[string]any)
	a["finding_status"], a["reason"] = "not_applicable", "Not reachable from outside: only code of the project sets the values of this function."
}

// The index of a report checks a record of a route known only by its form like one of a
// function once it has an answer about who can set its values, or the reason that such an
// answer closed it (review 1 of pull request 309; the scanner's reader has the same table,
// TestSavedFormRouteRecords).
func TestFormRouteRecordsInTheReport(t *testing.T) {
	for _, tc := range []struct {
		name  string
		edit  func(use, finding map[string]any)
		valid bool
	}{
		{"open, never asked", func(map[string]any, map[string]any) {}, true},
		{"confirmed with outside", func(u, _ map[string]any) { formRouteAnswer(u, "outside", "function-origin-v4") }, true},
		{"confirmed with outside, saved with the fourth wording", func(u, _ map[string]any) { formRouteAnswer(u, "outside", "function-origin-v3") }, true},
		{"confirmed with cannot_tell", func(u, _ map[string]any) { formRouteAnswer(u, "cannot_tell", "function-origin-v4") }, false},
		// The record shows the registration only, not the other uses of its handler, so a
		// closing answer cannot close it (issue 328).
		{"closed by project_code_only without the uses of the handler", func(u, f map[string]any) {
			closeFormRoute(u, f)
			formRouteAnswer(u, "project_code_only", "function-origin-v4")
		}, false},
		{"closed by operator without the uses of the handler", func(u, f map[string]any) {
			closeFormRoute(u, f)
			formRouteAnswer(u, "operator", "function-origin-v4")
		}, false},
		{"closed without an answer", closeFormRoute, false},
		{"closed with outside", func(u, f map[string]any) { closeFormRoute(u, f); formRouteAnswer(u, "outside", "function-origin-v4") }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, err := decodeReport(formRouteReport(t, tc.edit), new(budget))
			if err == nil {
				_, err = index(r)
			}
			if tc.valid && err != nil || !tc.valid && (err == nil || !strings.Contains(err.Error(), "lacks saved support")) {
				t.Errorf("valid %v: %v", tc.valid, err)
			}
		})
	}
}
