package cli_test

import (
	"strings"
	"sync"
	"testing"
)

const appSource = "const cp = require('child_process');\nfunction run(a) {\n  cp.exec(a);\n}\nmodule.exports = run;\n"

// TestReviewAttemptLimit is AC-1 and AC-15: the third failed attempt stops,
// a fourth start is refused, concurrent starts on one item reserve exactly
// one attempt, and an unfinished attempt blocks until it is ended as failed.
func TestReviewAttemptLimit(t *testing.T) {
	dir := newReviewLog(t, "first_log")
	app := synthApp(t, map[string]string{"src/app.js": appSource})
	packet := writeSynthPacket(t, app,
		synthItem{"sc-one", "finding-one", "command_execution_candidate", "confirmed_vulnerability", "GET", "/run", "src/app.js", 3},
		synthItem{"sc-two", "finding-two", "path_traversal_candidate", "confirmed_vulnerability", "GET", "/read", "src/app.js", 3})

	result, _ := runReview(t, 0, "check", dir, map[string]any{"packet": packet, "work_ids": []any{"sc-one"}, "application": app})
	if got := itemsOf(result)[0]; got["match"] != "new" || got["next"] != "work" || got["attempts_left"] != float64(3) {
		t.Fatalf("first check = %v", got)
	}
	for attempt := 1; attempt <= 3; attempt++ {
		started, _ := runReview(t, 0, "start", dir, startRequest(packet, app, "sc-one"))
		if got := itemsOf(started)[0]; got["attempt"] != float64(attempt) || got["limit"] != float64(3) {
			t.Fatalf("start %d = %v", attempt, got)
		}
		if _, msg := runReview(t, 1, "start", dir, startRequest(packet, app, "sc-one")); !strings.Contains(msg, "is open") {
			t.Fatalf("second start while open: %s", msg)
		}
		finished, _ := runReview(t, 0, "finish", dir, finishRequest(packet, "failed", "sc-one"))
		got := itemsOf(finished)[0]
		if got["failed"] != float64(attempt) || got["stop"] != (attempt == 3) {
			t.Fatalf("finish %d = %v", attempt, got)
		}
	}
	if _, msg := runReview(t, 1, "start", dir, startRequest(packet, app, "sc-one")); !strings.Contains(msg, "three failed attempts") {
		t.Fatalf("fourth start: %s", msg)
	}
	result, _ = runReview(t, 0, "check", dir, map[string]any{"packet": packet, "work_ids": []any{"sc-one"}, "application": app})
	if got := itemsOf(result)[0]; got["match"] != "same" || got["next"] != "skip" || got["attempts_left"] != float64(0) {
		t.Fatalf("check after the limit = %v", got)
	}
	for _, kind := range []string{"repaired", "no_change"} {
		req := map[string]any{"packet": packet, "work_ids": []any{"sc-one"}, "application": app, "outcome": safeOutcome(kind), "by": engineer}
		if _, msg := runReview(t, 1, "record", dir, req); !strings.Contains(msg, "no attempts are left") {
			t.Errorf("%s after the third failure: %s", kind, msg)
		}
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	wins := 0
	for range 12 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if code, _ := reviewCode(t, "start", dir, startRequest(packet, app, "sc-two")); code == 0 {
				mu.Lock()
				wins++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if wins != 1 {
		t.Fatalf("%d concurrent starts succeeded, want 1", wins)
	}
	result, _ = runReview(t, 0, "check", dir, map[string]any{"packet": packet, "work_ids": []any{"sc-two"}, "application": app})
	if got := itemsOf(result)[0]; got["next"] != "skip" || got["open_attempt"] == nil {
		t.Fatalf("an open attempt does not block: %v", got)
	}
	finished, _ := runReview(t, 0, "finish", dir, finishRequest(packet, "failed", "sc-two"))
	if got := itemsOf(finished)[0]; got["failed"] != float64(1) || got["stop"] != false {
		t.Fatalf("ending an abandoned attempt = %v", got)
	}
}
