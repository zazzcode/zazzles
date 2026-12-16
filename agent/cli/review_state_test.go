package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// reportText writes the report of the named packets and returns it.
func reportText(t *testing.T, dir string, packets ...string) string {
	t.Helper()
	var refs []any
	for _, p := range packets {
		refs = append(refs, map[string]any{"packet": p})
	}
	runReview(t, 0, "report", dir, map[string]any{"packets": refs})
	return readFixtureFile(t, filepath.Join(dir, "REPORT.md"))
}

func reportSection(report, title string) string {
	_, rest, _ := strings.Cut(report, "\n## "+title)
	body, _, _ := strings.Cut(rest, "\n## ")
	return body
}

type fixture struct {
	dir, app, packet string
}

func newFixture(t *testing.T, reason string, items ...synthItem) fixture {
	t.Helper()
	f := fixture{dir: newReviewLog(t, reason), app: synthApp(t, map[string]string{"src/app.js": scenarioSource})}
	f.packet = writeSynthPacket(t, f.app, items...)
	return f
}

func (f fixture) at(work string, kv ...any) map[string]any {
	m := map[string]any{"packet": f.packet, "work_ids": []any{work}, "application": f.app}
	for i := 0; i < len(kv); i += 2 {
		m[kv[i].(string)] = kv[i+1]
	}
	return m
}

func (f fixture) repair(t *testing.T, work string) {
	t.Helper()
	runReview(t, 0, "start", f.dir, startRequest(f.packet, f.app, work))
	runReview(t, 0, "finish", f.dir, finishRequest(f.packet, "passed", work))
	runReview(t, 0, "record", f.dir, f.at(work, "outcome", safeOutcome("repaired"), "by", engineer))
}

// cmdItem is a command finding; each name has its own operation line.
func cmdItem(n, route string) synthItem {
	return synthItem{"sc-" + n, "finding-" + n, "command_execution_candidate", "confirmed_vulnerability", "GET", route, "src/app.js", 2 + len(n) + int(n[0]-'a')}
}

// TestReviewSupersede is findings 1 and 2: a verifier's rejection gets its
// own row and section; a later attempt or a failing pinning test supersedes
// an accepted outcome and its verification, and the report says so.
func TestReviewSupersede(t *testing.T) {
	f := newFixture(t, "first_log", cmdItem("a", "/a"), cmdItem("b", "/b"), cmdItem("c", "/c"))
	accept := map[string]any{"agrees": true, "reason": "attack refused"}
	for _, w := range []string{"sc-a", "sc-b", "sc-c"} {
		f.repair(t, w)
	}
	runReview(t, 0, "record", f.dir, f.at("sc-a", "verified", accept, "by", namedVerifier))
	runReview(t, 0, "record", f.dir, f.at("sc-b", "verified", accept, "by", namedVerifier))
	runReview(t, 0, "record", f.dir, f.at("sc-c", "verified", map[string]any{"agrees": false, "reason": "the second caller is open"}, "by", namedVerifier))
	runReview(t, 0, "check", f.dir, f.at("sc-a", "failing_tests", []any{"rejects a shell operator"}, "by", engineer))
	stale := standingOutcome(t, f.dir, f.at("sc-b"))
	runReview(t, 0, "start", f.dir, startRequest(f.packet, f.app, "sc-b"))
	staleAccept := map[string]any{"agrees": true, "reason": "attack refused", "outcome_seq": stale}
	if _, msg := runReview(t, 1, "record", f.dir, f.at("sc-b", "verified", staleAccept, "by", namedVerifier)); !strings.Contains(msg, "no longer stands") {
		t.Fatalf("a superseded outcome was verified: %s", msg)
	}
	report := reportText(t, f.dir, f.packet)
	if v := reportSection(report, "5. Safe according to the verifier"); strings.Contains(v, "item-") {
		t.Errorf("superseded outcomes stay verified:\n%s", v)
	}
	if !strings.Contains(reportSection(report, "1. Totals"), "| Rejected by the verifier, to be done again | 1 |") {
		t.Errorf("totals:\n%s", report)
	}
	rejected := reportSection(report, "4. Rejected")
	if !strings.Contains(rejected, "item-3") || !strings.Contains(rejected, "the second caller is open") || !strings.Contains(rejected, "second reviewer") {
		t.Errorf("rejected section:\n%s", rejected)
	}
	none := reportSection(report, "8. No result yet")
	if !strings.Contains(none, "a test that pins it failed") || !strings.Contains(none, "Attempt open since log line") {
		t.Errorf("no-result section:\n%s", none)
	}
	if !strings.Contains(readFixtureFile(t, filepath.Join(f.dir, "log.jsonl")), `"event":"test_failed"`) {
		t.Error("the failing pinning test is not logged")
	}
}

// TestReviewVerifierIdentity: a verifier with the engineer's name is refused.
func TestReviewVerifierIdentity(t *testing.T) {
	f := newFixture(t, "first_log", cmdItem("a", "/a"))
	named := map[string]any{"role": "engineer", "name": "agent seven", "branch": "fix", "commit": strings.Repeat("a", 40)}
	runReview(t, 0, "start", f.dir, startRequest(f.packet, f.app, "sc-a"))
	runReview(t, 0, "finish", f.dir, finishRequest(f.packet, "passed", "sc-a"))
	runReview(t, 0, "record", f.dir, f.at("sc-a", "outcome", safeOutcome("repaired"), "by", named))
	same := map[string]any{"role": "verifier", "name": "agent seven", "branch": "fix", "commit": strings.Repeat("a", 40)}
	if _, msg := runReview(t, 1, "record", f.dir, f.at("sc-a", "verified", map[string]any{"agrees": true, "reason": "ok"}, "by", same)); !strings.Contains(msg, "another verifier") {
		t.Fatalf("same identity: %s", msg)
	}
	runReview(t, 0, "record", f.dir, f.at("sc-a", "verified", map[string]any{"agrees": true, "reason": "ok"}, "by", namedVerifier))
	if strings.Contains(reportText(t, f.dir, f.packet), "were not both given") {
		t.Error("two named identities are marked as indistinct")
	}
}

// TestReviewMatchRule is finding 4: an earlier item is certainly another only
// when its first entry is another finding of this scan, and the result says
// so; an item that reached this scan by continues stays possible; a wrong
// continues is corrected visibly and keeps the failed attempts.
func TestReviewMatchRule(t *testing.T) {
	f := newFixture(t, "first_log", cmdItem("a", "/run"), cmdItem("b", "/run"))
	runReview(t, 0, "start", f.dir, startRequest(f.packet, f.app, "sc-a"))
	runReview(t, 0, "finish", f.dir, finishRequest(f.packet, "failed", "sc-a"))
	_, _, got := checkNext(t, f.dir, f.packet, f.app, "sc-b")
	if got["match"] != "new" || got["decided_by"] == nil || len(got["excluded"].([]any)) != 1 {
		t.Fatalf("same scan: %v", got)
	}
	a := cmdItem("a", "/run")
	shared := writeSynthPacket(t, f.app, a, synthItem{"sc-s", "finding-s", a.kind, a.status, "GET", "/other", a.file, a.line})
	_, why, got := checkNext(t, f.dir, shared, f.app, "sc-s")
	if got["match"] != "possible" || !strings.Contains(why, "same operation") {
		t.Fatalf("a finding of the same scan at the same operation must stay possible: %v", got)
	}
	runReview(t, 0, "start", f.dir, startRequest(f.packet, f.app, "sc-b"))
	runReview(t, 0, "finish", f.dir, finishRequest(f.packet, "failed", "sc-b"))

	later := writeScanPacket(t, f.app, strings.Repeat("d", 64), cmdItem("a2", "/run"), cmdItem("b2", "/run"))
	runReview(t, 0, "check", f.dir, map[string]any{"packet": later, "work_ids": []any{"sc-a2"}, "application": f.app, "continues": "item-1", "by": engineer})
	_, _, got = checkNext(t, f.dir, later, f.app, "sc-b2")
	if got["match"] != "possible" || len(got["candidates"].([]any)) != 2 {
		t.Fatalf("an item joined by continues must stay possible: %v", got)
	}
	runReview(t, 0, "check", f.dir, map[string]any{"packet": later, "work_ids": []any{"sc-b2"}, "application": f.app, "continues": "item-1", "by": engineer})
	if _, msg := runReview(t, 1, "check", f.dir, map[string]any{"packet": f.packet, "work_ids": []any{"sc-a"}, "application": f.app,
		"corrects": "item-1", "different": true, "reason": "first finding", "by": engineer}); msg == "" {
		t.Fatal("a correction of the item's first finding was accepted")
	}
	result, _ := runReview(t, 0, "check", f.dir, map[string]any{"packet": later, "work_ids": []any{"sc-b2"}, "application": f.app,
		"corrects": "item-1", "different": true, "reason": "The second call was joined to the first by mistake", "by": engineer})
	if got := itemsOf(result)[0]; got["item"] != "item-3" || got["failed"] != float64(1) {
		t.Fatalf("corrected item: %v", got)
	}
	decisions := reportSection(reportText(t, f.dir, later), "9. Answers")
	for _, want := range []string{"called the same item as item-1", "item-3 was first joined to item-1", "by mistake"} {
		if !strings.Contains(decisions, want) {
			t.Errorf("decisions omit %q:\n%s", want, decisions)
		}
	}
}

// TestReviewAnswersShown is finding 5: change and more_attempts only while
// the item waits for the owner; every answer is in the item's block with its
// words, who entered it and when; total failed attempts survive an answer;
// reopened items are listed.
func TestReviewAnswersShown(t *testing.T) {
	f := newFixture(t, "first_log", cmdItem("a", "/a"), cmdItem("b", "/b"))
	answer := func(work, decision string, want int) string {
		_, msg := runReview(t, want, "answer", f.dir, map[string]any{"packet": f.packet, "work_ids": []any{work}, "decision": decision,
			"words": "Owner on " + work + ": " + decision, "entered_by": "the lead", "by": owner})
		return msg
	}
	if msg := answer("sc-a", "more_attempts", 1); !strings.Contains(msg, "waits for the owner") {
		t.Fatalf("an answer to a new item: %s", msg)
	}
	f.repair(t, "sc-b")
	if msg := answer("sc-b", "change", 1); !strings.Contains(msg, "waits for the owner") {
		t.Fatalf("change on a repaired item: %s", msg)
	}
	useThreeAttempts(t, f.dir, f.packet, f.app, "sc-a")
	answer("sc-a", "more_attempts", 0)
	report := reportText(t, f.dir, f.packet)
	none := reportSection(report, "8. No result yet")
	for _, want := range []string{"Failed attempts: 3 in total, 3 more allowed now", "Owner on sc-a: more_attempts", "entered by `the lead`", "Reopened by your answer"} {
		if !strings.Contains(none, want) {
			t.Errorf("item block omits %q:\n%s", want, none)
		}
	}
	if !strings.Contains(reportText(t, f.dir, f.packet), "Owner on sc-a") {
		t.Error("an answer disappears from the item after it was reported once")
	}
}

// TestReviewReportNewestPacket is finding 7: two packets that match one log
// item give one row, with every fact from the later packet in the request.
func TestReviewReportNewestPacket(t *testing.T) {
	f := newFixture(t, "first_log", cmdItem("a", "/a"))
	f.repair(t, "sc-a")
	newer := writeScanPacket(t, f.app, strings.Repeat("d", 64),
		synthItem{"sc-new", "finding-a", "command_execution_candidate", "needs_review", "GET", "/a", "src/moved.js", 9})
	report := reportText(t, f.dir, f.packet, newer)
	if !strings.Contains(reportSection(report, "1. Totals"), "| Total | 1 |") {
		t.Fatalf("one item counted twice:\n%s", report)
	}
	block := reportSection(report, "6. Safe")
	if !strings.Contains(block, "`src/moved.js` line 9") || !strings.Contains(block, "`sc-new`") || !strings.Contains(block, "needs review") || strings.Contains(block, "sc-a`") {
		t.Errorf("facts are not all from the newer packet:\n%s", block)
	}
}

// TestReviewHiddenCharacters: direction and control characters in packet
// fields are written as escapes in the log and the report, and refused in
// requests.
func TestReviewHiddenCharacters(t *testing.T) {
	f := newFixture(t, "first_log")
	f.packet = writeSynthPacket(t, f.app, synthItem{"sc-a", "finding-a", "command_execution_candidate", "confirmed_vulnerability",
		"GET", "/a\u061cb\u202ec\u2066d", "src/app.js", 4})
	runReview(t, 0, "start", f.dir, startRequest(f.packet, f.app, "sc-a"))
	report := reportText(t, f.dir, f.packet)
	for name, text := range map[string]string{"log": readFixtureFile(t, filepath.Join(f.dir, "log.jsonl")), "report": report} {
		if strings.ContainsAny(text, "\u061c\u202e\u2066") || !strings.Contains(text, `u{061C}`) {
			t.Errorf("%s keeps hidden characters or loses their escape", name)
		}
	}
	req := startRequest(f.packet, f.app, "sc-a")
	req["approach"] = "bind \u061c values"
	if code, _ := reviewCode(t, "start", f.dir, req); code != 1 {
		t.Error("a request with U+061C was accepted")
	}
	_ = os.Remove
}

// TestReviewLostLogScope: one owner's sentence settles the lost-log question.
// more_attempts covers every item, also later ones; leave covers only the
// scan it was asked about; a later log-wide answer replaces an earlier one.
func TestReviewLostLogScope(t *testing.T) {
	f := newFixture(t, "previous_log_lost", cmdItem("a", "/a"), cmdItem("b", "/b"))
	report := reportText(t, f.dir, f.packet)
	if q := reportSection(report, "2. Questions for you"); strings.Count(q, "May agents try again") != 1 || !strings.Contains(q, "`sc-a`") || !strings.Contains(q, "`sc-b`") {
		t.Fatalf("the lost-log question is not asked once for both items:\n%s", q)
	}
	scope := func(decision string) map[string]any {
		return map[string]any{"scope": "log", "packet": f.packet, "decision": decision, "words": "Owner: " + decision, "entered_by": "the lead", "by": owner}
	}
	if _, msg := runReview(t, 1, "answer", newReviewLog(t, "first_log"), scope("leave")); !strings.Contains(msg, "lost log") {
		t.Fatalf("a log answer on a first log: %s", msg)
	}
	later := writeScanPacket(t, f.app, strings.Repeat("d", 64), cmdItem("c", "/c"))
	runReview(t, 0, "answer", f.dir, scope("leave"))
	if next, why, _ := checkNext(t, f.dir, f.packet, f.app, "sc-a"); next != "skip" || !strings.Contains(why, "leave the results of the scan") {
		t.Fatalf("leave does not cover the scan it was asked about: %s %s", next, why)
	}
	if next, why, _ := checkNext(t, f.dir, later, f.app, "sc-c"); next != "skip" || !strings.Contains(why, "earlier attempts are unknown") {
		t.Fatalf("leave covers a later finding: %s %s", next, why)
	}
	runReview(t, 0, "answer", f.dir, scope("more_attempts"))
	if next, why, got := checkNext(t, f.dir, later, f.app, "sc-c"); next != "work" || got["attempts_left"] != float64(3) || !strings.Contains(why, "allows attempts") {
		t.Fatalf("after the replacing answer: %v", got)
	}
	runReview(t, 0, "start", f.dir, startRequest(later, f.app, "sc-c"))
	report = reportText(t, f.dir, f.packet, later)
	if strings.Contains(report, "May agents try again") || strings.Count(reportSection(report, "9. Answers"), "the lost-log question about the scan") != 2 {
		t.Errorf("after the log answers:\n%s", report)
	}
}
