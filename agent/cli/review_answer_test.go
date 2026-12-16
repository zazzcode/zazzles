package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func useThreeAttempts(t *testing.T, dir, packet, app, work string) {
	t.Helper()
	for range 3 {
		runReview(t, 0, "start", dir, startRequest(packet, app, work))
		runReview(t, 0, "finish", dir, finishRequest(packet, "failed", work))
	}
}

// TestReviewAnswer is AC-5 and AC-15: change and more_attempts allow three
// more attempts, leave allows none, each answer appears in the next report
// and not in the one after; after the third failure only an answer reopens
// no_change.
func TestReviewAnswer(t *testing.T) {
	dir := newReviewLog(t, "first_log")
	app := synthApp(t, map[string]string{"src/app.js": scenarioSource})
	var items []synthItem
	for _, n := range []string{"more", "change", "leave"} {
		items = append(items, synthItem{"sc-" + n, "finding-" + n, "kind_" + n, "confirmed_vulnerability", "GET", "/" + n, "src/app.js", 4})
	}
	packet := writeSynthPacket(t, app, items...)
	answer := func(work, decision string) {
		runReview(t, 0, "answer", dir, map[string]any{"packet": packet, "work_ids": []any{work}, "decision": decision,
			"words": "Owner says: " + decision, "entered_by": "lead", "by": owner})
	}
	useThreeAttempts(t, dir, packet, app, "sc-more")
	useThreeAttempts(t, dir, packet, app, "sc-leave")
	runReview(t, 0, "record", dir, map[string]any{"packet": packet, "work_ids": []any{"sc-change"}, "application": app, "by": engineer,
		"outcome": map[string]any{"outcome": "needs_owner", "reachable": "unknown", "question": "Which hosts?", "options": []any{"One"}, "recommendation": "One"}})
	if _, msg := runReview(t, 1, "start", dir, startRequest(packet, app, "sc-change")); !strings.Contains(msg, "waiting for the owner") {
		t.Fatalf("start on needs_owner: %s", msg)
	}
	answer("sc-more", "more_attempts")
	answer("sc-change", "change")
	answer("sc-leave", "leave")
	for _, work := range []string{"sc-more", "sc-change"} {
		if next, _, item := checkNext(t, dir, packet, app, work); next != "work" || item["attempts_left"] != float64(3) {
			t.Fatalf("%s after the answer: %v", work, item)
		}
	}
	if next, _, _ := checkNext(t, dir, packet, app, "sc-leave"); next != "skip" {
		t.Fatalf("leave: next %s", next)
	}
	if _, msg := runReview(t, 1, "start", dir, startRequest(packet, app, "sc-leave")); !strings.Contains(msg, "three failed attempts") {
		t.Fatalf("start after leave: %s", msg)
	}
	runReview(t, 0, "record", dir, map[string]any{"packet": packet, "work_ids": []any{"sc-more"}, "application": app, "by": engineer,
		"outcome": safeOutcome("no_change")})
	useThreeAttempts(t, dir, packet, app, "sc-change")
	if _, msg := runReview(t, 1, "start", dir, startRequest(packet, app, "sc-change")); !strings.Contains(msg, "three failed attempts") {
		t.Fatalf("a fourth attempt after change: %s", msg)
	}

	report := func() string {
		runReview(t, 0, "report", dir, map[string]any{"packets": []any{map[string]any{"packet": packet}}})
		raw, err := os.ReadFile(filepath.Join(dir, "REPORT.md"))
		if err != nil {
			t.Fatal(err)
		}
		_, answers, _ := strings.Cut(string(raw), "## 9.")
		answers, _, _ = strings.Cut(answers, "## 10.")
		return answers
	}
	first := report()
	for _, d := range []string{"more_attempts", "change", "leave"} {
		if !strings.Contains(first, "Owner says: "+d) {
			t.Errorf("the report omits the answer %s:\n%s", d, first)
		}
	}
	if second := report(); strings.Contains(second, "Owner says") {
		t.Errorf("answers repeat after they were reported:\n%s", second)
	}
}
