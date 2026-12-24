package langphp

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// TestPageNamedElsewhere: the call does not name its page, and the one place that does is followed (parse/page_names.go).
func TestPageNamedElsewhere(t *testing.T) {
	const helper = "function at($n) { return __DIR__ . '/web/' . $n; } "
	for name, tt := range map[string]struct{ body, want string }{
		"a made function":            {"$list = Pages::make('list.tpl'); $o = $list(['q' => $_GET['q']]); keep($o);", "$list(['q' => $_GET['q']]) | web/list.tpl | s.php Pages::make('list.tpl')"},
		"named by a project helper":  {helper + "$list = Pages::make(at('list.tpl')); $o = $list(['q' => $_GET['q']]); keep($o);", "$list(['q' => $_GET['q']]) | web/list.tpl | s.php Pages::make(at('list.tpl'))"},
		"made from the source":       {"$list = Pages::make(file_get_contents(__DIR__ . '/web/list.tpl')); $o = $list(['q' => $_GET['q']]); keep($o);", "$list(['q' => $_GET['q']]) | web/list.tpl | s.php Pages::make(file_get_contents(__DIR__ . '/web/list.tpl'))"},
		"used two times":             {"$list = Pages::make('list.tpl'); $a = $list([]); $o = $list(['q' => $_GET['q']]); keep($o);", "$list(['q' => $_GET['q']]) | web/list.tpl | s.php Pages::make('list.tpl')"},
		"a name in a variable":       {"$page = 'list.tpl'; $o = shown($page, ['q' => $_GET['q']]); keep($o);", "shown($page, ['q' => $_GET['q']]) | web/list.tpl | s.php $page = 'list.tpl'"},
		"a helper in the call":       {helper + "$o = shown(at('list.tpl'), ['q' => $_GET['q']]); keep($o);", "shown(at('list.tpl'), ['q' => $_GET['q']]) | web/list.tpl |"},
		"read with an option":        {"$o = shown(file_get_contents('web/list.tpl', $x), ['q' => $_GET['q']]); keep($o);", "shown(file_get_contents('web/list.tpl', $x), ['q' => $_GET['q']]) | web/list.tpl |"},
		"two pages in a variable":    {"$list = Pages::make('list.tpl'); $list = Pages::make('mail.tpl'); $o = $list(['q' => $_GET['q']]); keep($o);", ""},
		"a text that is changed":     {"$page = 'list.tpl'; $page .= '.old'; $o = shown($page, ['q' => $_GET['q']]); keep($o);", ""},
		"another text made of it":    {"$page = 'list.tpl'; $o = shown(str_replace('list', 'mail', $page), ['q' => $_GET['q']]); keep($o);", ""},
		"one of two names":           {"$page = $_GET['a'] ? 'list.tpl' : 'mail.tpl'; $o = shown($page, ['q' => $_GET['q']]); keep($o);", ""},
		"a key out of a call":        {"$o = shown(key_of('list'), ['q' => $_GET['q']]); keep($o);", "shown(key_of('list'), ['q' => $_GET['q']]) | web/list.tpl |"},
		"another name in a call":     {"$o = shown(swap('list.tpl', 'mail'), ['q' => $_GET['q']]); keep($o);", ""},
		"or a fixed name":            {"$page = $base ?? 'list.tpl'; $o = shown($page, ['q' => $_GET['q']]); keep($o);", "shown($page, ['q' => $_GET['q']]) | web/list.tpl | s.php $page = $base ?? 'list.tpl'"},
		"or a fixed name, direct":    {"$o = shown($base ?? 'list.tpl', ['q' => $_GET['q']]); keep($o);", "shown($base ?? 'list.tpl', ['q' => $_GET['q']]) | web/list.tpl |"},
		"a key of the request":       {"$o = shown(pick(), ['q' => $_GET['q']], strtolower($_GET['mail.tpl'])); keep($o);", ""},
		"with a part of the request": {"$o = shown(pick(), ['q' => $_GET['q']], strtolower($_GET['v'] ?? 'mail.tpl')); keep($o);", ""},
		"or a fixed name, short":     {"$o = shown($base ?: 'list', ['q' => $_GET['q']]); keep($o);", "shown($base ?: 'list', ['q' => $_GET['q']]) | web/list.tpl |"},
		"one of two texts":           {"$o = shown($base ? 'mail.tpl' : 'list.tpl', ['q' => $_GET['q']]); keep($o);", ""},
		"beside another default":     {"$o = shown('list.tpl', ['q' => $_GET['q']], $base ?? 'mail.tpl'); keep($o);", "shown('list.tpl', ['q' => $_GET['q']], $base ?? 'mail.tpl') | web/list.tpl |"},
		"the request or a file":      {"$o = shown($_GET['v'] ?? 'list.tpl', ['q' => $_GET['q']]); keep($o);", "shown($_GET['v'] ?? 'list.tpl', ['q' => $_GET['q']]) | web/list.tpl |"},
		"of another function":        {"function setup() { $page = 'list.tpl'; return $page; } $o = shown($page, ['q' => $_GET['q']]); keep($o);", ""},
		"used by another call":       {"$page = 'list.tpl'; error_log($page); note($page); $o = shown($page, ['q' => $_GET['q']]); keep($o);", ""},
		"a constant":                 {"const PAGE = 'list.tpl'; $PAGE = 'mail.tpl'; $o = shown(PAGE, ['q' => $_GET['q']]); keep($o);", "shown(PAGE, ['q' => $_GET['q']]) | web/list.tpl | s.php PAGE = 'list.tpl'"},
		"a defined constant":         {"define('OTHER', 'PAGE'); define('PAGE', 'list.tpl'); $o = shown(PAGE, ['q' => $_GET['q']]); keep($o);", "shown(PAGE, ['q' => $_GET['q']]) | web/list.tpl | s.php 'list.tpl'"},
		"a constant of a class":      {"class A { const PAGE = 'list.tpl'; } $o = shown(PAGE, ['q' => $_GET['q']]); keep($o);", ""},
		"handed by reference":        {"$choose = function (&$p) { $p = 'mail.tpl'; }; $page = 'list.tpl'; $choose($page); $o = shown($page, ['q' => $_GET['q']]); keep($o);", ""},
		"set by a function":          {"$page = 'list.tpl'; function choose() { global $page; $page = 'mail.tpl'; } choose(); $o = shown($page, ['q' => $_GET['q']]); keep($o);", ""},
		"a second name of it":        {"$page = 'list.tpl'; $r = &$page; $r = 'mail.tpl'; $o = shown($page, ['q' => $_GET['q']]); keep($o);", ""},
		"a list that shares it":      {"$page = 'list.tpl'; $all = [&$page]; $all[0] = 'mail.tpl'; $o = shown($page, ['q' => $_GET['q']]); keep($o);", ""},
		"the key of a loop":          {"$page = 'list.tpl'; foreach (pages() as $page => $v) { $o = shown($page, ['q' => $_GET['q']]); keep($o); }", ""},
		"options after a constant":   {"$page = 'list.tpl'; $o = shown($page, ['layout' => 'mail.tpl', 'q' => $_GET['q']]); keep($o);", "shown($page, ['layout' => 'mail.tpl', 'q' => $_GET['q']]) | web/list.tpl | s.php $page = 'list.tpl'"},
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

// TestHelperOnTheWayIsShown: what a function does with the name is for the model to say, so its code is in the request.
func TestHelperOnTheWayIsShown(t *testing.T) {
	for _, body := range []string{"$o = shown(other('list.tpl'), ['q' => $_GET['q']]); keep($o);", "$list = Pages::make(other('list.tpl')); $o = $list(['q' => $_GET['q']]); keep($o);"} {
		_, uses := pageCallTexts(t, map[string]string{"web/list.tpl": "<p>{$q}</p>", "names.php": "<?php\nfunction other($n) { return str_replace('list', 'safe', $n); }\n",
			"s.php": "<?php\nuse Made\\Up\\Pages;\nuse function Made\\Up\\shown;\nrequire 'names.php';\n" + body + "\n"})
		if len(uses) != 1 || !strings.Contains(pageShown(uses[0], "helper_definition"), "str_replace('list', 'safe', $n)") || !strings.Contains(pageShown(uses[0], parse.PageNameCallKind), "other('list.tpl')") {
			t.Errorf("%s: %d records without the helper or its call", body, len(uses))
		}
	}
}

// TestNamedPageWithoutARoute: a function that no route calls is read when a constant or a variable names its page, and
// the function that makes the name is shown, although it was called outside.
func TestNamedPageWithoutARoute(t *testing.T) {
	for _, body := range []string{"const PAGE = 'list.tpl';\nfunction card($q) { return shown(PAGE, ['q' => $q]); }", "function card($q) { $page = 'list.tpl'; return shown($page, ['q' => $q]); }", "function themed($n) { return 'dark/' . $n; }\ndefine('PAGE', themed('list.tpl'));\nfunction card($q) { return shown(PAGE, ['q' => $q]); }",
		"require 'names.php';\ndefine('PAGE', named('list.tpl')); // not themed\nfunction card($q) { return shown(PAGE, ['q' => $q]); }"} {
		_, uses := pageCallTexts(t, map[string]string{"web/list.tpl": "<p>{$q}</p>", "names.php": "<?php\nfunction named($n) { return 'dark/' . $n; }\n", "s.php": "<?php\nuse function Made\\Up\\shown;\n" + body + "\n"})
		if len(uses) != 1 || strings.Contains(body, "themed") != strings.Contains(pageShown(uses[0], "helper_definition"), "'dark/'") {
			t.Errorf("%s: %d records, or not with the function on the way", body, len(uses))
		}
	}
}

// TestMadePageWithMarks: the page that a method made is found by the marks of its own.
func TestMadePageWithMarks(t *testing.T) {
	got, _ := pageCallTexts(t, map[string]string{"web/card.html": "<div><p>[[q]]</p></div>", "s.php": "<?php\nuse Made\\Up\\Pages;\n$list = Pages::load()->make('card'); $o = $list(['q' => $_GET['q']]); keep($o);\n"})
	if len(got) != 1 {
		t.Errorf("%q", got)
	}
}

// pageHeld reports a record that stays in Review because its page may have another value.
func pageHeld(u analysis.CandidateUse) bool {
	return slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool { return g.Kind == analysis.PageValueUnresolved })
}
