package langpy

import (
	"reflect"
	"slices"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func logOptionCall(t *testing.T, expr string) (*pythonFlow, *sitter.Node) {
	t.Helper()
	const imports = "import logging as lg\nfrom logging import info as say, log as emit\n"
	s, m, _, _ := pythonWitnessTestFixture(t, imports+"def f(x):\n    "+expr+"\n")
	if m.tree.RootNode().HasError() {
		t.Fatalf("could not parse %q", expr)
	}
	return pythonWitnessTestFlow(s, m, new(int)), finalNameCalls(t, m.funcs["f"], 1)[0]
}

func TestPythonLogOptionFields(t *testing.T) {
	for _, tc := range []struct {
		name string
		omit bool
	}{
		{"exc_info", true},
		{"stack_info", true},
		{"stacklevel", true},
		{"EXC_INFO", false},
		{"Stack_info", false},
		{"stackLevel", false},
		{"stacklevel2", false},
		{"file", false},
		{"flush", false},
		{"level", false},
		{"extra", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, call := logOptionCall(t, "obj.info(first=1,"+tc.name+"=2,last=3)")
			_, _, _, kw, _ := f.callArgumentsKW(call)
			if len(kw) != 3 {
				t.Fatalf("got %d keywords", len(kw))
			}
			var values []pythonValue
			for _, n := range kw {
				values = append(values, pythonValue{binding: pyText(f.module, n), evidence: []analysis.Evidence{f.module.evidence("log_argument", n)}})
			}
			orig := slices.Clone(values)
			got := pyLogFields(f.module, kw, values)
			want := slices.Clone(orig)
			if tc.omit {
				want[1] = pythonValue{}
			}
			if !reflect.DeepEqual(got, want) || !reflect.DeepEqual(values, orig) || &got[0] == &values[0] {
				t.Fatalf("got fields %+v, want %+v in a separate slice", got, want)
			}
		})
	}
	if got := pyLogFields(nil, nil, nil); got == nil || len(got) != 0 {
		t.Fatalf("empty field list %#v", got)
	}
}

// The bare identifier branch includes an imported logging function.
// A call through its module alias takes the other branch.
func TestPythonLogOptionContent(t *testing.T) {
	for _, tc := range []struct {
		label, expr string
		level, want bool
	}{
		{"stack", "lg.info('ok',stack_info=x)", false, true},
		{"depth", "lg.info('ok',stacklevel=x)", false, true},
		{"case", "lg.info('ok',stackLevel=x)", false, false},
		{"alias", "say('ok',stack_info=x)", false, false},
		{"bareFile", "say('ok',file=x)", false, true},
		{"moduleFile", "lg.info('ok',file=x)", false, false},
		{"moduleFlush", "lg.info('ok',flush=x)", false, false},
		{"print", "print('ok',file=x,flush=x)", false, true},
		{"printOption", "print('ok',stacklevel=x)", false, false},
		{"shadow", "print=x\n    print('ok',file=x)", false, false},
		{"level", "lg.log(level=x,msg='ok',stack_info=x)", true, true},
		{"bareLevel", "emit(level=x,msg='ok')", true, true},
		{"otherLevel", "lg.info(level=x,msg='ok')", false, false},
		{"positional", "lg.log(x,'ok',stacklevel=x)", true, true},
		{"second", "lg.log(1,x,stacklevel=x)", true, false},
		{"beside", "lg.info('ok',stack_info=x,extra=x)", false, false},
		{"receiver", "other.info('ok',stack_info=x)", false, false},
		// The syntax reader keeps both keywords. Only the first decides
		// traceback. The second still exercises the content filter.
		{"firstFalse", "lg.info('ok',exc_info=False,exc_info=x)", false, true},
		{"firstUnknown", "lg.info('ok',exc_info=x,exc_info=False)", false, false},
	} {
		t.Run(tc.label, func(t *testing.T) {
			f, call := logOptionCall(t, tc.expr)
			if got := (pyLine{f: f}).visiblyHarmless(call, tc.level); got != tc.want {
				t.Errorf("%s harmless=%v, want %v", tc.expr, got, tc.want)
			}
		})
	}
}

func TestPythonLogOptionTraceback(t *testing.T) {
	for _, tc := range []struct {
		label, expr string
		want        bool
	}{
		{"case", "lg.info(EXC_INFO=True)", false},
		{"stack", "lg.info(stack_info=True,stacklevel=1)", false},
		{"zero", "lg.info(exc_info=0)", true},
		{"parens", "lg.info(exc_info=(False))", true},
		{"none", "lg.info(exc_info=None,exc_info=True)", false},
		{"first", "lg.info(exc_info=True,exc_info=None)", true},
		{"exception", "lg.exception(exc_info=None)", true},
	} {
		t.Run(tc.label, func(t *testing.T) {
			f, call := logOptionCall(t, tc.expr)
			if got := (pyLine{f: f}).writesTraceback(call); got != tc.want {
				t.Errorf("%s traceback=%v, want %v", tc.expr, got, tc.want)
			}
		})
	}
}

// Check the original argument evidence separately from both uses of
// the filtered fields, including a field carried into a later call.
func TestPythonLogOptionBindings(t *testing.T) {
	for _, tc := range []struct {
		name    string
		written bool
	}{
		{"exc_info", false},
		{"stack_info", false},
		{"stacklevel", false},
		{"stackLevel", true},
		{"extra", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, call := logOptionCall(t, "obj.info('event',"+tc.name+"=x)")
			recordLogCalls(f)
			f.env["obj"] = pythonValue{binding: pyPackageLogger}
			arg := pyKeywordIn(f.module, call, tc.name)
			source := f.module.evidence("environment_read", arg)
			paths := parse.ConfigurationRead(source, nil)
			f.env["x"] = pythonValue{configuration: paths}
			f.configuredLogs = &parse.ConfiguredLogging{}
			f.configuredLogs.Role(paths, analysis.ConfiguredDestination, source, []analysis.Evidence{source}, nil)
			f.call(call)
			ops := f.report.LoggingOperations[f.invocation.ID]
			if len(ops) != 1 || ops[0].Direct || len(ops[0].Arguments) != 2 || ops[0].Arguments[1].At.Span != source.Span || ops[0].Call.Span != parse.Span(f.module.file, call) {
				t.Fatalf("original call and arguments %+v", ops)
			}
			uses := f.configuredLogs.Uses()
			if !tc.written && len(uses) != 0 || tc.written && (len(uses) != 1 || uses[0].Sink.Span != ops[0].Call.Span || !hasSlot(uses[0], analysis.ConfiguredContent)) {
				t.Errorf("configured uses %+v, written=%v", uses, tc.written)
			}
			field := tc.name + "=request.form['email']"
			for _, expr := range []string{
				"slog.info('event'," + field + ")",
				"slog.bind(" + field + ").info('event')",
			} {
				logs, _ := logCalls(t, expr, nil)
				if !tc.written && len(logs) != 0 || tc.written && len(logs) != 1 {
					t.Errorf("%s logged %d values, written=%v", expr, len(logs), tc.written)
				}
			}
		})
	}
}
