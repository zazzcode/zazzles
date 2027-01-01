package langpy

import (
	"os"
	"path/filepath"
	"testing"
)

func BenchmarkPythonLogOptions(b *testing.B) {
	const source = "import logging as lg\ndef f(x):\n" +
		"    lg.info('event',exc_info=False,stacklevel=x,stack_info=x)\n" +
		"    lg.info('event',other=x)\n" +
		"    lg.info('event',exc_info=x)\n"
	root := b.TempDir()
	if err := os.WriteFile(filepath.Join(root, "app.py"), []byte(source), 0600); err != nil {
		b.Fatal(err)
	}
	s, err := newPythonSet(root)
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(s.close)
	m := s.modules["app.py"]
	line := pyLine{f: pythonWitnessTestFlow(s, m, new(int))}
	calls := finalNameCalls(b, m.funcs["f"], 3)
	for _, tc := range []struct {
		name         string
		index, trace int
		omit         bool
	}{
		{"options", 0, 2, true},
		{"other", 1, 1, false},
	} {
		call := calls[tc.index]
		_, _, _, nodes, values := line.f.callArgumentsKW(call)
		if len(nodes) == 0 {
			b.Fatal("missing keyword arguments")
		}
		for j := range values {
			values[j].binding = "field"
		}
		b.Run("fields/"+tc.name, func(b *testing.B) {
			fields := pyLogFields(m, nodes, values)
			if len(fields) != len(values) || (fields[0].binding == "") != tc.omit {
				b.Fatal("unexpected field selection")
			}
			b.ReportAllocs()
			for b.Loop() {
				pyLogFields(m, nodes, values)
			}
		})
		b.Run("content/"+tc.name, func(b *testing.B) {
			if line.visiblyHarmless(call, false) != tc.omit {
				b.Fatal("unexpected content selection")
			}
			b.ReportAllocs()
			for b.Loop() {
				line.visiblyHarmless(call, false)
			}
		})
		b.Run("traceback/"+tc.name, func(b *testing.B) {
			trace := calls[tc.trace]
			if line.writesTraceback(trace) != tc.omit {
				b.Fatal("unexpected traceback selection")
			}
			b.ReportAllocs()
			for b.Loop() {
				line.writesTraceback(trace)
			}
		})
	}
}
