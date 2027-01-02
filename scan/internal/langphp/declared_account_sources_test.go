package langphp

import (
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func accountSourceCall(t *testing.T, local, expr string) (*phpFlow, *sitter.Node, []phpValue) {
	t.Helper()
	s, m, _, target, args := phpWitnessHarness(t, local+"function f($a,$b){return "+expr+";}")
	var call *sitter.Node
	phpWalk(target.fn, func(n *sitter.Node) {
		switch n.Kind() {
		case "function_call_expression", "member_call_expression", "scoped_call_expression":
			if phpText(m, n) == expr {
				call = n
			}
		}
	})
	if call == nil {
		t.Fatalf("missing call %q", expr)
	}
	return newPHPWitnessFlow(s, m), call, args
}

func TestPHPAccountSource(t *testing.T) {
	for _, tc := range []struct {
		name, expr, strength string
		bits                 float64
	}{
		{"random_bytes", "random_bytes(5)", analysis.SecretCSPRNG, 40},
		{"random_int", "random_int(2,10)", analysis.SecretCSPRNG, 3.1},
		{"openssl_random_pseudo_bytes", "openssl_random_pseudo_bytes(3,$b)", analysis.SecretCSPRNG, 24},
		{"uniqid", "uniqid('a',true)", analysis.SecretWeak, -1},
		{"mt_rand", "mt_rand(1,9)", analysis.SecretWeak, -1},
		{"rand", "rand()", analysis.SecretWeak, -1},
		{"lcg_value", "lcg_value()", analysis.SecretWeak, -1},
		{"microtime", "microtime(true)", analysis.SecretWeak, -1},
		{"time", "time()", analysis.SecretWeak, -1},
		{"qualified", "\\RaNdOm_ByTeS((2))", analysis.SecretCSPRNG, 16},
		{"folded", "\\Mt_RaNd()", analysis.SecretWeak, -1},
		{"zero", "random_bytes(0)", analysis.SecretCSPRNG, 0},
		{"missing", "random_bytes()", analysis.SecretCSPRNG, -1},
		{"variable", "openssl_random_pseudo_bytes($a)", analysis.SecretCSPRNG, -1},
		{"negative", "random_bytes(-2)", analysis.SecretCSPRNG, -1},
		{"named", "random_bytes(length: 3)", analysis.SecretCSPRNG, -1},
		{"spread", "random_bytes(...$a)", analysis.SecretCSPRNG, -1},
		{"singleton", "random_int(4,4)", analysis.SecretCSPRNG, 0},
		{"reversed", "random_int(4,3)", analysis.SecretCSPRNG, -1},
		{"short", "random_int(4)", analysis.SecretCSPRNG, -1},
		{"nonliteral", "random_int(4,$b)", analysis.SecretCSPRNG, -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, call, args := accountSourceCall(t, "", tc.expr)
			prior := phpSecret{strength: "prior", bits: 17, encoding: "hex"}
			before := prior
			nodes := phpArgs(call)
			got := f.accountCall(call, nodes, args[:len(nodes)], phpValue{secret: &prior})
			want := phpSecret{source: f.module.evidence("secret_source", call), strength: tc.strength, bits: tc.bits}
			if got.secret == nil || *got.secret != want || prior != before {
				t.Fatalf("got %+v, prior %+v, want %+v", got.secret, prior, want)
			}
			if tc.name == "spread" {
				uses := f.set.accountState().shapeUses[f.entry.ID]
				if len(uses) != 1 || uses[depKey(args[0].deps[0])] != f.module.evidence("array_use", nodes[0]) {
					t.Errorf("spread uses %+v", uses)
				}
			}
		})
	}
}

func TestPHPAccountSourceFallback(t *testing.T) {
	for _, tc := range []struct {
		name, local, expr string
		unchanged         bool
	}{
		{"local", "function random_bytes($n){}", "\\RANDOM_BYTES(4)", true},
		{"localWeak", "function time(){}", "time()", true},
		{"member", "", "$a->random_bytes(4)", true},
		{"static", "", "Other::time()", true},
		{"namespace", "", "Other\\random_bytes(4)", false},
		{"dynamic", "", "$random_bytes(4)", false},
		{"suffix", "", "random_ints(1,2)", false},
		{"prefix", "", "my_time()", false},
		{"unknown", "", "other()", false},
		{"mail", "", "mail($a,$b,'body')", false},
		{"digest", "", "md5($a)", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, call, _ := accountSourceCall(t, tc.local, tc.expr)
			nodes := phpArgs(call)
			prior := phpSecret{strength: "prior", bits: 160, encoding: "base64", source: analysis.Evidence{Text: "prior"}}
			before := prior
			got := f.accountCall(call, nodes, make([]phpValue, len(nodes)), phpValue{secret: &prior})
			want := before
			if !tc.unchanged {
				want.bits, want.encoding = -1, ""
			}
			if tc.name == "digest" {
				want.bits, want.encoding = 128, "hex"
				if got.digest == nil || got.digest.algorithm != "md5" {
					t.Errorf("digest %+v", got.digest)
				}
			}
			if prior != before || (got.secret == &prior) != tc.unchanged || got.secret == nil || *got.secret != want {
				t.Fatalf("got %+v, prior %+v, want %+v, unchanged %v", got.secret, prior, want, tc.unchanged)
			}
			sends := f.set.accountState().sends
			if tc.name == "mail" {
				if len(sends) != 1 || sends[0].at.Text != tc.expr {
					t.Fatalf("sends %+v", sends)
				}
			} else if len(sends) != 0 {
				t.Errorf("unexpected mail send")
			}
		})
	}

	t.Run("localSpread", func(t *testing.T) {
		f, call, args := accountSourceCall(t, "function random_bytes($n){}", "random_bytes(...$a)")
		nodes := phpArgs(call)
		got := f.accountCall(call, nodes, args[:1], phpValue{})
		uses := f.set.accountState().shapeUses[f.entry.ID]
		if got.secret != nil || len(uses) != 1 || uses[depKey(args[0].deps[0])] != f.module.evidence("array_use", nodes[0]) {
			t.Fatalf("local result %+v, spread uses %+v", got.secret, uses)
		}
	})
}
