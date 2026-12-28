package langphp

import "testing"

// TestTwigFieldAlone checks fields with nothing before them that is not read.
// The pages of the coverage fixtures have the same fields after a raw one.
func TestTwigFieldAlone(t *testing.T) {
	for _, tc := range []struct {
		name, template, protection, context string
		limit                               bool
	}{
		{"asset with a literal prefix", `<img src="{{ asset('uploads/' ~ q) }}">`, "encoded", "url", false},
		{"address with a literal prefix", `<a href="/go/{{ q }}">x</a>`, "encoded", "url", false},
		{"whole image address", `<img src="{{ q }}">`, "unknown", "url", false},
		{"script address", `<script src="/js/{{ q }}"></script>`, "unknown", "url", false},
		{"prefix without a delimiter", `<a href="java{{ q }}">x</a>`, "unknown", "url", false},
		{"other strategy", "{% autoescape 'js' %}<p>{{ q }}</p>{% endautoescape %}", "unknown", "html_text", true},
		{"quoted attribute", `<input value="{{ q }}">`, "encoded", "html_attribute", false},
		{"explicit escape, project without autoescaping", "{{ q|e }}", "encoded", "html_text", false},
		{"project without autoescaping", "{{ q }}", "raw", "html_text", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{"page.html.twig": tc.template}
			if tc.name == "project without autoescaping" || tc.name == "explicit escape, project without autoescaping" {
				files["/config/packages/twig.yaml"] = "twig:\n    autoescape: false\n"
			}
			uses := twigUses(twigPageReport(t, ` #[Route('/v0')]
 public function show(Request $request) { return $this->render('page.html.twig', ['q'=>$request->query->get('q')]); }`, files))
			if len(uses) != 1 {
				t.Fatalf("got %d records, want 1", len(uses))
			}
			if u := uses[0]; u.XSS.Protection != tc.protection || u.XSS.OutputContext != tc.context || hasSymfonyGap(u.Gaps, "render_protection_unresolved") != tc.limit || hasTwigGap(u) {
				t.Errorf("got %s in %s, want %s in %s: %+v", u.XSS.Protection, u.XSS.OutputContext, tc.protection, tc.context, u.Gaps)
			}
		})
	}
}
