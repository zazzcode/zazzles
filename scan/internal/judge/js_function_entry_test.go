package judge

import (
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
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
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "app.js"), []byte(functionEntryHead+source), 0o600); err != nil {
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

// Code that was not read keeps an unsafe answer in Review: a call that gets the value, and a
// statement of the function that the scanner does not understand.
func TestJSFunctionEntryWithUnreadCode(t *testing.T) {
	for _, f := range functionEntryFamilies {
		call := fmt.Sprintf(f.call, "m.a")
		for name, body := range map[string]string{
			"a call that gets the object": "clean(m); " + call,
			"a call that gets the value":  "clean(m.a); " + call,
			"a call that gets it by name": "const a = m.a; clean(a); " + fmt.Sprintf(f.call, "a"),
			"a call that gives the value": "const c = clean(m.a); " + fmt.Sprintf(f.call, "c"),
			"a switch":                    "switch (m.kind) { case 'a': " + call + " }",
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
