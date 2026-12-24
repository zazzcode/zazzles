package judge

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/pipeline"
)

// partTestProgram puts one handler body into a small application. The value
// from the request is `task`, and TASKS is a list of whole commands.
func partTestProgram(language, body string) map[string]string {
	switch language {
	case "js", "ts":
		return map[string]string{"package.json": `{"dependencies":{"express":"4.18.2"}}`, "jobs." + language: `const express = require('express');
const { exec, execFile } = require('child_process');
const TASKS = ['git status', 'git fetch'];
const app = express();
function mustBeTask(value) { if (!TASKS.includes(value)) throw new Error('unknown task'); }
app.post('/jobs', (req, res) => {
  const task = String(req.query.task);
  ` + body + `
  res.end();
});
`}
	case "py":
		return map[string]string{"jobs.py": `import re
import shlex
import subprocess
from flask import Flask, abort, request
app = Flask(__name__)
TASKS = ['git status', 'git fetch']

def must_be_task(value):
    if value not in TASKS:
        raise ValueError(value)

@app.route('/jobs')
def jobs():
    task = request.args['task']
    ` + strings.ReplaceAll(body, "\n", "\n    ") + `
    return 'done'
`}
	}
	return map[string]string{"jobs.php": "<?php\n$task = $_GET['task'];\n$tasks = ['git status', 'git fetch'];\n" + body + "\n"}
}

func partTestUse(t *testing.T, language, body string) analysis.CandidateUse {
	t.Helper()
	r, err := pipeline.Analyze(writeFixture(t, partTestProgram(language, body)), "")
	if err != nil {
		t.Fatal(err)
	}
	uses := commandUsesOf(r)
	if len(uses) != 1 || len(uses[0].Command.Paths) != 1 {
		t.Fatalf("want one command record with one path, got %d records", len(uses))
	}
	return uses[0]
}

// partTestStatus is the status of a vulnerable answer with one bypass answer.
func partTestStatus(use analysis.CandidateUse, bypass string) string {
	a := analysis.Assessment{Status: "completed", QuestionVersion: analysispacks.CommandProtocol, Answers: commandAnswers{"shell_syntax_protection": "vulnerable", "executable_control": "not_applicable", "argument_control": "not_applicable", "guard_bypass": bypass, "protection_coverage": "incomplete"}}
	applyCommandPolicy(use, &a)
	return a.FindingStatus
}

// A check that reads only a part of the text stays a guard. The model is told
// what the check reads, and a vulnerable answer is Confirmed only with a named
// bypass (partial-text-checks).
func TestCommandPartTestNeedsNamedBypass(t *testing.T) {
	for _, tt := range []struct{ language, name, body string }{
		{"js", "begins", `if (task.startsWith('git ')) { exec(task); }`},
		{"js", "begins, rejecting", `if (!task.startsWith('git ')) return res.sendStatus(400); exec(task);`},
		{"js", "ends", `if (task.endsWith('.log')) { exec(task); }`},
		{"js", "contains", `if (task.includes('git')) { exec(task); }`},
		{"js", "deny-list", `if (task.includes(';')) { return res.sendStatus(400); } exec(task);`},
		{"js", "must not begin", `if (task.startsWith('-')) { return res.sendStatus(400); } exec(task);`},
		{"js", "else branch", `if (task.startsWith('-')) { res.sendStatus(400); } else { exec(task); }`},
		{"js", "two characters", `if (task.includes(';') || task.includes('|')) { return res.sendStatus(400); } exec(task);`},
		{"ts", "begins", `if (task.startsWith('git ')) { exec(task); }`},
		{"js", "after a presence test", `if (!task) { return res.sendStatus(400); } if (!task.startsWith('git ')) { return res.sendStatus(400); } exec(task);`},
		{"js", "command built first", `if (!task.endsWith('.log')) { return res.sendStatus(400); } const command = 'tail ' + task; exec(command);`},
		{"js", "template", "if (task.includes(';')) { return res.sendStatus(400); } exec(`tail ${task}`);"},
		{"js", "default", `const line = req.query.line || ''; if (line.startsWith('git ')) { exec(line); }`},
		{"js", "destructured", `const { line } = req.body || {}; if (line.startsWith('git ')) { exec(line); }`},
		{"js", "without a name", `if (req.query.line.startsWith('git ')) { exec(req.query.line); }`},
		{"js", "read after the command", `if (task.startsWith('git ')) { exec(task); console.log(task); }`},
		{"py", "field of the body", "data = request.get_json()\nline = data['line']\nif line.startswith('git '):\n    subprocess.run(line, shell=True)"},
		{"py", "f-string", "line = request.args.get('line', '').strip()\nif ';' in line:\n    abort(400)\nsubprocess.run(f'tail {line}', shell=True)"},
		{"py", "begins", "if task.startswith('git '):\n    subprocess.run(task, shell=True)"},
		{"py", "begins, rejecting", "if not task.startswith('git '):\n    abort(400)\nsubprocess.run(task, shell=True)"},
		{"py", "ends", "if task.endswith('.log'):\n    subprocess.run(task, shell=True)"},
		{"py", "contains", "if 'git' in task:\n    subprocess.run(task, shell=True)"},
		{"py", "deny-list", "if ';' in task:\n    abort(400)\nsubprocess.run(task, shell=True)"},
		{"py", "begins or ends", "if task.startswith('git ') or task.endswith('.log'):\n    subprocess.run(task, shell=True)"},
	} {
		t.Run(tt.language+" "+tt.name, func(t *testing.T) {
			use := partTestUse(t, tt.language, tt.body)
			if p := use.Command.Paths[0]; p.Protection != "guarded" {
				t.Fatalf("path %+v", p)
			}
			contracts := analysispacks.GuardContracts(use)
			if len(contracts) != 1 || contracts[0].Guard != "part_of_text" {
				t.Fatalf("contracts %+v", contracts)
			}
			for bypass, want := range map[string]string{"bypass_identified": "confirmed_vulnerability", "guard_semantics_unknown": "needs_evidence", "no_bypass": "needs_evidence", "not_applicable": "needs_evidence"} {
				if got := partTestStatus(use, bypass); got != want {
					t.Errorf("bypass answer %s: status %q, want %q", bypass, got, want)
				}
			}
		})
	}
}

// PHP records no guard for these checks, so the path is raw and a vulnerable
// answer needs no bypass.
func TestCommandPartTestPHP(t *testing.T) {
	for _, body := range []string{
		`if (str_starts_with($task, 'git ')) { shell_exec($task); }`,
		`if (!str_starts_with($task, 'git ')) { exit; } shell_exec($task);`,
		`if (str_ends_with($task, '.log')) { shell_exec($task); }`,
		`if (str_contains($task, 'git')) { shell_exec($task); }`,
	} {
		use := partTestUse(t, "php", body)
		if p := use.Command.Paths[0]; p.Protection != "raw" || partTestStatus(use, "not_applicable") != "confirmed_vulnerability" {
			t.Errorf("%s: path %+v", body, p)
		}
	}
}

// No answer of the model can confirm a command that has another protection
// beside the part test, whether or not the scanner records that protection.
// Only a protection with a contract of its own keeps the earlier rule.
func TestCommandPartTestBesideProtection(t *testing.T) {
	for _, tt := range []struct{ language, name, body string }{
		{"js", "full list", `if (task.startsWith('git ') && TASKS.includes(task)) { exec(task); }`},
		{"js", "full list before", `if (!TASKS.includes(task)) return res.sendStatus(400); if (task.startsWith('git ')) { exec(task); }`},
		{"js", "full list in the else branch", `if (task.startsWith('-')) { return res.sendStatus(400); } else { if (!TASKS.includes(task)) { return res.sendStatus(403); } } exec(task);`},
		{"js", "named result", `const known = TASKS.includes(task); if (!known) return res.sendStatus(400); if (task.startsWith('git ')) { exec(task); }`},
		{"js", "anchored pattern", `if (task.startsWith('git ') && /^[a-z ]+$/.test(task)) { exec(task); }`},
		{"js", "lookup table", `const whole = { status: 'git status' }[task]; if (whole.startsWith('git ')) { exec(whole); }`},
		{"js", "signature", `const want = sign(task.split('::')[0]); if (!task.endsWith(want)) return res.sendStatus(400); exec(task);`},
		{"js", "helper that throws", `mustBeTask(task); if (task.startsWith('git ')) { exec(task); }`},
		{"js", "switch", `switch (task) { case 'git status': break; default: return res.sendStatus(400); } if (task.startsWith('git ')) { exec(task); }`},
		{"js", "replacement", `const plain = task.replace(/[^a-z ]/g, ''); if (plain.startsWith('git ')) { exec(plain); }`},
		{"py", "full list", "if task.startswith('git ') and task in TASKS:\n    subprocess.run(task, shell=True)"},
		{"py", "full list in elif", "if task.startswith('-'):\n    return 'no'\nelif task not in TASKS:\n    abort(403)\nsubprocess.run(task, shell=True)"},
		{"py", "named result", "known = task in TASKS\nif not known:\n    abort(400)\nif task.startswith('git '):\n    subprocess.run(task, shell=True)"},
		{"py", "anchored pattern", "if task.startswith('git ') and re.fullmatch(r'[a-z ]+', task):\n    subprocess.run(task, shell=True)"},
		{"py", "helper that raises", "must_be_task(task)\nif task.startswith('git '):\n    subprocess.run(task, shell=True)"},
		{"py", "index in try", "try:\n    TASKS.index(task)\nexcept ValueError:\n    abort(400)\nif task.startswith('git '):\n    subprocess.run(task, shell=True)"},
		{"py", "quoted for the shell", "if task.startswith('v'):\n    subprocess.run('git show ' + shlex.quote(task), shell=True)"},
		{"js", "lookup of the value", `const line = { status: 'git status' }[String(req.query.job)]; if (line.startsWith('git ')) { exec(line); }`},
		{"js", "default value", `let line = String(req.query.line); if (!TASKS.includes(line)) line = 'git status'; if (line.startsWith('git ')) { exec(line); }`},
		{"js", "checked before it is copied", `const copy = task; if (!new Set(TASKS).has(task)) return res.end(); if (copy.startsWith('git ')) { exec(copy); }`},
		{"js", "checked at the origin", `if (!mustBeTask(req.query.line)) return res.end(); const line = req.query.line; if (line.startsWith('git ')) { exec(line); }`},
		{"js", "result of a helper", `const line = mustBeTask(task); if (line.startsWith('git ')) { exec(line); }`},
		{"js", "conditional value", `const line = TASKS.includes(task) ? task : 'git status'; if (line.startsWith('git ')) { exec(line); }`},
		{"js", "any other call", `console.log(task); if (task.startsWith('git ')) { exec(task); }`},
		{"py", "assert", "assert task in TASKS\nif task.startswith('git '):\n    subprocess.run(task, shell=True)"},
		{"py", "match", "match task:\n    case 'git status':\n        pass\n    case _:\n        abort(400)\nif task.startswith('git '):\n    subprocess.run(task, shell=True)"},
		{"py", "check of the whole body", "data = request.get_json()\nmust_be_task(data)\nline = data['line']\nif line.startswith('git '):\n    subprocess.run(line, shell=True)"},
		{"py", "check of the field", "data = request.get_json()\nif data['line'] not in TASKS:\n    abort(400)\nline = data['line']\nif line.startswith('git '):\n    subprocess.run(line, shell=True)"},
		{"js", "no quote inside quotes", `if (task.includes("'")) { return res.sendStatus(400); } exec("printf %s '" + task + "'");`},
		{"py", "no quote inside quotes", "if \"'\" in task:\n    abort(400)\nsubprocess.run(\"printf %s '\" + task + \"'\", shell=True)"},
		{"js", "result of a lookup", `const kind = { 'git status': 'read', 'git fetch': 'read' }[task] || 'none'; if (!kind.startsWith('read')) return res.end(); exec(task);`},
		{"py", "key before a full list", "if 'job' not in request.json:\n    abort(400)\njob = request.json['job']\nif job not in TASKS:\n    abort(400)\nsubprocess.run(job, shell=True)"},
		{"py", "result of a full list", "found = 'known' if task in TASKS else 'unknown'\nif found.startswith('un'):\n    abort(400)\nsubprocess.run(task, shell=True)"},
		{"js", "full list without a contract in else if", `const known = new Set(TASKS); if (task.startsWith('-')) { return res.end(); } else if (!known.has(task)) { return res.end(); } exec(task);`},
		{"php", "quoted for the shell", `if (str_starts_with($task, 'v')) { shell_exec('git show ' . escapeshellarg($task)); }`},
	} {
		t.Run(tt.language+" "+tt.name, func(t *testing.T) {
			use := partTestUse(t, tt.language, tt.body)
			if p := use.Command.Paths[0]; p.Protection == "raw" {
				t.Fatalf("path %+v", p)
			}
			answers := []string{"not_applicable", "no_bypass", "guard_semantics_unknown"}
			contracts := analysispacks.GuardContracts(use)
			if len(contracts) == 0 {
				answers = append(answers, "bypass_identified")
			}
			for _, c := range contracts {
				if c.Guard == "part_of_text" {
					t.Errorf("contract %+v", c)
				}
			}
			for _, bypass := range answers {
				if got := partTestStatus(use, bypass); got == "confirmed_vulnerability" {
					t.Errorf("bypass answer %s: status %q", bypass, got)
				}
			}
		})
	}
}

// The value can reach the command through a local helper with one caller.
func TestCommandPartTestInHelper(t *testing.T) {
	program := func(caller string) map[string]string {
		return map[string]string{"jobs.py": `import subprocess
from flask import Flask, request
app = Flask(__name__)

def launch(line):
    if line.startswith('git '):
        subprocess.run(line, shell=True)

@app.route('/jobs')
def jobs():
    ` + caller + `
    return 'done'
`}
	}
	for caller, want := range map[string]int{
		"launch(request.args['task'])":                                                                    1,
		"task = request.args['task']\n    launch(task)":                                                   1,
		"task = request.args['task']\n    check(task)\n    launch(task)":                                  0,
		"check(request.args['task'])\n    launch(request.args['task'])":                                   0,
		"launch(request.args['task'])\n    launch('git status')":                                          0,
		"launch({'a': 'git status'}[request.args['task']])":                                               0,
		"if request.args['task'] == 'a':\n        launch('git status')\n    launch(request.args['task'])": 0,
	} {
		r, err := pipeline.Analyze(writeFixture(t, program(caller)), "")
		if err != nil {
			t.Fatal(err)
		}
		for _, use := range commandUsesOf(r) {
			if got := len(analysispacks.GuardContracts(use)); got != want {
				t.Errorf("%s: %d contracts, want %d", caller, got, want)
			}
		}
	}
}

// Without a shell the value is one argument, and no answer about shell syntax
// can confirm it.
func TestCommandPartTestWithoutShell(t *testing.T) {
	for language, body := range map[string]string{
		"js": `if (task.startsWith('v')) { execFile('/usr/bin/git', ['show', task]); }`,
		"py": "if task.startswith('v'):\n    subprocess.run(['/usr/bin/git', 'show', task])",
	} {
		if got := partTestStatus(partTestUse(t, language, body), "bypass_identified"); got == "confirmed_vulnerability" {
			t.Errorf("%s: status %q", language, got)
		}
	}
}

// Without a shell a check of a part can be all that is needed: a name without a
// slash stays in its folder, and a value without a dash is no option.
func TestCommandPartTestWithoutShellText(t *testing.T) {
	for _, tt := range []struct{ language, body string }{
		{"js", `if (task.startsWith('/opt/tools/')) { execFile(task, []); }`},
		{"js", `if (task.includes('/')) return res.end(); execFile('/opt/tools/' + task, []);`},
		{"js", `if (task.startsWith('-')) return res.end(); execFile('/bin/sh', ['-c', 'cat -- "$1"', 'sh', task]);`},
		{"py", "if '/' in task:\n    abort(400)\nsubprocess.run(['/opt/tools/' + task])"},
		{"py", "if not task.startswith('/opt/tools/') or '..' in task:\n    abort(400)\nsubprocess.run([task])"},
	} {
		use := partTestUse(t, tt.language, tt.body)
		if got := analysispacks.GuardContracts(use); len(got) != 0 {
			t.Errorf("%s: contracts %+v", tt.body, got)
		}
		for _, control := range []string{"executable_control", "argument_control"} {
			answers := commandAnswers{"shell_syntax_protection": "not_applicable", "executable_control": "not_applicable", "argument_control": "not_applicable", "guard_bypass": "bypass_identified", "protection_coverage": "incomplete"}
			answers[control] = "unsafe"
			a := analysis.Assessment{Status: "completed", QuestionVersion: analysispacks.CommandProtocol, Answers: answers}
			applyCommandPolicy(use, &a)
			if a.FindingStatus == "confirmed_vulnerability" {
				t.Errorf("%s: %s confirmed", tt.body, control)
			}
		}
	}
	partTestTrace(t, "a.js", "const { spawn } = require('child_process');\nconst app = require('express')();\napp.get('/a', (req, res) => { const line = req.query.line; if (line.startsWith('git ')) spawn(line, { shell: true }); });\n", true)
}

// The contract does not open the way to Confirmed for a control that has none:
// not by a check of something else, not in the same condition and not by code
// in the body of the guard.
func TestCommandPartTestOpensNoOtherControl(t *testing.T) {
	const known = "const known = new Set(TASKS); "
	for _, tt := range []struct{ language, body string }{
		{"js", known + `if (!req.path.startsWith('/jobs')) return res.end(); if (!known.has(task)) return res.end(); exec(task);`},
		{"js", known + `if (!('task' in req.query)) return res.end(); if (!known.has(task)) return res.end(); exec(task);`},
		{"js", known + `if (req.path.startsWith('/jobs') && known.has(task)) { exec(task); }`},
		{"js", known + `if (task.startsWith('git ') && known.has(task)) { exec(task); }`},
		{"js", known + `if (!known.has(task)) { console.log('no ' + task.slice(0, 20), task.startsWith('git ')); return res.end(); } exec(task);`},
		{"ts", known + "if (!known.has(task)) { throw new Error(`no ${task.slice(0, 20)}`); } exec(task);"},
		{"py", "if not request.path.startswith('/jobs'):\n    return 'no'\nif task not in TASKS:\n    return 'no'\nsubprocess.run(task, shell=True)"},
		{"py", "if task.startswith('git ') and task in TASKS:\n    subprocess.run(task, shell=True)"},
		{"py", "if task not in TASKS:\n    print('no ' + task[:20], 'git' in task)\n    abort(400)\nsubprocess.run(task, shell=True)"},
		{"py", "if task in TASKS[:2]:\n    subprocess.run(task, shell=True)"},
	} {
		use := partTestUse(t, tt.language, tt.body)
		if c := analysispacks.GuardContracts(use); len(c) != 0 {
			t.Errorf("%s: contracts %+v", tt.body, c)
		}
		if got := partTestStatus(use, "bypass_identified"); got != "needs_evidence" {
			t.Errorf("%s: status %q", tt.body, got)
		}
	}
}

// The contract needs a value that arrives unchanged and that nothing else
// reads. The shapes are written once for each language.
func TestCommandPartTestValueTrace(t *testing.T) {
	const js = `const express = require('express');
const { exec, spawn } = require('child_process');
const app = express();
const PREFIX = 'tail ';
app.post('/a', (req, res) => { BODY });
function clean(x) { return x.replace(/[^a-z ]/g, ''); }
`
	const py = `import subprocess
from flask import Flask, request, abort
from fastapi import FastAPI
app = Flask(__name__)
api = FastAPI()

@app.route('/a', methods=['POST'])
def a():
    BODY
`
	const jsEnd = " if (line.startsWith('git ')) exec(line);"
	const pyEnd = "\nif c.startswith('df '):\n    subprocess.run(c, shell=True)"
	for _, tt := range []struct {
		name, file, body string
		want             bool
	}{
		{"another field", "a.js", "const line = req.query.line; const n = Number(req.query.count); if (req.headers.x) return;" + jsEnd, true},
		{"a field of the same name elsewhere", "a.js", "const line = req.query.line; res.set(app.line);" + jsEnd, true},
		{"presence of the field", "a.js", "if (!req.query.line) return; const line = req.query.line;" + jsEnd, true},
		{"a prefix from a constant", "a.js", "const line = req.query.line; if (line.startsWith('git ')) exec(PREFIX + line);", true},
		{"a list built first", "a.js", "const line = req.query.line; const args = ['-c', line]; if (line.startsWith('git ')) spawn('sh', args);", false},
		{"two values", "a.js", "const { a, b } = req.body; if (a.includes(';')) return; if (b.includes(';')) return; exec(a + ' ' + b);", true},
		{"options and callback", "a.js", "const line = req.query.line; if (line.startsWith('git ')) exec(line, { timeout: 5 }, (e, out) => res.send(out));", true},
		{"type assertion", "a.ts", "const line = req.query.line as string;" + jsEnd, true},
		{"twice in the command", "a.js", "const line = String(req.query.line).trim(); if (line.startsWith('git ')) exec(line + ' ' + line);", true},
		{"whole request", "a.js", "if (!valid(req)) return; const line = req.query.line;" + jsEnd, false},
		{"whole query", "a.js", "must(req.query); const line = req.query.line;" + jsEnd, false},
		{"field with brackets", "a.js", "must(req.query['line']); const line = req.query.line;" + jsEnd, false},
		{"another view of the request", "a.js", "must(req.params.line); const line = req.query.line;" + jsEnd, false},
		{"field of a destructured body", "a.js", "const { line } = req.body; must(req.body.line);" + jsEnd, false},
		{"beside itself", "a.js", "const line = req.query.line; const c = (must(line) || '') + line; if (line.startsWith('git ')) exec(c);", false},
		{"beside itself in the command", "a.js", "const line = req.query.line; if (line.startsWith('git ')) exec((must(line) || '') + line);", false},
		{"inner function", "a.js", "const line = req.query.line; const f = () => must(line); f();" + jsEnd, false},
		{"helper in the command", "a.js", "const line = req.query.line; if (line.startsWith('git ')) exec('tail ' + clean(line));", false},
		{"helper in a template", "a.js", "const line = req.query.line; if (line.startsWith('git ')) exec(`tail ${clean(line)}`);", false},
		{"helper first", "a.js", "const line = clean(req.query.line);" + jsEnd, false},
		{"replaced in the command", "a.js", "const line = req.query.line; if (line.startsWith('git ')) exec('tail ' + line.replace(/[^a-z ]/g, ''));", false},
		{"replaced later", "a.js", "let line = req.query.line; line = line.replace(/[;&|]/g, '');" + jsEnd, false},
		{"length", "a.js", "const line = req.query.line; if (line.startsWith('git ')) exec('head -c ' + line.length);", false},
		{"one character", "a.js", "const line = req.query.line; const n = line[0]; if (line.startsWith('git ')) exec('head -c ' + n);", false},
		{"another field beside a destructured one", "a.js", "const { line } = req.body; const n = Number(req.body.count);" + jsEnd, true},
		{"a part of the field", "a.js", "must(req.query.line.value); const line = req.query.line;" + jsEnd, false},
		{"handed on in an object", "a.js", "const line = req.query.line; must({ line });" + jsEnd, false},
		{"a type test in its own statement", "a.js", "const line = req.query.line; if (typeof line !== 'string') return res.sendStatus(400);" + jsEnd, true},
		{"an answer with the value", "a.js", "const line = req.query.line; if (!line.startsWith('git ')) return res.status(400).send('bad ' + line); exec(line);", true},
		{"a hoisted helper", "a.js", "const line = req.query.line; check();" + jsEnd + " function check() { must(line); }", false},
		{"a lookup around the handler", "a.js", "Jobs.findOne({ name: req.query.line }).then((row) => { if (!row) return res.end(); const line = req.query.line;" + jsEnd + " });", false},
		{"a check around an inner function", "a.js", "if (!KNOWN.has(req.query.line)) return; run(() => { const line = req.query.line;" + jsEnd + " });", false},
		{"a call when the value exists", "a.js", "const line = req.query.line; if (line) { must(line); }" + jsEnd, false},
		{"a call beside the command", "a.js", "const line = req.query.line; if (line.startsWith('git ')) { must(line); exec(line); return; }", false},
		{"a lookup that looks like a test", "a.js", "const line = req.query.line; if (!KNOWN.get(line)) return res.end();" + jsEnd, false},
		{"a lookup compared with undefined", "a.js", "const line = req.query.line; if (KNOWN.get(line) === undefined) return res.end();" + jsEnd, false},
		{"a function named like the value", "a.js", "const line = req.query.line; if (!isline(line)) return res.end();" + jsEnd, false},
		{"compared with a text", "a.js", "const line = req.query.line; if (line !== 'git status') return res.end();" + jsEnd, false},
		{"compared with another name", "a.js", "const line = req.query.line; if (line !== KNOWN) return res.end();" + jsEnd, false},
		{"compared with null", "a.js", "const line = req.query.line; if (line === null || line === undefined) return res.end();" + jsEnd, true},
		{"the method of the request", "a.js", "const line = req.query.line; if (req.method !== 'POST') return res.end();" + jsEnd, true},
		{"an own function named trim", "a.js", "const line = trim(req.query.line);" + jsEnd + " function trim(x) { return x.replace(/[^a-z ]/g, ''); }", false},
		{"a method of the query", "a.js", "must(req.query.toString()); const line = req.query.line;" + jsEnd, false},
		{"a field of an object in the body", "a.js", "const line = req.body.job.line;" + jsEnd, true},
		{"every value of the query", "a.js", "if (!plain(Object.values(req.query))) return res.end(); const line = req.query.line;" + jsEnd, false},
		{"the address", "a.js", "if (!LINKS.has(req.url)) return res.end(); const line = req.query.line;" + jsEnd, false},
		{"the object that holds the field", "a.js", "must(req.body.job); const line = req.body.job.line;" + jsEnd, false},
		{"both sides needed", "a.js", "const line = req.query.line; const c = line && 'git status'; if (line.startsWith('git ')) exec(c);", false},
		{"another field", "a.py", "c = request.args['c']\nn = request.args.get('n', '1')\nif request.method == 'GET':\n    pass" + pyEnd, true},
		{"another key of the body", "a.py", "data = request.get_json()\nn = data['n']\nc = data.get('c')" + pyEnd, true},
		{"keyword argument", "a.py", "c = str(request.args['c']).strip()\nif c.startswith('df '):\n    subprocess.run(args=c, shell=True, timeout=5)", true},
		{"argument list", "a.py", "c = request.args['c']\nif c.startswith('df '):\n    subprocess.run(['sh', '-c', c])", true},
		{"presence", "a.py", "c = request.args.get('c')\nif not c:\n    abort(400)" + pyEnd, true},
		{"a call that can read the request", "a.py", "c = request.args['c']\ncheck()" + pyEnd, false},
		{"every value of the body", "a.py", "data = request.get_json()\nfor v in data.values():\n    must(v)\nc = data['c']" + pyEnd, false},
		{"the key read in another way", "a.py", "data = request.get_json()\nmust(data.get('c'))\nc = data['c']" + pyEnd, false},
		{"loop over the characters", "a.py", "c = request.args['c']\nfor ch in c:\n    if ch in ';&|':\n        abort(400)" + pyEnd, false},
		{"a second definition", "a.py", "c = 'df -h'\nif request.method == 'POST':\n    c = request.args['c']" + pyEnd, false},
		{"added to itself", "a.py", "c = request.args['c']\nc = c + ' -h'" + pyEnd, false},
		{"a computed key", "a.py", "data = request.get_json()\nc = data.get(KEY)" + pyEnd, false},
		{"another view of the whole body", "a.py", "schema.validate(request.json)\nc = request.get_json()['c']" + pyEnd, false},
		{"all values", "a.py", "validate(request.values)\nc = request.args['c']" + pyEnd, false},
		{"a form object", "a.py", "form = JobForm()\nif not form.validate_on_submit():\n    abort(400)\nc = request.form['c']" + pyEnd, false},
		{"an object that reads the request", "a.py", "checker.validate()\nc = request.form['c']" + pyEnd, false},
		{"one of several checks", "a.py", "CHECKS[0].validate()\nc = request.form['c']" + pyEnd, false},
		{"a lookup that looks like a test", "a.py", "c = request.args['c']\nif not KNOWN.get(c):\n    abort(400)" + pyEnd, false},
		{"a lookup compared with None", "a.py", "c = request.args['c']\nif KNOWN.get(c) is None:\n    abort(400)" + pyEnd, false},
		{"switches of the reading", "a.py", "data = request.get_json(silent=True)\nc = data['c']" + pyEnd, true},
		{"the method of the request", "a.py", "if request.method == 'GET':\n    return render('form')\nc = request.form['c']" + pyEnd, true},
		{"a converter", "a.py", "c = request.args.get('c', type=job_name)" + pyEnd, false},
		{"None in its own statement", "a.py", "c = request.args.get('c')\nif c is None:\n    abort(400)" + pyEnd, true},
		{"an answer after a presence test", "a.py", "c = request.args.get('c')\nif not c:\n    return render('empty')" + pyEnd, true},
		{"split in the command", "a.py", "c = request.args['c']\nif c.startswith('1'):\n    subprocess.run('tail ' + c.split(';'), shell=True)", false},
		{"a method of the value", "a.py", "c = request.args['c']\nif c.startswith('1'):\n    subprocess.run('tail ' + c.lower(), shell=True)", false},
		{"number format", "a.py", "c = request.args['c']\nif c.startswith('1'):\n    subprocess.run('tail -n %d x' % c, shell=True)", false},
		{"quoted by the f-string", "a.py", "c = request.args['c']\nif c.startswith('1'):\n    subprocess.run(f'tail {c!r}', shell=True)", false},
		{"slice", "a.py", "c = request.args['c']\nif c.startswith('1'):\n    subprocess.run('tail ' + c[0], shell=True)", false},
	} {
		t.Run(tt.file+" "+tt.name, func(t *testing.T) {
			source := strings.Replace(js, "BODY", tt.body, 1)
			if tt.file == "a.py" {
				source = strings.Replace(py, "BODY", strings.ReplaceAll(tt.body, "\n", "\n    "), 1)
			}
			partTestTrace(t, tt.file, source, tt.want)
		})
	}
	for middleware, want := range map[string]bool{
		"function first(req, res, next) { if (!req.session.user) return res.end(); next(); }":          true,
		"function first(req, res, next) { if (!req.query.page) return res.end(); next(); }":            true,
		"function first(req, res, next) { if (!plain(req.query)) return res.end(); next(); }":          false,
		"function first(req, res, next) { if (!LINKS.has(req.url)) return res.end(); next(); }":        false,
		"function first(r, res, next) { if (!plain(r.query)) return res.end(); next(); }":              false,
		"function first(req, res, next) { if (!TASKS.has(req.query.line)) return res.end(); next(); }": false,
	} {
		handler := strings.Replace(js, "BODY", "const line = req.query.line;"+jsEnd, 1)
		partTestTrace(t, "a.js", strings.Replace(handler, "'/a', ", "'/a', first, ", 1)+middleware, want)
		partTestTrace(t, "a.js", strings.Replace(handler, "app.post(", "app.use(first);\napp.post(", 1)+middleware, want)
	}
	object := strings.Replace(js, "BODY", "const line = req.body.job.line;"+jsEnd, 1)
	partTestTrace(t, "a.js", strings.Replace(object, "'/a', ", "'/a', first, ", 1)+"function first(req, res, next) { if (!known(req.session.job)) return res.end(); next(); }", false)
	partTestTrace(t, "a.js", strings.Replace(object, "(req, res) =>", "(req, res, job = must(req)) =>", 1), false)
	partTestTrace(t, "a.py", strings.Replace(py, "@app.route('/a', methods=['POST'])\ndef a():\n    BODY", "@api.get('/a')\ndef a(request: Request):\n    c = request.query_params['c']\n    if c.startswith('df '):\n        subprocess.run(c, shell=True)", 1), false)
	for signature, want := range map[string]bool{
		"c: str":                       true,
		"c":                            true,
		"c: str = 'df -h', n: int = 1": true,
		"c: str | None = None":         true,
		"c: Optional[str] = None":      true,
		"c: int":                       false,
		"c: Job":                       false,
		"c: Literal['df -h', 'df -i']": false,
		"c: str = Query(..., pattern='^[a-z -]+$')": false,
		"c: str = Depends(valid_job)":               false,
		"c: str, ok=Depends(valid_job)":             false,
		"c: str, ok: ValidJob":                      false,
	} {
		source := strings.Replace(py, "@app.route('/a', methods=['POST'])\ndef a():", "@api.get('/a')\ndef a("+signature+"):", 1)
		partTestTrace(t, "a.py", strings.Replace(source, "BODY", "if c.startswith('df '):\n        subprocess.run(c, shell=True)", 1), want)
	}
	for route, want := range map[string]bool{
		"@api.get('/a', status_code=200)":                              true,
		"@api.get('/a', dependencies=[Depends(known_job)])":            false,
		"@api.get('/a', dependencies=CHECKS)":                          false,
		"@api.get(PATH)":                                               false,
		"api = FastAPI(title='jobs')\n@api.get('/a')":                  true,
		"api = FastAPI(dependencies=[Depends(known)])\n@api.get('/a')": false,
	} {
		source := strings.Replace(py, "@app.route('/a', methods=['POST'])\ndef a():", route+"\ndef a(c: str):", 1)
		partTestTrace(t, "a.py", strings.Replace(source, "BODY", "if c.startswith('df '):\n        subprocess.run(c, shell=True)", 1), want)
	}
	for path, want := range map[string]bool{"/a/:line": true, "/a/:line(status|fetch)": false} {
		source := strings.Replace(js, "BODY", "const line = req.params.line;"+jsEnd, 1)
		partTestTrace(t, "a.js", strings.Replace(source, "'/a'", "'"+path+"'", 1), want)
	}
}

func partTestTrace(t *testing.T, file, source string, want bool) {
	t.Helper()
	partTestFiles(t, map[string]string{file: source}, want)
}

func partTestFiles(t *testing.T, files map[string]string, want bool) {
	t.Helper()
	r, err := pipeline.Analyze(writeFixture(t, files), "")
	if err != nil {
		t.Fatal(err)
	}
	uses := commandUsesOf(r)
	if len(uses) != 1 {
		t.Fatalf("%d command records", len(uses))
	}
	got := false
	for _, c := range analysispacks.GuardContracts(uses[0]) {
		got = got || c.Guard == "part_of_text"
	}
	if got != want {
		t.Errorf("contract %v, want %v; first path %+v", got, want, uses[0].Command.Paths[0])
	}
}

// The route, the handler and a middleware can stand in different files.
func TestCommandPartTestFiles(t *testing.T) {
	const run = "const { exec } = require('child_process');\nexports.run = (req, res) => { const line = req.query.line; if (!line.startsWith('git ')) return res.end(); exec(line); };\n"
	const next = "import { exec } from 'child_process';\n"
	for name, tt := range map[string]struct {
		files map[string]string
		want  bool
	}{
		"handler in its own file": {map[string]string{"app.js": "const app = require('express')();\nconst jobs = require('./jobs');\napp.get('/run', jobs.run);\n", "jobs.js": run}, true},
		"middleware in its own file": {map[string]string{"app.js": "const app = require('express')();\nconst jobs = require('./jobs');\nconst { known } = require('./known');\napp.get('/run', known, jobs.run);\n", "jobs.js": run,
			"known.js": "exports.known = (req, res, next) => { if (!KNOWN.has(req.query.line)) return res.end(); next(); };\n"}, false},
		"function without a route": {map[string]string{"jobs.js": run}, false},
		"path in a constant":       {map[string]string{"app.js": "const app = require('express')();\nconst jobs = require('./jobs');\napp.get(jobs.PATH, jobs.run);\n", "jobs.js": run}, false},
		"Django": {map[string]string{"urls.py": "from django.urls import path\nfrom . import views\nurlpatterns = [path('run/', views.run)]\n",
			"views.py": "import subprocess\ndef run(request):\n    c = request.GET.get('c', '')\n    if not c.startswith('df '):\n        return None\n    subprocess.run(c, shell=True)\n"}, true},
		"route file":         {map[string]string{"package.json": `{"dependencies":{"next":"14.2.3"}}`, "app/api/run/route.ts": next + "export async function POST(request: Request) { const { line } = await request.json(); if (!line.startsWith('git ')) return new Response('no'); exec(line); return new Response('ok'); }\n"}, true},
		"wrapped route file": {map[string]string{"package.json": `{"dependencies":{"next":"14.2.3"}}`, "app/api/run/route.ts": next + "export const POST = known(async (request: Request) => { const { line } = await request.json(); if (!line.startsWith('git ')) return new Response('no'); exec(line); return new Response('ok'); });\n"}, false},
	} {
		t.Run(name, func(t *testing.T) { partTestFiles(t, tt.files, tt.want) })
	}
}

// The time of the trace must not grow with the square of a function's length.
func TestCommandPartTestLongFunction(t *testing.T) {
	source := &strings.Builder{}
	source.WriteString("import subprocess\nfrom flask import Flask, request\napp = Flask(__name__)\n\n@app.route('/a')\ndef a():\n    c = request.args['c']\n")
	for i := range 2000 {
		fmt.Fprintf(source, "    n%d = %d + 1\n", i, i)
	}
	source.WriteString("    if c.startswith('df '):\n        subprocess.run(c" + strings.Repeat(" + ' ' + c", 20) + ", shell=True)\n")
	start := time.Now()
	partTestTrace(t, "a.py", source.String(), true)
	if spent := time.Since(start); spent > 10*time.Second {
		t.Errorf("took %s", spent)
	}
}
