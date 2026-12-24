package langphp

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestPageNamedElsewhere: the call does not name its page, and the one place that does is followed (parse/page_names.go).
func TestPageNamedElsewhere(t *testing.T) {
	const helper = "function at($n) { return __DIR__ . '/web/' . $n; } "
	for name, tt := range map[string]struct{ body, want string }{
		"a made function":            {"$list = Pages::make('list.tpl'); $o = $list(['q' => $_GET['q']]); keep($o);", "$list(['q' => $_GET['q']]) | web/list.tpl | s.php Pages::make('list.tpl')"},
		"named by a project helper":  {helper + "$list = Pages::make(at('list.tpl')); $o = $list(['q' => $_GET['q']]); keep($o);", "$list(['q' => $_GET['q']]) | web/list.tpl | s.php Pages::make(at('list.tpl'))"},
		"made from the source":       {"$list = Pages::make(file_get_contents(__DIR__ . '/web/list.tpl')); $o = $list(['q' => $_GET['q']]); keep($o);", "$list(['q' => $_GET['q']]) | web/list.tpl | s.php Pages::make(file_get_contents(__DIR__ . '/web/list.tpl'))"},
		"used two times":             {"$list = Pages::make('list.tpl'); $a = $list([]); $o = $list(['q' => $_GET['q']]); keep($o);", "$list(['q' => $_GET['q']]) | web/list.tpl | s.php Pages::make('list.tpl')"},
		"a name in a variable":       {"$page = 'list.tpl'; $o = shown($page, ['q' => $_GET['q']]); keep($o);", "shown($page, ['q' => $_GET['q']]) | web/list.tpl | s.php 'list.tpl'"},
		"a helper in the call":       {helper + "$o = shown(at('list.tpl'), ['q' => $_GET['q']]); keep($o);", "shown(at('list.tpl'), ['q' => $_GET['q']]) | web/list.tpl |"},
		"read with an option":        {"$o = shown(file_get_contents('web/list.tpl', $x), ['q' => $_GET['q']]); keep($o);", "shown(file_get_contents('web/list.tpl', $x), ['q' => $_GET['q']]) | web/list.tpl |"},
		"two pages in a variable":    {"$list = Pages::make('list.tpl'); $list = Pages::make('mail.tpl'); $o = $list(['q' => $_GET['q']]); keep($o);", ""},
		"a text that is changed":     {"$page = 'list.tpl'; $page .= '.old'; $o = shown($page, ['q' => $_GET['q']]); keep($o);", ""},
		"another text made of it":    {"$page = 'list.tpl'; $o = shown(str_replace('list', 'mail', $page), ['q' => $_GET['q']]); keep($o);", ""},
		"one of two names":           {"$page = $_GET['a'] ? 'list.tpl' : 'mail.tpl'; $o = shown($page, ['q' => $_GET['q']]); keep($o);", ""},
		"a key out of a call":        {"$o = shown(key_of('list'), ['q' => $_GET['q']]); keep($o);", ""},
		"a call with other values":   {"$o = shown(logged('list.tpl', $x), ['q' => $_GET['q']]); keep($o);", ""},
		"the text of the call first": {"$page = 'mail.tpl'; $o = shown('list.tpl', $page, ['q' => $_GET['q']]); keep($o);", "shown('list.tpl', $page, ['q' => $_GET['q']]) | web/list.tpl |"},
	} {
		for _, pkg := range []string{"Smarty", "Made\\Up"} {
			got, uses := pageCallTexts(t, map[string]string{"web/list.tpl": "<p>{$q} {$n}</p>", "web/mail.tpl": "<p>{$q}</p>",
				"s.php": "<?php\nuse " + pkg + "\\Pages;\nuse function " + pkg + "\\shown;\n" + tt.body + "\n"})
			if strings.Join(got, "\n") != tt.want {
				t.Errorf("%s/%s: %q, want %q", name, pkg, got, tt.want)
			}
			for _, u := range uses {
				if pageHeld(u) {
					t.Errorf("%s/%s: held", name, pkg)
				}
			}
		}
	}
}

// pageHeld reports a record that stays in Review because its page may have another value.
func pageHeld(u analysis.CandidateUse) bool {
	return slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool { return g.Kind == analysis.PageValueUnresolved })
}
