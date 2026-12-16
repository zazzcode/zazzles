package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestReviewLogIsTheSource is finding 1: a question, a give-up and a
// rejection whose results no selected packet holds stay in the opening lines,
// the totals and their sections, marked as not matched; a selected result
// with an undecided possible match has its own row.
func TestReviewLogIsTheSource(t *testing.T) {
	f := newFixture(t, "first_log", cmdItem("a", "/a"), cmdItem("b", "/b"), cmdItem("c", "/c"))
	runReview(t, 0, "record", f.dir, f.at("sc-a", "by", engineer, "outcome", map[string]any{"outcome": "needs_owner", "reachable": "unknown",
		"question": "May a user read another user's file?", "options": []any{"No"}, "recommendation": "No"}))
	useThreeAttempts(t, f.dir, f.packet, f.app, "sc-b")
	f.repair(t, "sc-c")
	runReview(t, 0, "record", f.dir, f.at("sc-c", "verified", map[string]any{"agrees": false, "reason": "a second caller is open"}, "by", namedVerifier))

	c := cmdItem("c", "/c")
	other := writeScanPacket(t, f.app, strings.Repeat("d", 64), synthItem{"sc-x", "finding-x", c.kind, c.status, "GET", "/c", c.file, c.line})
	report := reportText(t, f.dir, other)
	head, _, _ := strings.Cut(report, "\n## 1.")
	for _, want := range []string{"**Needs you:** 2 items wait for your answer (sections 2 and 3).", "1 item was rejected by the verifier",
		"1 scan result is still to be matched to an earlier item", "**Done:** Nothing is done yet."} {
		if !strings.Contains(head, want) {
			t.Errorf("opening lines omit %q:\n%s", want, head)
		}
	}
	if !strings.Contains(reportSection(report, "1. Totals"), "| Total | 4 |") ||
		!strings.Contains(reportSection(report, "1. Totals"), "| Scan results that may be an earlier item, not yet decided | 1 |") {
		t.Errorf("totals:\n%s", reportSection(report, "1. Totals"))
	}
	for title, item := range map[string]string{"2. Questions for you": "item-1", "3. Gave up": "item-2", "4. Rejected by the verifier": "item-3"} {
		if s := reportSection(report, title); !strings.Contains(s, item) || !strings.Contains(s, "Not matched to a result of this scan") {
			t.Errorf("%s does not hold %s as not matched:\n%s", title, item, s)
		}
	}
	if s := reportSection(report, "8. No result yet"); !strings.Contains(s, "May be the same weakness as item-1, item-2, item-3") || !strings.Contains(s, "not as a new weakness") {
		t.Errorf("the possible match:\n%s", s)
	}
	if s := reportSection(report, "10. Items not matched"); !strings.Contains(s, "item-1, item-2, item-3") {
		t.Errorf("section 10:\n%s", s)
	}
}

// TestReviewVerifyTheStandingOutcome is finding 2: check returns the
// standing outcome and the files the item's attempts named; a verification
// of an outcome that no longer stands, or one already accepted, is refused;
// changed files that no attempt names are shown.
func TestReviewVerifyTheStandingOutcome(t *testing.T) {
	f := newFixture(t, "first_log", cmdItem("a", "/a"))
	f.repair(t, "sc-a")
	_, _, got := checkNext(t, f.dir, f.packet, f.app, "sc-a")
	seq := got["outcome_seq"]
	if seq == nil || scanJSONText(t, got["attempt_files"]) != `["src/app.js"]` {
		t.Fatalf("check = %v", got)
	}
	accept := map[string]any{"agrees": true, "reason": "attack refused", "outcome_seq": seq, "unlisted_files": []any{"src/other.js"}}
	runReview(t, 0, "record", f.dir, f.at("sc-a", "verified", accept, "by", namedVerifier))
	if _, msg := runReview(t, 1, "record", f.dir, f.at("sc-a", "verified", accept, "by", namedVerifier)); !strings.Contains(msg, "already accepted") {
		t.Fatalf("a second acceptance: %s", msg)
	}
	if s := reportSection(reportText(t, f.dir, f.packet), "5. Safe according to the verifier"); !strings.Contains(s, "Changed files that no attempt names:** `src/other.js`") {
		t.Errorf("unlisted files:\n%s", s)
	}
}

// TestReviewClaimedAgain is finding 3: every rejection stays in the item's
// block; the same claim recorded again without a new attempt, or no_change
// again, is "claimed again" until a verifier accepts it.
func TestReviewClaimedAgain(t *testing.T) {
	f := newFixture(t, "first_log", cmdItem("a", "/a"), cmdItem("b", "/b"))
	reject := func(work, reason string) {
		runReview(t, 0, "record", f.dir, f.at(work, "verified", map[string]any{"agrees": false, "reason": reason}, "by", namedVerifier))
	}
	f.repair(t, "sc-a")
	reject("sc-a", "first rejection")
	runReview(t, 0, "start", f.dir, startRequest(f.packet, f.app, "sc-a"))
	runReview(t, 0, "finish", f.dir, finishRequest(f.packet, "passed", "sc-a"))
	runReview(t, 0, "record", f.dir, f.at("sc-a", "outcome", safeOutcome("repaired"), "by", engineer))
	reject("sc-a", "second rejection")
	runReview(t, 0, "record", f.dir, f.at("sc-a", "outcome", safeOutcome("no_change"), "by", engineer))
	runReview(t, 0, "record", f.dir, f.at("sc-b", "outcome", safeOutcome("no_change"), "by", engineer))
	reject("sc-b", "the check is bypassed")
	runReview(t, 0, "record", f.dir, f.at("sc-b", "outcome", safeOutcome("no_change"), "by", engineer))
	report := reportText(t, f.dir, f.packet)
	rejected := reportSection(report, "4. Rejected by the verifier")
	for _, want := range []string{"first rejection", "second rejection", "the check is bypassed", "Claimed again"} {
		if !strings.Contains(rejected, want) {
			t.Errorf("section 4 omits %q:\n%s", want, rejected)
		}
	}
	if !strings.Contains(reportSection(report, "1. Totals"), "| Rejected, claimed again, not yet verified | 2 |") ||
		strings.Contains(reportSection(report, "6. Safe"), "item-") {
		t.Errorf("claims made again count as done:\n%s", report)
	}
	runReview(t, 0, "record", f.dir, f.at("sc-b", "verified", map[string]any{"agrees": true, "reason": "now proven"}, "by", namedVerifier))
	if s := reportSection(reportText(t, f.dir, f.packet), "5. Safe according to the verifier"); !strings.Contains(s, "item-2") || !strings.Contains(s, "the check is bypassed") {
		t.Errorf("an accepted claim loses its history:\n%s", s)
	}
}

// TestReviewMove is finding 4: the same directory under another path is
// the same log; a copy beside the original is refused, names the original
// and cannot be made a second log with move; once the original is gone from
// its recorded place, move records the new place, who and why, and the
// report shows it. Back and forth, only one place is ever the log.
func TestReviewMove(t *testing.T) {
	f := newFixture(t, "first_log", cmdItem("a", "/a"))
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(filepath.Dir(f.dir), link); err != nil {
		t.Fatal(err)
	}
	checkNext(t, filepath.Join(link, "review"), f.packet, f.app, "sc-a")
	why := map[string]any{"reason": "the checkout moved to a new disk", "by": engineer}

	copied := copyLog(t, f.dir)
	// An original that cannot be read still counts as the original.
	original := readFixtureFile(t, filepath.Join(f.dir, "log.jsonl"))
	if err := os.WriteFile(filepath.Join(f.dir, "log.jsonl"), []byte("not a log\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, msg := runReview(t, 1, "move", copied, why); !strings.Contains(msg, "is a copy") {
		t.Fatalf("move beside an unreadable original: %s", msg)
	}
	if err := os.WriteFile(filepath.Join(f.dir, "log.jsonl"), []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, msg := runReview(t, 1, "check", copied, f.at("sc-a")); strings.Contains(msg, "damaged") || strings.Contains(msg, "move") || !strings.Contains(msg, f.dir) {
		t.Fatalf("a copy: %s", msg)
	}
	if _, msg := runReview(t, 1, "move", copied, why); !strings.Contains(msg, "is a copy") {
		t.Fatalf("move of a copy beside the original: %s", msg)
	}
	away := filepath.Join(t.TempDir(), "review")
	if err := os.Rename(f.dir, away); err != nil {
		t.Fatal(err)
	}
	if _, msg := runReview(t, 1, "check", copied, f.at("sc-a")); strings.Contains(msg, "damaged") || !strings.Contains(msg, "review move") {
		t.Fatalf("a log whose original place is empty: %s", msg)
	}
	runReview(t, 0, "move", copied, why)
	if _, msg := runReview(t, 1, "move", copied, why); !strings.Contains(msg, "already recorded") {
		t.Fatalf("a second move to the same place: %s", msg)
	}
	if !strings.Contains(reportText(t, copied, f.packet), "the log was moved from") {
		t.Error("the report does not show the move")
	}
	// Back: the log returns to its first place and is moved back there.
	if err := os.Rename(copied, f.dir); err != nil {
		t.Fatal(err)
	}
	if _, msg := runReview(t, 1, "check", f.dir, f.at("sc-a")); !strings.Contains(msg, "review move") {
		t.Fatalf("after moving back: %s", msg)
	}
	runReview(t, 0, "move", f.dir, why)
	checkNext(t, f.dir, f.packet, f.app, "sc-a")
	if _, msg := runReview(t, 1, "check", away, f.at("sc-a")); !strings.Contains(msg, "is a copy") || strings.Contains(msg, "move") {
		t.Fatalf("the old directory is not refused as a copy: %s", msg)
	}
	if _, msg := runReview(t, 1, "move", away, why); !strings.Contains(msg, "is a copy") {
		t.Fatalf("the old directory became a second log: %s", msg)
	}
}

// TestReviewJoiners is finding 5: zero-width joiners are allowed in the
// owner's words; direction overrides are refused with the character and field.
func TestReviewJoiners(t *testing.T) {
	f := newFixture(t, "first_log", cmdItem("a", "/a"))
	useThreeAttempts(t, f.dir, f.packet, f.app, "sc-a")
	words := "می\u200cخواهم، क्\u200dष, 👩\u200d💻 leave it"
	runReview(t, 0, "answer", f.dir, map[string]any{"packet": f.packet, "work_ids": []any{"sc-a"}, "decision": "leave", "words": words, "entered_by": "lead", "by": owner})
	if !strings.Contains(reportText(t, f.dir, f.packet), words) {
		t.Error("the owner's words are not in the report as given")
	}
	_, msg := runReview(t, 1, "answer", f.dir, map[string]any{"packet": f.packet, "work_ids": []any{"sc-a"}, "decision": "leave",
		"words": "leave \u202eit", "entered_by": "lead", "by": owner})
	if !strings.Contains(msg, "words") || !strings.Contains(msg, "U+202E") {
		t.Fatalf("the error does not name the field and character: %s", msg)
	}
}

// TestReviewOneRowForAContinuedItem is finding 6: a continued item with
// different finding IDs in two packets is one row with the newer facts.
func TestReviewOneRowForAContinuedItem(t *testing.T) {
	f := newFixture(t, "first_log", cmdItem("a", "/a"))
	f.repair(t, "sc-a")
	a := cmdItem("a", "/a")
	newer := writeScanPacket(t, f.app, strings.Repeat("d", 64), synthItem{"sc-a2", "finding-a2", a.kind, "needs_review", "GET", "/a", "src/moved.js", 9})
	runReview(t, 0, "check", f.dir, map[string]any{"packet": newer, "work_ids": []any{"sc-a2"}, "application": f.app, "continues": "item-1", "by": engineer})
	report := reportText(t, f.dir, f.packet, newer)
	if !strings.Contains(reportSection(report, "1. Totals"), "| Total | 1 |") || strings.Count(report, "- **item-1**") != 1 {
		t.Fatalf("a continued item is counted twice:\n%s", report)
	}
	if s := reportSection(report, "6. Safe"); !strings.Contains(s, "`src/moved.js` line 9") || !strings.Contains(s, "`sc-a2`") || strings.Contains(s, "`sc-a`") {
		t.Errorf("facts are not from the newer packet:\n%s", s)
	}
}

// TestReviewCredentialNames: whole names and extensions decide.
func TestReviewCredentialNames(t *testing.T) {
	files := map[string]string{"src/app.js": appSource}
	for _, n := range []string{".env.example", ".env.sample", ".env.template", "src/id_rsa_helper.js", ".env.local", "id_rsa", "certs/site.pem"} {
		files[n] = "synthetic"
	}
	f := newFixture(t, "first_log", cmdItem("a", "/a"))
	f.app = synthApp(t, files)
	f.packet = writeSynthPacket(t, f.app, cmdItem("a", "/a"))
	for n, want := range map[string]int{".env.example": 0, ".env.sample": 0, ".env.template": 0, "src/id_rsa_helper.js": 0, ".env.local": 1, "id_rsa": 1, "certs/site.pem": 1} {
		req := startRequest(f.packet, f.app, "sc-a")
		req["files"] = []any{n}
		if code, msg := reviewCode(t, "start", f.dir, req); code != want {
			t.Errorf("%s: exit %d, want %d: %s", n, code, want, msg)
		}
		if want == 0 {
			runReview(t, 0, "finish", f.dir, finishRequest(f.packet, "passed", "sc-a"))
		}
	}
}

// TestReviewAutoDecisionLogged: a decision the tool makes by the
// first-entry rule is logged and listed in the report.
func TestReviewAutoDecisionLogged(t *testing.T) {
	f := newFixture(t, "first_log", cmdItem("a", "/run"), cmdItem("b", "/run"))
	runReview(t, 0, "start", f.dir, startRequest(f.packet, f.app, "sc-a"))
	runReview(t, 0, "finish", f.dir, finishRequest(f.packet, "failed", "sc-a"))
	runReview(t, 0, "start", f.dir, startRequest(f.packet, f.app, "sc-b"))
	if !strings.Contains(readFixtureFile(t, filepath.Join(f.dir, "log.jsonl")), `"auto":true`) {
		t.Fatal("the automatic decision is not logged")
	}
	if s := reportSection(reportText(t, f.dir, f.packet), "9. Answers"); !strings.Contains(s, "item-2 was taken as another item than item-1 by the tool") {
		t.Errorf("the report omits the automatic decision:\n%s", s)
	}
}

// TestReviewLogAnswersPerScan: log-wide answers are kept per scan, in both
// orders: more_attempts covers its own scan and later findings, never a scan
// the owner said to leave; a new answer for the same scan replaces the old.
func TestReviewLogAnswersPerScan(t *testing.T) {
	for _, order := range [][]string{{"leave", "more_attempts"}, {"more_attempts", "leave"}} {
		t.Run(order[0]+" first", func(t *testing.T) {
			f := newFixture(t, "previous_log_lost", cmdItem("a", "/a"))
			scanB := writeScanPacket(t, f.app, strings.Repeat("b", 64), cmdItem("b", "/b"))
			later := writeScanPacket(t, f.app, strings.Repeat("d", 64), cmdItem("c", "/c"))
			scans := map[string]string{"leave": f.packet, "more_attempts": scanB}
			for _, d := range order {
				runReview(t, 0, "answer", f.dir, map[string]any{"scope": "log", "packet": scans[d], "decision": d,
					"words": "Owner: " + d, "entered_by": "lead", "by": owner})
			}
			if next, _, _ := checkNext(t, f.dir, f.packet, f.app, "sc-a"); next != "skip" {
				t.Errorf("the left scan is open: %s", next)
			}
			runReview(t, 1, "start", f.dir, startRequest(f.packet, f.app, "sc-a"))
			for _, p := range []string{scanB, later} {
				work := map[string]string{scanB: "sc-b", later: "sc-c"}[p]
				if next, _, _ := checkNext(t, f.dir, p, f.app, work); next != "work" {
					t.Errorf("%s is not covered by more_attempts: %s", work, next)
				}
			}
			report := reportText(t, f.dir, f.packet)
			if s := reportSection(report, "9. Answers"); !strings.Contains(s, "`aaaaaaaaaaaa`") && !strings.Contains(s, "`ffffffffffff`") || !strings.Contains(s, "`bbbbbbbbbbbb`") {
				t.Errorf("the report does not name each answer's scan:\n%s", s)
			}
		})
	}
	f := newFixture(t, "previous_log_lost", cmdItem("a", "/a"))
	for _, d := range []string{"leave", "more_attempts"} {
		runReview(t, 0, "answer", f.dir, map[string]any{"scope": "log", "packet": f.packet, "decision": d, "words": d, "entered_by": "lead", "by": owner})
	}
	if next, _, _ := checkNext(t, f.dir, f.packet, f.app, "sc-a"); next != "work" {
		t.Errorf("a new answer for the same scan does not replace the old one: %s", next)
	}
}

// TestReviewStaleVerification: a verification of an outcome that no longer
// stands exits with an error and leaves the log usable.
func TestReviewStaleVerification(t *testing.T) {
	f := newFixture(t, "first_log", cmdItem("a", "/a"))
	f.repair(t, "sc-a")
	stale := standingOutcome(t, f.dir, f.at("sc-a"))
	runReview(t, 0, "start", f.dir, startRequest(f.packet, f.app, "sc-a"))
	before := readFixtureFile(t, filepath.Join(f.dir, "log.jsonl"))
	runReview(t, 1, "record", f.dir, f.at("sc-a", "verified", map[string]any{"agrees": true, "reason": "ok", "outcome_seq": stale}, "by", namedVerifier))
	if readFixtureFile(t, filepath.Join(f.dir, "log.jsonl")) != before {
		t.Fatal("a refused verification was written")
	}
	runReview(t, 0, "finish", f.dir, finishRequest(f.packet, "failed", "sc-a"))
	checkNext(t, f.dir, f.packet, f.app, "sc-a")
}

// TestReviewOpeningUnverified: an agent's own claim is open in the opening
// lines; only a verifier's acceptance makes it done.
func TestReviewOpeningUnverified(t *testing.T) {
	f := newFixture(t, "first_log", cmdItem("a", "/a"))
	f.repair(t, "sc-a")
	head, _, _ := strings.Cut(reportText(t, f.dir, f.packet), "## 1.")
	if !strings.Contains(head, "- **Still open:** 1 repaired by an agent, waiting for an independent verifier.\n- **Done:** Nothing is done yet.") {
		t.Fatalf("an unverified repair is not open:\n%s", head)
	}
	runReview(t, 0, "record", f.dir, f.at("sc-a", "verified",
		map[string]any{"agrees": true, "reason": "ok", "outcome_seq": standingOutcome(t, f.dir, f.at("sc-a"))}, "by", namedVerifier))
	head, _, _ = strings.Cut(reportText(t, f.dir, f.packet), "## 1.")
	if !strings.Contains(head, "Nothing else is open.\n- **Done:** 1 repaired, accepted by an independent verifier.") {
		t.Fatalf("an accepted repair is not done:\n%s", head)
	}
}
