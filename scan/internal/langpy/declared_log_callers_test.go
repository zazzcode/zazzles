package langpy

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func TestPythonLogChain(t *testing.T) {
	for _, tc := range []struct {
		label, expr  string
		depth        int
		shadow, want bool
	}{
		{"factory", "kit.make_logger()", 4, false, true},
		{"factoryAtLimit", "kit.make_logger()", 5, false, false},
		{"lastReceiver", "logger.bind()", 3, false, true},
		{"pastReceiver", "logger.bind()", 4, false, false},
		{"shadow", "logger.bind()", 0, true, false},
		{"unrelated", "thing.bind()", 0, false, false},
		{"maker", "alias.bind()", 0, false, true},
		{"attribute", "kit.logger.bind()", 0, false, true},
		{"bare", "bind()", 0, false, false},
	} {
		t.Run(tc.label, func(t *testing.T) {
			s, m, _, _ := pythonWitnessTestFixture(t, "import kit\nfrom kit import logger\nalias = kit.make_logger()\ndef f():\n    "+tc.expr+"\n")
			f := pythonWitnessTestFlow(s, m, new(int))
			if tc.shadow {
				f.env["logger"] = pythonValue{constant: true, literal: "local"}
			}
			call := finalNameCalls(t, m.funcs["f"], 1)[0]
			if got := f.packageLogger(call, tc.depth); got != tc.want {
				t.Errorf("chain %v, want %v", got, tc.want)
			}
		})
	}
}

func TestPythonLogAttribute(t *testing.T) {
	for _, tc := range []struct {
		label, code string
		want        bool
	}{
		{"noFunction", "obj.warning(body)", false},
		{"unrelated", "def g(x): obj.warning(x)", false},
		{"bare", "def g(body): warning(body)", false},
		{"inside", "def g(body): obj.warning(body)", true},
		{"named", "def g(x): obj.warn('body')", true},
	} {
		t.Run(tc.label, func(t *testing.T) {
			s, m, _, _ := pythonWitnessTestFixture(t, tc.code+"\ndef f(x): return x\n")
			calls := finalNameCalls(t, m.tree.RootNode(), 3)
			if got := s.sensitiveLogCall(m, calls[0]); got != tc.want {
				t.Errorf("matched %v, want %v", got, tc.want)
			}
		})
	}
}

func TestPythonLogTraceback(t *testing.T) {
	for _, tc := range []struct {
		label, expr string
		want        bool
	}{
		{"method", "obj.exception(x)", true},
		{"alias", "caught(x)", true},
		{"near", "obj.Exception(x)", false},
		{"other", "obj.error(x)", false},
		{"disabled", "obj.error(x,exc_info=False)", false},
		{"none", "obj.error(x,exc_info=None)", false},
		{"enabled", "obj.error(x,exc_info=True)", true},
		{"methodFirst", "obj.exception(x,exc_info=False)", true},
	} {
		t.Run(tc.label, func(t *testing.T) {
			s, m, _, _ := pythonWitnessTestFixture(t, "from logging import exception as caught\ndef f(x):\n    "+tc.expr+"\n")
			l := pyLine{f: pythonWitnessTestFlow(s, m, new(int))}
			call := finalNameCalls(t, m.funcs["f"], 1)[0]
			if got := l.writesTraceback(call); got != tc.want {
				t.Errorf("traceback %v, want %v", got, tc.want)
			}
		})
	}
}

func recordLogCalls(f *pythonFlow) {
	selector := analysis.EntrySelector{Kind: "http", Method: "GET", Path: "/sample", RegistrationFile: f.module.file}
	f.route.route = analysis.Route{Method: selector.Method, PathPattern: selector.Path}
	f.report.LoggingPrivacyChecks = []analysis.Check{{Kind: analysis.LoggingPrivacyKind, Selector: &selector}}
}

// The first argument of log denotes the level, even when a keyword
// or a package binding has already ruled out a direct operation.
func TestPythonLogLevel(t *testing.T) {
	for _, tc := range []struct {
		label, expr, binding string
		direct, firstWritten bool
	}{
		{"method", "obj.log(x,'event')", "logger", false, false},
		{"qualified", "emit(x,'event')", "", false, false},
		{"ordinary", "obj.info(x,'event')", "logger", true, true},
		{"alias", "say(x,'event')", "", true, true},
		{"keyword", "obj.log(x,msg='event')", "logger", false, false},
		{"otherKeyword", "obj.info(x,msg='event')", "logger", false, true},
		{"package", "obj.log(x,'event')", pyPackageLogger, false, false},
		{"packageInfo", "obj.info(x,'event')", pyPackageLogger, false, true},
	} {
		t.Run(tc.label, func(t *testing.T) {
			s, m, _, _ := pythonWitnessTestFixture(t, "from logging import log as emit, info as say\ndef f(x):\n    "+tc.expr+"\n")
			f := pythonWitnessTestFlow(s, m, new(int))
			recordLogCalls(f)
			f.env["obj"] = pythonValue{binding: tc.binding}
			call := finalNameCalls(t, m.funcs["f"], 1)[0]
			arg := pyArgs(call)[0]
			source := m.evidence("environment_read", arg)
			paths := parse.ConfigurationRead(source, nil)
			f.env["x"] = pythonValue{configuration: paths}
			f.configuredLogs = &parse.ConfiguredLogging{}
			f.configuredLogs.Role(paths, analysis.ConfiguredDestination, source, []analysis.Evidence{source}, nil)
			if got := f.call(call); got.binding != "" {
				t.Errorf("unexpected returned binding %q", got.binding)
			}
			ops := f.report.LoggingOperations[f.invocation.ID]
			fn := calledFunction(call)
			if len(ops) != 1 || ops[0].Direct != tc.direct || ops[0].Call.Span != parse.Span(m.file, call) ||
				ops[0].Binding.Span != parse.Span(m.file, fn) || len(ops[0].Arguments) != 2 || ops[0].Arguments[0].At.Span != source.Span {
				t.Fatalf("operations %+v, want direct %t and two arguments", ops, tc.direct)
			}
			uses := f.configuredLogs.Uses()
			if !tc.firstWritten {
				if len(uses) != 0 {
					t.Errorf("level recorded in %d uses", len(uses))
				}
				return
			}
			if len(uses) != 1 || uses[0].Sink.Span != ops[0].Call.Span ||
				!slices.Contains(uses[0].Context, m.evidence("logger_binding", fn)) || !hasSlot(uses[0], analysis.ConfiguredContent) {
				t.Errorf("missing first argument or binding in %+v", uses)
			}
		})
	}
}

// A logger that accepts no message for this method is still a logger.
// An imported name has no such receiver to return.
func TestPythonLogReturn(t *testing.T) {
	for _, tc := range []struct {
		label, callee, binding string
		written                bool
	}{
		{"warn", "obj.warn", "logger", true},
		{"importWarn", "short", "", false},
		{"importWarning", "long", "", true},
		{"other", "obj.bind", "logger", false},
		{"package", "obj.success", pyPackageLogger, true},
		{"packageOther", "obj.bind", pyPackageLogger, false},
	} {
		t.Run(tc.label, func(t *testing.T) {
			s, m, _, _ := pythonWitnessTestFixture(t, "from logging import warn as short, warning as long\ndef f(x):\n    "+tc.callee+"(x)\n")
			f := pythonWitnessTestFlow(s, m, new(int))
			recordLogCalls(f)
			call := finalNameCalls(t, m.funcs["f"], 1)[0]
			binding := m.evidence("logger_binding", calledFunction(call))
			f.env["obj"] = pythonValue{binding: tc.binding, evidence: []analysis.Evidence{binding}}
			got := f.call(call)
			ops := f.report.LoggingOperations[f.invocation.ID]
			if tc.written {
				if len(ops) != 1 || ops[0].Binding.Span != binding.Span || got.binding != "" {
					t.Errorf("write returned %q, operations %+v", got.binding, ops)
				}
				return
			}
			if len(ops) != 0 || got.binding != tc.binding || tc.binding != "" && !slices.Contains(got.evidence, binding) {
				t.Errorf("miss returned %q, evidence %+v, operations %+v", got.binding, got.evidence, ops)
			}
		})
	}
}
