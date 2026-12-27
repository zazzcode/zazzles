package langphp

import (
	"strings"
	"testing"
)

func TestTwigEmittedHTML(t *testing.T) {
	const handler = `<?php
namespace App\Controller;
use Symfony\Bundle\FrameworkBundle\Controller\AbstractController;
use Symfony\Component\HttpFoundation\Request;
use Symfony\Component\Routing\Attribute\Route;
class Page extends AbstractController {
 #[Route('/v0')]
 public function show(Request $request) {
  $q = $request->query->get('q');
  return $this->render('page.html.twig', ['q'=>$q,'start'=>`
	for _, tc := range []struct{ name, template, start, protection, context string }{
		{"quoted delimiter", "<button onclick=\"{{ start|raw }}{{ q }}\">", "'a > '", "unknown", "unknown"},
		{"quoted tag", "<input value=\"{{ start|raw }}{{ q }}\">", "'<p>'", "unknown", "unknown"},
		{"explicit html", "{{ start|escape('html')|raw }}{{ q }}", "'<script>'", "encoded", "html_text"},
		{"tilde", "{{ start|raw }}{{~ q ~}}", "'<script>'", "unknown", "unknown"},
		{"prior line", "{{ start|raw }}\n{{ q }}", "'<script>'", "unknown", "script"},
		{"distant opener", "{{ start|raw }}\n" + strings.Repeat(" ", 1200) + "{{ q }}", "'<script>'", "unknown", "unknown"},
		{"unverified child", "{{ start|raw }}{% include 'part.html.twig' %}", "read()", "unknown", "unknown"},
		{"child", "{{ start|raw }}{% include 'part.html.twig' %}", "'<script>'", "unknown", "unknown"},
		{"include function", "{{ start|raw }}{{ include('part.html.twig') }}", "'<script>'", "unknown", "unknown"},
		{"plain", "<p>{{ q }}</p>", "''", "encoded", "html_text"},
		{"script", "<script>{{ q }}</script>", "''", "unknown", "script"},
		{"opener", "{{ start|raw }}{{ q }}</script>", "'<script>'", "unknown", "script"},
		{"escaped opener", "{{ start }}{{ q }}</script>", "'<script>'", "encoded", "html_text"},
		{"plain prefix", "{{ start|raw }}{{ q }}", "'<p>'", "encoded", "html_text"},
		{"changed prefix", "{{ start|raw }}{{ q }}", "read()", "unknown", "unknown"},
		{"conditional closer", "{{ start|raw }}{% if flag %}</script>{% endif %}{{ q }}", "'<script>'", "unknown", "unknown"},
		{"split end", "<script></scr{{ start|raw }}ure>{{ q }}", "'ipt'", "unknown", "unknown"},
		{"comment inside tag", "{{ start|raw }}{# note #}ipt>{{ q }}", "'<scr'", "unknown", "script"},
		{"transformed", "{{ start|reverse|raw }}{{ q }}", "'>tpircs<'", "unknown", "unknown"},
		{"unbound property", "<script>{{ start.missing|raw }}{{ q }}", "'</script>'", "unknown", "unknown"},
		{"unknown replacement", "{{ start|raw }}{{ q }}", "'<p>', ...$more", "unknown", "unknown"},
		{"trimmed end", "<script></scr{{ start|raw -}}\nure>{{ q }}", "'ipt'", "unknown", "unknown"},
		{"trimmed start", "{{ start|raw -}}\nipt>{{ q }}", "'<scr'", "unknown", "unknown"},
		{"explicit escape", "{{ q|escape|raw }}", "''", "encoded", "html_text"},
		{"raw then escape", "{{ q|raw|escape }}", "''", "encoded", "html_text"},
		{"raw", "{{ q|raw }}", "''", "raw", "html_text"},
		{"escaped close", "<script>{{ start|escape|raw }}{{ q }}", "'</script>'", "unknown", "script"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := phpAnalyze(t, phpFixture(t, map[string]string{
				"composer.json":           `{"require":{"symfony/framework-bundle":"^6.4"},"autoload":{"psr-4":{"App\\":"src/"}}}`,
				"src/Controller/Page.php": handler + tc.start + "]);\n }\n}\n", "templates/page.html.twig": tc.template, "templates/part.html.twig": "{{ q }}",
			}), "")
			count := 0
			for _, u := range r.Uses {
				if u.XSS == nil {
					continue
				}
				count++
				if u.XSS.Protection != tc.protection || u.XSS.OutputContext != tc.context {
					t.Errorf("got %s in %s, want %s in %s", u.XSS.Protection, u.XSS.OutputContext, tc.protection, tc.context)
				}
				sink := tc.template
				if strings.Contains(tc.template, "part.html.twig") {
					sink = "{{ q }}"
				}
				if tc.name == "prior line" {
					found := false
					for _, e := range u.Context {
						if e.Kind == "render_markup_context" && strings.Contains(e.Text, "start|raw") && e.Span.File == u.Sink.Span.File && e.Span.StartByte == 0 {
							found = true
						}
					}
					if !found {
						t.Error("missing earlier expression evidence")
					}
				}
				if len(u.Dependencies) != 1 || !strings.Contains(u.Dependencies[0].Source.Text, "q") || u.Sink.Span.StartByte != strings.LastIndex(sink, "{{") {
					t.Error("lost the field or its source location")
				}
				if tc.context == "unknown" {
					found := false
					for _, g := range u.Gaps {
						found = found || g.Kind == "render_protection_unresolved"
					}
					if !found {
						t.Error("missing limit on the preceding output")
					}
				}
			}
			if count != 1 {
				t.Errorf("got %d outputs", count)
			}
		})
	}
}
