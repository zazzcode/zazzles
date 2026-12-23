package langphp

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// A function that the project does not call and that returns markup with a value read from a
// request has a record. Each pair of a middleware and a helper differs in one thing.
func TestReturnedHTMLOfAFunction(t *testing.T) {
	const record = "xss unknown-framework-html-v1"
	for _, tc := range []struct {
		name, code string
		want       int
	}{
		{"method", `class Deny { public static function run($req, $next) { return '<b>' . $_GET['x'] . '</b>'; } } $app->add([Deny::class, 'run']);`, 1},
		{"in quotes", `function deny() { return "<b>{$_POST['x']}</b>"; }`, 1},
		{"variable", `function deny() { $h = '<b>' . $_GET['x']; return $h; }`, 1},
		{"format", `function deny() { return sprintf('<b>%s</b>', $_GET['x']); }`, 1},
		{"helper of the project in a variable", `function page($x) { return '<b>' . $x; } function deny() { $h = page($_GET['x']); return $h . '</b>'; }`, 1},
		{"closure", `$app->add(function ($req, $next) { return '<b>' . $_GET['x']; });`, 1},
		{"arrow function", `$app->add(fn ($req) => '<b>' . $req->get('x'));`, 1},
		{"request parameter", `function deny($request) { return '<b>' . $request->query('x'); }`, 1},
		{"parameter with a type", `function deny(ServerRequestInterface $r) { return '<b>' . $r->getAttribute('x'); }`, 1},
		{"request of an event", `function deny($event) { return '<b>' . $event->getRequest()->get('x'); }`, 1},
		{"request function", `function deny() { return '<b>' . request('x'); }`, 1},
		{"beside a dangerous call", `function deny() { exec($_GET['c']); return '<b>' . $_GET['x']; }`, 1},
		{"called and handed over", `function deny() { return '<b>' . $_GET['x']; } add_filter('a', 'deny'); $x = deny();`, 1},

		{"NO: helper with a parameter", `function badge($name) { return '<b>' . $name . '</b>'; }`, 0},
		{"NO: helper beside a request", `function badge($name) { log($_GET['x']); return '<b>' . $name . '</b>'; }`, 0},
		{"NO: request by itself", `function badge($request) { return '<b>' . $request; }`, 0},
		{"NO: field of a parameter", `function badge($item, $request) { return '<b>' . $item->name; }`, 0},
		{"NO: encoded", `function deny() { return '<b>' . htmlspecialchars($_GET['x']); }`, 0},
		{"NO: encoded beside a parameter", `function deny($name) { return '<b>' . $name . htmlspecialchars($_GET['x']); }`, 0},
		{"NO: number", `function deny() { return '<b>' . (int) $_GET['x']; }`, 0},
		{"NO: no markup", `function deny() { return 'no ' . $_GET['x']; }`, 0},
		{"NO: markup without a request value", `function deny() { $x = $_GET['x']; return '<b>no</b>'; }`, 0},
		{"NO: JSON", `function deny() { return json_encode(['h' => '<b>' . $_GET['x']]); }`, 0},
		{"NO: arguments of the program", `function usage() { return '<b>' . $_SERVER['argv'][0]; }`, 0},
		{"NO: only the project calls it", `function deny() { return '<b>' . $_GET['x']; } $x = deny();`, 0},
	} {
		got, uses := namedRecords(t, tc.code)
		n := 0
		for i, r := range got {
			if r == record {
				n++
				if !analysis.ReturnsUnreadText(uses[i]) || uses[i].XSS.Protection == "encoded" {
					t.Errorf("%s: %+v %s", tc.name, uses[i].Gaps, uses[i].XSS.Protection)
				}
			}
		}
		if n != tc.want {
			t.Errorf("%s: %d records, want %d: %v", tc.name, n, tc.want, got)
		}
	}
}

// A route has one record for the operation, without the limit of a returned text.
func TestReturnedHTMLOfARoute(t *testing.T) {
	got, uses := namedRecords(t, `function deny() { return '<b>' . $_GET['x']; } $app->get('/a', function ($r) { return deny() . '</b>'; });`)
	if !reflect.DeepEqual(got, []string{"xss unknown-framework-html-v1"}) || analysis.ReturnsUnreadText(uses[0]) {
		t.Errorf("%v", got)
	}
}

// A function that opens files and URLs asks SSRF for a value read from a request in front,
// as in a route. Another value has to be named like an address.
func TestURLOpenOfARequestValue(t *testing.T) {
	for code, want := range map[string]string{
		`function a() { return file_get_contents($_GET['u']); }`:                                                         "ssrf path_traversal",
		`function a() { return file_get_contents($_GET['u'] . '/x'); }`:                                                  "ssrf path_traversal",
		`function a($req) { return file_get_contents($req->query('u')); }`:                                               "ssrf path_traversal",
		`function a($u) { return file_get_contents($u); }`:                                                               "path_traversal",
		`function a($req) { return file_get_contents($req); }`:                                                           "path_traversal",
		`function a() { return file_get_contents('http://x/' . $_GET['u']); }`:                                           "",
		`function a() { return file_get_contents('/data/' . $_GET['u']); }`:                                              "path_traversal",
		`function a($dir) { return file_get_contents($dir . $_GET['u']); }`:                                              "path_traversal",
		`function a() { return file_get_contents($_FILES['f']['tmp_name']); }`:                                           "path_traversal",
		`function a($request) { return file_get_contents($request->file('f')->path()); }`:                                "path_traversal",
		`function a($CFG) { $cache_path = $CFG->item('c'); return fopen($cache_path . md5($_GET['uri']), 'rb'); }`:       "path_traversal",
		`function a($CFG) { $cache_path = $CFG->item('cache_path'); $uri = 1; return fopen($cache_path . $uri, 'rb'); }`: "path_traversal",
	} {
		got, _ := namedRecords(t, code)
		var kinds []string
		for _, r := range got {
			if kind, _, _ := strings.Cut(r, " "); kind != "xss" {
				kinds = append(kinds, kind)
			}
		}
		if text := strings.Join(kinds, " "); text != want {
			t.Errorf("%s: %q, want %q", code, text, want)
		}
	}
}

// Thousands of functions that return markup take no place of a function with a dangerous
// call, and helpers for markup are not started at all.
func TestReturnedHTMLAtTheLimit(t *testing.T) {
	var code, helpers strings.Builder
	code.WriteString("<?php\n")
	helpers.WriteString("<?php\nfunction r($request) {}\n")
	for i := range 2 * analysis.MaxFunctionEntries {
		fmt.Fprintf(&code, "function a%d() { return '<b>' . $_GET['x']; }\n", i)
		fmt.Fprintf(&helpers, "function h%d($name) { return '<b>' . $name; }\n", i)
	}
	code.WriteString("function z($x) { exec($x); }\n")
	r := phpAnalyze(t, phpFixture(t, map[string]string{"a.php": code.String()}), "")
	found := false
	for _, u := range r.Uses {
		found = found || u.Kind == "command_execution_candidate"
	}
	limit := false
	for _, g := range r.Gaps {
		limit = limit || g.Kind == "work_limit"
	}
	if !found || !limit || len(r.Entries) > analysis.MaxFunctionEntries+1 {
		t.Errorf("command found %v, limit said %v, %d entries", found, limit, len(r.Entries))
	}
	r = phpAnalyze(t, phpFixture(t, map[string]string{"a.php": helpers.String()}), "")
	if len(r.Uses) != 0 || len(r.Gaps) != 0 {
		t.Errorf("helpers: %d records, %+v", len(r.Uses), r.Gaps)
	}
}
