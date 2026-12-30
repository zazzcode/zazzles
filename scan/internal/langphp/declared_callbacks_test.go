package langphp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// Keep the expected set independent of the declaration used by the reader.
func TestPHPDeclaredCallbacks(t *testing.T) {
	for _, name := range strings.Fields(`
		array_map array_filter array_walk array_walk_recursive array_reduce array_find array_find_key array_any array_all
		usort uasort uksort array_diff_ukey array_udiff array_udiff_assoc array_udiff_uassoc array_diff_uassoc
		array_uintersect array_uintersect_assoc array_uintersect_uassoc array_intersect_uassoc array_intersect_ukey
		call_user_func call_user_func_array forward_static_call forward_static_call_array iterator_apply
		preg_replace_callback preg_replace_callback_array mb_ereg_replace_callback ob_start spl_autoload_register
		register_shutdown_function register_tick_function set_error_handler set_exception_handler header_register_callback
	`) {
		for _, call := range []string{name, strings.ToUpper(name), `\` + name, `\` + strings.ToUpper(name)} {
			if !phpLanguageCallback(call) {
				t.Errorf("callback %q was missed", call)
			}
		}
		for _, call := range []string{`\\` + name, `App\` + name, name + "_other"} {
			if phpLanguageCallback(call) {
				t.Errorf("unexpected callback %q", call)
			}
		}
	}
	for _, name := range []string{"", "array_keys", "unregister_tick_function", " array_map", "array_map "} {
		if phpLanguageCallback(name) {
			t.Errorf("unexpected callback %q", name)
		}
	}
}

// Only one callback name participates in the two-argument dispatch.
func TestPHPDeclaredCallbackDispatch(t *testing.T) {
	for _, tc := range []struct {
		call, local string
		want        bool
	}{
		{`call_user_func([$a, $b], 1)`, "", true},
		{`\CALL_USER_FUNC([$a, $b], 1)`, "", true},
		{`call_user_func_array([$a, $b], 1)`, "", false},
		{`call_user_func([$a, $b])`, "", false},
		{`call_user_func([$a, $b], 1)`, "function call_user_func() {}", false},
	} {
		t.Run(tc.call+tc.local, func(t *testing.T) {
			s, m, _, target, args := phpWitnessHarness(t, "class Box {} "+tc.local+" function f($a,$b){"+tc.call+";}")
			f := newPHPWitnessFlow(s, m)
			f.entry.HTTP = &analysis.HTTPEntryMetadata{}
			f.env["a"] = phpValue{classDecl: s.classIndex().byName["box"][0]}
			f.env["b"] = phpValue{keySources: args[1].deps}
			var call *sitter.Node
			phpWalk(target.fn, func(n *sitter.Node) {
				if n.Kind() == "function_call_expression" {
					call = n
				}
			})
			if call == nil {
				t.Fatal("missing fixture call")
			}
			f.massAssignmentCall(call, phpArgs(call), nil)
			if got := len(f.report.Uses) == 1 && f.report.Uses[0].MassAssignment != nil; got != tc.want || len(f.report.Uses) > 1 {
				t.Errorf("got %d uses, want dispatch %v", len(f.report.Uses), tc.want)
			}
		})
	}
}

func BenchmarkPHPCallbackName(b *testing.B) {
	names := []string{"array_map", "ob_start", "call_user_func", "header_register_callback", "other", "array_keys", "strtoupper", `App\array_map`}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		phpLanguageCallback(names[i%len(names)])
	}
}

func BenchmarkPHPCallbackArgument(b *testing.B) {
	root := b.TempDir()
	if err := os.WriteFile(filepath.Join(root, "index.php"), []byte(`<?php array_map($f, $a); other($f, $a);`), 0600); err != nil {
		b.Fatal(err)
	}
	s, err := newPHPSet(root)
	if err != nil {
		b.Fatal(err)
	}
	defer s.close()
	m := s.modules["index.php"]
	var args []*sitter.Node
	phpWalk(m.tree.RootNode(), func(n *sitter.Node) {
		if n.Kind() == "function_call_expression" {
			args = append(args, phpArgs(n)[0])
		}
	})
	if len(args) != 2 || !phpCallbackOf(m, args[0]) || phpCallbackOf(m, args[1]) {
		b.Fatal("expected a callback and an unrelated call")
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		phpCallbackOf(m, args[i%len(args)])
	}
}
