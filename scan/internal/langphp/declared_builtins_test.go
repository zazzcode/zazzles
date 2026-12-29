package langphp

import (
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// Exercise the old reader boundary directly. No table supplies the expectations.
func TestPHPDeclaredProcessCalls(t *testing.T) {
	for _, tc := range []struct {
		name    string
		witness bool
	}{
		{"system", true}, {"exec", true}, {"shell_exec", true}, {"passthru", true},
		{"popen", false}, {"proc_open", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if !phpDangerousNames[tc.name] {
				t.Fatal("absent from the startup index")
			}
			ok, min, max := phpWitnessBuiltin(tc.name)
			if ok != tc.witness || ok && (min != 1 || max != 1) || !ok && (min != 0 || max != 0) {
				t.Fatalf("summary support %v, arguments %d..%d", ok, min, max)
			}
			family := phpWitnessSinkFamily(tc.name)
			if tc.witness && family != "command" || !tc.witness && family != "" {
				t.Fatalf("summary family %q", family)
			}
			root := phpFixture(t, map[string]string{"index.php": "<?php " + tc.name + "($_GET['q']);"})
			uses := phpUsesOfKind(phpAnalyze(t, root, "index.php"), "command_execution_candidate")
			if len(uses) != 1 || uses[0].Command == nil || uses[0].Command.Operation != tc.name {
				t.Fatalf("expected one use of %s, got %#v", tc.name, uses)
			}
		})
	}
	for _, name := range []string{"unknown_function", "EXEC", "other\\exec"} {
		if ok, _, _ := phpWitnessBuiltin(name); ok || phpWitnessSinkFamily(name) != "" {
			t.Errorf("unexpected summary of %q", name)
		}
	}
}

func TestPHPDeclaredTransforms(t *testing.T) {
	for _, tc := range []struct {
		name, protection, evidence string
		flags, transfer, twig      bool
	}{
		{"htmlspecialchars", "encoded", "escape_transform", true, false, true},
		{"htmlentities", "encoded", "escape_transform", true, false, true},
		{"urlencode", "url_encoded", "url_encode_transform", false, true, true},
		{"rawurlencode", "url_encoded", "url_encode_transform", false, true, true},
		{"strip_tags", "sanitized", "sanitize_transform", false, false, true},
		{"escapeshellarg", "shell_quoted", "shell_quote", false, false, false},
		{"escapeshellcmd", "shell_quoted", "shell_quote", false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if ok, min, max := phpWitnessBuiltin(tc.name); !ok || min != 1 || max != 1 || phpWitnessSinkFamily(tc.name) != "" {
				t.Fatal("expected a unary helper operation")
			}
			f, call, value := declaredBuiltinCall(t, tc.name)
			if f.textReader(call).textFunction(call) != tc.twig {
				t.Fatal("changed Twig text classification")
			}
			if len(value.deps) != 1 || value.deps[0].protection != tc.protection || len(value.escapes) != 1 || value.escapes[0].Kind != tc.evidence {
				t.Fatalf("unexpected value for %s: %+v", tc.name, value)
			}
			transfers := value.deps[0].dep.Transfers
			if tc.transfer && (len(transfers) != 1 || transfers[0].Kind != tc.evidence) || !tc.transfer && len(transfers) != 0 {
				t.Fatalf("unexpected transfers %+v", transfers)
			}
			if tc.flags && (len(value.gaps) != 1 || value.gaps[0].Kind != "php_escape_flags") || !tc.flags && len(value.gaps) != 0 {
				t.Fatalf("unexpected gaps %+v", value.gaps)
			}
		})
	}
}

func TestPHPDeclaredValidators(t *testing.T) {
	for _, tc := range []struct {
		name, guard         string
		log, presence, twig bool
	}{
		{"is_numeric", "numeric", true, false, true},
		{"ctype_digit", "numeric_digits", false, false, false},
		{"is_int", "", true, false, false},
		{"is_string", "", true, true, true},
		{"is_array", "", true, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, call, value := declaredBuiltinCall(t, tc.name)
			if len(value.deps) != 1 || value.deps[0].protection != "non_content" {
				t.Fatalf("unexpected predicate result %+v", value)
			}
			yes, no := f.branchProtection(call)
			if yes[phpVarName(f.module, phpArgs(call)[0])] != tc.guard || len(no) != 0 {
				t.Fatalf("guards %v / %v", yes, no)
			}
			if got := f.visiblyHarmless(call, parse.ConfigurationPaths{}); got != tc.log {
				t.Errorf("log classification %v", got)
			}
			if got := phpPresenceOnly(f.module, call); got != tc.presence {
				t.Errorf("presence only %v", got)
			}
			if got := f.textReader(call).textFunction(call); got != tc.twig {
				t.Errorf("Twig text classification %v", got)
			}
		})
	}
}

func declaredBuiltinCall(t *testing.T, name string) (*phpFlow, *sitter.Node, phpValue) {
	t.Helper()
	s, m, _, target, args := phpWitnessHarness(t, "function f($a,$b){return "+name+"($a);}")
	f := newPHPWitnessFlow(s, m)
	var call *sitter.Node
	phpWalk(target.fn, func(n *sitter.Node) {
		if n.Kind() == "function_call_expression" {
			call = n
		}
	})
	if call == nil {
		t.Fatal("missing fixture call")
	}
	return f, call, f.callValues(call, phpArgs(call), args[:1], args[0])
}

func BenchmarkPHPWitnessBuiltin(b *testing.B) {
	names := []string{"system", "htmlspecialchars", "escapeshellcmd", "strlen", "is_string", "other"}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		phpWitnessBuiltin(names[i%len(names)])
	}
}
