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

// TestTwigAlternatives checks {{ x }}{{ q }}. x counts as escaped for q only
// when each alternative of its value was read: one that was not can be a
// Twig\Markup object. The field of x keeps the credit of its own value (#819).
func TestTwigAlternatives(t *testing.T) {
	const members = ` const H = '<script>';
 public function __construct(private \Vendor\Api $api) {}
 private function pass($v) { return $v; }
 private function maybe($v) { if ($v) { return $this->api->html(); } return $v; }
 #[Route('/v0')]
 public function show(Request $request) {
  $r = $request->query->get('r');
  $a = $request->query->has('a');
  `
	for _, tc := range []struct {
		name, code string
		credited   bool
	}{
		{"request value", "$x = $r;", true},
		{"two request values", "$x = $a ? $r : $request->query->get('z');", true},
		{"request value or a string", "$x = 'none'; if ($a) { $x = $r; }", true},
		{"changed request value", "$x = trim($r);", true},
		{"helper that was read", "$x = $this->pass($r);", true},
		{"function of PHP", "$x = date('Y');", true},
		{"comment", "$x = (/* note */ $r);", true},
		{"joined text", "$x = 'a' . $this->api->html() . $r;", true},
		{"added text", "$x = $this->api->html(); $x .= $r;", true},
		{"text in quotes", `$x = "$r\n" . self::H;`, true},
		{"line in quotes", `$x = "$r\n";`, true},
		{"joined text on one side", "$x = 'a' . $this->api->html(); if ($a) { $x = $r; }", true},
		{"heredoc", "$x = <<<E\n<script>$r\nE;\n", true},
		{"cast to a string", "$x = (string) ($a ? $r : $this->api->html());", true},
		{"cast", "$x = (int) $r;", true},
		{"element beside an unread one", "$d = ['x' => $r, 'y' => $this->api->html()]; $x = $d['x'];", true},
		{"written element", "$d = ['y' => $this->api->html()]; $d['x'] = $r; $x = $d['x'];", true},
		{"appended element", "$d = ['x' => $r]; $d[] = $this->api->html(); $x = $d['x'];", true},
		{"element beside one without a key", "$d = [$this->api->html(), 'x' => $r]; $x = $d['x'];", true},
		{"list", "$x = $r; foreach ([$r, $request->query->get('z')] as $x) {}", true},

		{"branch over an unread call", "$x = $this->api->html(); if ($a) { $x = $r; }", false},
		{"branch with an unread call", "$x = $r; if ($a) { $x = $this->api->html(); }", false},
		{"else", "if ($a) { $x = $this->api->html(); } else { $x = $r; }", false},
		{"ternary", "$x = $a ? $r : $this->api->html();", false},
		{"null coalescing", "$x = $request->query->get('r') ?? $this->api->html();", false},
		{"match", "$x = match($a) { true => $r, default => $this->api->html() };", false},
		{"switch", "switch ($a) { case 1: $x = $r; break; default: $x = $this->api->html(); }", false},
		{"try", "try { $x = $this->api->html(); } catch (\\Exception $e) { $x = $r; }", false},
		{"helper with an unread return", "$x = $this->maybe($r);", false},
		{"unread call with a string", "$x = $this->api->html('a');", false},
		{"unread function with a string", "$x = \\Vendor\\widget('a');", false},
		{"unread static call with a string", "$x = \\Vendor\\Html::widget('a');", false},
		{"unread static call with the value", "$x = \\Vendor\\Html::widget($r);", false},
		{"called by its name", "$x = call_user_func('widget');", false},
		{"called from a variable", "$f = 'widget'; $x = $f('a');", false},
		{"rendered view", "$x = $a ? $r : $this->renderView('part.html.twig');", false},
		{"rendered view alone", "$x = $this->renderView('part.html.twig');", false},
		{"value with a limit", "$x = $r; " + strings.Repeat("$x = $x; ", 50), false},
		{"markup object", "$x = $a ? $r : new Markup('<script>', 'UTF-8');", false},
		{"environment", "$x = getenv('BANNER'); if ($a) { $x = $r; }", false},
		{"class constant", "$x = $a ? $r : self::H;", false},
		{"session", "$x = $request->getSession()->get('k'); if ($a) { $x = $r; }", false},
		{"session alone", "$x = $_SESSION['k'];", false},
		{"any element", "$d = ['x' => $r, 'y' => $this->api->html()]; $x = $d[$request->query->get('i')];", false},
		{"list with an unread call", "$x = $r; foreach ([$r, $this->api->html()] as $x) {}", false},
		{"unread array", "$d = $this->api->all(); if ($a) { $d = ['x' => $r]; } $x = $d['x'];", false},
		{"element with a computed key", "$k = $r; $d = ['x' => $r, $k => $this->api->html()]; $x = $d['x'];", false},
		{"spread", "$d = ['x' => $r, ...$this->api->all()]; $x = $d['x'];", false},
		{"spread of a list with an unread element", "$more = ['x' => $this->api->html()]; $d = ['x' => $r, ...$more]; $x = $d['x'];", false},
		{"property of an object or of an unread value", "$o = $this->api->all(); if ($a) { $o = new Box($r); } $x = $o->x;", false},
		{"written computed key", "$k = $r; $d = ['x' => $r]; $d[$k] = $this->api->html(); $x = $d['x'];", false},
		{"unread part of a property", "$o = new Box($r); if ($a) { $o->x = $this->api->html(); } $x = $o->x;", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkTwigField(t, members+tc.code+"\n  return $this->render('page.html.twig', ['q' => $request->query->get('q'), 'x' => $x]);\n }",
				map[string]string{"page.html.twig": "{{ x }}{{ q }}", "/src/Controller/Box.php": "<?php\nnamespace App\\Controller;\nclass Box { public $x; public function __construct($x) { $this->x = $x; } }"}, tc.credited)
		})
	}
	// The whole array of a render call.
	for _, tc := range []struct {
		name, code string
		credited   bool
	}{
		{"array", "$d = ['q' => $request->query->get('q'), 'x' => $r, 'y' => $this->api->html()];", true},
		{"array with written names", "$d = ['y' => $this->api->html()]; $d['q'] = $request->query->get('q'); $d['x'] = $r;", true},
		{"array or an unread one", "$d = $this->api->all(); if ($a) { $d = ['q' => $request->query->get('q'), 'x' => $r]; }", false},
		{"array with other names", "$d = ['q' => $request->query->get('q'), 'x' => $r] + $this->api->all();", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkTwigField(t, members+tc.code+"\n  return $this->render('page.html.twig', $d);\n }", map[string]string{"page.html.twig": "{{ x }}{{ q }}"}, tc.credited)
		})
	}
	for name, code := range map[string]string{"part of a list": "$o = ['x' => $r];", "part of an unread list": "$o = $this->api->all(); if ($a) { $o = ['x' => $r]; }"} {
		t.Run(name, func(t *testing.T) {
			checkTwigField(t, members+code+"\n  return $this->render('page.html.twig', ['q' => $request->query->get('q'), 'o' => $o]);\n }", map[string]string{"page.html.twig": "{{ o.x }}{{ q }}"}, name == "part of a list")
		})
	}
	t.Run("own credit", func(t *testing.T) {
		uses := twigUses(twigPageReport(t, members+"$x = $this->api->html(); if ($a) { $x = $r; }\n  return $this->render('page.html.twig', ['x' => $x]);\n }", map[string]string{"page.html.twig": "{{ x }}"}))
		if len(uses) != 1 || uses[0].XSS.Protection != "encoded" {
			t.Fatal("the field no longer has the credit of its own value; update the limit in the specification")
		}
	})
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
