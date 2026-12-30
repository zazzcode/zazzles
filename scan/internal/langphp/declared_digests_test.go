package langphp

import (
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// Keep the expected subsets independent of both the rows and the indexes.
func TestPHPDeclaredDigests(t *testing.T) {
	for _, tc := range []struct {
		name                         string
		unary, twig, plain, password bool
	}{
		{"md5", true, true, true, false},
		{"sha1", true, false, true, false},
		{"hash", false, false, false, false},
		{"hash_hmac", false, false, false, false},
		{"crc32", false, false, false, false},
		{"password_hash", false, false, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, call, v := declaredBuiltinCall(t, tc.name)
			if len(v.deps) != 1 || v.deps[0].protection != "non_content" {
				t.Fatalf("unexpected result %+v", v.deps)
			}
			transfers := v.deps[0].dep.Transfers
			if len(transfers) != 1 || transfers[0].Kind != "non_content" || transfers[0].Text != tc.name+"($a)" {
				t.Errorf("unexpected transfers %+v", transfers)
			}
			ok, min, max := phpWitnessBuiltin(tc.name)
			if ok != tc.unary || ok && (min != 1 || max != 1) || !ok && (min != 0 || max != 0) {
				t.Errorf("summary %v, arguments %d..%d", ok, min, max)
			}
			if got := f.textReader(call).textFunction(call); got != tc.twig {
				t.Errorf("Twig text %v", got)
			}
			kind, operand, matched := f.operandValue(call, "")
			if phpPlainCalls[tc.name] != tc.plain || matched != tc.plain || matched && (kind != "hash" || operand != call) {
				t.Errorf("plain %v, operand %q, matched %v", phpPlainCalls[tc.name], kind, matched)
			}
			if got := f.set.passwordHashCall(f.module, call); got != tc.password {
				t.Errorf("password call %v", got)
			}
			if yes, no := f.branchProtection(call); len(yes) != 0 || len(no) != 0 {
				t.Errorf("unexpected guard %v / %v", yes, no)
			}
		})
	}
}

func TestPHPDeclaredDigestSpelling(t *testing.T) {
	for _, tc := range []struct {
		name                   string
		result, twig, password bool
	}{
		{"MD5", false, true, false},
		{"\\md5", true, true, false},
		{"\\PASSWORD_HASH", false, false, true},
		{"other\\sha1", false, false, false},
		{"other_hash", false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, call, v := declaredBuiltinCall(t, tc.name)
			if len(v.deps) != 1 || (v.deps[0].protection == "non_content") != tc.result {
				t.Errorf("unexpected result %+v", v.deps)
			}
			if got := f.textReader(call).textFunction(call); got != tc.twig {
				t.Errorf("Twig text %v", got)
			}
			if got := f.set.passwordHashCall(f.module, call); got != tc.password {
				t.Errorf("password call %v", got)
			}
			if ok, _, _ := phpWitnessBuiltin(tc.name); ok {
				t.Error("unexpected bare helper")
			}
			if _, _, ok := f.operandValue(call, ""); ok {
				t.Error("unexpected native operand")
			}
		})
	}
}

func TestPHPDeclaredDigestArguments(t *testing.T) {
	for _, tc := range []struct {
		expr, local string
		count       int
	}{
		{"md5()", "", 0},
		{"sha1($a,$b)", "", 2},
		{"hash($a,$b)", "", 2},
		{"hash_hmac($a,$b)", "", 2},
		{"md5($a)", "function md5($x){return $x;}", 1},
		{"password_hash($a)", "function password_hash($x){return $x;}", 1},
	} {
		t.Run(tc.expr, func(t *testing.T) {
			s, m, _, target, args := phpWitnessHarness(t, tc.local+"function f($a,$b){return "+tc.expr+";}")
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
			nodes := phpArgs(call)
			if len(nodes) != tc.count {
				t.Fatalf("got %d arguments", len(nodes))
			}
			var all phpValue
			for _, v := range args[:tc.count] {
				all = phpCombine(all, v)
			}
			got := f.callValues(call, nodes, args[:tc.count], all)
			if len(got.deps) != tc.count {
				t.Fatalf("dependencies %+v", got.deps)
			}
			for i, d := range got.deps {
				if d.protection != "non_content" || d.dep.Source.Span.StartByte != args[i].deps[0].dep.Source.Span.StartByte || len(d.dep.Transfers) != 1 || d.dep.Transfers[0].Text != tc.expr {
					t.Errorf("argument %d, got %+v", i, d)
				}
			}
			if _, _, ok := f.operandValue(call, ""); ok {
				t.Error("unexpected unary native operand")
			}
			if tc.local != "" && (f.textReader(call).textFunction(call) || s.passwordHashCall(m, call)) {
				t.Error("local name classified as native")
			}
		})
	}
}

func BenchmarkPHPDigestLookup(b *testing.B) {
	names := [...]string{"md5", "sha1", "hash", "hash_hmac", "crc32", "password_hash", "MD5", "other_hash"}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		phpWitnessBuiltin(names[i%len(names)])
	}
}
