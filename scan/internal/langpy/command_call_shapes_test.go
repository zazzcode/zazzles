package langpy

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// commandCallShapeNames are the process calls whose reading this test pins. The list is
// written out here on purpose: the test must not take its names from the code under test.
var commandCallShapeNames = strings.Fields(`
	os.system os.popen
	subprocess.run subprocess.Popen subprocess.call subprocess.check_call subprocess.check_output
	subprocess.getoutput subprocess.getstatusoutput
	asyncio.create_subprocess_shell asyncio.create_subprocess_exec pty.spawn
	os.execl os.execle os.execlp os.execlpe os.execv os.execve os.execvp os.execvpe
	os.spawnl os.spawnle os.spawnlp os.spawnlpe os.spawnv os.spawnve os.spawnvp os.spawnvpe`)

// commandCallShapeForms are the argument forms. Q stands for the call, and A to E for five
// different request values, so that the record shows which argument went to which slot.
var commandCallShapeForms = []struct{ name, call string }{
	{"none", "Q()"},
	{"one", "Q(A)"},
	{"two", "Q(A, B)"},
	{"three", "Q(A, B, C)"},
	{"four", "Q(A, B, C, D)"},
	{"five", "Q(A, B, C, D, E)"},
	{"constant", "Q('ls')"},
	{"text", "Q('ls ' + A)"},
	{"list", "Q([A, B, C])"},
	{"tuple", "Q((A, B, C))"},
	{"first-list", "Q(A, [B, C, D])"},
	{"first-tuple", "Q(A, (B, C, D))"},
	{"first-list-last", "Q(A, [B, C, D], E)"},
	{"first-empty-list", "Q(A, [])"},
	{"first-list-of-one", "Q(A, [B])"},
	{"mode-list", "Q(A, B, [C, D])"},
	{"mode-tuple", "Q(A, B, (C, D))"},
	{"mode-list-last", "Q(A, B, [C, D], E)"},
	{"keyword-command", "Q(command=A)"},
	{"keyword-cmd", "Q(cmd=A)"},
	{"keyword-args", "Q(args=A)"},
	{"keyword-program", "Q(program=A)"},
	{"keyword-argv", "Q(argv=A)"},
	{"keyword-path", "Q(path=A)"},
	{"keyword-file", "Q(file=A)"},
	{"shell-true", "Q(A, shell=True)"},
	{"shell-true-list", "Q([A, B], shell=True)"},
	{"shell-false", "Q([A, B], shell=False)"},
	{"shell-dynamic", "Q(A, shell=B)"},
	{"executable-keyword", "Q([A, B], executable=C)"},
	{"options-executable", "Q([A, B], 0, C)"},
	{"options-shell", "Q(A, 0, None, None, None, None, None, True)"},
	{"options-shell-dynamic", "Q(A, 0, C, None, None, None, None, B)"},
	{"options-beyond", "Q(A, 0, None, None, None, None, None, True, D)"},
	{"options-keyword-wins", "Q([A, B], 0, C, None, None, None, None, True, executable=D, shell=False)"},
	{"cwd-env", "Q([A, B], cwd=C, env=D)"},
	{"interpreter-list", "Q(['sh', '-c', A])"},
	{"interpreter-each", "Q('sh', 'sh', '-c', A)"},
	{"interpreter-mode", "Q(B, 'sh', 'sh', '-c', A)"},
	{"interpreter-first-list", "Q('sh', ['sh', '-c', A])"},
	{"windows-list", "Q(['cmd', '/c', A])"},
	{"spread", "Q(A, *request.args.getlist('r'))"},
	{"spread-in-list", "Q([A, *request.args.getlist('r')])"},
	{"imported-name", "zz(A, B, C, D, E)"},
	{"module-alias", "yy(A, B, C, D, E)"},
}

const commandCallShapesGolden = "testdata/command-call-shapes.golden.txt"

// TestPythonCommandCallShapes pins how the reader reads each process call in each argument
// form: the operation, the contract, the shell mode, the argv shape, which argument goes to
// which slot, and the gaps. It also pins whether a helper that makes the call is summarized,
// and that the call is found in a function that nothing calls. It was written and green
// before the names of these calls moved into a table, and must pass unchanged after.
func TestPythonCommandCallShapes(t *testing.T) {
	var out []string
	for _, q := range commandCallShapeNames {
		module, function, _ := strings.Cut(q, ".")
		var src strings.Builder
		fmt.Fprintf(&src, "import %s\nfrom %s import %s as zz\nfrom flask import Flask, request\nyy = %s\napp = Flask(__name__)\n", module, module, function, q)
		for _, form := range commandCallShapeForms {
			call := strings.ReplaceAll(form.call, "Q", q)
			for _, v := range "ABCDE" {
				call = strings.ReplaceAll(call, string(v), "request.args.get('"+strings.ToLower(string(v))+"')")
			}
			fmt.Fprintf(&src, "@app.route('/%s')\ndef %s():\n    %s\n    return ''\n", form.name, strings.ReplaceAll(form.name, "-", "_"), call)
		}
		r, err := Analyze(pythonFixture(t, map[string]string{"app.py": src.String()}), "")
		if err != nil {
			t.Fatal(err)
		}
		routes := commandRoutes(r)
		for _, form := range commandCallShapeForms {
			uses := routes["/"+form.name]
			if len(uses) == 0 {
				out = append(out, fmt.Sprintf("%s\t%s\tno record", q, form.name))
			}
			for _, u := range uses {
				out = append(out, fmt.Sprintf("%s\t%s\t%s", q, form.name, commandCallShape(u)))
			}
		}

		// A helper that makes the call: is its body summarized, and does it have an effect?
		s, m, _, _ := pythonWitnessTestFixture(t, "import "+module+"\ndef f(x):\n y="+q+"(x)\n return y\n")
		p := s.witnessPlan(m, m.funcs["f"])
		out = append(out, fmt.Sprintf("%s\thelper\treason=%q effectful=%v", q, p.reason, p.effectful))

		// A function that nothing calls: the call is found by its last name.
		root := pythonReport(t, map[string]string{"main.py": "import " + module + "\ndef job(a, b, c, d):\n    " + q + "(a, b, c, d)\n"})
		out = append(out, fmt.Sprintf("%s\tfunction\t%d command records", q, len(commandUses(root))))
	}
	got := strings.Join(out, "\n") + "\n"
	if *update {
		if err := os.WriteFile(filepath.FromSlash(commandCallShapesGolden), []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	raw, err := os.ReadFile(filepath.FromSlash(commandCallShapesGolden))
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	if len(want) != len(out) {
		t.Errorf("%d lines, want %d", len(out), len(want))
	}
	for i := 0; i < len(out) && i < len(want); i++ {
		if out[i] != want[i] {
			t.Errorf("line %d\n got: %s\nwant: %s", i+1, out[i], want[i])
		}
	}
}

// commandCallShape gives one record as one line. An operand is written with the text of the
// argument that it was read from, with A to E for the five request values.
func commandCallShape(u analysis.CandidateUse) string {
	short := func(text string) string {
		for _, v := range "abcde" {
			text = strings.ReplaceAll(text, "request.args.get('"+string(v)+"')", strings.ToUpper(string(v)))
		}
		return text
	}
	f := u.Command
	line := fmt.Sprintf("operation=%s contract=%s model=%v api=%s effective=%s argv=%s interpreter=%q joined=%v", f.Operation, f.ContractID, u.APIModel != nil && u.APIModel.ID == f.ContractID, f.APIShellMode, f.EffectiveShellMode, f.ArgvShape, f.Interpreter, f.JoinedShellText)
	var operands []string
	for _, o := range f.Operands {
		var texts []string
		for _, i := range o.Context {
			texts = append(texts, short(u.Context[i].Text))
		}
		operands = append(operands, fmt.Sprintf("%s<-%s constant=%q dynamic=%v dependencies=%d", o.Slot, strings.Join(texts, "+"), o.Constant, o.Dynamic, len(o.Dependencies)))
	}
	var paths []string
	for _, p := range f.Paths {
		paths = append(paths, p.Operand+":"+p.Protection)
	}
	gaps := func(list []analysis.Gap, detail bool) string {
		var kinds []string
		for _, g := range list {
			if detail {
				kinds = append(kinds, g.Kind+"("+short(g.Detail)+")")
			} else {
				kinds = append(kinds, g.Kind)
			}
		}
		sort.Strings(kinds)
		return strings.Join(slices.Compact(kinds), ",")
	}
	blockers, coverage := "", ""
	if u.Completeness != nil {
		blockers, coverage = gaps(u.Completeness.Blockers, false), gaps(u.Completeness.Coverage, false)
	}
	return fmt.Sprintf("%s | operands: %s | paths: %s | gaps: %s | blockers: %s | coverage: %s", line, strings.Join(operands, "; "), strings.Join(paths, "; "), gaps(u.Gaps, true), blockers, coverage)
}
