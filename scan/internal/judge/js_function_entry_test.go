package judge

import (
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/pipeline"
)

const functionEntryHead = `const { exec } = require('child_process')
const fs = require('fs')
const axios = require('axios')
const ser = require('node-serialize')
const Handlebars = require('handlebars')
const { on } = require('housebus')
const { clean } = require('houseclean')
`

// functionEntryAnswers are the answers of the model to every question of these families.
var functionEntryAnswers = map[string]commandAnswers{
	"unsafe": {"shell_syntax_protection": "vulnerable", "executable_control": "not_applicable", "argument_control": "not_applicable", "guard_bypass": "bypass_identified", "protection_coverage": "incomplete",
		"path_traversal": "vulnerable", "containment_control": "none", "destination_control": "full_url", "destination_restriction": "none", "code_control": "whole_program", "code_restriction": "none",
		"deserialization_exposure": "vulnerable", "class_restriction": "none", "integrity_control": "none"},
	"safe": {"shell_syntax_protection": "protected", "executable_control": "constrained", "argument_control": "constrained", "guard_bypass": "no_bypass", "protection_coverage": "complete",
		"path_traversal": "protected", "containment_control": "resolved_boundary", "destination_control": "path_or_query", "destination_restriction": "host_allowlist", "code_control": "data_only", "code_restriction": "allowlist_grammar",
		"deserialization_exposure": "protected", "class_restriction": "adequate", "integrity_control": "verified_before_decode"},
	"uncertain": {"shell_syntax_protection": "unknown", "executable_control": "unknown", "argument_control": "unknown", "guard_bypass": "guard_semantics_unknown", "protection_coverage": "unknown",
		"path_traversal": "unknown", "containment_control": "unknown", "destination_control": "unknown", "destination_restriction": "unknown", "code_control": "unknown", "code_restriction": "unknown",
		"deserialization_exposure": "unknown", "class_restriction": "unknown", "integrity_control": "unknown"},
}

// functionEntryStatus scans one file and returns the record of a kind after these answers.
// unread is the answer about the calls whose code was not read.
func functionEntryStatus(t *testing.T, source, kind, answer, unread string) analysis.CandidateUse {
	t.Helper()
	return functionEntryStatusIn(t, "app.js", source, kind, answer, unread)
}

func functionEntryStatusIn(t *testing.T, file, source, kind, answer, unread string) analysis.CandidateUse {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, file), []byte(functionEntryHead+source), 0o600); err != nil {
		t.Fatal(err)
	}
	r, err := pipeline.Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	answers := maps.Clone(functionEntryAnswers[answer])
	maps.Copy(answers, commandAnswers{analysis.FunctionOriginQuestion: "outside", "resolve_unread_calls": unread})
	c, _ := commandStub(t, "openai", answers)
	c.AssessScheduled(context.Background(), r, ScheduleOptions{Limit: 10})
	var found []analysis.CandidateUse
	for _, u := range r.Uses {
		if u.Kind == kind {
			found = append(found, u)
		}
	}
	if len(found) != 1 {
		t.Fatalf("%d records of %s", len(found), kind)
	}
	return found[0]
}

var functionEntryFamilies = []struct{ kind, call string }{
	{"command_execution_candidate", "exec('ls ' + %s)"},
	{"path_traversal_candidate", "fs.readFile('files/' + %s, () => {})"},
	{"ssrf_candidate", "axios.get(%s)"},
	{"code_execution_candidate", "eval(%s)"},
	{analysis.DeserializationKind, "ser.unserialize(%s)"},
}

// An unsafe answer decides a record of a function that the project does not call, as it
// decides one of a route. No other answer moves it, and nothing there is Protected.
func TestJSFunctionEntryTakesTheUnsafeAnswer(t *testing.T) {
	want := map[string]string{"unsafe": "confirmed_vulnerability", "safe": "needs_evidence", "uncertain": "needs_evidence"}
	for _, f := range functionEntryFamilies {
		sources := map[string]string{
			"function": "function job (m) { " + fmt.Sprintf(f.call, "m.a") + " }\non(job)\n",
			"method":   "class Job extends Base { handle (m) { " + fmt.Sprintf(f.call, "m.a") + " } }\nmodule.exports = Job\n",
			"inline":   "on('job', async ({ a }) => { " + fmt.Sprintf(f.call, "a") + " })\n",
			"helper":   "function run (a) { " + fmt.Sprintf(f.call, "a") + " }\nfunction job (m) { run(m.a) }\non(job)\n",
			"route":    "const app = require('express')()\napp.get('/a', (req, res) => { " + fmt.Sprintf(f.call, "req.query.a") + " })\n",
		}
		for name, source := range sources {
			for answer, status := range want {
				t.Run(f.kind+"/"+name+"/"+answer, func(t *testing.T) {
					u := functionEntryStatus(t, source, f.kind, answer, "cannot_tell")
					if got := u.Assessment.FindingStatus; got != status {
						t.Fatalf("got %s, want %s: %+v", got, status, u.Assessment)
					}
				})
			}
		}
	}
}

// Each kind of step and of expression that a value may take to the operation (readSteps and
// readExpressions of langjs) has a program here that needs it.
func TestJSFunctionEntryFollowsPlainSteps(t *testing.T) {
	for name, c := range map[string]struct{ file, source string }{
		"assignment":               {"app.js", "function job (m) { const c = m.a; exec(c) }"},
		"await":                    {"app.js", "async function job (m) { exec(await m.a) }"},
		"branch true":              {"app.js", "function run (a, b) { let c = 'ls'; if (b) { c = a } exec(c) }\nfunction job (m) { run(m.a, m.b) }"},
		"branch false":             {"app.js", "function run (a, b) { let c = 'ls'; if (b) { log() } else { c = a } exec(c) }\nfunction job (m) { run(m.a, m.b) }"},
		"conditional_value":        {"app.js", "function job (m) { exec(m.b ? m.a : 'ls') }"},
		"field_projection":         {"app.js", "function job (m) { const { a } = m; exec(a) }"},
		"parameter_binding":        {"app.js", "function run (c) { exec(c) }\nfunction job (m) { run(m.a) }"},
		"property_read":            {"app.js", "function job (m) { exec(m.a) }"},
		"return_value":             {"app.js", "function run (c) { return c }\nfunction job (m) { exec(run(m.a)) }"},
		"call_argument_dependency": {"app.js", "function job (m) { exec(m.a.trim()) }"},
		"array":                    {"app.js", "function job (m) { exec([m.a]) }"},
		"pair":                     {"app.js", "function job (m) { const o = { a: m.a }; exec(o.a) }"},
		"spread_element":           {"app.js", "function job (m) { exec([...m.a]) }"},
		"parenthesized_expression": {"app.js", "function job (m) { exec((m.a)) }"},
		"binary_expression":        {"app.js", "function job (m) { exec('ls ' + m.a) }"},
		"unary_expression":         {"app.js", "function job (m) { exec(+m.a) }"},
		"sequence_expression":      {"app.js", "function job (m) { exec((0, m.a)) }"},
		"template_string":          {"app.js", "function job (m) { exec(`ls ${m.a}`) }"},
		"as_expression":            {"app.ts", "function job (m: any) { exec(m.a as string) }"},
		"satisfies_expression":     {"app.ts", "function job (m: any) { exec(m.a satisfies string) }"},
		"type_assertion":           {"app.ts", "function job (m: any) { exec(<string>m.a) }"},
		"non_null_expression":      {"app.ts", "function job (m: any) { exec(m.a!) }"},
	} {
		t.Run(name, func(t *testing.T) {
			u := functionEntryStatusIn(t, c.file, c.source+"\non(job)\n", "command_execution_candidate", "unsafe", "cannot_tell")
			if got := u.Assessment.FindingStatus; got != "confirmed_vulnerability" {
				t.Fatalf("got %s: %+v", got, u.Assessment)
			}
		})
	}
}

// Code that was not read keeps an unsafe answer in Review: a call that gets the value, and a
// statement of the function that the scanner does not understand.
func TestJSFunctionEntryWithUnreadCode(t *testing.T) {
	for _, f := range functionEntryFamilies {
		call := fmt.Sprintf(f.call, "m.a")
		t.Run(f.kind+"/a call in a default parameter", func(t *testing.T) {
			u := functionEntryStatus(t, "function job (m, x = clean(m.a)) { "+call+" }\non(job)\n", f.kind, "unsafe", "cannot_tell")
			if got := u.Assessment.FindingStatus; got != "needs_evidence" {
				t.Fatalf("got %s: %+v", got, u.Assessment)
			}
		})
		for name, source := range map[string]string{
			"a function as a parameter":             "function job (m, load) { " + fmt.Sprintf(f.call, "load().cmd") + " }",
			"a function in a destructured argument": "function job ({ load }) { " + fmt.Sprintf(f.call, "load().cmd") + " }",
			"a function in a helper":                "function run (v) { const { load } = v; " + fmt.Sprintf(f.call, "load('x').cmd") + " }\nfunction job (m) { run(m) }",
			"a parameter written by a number":       "function job (argv) { argv[2] = clean(argv[2]); " + fmt.Sprintf(f.call, "argv[2]") + " }",
			"a rest parameter written":              "function job (...args) { args[0] = pkg.load(); " + fmt.Sprintf(f.call, "args[0]") + " }",
			"a response method of a parameter":      "async function job (ctx, url) { const p = await ctx.download(url); " + fmt.Sprintf(f.call, "p") + " }",
			"a response method in a helper":         "async function run (c) { const p = await c.render(); " + fmt.Sprintf(f.call, "p") + " }\nfunction job (m) { run(m) }",
			"a value that the caller sends":         "function * job (m) { const c = yield m.a; " + fmt.Sprintf(f.call, "c") + " }",
		} {
			for _, unread := range []string{"cannot_tell", "value_unchanged"} {
				t.Run(f.kind+"/"+name+"/"+unread, func(t *testing.T) {
					u := functionEntryStatus(t, source+"\non(job)\n", f.kind, "unsafe", unread)
					if got := u.Assessment.FindingStatus; got != "needs_evidence" {
						t.Fatalf("got %s: %+v", got, u.Assessment)
					}
				})
			}
		}
		for name, body := range map[string]string{
			"a method of the value":          fmt.Sprintf(f.call, "m.a.clean()"),
			"a method of a member":           "const { a } = m; " + fmt.Sprintf(f.call, "a.clean()"),
			"a method before a variable":     "const c = m.a.clean(); " + fmt.Sprintf(f.call, "c"),
			"a call in the operation":        fmt.Sprintf(f.call, "(clean(m.a) ? m.a : 'x')"),
			"a variable written":             "let a = m.a; if (m.b) a = 'x'; " + fmt.Sprintf(f.call, "a"),
			"a part added":                   "let a = m.a; if (m.b) a += 'x'; " + fmt.Sprintf(f.call, "a"),
			"a member read by a name":        "clean(m.b); const k = 'b'; m.d = m[k]; " + fmt.Sprintf(f.call, "m.d.e"),
			"a function of the value":        "const { load } = m; " + fmt.Sprintf(f.call, "load('x').cmd"),
			"a method in a variable":         "const f = m.a.clean; " + fmt.Sprintf(f.call, "f()"),
			"a method text in a variable":    "const a = m.a; " + fmt.Sprintf(f.call, "a.toString()"),
			"a class that gets the value":    fmt.Sprintf(f.call, "new pkg.Clean(m.a).value"),
			"a class before a variable":      "const c = new pkg.Clean(m.a); " + fmt.Sprintf(f.call, "c.value"),
			"a long way to a function":       "let c = m.a" + strings.Repeat(" + 'x'", 70) + "; c = new pkg.Clean(c); " + fmt.Sprintf(f.call, "c"),
			"a method named as a response":   "const p = m.download(m.a); " + fmt.Sprintf(f.call, "p"),
			"a method named toString":        fmt.Sprintf(f.call, "m.a.toString()"),
			"a package named by toString":    fmt.Sprintf(f.call, "pkg.toString(m.a)"),
			"a pattern test":                 fmt.Sprintf(f.call, "/x/.test(m.a)"),
			"a write by a key":               "m['a-b'] = clean(m['a-b']); " + fmt.Sprintf(f.call, "m['a-b']"),
			"a write by a variable":          "const k = 'a'; m[k] = pkg.load(); " + fmt.Sprintf(f.call, "m[k]"),
			"a write of a part by a key":     "m[0].a = clean(m[0].a); " + fmt.Sprintf(f.call, "m[0].a"),
			"a write that a key reads":       "m.a = pkg.load(); " + fmt.Sprintf(f.call, "m['a']"),
			"a write that a pattern reads":   "m.a = pkg.load(); const { a } = m; " + fmt.Sprintf(f.call, "a"),
			"a write by a pattern":           "[m.a] = [pkg.load()]; " + fmt.Sprintf(f.call, "m.a"),
			"a write of a name by a pattern": "let a = m.a; ({ a } = pkg.load()); " + fmt.Sprintf(f.call, "a"),
			"a check of each part":           "m.a.split(',').forEach((x) => { if (!clean(x)) throw 1 }); " + call,
			"a call beside a copy":           "const { a } = m; clean(m.a); " + fmt.Sprintf(f.call, "a"),
			"a call that gets the parent":    "clean(m.d); " + fmt.Sprintf(f.call, "m.d.a"),
			"a call that gets a part":        "clean(m.a.b); " + call,
			"a call that gets the object":    "clean(m); " + call,
			"a call that gets the value":     "clean(m.a); " + call,
			"a call that gets it by name":    "const a = m.a; clean(a); " + fmt.Sprintf(f.call, "a"),
			"a call that gives the value":    "const c = clean(m.a); " + fmt.Sprintf(f.call, "c"),
			"a write under a condition":      "if (m.b) { m.a = 'x' } " + call,
			"a call that gets a copy":        "const { a } = m; clean(a); " + call,
			"a member read by a key":         "clean(m.a); " + fmt.Sprintf(f.call, "(m.b + m['a'])"),
			"a call before a write":          "if (!clean(m.a)) m.a = 'x'; " + call,
			"a call in a written branch":     "if (m.b) { m.a = clean(m.a) } " + call,
			"a switch":                       "switch (m.kind) { case 'a': " + call + " }",
		} {
			t.Run(f.kind+"/"+name, func(t *testing.T) {
				u := functionEntryStatus(t, "function job (m) { "+body+" }\non(job)\n", f.kind, "unsafe", "cannot_tell")
				if got := u.Assessment.FindingStatus; got != "needs_evidence" {
					t.Fatalf("got %s: %+v", got, u.Assessment)
				}
			})
		}
	}
}

// A call that gets another member than the operation reads is not a call that gets its value.
func TestJSFunctionEntryWithTwoOperations(t *testing.T) {
	source := "function job (req) { exec('ls ' + req.query.a); fs.readFile('files/' + req.query.b, () => {}) }\non(job)\n"
	for _, kind := range []string{"command_execution_candidate", "path_traversal_candidate"} {
		u := functionEntryStatus(t, source, kind, "unsafe", "cannot_tell")
		if got := u.Assessment.FindingStatus; got != "confirmed_vulnerability" {
			t.Fatalf("%s: got %s: %+v", kind, got, u.Assessment)
		}
	}
	trimmed := functionEntryStatus(t, "function job (m) { exec('ls ' + m.a.trim()) }\non(job)\n", "command_execution_candidate", "unsafe", "cannot_tell")
	if got := trimmed.Assessment.FindingStatus; got != "confirmed_vulnerability" {
		t.Fatalf("a string operation that is followed: got %s: %+v", got, trimmed.Assessment)
	}
	cleaned := functionEntryStatus(t, "function job (m) { exec('ls ' + m.a.clean()) }\non(job)\n", "command_execution_candidate", "unsafe", "cannot_tell")
	var asked []string
	for _, g := range cleaned.Completeness.Blockers {
		if g.Kind == analysis.UnreadCallGap {
			asked = append(asked, g.Detail)
		}
	}
	if want := []string{"call receiving checked input lacks a definition: m.a.clean"}; !slices.Equal(asked, want) {
		t.Fatalf("unread calls %q, want %q: the operation is not one", asked, want)
	}
	for name, body := range map[string]string{
		"a read of the written member": "m.a = m.a.trim(); exec('ls ' + m.a)", "a write of another member": "m.done = true; exec('ls ' + m.a)",
		"a write of one of two parameters": "n.b = n.b.trim(); exec('ls ' + m.a + n.b)",
		"another parameter":                "n[0] = clean(n[0]); exec('ls ' + m.a)",
	} {
		u := functionEntryStatus(t, "function job (m, n) { "+body+" }\non(job)\n", "command_execution_candidate", "unsafe", "cannot_tell")
		if got := u.Assessment.FindingStatus; got != "confirmed_vulnerability" {
			t.Fatalf("%s: got %s: %+v", name, got, u.Assessment)
		}
	}
	sent := functionEntryStatus(t, "function job (m) { m.send(m.a); fs.readFile(m.a, () => {}) }\non(job)\n", "path_traversal_candidate", "unsafe", "cannot_tell")
	if got := sent.Assessment.FindingStatus; got != "confirmed_vulnerability" {
		t.Fatalf("a response beside the operand: got %s: %+v", got, sent.Assessment)
	}
	for _, value := range []string{"path.join('files', m.a)", "decodeURIComponent(m.a)", "fs.realpathSync(m.a)"} {
		u := functionEntryStatus(t, "const path = require('path')\nfunction job (m) { fs.readFile("+value+", () => {}) }\non(job)\n", "path_traversal_candidate", "unsafe", "cannot_tell")
		if got := u.Assessment.FindingStatus; got != "confirmed_vulnerability" {
			t.Fatalf("%s: got %s: %+v", value, got, u.Assessment)
		}
	}
	for _, value := range []string{"Buffer.from(m.a, 'base64').toString()", "zlib.inflateSync(m.a)"} {
		u := functionEntryStatus(t, "const zlib = require('zlib')\nfunction job (m) { ser.unserialize("+value+") }\non(job)\n", analysis.DeserializationKind, "unsafe", "cannot_tell")
		if got := u.Assessment.FindingStatus; got != "confirmed_vulnerability" {
			t.Fatalf("%s: got %s: %+v", value, got, u.Assessment)
		}
	}
	two := functionEntryStatus(t, "function job (m, n) { exec('ls ' + m.a + n.b); clean(n.c) }\non(job)\n", "command_execution_candidate", "unsafe", "cannot_tell")
	if got := two.Assessment.FindingStatus; got != "confirmed_vulnerability" {
		t.Fatalf("two parameters: got %s: %+v", got, two.Assessment)
	}
	for name, other := range map[string]string{"another operation": "eval(m.b)", "a call": "clean(m.b)", "a copy": "const b = m.b; clean(b)", "a name that starts equal": "clean(m.ab)"} {
		t.Run(name, func(t *testing.T) {
			u := functionEntryStatus(t, "function job (m) { exec('ls ' + m.a); "+other+" }\non(job)\n", "command_execution_candidate", "unsafe", "cannot_tell")
			if got := u.Assessment.FindingStatus; got != "confirmed_vulnerability" {
				t.Fatalf("got %s: %+v", got, u.Assessment)
			}
		})
	}
}

// The method of the value stands in the helper on the way.
func TestJSFunctionEntryWithAMethodInAHelper(t *testing.T) {
	for _, f := range functionEntryFamilies {
		t.Run(f.kind, func(t *testing.T) {
			u := functionEntryStatus(t, "function run (v) { "+fmt.Sprintf(f.call, "v.a.clean()")+" }\nfunction job (m) { run(m) }\non(job)\n", f.kind, "unsafe", "cannot_tell")
			if got := u.Assessment.FindingStatus; got != "needs_evidence" {
				t.Fatalf("got %s: %+v", got, u.Assessment)
			}
		})
	}
}

// The loop stands in the helper, so the control flow of the function does not cover it.
func TestJSFunctionEntryWithALoopInAHelper(t *testing.T) {
	u := functionEntryStatus(t, "function run (m) { for (;;) { exec('ls ' + m.a) } }\nfunction job (m) { run(m) }\non(job)\n", "command_execution_candidate", "unsafe", "cannot_tell")
	if got := u.Assessment.FindingStatus; got != "needs_evidence" {
		t.Fatalf("got %s: %+v", got, u.Assessment)
	}
}

// A body that is an expression other than a call has no control flow yet. Its record is sent
// as before, and an unsafe answer does not decide it.
func TestJSFunctionEntryWithAnAwaitedBody(t *testing.T) {
	u := functionEntryStatus(t, "on('job', async (m) => await axios.get(m.a))\n", "ssrf_candidate", "unsafe", "cannot_tell")
	if a := u.Assessment; a.Status != "completed" || a.FindingStatus != "needs_evidence" {
		t.Fatalf("%+v", a)
	}
}

// The loop of a prototype write is part of the operation, so it does not hide the control flow.
func TestJSFunctionEntryWithTheLoopOfTheOperation(t *testing.T) {
	source := "const store = {}\nfunction set (path, value) { const parts = path.split('.'); let cursor = store; while (parts.length > 1) cursor = cursor[parts.shift()]; cursor[parts[0]] = value }\non(set)\n"
	u := functionEntryStatus(t, source, "prototype_write_candidate", "unsafe", "cannot_tell")
	if len(u.Completeness.Evidence["control_flow"]) == 0 {
		t.Fatalf("no control flow: %+v", u.Completeness.Blockers)
	}
}

// A template record shares the assembly of these claims and keeps what it had.
func TestJSFunctionEntryLeavesTemplateRecords(t *testing.T) {
	u := functionEntryStatus(t, "function job (m) { Handlebars.compile(m.a) }\non(job)\n", "template_injection_candidate", "unsafe", "cannot_tell")
	if len(u.Completeness.Evidence["control_flow"]) != 0 || u.Assessment.FindingStatus != "needs_evidence" {
		t.Fatalf("%+v", u.Assessment)
	}
}

// The record shows the project's check of the value once, also when the way to the operation
// goes through it, and does not name it as a call that was not read.
func TestJSFunctionEntryShowsTheCheckOfTheProject(t *testing.T) {
	check := "function check (m) { if (!/^[a-z]+$/.test(m.a)) throw new Error('no') }\n"
	for name, source := range map[string]string{
		"three calls away": check + "function second (m) { check(m) }\nfunction first (m) { second(m) }\nfunction job (m) { first(m); exec('ls ' + m.a) }\non(job)\n",
		"beside the way":   check + "function job (m) { check(m); exec('ls ' + m.a) }\non(job)\n",
		"on the way":       "function check (m) { exec('ls ' + m.a) }\nfunction job (m) { check(m) }\non(job)\n",
	} {
		t.Run(name, func(t *testing.T) {
			u := functionEntryStatus(t, source, "command_execution_candidate", "unsafe", "cannot_tell")
			shown := 0
			for _, e := range u.Context {
				if e.Kind == "helper_definition" && strings.HasPrefix(e.Text, "function check") {
					shown++
				}
			}
			if shown != 1 || u.Assessment.FindingStatus != "confirmed_vulnerability" {
				t.Fatalf("shown %d times: %+v", shown, u.Assessment)
			}
		})
	}
}

// A value that is read as job.payload.name goes into the calls as any other member does: the
// same function decides the same as a route handler, and the record shows the same checks.
func TestJSFunctionEntryFollowsAMemberOfTheMessage(t *testing.T) {
	const check = "function assertName (n) { if (!/^[a-z]+$/.test(n)) throw new Error('no') }\n"
	for _, f := range functionEntryFamilies {
		for _, member := range []string{"job.payload.name", "job.body.name", "job.query.name", "job.payload.user.name", "job.data.name"} {
			for name, c := range map[string]struct{ source, shown, want string }{
				"a check behind a helper": {check + "function validate (n) { assertName(n) }\nfunction work (job) { validate(" + member + "); " + fmt.Sprintf(f.call, member) + " }\n",
					"function assertName", "confirmed_vulnerability"},
				"a check around the value": {"function esc (n) { return n.trim() }\nfunction work (job) { " + fmt.Sprintf(f.call, "esc("+member+")") + " }\n",
					"function esc", "confirmed_vulnerability"},
				"unread code four helpers away": {"function s4 (n) { " + fmt.Sprintf(f.call, "n") + " }\nfunction s3 (n) { if (!clean(n)) return; s4(n) }\nfunction s2 (n) { s3(n) }\nfunction s1 (n) { s2(n) }\nfunction work (job) { s1(" + member + ") }\n",
					"", "needs_evidence"},
			} {
				t.Run(f.kind+"/"+member+"/"+name, func(t *testing.T) {
					shows := func(u analysis.CandidateUse) bool {
						return slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool { return strings.Contains(e.Text, c.shown) })
					}
					u := functionEntryStatus(t, c.source+"on(work)\n", f.kind, "unsafe", "cannot_tell")
					if !shows(u) {
						t.Fatalf("%s is not shown: %+v", c.shown, u.Context)
					}
					if got := u.Assessment.FindingStatus; got != c.want {
						t.Fatalf("got %s: %+v", got, u.Assessment)
					}
				})
			}
		}
	}
}

// The same when a helper gets the whole message and reads the member itself. job.data is the
// control: payload, body and query show the same helpers and get the same status.
func TestJSFunctionEntryFollowsAMemberInAHelper(t *testing.T) {
	const checks = "function assertName (n) { if (!/^[a-z]+$/.test(n)) throw new Error('no') }\nfunction validate (n) { assertName(n) }\n"
	const far = "function s3 (n) { %s }\nfunction s2 (n) { if (!clean(n)) return; s3(n) }\nfunction s1 (n) { s2(n) }\n"
	for _, f := range functionEntryFamilies {
		run, name := fmt.Sprintf(f.call, "job.data.name"), fmt.Sprintf(f.call, "name")
		for form, source := range map[string]string{
			"unread code further on":       fmt.Sprintf(far, fmt.Sprintf(f.call, "n")) + "function handle (job) { s1(job.data.name) }\nfunction work (job) { handle(job) }\n",
			"a check in the helper":        checks + "function handle (job) { validate(job.data.name); " + run + " }\nfunction work (job) { handle(job) }\n",
			"a check in another helper":    checks + "function check (job) { validate(job.data.name) }\nfunction handle (job) { " + run + " }\nfunction work (job) { check(job); handle(job) }\n",
			"a copy of the parent":         checks + "function handle (job) { const p = job.data; validate(job.data.name); " + fmt.Sprintf(f.call, "p.name") + " }\nfunction work (job) { handle(job) }\n",
			"a destructured member":        checks + "function handle (job) { const { name } = job.data; validate(job.data.name); " + name + " }\nfunction work (job) { handle(job) }\n",
			"a destructured member itself": checks + "function work (job) { const { name } = job.data; validate(job.data.name); " + name + " }\n",
			"the parent handed on":         checks + "function handle (p) { " + fmt.Sprintf(f.call, "p.name") + " }\nfunction work (job) { validate(job.data.name); handle(job.data) }\n",
			"another name in the helper":   checks + "function handle (m) { validate(m.data.name); " + fmt.Sprintf(f.call, "m.data.name") + " }\nfunction work (job) { handle(job) }\n",
			"two helpers on":               checks + "function last (job) { validate(job.data.name); " + run + " }\nfunction handle (job) { last(job) }\nfunction work (job) { handle(job) }\n",
			"a deeper member":              checks + "function handle (job) { validate(job.data.user.name); " + fmt.Sprintf(f.call, "job.data.user.name") + " }\nfunction work (job) { handle(job) }\n",
		} {
			result := func(member string) string {
				u := functionEntryStatus(t, strings.ReplaceAll(source, "job.data", "job."+member)+"on(work)\n", f.kind, "unsafe", "cannot_tell")
				if form == "another name in the helper" {
					u = functionEntryStatus(t, strings.ReplaceAll(source, "m.data", "m."+member)+"on(work)\n", f.kind, "unsafe", "cannot_tell")
				}
				shown := []string{u.Assessment.FindingStatus}
				for _, e := range u.Context {
					if e.Kind == "helper_definition" {
						text, _, _ := strings.Cut(e.Text, "(")
						shown = append(shown, text)
					}
				}
				slices.Sort(shown)
				return strings.Join(shown, ", ")
			}
			want := result("data")
			for _, member := range []string{"payload", "body", "query"} {
				t.Run(f.kind+"/"+form+"/"+member, func(t *testing.T) {
					if got := result(member); got != want {
						t.Errorf("got  %s\nwant %s, as for job.data", got, want)
					}
				})
			}
		}
	}
}

// An operation that does not stand directly in the function, or a value that is set in another
// function, keeps Review: what is checked on the way there is not read, as in a route.
func TestJSFunctionEntryWithCodeInAnotherFunction(t *testing.T) {
	for _, f := range functionEntryFamilies {
		call, item := fmt.Sprintf(f.call, "m.a"), fmt.Sprintf(f.call, "x")
		for name, source := range map[string]string{
			"a call around the callback":     "function job (m) { clean(m.a, (err) => { if (err) return; " + call + " }) }\non(job)\n",
			"a guard before the callback":    "function job (m) { if (!clean(m.a)) return; on((err) => { " + call + " }) }\non(job)\n",
			"an item of a list":              "function job (m) { m.list.forEach((x) => { if (!clean(x)) return; " + item + " }) }\non(job)\n",
			"a switch in a nested function":  "function job (m) { const go = () => { switch (m.a) { case 'a': break; default: return } " + call + " }; go() }\non(job)\n",
			"a helper call in a nested one":  "function run (x) { " + item + " }\nfunction job (m) { const go = () => { switch (m.a) { case 'a': break; default: return } run(m.a) }; go() }\non(job)\n",
			"a callback in a helper":         "function run (x) { on(x, () => { " + item + " }) }\nfunction job (m) { run(m.a) }\non(job)\n",
			"a check of each item":           "function job (m) { m.a.forEach((x) => { if (!clean(x)) throw 1 }); " + call + " }\non(job)\n",
			"a named check of each item":     "function check (x) { if (!/^[a-z]+$/.test(x)) throw 1 }\nfunction job (m) { const l = m.a; l.forEach(check); " + call + " }\non(job)\n",
			"a returned function":            "module.exports = (o) => { if (!clean(o)) throw 1; return (m) => { " + call + " } }\n",
			"a field set in the constructor": "class Job extends Base { constructor (a) { super(); this.a = clean(a) } run () { " + fmt.Sprintf(f.call, "this.a") + " } }\nmodule.exports = Job\n",
		} {
			t.Run(f.kind+"/"+name, func(t *testing.T) {
				u := functionEntryStatus(t, source, f.kind, "unsafe", "cannot_tell")
				if got := u.Assessment.FindingStatus; got != "needs_evidence" {
					t.Fatalf("got %s: %+v", got, u.Assessment)
				}
			})
		}
	}
}

// A guard before the call of a helper is a guard of the operation in the helper.
func TestJSFunctionEntryWithAGuardBeforeAHelper(t *testing.T) {
	for _, f := range functionEntryFamilies {
		t.Run(f.kind, func(t *testing.T) {
			source := "function ok (v) { return /^[a-z]+$/.test(v) }\nfunction run (v) { " + fmt.Sprintf(f.call, "v") + " }\nfunction job (m) { if (!ok(m.a)) return; run(m.a) }\non(job)\n"
			u := functionEntryStatus(t, source, f.kind, "unsafe", "cannot_tell")
			guarded := false
			for _, e := range u.Context {
				guarded = guarded || strings.HasPrefix(e.Text, "if (!ok(m.a)) return")
			}
			route := functionEntryStatus(t, strings.Replace(source, "on(job)", "require('express')().get('/a', (req, res) => { if (!ok(req.query.a)) return; run(req.query.a) })", 1), f.kind, "unsafe", "cannot_tell")
			if got, want := u.Assessment.FindingStatus, route.Assessment.FindingStatus; !guarded || got != want {
				t.Fatalf("guard recorded %v, got %s, in a route %s: %+v", guarded, got, want, u.Assessment)
			}
		})
	}
}

// The guard before the helper call of a function is no guard of a route with the same helper.
func TestJSFunctionEntryKeepsItsGuards(t *testing.T) {
	root := t.TempDir()
	source := functionEntryHead + "function run (v) { exec('ls ' + v); fs.readFile('files/' + v, () => {}) }\nfunction job (req) { if (!/^[a-z]+$/.test(req.query.a)) return; run(req.query.a) }\non(job)\n" +
		"require('express')().get('/a', (req, res) => { run(req.query.a) })\n"
	if err := os.WriteFile(filepath.Join(root, "app.js"), []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	r, err := pipeline.Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	guarded := map[string]int{}
	for _, u := range r.Uses {
		for _, e := range r.Entries {
			if e.ID != u.EntryID {
				continue
			}
			for _, c := range u.Context {
				if strings.HasPrefix(c.Text, "if (!/^[a-z]+$/") {
					guarded[e.Kind+" "+u.Kind]++
				}
			}
		}
	}
	want := map[string]int{"function command_execution_candidate": 1, "function path_traversal_candidate": 1}
	if !maps.Equal(guarded, want) {
		t.Fatalf("guards %v, want %v", guarded, want)
	}
}
