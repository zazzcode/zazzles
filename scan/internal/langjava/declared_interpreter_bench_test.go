package langjava

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/lang"
	"github.com/zazzcode/zazzles/scan/internal/parse"
	"github.com/zazzcode/zazzles/scan/internal/walk"
)

// BenchmarkJavaInterpreterDecision checks the helper with a short
// name, full name, failed first comparison and failed option.
func BenchmarkJavaInterpreterDecision(b *testing.B) {
	for _, tc := range []struct{ label, key, flag, want string }{
		{"short", "sh", "-c", "sh -c"},
		{"path", "/usr/bin/bash", "-c", "/usr/bin/bash -c"},
		{"miss", "/usr/bin/basH", "-c", "previous"},
		{"option", "/bin/sh", "-C", "previous"},
	} {
		b.Run(tc.label, func(b *testing.B) {
			facts := interpreterFacts(strings.Clone(tc.key), strings.Clone(tc.flag))
			var found bool
			b.ReportAllocs()
			for b.Loop() {
				found = commandInterpreter(&facts)
			}
			if found != (tc.want != "previous") || facts.Interpreter != tc.want {
				b.Fatal(found, facts)
			}
		})
	}
}

var interpreterExamples = []struct {
	label string
	items []string
	want  string
	slot  string
}{
	{"two", []string{`"/bin/sh"`, "item"}, "", "argument:1"},
	{"match", []string{`"/bin/sh"`, `"-c"`, "item"}, "/bin/sh -c", "shell_command"},
	{"miss", []string{`"/bin/sH"`, `"-c"`, "item"}, "", "argument:2"},
	{"option", []string{`"/bin/sh"`, `"-C"`, "item"}, "", "argument:2"},
}

// BenchmarkJavaInterpreterOperands runs the caller on an existing tree.
// Two operands stop before the helper, even with a matching first name.
func BenchmarkJavaInterpreterOperands(b *testing.B) {
	for _, tc := range interpreterExamples {
		b.Run(tc.label, func(b *testing.B) {
			m := elementMethod(elementClass(b, interpreterSource(tc.items)))
			_, items := commandArray(m.body.NamedChild(0).NamedChild(0))
			dep := analysis.Dependency{Source: analysis.Evidence{Kind: "input_source"}}
			f := invocation{handler: m, values: map[string]argument{"item": {key: "b", dep: dep}}}
			var use analysis.CandidateUse
			b.ReportAllocs()
			for b.Loop() {
				use = analysis.CandidateUse{Command: &analysis.CommandFacts{EffectiveShellMode: "unknown"}}
				if !f.commandOperands(items, &use) {
					b.Fatal(use)
				}
			}
			if len(items) != len(tc.items) || len(use.Dependencies) != 1 || use.Dependencies[0].SinkSlot != tc.slot || use.Command.Interpreter != tc.want {
				b.Fatal(use)
			}
		})
	}
}

// BenchmarkJavaInterpreterCollection includes parsing and registration.
// Both builds must report the same label and position for the input.
func BenchmarkJavaInterpreterCollection(b *testing.B) {
	for _, tc := range interpreterExamples {
		b.Run(tc.label, func(b *testing.B) {
			root := b.TempDir()
			if err := os.WriteFile(filepath.Join(root, "C.java"), []byte(interpreterSource(tc.items)), 0600); err != nil {
				b.Fatal(err)
			}
			inv := func() parse.Inventory {
				return parse.Inventory{Root: root, Inputs: analysis.NewInputRecorder(root), Files: []walk.File{{Path: "C.java", Language: lang.Java}}}
			}
			var r *analysis.AnalysisReport
			var err error
			b.ReportAllocs()
			for b.Loop() {
				r, _, err = RunWithRegistrations(inv(), "C.java")
				if err != nil {
					b.Fatal(err)
				}
			}
			if len(r.Entries) != 1 || len(r.Gaps) != 0 || len(r.Uses) != 1 || len(r.Uses[0].Dependencies) != 1 || r.Uses[0].Dependencies[0].SinkSlot != tc.slot || r.Uses[0].Command.Interpreter != tc.want {
				b.Fatal(r)
			}
		})
	}
}
