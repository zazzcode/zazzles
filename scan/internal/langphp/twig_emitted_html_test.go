package langphp

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// twigPageReport reads an application with one controller. body has its members.
// A name of templates that starts with a slash is a file of the project.
func twigPageReport(t *testing.T, body string, templates map[string]string) *analysis.AnalysisReport {
	t.Helper()
	files := map[string]string{
		"composer.json": `{"require":{"symfony/framework-bundle":"^6.4"},"autoload":{"psr-4":{"App\\":"src/"}}}`,
		"src/Controller/Page.php": `<?php
namespace App\Controller;
use Symfony\Bundle\FrameworkBundle\Controller\AbstractController;
use Symfony\Component\HttpFoundation\Request;
use Symfony\Component\Routing\Attribute\Route;
use Twig\Markup;
class Page extends AbstractController {
` + body + "\n}\n",
	}
	for name, text := range templates {
		if file, ok := strings.CutPrefix(name, "/"); ok {
			files[file] = text
			continue
		}
		files["templates/"+name] = text
	}
	return phpAnalyze(t, phpFixture(t, files), "")
}

func twigUses(r *analysis.AnalysisReport) []analysis.CandidateUse {
	return slices.DeleteFunc(slices.Clone(r.Uses), func(u analysis.CandidateUse) bool { return u.XSS == nil })
}

func hasTwigGap(u analysis.CandidateUse) bool {
	return slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool {
		return g.Kind == "render_protection_unresolved" && g.Detail == twigUnplaced
	})
}

// TestTwigEmittedHTML checks the last field that has q, after what an earlier
// part of the page writes. Its request value and its span always stay.
func TestTwigEmittedHTML(t *testing.T) {
	const (
		script, tag, plain, unread = "'<script>'", "'<p>'", "'Page'", "$this->svc->load()"
		none                       = "unknown"
	)
	for _, tc := range []struct{ name, template, start, protection, context string }{
		// The issue and its controls.
		{"plain", "<p>{{ q }}</p>", plain, "encoded", "html_text"},
		{"script", "<script>{{ q }}</script>", plain, "unknown", "script"},
		{"opener", "{{ start|raw }}{{ q }}</script>", script, "unknown", "script"},
		{"escaped opener", "{{ start }}{{ q }}</script>", script, "encoded", "html_text"},
		{"plain prefix", "{{ start|raw }}{{ q }}", tag, "encoded", "html_text"},
		{"unread prefix", "{{ start|raw }}{{ q }}", unread, "unknown", none},
		{"js in opened script", "{{ start|raw }}'{{ q|e('js') }}'", script, "encoded", "script"},
		// Filter order.
		{"escape then raw before", "{{ start|escape|raw }}{{ q }}", script, "encoded", "html_text"},
		{"raw then escape before", "{{ start|raw|escape }}{{ q }}", script, "encoded", "html_text"},
		{"explicit html", "{{ start|escape('html')|raw }}{{ q }}", script, "encoded", "html_text"},
		{"unread, escaped", "{{ start|e }}{{ q }}", unread, "encoded", "html_text"},
		{"escaped close", "<script>{{ start|escape|raw }}{{ q }}", "'</script>'", "unknown", "script"},
		{"raw then escape", "{{ q|raw|escape }}", plain, "encoded", "html_text"},
		{"escape then raw", "{{ q|escape|raw }}", plain, "raw", "html_text"}, // as before this change
		{"raw", "{{ q|raw }}", plain, "raw", "html_text"},
		// A value that is not escaped although the engine escapes the output.
		{"unread, autoescaped", "{{ start }}{{ q }}", unread, "unknown", none},
		{"markup object", "{{ start }}{{ q }}", "new Markup('<script>', 'UTF-8')", "unknown", none},
		{"markup of a helper", "{{ start }}{{ q }}", "$this->mark('<script>')", "unknown", none},
		{"changed by code", "{{ start }}{{ q }}", "preg_replace('/a/', 'b', $named)", "unknown", none},
		{"macro result in a name", "{% set v = _self.m('x') %}{{ v }}{{ q }}", plain, "unknown", none},
		{"macro result in a map", "{% set v = {a: _self.m('x')} %}{{ v.a }}{{ q }}", plain, "unknown", none},
		// Strings in the template are written as they are.
		{"string opener", "{{ '<script>' }}{{ q }}", plain, "unknown", "script"},
		{"string", "{{ 'Title' }}{{ q }}", plain, "encoded", "html_text"},
		{"string before raw", "{{ 'Title' }}{{ q|raw }}", plain, "raw", "html_text"},
		{"unread before raw", "{{ start|raw }}{{ q|raw }}", unread, "raw", "html_text"},
		{"string branch", "{{ flag ? '<script>' : 'x' }}{{ q }}", plain, "unknown", none},
		{"plain branch", "{{ flag ? 'a' : 'b' }}{{ q }}", plain, "encoded", "html_text"},
		{"string with an escape", `{{ '\x3cscript>' }}{{ q }}`, plain, "unknown", none},
		{"interpolated string", `{{ "#{start}"|raw }}{{ q }}`, script, "unknown", none},
		{"transformed", "{{ start|reverse|raw }}{{ q }}", "'>tpircs<'", "unknown", none},
		{"transformed, escaped", "{{ start|reverse }}{{ q }}", "'>tpircs<'", "encoded", "html_text"},
		// An assignment writes nothing and replaces only its own name.
		{"other name set", "{% set title = 'Page' %}{{ start|escape|raw }}{{ q }}", script, "encoded", "html_text"},
		{"other name set, raw", "{% set title = 'Page' %}{{ start|raw }}{{ q }}", script, "unknown", "script"},
		{"other name set, unread", "{% set title = 'Page' %}{{ start|raw }}{{ q }}", unread, "unknown", none},
		{"name set", "{% set start = '<p>' %}{{ start|raw }}{{ q }}", script, "encoded", "html_text"},
		{"name set, escaped", "{% set v = '<script>' %}{{ v }}{{ q }}", plain, "encoded", "html_text"},
		{"name set to unread", "{% set start = load() %}{{ start|raw }}{{ q }}", tag, "unknown", none},
		{"captured", "{% set v %}<script>{% endset %}{{ v }}{{ q }}", plain, "unknown", none},
		// What a render array can hide.
		{"replaced by a spread", "{{ start|raw }}{{ q }}", "'<p>', ...$more", "unknown", none},
		{"given twice", "{{ start|raw }}{{ q }}", "'<p>', 'start' => $this->svc->load()", "unknown", none},
		// Attributes and split tags.
		{"quoted delimiter", `<button onclick="{{ start|raw }}{{ q }}">`, "'a > '", "unknown", "active_attribute"},
		{"quoted tag", `<input value="{{ start|raw }}{{ q }}">`, tag, "encoded", "html_attribute"},
		{"attribute opener", "{{ start|raw }}{{ q }}\">", `'<a title="'`, "encoded", "html_attribute"},
		{"address opener", "{{ start|raw }}/{{ q }}\">", `'<a href="'`, "unknown", "url"},
		{"address after an earlier field", `<a href="/{{ start|raw }}{{ q }}">`, `'"><iframe src="'`, "unknown", "url"},
		{"whole address", `{{ start|raw }}<a href="{{ q }}">x</a>`, unread, "raw", "url"},
		{"whole address in a script", `{{ start|raw }}<a href="{{ q }}">x</a>`, script, "raw", "url"},
		{"split end", "<script></scr{{ start|raw }}ure>{{ q }}", "'ipt'", "unknown", none},
		{"comment in a tag", "{{ start|raw }}{# note #}ipt>{{ q }}", "'<scr'", "unknown", none},
		{"comment", "{# <script> {{ q }} #}{{ q }}", plain, "encoded", "html_text"},
		// Whitespace markers need no rule of their own.
		{"tilde", "{{ start|raw }}{{~ q ~}}", script, "unknown", "script"},
		{"trimmed end", "<script></scr{{ start|raw -}}\nure>{{ q }}", "'ipt'", "unknown", none},
		{"trimmed start", "{{ start|raw -}}\nipt>{{ q }}", "'<scr'", "unknown", none},
		// The excerpt of the record shows the opener, or the place is not claimed.
		{"prior line", "{{ start|raw }}\n{{ q }}", script, "unknown", "script"},
		{"two openers", "{{ start|raw }}\n{{ '<b title=\"' }}\n{{ q }}", "'<title>'", "encoded", "html_attribute"},
		{"distant opener", "{{ start|raw }}\n" + strings.Repeat(" ", 1200) + "{{ q }}", script, "unknown", none},
		// Tags with a body. TestTwigLayout has more.
		{"branch", "{% if flag %}<script>{% endif %}{{ q }}", plain, "unknown", none},
		{"loop", "{% for i in rows %}<p>{{ q }}</p>{% endfor %}", plain, "encoded", "html_text"},
		{"block", "{% block body %}{{ q }}{% endblock %}", plain, "encoded", "html_text"},
		{"raw in a block", "{% block body %}{{ q|raw }}{% endblock %}", plain, "raw", "html_text"},
		{"unknown tag", "{% widget %}{{ q }}", plain, "unknown", none},
		{"line comment in a tag", "{{ 'a' # note\n }}{{ q }}", plain, "unknown", none},
		{"line comment in an assignment", "{% set v = 1 # note\n %}{{ q }}", plain, "unknown", none},
		{"tag without its end", "{{ q }}<p>{{ 'x'", plain, "encoded", "html_text"},
		{"autoescape off", "{% autoescape false %}{{ start }}{% endautoescape %}{{ q }}", script, "unknown", "script"},
		{"autoescape other", "{% autoescape 'js' %}{{ '<script>' }}{% endautoescape %}{{ q }}", plain, "unknown", none},
		// Templates in templates. part.html.twig is {{ q }}, wide.html.twig is <script>.
		{"child", "<p>{% include 'part.html.twig' %}</p>", plain, "encoded", "html_text"},
		{"child function", "<p>{{ include('part.html.twig') }}</p>", plain, "encoded", "html_text"},
		{"child after an opener", "{{ start|raw }}{% include 'part.html.twig' %}", script, "unknown", none},
		{"child after markup of a field", "{{ start|raw }}{% include 'part.html.twig' %}", tag, "encoded", "html_text"},
		{"child without the names", "{% include 'raw.html.twig' only %}", tag, "unknown", none},
		{"child function after an opener", "{{ start|raw }}{{ include('part.html.twig') }}", script, "unknown", none},
		{"child after unread", "{{ start|raw }}{% include 'part.html.twig' %}", unread, "unknown", none},
		{"child in a script", "<script>{% include 'part.html.twig' %}</script>", plain, "unknown", none},
		{"child in a name", "{% set v = include('part.html.twig') %}<script>{{ v|raw }}", plain, "unknown", none},
		{"name set in a child", "{% set v = include('names.html.twig') %}{{ start }}{{ q }}", unread, "unknown", none},
		{"after a child", "{% include 'wide.html.twig' %}{{ q }}", plain, "unknown", none},
		{"name set for a parent", "{% extends 'base.html.twig' %}{% set start = _self.m('x') %}", tag, "unknown", none},
		// A raw request value has its own record, and it can write anything.
		{"raw request value before", "{{ other|raw }}{{ q }}", plain, "unknown", none},
		{"raw request value from a variable", "{{ named|raw }}{{ q }}", plain, "unknown", none},
		{"raw request value before a raw one", "{{ other|raw }}{{ q|raw }}", plain, "raw", "html_text"},
		{"request value before", "{{ other }}{{ q }}", plain, "encoded", "html_text"},
		{"autoescape off with a tilde", "{% autoescape false %}{{ start }}{%~ endautoescape %}{{ q }}", tag, "encoded", "html_text"},
		{"request value in markup", "{{ ('<script>' ~ other)|raw }}{{ q }}", plain, "unknown", none},
		{"request value in markup of the code", "{{ built|raw }}{{ q }}", plain, "unknown", none},
		{"request value in a format", "{{ format|raw }}{{ q }}", plain, "unknown", none},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := twigPageReport(t, ` private function mark($x) { return new Markup($x, 'UTF-8'); }
 #[Route('/v0')]
 public function show(Request $request) {
  $named = $request->query->get('n');
  return $this->render('page.html.twig', ['q'=>$request->query->get('q'),'other'=>$request->query->get('o'),'named'=>$named,'built'=>'<script>'.$named,'format'=>sprintf('<script>%s',$named),'start'=>`+tc.start+`]);
 }`, map[string]string{"page.html.twig": tc.template, "part.html.twig": "{{ q }}", "wide.html.twig": "<script>", "raw.html.twig": "{{ start|raw }}{{ q }}", "names.html.twig": "{% set start = 'x' %}", "base.html.twig": "{{ start }}{{ q }}"})
			uses := slices.DeleteFunc(twigUses(r), func(u analysis.CandidateUse) bool { return !strings.Contains(u.Sink.Text, " q") })
			if len(uses) != 1 {
				t.Fatalf("got %d records of q, want 1", len(uses))
			}
			u := uses[0]
			if u.XSS.Protection != tc.protection || u.XSS.OutputContext != tc.context {
				t.Errorf("got %s in %s, want %s in %s", u.XSS.Protection, u.XSS.OutputContext, tc.protection, tc.context)
			}
			if len(u.Dependencies) != 1 || u.Dependencies[0].Source.Text != "$request->query->get('q')" {
				t.Error("the request value is lost")
			}
			if u.Sink.Span.File == "templates/page.html.twig" && tc.template[u.Sink.Span.StartByte:u.Sink.Span.EndByte] != u.Sink.Text {
				t.Error("wrong span")
			}
			if got := hasTwigGap(u); got != (tc.context == none) {
				t.Errorf("limit on the place: %v", got)
			}
			shown := slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool {
				return e.Kind == "render_markup_context" && strings.Contains(e.Text, "start|raw")
			})
			if (tc.name == "prior line" || tc.name == "two openers") && !shown {
				t.Error("the excerpt does not show the first field that opens markup")
			}
		})
	}
}

// TestTwigRepeatedRenderPlaces renders one page twice in one action. Each path
// keeps its own place, and the record speaks for the weakest one.
func TestTwigRepeatedRenderPlaces(t *testing.T) {
	for _, tc := range []struct{ name, template, first, second, protection, context string }{
		{"script second", "{{ start|raw }}{{ q }}", "'<p>'", "'<script>'", "unknown", "script"},
		{"script first", "{{ start|raw }}{{ q }}", "'<script>'", "'<p>'", "unknown", "script"},
		{"unread second", "{{ start|raw }}{{ q }}", "'<p>'", "$this->svc->load()", "unknown", "unknown"},
		{"unread first", "{{ start|raw }}{{ q }}", "$this->svc->load()", "'<p>'", "unknown", "unknown"},
		{"both plain", "{{ start|raw }}{{ q }}", "'<p>'", "'<b>'", "encoded", "html_text"},
		{"raw", "{{ start|raw }}{{ q|raw }}", "'<p>'", "$this->svc->load()", "raw", "html_text"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := twigPageReport(t, ` #[Route('/v0')]
 public function show(Request $request) {
  $this->renderView('page.html.twig', ['q'=>$request->query->get('q'),'start'=>`+tc.first+`]);
  return $this->render('page.html.twig', ['q'=>$request->query->get('r'),'start'=>`+tc.second+`]);
 }`, map[string]string{"page.html.twig": tc.template})
			uses := twigUses(r)
			if len(uses) != 1 || len(uses[0].XSS.Paths) != 2 || len(uses[0].Dependencies) != 2 {
				t.Fatalf("got %d records, want one with two paths", len(uses))
			}
			x := uses[0].XSS
			if x.Protection != tc.protection || x.OutputContext != tc.context {
				t.Errorf("got %s in %s, want %s in %s", x.Protection, x.OutputContext, tc.protection, tc.context)
			}
			if claims := strings.Contains(x.ProtectionReason, "uses encoding"); claims != (tc.protection == "encoded") {
				t.Errorf("the reason does not fit the record: %s", x.ProtectionReason)
			}
			for _, b := range uses[0].Completeness.Blockers {
				if strings.Contains(b.Detail, "uses encoding") {
					t.Errorf("a blocker cites successful encoding: %s", b.Detail)
				}
			}
			if tc.name == "script first" && (x.Paths[0].OutputContext != "script" || x.Paths[1] != (analysis.XSSPath{Dependency: 1, Protection: "encoded", OutputContext: "html_text"})) {
				t.Errorf("paths: %+v", x.Paths)
			}
		})
	}
}

// TestTwigUnplacedStoredValue checks a raw output of a value that was stored.
// Encoding before the write counts only in a known place.
func TestTwigUnplacedStoredValue(t *testing.T) {
	for _, tc := range []struct{ name, template, written, protection string }{
		{"encoded, known place", "{{ app.flashes('n')|first|raw }}", "htmlspecialchars($request->query->get('m'))", "encoded"},
		{"encoded, unread before", "{{ start|raw }}{{ app.flashes('n')|first|raw }}", "htmlspecialchars($request->query->get('m'))", "unknown"},
		{"raw, unread before", "{{ start|raw }}{{ app.flashes('n')|first|raw }}", "$request->query->get('m')", "raw"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := twigPageReport(t, ` #[Route('/v0')]
 public function show(Request $request) { return $this->render('page.html.twig', ['start'=>$this->svc->load()]); }
 #[Route('/v1')]
 public function keep(Request $request) { $this->addFlash('n', `+tc.written+`); return $this->redirect('/v0'); }`, map[string]string{"page.html.twig": tc.template})
			uses := twigUses(r)
			if len(uses) != 1 || uses[0].XSS.Protection != tc.protection || uses[0].XSS.OutputContext != "html_text" {
				t.Fatalf("got %d records, first %+v", len(uses), uses[0].XSS)
			}
		})
	}
}
