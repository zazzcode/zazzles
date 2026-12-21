//go:build cgo

package cli_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
	scancli "github.com/zazzcode/zazzles/scan/cli"
)

// modelAnswerLine is one rendered model-answer block, read from the HTML
// report's data attributes, or the same facts from a packet.
type modelAnswerLine struct {
	from, group, statusFromAssessment string
	rows                              []string
}

var (
	answerBlockPattern = regexp.MustCompile(`<div class="model-answers" data-model-answers="([^"]*)" data-model-answers-from="([^"]*)"(?: data-model-answers-group="([^"]*)")? data-status-from-assessment="([^"]*)"[^>]*>(.*?)</div>`)
	answerRowPattern   = regexp.MustCompile(`<li data-model-answer="([^"]*)" data-answer="([^"]*)" data-meaning="([^"]*)" data-probability="([^"]*)" data-confidence="([^"]*)" data-next="([^"]*)" data-next-meaning="([^"]*)" data-next-probability="([^"]*)">`)
)

func htmlModelAnswers(t *testing.T, page string) map[string][]modelAnswerLine {
	t.Helper()
	out := map[string][]modelAnswerLine{}
	for _, m := range answerBlockPattern.FindAllStringSubmatch(page, -1) {
		line := modelAnswerLine{from: m[2], group: html.UnescapeString(m[3]), statusFromAssessment: m[4], rows: []string{}}
		for _, r := range answerRowPattern.FindAllStringSubmatch(m[5], -1) {
			line.rows = append(line.rows, strings.Join([]string{html.UnescapeString(r[1]), html.UnescapeString(r[2]), html.UnescapeString(r[3]), r[4], r[5], html.UnescapeString(r[6]), html.UnescapeString(r[7]), r[8]}, "|"))
		}
		id := html.UnescapeString(m[1])
		out[id] = append(out[id], line)
	}
	return out
}

func packetModelAnswers(p map[string]any) modelAnswerLine {
	two := func(v any) string {
		if v == nil {
			return ""
		}
		return fmt.Sprintf("%.2f", v.(float64))
	}
	from := p["model_answers_from"].(map[string]any)
	line := modelAnswerLine{from: from["source"].(string), statusFromAssessment: fmt.Sprint(p["status_from_assessment"]), rows: []string{}}
	if key, ok := from["group_key"].(string); ok {
		line.group = key
	}
	text := func(v any) string {
		if v == nil {
			return ""
		}
		return v.(string)
	}
	for _, v := range p["model_answers"].([]any) {
		row := v.(map[string]any)
		next, nextMeaning, probability := "", "", ""
		if r, ok := row["runner_up"].(map[string]any); ok {
			next, nextMeaning, probability = r["answer"].(string), text(r["meaning"]), two(r["probability"])
		}
		line.rows = append(line.rows, strings.Join([]string{row["question"].(string), row["answer"].(string), text(row["meaning"]), two(row["probability"]), two(row["confidence"]), next, nextMeaning, probability}, "|"))
	}
	return line
}

// TestModelAnswersAgreeWithHTML holds the packet and the HTML report to one set
// of rules: over the same saved report, every finding's rendered line names the
// same rows, meanings, source and status note as its packet. The two modules
// cannot share code, so this test is the bridge.
func TestModelAnswersAgreeWithHTML(t *testing.T) {
	base := scanReference(t, "before")
	_, saved := savedScanObject(t, base, "findings.json")
	assessments := func(report map[string]any) []map[string]any {
		var out []map[string]any
		for _, v := range report["uses"].([]any) {
			out = append(out, v.(map[string]any)["assessment"].(map[string]any))
		}
		return out
	}
	detail := func(choice string, confidence any, probabilities ...any) map[string]any {
		d := map[string]any{"choice": choice, "probabilities": []any{}}
		if confidence != nil {
			d["confidence"] = confidence
		}
		for n := 0; n+1 < len(probabilities); n += 2 {
			d["probabilities"] = append(d["probabilities"].([]any), map[string]any{"value": probabilities[n], "probability": probabilities[n+1]})
		}
		return d
	}
	for _, tc := range []struct {
		name string
		edit func(a, f []map[string]any)
		// seen must hold for at least one packet, so a case cannot pass empty.
		seen func(modelAnswerLine) bool
	}{
		{"saved scanner output", func(_, _ []map[string]any) {}, func(l modelAnswerLine) bool {
			return len(l.rows) == 3 && l.from == "record" && l.statusFromAssessment == "true" &&
				!slices.ContainsFunc(l.rows, func(r string) bool { return strings.Split(r, "|")[2] == "" })
		}},
		{"scores, runner-up and tie", func(a, _ []map[string]any) {
			a[0]["answer_details"] = map[string]any{
				"protection":           detail("insufficient", 0.234, "insufficient", 0.444, "uncertain", 0.3, "sufficient", 0.3),
				"injection_protection": detail("vulnerable", nil, "vulnerable", 0.6, "protected", 0.4),
			}
			a[1]["answer_details"] = map[string]any{"validation": detail("uncertain", 0.12)}
		}, func(l modelAnswerLine) bool {
			return slices.ContainsFunc(l.rows, func(r string) bool {
				f := strings.Split(r, "|")
				return f[0] == "protection" && f[1] == "insufficient" && f[2] != "" && f[3] == "0.44" && f[4] == "0.23" && f[5] == "sufficient" && f[6] != "" && f[6] != f[2] && f[7] == "0.30"
			})
		}},
		{"question version this build does not know", func(a, _ []map[string]any) {
			for _, assessment := range a {
				assessment["question_version"] = "sql-components-v1"
			}
			a[0]["answer_details"] = map[string]any{"protection": detail("insufficient", 0.5, "insufficient", 0.6, "sufficient", 0.4)}
		}, func(l modelAnswerLine) bool {
			return len(l.rows) == 3 && !slices.ContainsFunc(l.rows, func(r string) bool {
				f := strings.Split(r, "|")
				return f[2] != "" || f[6] != ""
			})
		}},
		{"path groups", func(a, _ []map[string]any) {
			a[0]["path_groups"] = []any{
				map[string]any{"group": 0, "key": "group-a", "status": "completed", "finding_status": "needs_evidence", "dependencies": []any{0}},
				map[string]any{"group": 1, "key": "group-b", "status": "completed", "finding_status": "confirmed_vulnerability", "dependencies": []any{0}},
			}
		}, func(l modelAnswerLine) bool { return l.from == "path_group" && l.group == "group-b" }},
		{"failed and not run", func(a, f []map[string]any) {
			a[0]["status"], f[0]["assessment_state"] = "failed", "failed"
			for k := range a[1] {
				delete(a[1], k)
			}
			a[1]["status"], f[1]["assessment_state"] = "not_run", "not_run"
			for _, finding := range f {
				finding["status"], finding["record_type"] = "needs_evidence", "analysis"
				// Without answers the strategy is the kind's, not established.
				finding["strategy"] = map[string]any{"primary": "bind-values", "also": []any{}, "established": false,
					"basis": "kind", "matched": map[string]any{}, "reason": nil}
			}
		}, func(l modelAnswerLine) bool { return len(l.rows) == 0 && l.statusFromAssessment == "false" }},
		{"scanner rule", func(a, f []map[string]any) {
			for n := range f {
				a[n]["finding_status"], f[n]["status"], f[n]["record_type"] = "needs_evidence", "poor_practice", "finding"
				f[n]["strategy"].(map[string]any)["basis"] = "practice_rule"
			}
		}, func(l modelAnswerLine) bool { return len(l.rows) == 3 && l.statusFromAssessment == "false" }},
		// 350: the saved confirmation is the basis of a judged exposure, so
		// its answers set the status; a rule-proven exposure reads as the
		// poor practice of a scanner rule does. Both readers hold the basis of
		// the strategy to the same rule, so a rule's record names it.
		{"judged exposure", func(_, f []map[string]any) {
			for n := range f {
				f[n]["status"] = "confirmed_data_exposure"
			}
		}, func(l modelAnswerLine) bool { return len(l.rows) == 3 && l.statusFromAssessment == "true" }},
		{"exposure by a scanner rule", func(a, f []map[string]any) {
			for n := range f {
				a[n]["finding_status"], f[n]["status"], f[n]["record_type"] = "needs_evidence", "confirmed_data_exposure", "finding"
				f[n]["strategy"].(map[string]any)["basis"] = "practice_rule"
			}
		}, func(l modelAnswerLine) bool { return len(l.rows) == 3 && l.statusFromAssessment == "false" }},
		{"operation protocols", func(a, _ []map[string]any) {
			a[0]["question_version"] = "document-operation-v3"
			a[1]["question_version"] = "sql-text-operation-v1"
		}, func(l modelAnswerLine) bool {
			return len(l.rows) == 2 && !slices.ContainsFunc(l.rows, func(r string) bool { return strings.HasPrefix(r, "injection_protection|") })
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var report map[string]any
			if err := json.Unmarshal(scanJSON(t, saved), &report); err != nil {
				t.Fatal(err)
			}
			var findings []map[string]any
			for _, v := range report["findings"].([]any) {
				findings = append(findings, v.(map[string]any))
			}
			tc.edit(assessments(report), findings)
			for _, u := range report["uses"].([]any) {
				for _, f := range findings {
					if f["use_id"] == u.(map[string]any)["id"] {
						restateProtectionAnswer(u.(map[string]any), f)
					}
				}
			}
			restateSharedPlaces(report)
			raw := scanJSON(t, report)
			dir := writeScanPair(t, raw, nil)
			var page, stderr bytes.Buffer
			if code := scancli.Run([]string{"--export-html", filepath.Join(dir, "findings.json")}, &page, &stderr); code != 0 {
				t.Fatalf("export-html exit %d: %s", code, &stderr)
			}
			rendered := htmlModelAnswers(t, page.String())
			result := runScanPacket(t, packetRequest(intakeRequest(dir), "work_ids", sortedValues(intakeWorkIDs(t, dir))...), 0)
			packets := packetsByFinding(result)
			if len(packets) == 0 {
				t.Fatal("no packets")
			}
			matched := false
			for findingID, p := range packets {
				want := packetModelAnswers(p)
				matched = matched || tc.seen(want)
				lines := rendered[findingID]
				if len(lines) == 0 {
					t.Errorf("%s has no rendered model-answer line", findingID)
				}
				for _, got := range lines {
					if got.from != want.from || got.group != want.group || got.statusFromAssessment != want.statusFromAssessment || !slices.Equal(got.rows, want.rows) {
						t.Errorf("%s: HTML %+v, packet %+v", findingID, got, want)
					}
				}
			}
			if !matched {
				t.Error("no packet shows the case's distinguishing answers")
			}
		})
	}
}

// restateProtectionAnswer writes the answer of a record's check after a test
// changed its assessment or status, as the scanner's writer does
// (analysis.SetProtectionAnswers).
func restateProtectionAnswer(use, finding map[string]any) {
	a := use["assessment"].(map[string]any)
	status, _ := a["status"].(string)
	protection, _ := a["protection"].(string)
	a["protection_answer"], _ = scanmeaning.ProtectionAnswer(status, protection, scanmeaning.OutcomeOf(finding["record_type"].(string), finding["status"].(string)))
}

// restateSharedPlaces gives each saved shared place the final statuses and
// counts of its listed uses after a test changed them, in the scanner's
// order of places: most findings, then most Review, then most entries, then
// ID.
func restateSharedPlaces(report map[string]any) {
	shared, _ := report["shared_code"].(map[string]any)
	if shared == nil {
		return
	}
	status := map[string]string{}
	for _, v := range report["findings"].([]any) {
		f := v.(map[string]any)
		status[f["use_id"].(string)] = f["status"].(string)
	}
	group := func(s string) string {
		switch s {
		case "confirmed_vulnerability":
			return "vulnerable"
		case "confirmed_data_exposure":
			return "exposed"
		case "poor_practice":
			return "poor_practice"
		case "needs_review", "needs_evidence", "supported_potential":
			return "review"
		case "protected_for_claim":
			return "protected"
		}
		return "not_applicable"
	}
	places := shared["places"].([]any)
	for _, v := range places {
		p := v.(map[string]any)
		counts := map[string]float64{"entries": float64(len(p["entries"].([]any)))}
		for _, e := range p["entries"].([]any) {
			e := e.(map[string]any)
			var listed []string
			repair := false
			for _, id := range stringList(e["use_ids"]) {
				if !slices.Contains(listed, status[id]) {
					listed = append(listed, status[id])
				}
				counts[group(status[id])]++
				repair = repair || slices.Contains([]string{"vulnerable", "exposed", "poor_practice"}, group(status[id]))
			}
			if repair {
				counts["entries_to_repair"]++
			}
			slices.Sort(listed)
			e["statuses"] = listed
		}
		out := map[string]any{}
		for _, key := range []string{"entries", "entries_to_repair", "vulnerable", "exposed", "poor_practice", "review", "protected", "not_applicable"} {
			out[key] = counts[key]
		}
		p["counts"] = out
	}
	count := func(p any, key string) float64 { return p.(map[string]any)["counts"].(map[string]any)[key].(float64) }
	slices.SortStableFunc(places, func(a, b any) int {
		for _, keys := range [][]string{{"vulnerable", "exposed"}, {"poor_practice"}, {"review"}, {"entries"}} {
			x, y := 0.0, 0.0
			for _, key := range keys {
				x, y = x+count(a, key), y+count(b, key)
			}
			if x != y {
				if x > y {
					return -1
				}
				return 1
			}
		}
		return strings.Compare(a.(map[string]any)["id"].(string), b.(map[string]any)["id"].(string))
	})
}
