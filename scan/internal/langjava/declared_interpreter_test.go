package langjava

import (
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

var interpreterNames = []string{"/bin/bash", "/bin/sh", "/usr/bin/bash", "/usr/bin/sh", "bash", "sh"}

// interpreterFacts returns independent slices for comparisons after the
// reader changes its result. A shallow copy would share the operands.
func interpreterFacts(exe, option string) analysis.CommandFacts {
	return analysis.CommandFacts{
		Operation: "original", APIShellMode: "disabled", EffectiveShellMode: "unknown", Interpreter: "previous",
		Operands: []analysis.CommandOperand{
			{Slot: "executable", Constant: exe, Context: []int{0}},
			{Slot: "argument:1", Constant: option, Context: []int{1}},
		},
	}
}

// TestJavaInterpreterIdentity checks the exact spelling saved on a
// match and both fields that must survive a subsequent miss.
func TestJavaInterpreterIdentity(t *testing.T) {
	for i, exe := range interpreterNames {
		t.Run(strings.ReplaceAll(exe, "/", "_"), func(t *testing.T) {
			facts := interpreterFacts(exe, "-c")
			for _, name := range []string{exe, exe, interpreterNames[(i+1)%len(interpreterNames)]} {
				facts.Operands[0].Constant = name
				want := interpreterFacts(name, "-c")
				want.Interpreter = name + " -c"
				want.EffectiveShellMode = "enabled"
				if !commandInterpreter(&facts) || !reflect.DeepEqual(facts, want) {
					t.Fatalf("%q got %+v, want %+v", name, facts, want)
				}
				facts.Operands[1].Constant = ""
				want.Operands[1].Constant = ""
				if commandInterpreter(&facts) || !reflect.DeepEqual(facts, want) {
					t.Fatalf("miss after %q changed the facts to %+v", name, facts)
				}
				facts.Operands[1].Constant = "-c"
			}
		})
	}
}

// TestJavaInterpreterMiss checks that an unknown first operand does
// not require a second one. A known spelling needs the exact option.
func TestJavaInterpreterMiss(t *testing.T) {
	for _, tc := range []struct{ label, exe, option string }{
		{"empty", "", "-c"}, {"case", "Sh", "-c"}, {"near", "basH", "-c"},
		{"short", "bin/sh", "-c"}, {"prefix", "/app/sh", "-c"}, {"space", "/usr/bin/sh ", "-c"},
		{"emptyOption", "sh", ""}, {"optionCase", "bash", "-C"}, {"longOption", "/bin/bash", "-cc"}, {"padded", "/bin/sh", " -c"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			got, want := interpreterFacts(tc.exe, tc.option), interpreterFacts(tc.exe, tc.option)
			if commandInterpreter(&got) || !reflect.DeepEqual(got, want) {
				t.Fatalf("miss changed %+v to %+v", want, got)
			}
		})
	}
	t.Run("single", func(t *testing.T) {
		got, want := interpreterFacts("fixed", ""), interpreterFacts("fixed", "")
		got.Operands = got.Operands[:1:1]
		want.Operands = want.Operands[:1:1]
		if commandInterpreter(&got) || !reflect.DeepEqual(got, want) {
			t.Fatal(got)
		}
	})
}

// interpreterSource reuses the existing Java vector fixture as parser
// input. No Java program runs.
func interpreterSource(items []string) string {
	return commandImports + commandHandler + `Runtime.getRuntime().exec(new String[]{` + strings.Join(items, ",") + "});}}"
}

// TestJavaInterpreterPositions keeps just one dependency and moves it
// between positions without changing the leading pair or the label.
func TestJavaInterpreterPositions(t *testing.T) {
	for _, tc := range []struct {
		label       string
		items       []string
		position    int
		interpreter string
	}{
		{"two", []string{`"/bin/sh"`, "item"}, 1, ""},
		{"three", []string{`"/bin/sh"`, `"-c"`, "item"}, 2, "/bin/sh -c"},
		{"other", []string{`"fixed"`, `"-c"`, "item"}, 2, ""},
		{"option", []string{`"/bin/sh"`, `"-C"`, "item"}, 2, ""},
		{"first", []string{`"/bin/sh"`, `"-c"`, "item", `"fixed"`}, 2, "/bin/sh -c"},
		{"last", []string{`"/bin/sh"`, `"-c"`, `"fixed"`, "item"}, 3, "/bin/sh -c"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			src := interpreterSource(tc.items)
			r := loggingReport(t, src)
			if len(r.Uses) != 1 || len(r.Gaps) != 0 {
				t.Fatal(len(r.Uses), r.Gaps)
			}
			u := r.Uses[0]
			f := u.Command
			if f == nil || len(f.Operands) != len(tc.items) || len(f.Paths) != 1 || len(u.Dependencies) != 1 || len(u.Gaps) != 0 {
				t.Fatal(f, u.Dependencies, u.Gaps)
			}
			mode := "unknown"
			slots := []string{"executable", "argument:1", "argument:2", "argument:3"}
			if tc.interpreter != "" {
				mode = "enabled"
				slots[2] = "shell_command"
			}
			if f.Interpreter != tc.interpreter || f.APIShellMode != "disabled" || f.EffectiveShellMode != mode || f.JoinedShellText {
				t.Fatal(f)
			}
			check := func(e analysis.Evidence, word string) {
				t.Helper()
				if e.Text != word || src[e.Span.StartByte:e.Span.EndByte] != word || e.SHA256 != r.Files[0].SHA256 {
					t.Fatal(e, word)
				}
			}
			for i, op := range f.Operands {
				if op.Slot != slots[i] || len(op.Context) != 1 {
					t.Fatal(i, op)
				}
				check(u.Context[op.Context[0]], tc.items[i])
				if i == tc.position {
					if !op.Dynamic || op.Constant != "" || len(op.Dependencies) != 1 || op.Dependencies[0] != 0 {
						t.Fatal(op)
					}
				} else if op.Dynamic || strconv.Quote(op.Constant) != tc.items[i] || len(op.Dependencies) != 0 {
					t.Fatal(op)
				}
			}
			slot := slots[tc.position]
			p, dep := f.Paths[0], u.Dependencies[0]
			if p.Operand != slot || p.Dependency != 0 || dep.SinkSlot != slot || len(dep.Transfers) != 1 {
				t.Fatal(p, dep)
			}
			check(dep.Transfers[0], "item")
			check(dep.Source, `@RequestParam("b") String item`)
		})
	}
}
