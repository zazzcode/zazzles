package langpy

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func enclosingProgram(count, routes int, many bool) string {
	var src strings.Builder
	src.WriteString("from flask import Flask\napp = Flask(__name__)\ndef create():\n")
	expr := "v"
	if many {
		var names []string
		for i := 0; i < count; i++ {
			fmt.Fprintf(&src, "    a%d = f%d()\n", i, i)
			names = append(names, fmt.Sprintf("a%d", i))
		}
		expr = "[" + strings.Join(names, ", ") + "]"
	} else {
		src.WriteString(strings.Repeat("    v = 1\n", count))
	}
	for i := 0; i < routes; i++ {
		fmt.Fprintf(&src, "    @app.get('/r%d')\n    def r%d():\n        return str(%s)\n", i, i, expr)
	}
	return src.String()
}

func TestPythonEnclosingCost(t *testing.T) {
	for _, many := range []bool{false, true} {
		r := pythonReport(t, map[string]string{"app.py": enclosingProgram(80, 4, many)})
		if len(r.Entries) != 4 || len(r.Uses) != 0 {
			t.Fatalf("%d entries, %d records", len(r.Entries), len(r.Uses))
		}
		for _, e := range r.Entries {
			at, count := 0, 0
			for _, gap := range e.Gaps {
				if gap.Kind != "python_value_unresolved" {
					continue
				}
				if gap.At.StartByte <= at {
					t.Errorf("repeated or unordered location on %s", e.Name)
				}
				at = gap.At.StartByte
				count++
			}
			want := 1
			if many {
				want = 80
			}
			if count != want {
				t.Errorf("%s has %d gaps, want %d", e.Name, count, want)
			}
		}
	}
	set := orderedPythonSet(t, map[string]string{"app.py": enclosingProgram(300, 2, false)}, false)
	m := set.modules["app.py"]
	first, _ := m.boundIn(m.funcs["create"], "v")
	next, _ := m.boundIn(m.funcs["create"], "v")
	if len(first) != 300 || len(next) != len(first) || &first[0] != &next[0] {
		t.Fatal("repeated lookup rebuilt the assignment list")
	}
}

func TestPythonEnclosingCostReads(t *testing.T) {
	set := orderedPythonSet(t, map[string]string{"app.py": "def f():\n    return v\ndef local():\n    v: str\ndef other():\n    global v\n    return v\n"}, false)
	m := set.modules["app.py"]
	for range 2 {
		for _, tc := range []struct {
			fn     string
			count  int
			global bool
		}{
			{"local", 1, false}, {"f", 0, false}, {"other", 0, true},
		} {
			bound, global := m.boundIn(m.funcs[tc.fn], "v")
			if len(bound) != tc.count || global != tc.global {
				t.Fatalf("%s got %d bindings, global=%t", tc.fn, len(bound), global)
			}
		}
	}
	work := 0
	f := pythonWitnessTestFlow(set, m, &work)
	f.env["v"] = pythonValue{taken: true, unknown: true}
	f.entryGaps = &[]analysis.Gap{}
	f.report.Entries = []analysis.EntryPoint{{ID: f.invocation.EntryID}}
	read := m.funcs["f"].ChildByFieldName("body").NamedChild(0).NamedChild(0)
	f.quiet(read)
	if len(*f.entryGaps) != 0 {
		t.Fatal("quiet reading leaked a gap")
	}
	f.eval(read)
	f.eval(read)
	f.closeEntry()
	if gaps := f.report.Entries[0].Gaps; len(gaps) != 1 || gaps[0].At.StartByte != int(read.StartByte()) {
		t.Fatalf("duplicate or missing read: %v", gaps)
	}
}

func BenchmarkPythonEnclosingCost(b *testing.B) {
	for _, tc := range []struct {
		name          string
		count, routes int
		many          bool
	}{
		{"Assignments", 3000, 300, false},
		{"Names", 1000, 100, true},
	} {
		b.Run(tc.name, func(b *testing.B) {
			root := b.TempDir()
			source := enclosingProgram(tc.count, tc.routes, tc.many)
			if err := os.WriteFile(filepath.Join(root, "app.py"), []byte(source), 0600); err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			for b.Loop() {
				r, err := Analyze(root, "")
				if err != nil {
					b.Fatal(err)
				}
				if len(r.Entries) != tc.routes || len(r.Uses) != 0 {
					b.Fatalf("%d entries, %d records", len(r.Entries), len(r.Uses))
				}
			}
		})
	}
}
