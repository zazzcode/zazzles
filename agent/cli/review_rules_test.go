package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestReviewLogStart is AC-12: init needs a reason and refuses an existing
// log; a lost log allows no attempt until the owner answers, and the report
// says when and why the log began and that earlier attempts are unknown.
func TestReviewLogStart(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "review")
	for _, bad := range []map[string]any{{"by": engineer}, {"reason": "fresh", "by": engineer}, {"reason": "first_log"}} {
		if _, msg := runReview(t, 1, "init", dir, bad); msg == "" {
			t.Errorf("init accepted %v", bad)
		}
		if _, err := os.Stat(dir); !os.IsNotExist(err) {
			t.Fatalf("a refused init left %s", dir)
		}
	}
	runReview(t, 0, "init", dir, map[string]any{"reason": "previous_log_lost", "by": engineer})
	if _, msg := runReview(t, 1, "init", dir, map[string]any{"reason": "first_log", "by": engineer}); !strings.Contains(msg, "already exists") {
		t.Fatalf("second init: %s", msg)
	}
	info, err := os.Stat(dir)
	if err != nil || info.Mode().Perm() != 0o700 {
		t.Fatalf("log directory mode: %v %v", info, err)
	}
	app := synthApp(t, map[string]string{"src/app.js": appSource})
	packet := writeSynthPacket(t, app,
		synthItem{"sc-one", "finding-one", "command_execution_candidate", "confirmed_vulnerability", "GET", "/run", "src/app.js", 3},
		synthItem{"sc-two", "finding-two", "xss_candidate", "poor_practice", "GET", "/page", "src/app.js", 3})
	next, why, item := checkNext(t, dir, packet, app, "sc-one")
	if next != "skip" || item["prior_attempts"] != "unknown" || item["attempts_left"] != float64(0) || !strings.Contains(why, "unknown") {
		t.Fatalf("a new item in a lost log: %v", item)
	}
	if _, msg := runReview(t, 1, "start", dir, startRequest(packet, app, "sc-one")); !strings.Contains(msg, "unknown") {
		t.Fatalf("start in a lost log: %s", msg)
	}
	if _, msg := runReview(t, 1, "record", dir, map[string]any{"packet": packet, "work_ids": []any{"sc-one"}, "application": app,
		"outcome": safeOutcome("no_change"), "by": engineer}); !strings.Contains(msg, "unknown") {
		t.Fatalf("no_change in a lost log: %s", msg)
	}
	runReview(t, 0, "answer", dir, map[string]any{"packet": packet, "work_ids": []any{"sc-one"}, "decision": "more_attempts",
		"words": "Try again.", "entered_by": "lead", "by": owner})
	runReview(t, 0, "start", dir, startRequest(packet, app, "sc-one"))
	runReview(t, 0, "report", dir, map[string]any{"packets": []any{map[string]any{"packet": packet}}})
	raw, err := os.ReadFile(filepath.Join(dir, "REPORT.md"))
	if err != nil {
		t.Fatal(err)
	}
	report := string(raw)
	head, _, _ := strings.Cut(report, "## 1.")
	for _, want := range []string{"because an earlier log existed and was lost", "**The earlier log was lost.**"} {
		if !strings.Contains(head, want) {
			t.Errorf("report top omits %q:\n%s", want, head)
		}
	}
	if !strings.Contains(report, "Attempts made before this log began are unknown.") || !strings.Contains(report, "May agents try again") {
		t.Errorf("items do not say that earlier attempts are unknown:\n%s", report)
	}
}

// TestReviewSharedAttempt is AC-13: one start for several items reserves one
// attempt, finish must name the same items, and a failure counts for each.
func TestReviewSharedAttempt(t *testing.T) {
	dir := newReviewLog(t, "first_log")
	app := synthApp(t, map[string]string{"src/app.js": appSource})
	packet := writeSynthPacket(t, app,
		synthItem{"sc-one", "finding-one", "command_execution_candidate", "confirmed_vulnerability", "GET", "/one", "src/app.js", 3},
		synthItem{"sc-two", "finding-two", "command_execution_candidate", "confirmed_vulnerability", "GET", "/two", "src/app.js", 3})
	started, _ := runReview(t, 0, "start", dir, startRequest(packet, app, "sc-one", "sc-two"))
	if len(itemsOf(started)) != 2 {
		t.Fatalf("start = %v", started)
	}
	if _, msg := runReview(t, 1, "finish", dir, finishRequest(packet, "failed", "sc-one")); !strings.Contains(msg, "exactly the items") {
		t.Fatalf("finish of one item of a shared attempt: %s", msg)
	}
	finished, _ := runReview(t, 0, "finish", dir, finishRequest(packet, "failed", "sc-one", "sc-two"))
	for _, it := range itemsOf(finished) {
		if it["failed"] != float64(1) {
			t.Errorf("a shared failure does not count for %v", it)
		}
	}
}

// TestReviewReachAnswers is AC-14: repaired and no_change are refused with an
// open, "yes", unexplained or missing reach answer, and the error names
// needs_owner.
func TestReviewReachAnswers(t *testing.T) {
	dir := newReviewLog(t, "first_log")
	app := synthApp(t, map[string]string{"src/app.js": appSource})
	packet := writeSynthPacket(t, app,
		synthItem{"sc-one", "finding-one", "command_execution_candidate", "confirmed_vulnerability", "GET", "/one", "src/app.js", 3})
	runReview(t, 0, "start", dir, startRequest(packet, app, "sc-one"))
	runReview(t, 0, "finish", dir, finishRequest(packet, "passed", "sc-one"))
	cases := map[string]any{
		"open":        []any{map[string]any{"caller": "GET /one", "reach": "open", "evidence": "not checked"}},
		"yes":         []any{map[string]any{"caller": "GET /one", "reach": "yes", "evidence": "reads every file"}},
		"unexplained": []any{map[string]any{"caller": "GET /one", "reach": "no", "evidence": ""}},
		"one of two":  []any{map[string]any{"caller": "GET /one", "reach": "no", "evidence": "fixed list"}, map[string]any{"caller": "GET /two", "reach": "open", "evidence": ""}},
		"missing":     nil,
	}
	for name, callers := range cases {
		for _, kind := range []string{"repaired", "no_change"} {
			o := safeOutcome(kind)
			if callers == nil {
				delete(o, "callers")
			} else {
				o["callers"] = callers
			}
			req := map[string]any{"packet": packet, "work_ids": []any{"sc-one"}, "application": app, "outcome": o, "by": engineer}
			if _, msg := runReview(t, 1, "record", dir, req); !strings.Contains(msg, "needs_owner") {
				t.Errorf("%s %s: %s", name, kind, msg)
			}
		}
	}
	runReview(t, 0, "record", dir, map[string]any{"packet": packet, "work_ids": []any{"sc-one"}, "application": app, "outcome": safeOutcome("repaired"), "by": engineer})
}
