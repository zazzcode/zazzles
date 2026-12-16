package langpy

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

const elifHead = "import os\nfrom flask import Flask, request\napp = Flask(__name__)\n@app.get('/')\ndef entry():\n    q = request.args.get('q')\n    k = request.args.get('k')\n"

// elifCommands returns the source text of every command that a record of the
// entry names.
func elifCommands(t *testing.T, body string) []string {
	t.Helper()
	source := elifHead + body
	r, err := Analyze(pythonFixture(t, map[string]string{"main.py": source}), "")
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, u := range r.Uses {
		if u.Kind == "command_execution_candidate" {
			out = append(out, strings.TrimSpace(strings.Split(source, "\n")[u.Sink.Span.StartLine-1]))
		}
	}
	slices.Sort(out)
	return out
}

func TestPythonEveryBranchOfAnElifChainIsFollowed(t *testing.T) {
	for _, tt := range []struct {
		name, body string
		want       []string
	}{
		{"a command in each branch",
			"    if k == 'a':\n        os.system('a' + q)\n    elif k == 'b':\n        os.system('b' + q)\n    elif k == 'c':\n        os.system('c' + q)\n    else:\n        os.system('d' + q)\n",
			[]string{"os.system('a' + q)", "os.system('b' + q)", "os.system('c' + q)", "os.system('d' + q)"}},
		{"else after one elif",
			"    if k == 'a':\n        pass\n    elif k == 'b':\n        pass\n    else:\n        os.system('d' + q)\n",
			[]string{"os.system('d' + q)"}},
		{"no else",
			"    if k == 'a':\n        pass\n    elif k == 'b':\n        pass\n    elif k == 'c':\n        os.system('c' + q)\n",
			[]string{"os.system('c' + q)"}},
		{"value set in a late branch",
			"    if k == 'a':\n        c = 'x'\n    elif k == 'b':\n        c = 'y'\n    elif k == 'c':\n        c = q\n    else:\n        c = 'z'\n    os.system(c)\n",
			[]string{"os.system(c)"}},
		{"value set in else",
			"    if k == 'a':\n        c = 'x'\n    elif k == 'b':\n        c = 'y'\n    else:\n        c = q\n    os.system(c)\n",
			[]string{"os.system(c)"}},
		{"a later condition runs the command",
			"    if k == 'a':\n        pass\n    elif k == 'b':\n        pass\n    elif os.system('t' + q):\n        pass\n",
			[]string{"elif os.system('t' + q):"}},
		{"a comment between the clauses",
			"    if k == 'a':\n        pass\n    # one\n    elif k == 'b':\n        pass\n    # two\n    else:\n        # three\n        os.system('d' + q)\n",
			[]string{"os.system('d' + q)"}},
		{"a chain inside a late branch",
			"    if k == 'a':\n        pass\n    elif k == 'b':\n        pass\n    else:\n        if q == 'a':\n            pass\n        elif q == 'b':\n            pass\n        else:\n            os.system('d' + q)\n",
			[]string{"os.system('d' + q)"}},
		{"every branch returns, so the rest does not run",
			"    if k == 'a':\n        return 'a'\n    elif k == 'b':\n        return 'b'\n    else:\n        return 'c'\n    os.system(q)\n",
			nil},
		{"one late branch falls through",
			"    if k == 'a':\n        return 'a'\n    elif k == 'b':\n        pass\n    else:\n        return 'c'\n    os.system(q)\n",
			[]string{"os.system(q)"}},
		{"no else falls through",
			"    if k == 'a':\n        return 'a'\n    elif k == 'b':\n        return 'b'\n    os.system(q)\n",
			[]string{"os.system(q)"}},
		{"a constant condition ends the chain",
			"    if k == 'a':\n        pass\n    elif 1 == 1:\n        os.system('b' + q)\n    else:\n        os.system('c' + q)\n",
			[]string{"os.system('b' + q)"}},
		{"a false constant condition is skipped",
			"    if 1 == 2:\n        os.system('a' + q)\n    elif 1 == 3:\n        os.system('b' + q)\n    elif k == 'c':\n        os.system('c' + q)\n    else:\n        os.system('d' + q)\n",
			[]string{"os.system('c' + q)", "os.system('d' + q)"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := elifCommands(t, tt.body); !slices.Equal(got, tt.want) {
				t.Errorf("commands = %q, want %q", got, tt.want)
			}
		})
	}
}

// A branch keeps the conditions that lead to it: all earlier ones failed.
func TestPythonElifBranchKeepsItsConditions(t *testing.T) {
	source := elifHead + "    if k == 'a':\n        pass\n    elif k == 'b':\n        pass\n    elif k == 'c':\n        os.system('c' + q)\n"
	r, err := Analyze(pythonFixture(t, map[string]string{"main.py": source}), "")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, u := range r.Uses {
		if u.Kind != "command_execution_candidate" {
			continue
		}
		for _, e := range u.Context {
			switch e.Kind {
			case "branch_false_precondition", "command_branch_precondition":
				got = append(got, fmt.Sprintf("%s:%d", e.Kind, e.Span.StartLine))
			}
		}
	}
	want := []string{"branch_false_precondition:8", "branch_false_precondition:10", "command_branch_precondition:12"}
	if got = slices.Compact(got); !slices.Equal(got, want) {
		t.Errorf("conditions = %q, want %q", got, want)
	}
}

// A long chain with a helper call in each branch stays fast: the open branches
// join once, and equal gaps of a guard are kept once.
func TestPythonLongElifChainIsFast(t *testing.T) {
	var b strings.Builder
	b.WriteString("    if k == '0':\n        check(q)\n")
	for i := 1; i < 300; i++ {
		fmt.Fprintf(&b, "    elif k == '%d':\n        check(q)\n", i)
	}
	b.WriteString("    os.system(q)\n")
	start := time.Now()
	if got := elifCommands(t, b.String()); len(got) != 1 {
		t.Errorf("commands = %q", got)
	}
	if d := time.Since(start); d > 20*time.Second {
		t.Errorf("a chain of 300 branches took %s", d)
	}
}
