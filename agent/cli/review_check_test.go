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

// TestExposureReviewHistory is R2 on a log: one operation with a record of
// each of the six outcomes (a mixed card) and one status this build does not
// know. The owner's report counts the exposure in its totals as any item,
// lists every record of the card as its own item with its own work ID, in
// status order, and names the status an outcome was recorded under when a
// later scan says another one. The earlier word stays as it was written.
func TestExposureReviewHistory(t *testing.T) {
	dir := newReviewLog(t, "first_log")
	app := synthApp(t, map[string]string{"src/app.js": scenarioSource})
	item := func(work, name, status string) synthItem {
		return synthItem{work, "finding-" + name, "kind_x", status, "GET", "/" + name, "src/app.js", 4}
	}
	first := writeSynthPacket(t, app, item("sc-1", "a", "confirmed_vulnerability"), item("sc-2", "b", "confirmed_data_exposure"), item("sc-7", "g", "a_new_status"))
	at := func(packet, work string, kv ...any) map[string]any {
		m := map[string]any{"packet": packet, "work_ids": []any{work}, "application": app, "by": engineer}
		for i := 0; i < len(kv); i += 2 {
			m[kv[i].(string)] = kv[i+1]
		}
		return m
	}
	runReview(t, 0, "record", dir, at(first, "sc-1", "outcome", safeOutcome("no_change")))
	// Records of one operation may be one weakness, so an agent decides.
	for _, work := range []string{"sc-2", "sc-7"} {
		runReview(t, 0, "check", dir, at(first, work, "different", true, "reason", "Another route with its own record"))
	}
	runReview(t, 0, "start", dir, startRequest(first, app, "sc-2"))
	runReview(t, 0, "finish", dir, finishRequest(first, "passed", "sc-2"))
	runReview(t, 0, "record", dir, at(first, "sc-2", "outcome", safeOutcome("repaired")))
	runReview(t, 0, "record", dir, at(first, "sc-7", "outcome", safeOutcome("no_change")))

	// A later scan: the vulnerability is now an exposure, the unknown word a
	// Review, the exposure stays, and the other four outcomes are new.
	later := writeSynthPacket(t, app, item("sc-11", "a", "confirmed_data_exposure"), item("sc-12", "b", "confirmed_data_exposure"), item("sc-17", "g", "needs_review"),
		item("sc-13", "c", "poor_practice"), item("sc-14", "d", "needs_review"), item("sc-15", "e", "protected_for_claim"), item("sc-16", "f", "not_applicable"))
	report := reportText(t, dir, later)
	for _, want := range []string{
		"| Repaired | 1 | 0 |", "| Left unchanged because the code was found safe | 2 | 0 |",
		"| Scan results that may be an earlier item, not yet decided | 4 | - |", "| Total | 7 | - |",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("the totals lack %q:\n%s", want, reportSection(report, "1. Totals"))
		}
	}
	block := func(name string) string {
		_, rest, ok := strings.Cut(report, "\n- **"+name+"**")
		if !ok {
			t.Fatalf("the report has no item %s:\n%s", name, report)
		}
		body, _, _ := strings.Cut(rest, "\n- **")
		body, _, _ = strings.Cut(body, "\n## ")
		return body
	}
	const before = "Scanner status when its latest outcome was recorded: "
	for name, want := range map[string][2]string{
		"item-1": {"Scanner status: confirmed data exposure.", before + "confirmed vulnerability."},
		"item-2": {"Scanner status: confirmed data exposure.", ""},
		"item-3": {"Scanner status: needs review.", before + "`a_new_status`."},
	} {
		b := block(name)
		if !strings.Contains(b, want[0]) || want[1] != "" && !strings.Contains(b, want[1]) || want[1] == "" && strings.Contains(b, before) {
			t.Errorf("%s reads:%s", name, b)
		}
	}
	// The card's other records, each in its own row, in status order. An
	// agent has not decided yet whether they are the weakness of an item.
	open := reportSection(report, "8. No result yet")
	if n := strings.Count(open, "May be the same weakness as item-1, item-2, item-3"); n != 4 {
		t.Errorf("%d of the 4 other records of the card name the three items:\n%s", n, open)
	}
	last := -1
	for _, want := range []string{"Scanner status: poor practice.", "`sc-13`", "Scanner status: needs review.", "`sc-14`", "Scanner status: protected.", "`sc-15`", "Scanner status: not applicable.", "`sc-16`"} {
		at := strings.Index(open, want)
		if at <= last {
			t.Fatalf("section 8 does not list %q in status order:\n%s", want, open)
		}
		last = at
	}
	if n := strings.Count(report, "file `src/app.js` line 4"); n != 7 {
		t.Errorf("%d items stand at the shared operation, not 7", n)
	}
	// The log keeps the words of its earlier entries.
	if log := readFixtureFile(t, filepath.Join(dir, "log.jsonl")); !strings.Contains(log, `"status":"confirmed_vulnerability"`) || !strings.Contains(log, `"status":"a_new_status"`) {
		t.Error("the log lost an earlier status")
	}
}
