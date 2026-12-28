package langphp

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

const twigEncoreComposer = `{"require":{"symfony/framework-bundle":"^6.4","symfony/webpack-encore-bundle":"^2.1"},"autoload":{"psr-4":{"App\\":"src/"}}}`

// checkTwigField checks the last record of {{ q }}: credited in text, or not.
func checkTwigField(t *testing.T, body string, files map[string]string, credited bool) {
	t.Helper()
	uses := slices.DeleteFunc(twigUses(twigPageReport(t, body, files)), func(u analysis.CandidateUse) bool { return u.Sink.Text != "{{ q }}" })
	if len(uses) != 1 {
		t.Fatalf("got %d records of q, want 1", len(uses))
	}
	want := analysis.XSSPath{Protection: "unknown", OutputContext: "unknown"}
	if credited {
		want = analysis.XSSPath{Protection: "encoded", OutputContext: "html_text"}
	}
	if u := uses[0]; u.XSS.Protection != want.Protection || u.XSS.OutputContext != want.OutputContext || hasTwigGap(u) == credited {
		t.Errorf("got %s in %s (limit %v), want %s in %s", u.XSS.Protection, u.XSS.OutputContext, hasTwigGap(u), want.Protection, want.OutputContext)
	}
}

const twigValueMembers = ` const H = '<script>';
 private $v; private static $s;
 public function __construct(private \Vendor\Api $api) {}
 private function pass($v) { return $v; }
 private function maybe($v) { if ($v) { return $this->api->html(); } return $v; }
 private function pair() { return [new Markup('<script>', 'UTF-8'), 1]; }
 private function fill(&$v) { $v = $this->api->html(); }
 #[Route('/v0')]
 public function show(Request $request, $slug) {
  $r = $request->query->get('r');
  $a = $request->query->has('a');
  $q = $request->query->get('q');
  `

// TestTwigValues checks {{ x }}{{ q }}. x counts as escaped for q only when the
// reader read every mention of it: anything else can make it a Twig\Markup
// object. The field of x keeps the credit of its own value (#819).
func TestTwigValues(t *testing.T) {
	for _, tc := range []struct {
		name, code string
		credited   bool
	}{
		{"request value", "$x = $r;", true},
		{"two request values", "$x = $a ? $r : $request->query->get('z');", true},
		{"default value that is text", "$x = $request->query->get('r', '<b>');", true},
		{"nothing but its sign", "$x = -$this->api->number();", true},
		{"value or null", "$x = $request->query->get('r') ?? null;", true},
		{"calculation", "$x = $r + 1;", true},
		{"minus", "$x = -$r;", true},
		{"request value or itself", "$x = $r ?: 'none';", true},
		{"changed request value", "$x = trim($r);", true},
		{"function of PHP", "$x = \\date('Y');", true},
		{"joined text", "$x = 'a' . $this->api->html() . $r;", true},
		{"text in quotes", `$x = "$r\n" . self::H;`, true},
		{"line in quotes", `$x = "$r\n";`, true},
		{"heredoc", "$x = <<<E\n<script>$r\nE;\n", true},
		{"cast to a string", "$x = (string) ($a ? $r : $this->api->html());", true},
		{"cast", "$x = (int) $r;", true},
		{"assigned in a branch", "if ($a) { $x = $r; }", true},
		{"element", "$d = ['x' => $r, 'y' => 1]; $x = $d['x'];", true},
		{"element of a list", "$d = [ // note\n $r]; $x = $d[0];", true},
		{"mentions that read", "$x = $r; if ($x) { $y = $x; } elseif ($x) { echo $x; } elseif (!$x) { echo \"$x\", $x . 'a'; } $z = [$x, (string) $x, $x ?: 1, isset($x), $q[$x]]; $w = []; $w[$x] = 1; $f = function () use ($x) { return $x; }; if ($a) { return $x; }", true},
		{"heredoc that reads", "$x = $r; $y = <<<E\n$x\nE;\n", true},

		{"other value", "$x = $this->api->html();", false},
		{"branch over an unread call", "$x = $this->api->html(); if ($a) { $x = $r; }", false},
		{"branch with an unread call", "$x = $r; if ($a) { $x = $this->api->html(); }", false},
		{"ternary", "$x = $a ? $r : $this->api->html();", false},
		{"ternary, first side", "$x = $a ? $this->api->html() : $r;", false},
		{"short ternary", "$x = $this->api->html() ?: $r;", false},
		{"array of an unread value", "$d = (array) $this->api->all(); $x = $d[0];", false},
		{"null coalescing, first side", "$x = $this->api->html() ?? $r;", false},
		{"null coalescing", "$x = $request->query->get('r') ?? $this->api->html();", false},
		{"match", "$x = match($a) { true => $r, default => $this->api->html() };", false},
		{"unread call with a string", "$x = $this->api->html('a');", false},
		{"unread function with a string", "$x = \\Vendor\\widget('a');", false},
		{"unread function with the name of one of PHP", "$x = \\Vendor\\trim('a');", false},
		{"unread static call with the value", "$x = \\Vendor\\Html::widget($r);", false},
		{"called by its name", "$x = call_user_func('widget');", false},
		{"function that restores an object", "$x = unserialize($r);", false},
		{"called from a variable", "$f = 'widget'; $x = $f('a');", false},
		{"rendered view", "$x = $this->renderView('part.html.twig');", false},
		{"markup object", "$x = $a ? $r : new Markup('<script>', 'UTF-8');", false},
		{"class constant", "$x = $a ? $r : self::H;", false},
		{"session", "$x = $request->getSession()->get('k');", false},
		{"session of PHP", "$x = $_SESSION['k'];", false},
		{"unread default value", "$x = $request->query->get('r', $this->api->html());", false},
		{"list with an unread part", "$d = [$r, $this->api->html()]; $x = $d[0];", false},
		{"spread", "$d = ['x' => $r, ...$this->api->all()]; $x = $d['x'];", false},
		{"property", "$this->v = $r; $x = $this->v;", false},
		{"values that depend on each other", "$x = $y; $y = $x;", false},

		// A mention that is not read. The reader does not see what most of them write.
		{"second assignment", "$x = $r; $x = $request->query->get('z');", false},
		{"destructuring", "$x = ''; if ($a) { [$x, $meta] = $this->api->pair(); }", false},
		{"destructuring of a project method", "$x = ''; [$x, $meta] = $this->pair();", false},
		{"destructuring with list", "$x = $r; list($x, $y) = $this->api->pair();", false},
		{"destructuring with a key", "$x = $r; ['x' => $x] = $this->api->pair();", false},
		{"destructuring in a try", "$x = null; try { [$x, $m] = $this->api->pair(); } catch (\\Exception $e) {}", false},
		{"swap", "$x = $r; $y = $this->api->html(); [$x, $y] = [$y, $x];", false},
		{"destructuring in a foreach", "$x = ''; foreach ($this->api->all() as ['html' => $x]) { break; }", false},
		{"list in a foreach", "$x = $r; foreach ($this->api->all() as [$x, $y]) {}", false},
		{"key of a foreach", "$x = $r; foreach ($this->api->all() as $x => $y) {}", false},
		{"value of a foreach", "$x = $r; foreach ([$r] as $x) {}", false},
		{"finally", "$x = ''; try { $y = $this->api->go(); } finally { $x = $this->api->html(); }", false},
		{"catch", "$x = ''; try { $y = $this->api->go(); } catch (\\Exception $x) {}", false},
		{"compound assignment", "$x = $r; $x .= $r;", false},
		{"assignment when null", "$x = $r; $x ??= $this->api->html();", false},
		{"assignment in an expression", "$x = $r; $a && $x = $this->api->html();", false},
		{"increment", "$x = $r; $x++;", false},
		{"reference", "$x = $r; $y = &$x; $y = $this->api->html();", false},
		{"reference in an array", "$x = $r; $y = [&$x]; $y[0] = $this->api->html();", false},
		{"other name by reference", "$y = $this->api->html(); $x = &$y;", false},
		{"argument of a method that takes a reference", "$x = $r; $this->fill($x);", false},
		{"argument of a method with the name of a function", "$x = $r; $this->api->trim($x);", false},
		{"argument of unread code", "$x = $r; $this->api->fill($x);", false},
		{"argument of a function", "$x = $r; settype($x, 'string');", false},
		{"global", "$x = $r; global $x;", false},
		{"static", "$x = $r; static $x;", false},
		{"unset", "$x = $r; unset($x);", false},
		{"closure with a reference", "$x = $r; $f = function () use (&$x) { $x = $this->api->html(); }; $f();", false},
		{"extract", "$x = $r; extract($this->api->all());", false},
		{"compact", "$x = $r; $y = compact('a');", false},
		{"name in a variable", "$x = $r; $n = 'x'; $$n = $this->api->html();", false},
		{"include", "$x = ''; include 'x.php';", false},
		{"include once", "$x = ''; include_once 'x.php';", false},
		{"require", "$x = ''; require 'x.php';", false},
		{"require once", "$x = ''; require_once 'x.php';", false},
		{"mention before the assignment", "static $x; $x = $r;", false},
		{"assignment that is no statement", "$y = $x = $r;", false},
		{"code in a text", "$x = $r; eval($this->api->code());", false},
		{"parameter", "$x = $slug;", false},
		{"written element", "$d = ['x' => $r]; $d['x'] = $this->api->html(); $x = $d['x'];", false},
		{"written nested element", "$d = ['a' => ['b' => $r]]; if ($a) { $d['a']['b'] = $this->api->html(); } $x = $d['a']['b'];", false},
		{"appended element", "$d = [$r]; $d[] = $this->api->html(); $x = $d[1];", false},
		{"added element", "$d = [$r]; array_push($d, $this->api->html()); $x = $d[1];", false},
		{"destructured element", "$d = ['x' => '']; [$d['x']] = $this->api->pair(); $x = $d['x'];", false},
		{"elements by reference", "$d = ['x' => $r]; foreach ($d as &$v) { $v = $this->api->html(); } $x = $d['x'];", false},
		{"walked elements", "$d = [$r]; array_walk($d, function (&$v) { $v = new Markup($v, 'UTF-8'); }); $x = $d[0];", false},
		{"merged arrays", "$d = array_merge(['x' => $r], ['x' => $this->api->html()]); $x = $d['x'];", false},
		{"replaced elements", "$d = array_replace_recursive(['p' => ['x' => '']], ['p' => ['x' => $this->api->html()]]); $x = $d['p']['x'];", false},
		{"nested element of a property", "$this->v = ['p' => ['b' => '']]; $this->v['p']['b'] = $this->api->html(); $x = $this->v['p']['b'];", false},
		{"destructured property", "$this->v = $r; [$this->v] = $this->api->all(); $x = $this->v;", false},

		// Ordinary forms that do not count, although the reader could follow them.
		{"value or a string", "$x = 'none'; if ($a) { $x = $r; }", false},
		{"method that was read", "$x = $this->pass($r);", false},
		{"method with an unread return", "$x = $this->maybe($r);", false},
		{"element beside an unread one", "$d = ['x' => $r, 'y' => $this->api->html()]; $x = $d['x'];", false},
		{"replaced text", "$x = str_replace('a', 'b', $r);", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkTwigField(t, twigValueMembers+tc.code+"\n  return $this->render('page.html.twig', ['q' => $request->query->get('q'), 'x' => $x]);\n }",
				map[string]string{"page.html.twig": "{{ x }}{{ q }}"}, tc.credited)
		})
	}
	t.Run("own credit", func(t *testing.T) {
		uses := twigUses(twigPageReport(t, twigValueMembers+"$x = $this->api->html(); if ($a) { $x = $r; }\n  return $this->render('page.html.twig', ['x' => $x]);\n }", map[string]string{"page.html.twig": "{{ x }}"}))
		if len(uses) != 1 || uses[0].XSS.Protection != "encoded" {
			t.Fatal("the field no longer has the credit of its own value; update the limit in the specification")
		}
	})
	t.Run("function of the project with the name of one of PHP", func(t *testing.T) {
		checkTwigField(t, twigValueMembers+"return $this->render('page.html.twig', ['q' => $q, 'x' => trim($r)]);\n }", map[string]string{"page.html.twig": "{{ x }}{{ q }}",
			"/src/functions.php": "<?php\nnamespace App\\Controller;\nfunction trim($v) { return new \\Twig\\Markup($v, 'UTF-8'); }"}, false)
	})
	t.Run("name of a method that is not read", func(t *testing.T) { // the reader takes $this->param() for an input
		body := strings.Replace(twigValueMembers, "#[Route('/v0')]", "", 1) + "return $this->render('page.html.twig', ['q' => $q, 'x' => $this->param('d')]);\n }"
		checkTwigField(t, body, map[string]string{"page.html.twig": "{{ x }}{{ q }}"}, false)
	})
}

// TestTwigRenderArrays checks the array of a render call. An element counts
// only when it stands in one array, in the call or in one assignment.
func TestTwigRenderArrays(t *testing.T) {
	const global = "twig:\n  globals:\n    x: 'site'\n    svc: '@App\\Site'\n"
	for _, tc := range []struct {
		name, code, array, page string
		credited                bool
	}{
		{"in the call", "", "['q' => $q, 'x' => $r, 'y' => $this->api->html()]", "{{ x }}{{ q }}", true},
		{"in one assignment", "$d = ['q' => $q, // note\n 'x' => $r, 'y' => $this->api->html()];", "$d", "{{ x }}{{ q }}", true},
		{"known text in one assignment", "$d = ['q' => $q, 'x' => '<p>'];", "$d", "{{ x|raw }}{{ q }}", true},
		{"names after a spread", "", "[...$this->api->all(), 'x' => $r, 'q' => $q]", "{{ x }}{{ q }}", true},
		{"list", "", "['q' => $q, 'o' => ['x' => $r]]", "{{ o.x }}{{ q }}", true},
		{"list that is walked", "", "['q' => $q, 'o' => $request->query->all('o')]", "{% for i in o %}{{ i }}{% endfor %}{{ q }}", true},
		{"global", "", "['q' => $q]", "{{ x }}{{ q }}", true},
		{"render value with the name of a global", "", "['q' => $q, 'x' => $r]", "{{ x }}{{ q }}", true},
		{"any value of the request in the template", "", "['q' => $q]", "{{ app.request.get('z') }}{{ q }}", true},
		{"payload of the request in the template", "", "['q' => $q]", "{{ app.request.getPayload().get('z') }}{{ q }}", true},
		{"value of the request in the template", "", "['q' => $q]", "{{ app.request.query.get('z', 'a') }}{{ q }}", true},

		{"other element", "", "['q' => $q, 'x' => $r, 'y' => $this->api->html()]", "{{ y }}{{ q }}", false},
		{"written element", "$d = ['q' => $q, 'x' => '']; if ($a) { $d['x'] = $this->api->html(); }", "$d", "{{ x }}{{ q }}", false},
		{"written element with another name", "$d = ['q' => $q, 'x' => $r]; $d['y'] = 1;", "$d", "{{ x }}{{ q }}", false},
		{"written nested element", "$d = ['q' => $q, 'o' => ['x' => '']]; if ($a) { $d['o']['x'] = $this->api->html(); }", "$d", "{{ o.x }}{{ q }}", false},
		{"merged with a name", "$d = ['q' => $q, 'x' => '']; $d = array_merge($d, ['x' => $this->api->html()]);", "$d", "{{ x }}{{ q }}", false},
		{"merged in the call", "", "array_merge(['q' => $q, 'x' => ''], ['x' => $this->api->html()])", "{{ x }}{{ q }}", false},
		{"merged in a method", "", "['q' => $q] + $this->api->all()", "{{ x }}{{ q }}", false},
		{"array or an unread one", "$d = $this->api->all(); if ($a) { $d = ['q' => $q, 'x' => $r]; }", "$d", "{{ x }}{{ q }}", false},
		{"names before a spread", "", "['q' => $q, 'x' => $r, ...$this->api->all()]", "{{ x }}{{ q }}", false},
		{"key with an escape sequence", "", `['q' => $q, 'x' => '<p>', "\x78" => '<script>']`, "{{ x|raw }}{{ q }}", false},
		{"text with a quoted quote", "", `['q' => $q, 'x' => '<a title=\'>']`, "{{ x|raw }}{{ q }}", false},
		{"text with an escape sequence", "", `['q' => $q, 'x' => "\x3cscript>"]`, "{{ x|raw }}{{ q }}", false},
		{"global before a spread", "", "[...$this->api->all(), 'q' => $q]", "{{ x }}{{ q }}", false},
		{"names before a computed one", "$k = $r;", "['q' => $q, 'x' => $r, $k => $this->api->html()]", "{{ x }}{{ q }}", false},
		{"given twice", "", "['q' => $q, 'x' => $r, 'x' => $this->api->html()]", "{{ x }}{{ q }}", false},
		{"list with an unread part", "", "['q' => $q, 'o' => ['x' => $r, 'y' => $this->api->html()]]", "{{ o.x }}{{ q }}", false},
		{"unread render value with the name of a global", "", "['q' => $q, 'x' => $this->api->html()]", "{{ x }}{{ q }}", false},
		{"global beside an unread array", "$d = $this->api->all(); $d['q'] = $q;", "$d", "{{ x }}{{ q }}", false},
		{"global that is a service", "", "['q' => $q]", "{{ svc }}{{ q }}", false},
		{"other value with the name app", "", "['q' => $q, 'app' => $this->api->html()]", "{{ app.request.query.get('z') }}{{ q }}", false},
		{"app beside an unread array", "$d = $this->api->all(); $d['q'] = $q;", "$d", "{{ app.request.query.get('z') }}{{ q }}", false},
		{"unread default value in the template", "", "['q' => $q, 'y' => $this->api->html()]", "{{ app.request.query.get('z', y) }}{{ q }}", false},
		{"session of the request", "", "['q' => $q]", "{{ app.request.getSession().get('z') }}{{ q }}", false},
		{"object of the request", "", "['q' => $q]", "{{ app.request.getSession() }}{{ q }}", false},
		{"message of the session", "", "['q' => $q]", "{{ app.flashes('n')|first }}{{ q }}", false},
		{"name that is not given", "", "['q' => $q]", "{{ y }}{{ q }}", false},
		// An array for two calls does not count: the first one gets it by a method.
		{"array for two render calls", "$d = ['q' => $q, 'x' => $r]; if ($a) { return $this->render('other.html.twig', $d); }", "$d", "{{ x }}{{ q }}", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkTwigField(t, twigValueMembers+tc.code+"\n  return $this->render('page.html.twig', "+tc.array+");\n }",
				map[string]string{"page.html.twig": tc.page, "other.html.twig": "", "/config/packages/twig.yaml": global}, tc.credited)
		})
	}
	t.Run("no array", func(t *testing.T) {
		checkTwigField(t, twigValueMembers+"return $this->render('page.html.twig');\n }",
			map[string]string{"page.html.twig": "{% set q = app.request.query.get('q') %}{{ x }}{{ q }}", "/config/packages/twig.yaml": global}, true)
	})
	t.Run("record of a value with the name of a global", func(t *testing.T) {
		uses := twigUses(twigPageReport(t, twigValueMembers+"return $this->render('page.html.twig', ['x' => $r]);\n }", map[string]string{"page.html.twig": "{{ x }}", "/config/packages/twig.yaml": global}))
		if len(uses) != 1 || uses[0].Sink.Text != "{{ x }}" || len(uses[0].Dependencies) != 1 {
			t.Fatalf("got %d records, want one of the render value", len(uses))
		}
	})
}

// TestTwigPHPLimits pins what the reader does not see. When one of these cases
// changes, change the limit in the specification too.
func TestTwigPHPLimits(t *testing.T) {
	t.Run("changed request object", func(t *testing.T) {
		checkTwigField(t, twigValueMembers+"$request->query->set('z', $this->api->html());\n  return $this->render('page.html.twig', ['q' => $q, 'x' => $request->query->get('z')]);\n }",
			map[string]string{"page.html.twig": "{{ x }}{{ q }}"}, true)
	})
	for _, name := range []string{"path", "url"} {
		// Twig does not escape the result when it is marked safe, and the base URL
		// and the host in it come from the request context, which is not read.
		t.Run("limit: address of the function "+name, func(t *testing.T) {
			checkTwigField(t, twigValueMembers+"return $this->render('page.html.twig', ['q' => $q]);\n }", map[string]string{"page.html.twig": "{{ " + name + "('home') }}{{ q }}"}, true)
		})
	}
	t.Run("page that a computed name includes in itself", func(t *testing.T) {
		checkTwigField(t, twigValueMembers+"return $this->render('page.html.twig', ['q' => $q, 'a' => $a, 'name' => 'page.html.twig']);\n }",
			map[string]string{"page.html.twig": "{{ q }}{% if a %}<script>{% include name with {a: false} %}</script>{% endif %}"}, true)
	})
	t.Run("template that a function of the project renders", func(t *testing.T) {
		checkTwigField(t, twigValueMembers+"return $this->render('page.html.twig', ['q' => $q]);\n }",
			map[string]string{"page.html.twig": "{% include 'part.html.twig' %}<script>{{ widget('part.html.twig') }}</script>", "part.html.twig": "{{ q }}"}, true)
	})
}

// TestTwigUnreadIncludes checks {{ q }} in part.html.twig, which the page first
// includes in plain text. It has a place only when every include of the render
// was read: each of the other forms can write it at a second place.
func TestTwigUnreadIncludes(t *testing.T) {
	for _, tc := range []struct {
		name, page string
		credited   bool
	}{
		{"nothing else", "", true},
		{"other template", "<script>{% include 'other.html.twig' %}</script>", true},
		{"other template by the function", "{{ include('other.html.twig') }}", true},
		{"the same template in text", "<b>{% include 'part.html.twig' %}</b>", true},
		{"own macros", "{% import _self as m %}{% from _self import n %}{% macro n() %}x{% endmacro %}", true},
		{"output that is not read", "{{ u|raw }}", true},
		{"source of a template", "{{ source('part.html.twig') }}", true},

		{"list", "<script>{% include ['part.html.twig'] %}</script>", false},
		{"condition", "<script>{% include a ? 'part.html.twig' : 'other.html.twig' %}</script>", false},
		{"variable", "<script>{% include name %}</script>", false},
		{"function with a list", "<script>{{ include(['part.html.twig']) }}</script>", false},
		{"function with a variable", "<script>{{ include(name) }}</script>", false},
		{"name of a namespace", "<script>{% include '@App/part.html.twig' %}</script>", false},
		{"name with an escape sequence", `<script>{% include 'p\x61rt.html.twig' %}</script>`, false},
		{"tag with parentheses", "<script>{% include('part.html.twig') %}</script>", false},
		{"unread include in another template", "{% include 'nested.html.twig' %}", false},
		{"use in another template", "{% include 'blocks.html.twig' %}", false},
		{"the same template in a script", "<script>{% include 'part.html.twig' %}</script>", false},
		{"function in a changed text", "<script>{{ include('part.html.twig')|upper }}</script>", false},
		{"function in an expression that is not read", "<script>{{ [1]|map(i => include('part.html.twig'))|join }}</script>", false},
		{"function in the names of a with", "{% with {v: include('part.html.twig')} %}<script>{{ v }}</script>{% endwith %}", false},
		{"function in a short block", "<script>{% block b include('part.html.twig') %}</script>", false},
		{"function in a string", `<script>{{ "#{include('part.html.twig')}" }}</script>`, false},
		{"captured", "{% set v %}{% include 'part.html.twig' %}{% endset %}<script>{{ v }}</script>", false},
		{"own macro", "{% macro n() %}{% include 'part.html.twig' %}{% endmacro %}<script>{{ _self.n() }}</script>", false},
		{"imported macros", "{% import 'macros.html.twig' as m %}<script>{{ m.n() }}</script>", false},
		{"macros by name", "{% from 'macros.html.twig' import n %}<script>{{ n() }}</script>", false},
		{"embed", "<script>{% embed 'part.html.twig' %}{% endembed %}</script>", false},
		{"use", "{% use 'macros.html.twig' %}", false},
		{"unknown tag", "<script>{% widget 'part.html.twig' %}</script>", false},
		{"tag that is not read to its end", "<script>{{ a # it's\n }}{% include 'part.html.twig' %}</script>", false},
		{"open tag", "{% if a %}<script>", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// A render that writes the template twice has one record with a path for each.
			checkTwigField(t, twigValueMembers+"return $this->render('page.html.twig', ['q' => $q, 'a' => $a, 'u' => $this->api->html(), 'name' => 'part.html.twig']);\n }",
				map[string]string{"page.html.twig": "{% include 'part.html.twig' %}" + tc.page, "part.html.twig": "{{ q }}", "other.html.twig": "x", "nested.html.twig": "<script>{% include name %}</script>", "blocks.html.twig": "{% use 'macros.html.twig' %}",
					"macros.html.twig": "{% macro n() %}{% include 'part.html.twig' %}{% endmacro %}"}, tc.credited)
		})
	}
	for _, tc := range []struct {
		name, page, base string
		credited         bool
	}{
		{"parent", "{% extends 'base.html.twig' %}{% block b %}{% include 'part.html.twig' %}{% endblock %}", "{% block b %}{% endblock %}", true},
		{"parent with an unread include", "{% extends 'base.html.twig' %}{% block b %}{% include 'part.html.twig' %}{% endblock %}", "{% block b %}{% endblock %}<script>{% include name %}</script>", false},
		{"replaced block with an unread include", "{% extends 'base.html.twig' %}{% block b %}{% include 'part.html.twig' %}{% endblock %}", "{% block b %}<script>{% include name %}{% endblock %}", false},
		{"parent that is not read", "{% include 'part.html.twig' %}{% include 'child.html.twig' %}", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkTwigField(t, twigValueMembers+"return $this->render('page.html.twig', ['q' => $q, 'name' => 'part.html.twig']);\n }",
				map[string]string{"page.html.twig": tc.page, "base.html.twig": tc.base, "part.html.twig": "{{ q }}", "child.html.twig": "{% extends name %}"}, tc.credited)
		})
	}
	// Only included templates lose their place, and a raw field stays raw.
	for name, tc := range map[string]struct{ page, sink, protection string }{
		"field of the page":                {"{{ q }}<script>{% include name %}</script>", "{{ q }}", "encoded"},
		"field of a block":                 {"{% block b %}{{ q }}{% endblock %}<script>{% include name %}</script>", "{{ q }}", "encoded"},
		"raw field":                        {"{% include 'raw.html.twig' %}<script>{% include name %}</script>", "{{ q|raw }}", "raw"},
		"page inside itself":               {"{{ q }}{% if a %}<script>{% include 'page.html.twig' with {a: false} %}</script>{% endif %}", "{{ q }}", "unknown"},
		"page inside another one":          {"{{ q }}{% include 'back.html.twig' %}", "{{ q }}", "unknown"},
		"page beside a template in itself": {"{{ q }}{% include 'tree.html.twig' %}", "{{ q }}", "encoded"},
	} {
		t.Run(name, func(t *testing.T) {
			uses := slices.DeleteFunc(twigUses(twigPageReport(t, twigValueMembers+"return $this->render('page.html.twig', ['q' => $q, 'a' => $a, 'name' => 'raw.html.twig']);\n }",
				map[string]string{"page.html.twig": tc.page, "raw.html.twig": "{{ q|raw }}", "back.html.twig": "<script>{% include 'page.html.twig' %}</script>", "tree.html.twig": "<i>{% include 'tree.html.twig' %}</i>"})),
				func(u analysis.CandidateUse) bool { return u.Sink.Text != tc.sink })
			if len(uses) != 1 || uses[0].XSS.Protection != tc.protection {
				t.Fatalf("got %d records, first %+v, want %s", len(uses), uses[0].XSS, tc.protection)
			}
		})
	}
}

// TestTwigExtensions checks {{ my(r) }}{{ q }} and the same with a filter. The
// result of the project's extension counts only when no option can say that it
// is markup, each option was read, and the method returns text.
func TestTwigExtensions(t *testing.T) {
	const same, options = "($x) { return $x; }", "($env, $x) { return $x; }"
	for _, tc := range []struct {
		name, arguments, method, more string
		credited                      bool
	}{
		{"no options", "'my', [$this, 'my']", same, "", true},
		{"empty options", "'my', [$this, 'my'], []", same, "", true},
		{"option without a meaning for markup", "'my', [$this, 'my'], ['needs_environment' => true]", options, "", true},
		{"two more options", "'my', [$this, 'my'], ['needs_charset' => false, 'needs_context' => true]", options, "", true},
		{"charset before the arguments", "'my', [$this, 'my'], ['needs_charset' => true]", "($charset, $x) { return $x; }", "", true},
		{"text of two parts", "'my', [$this, 'my']", "(/* note */ $x, $y = 1) { if ($x) { return $x; } return 'a' . $y; }", "", true},

		{"is_safe html", "'my', [$this, 'my'], ['is_safe' => ['html']]", same, "", false},
		{"is_safe all", "'my', [$this, 'my'], ['is_safe' => ['all']]", same, "", false},
		{"is_safe js", "'my', [$this, 'my'], ['is_safe' => ['js']]", same, "", false},
		{"class constant", "'my', [$this, 'my'], self::SAFE", same, "", false},
		{"class constant as the strategies", "'my', [$this, 'my'], ['is_safe' => self::S]", same, "", false},
		{"class constant as another value", "'my', [$this, 'my'], ['needs_environment' => self::S]", same, "", false},
		{"class constant as a key", "'my', [$this, 'my'], [self::K => ['html']]", same, "", false},
		{"is_safe_callback", "'my', [$this, 'my'], ['is_safe_callback' => [$this, 'cb']]", same, "", false},
		{"pre_escape", "'my', [$this, 'my'], ['pre_escape' => 'html']", same, "", false},
		{"preserves_safety", "'my', [$this, 'my'], ['preserves_safety' => ['html']]", same, "", false},
		{"named argument", "'my', [$this, 'my'], options: ['is_safe' => ['html']]", same, "", false},
		{"property", "'my', [$this, 'my'], $this->o", same, "", false},
		{"sum of arrays", "'my', [$this, 'my'], ['is_safe' => ['html']] + []", same, "", false},
		{"spread of an array", "'my', [$this, 'my'], [...self::SAFE]", same, "", false},
		{"spread of the arguments", "'my', [$this, 'my'], ...self::SAFE", same, "", false},
		{"option that is not known", "'my', [$this, 'my'], ['is_variadic' => true]", same, "", false},
		{"safe after another option", "'my', [$this, 'my'], ['is_safe' => ['html'], 'needs_charset' => false]", same, "", false},

		{"returns markup", "'my', [$this, 'my']", "($x) { return new Markup($x, 'UTF-8'); }", "", false},
		{"can return markup", "'my', [$this, 'my']", "($x) { if (!$x) { return $x; } return new Markup($x, 'UTF-8'); }", "", false},
		{"writes markup by destructuring", "'my', [$this, 'my']", "($x) { [$x] = $this->load(); return $x; }", "", false},
		{"argument by reference", "'my', [$this, 'my']", "(&$x) { return $x; }", "", false},
		{"other argument", "'my', [$this, 'my']", "($y, $x = null) { return $x; }", "", false},
		{"generator", "'my', [$this, 'my']", "($x) { yield $this->load(); return $x; }", "", false},
		{"no result", "'my', [$this, 'my']", "($x) { }", "", false},
		{"method of a package", "'my', [$this, 'other']", same, "", false},
		{"declared twice", "'my', [$this, 'my']", same, "class More { public function add($twig) { $twig->addFunction(new TwigFunction('my', 'x', self::S)); $twig->addFilter(new TwigFilter('my', 'x', self::S)); } }", false},
		{"other declaration without a name", "'my', [$this, 'my']", same, "class More { public function add($twig, $n) { $twig->addFunction(new TwigFunction($n, 'x')); $twig->addFilter(new TwigFilter($n, 'x')); } }", false},
	} {
		for form, page := range map[string]string{"function": "{{ my(r) }}{{ q }}", "filter": "{{ r|my }}{{ q }}"} {
			t.Run(tc.name+", "+form, func(t *testing.T) {
				extension := "<?php\nnamespace App\\Twig;\nuse Twig\\TwigFunction; use Twig\\TwigFilter; use Twig\\Markup;\nclass E extends \\Twig\\Extension\\AbstractExtension {\n const SAFE = ['is_safe' => ['html']]; const S = ['html']; const K = 'is_safe';\n" +
					" public function getFunctions(): array { return [new TwigFunction(" + tc.arguments + ")]; }\n public function getFilters(): array { return [new TwigFilter(" + tc.arguments + ")]; }\n public function my" + tc.method + "\n}\n" + tc.more
				checkTwigField(t, twigValueMembers+"return $this->render('page.html.twig', ['q' => $q, 'r' => $r]);\n }",
					map[string]string{"page.html.twig": page, "/src/Twig/E.php": extension}, tc.credited)
			})
		}
	}
	t.Run("option that is not is_safe", func(t *testing.T) { // the field itself keeps its credit, as before this change
		uses := twigUses(twigPageReport(t, twigValueMembers+"return $this->render('page.html.twig', ['r' => $r]);\n }", map[string]string{"page.html.twig": "{{ my(r) }}",
			"/src/Twig/E.php": "<?php\nnamespace App\\Twig;\nclass E extends \\Twig\\Extension\\AbstractExtension {\n public function getFunctions(): array { return [new \\Twig\\TwigFunction('my', [$this, 'my'], ['pre_escape' => 'html'])]; }\n public function my($x) { return $x; }\n}"}))
		if len(uses) != 1 || uses[0].XSS.Protection != "encoded" {
			t.Errorf("got %d records, want one that is encoded", len(uses))
		}
	})
	t.Run("unread argument", func(t *testing.T) {
		checkTwigField(t, twigValueMembers+"return $this->render('page.html.twig', ['q' => $q, 'r' => $this->api->html()]);\n }", map[string]string{"page.html.twig": "{{ my(r) }}{{ q }}",
			"/src/Twig/E.php": "<?php\nnamespace App\\Twig;\nclass E extends \\Twig\\Extension\\AbstractExtension {\n public function getFunctions(): array { return [new \\Twig\\TwigFunction('my', [$this, 'my'])]; }\n public function my($x) { return $x; }\n}"}, false)
	})
	t.Run("macro with the name", func(t *testing.T) {
		checkTwigField(t, twigValueMembers+"return $this->render('page.html.twig', ['q' => $q, 'r' => $r]);\n }", map[string]string{"page.html.twig": "{% from 'm.html.twig' import my %}{{ my(r) }}{{ q }}",
			"/src/Twig/E.php": "<?php\nnamespace App\\Twig;\nclass E extends \\Twig\\Extension\\AbstractExtension {\n public function getFunctions(): array { return [new \\Twig\\TwigFunction('my', [$this, 'my'])]; }\n public function my($x) { return $x; }\n}"}, false)
	})
}

// TestTwigURLPrefix checks {{ q }} in an address. Only text that is written for
// sure before the field, in the same attribute, fixes the scheme.
func TestTwigURLPrefix(t *testing.T) {
	for _, tc := range []struct{ name, page, protection string }{
		{"text", `<a href="/x/{{ q }}">`, "encoded"},
		{"text and a comment", `<a href="/x{# n #}/{{ q }}">`, "encoded"},
		{"text in the branch of the field", `<a href="{% if a %}/x/{{ q }}{% endif %}">`, "encoded"},
		{"text before a branch", `<a href="/x/{% if a %}y{% endif %}{{ q }}">`, "encoded"},
		{"text in a block", `<a href="{% block u %}/x/{% endblock %}{{ q }}">`, "encoded"},
		{"text after another attribute", `<a class="{{ r }}" href="/x/{{ q }}">`, "encoded"},
		{"text after a branch in another attribute", `<a class="{% if a %}b{% endif %}" href="/x/{{ q }}">`, "encoded"},
		{"second address", `<a href="{% if a %}y{% endif %}">a</a><a href="/x/{{ q }}">`, "encoded"},
		{"address in a loop", `{% for i in rows %}<a href="/x/{{ q }}">{% endfor %}`, "encoded"},
		{"string before the text", `<a href="{{ '/x' }}/{{ q }}">`, "encoded"},
		{"field before the text", `<a href="{{ r }}/{{ q }}">`, "encoded"}, // a limit, as before this change

		{"text in a branch", `<a href="{% if a %}/x/{% endif %}{{ q }}">`, "unknown"},
		{"text in the branch before", `<a href="{% if a %}/x/{% else %}{{ q }}{% endif %}">`, "unknown"},
		{"text in a loop", `<a href="{% for i in rows %}/x/{% endfor %}{{ q }}">`, "unknown"},
		{"text in a loop in a loop", `{% for j in rows %}<a href="{% for i in rows %}/x/{% endfor %}{{ q }}">{% endfor %}`, "unknown"},
		{"captured text", `<a href="{% set z %}/x/{% endset %}{{ q }}">`, "unknown"},
		{"text after a branch", `<a href="{% if a %}javascript:{% endif %}/x/{{ q }}">`, "unknown"},
		{"text after a branch with a path", `<a href="{% if a %}/x{% else %}javascript:{% endif %}/y/{{ q }}">`, "unknown"},
		{"text after a loop", `<a href="{% for i in rows %}{% set z %}/{% endset %}javascript:{% endfor %}/y/{{ q }}">`, "unknown"},
		{"text after a template", `<a href="{% include 'js.html.twig' %}/x/{{ q }}">`, "unknown"},
		{"text after a string with a scheme", `<a href="{{ 'javascript:' }}/x/{{ q }}">`, "unknown"},
		{"joined text after a branch", `<a href="{% if a %}/x{% else %}javascript:{% endif %}{{ '/x/' ~ q }}">`, "unknown"},
		{"no text", `<a href="{{ q }}">`, "raw"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			uses := slices.DeleteFunc(twigUses(twigPageReport(t, twigValueMembers+"return $this->render('page.html.twig', ['q' => $q, 'a' => $a, 'r' => $r, 'rows' => $request->query->all('i')]);\n }",
				map[string]string{"page.html.twig": tc.page, "js.html.twig": "javascript:"})), func(u analysis.CandidateUse) bool { return !strings.Contains(u.Sink.Text, "q }}") })
			if len(uses) != 1 || uses[0].XSS.Protection != tc.protection || uses[0].XSS.OutputContext != "url" {
				t.Fatalf("got %d records, first %+v, want %s", len(uses), uses[0].XSS, tc.protection)
			}
		})
	}
}

// TestTwigKnownNames checks that a name keeps its known text only while Twig
// gives it no other value. part.html.twig is {{ start }}{{ q }}.
func TestTwigKnownNames(t *testing.T) {
	for _, tc := range []struct {
		name, page string
		credited   bool
	}{
		{"with other names", "{% with {a: 1} %}{{ start|raw }}{{ q }}{% endwith %}", true},
		{"after a with", "{% with vars only %}<p>x</p>{% endwith %}{{ start|raw }}{{ q }}", true},
		{"comparison", "{% if start == sc or a <= 1 or a != 2 %}{% endif %}{{ start|raw }}{{ q }}", true},
		{"equals sign in a string", "{% if 'start = 1' %}{% endif %}{{ start|raw }}{{ q }}", true},
		{"arrow", "{% set z = [1]|map(start => 1) %}{{ start|raw }}{{ q }}", true},
		{"range", "{% for i in 1..5 %}{% endfor %}{{ start|raw }}{{ q }}", true},
		{"name changed by itself", "{% set r = r ~ 'a' %}{{ r }}{{ q }}", true},
		{"include with other names", "{% include 'part.html.twig' with {a: 1} %}", true},
		{"include that can be missing", "{% include 'part.html.twig' ignore missing only %}", true},

		{"with a spread", "{% with {...vars} %}{{ start|raw }}{{ q }}{% endwith %}", false},
		{"with a computed name", "{% with {(name): sc} %}{{ start|raw }}{{ q }}{% endwith %}", false},
		{"with a variable", "{% with vars %}{{ start|raw }}{{ q }}{% endwith %}", false},
		{"with a variable, escaped", "{% with vars %}{{ r }}{{ q }}{% endwith %}", false},
		{"with an escaped name", `{% with {'st\x61rt': sc} %}{{ start|raw }}{{ q }}{% endwith %}`, false},
		{"include with an escaped name", `{% include 'part.html.twig' with {'st\x61rt': more} %}`, false},
		{"include function with an escaped name", `{{ include('part.html.twig', {'st\x61rt': more}) }}`, false},
		{"with a changed list", "{% with {a: 1}|merge(vars) %}{{ start|raw }}{{ q }}{% endwith %}", false},
		{"only", "<script>{% with {a: 1} only %}{{ csc|raw }}{% endwith %}{{ q }}", false},
		{"assignment in a condition", "{% if start = sc %}{% endif %}{{ start|raw }}{{ q }}", false},
		{"assignment in an elseif", "{% if a %}{% elseif start = sc %}{% else %}{{ start|raw }}{{ q }}{% endif %}", false},
		{"assignment in a set", "{% set z = (start = sc) %}{{ start|raw }}{{ q }}", false},
		{"assignment in a with", "{% with {a: (start = sc)} %}{{ start|raw }}{{ q }}{% endwith %}", false},
		{"assignment in a for", "{% for i in [start = sc] %}{% endfor %}{{ start|raw }}{{ q }}", false},
		{"assignment later in a loop", "{% for i in rows %}{{ start|raw }}{{ q }}{% if start = sc %}{% endif %}{% endfor %}", false},
		{"destructuring", "{% if ({start} = vars) %}{% endif %}{{ start|raw }}{{ q }}", false},
		{"destructuring in a branch", "{% if a %}{% set {start} = vars %}{% endif %}{{ start|raw }}{{ q }}", false},
		{"assignment in a captured output", "{% set c %}{{ (start = sc)|e }}{% endset %}{{ start|raw }}{{ q }}", false},
		{"assignment in a captured string", "{% set c %}{{ \"#{start = sc}\" }}{% endset %}{{ start|raw }}{{ q }}", false},
		{"first name of a for", "{% for start, i in rows %}{{ start|raw }}{{ q }}{% endfor %}", false},
		{"with a list that is not read to its end", "{% with {a: 1..5, start: sc} %}{{ start|raw }}{{ q }}{% endwith %}", false},
		{"destructuring in a set", "{% set {start} = vars %}{{ start|raw }}{{ q }}", false},
		{"two names in a set", "{% set start, z = sc, 1 %}{{ start|raw }}{{ q }}", false},
		{"include with a variable", "{% include 'part.html.twig' with vars %}", false},
		{"include with an unread value", "{% include 'part.html.twig' with more %}", false},
		{"include function with an unread value", "{{ include('part.html.twig', more) }}", false},
		{"include with a spread", "{% include 'part.html.twig' with {...vars} %}", false},
		{"include function with a variable", "{{ include('part.html.twig', vars) }}", false},
		{"include that can be missing, with names", "{% include 'part.html.twig' ignore missing with vars %}", false},
		{"include in a with", "{% with vars %}{% include 'part.html.twig' %}{% endwith %}", false},
		{"assignment in the page of a parent", "{% extends 'base.html.twig' %}{% if start = sc %}{% endif %}", false},
		{"names of a with around a block", "{% extends 'wrap.html.twig' %}{% block body %}{{ start|raw }}{{ q }}{% endblock %}", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkTwigField(t, ` #[Route('/v0')]
 public function show(Request $request) {
  return $this->render('page.html.twig', ['q'=>$request->query->get('q'),'r'=>$request->query->get('r'),'start'=>'<p>','sc'=>'<script>','csc'=>'</script>','name'=>'start','more'=>$this->svc->load(),'vars'=>['start'=>'<script>'],'rows'=>$request->query->all('i')]);
 }`, map[string]string{"page.html.twig": tc.page, "part.html.twig": "{{ start }}{{ q }}", "base.html.twig": "{{ start|raw }}{{ q }}", "wrap.html.twig": "{% with vars %}{% block body %}{% endblock %}{% endwith %}"}, tc.credited)
		})
	}
}

// TestTwigMarkupFunctions checks a function of a package that returns markup.
func TestTwigMarkupFunctions(t *testing.T) {
	const tags = "{{ encore_entry_script_tags('app') }}"
	attribute := func(arguments string) string {
		return "use Twig\\Attribute\\AsTwigFunction;\nuse Twig\\Attribute\\AsTwigFilter;\nclass Extra { #[" + arguments + "] public function markup($x) { return '<script>'; } }"
	}
	for _, tc := range []struct {
		name, page, composer, extra string
		credited                    bool
	}{
		{"in text", "<p>x</p>" + tags + "{{ encore_entry_link_tags('app')|raw }}{{ q }}", twigEncoreComposer, "", true},
		{"without autoescaping", "{% autoescape false %}" + tags + "{% endautoescape %}{{ q }}", twigEncoreComposer, "", true},
		{"escaped", "<title>{{ encore_entry_link_tags('app')|e }}{{ q }}</title>", twigEncoreComposer, "", true},
		{"other function of the project", tags + "{{ q }}", twigEncoreComposer, attribute("AsTwigFunction('other')"), true},
		{"filter of the project with the name", tags + "{{ q }}", twigEncoreComposer, attribute("AsTwigFilter('encore_entry_script_tags')"), true},

		{"filter with the name", "{{ 'x'|encore_entry_script_tags }}{{ q }}", twigEncoreComposer, "", false},
		{"without the package", tags + "{{ q }}", "", "", false},
		{"in a script", "<script>" + tags + "{{ q }}</script>", twigEncoreComposer, "", false},
		{"in a title", "<title>" + tags + "{{ q }}</title>", twigEncoreComposer, "", false},
		{"in an attribute", `<a title="` + tags + `{{ q }}">`, twigEncoreComposer, "", false},
		{"in a tag", "<a " + tags + ">{{ q }}", twigEncoreComposer, "", false},
		{"with another strategy", "{% autoescape 'js' %}" + tags + "{% endautoescape %}{{ q }}", twigEncoreComposer, "", false},
		{"changed", "{{ encore_entry_script_tags('app')|upper }}{{ q }}", twigEncoreComposer, "", false},
		{"function that has no entry", "{{ importmap('app') }}{{ q }}", twigEncoreComposer, "", false},
		{"attribute of the project", tags + "{{ q }}", twigEncoreComposer, attribute("AsTwigFunction('encore_entry_script_tags')"), false},
		{"attribute with a name that is not read", tags + "{{ q }}", twigEncoreComposer, attribute("AsTwigFunction(isSafe: ['html'], name: 'encore_entry_script_tags')"), false},
		{"extension of the project", tags + "{{ q }}", twigEncoreComposer, "use Twig\\TwigFunction;\nuse Twig\\Extension\\AbstractExtension;\nclass Extra extends AbstractExtension {\n public function getFunctions(): array { return [new TwigFunction('encore_entry_script_tags', [$this, 'markup'], ['is_safe' => ['html']])]; }\n public function markup($x) { return '<script>'; } }", false},
		{"attribute with another first string", tags + "{{ q }}", twigEncoreComposer, attribute("AsTwigFunction(deprecatingPackage: 'x', name: 'encore_entry_script_tags')"), false},
		{"attribute with a named name", tags + "{{ q }}", twigEncoreComposer, attribute("AsTwigFunction(name: 'other')"), false},
		{"class derived from the one of Twig", tags + "{{ q }}", twigEncoreComposer, "class Own extends \\Twig\\TwigFunction {}\nclass Extra { public function add($twig) { $twig->addFunction(new Own('encore_entry_script_tags', 'markup')); } }", false},
		{"filter class derived from the one of Twig", tags + "{{ q }}", twigEncoreComposer, "class Own extends \\Twig\\TwigFilter {}", true},
		{"old class", tags + "{{ q }}", twigEncoreComposer, "class Extra { public function add($twig) { $twig->addFunction(new \\Twig_SimpleFunction('encore_entry_script_tags', 'markup')); } }", false},
		{"old filter class", "{{ q|upper }}{{ q }}", "", "class Extra { public function add($twig) { $twig->addFilter(new \\Twig_SimpleFilter('upper', 'markup')); } }", false},
		{"older class", tags + "{{ q }}", twigEncoreComposer, "class Extra { public function add($twig) { $twig->addFunction(new \\Twig_Function('encore_entry_script_tags', 'markup')); } }", false},
		{"older filter class", "{{ q|upper }}{{ q }}", "", "class Extra { public function add($twig) { $twig->addFilter(new \\Twig_Filter('upper', 'markup')); } }", false},
		{"joined name", tags + "{{ q }}", twigEncoreComposer, "class Extra { public function add($twig) { $twig->addFunction(new \\Twig\\TwigFunction('encore_' . 'entry_script_tags', 'markup')); } }", false},
		{"function that the project adds", tags + "{{ q }}", twigEncoreComposer, "use Twig\\TwigFunction;\nclass Extra { public function add($twig) { $twig->addFunction(new TwigFunction('encore_entry_script_tags', 'markup')); } }", false},
		{"built-in function that the project replaces", "{{ path('home') }}{{ q }}", "", attribute("AsTwigFunction('path')"), false},
		{"built-in filter that the project replaces", "{{ q|upper }}{{ q }}", "", attribute("AsTwigFilter('upper', isSafe: ['html'])"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{"page.html.twig": tc.page}
			if tc.composer != "" {
				files["/composer.json"] = tc.composer
			}
			if tc.extra != "" {
				files["/src/Twig/Extra.php"] = "<?php\nnamespace App\\Twig;\n" + strings.TrimSpace(tc.extra)
			}
			checkTwigField(t, ` #[Route('/v0')]
 public function show(Request $request) { return $this->render('page.html.twig', ['q'=>$request->query->get('q')]); }`, files, tc.credited)
		})
	}
}
