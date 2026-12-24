package judge

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/pipeline"
)

// partTestProgram puts one handler body into a small application. The value
// from the request is `task`, and TASKS is a list of whole commands.
func partTestProgram(language, body string) map[string]string {
	switch language {
	case "js":
		return map[string]string{"package.json": `{"dependencies":{"express":"4.18.2"}}`, "jobs.js": `const express = require('express');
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

// partTestStatus is the status of a vulnerable answer that names no bypass.
func partTestStatus(use analysis.CandidateUse) string {
	a := analysis.Assessment{Status: "completed", QuestionVersion: analysispacks.CommandProtocol, Answers: commandAnswers{"shell_syntax_protection": "vulnerable", "executable_control": "not_applicable", "argument_control": "not_applicable", "guard_bypass": "not_applicable", "protection_coverage": "incomplete"}}
	applyCommandPolicy(use, &a)
	return a.FindingStatus
}

// A check that reads only a part of the text leaves the shell path as it is
// without the check, in every language (partial-text-checks).
func TestCommandPartTestIsNoGuard(t *testing.T) {
	without := map[string]string{
		"js":  `exec(task);`,
		"py":  `subprocess.run(task, shell=True)`,
		"php": `shell_exec($task);`,
	}
	for _, tt := range []struct{ language, name, body string }{
		{"js", "begins", `if (task.startsWith('git ')) { exec(task); }`},
		{"js", "begins, rejecting", `if (!task.startsWith('git ')) return res.sendStatus(400); exec(task);`},
		{"js", "ends", `if (task.endsWith('.log')) { exec(task); }`},
		{"js", "contains", `if (task.includes('git')) { exec(task); }`},
		{"js", "contains, rejecting its absence", `if (!task.includes('git')) { return res.sendStatus(400); } exec(task);`},
		{"js", "begins and ends", `if (task.startsWith('git ') && task.endsWith('s')) { exec(task); }`},
		{"js", "begins, beside a type test", `if (typeof task === 'string' && task.startsWith('git ')) { exec(task); }`},
		{"js", "must not begin", `if (task.startsWith('-')) { return res.sendStatus(400); } exec(task);`},
		{"js", "else branch", `if (task.startsWith('-')) { res.sendStatus(400); } else { exec(task); }`},
		{"js", "two checks, one after the other", `if (!task.startsWith('git ')) return res.sendStatus(400); if (task.endsWith('s')) { exec(task); }`},
		{"py", "begins", "if task.startswith('git '):\n    subprocess.run(task, shell=True)"},
		{"py", "begins, rejecting", "if not task.startswith('git '):\n    abort(400)\nsubprocess.run(task, shell=True)"},
		{"py", "ends", "if task.endswith('.log'):\n    subprocess.run(task, shell=True)"},
		{"py", "begins with one of", "if task.startswith(('git ', 'svn ')):\n    subprocess.run(task, shell=True)"},
		{"py", "contains", "if 'git' in task:\n    subprocess.run(task, shell=True)"},
		{"py", "begins or ends", "if task.startswith('git ') or task.endswith('.log'):\n    subprocess.run(task, shell=True)"},
		{"php", "begins", `if (str_starts_with($task, 'git ')) { shell_exec($task); }`},
		{"php", "begins, rejecting", `if (!str_starts_with($task, 'git ')) { exit; } shell_exec($task);`},
		{"php", "ends", `if (str_ends_with($task, '.log')) { shell_exec($task); }`},
		{"php", "contains", `if (str_contains($task, 'git')) { shell_exec($task); }`},
	} {
		t.Run(tt.language+" "+tt.name, func(t *testing.T) {
			got, bare := partTestUse(t, tt.language, tt.body), partTestUse(t, tt.language, without[tt.language])
			if g, w := got.Command.Paths[0], bare.Command.Paths[0]; g.Protection != w.Protection || g.Operand != w.Operand || g.Protection != "raw" || len(g.Controls) != 0 {
				t.Fatalf("path %+v, without the check %+v", g, w)
			}
			for _, fact := range got.Completeness.ModelFacts {
				if strings.Contains(fact, "shell_command: guarded") {
					t.Fatalf("the model is still told that the path is guarded: %s", fact)
				}
			}
			for _, c := range analysispacks.GuardContracts(got) {
				if c.Guard == "allow_list" {
					t.Fatalf("the model is told that the check is an allow-list: %+v", c)
				}
			}
			if g, w := partTestStatus(got), partTestStatus(bare); g != w || g != "confirmed_vulnerability" {
				t.Fatalf("status %q, without the check %q", g, w)
			}
		})
	}
}

// Any other control on the path, and any test that is not a part test of the
// value, keeps today's result: a vulnerable answer alone never confirms.
func TestCommandPartTestBesideAnotherControl(t *testing.T) {
	for _, tt := range []struct{ language, name, body string }{
		{"js", "full list", `if (task.startsWith('git ') && TASKS.includes(task)) { exec(task); }`},
		{"js", "full list before", `if (!TASKS.includes(task)) return res.sendStatus(400); if (task.startsWith('git ')) { exec(task); }`},
		{"js", "anchored pattern", `if (task.startsWith('git ') && /^[a-z ]+$/.test(task)) { exec(task); }`},
		{"js", "own validator", `if (task.startsWith('git ') && allowed(task)) { exec(task); }`},
		{"js", "length", `if (task.startsWith('git ') && task.length < 5) { exec(task); }`},
		{"js", "deny-list", `if (task.includes(';') || task.includes('|') || task.includes('&')) return res.sendStatus(400); exec(task);`},
		{"js", "deny-list, enclosing", `if (!task.includes(';') && !task.includes('|')) { exec(task); }`},
		{"js", "deny-list, else branch", `if (task.includes(';')) { res.sendStatus(400); } else { exec(task); }`},
		{"js", "part test of another value", `const kind = { 'git status': 'read', 'git fetch': 'write' }[task]; if (task.startsWith('git ') && kind.startsWith('r')) { exec(task); }`},
		{"js", "the value is the part", `if ('git status'.startsWith(task)) { exec(task); }`},
		{"js", "list membership", `if (TASKS.includes(task)) { exec(task); }`},
		{"js", "check inside the test", `if (task.startsWith(prefixOf(task))) { exec(task); }`},
		{"js", "no shell", `if (task.startsWith('v')) { execFile('/usr/bin/git', ['show', task]); }`},
		{"py", "full list", "if task.startswith('git ') and task in TASKS:\n    subprocess.run(task, shell=True)"},
		{"py", "full list before", "if task not in TASKS:\n    abort(400)\nif task.startswith('git '):\n    subprocess.run(task, shell=True)"},
		{"py", "anchored pattern", "if task.startswith('git ') and re.fullmatch(r'[a-z ]+', task):\n    subprocess.run(task, shell=True)"},
		{"py", "own validator", "if task.startswith('git ') and allowed(task):\n    subprocess.run(task, shell=True)"},
		{"py", "deny-list", "if ';' in task or '|' in task:\n    abort(400)\nsubprocess.run(task, shell=True)"},
		{"py", "deny-list, not in", "if ';' not in task:\n    subprocess.run(task, shell=True)"},
		{"py", "deny-list, else branch", "if ';' in task:\n    abort(400)\nelse:\n    subprocess.run(task, shell=True)"},
		{"py", "match object", "found = re.fullmatch(r'(git [a-z]+)', task)\nif found:\n    subprocess.run(found.group(1), shell=True)"},
		{"py", "the value is the part", "if task in 'git status':\n    subprocess.run(task, shell=True)"},
		{"py", "no shell", "if task.startswith('v'):\n    subprocess.run(['/usr/bin/git', 'show', task])"},
		{"py", "quoted for the shell", "if task.startswith('v'):\n    subprocess.run('git show ' + shlex.quote(task), shell=True)"},
		{"php", "quoted for the shell", `if (str_starts_with($task, 'v')) { shell_exec('git show ' . escapeshellarg($task)); }`},
	} {
		t.Run(tt.language+" "+tt.name, func(t *testing.T) {
			use := partTestUse(t, tt.language, tt.body)
			if p := use.Command.Paths[0]; p.Protection == "raw" {
				t.Fatalf("path %+v", p)
			}
			if got := partTestStatus(use); got == "confirmed_vulnerability" {
				t.Fatalf("status %q", got)
			}
		})
	}
}

// The scanner does not record these protections as controls. Beside a part
// test the path is raw, as it is without the part test, and only the model's
// reading of the source keeps the record from Confirmed.
func TestCommandPartTestKnownLimit(t *testing.T) {
	for _, tt := range []struct{ language, name, body, without string }{
		{"js", "helper that throws", `mustBeTask(task); if (task.startsWith('git ')) { exec(task); }`, `mustBeTask(task); exec(task);`},
		{"js", "switch", `switch (task) { case 'git status': break; default: return res.sendStatus(400); } if (task.startsWith('git ')) { exec(task); }`, `switch (task) { case 'git status': break; default: return res.sendStatus(400); } exec(task);`},
		{"js", "replacement", `const plain = task.replace(/[^a-z ]/g, ''); if (plain.startsWith('git ')) { exec(plain); }`, `const plain = task.replace(/[^a-z ]/g, ''); exec(plain);`},
		{"py", "helper that raises", "must_be_task(task)\nif task.startswith('git '):\n    subprocess.run(task, shell=True)", "must_be_task(task)\nsubprocess.run(task, shell=True)"},
		{"py", "index in try", "try:\n    TASKS.index(task)\nexcept ValueError:\n    abort(400)\nif task.startswith('git '):\n    subprocess.run(task, shell=True)", "try:\n    TASKS.index(task)\nexcept ValueError:\n    abort(400)\nsubprocess.run(task, shell=True)"},
	} {
		t.Run(tt.language+" "+tt.name, func(t *testing.T) {
			got, bare := partTestUse(t, tt.language, tt.body), partTestUse(t, tt.language, tt.without)
			if g, w := got.Command.Paths[0].Protection, bare.Command.Paths[0].Protection; g != w || g != "raw" {
				t.Fatalf("path %q, without the part test %q", g, w)
			}
		})
	}
}
