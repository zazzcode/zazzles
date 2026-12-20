package cli_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// checkNext runs check for one item and returns next and the reasons.
func checkNext(t *testing.T, dir, packet, app, work string, failing ...string) (string, string, map[string]any) {
	t.Helper()
	req := map[string]any{"packet": packet, "work_ids": []any{work}, "application": app}
	if len(failing) > 0 {
		req["failing_tests"], req["by"] = failing, engineer
	}
	result, _ := runReview(t, 0, "check", dir, req)
	got := itemsOf(result)[0]
	next, _ := got["next"].(string)
	return next, scanJSONText(t, got["reasons"]), got
}

func rewriteApp(t *testing.T, app, old, new string) {
	t.Helper()
	editFile(t, filepath.Join(app, "src", "app.js"), func(b []byte) []byte {
		if !strings.Contains(string(b), old) {
			t.Fatalf("app does not hold %q", old)
		}
		return []byte(strings.Replace(string(b), old, new, 1))
	})
}

// TestReviewCheck is AC-3: a verifier's disagreement fails the passed attempt
// of repaired and adds a failed attempt to no_change, and every row of the
// next table holds.
func TestReviewCheck(t *testing.T) {
	dir := newReviewLog(t, "first_log")
	app := synthApp(t, map[string]string{"src/app.js": scenarioSource})
	names := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j"}
	var items []synthItem
	for _, n := range names {
		status := "confirmed_vulnerability"
		if n == "b" || n == "d" {
			status = "poor_practice"
		}
		items = append(items, synthItem{"sc-" + n, "finding-" + n, "kind_" + n, status, "GET", "/" + n, "src/app.js", 4})
	}
	packet := writeSynthPacket(t, app, items...)
	at := func(work string, kv ...any) map[string]any {
		m := map[string]any{"packet": packet, "work_ids": []any{work}, "application": app}
		for i := 0; i < len(kv); i += 2 {
			m[kv[i].(string)] = kv[i+1]
		}
		return m
	}
	disagree := map[string]any{"agrees": false, "reason": "a second caller still reaches the command"}

	runReview(t, 0, "start", dir, startRequest(packet, app, "sc-a"))
	runReview(t, 0, "finish", dir, finishRequest(packet, "passed", "sc-a"))
	runReview(t, 0, "record", dir, at("sc-a", "outcome", safeOutcome("repaired"), "by", engineer))
	runReview(t, 0, "record", dir, at("sc-a", "verified", disagree, "by", verifier))
	for _, n := range []string{"b", "c", "d", "e", "h", "j"} {
		runReview(t, 0, "record", dir, at("sc-"+n, "outcome", safeOutcome("no_change"), "by", engineer))
	}
	runReview(t, 0, "record", dir, at("sc-b", "verified", disagree, "by", verifier))
	runReview(t, 0, "record", dir, at("sc-f", "outcome", map[string]any{"outcome": "needs_owner", "reachable": "unknown",
		"question": "May a user read another user's file?", "options": []any{"No", "Yes"}, "recommendation": "No"}, "by", engineer))
	for range 3 {
		runReview(t, 0, "start", dir, startRequest(packet, app, "sc-g"))
		runReview(t, 0, "finish", dir, finishRequest(packet, "failed", "sc-g"))
	}
	runReview(t, 0, "record", dir, at("sc-g", "outcome", map[string]any{"outcome": "attempts_used", "reachable": "the command"}, "by", engineer))
	runReview(t, 0, "answer", dir, map[string]any{"packet": packet, "work_ids": []any{"sc-h"}, "decision": "leave",
		"words": "Leave it.", "entered_by": "lead", "by": owner})
	gap := map[string]any{"kind": "strategy_gap", "text": "No card fits a listing command"}
	runReview(t, 0, "record", dir, at("sc-c", "note", gap, "by", engineer))
	runReview(t, 0, "record", dir, at("sc-i", "note", gap, "by", engineer))

	want := map[string]string{"a": "recheck", "b": "recheck", "c": "skip", "d": "skip", "e": "skip", "f": "skip", "g": "skip",
		"h": "skip", "i": "work", "j": "skip"}
	for n, next := range want {
		if got, why, item := checkNext(t, dir, packet, app, "sc-"+n); got != next {
			t.Errorf("%s: next %s, want %s (%s, %v)", n, got, next, why, item)
		}
	}
	if _, why, item := checkNext(t, dir, packet, app, "sc-a"); item["failed"] != float64(1) || !strings.Contains(why, "verifier rejected") {
		t.Errorf("a disputed repair is not a failed attempt: %v", item)
	}
	if _, why, item := checkNext(t, dir, packet, app, "sc-b"); item["failed"] != float64(1) || !strings.Contains(why, "verifier rejected") {
		t.Errorf("a disputed no_change does not use an attempt: %v", item)
	}
	if _, msg := runReview(t, 1, "record", dir, at("sc-a", "outcome", safeOutcome("repaired"), "by", engineer)); !strings.Contains(msg, "passed attempt") {
		t.Errorf("repaired is recorded again after the dispute: %s", msg)
	}

	risen := writeSynthPacket(t, app, synthItem{"sc-d2", "finding-d", "kind_d", "confirmed_vulnerability", "GET", "/d", "src/app.js", 4})
	if got, why, _ := checkNext(t, dir, risen, app, "sc-d2"); got != "recheck" || !strings.Contains(why, "rose") {
		t.Errorf("a risen status: %s %s", got, why)
	}
	lower := writeSynthPacket(t, app, synthItem{"sc-d3", "finding-d", "kind_d", "needs_review", "GET", "/d", "src/app.js", 4})
	if got, _, _ := checkNext(t, dir, lower, app, "sc-d3"); got != "skip" {
		t.Errorf("a lower status reopens the item: %s", got)
	}
	if got, why, _ := checkNext(t, dir, packet, app, "sc-e", "rejects a shell operator"); got != "recheck" || !strings.Contains(why, "pins the latest outcome failed") {
		t.Errorf("a failing pinning test: %s %s", got, why)
	}

	rewriteApp(t, app, "return 1;", "return 2;")
	if got, why, _ := checkNext(t, dir, packet, app, "sc-c"); got != "skip" {
		t.Errorf("a neighbor's edit reopens the item: %s %s", got, why)
	}
	rewriteApp(t, app, "cp.execFile('ls', [name]);", "cp.execFile('ls', ['--', name]);")
	if got, why, _ := checkNext(t, dir, packet, app, "sc-j"); got != "recheck" || !strings.Contains(why, "operation's text") {
		t.Errorf("a changed operation: %s %s", got, why)
	}
	rewriteApp(t, app, "  if (!/^[a-z]+$/.test(name)) throw new Error('bad name');\n", "")
	for _, n := range []string{"c", "h"} {
		if got, why, _ := checkNext(t, dir, packet, app, "sc-"+n); got != "recheck" || !strings.Contains(why, "protective line") {
			t.Errorf("%s: a removed protective line: %s %s", n, got, why)
		}
	}
	os.Remove(filepath.Join(app, "src", "app.js"))
	if got, _, _ := checkNext(t, dir, packet, app, "sc-c"); got != "recheck" {
		t.Errorf("an unreadable file does not recheck: %s", got)
	}
}

// TestExposureReviewRecheck is R1 for the review log: an item whose status
// rises to either top status is proven again, a change between the two top
// statuses says that the claim changed, and an exposure that stays one is
// settled. Every other reason of a recheck stays.
func TestExposureReviewRecheck(t *testing.T) {
	const vulnerability, exposure = "confirmed_vulnerability", "confirmed_data_exposure"
	for _, tc := range []struct{ before, after, next, reason string }{
		{"needs_review", exposure, "recheck", "the status rose to confirmed_data_exposure"},
		{"poor_practice", exposure, "recheck", "the status rose to confirmed_data_exposure"},
		{"poor_practice", vulnerability, "recheck", "the status rose to confirmed_vulnerability"},
		{vulnerability, exposure, "recheck", "the claim changed from confirmed_vulnerability to confirmed_data_exposure"},
		{exposure, vulnerability, "recheck", "the claim changed from confirmed_data_exposure to confirmed_vulnerability"},
		{exposure, exposure, "skip", ""},
		{exposure, "poor_practice", "skip", ""},
		{vulnerability, "a_new_status", "skip", ""},
		{"a_new_status", exposure, "recheck", "the status rose to confirmed_data_exposure"},
	} {
		t.Run(tc.before+" to "+tc.after, func(t *testing.T) {
			dir := newReviewLog(t, "first_log")
			app := synthApp(t, map[string]string{"src/app.js": scenarioSource})
			packet := func(work, status string) string {
				return writeSynthPacket(t, app, synthItem{work, "finding-x", "kind_x", status, "GET", "/x", "src/app.js", 4})
			}
			runReview(t, 0, "record", dir, map[string]any{"packet": packet("sc-1", tc.before), "work_ids": []any{"sc-1"}, "application": app,
				"outcome": safeOutcome("no_change"), "by": engineer})
			later := packet("sc-2", tc.after)
			next, _, item := checkNext(t, dir, later, app, "sc-2")
			want := []string{}
			if tc.reason != "" {
				want = append(want, tc.reason)
			}
			if reasons := stringList(item["reasons"]); next != tc.next || !slices.Equal(reasons, want) {
				t.Errorf("next %s with the reasons %q, want %s with %q", next, reasons, tc.next, want)
			}
			// A protective line that is gone is a reason beside it.
			rewriteApp(t, app, "  if (!/^[a-z]+$/.test(name)) throw new Error('bad name');\n", "")
			next, why, item := checkNext(t, dir, later, app, "sc-2")
			if reasons := stringList(item["reasons"]); next != "recheck" || len(reasons) <= len(want) || !slices.Equal(reasons[:len(want)], want) || !strings.Contains(why, "protective line") {
				t.Errorf("without the protective line: %s with the reasons %q", next, reasons)
			}
		})
	}
}
