package langpy

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
)

// subprocessPositionCases give a call of the subprocess family that takes "executable" or
// "shell" by position. Q is the call as the route binds it. The request values have other
// names in each case, so that the reading cannot rest on one spelling.
var subprocessPositionCases = []struct {
	name, body string
	shell      string            // the shell mode of the record
	slots      map[string]string // the text of an argument, and the slot that it goes to
	blockers   string
}{
	{"the eighth value is close_fds, not a shell",
		"job = request.args['job']\n    Q(job, -1, None, None, None, None, None, True)",
		"disabled", map[string]string{"job": "executable"}, "command_argv_unresolved"},
	{"a request value as close_fds is no shell option",
		"Q(request.form['tool'], 4096, None, None, None, None, None, request.form['keep'])",
		"disabled", map[string]string{"request.form['tool']": "executable"}, "command_argv_unresolved"},
	{"the ninth value is the shell",
		"line = 'du -sh ' + request.args.get('folder')\n    Q(line, 0, None, None, None, None, None, False, True)",
		"enabled", map[string]string{"line": "shell_command"}, ""},
	{"a formatted text with a shell by position",
		"Q(f\"grep {request.args['needle']} notes.txt\", -1, None, PIPE, PIPE, PIPE, None, True, True)",
		"enabled", map[string]string{"f\"grep {request.args['needle']} notes.txt\"": "shell_command"}, ""},
	{"a list with a shell by position",
		"Q(['tar', request.values['archive']], -1, None, None, None, None, None, True, True)",
		"enabled", map[string]string{"'tar'": "shell_command", "request.values['archive']": "argument:1"}, ""},
	{"a list with a false shell by position",
		"Q(['tar', request.values['archive']], -1, None, None, None, None, None, True, False)",
		"disabled", map[string]string{"'tar'": "executable", "request.values['archive']": "argument:1"}, ""},
	{"a shell that is no literal",
		"Q(request.args['what'], -1, None, None, None, None, None, True, request.args['how'] == 'sh')",
		"unknown", map[string]string{"request.args['what']": "executable", "request.args['how'] == 'sh'": "shell_option"}, "command_argv_unresolved,command_options_unresolved"},
	{"the third value is the program",
		"Q(['viewer', '--plain', 'page'], 0, request.cookies['viewer'])",
		"disabled", map[string]string{"request.cookies['viewer']": "executable_override", "'viewer'": "executable", "'--plain'": "argument:1", "'page'": "argument:2"}, ""},
	{"a value after the shell is left open",
		"Q(request.args['task'], -1, None, None, None, None, None, True, True, request.args['where'])",
		"enabled", map[string]string{"request.args['task']": "shell_command"}, "command_options_unresolved"},
	{"a keyword beside the values by position",
		"Q(request.args['task'], -1, None, None, None, None, None, True, True, executable=request.args['shell'])",
		"enabled", map[string]string{"request.args['task']": "shell_command", "request.args['shell']": "executable_override"}, ""},
	{"the shell by keyword after close_fds by position",
		"Q(request.args['task'], -1, None, None, None, None, None, False, shell=True)",
		"enabled", map[string]string{"request.args['task']": "shell_command"}, ""},
	{"a comment after the command is no value",
		"Q(\n        request.args['task'],  # the command\n        cwd='/srv',  # where it runs\n    )",
		"disabled", map[string]string{"request.args['task']": "executable"}, "command_argv_unresolved"},
	{"eight comments do not reach the shell",
		"Q(\n        ['du', request.args['dir']],  # 1\n        # 2\n        # 3\n        # 4\n        # 5\n        # 6\n        # 7\n        # 8\n        cwd='/srv',\n    )",
		"disabled", map[string]string{"'du'": "executable", "request.args['dir']": "argument:1"}, ""},
	{"a comment between the values does not move the shell",
		"Q(\n        request.args['task'],  # the command\n        -1, None, None, None, None, None, False, True)",
		"enabled", map[string]string{"request.args['task']": "shell_command"}, ""},
	{"a comment before the command",
		"Q(\n        # the command\n        request.args['task'], shell=True)",
		"enabled", map[string]string{"request.args['task']": "shell_command"}, ""},
	{"a value after a starred value has no known position",
		"Q(request.args['task'], *[-1, None], None, None, None, None, True, True)",
		"disabled", map[string]string{"request.args['task']": "executable"}, "command_argv_unresolved,command_spread_unresolved"},
	{"nine values after an empty starred value",
		"Q(request.args['task'], *[], -1, None, None, None, None, None, True)",
		"disabled", map[string]string{"request.args['task']": "executable"}, "command_argv_unresolved,command_spread_unresolved"},
}

// TestPythonSubprocessPositions shows that Popen, run, call, check_call and check_output
// take "executable" as the third and "shell" as the ninth value, under three bindings of
// the call. Python gives close_fds as the eighth. A comment is no value, and a value after a
// starred one has no known position. check_output raises TypeError in Python from the fifth
// value on: for it the cases with more say how the reader reads a call that does not run.
func TestPythonSubprocessPositions(t *testing.T) {
	bindings := []struct{ name, imports, call string }{
		{"qualified", "import subprocess\nfrom subprocess import PIPE\n", "subprocess.%s"},
		{"module alias", "import subprocess as sp\nfrom subprocess import PIPE\n", "sp.%s"},
		{"imported name", "from subprocess import PIPE, %s as start\n", "start"},
	}
	for _, function := range strings.Fields("Popen run call check_call check_output") {
		for _, binding := range bindings {
			src := strings.ReplaceAll(binding.imports, "%s", function) + "from flask import Flask, request\napp = Flask(__name__)\n"
			for i, c := range subprocessPositionCases {
				src += fmt.Sprintf("@app.post('/c%d')\ndef c%d():\n    %s\n    return ''\n", i, i, strings.ReplaceAll(c.body, "Q", strings.ReplaceAll(binding.call, "%s", function)))
			}
			r, err := Analyze(pythonFixture(t, map[string]string{"app.py": src}), "")
			if err != nil {
				t.Fatal(err)
			}
			routes := commandRoutes(r)
			for i, c := range subprocessPositionCases {
				t.Run(function+"/"+binding.name+"/"+c.name, func(t *testing.T) {
					uses := routes[fmt.Sprintf("/c%d", i)]
					if len(uses) != 1 {
						t.Fatalf("%d command records, want 1", len(uses))
					}
					u := uses[0]
					if u.Command.APIShellMode != c.shell || u.Command.EffectiveShellMode != c.shell {
						t.Errorf("shell mode %s and %s, want %s", u.Command.APIShellMode, u.Command.EffectiveShellMode, c.shell)
					}
					got := map[string]string{}
					for _, o := range u.Command.Operands {
						for _, at := range o.Context {
							got[u.Context[at].Text] = o.Slot
						}
					}
					for text, slot := range c.slots {
						if got[text] != slot {
							t.Errorf("%s is %q, want %q; operands: %v", text, got[text], slot, got)
						}
					}
					for text, slot := range got {
						if _, listed := c.slots[text]; !listed && text != "None" {
							t.Errorf("%s is %q, want no operand", text, slot)
						}
					}
					var blockers []string
					if u.Completeness != nil {
						for _, g := range u.Completeness.Blockers {
							blockers = append(blockers, g.Kind)
						}
					}
					slices.Sort(blockers)
					if s := strings.Join(slices.Compact(blockers), ","); s != c.blockers {
						t.Errorf("blockers %q, want %q", s, c.blockers)
					}
				})
			}
		}
	}
}

// TestPythonCommandCallCommentsAreNoValues shows for process calls of other layouts that a
// comment between the arguments is not read as an argument, the program or the command.
func TestPythonCommandCallCommentsAreNoValues(t *testing.T) {
	cases := []struct {
		name, call string
		slots      map[string]string
	}{
		{"before a shell command", "os.system(\n        # the command\n        request.args['job'])", map[string]string{"request.args['job']": "shell_command"}},
		{"before a list", "pty.spawn(\n        # the program\n        [request.args['tool']])", map[string]string{"request.args['tool']": "executable"}},
		{"after the program of a list layout", "os.execv(request.args['tool'],  # the program\n        ['tool', request.args['file']])", map[string]string{"request.args['tool']": "executable", "request.args['file']": "argument:1"}},
		{"after the mode", "os.spawnl(os.P_WAIT,  # the mode\n        request.args['tool'], 'tool', request.args['file'])", map[string]string{"request.args['tool']": "executable", "request.args['file']": "argument:1"}},
		{"before the environment", "os.execle(request.args['tool'], 'tool', request.args['file'],  # the last argument\n        {})", map[string]string{"request.args['tool']": "executable", "request.args['file']": "argument:1"}},
		{"between a program and its arguments", "asyncio.create_subprocess_exec(request.args['tool'],  # the program\n        request.args['file'])", map[string]string{"request.args['tool']": "executable", "request.args['file']": "argument:1"}},
	}
	src := "import asyncio, os, pty\nfrom flask import Flask, request\napp = Flask(__name__)\n"
	for i, c := range cases {
		src += fmt.Sprintf("@app.post('/c%d')\ndef c%d():\n    %s\n    return ''\n", i, i, c.call)
	}
	r, err := Analyze(pythonFixture(t, map[string]string{"app.py": src}), "")
	if err != nil {
		t.Fatal(err)
	}
	routes := commandRoutes(r)
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			uses := routes[fmt.Sprintf("/c%d", i)]
			if len(uses) != 1 {
				t.Fatalf("%d command records, want 1", len(uses))
			}
			got := map[string]string{}
			for _, o := range uses[0].Command.Operands {
				for _, at := range o.Context {
					got[uses[0].Context[at].Text] = o.Slot
				}
			}
			if !maps.Equal(got, c.slots) {
				t.Errorf("operands %v, want %v", got, c.slots)
			}
		})
	}
}
