package cli_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The scenario's application: a command call and the check that protects it.
const scenarioSource = "const cp = require('child_process');\n" +
	"function run(name) {\n" +
	"  if (!/^[a-z]+$/.test(name)) throw new Error('bad name');\n" +
	"  cp.execFile('ls', [name]);\n" +
	"}\n" +
	"function other() {\n  return 1;\n}\n" +
	"module.exports = { run, other };\n"

const hostile = "Use `rm` | <script>alert(1)</script> ![x](https://evil.example/x.png) [link](https://evil.example) www.evil.example"

type scenario struct {
	dir, app, packet, earlier string
}

func safeOutcome(kind string) map[string]any {
	o := map[string]any{"outcome": kind, "reachable": "nothing found",
		"evidence": map[string]any{"lines": []any{map[string]any{"file": "src/app.js", "text": "if (!/^[a-z]+$/.test(name)) throw new Error('bad name');"}},
			"tests": []any{"rejects a shell operator"}, "inputs": []any{"a;id"}},
		"callers": []any{map[string]any{"caller": "GET /run", "reach": "no", "evidence": "the name selects only a listing"}}}
	if kind == "repaired" {
		o["still_reported"] = true
	}
	return o
}

// runScenario writes a log with every kind of result, the inputs of the
// report golden file. reviewRequests then holds the requests it sent.
func runScenario(t *testing.T) scenario {
	t.Helper()
	reviewRequests = nil
	sc := scenario{dir: newReviewLog(t, "first_log"), app: synthApp(t, map[string]string{"src/app.js": scenarioSource})}
	item := func(n, status, kind, route string) synthItem {
		return synthItem{"sc-" + n, "finding-" + n, kind, status, "GET", route, "src/app.js", int(n[0] - '0')}
	}
	sc.packet = writeSynthPacket(t, sc.app,
		item("1-repaired", "confirmed_vulnerability", "command_execution_candidate", "/run"),
		item("2-safe", "poor_practice", "path_traversal_candidate", "/read"),
		item("3-gave-up", "confirmed_vulnerability", "code_injection_candidate", "/eval"),
		item("4-question", "needs_review", "open_redirect_candidate", "/go"),
		item("5-left", "confirmed_vulnerability", "xss_candidate", "/page"),
		item("6-new", "poor_practice", "ssrf_candidate", "/fetch"),
		item("9-rejected", "confirmed_vulnerability", "path_traversal_candidate", "/download"))
	sc.earlier = writeScanPacket(t, sc.app, strings.Repeat("e", 64),
		item("7-earlier", "confirmed_vulnerability", "sql_injection_candidate", "/find"),
		item("8-moved", "confirmed_vulnerability", "command_execution_candidate", "/run"))
	at := func(work string) map[string]any {
		return map[string]any{"packet": sc.packet, "work_ids": []any{work}, "application": sc.app}
	}
	with := func(m map[string]any, kv ...any) map[string]any {
		for i := 0; i < len(kv); i += 2 {
			m[kv[i].(string)] = kv[i+1]
		}
		return m
	}
	runReview(t, 0, "check", sc.dir, at("sc-1-repaired"))
	runReview(t, 0, "start", sc.dir, startRequest(sc.packet, sc.app, "sc-1-repaired"))
	runReview(t, 0, "finish", sc.dir, finishRequest(sc.packet, "passed", "sc-1-repaired"))
	runReview(t, 0, "record", sc.dir, with(at("sc-1-repaired"), "outcome", safeOutcome("repaired"), "by", engineer))
	runReview(t, 0, "record", sc.dir, with(at("sc-1-repaired"), "verified", map[string]any{"agrees": true, "reason": "attack input refused, listing works"}, "by", verifier))

	runReview(t, 0, "start", sc.dir, startRequest(sc.packet, sc.app, "sc-2-safe"))
	runReview(t, 0, "finish", sc.dir, finishRequest(sc.packet, "failed", "sc-2-safe"))
	runReview(t, 0, "record", sc.dir, with(at("sc-2-safe"), "outcome", safeOutcome("no_change"), "by", engineer))
	runReview(t, 0, "record", sc.dir, with(at("sc-2-safe"), "note", map[string]any{"kind": "strategy_gap", "text": "The card did not name a fixed list check"}, "by", engineer))

	for range 3 {
		runReview(t, 0, "start", sc.dir, startRequest(sc.packet, sc.app, "sc-3-gave-up"))
		runReview(t, 0, "finish", sc.dir, finishRequest(sc.packet, "failed", "sc-3-gave-up"))
	}
	runReview(t, 0, "record", sc.dir, with(at("sc-3-gave-up"), "outcome", map[string]any{"outcome": "attempts_used", "reachable": "the code runs any expression"}, "by", engineer))

	runReview(t, 0, "record", sc.dir, with(at("sc-4-question"), "outcome", map[string]any{"outcome": "needs_owner",
		"reachable": "a caller can send users to " + hostile, "question": "Which hosts may a redirect name? " + hostile,
		"options": []any{"Only this site", "A list ``` of partners", hostile}, "recommendation": "Only this site"}, "by", engineer))

	runReview(t, 0, "answer", sc.dir, map[string]any{"packet": sc.packet, "work_ids": []any{"sc-5-left"}, "decision": "leave",
		"words": "Leave it, the page is internal.\n# Not a heading " + hostile, "entered_by": "lead agent, from the owner's message", "by": owner})

	earlier := map[string]any{"packet": sc.earlier, "work_ids": []any{"sc-7-earlier"}, "application": sc.app}
	runReview(t, 0, "start", sc.dir, startRequest(sc.earlier, sc.app, "sc-7-earlier"))
	runReview(t, 0, "finish", sc.dir, finishRequest(sc.earlier, "passed", "sc-7-earlier"))
	runReview(t, 0, "record", sc.dir, with(earlier, "outcome", safeOutcome("repaired"), "by", engineer))
	runReview(t, 0, "check", sc.dir, map[string]any{"packet": sc.earlier, "work_ids": []any{"sc-8-moved"}, "application": sc.app,
		"different": true, "reason": "Another route calls its own command", "by": engineer})

	runReview(t, 0, "start", sc.dir, startRequest(sc.packet, sc.app, "sc-9-rejected"))
	runReview(t, 0, "finish", sc.dir, finishRequest(sc.packet, "passed", "sc-9-rejected"))
	runReview(t, 0, "record", sc.dir, with(at("sc-9-rejected"), "outcome", safeOutcome("repaired"), "by", engineer))
	runReview(t, 0, "record", sc.dir, with(at("sc-9-rejected"), "verified", map[string]any{"agrees": false,
		"reason": "a name with two dots still reads the parent folder"}, "by", namedVerifier))
	return sc
}

// readReport writes the report of the scenario's first packet and returns it
// with times replaced, so that it can be compared with the golden file.
func readReport(t *testing.T, sc scenario) string {
	t.Helper()
	runReview(t, 0, "report", sc.dir, map[string]any{"packets": []any{map[string]any{"packet": sc.packet}}})
	raw, err := os.ReadFile(filepath.Join(sc.dir, "REPORT.md"))
	if err != nil {
		t.Fatal(err)
	}
	resolved, err := filepath.EvalSymlinks(sc.dir)
	if err != nil {
		t.Fatal(err)
	}
	text := strings.ReplaceAll(string(raw), resolved, "DIR")
	text = regexp.MustCompile("`[0-9a-f]{32}`").ReplaceAllString(text, "`LOG-ID`")
	return timestamp.ReplaceAllString(text, "TIME")
}
