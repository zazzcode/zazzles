package langpy

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// Only the eight original bare names belong to both lists.
func TestPythonCallbackBuiltins(t *testing.T) {
	want := map[string]bool{}
	for _, name := range strings.Fields(`
 abs all any ascii bin bool bytearray bytes callable chr dict dir divmod
 enumerate filter float format frozenset getattr hasattr hash hex id int
 isinstance issubclass iter len list map max min next oct open ord pow print
 range repr reversed round set setattr slice sorted str sum super tuple
 type vars zip`) {
		want[name] = true
	}
	if len(want) != 53 || !maps.Equal(want, pyBuiltinNames) {
		t.Errorf("got %v, want %v", pyBuiltinNames, want)
	}
}

func TestPythonCallbackThread(t *testing.T) {
	for _, tc := range []struct {
		label, name, args string
		starts            bool
	}{
		{"thread", "Thread", "target=worker,args=(x,)", true},
		{"timer", "Timer", "1,worker,args=(x,)", false},
		{"timer same arguments", "Timer", "target=worker,args=(x,)", false},
	} {
		t.Run(tc.label, func(t *testing.T) {
			name := "threading." + tc.name
			s, m, _, _ := pythonWitnessTestFixture(t, "import threading\ndef worker(y): return y\ndef f(x):\n    "+name+"("+tc.args+")\n    task.start()\n")
			calls := finalNameCalls(t, m.funcs["f"], 2)
			n := calls[0]
			f := pythonWitnessTestFlow(s, m, new(int))
			q := f.qualified(pyText(m, calledFunction(n)))
			if q != name || !s.languageCallback(m, n) {
				t.Fatalf("callback %q, want %q", q, name)
			}
			input := m.evidence("input_source", n)
			f.env["x"] = pythonValue{deps: []pythonDep{{dep: analysis.Dependency{Source: input}, protection: "raw"}}}
			f.route.dispatch = &pythonBoundCallable{module: m, fn: m.funcs["worker"]}
			f.followed = &wsgiFollowed{}
			v := f.call(n)
			if (v.thread != nil) != tc.starts || f.followed.run {
				t.Fatalf("thread %v, ran on creation %t", v.thread, f.followed.run)
			}
			if thread := v.thread; thread != nil {
				target := m.evidence("thread_target", pyKeywordIn(m, n, "target"))
				c := thread.callable
				if c == nil || c.module != m || c.fn != m.funcs["worker"] || !slices.Equal(c.evidence, []analysis.Evidence{target}) {
					t.Fatalf("unexpected worker binding %+v", c)
				}
				if len(thread.args) != 1 || len(thread.args[0].deps) != 1 {
					t.Fatalf("worker arguments %+v", thread.args)
				}
				dep := thread.args[0].deps[0].dep
				arg := m.evidence("thread_argument", pyKeywordIn(m, n, "args").NamedChild(0))
				if dep.Source != input || !slices.Contains(dep.Transfers, arg) {
					t.Errorf("worker input %+v", dep)
				}
			}
			f.env["task"] = v
			f.call(calls[1])
			if f.followed.run != tc.starts {
				t.Errorf("worker ran %t, want %t", f.followed.run, tc.starts)
			}
		})
	}
}

func TestPythonCallbackHarmless(t *testing.T) {
	for _, tc := range []struct {
		label, prefix, expr string
		want                bool
	}{
		{"builtin", "", "isinstance(x,str)", true},
		{"other callback", "", "callable(x)", false},
		{"shadow", "def isinstance(x,y): return x\n", "isinstance(x,str)", false},
	} {
		t.Run(tc.label, func(t *testing.T) {
			s, m, _, _ := pythonWitnessTestFixture(t, tc.prefix+"def f(x):\n    "+tc.expr+"\n")
			n := finalNameCalls(t, m.funcs["f"], 1)[0]
			line := pyLine{f: pythonWitnessTestFlow(s, m, new(int))}
			if line.harmless(n, 0) != tc.want {
				t.Errorf("harmless %s, want %t", tc.expr, tc.want)
			}
		})
	}
}

func TestPythonCallbackMutation(t *testing.T) {
	for _, method := range []string{"sort", "copy"} {
		t.Run(method, func(t *testing.T) {
			s, m, _, _ := pythonWitnessTestFixture(t, "items=[2,1]\ndef f(x):\n    items."+method+"()\n")
			s.indexStaticMutations()
			if s.staticInvalid[m.file+":items"] != (method == "sort") {
				t.Errorf("invalidated names %v", s.staticInvalid)
			}
		})
	}
}

func TestPythonCallbackWSGI(t *testing.T) {
	for _, tc := range []struct {
		label, prefix, name, resolved string
		pass, raw                     bool
	}{
		{"filter", "", "filter", "", true, false},
		{"sorted", "", "sorted", "", true, true},
		{"iter", "", "iter", "", true, true},
		{"unrelated import", "from other import apply as filter\n", "filter", "other.apply", true, false},
		{"unknown", "", "unknown", "", false, false},
	} {
		t.Run(tc.label, func(t *testing.T) {
			for _, arg := range []string{"env['PATH_INFO']", "env"} {
				args := arg
				if tc.name == "filter" {
					args = "None," + arg
				}
				s, m, _, _ := pythonWitnessTestFixture(t, tc.prefix+"def f(env):\n    "+tc.name+"("+args+")\n")
				fn := m.funcs["f"]
				call := finalNameCalls(t, fn, 1)[0]
				if q := s.qualified(m, tc.name); q != tc.resolved || s.languageCallback(m, call) != (tc.pass && q == "") {
					t.Fatalf("%s resolved to %q, callback %t", tc.name, q, s.languageCallback(m, call))
				}
				for _, shadow := range []bool{false, true} {
					c := &wsgiCallback{
						set: s, module: m, fn: fn, followed: map[string]bool{}, named: map[string]bool{},
						wrapped: map[string]bool{}, results: map[string]wsgiResult{},
						variables: map[string]*wsgiTable{}, ids: map[string]string{},
					}
					f := &wsgiFrame{module: m, env: map[string]wsgiMark{"env": {environ: true}}}
					if shadow {
						f.env[tc.name] = wsgiMark{}
					}
					nodes := pyArgs(call)
					input := c.eval(f, nodes[len(nodes)-1])
					path := arg != "env"
					if input.path != path || input.raw != path || input.environ == path {
						t.Fatalf("wrong argument %s, got %+v", arg, input)
					}
					got := c.eval(f, call)
					pass := tc.pass && !shadow
					if got.path != (pass && path) || got.raw != (pass && path && tc.raw) || got.environ != (pass && !path) {
						t.Errorf("%s shadow %t, path %t raw %t environ %t", arg, shadow, got.path, got.raw, got.environ)
					}
				}
			}
		})
	}
}
