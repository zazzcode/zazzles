package langjs

import (
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// Read the argument without asking whether the outer call creates a logger.
func logOptionArgument(t testing.TB, file, text string) (*sourceModule, *sitter.Node) {
	t.Helper()
	f := independentModule(t, file, "import out from 'pino'; import alt from 'other'; read("+text+")")
	m := f.module
	call := m.tree.RootNode().NamedChild(2).NamedChild(0)
	args := call.ChildByFieldName("arguments")
	if args == nil || args.NamedChildCount() != 1 || args.NamedChild(0).Utf8Text(m.src) != text {
		t.Fatalf("expected one argument %q", text)
	}
	return m, args.NamedChild(0)
}

// A missing value has no local definition. Only an exact key skips it.
func TestJSLogOptionKeys(t *testing.T) {
	for _, key := range strings.Fields("level levels format transport transports timestamp enabled silent exitOnError exceptionHandlers rejectionHandlers") {
		t.Run(key, func(t *testing.T) {
			upper := strings.ToUpper(key[:1]) + key[1:]
			for _, name := range []string{key, upper} {
				m, n := logOptionArgument(t, "options.js", "{"+name+": missing}")
				if got := m.harmlessLoggerOptions(n); got != (name == key) {
					t.Errorf("%s accepted = %t", name, got)
				}
			}
		})
	}
}

func TestJSLogOptionForms(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		want       bool
	}{
		{"empty", "{}", true},
		{"quoted", `{'levels': x, "timestamp": y}`, true},
		{"shorthand", "{silent}", true},
		{"computed", "{['silent']: x}", false},
		{"escaped", `{'\u0073ilent': x}`, false},
		{"spread", "{...silent}", false},
		{"method", "{level(){}}", false},
		{"comment", "{/*x*/ format:y, /*z*/ name:'plain'}", true},
		{"literal", "{custom: {a: 'a'}}", true},
		{"unknown", "{custom: x}", false},
		{"first", "{custom:x, level:y}", false},
		{"last", "{level:x, custom:y}", false},
		{"duplicate", "{level:x, level:y}", true},
		{"prefix", "{levelName:x}", false},
		{"wrapped", "({enabled:x} as Options)", true},
		{"array", "[]", false},
		{"destinationKey", "{destination:x}", false},
		{"destination", "out.destination(x)", true},
		{"transport", "out.transport(x)", true},
		{"otherMember", "out.level(x)", false},
		{"case", "out.Transport(x)", false},
		{"brackets", "out['transport'](x)", false},
		{"wrongModule", "alt.transport(x)", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, n := logOptionArgument(t, "options.ts", tc.text)
			if got := m.harmlessLoggerOptions(n); got != tc.want {
				t.Errorf("%s accepted = %t, want %t", tc.text, got, tc.want)
			}
		})
	}
}

// The binding stays the same kind of evidence even when a value needs review.
func TestJSLogOptionBindings(t *testing.T) {
	const imports = "import make from 'pino'; import w from 'winston';\n"
	for _, tc := range []struct {
		name, parent, binding string
		want                  bool
	}{
		{"factory", "", "make({transport:x}, y)", true},
		{"firstOnly", "", "make({custom:x}, {transport:y})", false},
		{"winston", "", "w.createLogger({transports:x})", true},
		{"stream", "", "make(make.transport(x))", true},
		{"metadata", "make({})", "base.child({level:x}, {level:y})", false},
		{"child", "make({})", "base.child({tag:'a'}, {level:x}, y)", true},
		{"childOther", "make({})", "base.child({}, {custom:x})", false},
		{"parent", "make({custom:x})", "base.child({}, {level:y})", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := imports
			if tc.parent != "" {
				source += "const base = " + tc.parent + ";\n"
			}
			source += "const log = " + tc.binding + ";\nlog.info('a')"
			f, call := logExample(t, source, "log.info('a')")
			checkLogBinding(t, f, call, source, tc.binding)
			receiver := call.ChildByFieldName("function").ChildByFieldName("object")
			if got := f.module.harmlessLogger(receiver, 0); got != tc.want {
				t.Errorf("%s accepted = %t, want %t", tc.binding, got, tc.want)
			}
		})
	}
}

func TestJSLogOptionFactoryComment(t *testing.T) {
	const call = "make(/* before */ {level:x})"
	f, n := logExample(t, "import make from 'pino'; "+call, call)
	if !f.module.harmlessLogger(n, 0) {
		t.Error("the comment displaced the options")
	}
}
