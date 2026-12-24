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
		{"js", "no double quote inside double quotes", `if (task.includes('"')) { return res.sendStatus(400); } exec('echo "' + task + '"');`},
		{"ts", "begins", `if (task.startsWith('git ')) { exec(task); }`},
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

// A protection beside the part test keeps a vulnerable answer from Confirmed
// unless the model names a bypass, whether or not the scanner records it.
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
			for _, bypass := range []string{"not_applicable", "no_bypass", "guard_semantics_unknown"} {
				if got := partTestStatus(use, bypass); got == "confirmed_vulnerability" {
					t.Errorf("bypass answer %s: status %q", bypass, got)
				}
			}
		})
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

// The choice of the executable has the same rule: a path that begins right can
// still lead to another program.
func TestCommandPartTestExecutable(t *testing.T) {
	for language, body := range map[string]string{
		"js": `if (task.startsWith('/opt/tools/')) { execFile(task, []); }`,
		"py": "if task.startswith('/opt/tools/'):\n    subprocess.run([task])",
	} {
		use := partTestUse(t, language, body)
		for bypass, want := range map[string]string{"bypass_identified": "confirmed_vulnerability", "no_bypass": "needs_evidence", "guard_semantics_unknown": "needs_evidence"} {
			a := analysis.Assessment{Status: "completed", QuestionVersion: analysispacks.CommandProtocol, Answers: commandAnswers{"shell_syntax_protection": "not_applicable", "executable_control": "unsafe", "argument_control": "not_applicable", "guard_bypass": bypass, "protection_coverage": "incomplete"}}
			applyCommandPolicy(use, &a)
			if a.FindingStatus != want {
				t.Errorf("%s, bypass answer %s: status %q, want %q", language, bypass, a.FindingStatus, want)
			}
		}
	}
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
