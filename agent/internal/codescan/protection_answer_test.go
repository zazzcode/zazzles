package codescan

import (
	"fmt"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

// TestSavedProtectionAnswer is 350.15 for the Agent's reader: the saved answer
// of a record's check is optional, and when present it is the answer of
// scanmeaning.ProtectionAnswer for the assessment and the outcome of the use's
// own finding. Null, an empty string, another answer and an unknown word are
// refused. The scanner's TestSavedProtectionAnswer applies the same edits.
func TestSavedProtectionAnswer(t *testing.T) {
	raw := sharedCodeCapture(t, "cards")
	// The capture saves the key since C2; the cases start from it without.
	raw = editSharedCode(t, raw, func(r map[string]any) {
		for _, v := range r["uses"].([]any) {
			delete(v.(map[string]any)["assessment"].(map[string]any), "protection_answer")
		}
	})
	answers := map[string]string{
		likeConfirmed: "does_not_protect", // completed, insufficient
		likePractice:  "protects",         // completed, sufficient, beside a Poor practice
		likeProtected: "protects",         // completed, sufficient
		likeReview:    "not_judged",       // not run
	}
	// right writes the function's answer on every assessment.
	right := func(r map[string]any) {
		findings := map[string]map[string]any{}
		for _, v := range r["findings"].([]any) {
			f := v.(map[string]any)
			findings[f["use_id"].(string)] = f
		}
		for _, v := range r["uses"].([]any) {
			u := v.(map[string]any)
			a, f := u["assessment"].(map[string]any), findings[u["id"].(string)]
			protection, _ := a["protection"].(string)
			a["protection_answer"], _ = scanmeaning.ProtectionAnswer(a["status"].(string), protection, scanmeaning.OutcomeOf(f["record_type"].(string), f["status"].(string)))
		}
	}
	record := func(r map[string]any, like string) map[string]any {
		for _, v := range r["uses"].([]any) {
			if u := v.(map[string]any); strings.HasSuffix(u["id"].(string), like) {
				return u["assessment"].(map[string]any)
			}
		}
		t.Fatalf("the capture has no record %s", like)
		return nil
	}
	if r, err := readSharedCodeReport(raw); err != nil {
		t.Fatalf("without the key: %v", err)
	} else {
		for _, u := range r.Uses {
			if u.Assessment.ProtectionAnswer != nil {
				t.Fatalf("without the key: %s reads %q", u.ID, *u.Assessment.ProtectionAnswer)
			}
		}
	}
	r, err := readSharedCodeReport(editSharedCode(t, raw, right))
	if err != nil {
		t.Fatalf("with the key: %v", err)
	}
	for _, u := range r.Uses {
		for like, want := range answers {
			if strings.HasSuffix(u.ID, like) && (u.Assessment.ProtectionAnswer == nil || *u.Assessment.ProtectionAnswer != want) {
				t.Errorf("%s reads %v, want %q", like, u.Assessment.ProtectionAnswer, want)
			}
		}
	}
	for like, own := range answers {
		for _, word := range []any{nil, "", "protects", "does_not_protect", "not_judged", "maybe", "Protects"} {
			if word == own {
				continue
			}
			_, err := readSharedCodeReport(editSharedCode(t, raw, func(r map[string]any) {
				right(r)
				record(r, like)["protection_answer"] = word
			}))
			want := "a saved protection_answer differs from its assessment"
			if word == nil {
				want = "null required member" // the wire reader
			}
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("%s with %s: %v, want %q", like, fmt.Sprintf("%#v", word), err, want)
			}
		}
	}
}
