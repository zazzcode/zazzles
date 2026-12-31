package langjava

import (
	"strings"
	"testing"

	java "github.com/tree-sitter/tree-sitter-java/bindings/go"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func logExample(imports, field, calls string) string {
	return httpImports + imports + " @RestController class C { " + field + `
 @GetMapping("/blue") public void blue(@RequestParam("token") String label) {
 ` + calls + " } }"
}

// TestJavaLogNames checks which declaration and call supplied the saved
// context. Exchanging two spellings can preserve the number of results.
func TestJavaLogNames(t *testing.T) {
	check := func(t *testing.T, body, winner string) {
		t.Helper()
		src := logExample("", loggingField, body)
		report := loggingReport(t, src)
		if winner == "" {
			if len(report.Uses) != 0 {
				t.Fatalf("unexpected selection %v", report.Uses)
			}
			return
		}
		if len(report.Uses) != 1 {
			t.Fatalf("expected one selection for %s, got %v", winner, report.Uses)
		}
		u := report.Uses[0]
		callee := "LOG." + winner
		call := callee + "(label)"
		if u.Sink.Text != call || u.Sink.Span != registrationSpan(t, src, call) || u.EntryFacts.HTTP == nil || u.EntryFacts.HTTP.Path != "/blue" {
			t.Fatalf("expected %s, got %+v", call, u)
		}
		field, used := 0, 0
		for _, e := range u.Context {
			switch e.Kind {
			case "logger_binding":
				field++
				if e.Text != loggingField || e.Span != registrationSpan(t, src, loggingField) {
					t.Fatal(e)
				}
			case "logger_callee":
				used++
				if e.Text != callee || e.Span != registrationSpan(t, src, callee) {
					t.Fatal(e)
				}
			}
		}
		if field != 1 || used != 1 {
			t.Fatalf("expected one binding and one call, got %v", u.Context)
		}
	}
	for _, name := range []string{"debug", "error", "fine", "info", "severe", "trace", "warn", "warning"} {
		t.Run(name, func(t *testing.T) {
			check(t, "LOG."+name+"(label);", name)
			check(t, "LOG."+strings.ToUpper(name[:1])+name[1:]+"(label);", "")
			check(t, "LOG."+name[:len(name)-1]+"x(label);", "")
		})
	}
	t.Run("first", func(t *testing.T) { check(t, "LOG.info(label); LOG.infx(label);", "info") })
	t.Run("last", func(t *testing.T) { check(t, "LOG.infx(label); LOG.info(label);", "info") })
	t.Run("factory", func(t *testing.T) { check(t, "LOG.getLogger(label);", "") })
}

// TestJavaLogFactory distinguishes a missing field binding from a rejected
// initializer. Both leave the same empty report.
func TestJavaLogFactory(t *testing.T) {
	parser, err := parse.OpenParser(java.Language())
	if err != nil {
		t.Fatal(err)
	}
	defer parser.Close()
	const logger = "cyan.Logger"
	const valid = "cyan.LoggerFactory.getLogger(C.class)"
	const simple = "import cyan.Logger; import cyan.LoggerFactory;"
	for _, tc := range []struct {
		name, imports, typ, namespace, initializer string
		factory, bound                             bool
	}{
		{"factory", "", logger, "cyan", valid, true, true},
		{"logger", "", logger, "cyan", `cyan.Logger.getLogger("blue")`, true, true},
		{"manager", "", logger, "cyan", "cyan.LogManager.getLogger(C.class)", true, true},
		{"comment", "", logger, "cyan", "cyan.LoggerFactory.getLogger(/*blue*/ C.class)", true, true},
		{"simple", simple, "Logger", "cyan", "LoggerFactory.getLogger(C.class)", true, true},
		{"unresolved", "", logger, "cyan", "LoggerFactory.getLogger(C.class)", false, false},
		{"wrongField", "", "gold.Logger", "gold", valid, false, false},
		{"wrongOwner", "", logger, "cyan", "gold.LoggerFactory.getLogger(C.class)", false, false},
		{"other", "", logger, "cyan", "cyan.Printer.getLogger(C.class)", false, false},
		{"suffix", "", "cyan.BlueLogger", "cyan", "cyan.BlueLogger.getLogger(C.class)", false, false},
		{"field", "", "cyan.BlueLogger", "cyan", valid, true, false},
		{"case", "", logger, "cyan", "cyan.LoggerFactory.GetLogger(C.class)", false, false},
		{"near", "", logger, "cyan", "cyan.LoggerFactory.getLoggex(C.class)", false, false},
		{"terminal", "", logger, "cyan", "cyan.LoggerFactory.info(C.class)", false, false},
		{"empty", "", logger, "cyan", "cyan.LoggerFactory.getLogger()", false, false},
		{"two", "", logger, "cyan", `cyan.LoggerFactory.getLogger(C.class,"blue")`, false, false},
		{"argument", "", logger, "cyan", "cyan.LoggerFactory.getLogger(value)", false, false},
		{"generic", "", logger, "cyan", "cyan.LoggerFactory.<C>getLogger(C.class)", false, false},
		{"bare", "", logger, "cyan", "getLogger(C.class)", false, false},
		{"notCall", "", logger, "cyan", "null", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			decl := "LOG = " + tc.initializer
			field := "final " + tc.typ + " " + decl + ";"
			text := tc.imports + " class C { " + field + " }"
			s := source{raw: []byte(text), imports: map[string]importBinding{}}
			tree := parser.Parse(s.raw, nil)
			if tree == nil {
				t.Fatal("missing tree")
			}
			defer tree.Close()
			s.root = tree.RootNode()
			if s.root.HasError() {
				t.Fatal(s.root.ToSexp())
			}
			for _, n := range parse.Children(s.root) {
				s.declare(n)
			}
			c := &class{src: &s, node: s.root.NamedChild(s.root.NamedChildCount() - 1)}
			member := c.node.ChildByFieldName("body").NamedChild(0)
			variable := member.ChildByFieldName("declarator")
			if variable == nil || s.text(variable) != decl {
				t.Fatalf("missing declarator %q", decl)
			}
			fields := indexFields(c)
			if got := loggerFactory(c, variable.ChildByFieldName("value"), tc.namespace, fields); got != tc.factory {
				t.Errorf("factory accepted %t, want %t", got, tc.factory)
			}
			v, ok := fields["LOG"]
			if !ok || (v.logger != nil) != tc.bound {
				t.Errorf("field found %t, bound %t, want bound %t", ok, v.logger != nil, tc.bound)
			}
			start := strings.Index(text, decl)
			if v.logger != nil && (int(v.logger.StartByte()) != start || int(v.logger.EndByte()) != start+len(decl) || s.text(v.logger) != decl) {
				t.Errorf("wrong declarator, want %q at %d", decl, start)
			}
			report := loggingReport(t, logExample(tc.imports, field, "LOG.info(label);"))
			if len(report.Uses) > 1 || (len(report.Uses) == 1) != tc.bound {
				t.Fatalf("field bound %t, uses %+v", tc.bound, report.Uses)
			}
		})
	}
}
