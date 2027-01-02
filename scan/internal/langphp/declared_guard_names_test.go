package langphp

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// Start each expression with cold bindings and locate its span from the source bytes.
func guardExpression(t testing.TB, before, expression, other string) (*phpFlow, analysis.Evidence) {
	t.Helper()
	root := t.TempDir()
	write := func(file, source string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, file), []byte(source), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	prefix := "<?php " + before + "\n"
	write("main.php", prefix+expression+";")
	if other != "" {
		write("other.php", "<?php "+other)
	}
	s, err := newPHPSet(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.close)
	span := analysis.Span{File: "main.php", StartByte: len(prefix), EndByte: len(prefix) + len(expression)}
	return &phpFlow{set: s}, analysis.Evidence{Text: expression, Span: span}
}

// TestPHPGuardNames isolates each choice so another call cannot mask a missing name.
func TestPHPGuardNames(t *testing.T) {
	for _, tc := range []struct {
		name, before, expression, other, want string
		binds                                 bool
	}{
		{"hash_hmac", "", "hash_hmac($v)", "", "integrity_check", true},
		{"hash_equals", "", "hash_equals($v)", "", "integrity_check", true},
		{"sodium_crypto_auth_verify", "", "sodium_crypto_auth_verify($v)", "", "integrity_check", true},
		{"md5", "", "md5($v)", "", "unkeyed_hash", true},
		{"sha1", "", "sha1($v)", "", "unkeyed_hash", true},
		{"hash", "", "hash($v)", "", "unkeyed_hash", true},
		{"crc32", "", "crc32($v)", "", "unkeyed_hash", true},
		{"case", "", "HaSh_EqUaLs($v)", "", "integrity_check", true},
		{"rooted", "namespace N; function md5() {}", "\\Md5($v)", "", "unkeyed_hash", false},
		{"empty", "", "hash_hmac()", "", "integrity_check", true},
		{"multiple", "", "hash($v, $w)", "", "unkeyed_hash", true},
		{"named", "", "hash_equals(data: $v)", "", "integrity_check", true},
		{"spread", "", "sha1(...$v)", "", "unkeyed_hash", true},
		{"namespace", "namespace N;", "crc32($v)", "", "unkeyed_hash", true},
		{"qualified", "", "N\\md5($v)", "", "format_check", false},
		{"rootQualified", "", "\\N\\md5($v)", "", "format_check", false},
		{"local", "namespace N; function MD5() {}", "md5($v)", "", "format_check", true},
		{"import", "namespace N; use function A\\f as HASH_EQUALS;", "hash_equals($v)", "", "format_check", true},
		{"crossFile", "namespace N;", "md5($v)", "namespace N; function md5() {}", "format_check", true},
		{"miss", "", "hash_equal($v)", "", "format_check", true},
		{"rootMiss", "", "\\hash_equal($v)", "", "format_check", false},
		{"neighbor", "", "password_hash($v)", "", "format_check", true},
		{"member", "", "$x->md5($v)", "", "format_check", false},
		{"static", "", "X::md5($v)", "", "format_check", false},
		{"dynamic", "", "$md5($v)", "", "format_check", false},
		{"noncall", "", "$v", "", "format_check", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, e := guardExpression(t, tc.before, tc.expression, tc.other)
			checkGuard(t, f, e, tc.want, tc.binds)
		})
	}
	f, e := guardExpression(t, "", "md5($v)", "")
	missing := e
	missing.Span.File = "absent.php"
	checkGuard(t, f, missing, "format_check", false)
	e.Span.EndByte--
	checkGuard(t, f, e, "format_check", false)
}

func checkGuard(t *testing.T, f *phpFlow, e analysis.Evidence, want string, binds bool) {
	t.Helper()
	if got := f.phpDeserializationGuard(e); got != want {
		t.Errorf("%+v returned %q, want %q", e, got, want)
	}
	if built := f.set.functions != nil; built != binds {
		t.Errorf("%+v built function bindings = %t, want %t", e, built, binds)
	}
}

// TestPHPGuardOrder distinguishes visiting a child from consulting its callee.
func TestPHPGuardOrder(t *testing.T) {
	for _, tc := range []struct {
		name, expression, want string
		binds                  bool
	}{
		{"upgrade", "md5($v) && hash_equals($v)", "integrity_check", true},
		{"retain", "\\hash_equals($v) && md5($v)", "integrity_check", false},
		{"missAfter", "md5($v) && other($v)", "unkeyed_hash", true},
		{"repeat", "md5($v) && md5($v)", "unkeyed_hash", true},
		{"nested", "sha1(hash_hmac($v))", "integrity_check", true},
		{"outer", "\\hash_hmac(sha1($v))", "integrity_check", false},
		{"unknownOuter", "other(sha1($v))", "unkeyed_hash", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, e := guardExpression(t, "", tc.expression, "")
			checkGuard(t, f, e, tc.want, tc.binds)
		})
	}
}

// TestPHPGuardControls checks that the caller retains each condition's context index.
func TestPHPGuardControls(t *testing.T) {
	const source = "<?php $d = $_POST['d']; if (md5($d) !== $a) { exit; } if (hash_equals($d, $b)) { exit; } unserialize($d);"
	r, err := Analyze(phpFixture(t, map[string]string{"main.php": source}), "")
	if err != nil {
		t.Fatal(err)
	}
	want := []analysis.DeserializationControl{{Context: 3, Kind: "unkeyed_hash"}, {Context: 4, Kind: "integrity_check"}}
	conditions := []string{"(md5($d) !== $a)", "(hash_equals($d, $b))"}
	count := 0
	for _, u := range r.Uses {
		if u.Kind != analysis.DeserializationKind {
			continue
		}
		count++
		if !slices.Equal(u.Deserialization.Controls, want) {
			t.Fatalf("controls = %+v, want %+v", u.Deserialization.Controls, want)
		}
		for i, control := range want {
			if control.Context >= len(u.Context) || u.Context[control.Context].Text != conditions[i] {
				t.Errorf("context[%d] must cite %q, got %+v", control.Context, conditions[i], u.Context)
			}
		}
	}
	if count != 1 {
		t.Fatalf("got %d uses, want one", count)
	}
}
