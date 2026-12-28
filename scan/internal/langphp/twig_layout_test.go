package langphp

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestTwigLayout checks the field {{ q }} of a page in bodies, blocks and
// templates. base.html.twig is the parent, top.html.twig the parent of that one.
func TestTwigLayout(t *testing.T) {
	const child = "{% extends 'base.html.twig' %}{% block body %}<p>{{ q }}</p>{% endblock %}"
	for _, tc := range []struct{ name, page, base, top, protection, context string }{
		// Branches and loops.
		{"branches", "{% if a %}<p>{{ q }}</p>{% elseif b %}<b>x</b>{% else %}y{% endif %}", "", "", "encoded", "html_text"},
		{"after branches", "{% if a %}<p>x</p>{% else %}<b>y</b>{% endif %}{{ q }}", "", "", "encoded", "html_text"},
		{"after an open branch", "{% if a %}<p>x</p>{% else %}<script>{% endif %}{{ q }}", "", "", "unknown", "unknown"},
		{"in the branch after an open one", "{% if a %}<script>{% else %}{{ q }}{% endif %}", "", "", "unknown", "unknown"},
		{"before the opener of a branch", "{% if a %}{{ q }}<script>{% endif %}", "", "", "encoded", "html_text"},
		{"branch in an attribute", `<a title="a {% if a %}b{% endif %} {{ q }}">`, "", "", "encoded", "html_attribute"},
		{"loop in an attribute", `<a title="{% for i in list %}{{ i }} {% endfor %}{{ q }}">`, "", "", "encoded", "html_attribute"},
		{"branch in a tag", `<option {% if a %}selected{% endif %}>{{ q }}`, "", "", "unknown", "unknown"},
		{"else of a loop", "{% for i in rows %}<p>x</p>{% else %}{{ q }}{% endfor %}", "", "", "encoded", "html_text"},
		{"after a loop with an else that opens", "{% for i in rows %}<p>x</p>{% else %}<script>{% endfor %}{{ q }}", "", "", "unknown", "unknown"},
		{"after a loop", "{% for i in rows %}<p>x</p>{% else %}none{% endfor %}{{ q }}", "", "", "encoded", "html_text"},
		{"loop that opens", "{% for i in rows %}<p>{{ q }}</p><script>{% endfor %}", "", "", "unknown", "unknown"},
		{"loop that closes what it opens in the next run", "{% for i in rows %}</script>{{ q }}<script>{% endfor %}", "", "", "unknown", "unknown"},
		{"loop over request values", "{% for i in list %}<i>{{ i }}</i>{% endfor %}{{ q }}", "", "", "encoded", "html_text"},
		{"loop with unread values", "{% for i in rows %}{{ i }}{% endfor %}{{ q }}", "", "", "unknown", "unknown"},
		{"name that a loop sets", "{% set v = '<p>' %}{% for i in rows %}{{ v|raw }}{% set v = '<script>' %}{% endfor %}{{ q }}", "", "", "unknown", "unknown"},
		{"name that a branch sets", "{% set v = '<p>' %}{% if a %}{% set v = '<script>' %}{% endif %}{{ v|raw }}{{ q }}", "", "", "unknown", "unknown"},
		{"name of a with", "{% set v = '<p>' %}{% with {v: '<script>'} %}{{ v|raw }}{% endwith %}{{ q }}", "", "", "unknown", "unknown"},
		{"methods of a string object", "{{ q|nl2br|u.truncate(5) }}{{ q }}", "", "", "encoded", "html_text"},
		{"with", "{% with {v: 1} %}<p>{{ q }}</p>{% endwith %}", "", "", "encoded", "html_text"},
		{"literal text", "{% verbatim %}<script>{{ x }}{% endverbatim %}{{ q }}", "", "", "unknown", "script"},
		{"literal text that ends in a string", "{% verbatim %}{{ '{% endverbatim %}{{ ext|raw }}{% verbatim %}' }}{% endverbatim %}{{ q }}", "", "", "unknown", "unknown"},
		{"captured name", "{% set v = '<p>' %}{% set v %}<script>{% endset %}{{ v|raw }}{{ q }}", "", "", "unknown", "unknown"},
		{"apply", "{% apply upper %}<p>{% endapply %}{{ q }}", "", "", "unknown", "unknown"},
		{"apply spaceless", "{% apply spaceless %}<p>{{ q }}</p> {% endapply %}", "", "", "encoded", "html_text"},
		{"loop with a drawing", "{% for i in rows %}<svg></svg>{{ q }}{% endfor %}", "", "", "encoded", "html_text"},
		{"after a branch with a drawing", "{% if a %}<svg></svg>{% endif %}{{ q }}", "", "", "encoded", "html_text"},
		{"definition of a macro", "{% macro m() %}<script>{% endmacro %}{{ q }}", "", "", "encoded", "html_text"},
		{"imported macro with a known name", "{% from 'base.html.twig' import path %}{{ path('x') }}{{ q }}", "", "", "unknown", "unknown"},
		{"tag without its end tag", "{% if a %}{{ q }}", "", "", "unknown", "unknown"},
		{"end tag of another tag", "{% if a %}{% endfor %}{{ q }}{% endif %}", "", "", "unknown", "unknown"},
		// A block starts where the parent has it.
		{"child", child, "<title>{% block title %}{% endblock %}</title>{% block body %}old{% endblock %}<p>", "", "encoded", "html_text"},
		{"child in a title", "{% extends 'base.html.twig' %}{% block body %}{{ q }}{% endblock %}", "<title>{% block body %}{% endblock %}</title>", "", "encoded", "html_text"},
		{"child in a script", child, "<script>{% block body %}{% endblock %}</script>", "", "unknown", "unknown"},
		{"child in an attribute", "{% extends 'base.html.twig' %}{% block body %}{{ q }}{% endblock %}", `<a href="{% block body %}{% endblock %}">`, "", "unknown", "unknown"},
		{"unread field before the block", child, "{{ ext|raw }}{% block body %}{% endblock %}", "", "unknown", "unknown"},
		{"unread field after the block", child, "{% block body %}{% endblock %}{{ ext|raw }}", "", "encoded", "html_text"},
		{"unread field in the old body", child, "{% block body %}{{ ext|raw }}{% endblock %}", "", "encoded", "html_text"},
		{"other block that opens", child + "{% block title %}<script>{% endblock %}", "{% block title %}{% endblock %}{% block body %}{% endblock %}", "", "unknown", "unknown"},
		{"other block that comes back", child + "{% block title %}<b>x</b>{% endblock %}", "{% block title %}{% endblock %}{% block body %}{% endblock %}", "", "encoded", "html_text"},
		{"block that the parent does not have", child, "<p></p>", "", "unknown", "unknown"},
		{"block at two places", child, "{% block body %}{% endblock %}<script>{{ block('body') }}", "", "unknown", "unknown"},
		{"included template in a block at two places", "{% extends 'base.html.twig' %}{% block body %}{% include 'top.html.twig' %}{% endblock %}", "{% block body %}{% endblock %}<script>{{ block('body') }}", "{{ q }}", "unknown", "unknown"},
		{"block inside itself", "{% block a %}{% block a %}{{ q }}{% block a %}{% endblock %}{% endblock %}{% endblock %}", "", "", "unknown", "unknown"},
		{"text outside the blocks", "{% extends 'base.html.twig' %}{{ q }}", "{% block body %}{% endblock %}", "", "unknown", "unknown"},
		{"short block", "{% extends 'base.html.twig' %}{% block title 'Page' %}{% block body %}{{ q }}{% endblock %}", "<title>{% block title %}{% endblock %}</title>{% block body %}{% endblock %}", "", "encoded", "html_text"},
		{"short block that opens", "{% extends 'base.html.twig' %}{% block title '<script>' %}{% block body %}{{ q }}{% endblock %}", "{% block title %}{% endblock %}{% block body %}{% endblock %}", "", "unknown", "unknown"},
		{"parent function", "{% extends 'base.html.twig' %}{% block body %}{{ parent() }}{{ q }}{% endblock %}", "{% block body %}<script>{% endblock %}", "", "unknown", "unknown"},
		{"body that parent() writes in a script", "{% extends 'base.html.twig' %}{% block body %}<script>{{ parent() }}{% endblock %}", "{% block body %}{{ q }}{% endblock %}", "", "unknown", "unknown"},
		{"name that the child sets", "{% extends 'base.html.twig' %}{% set start = '<script>' %}", "{{ start|raw }}{{ q }}", "", "unknown", "unknown"},
		{"name that the parent sets", "{% extends 'base.html.twig' %}{% block body %}{{ start|raw }}{{ q }}{% endblock %}", "{% set start = '<script>' %}{% block body %}{% endblock %}", "", "unknown", "unknown"},
		{"name of the render call in a parent", "{% extends 'base.html.twig' %}", "{{ start|raw }}{{ q }}", "", "encoded", "html_text"},
		{"name of a with around the block", "{% extends 'base.html.twig' %}{% block body %}{{ start|raw }}{{ q }}{% endblock %}", "{% with {start: '<script>'} %}{% block body %}{% endblock %}{% endwith %}", "", "unknown", "unknown"},
		{"name set after the block", "{% extends 'base.html.twig' %}{% block body %}{{ start|raw }}{{ q }}{% endblock %}{% set start = '<script>' %}", "{% block body %}{% endblock %}", "", "unknown", "unknown"},
		{"name set in the block", "{% extends 'base.html.twig' %}{% block body %}{% set v = '<p>' %}{{ v|raw }}{{ q }}{% endblock %}", "{% block body %}{% endblock %}", "", "encoded", "html_text"},
		{"parent in a body", "{% if a %}{% extends 'base.html.twig' %}{% endif %}", "{{ q }}", "", "unknown", "unknown"},
		{"computed parent", "{% extends name %}{% block body %}{{ q }}{% endblock %}", "", "", "unknown", "unknown"},
		{"parent that is not found", "{% extends 'gone.html.twig' %}{% block body %}{{ q }}{% endblock %}", "", "", "unknown", "unknown"},
		{"use", "{% extends 'base.html.twig' %}{% use 'top.html.twig' %}{% block body %}{{ q }}{% endblock %}", "{% block title %}{% endblock %}{% block body %}{% endblock %}", "{% block title %}<script>{% endblock %}", "unknown", "unknown"},
		{"embed", "{% embed 'base.html.twig' %}{% block body %}{{ q }}{% endblock %}{% endembed %}", "<script>{% block body %}{% endblock %}", "", "unknown", "unknown"},
		{"block of an embed", "{% extends 'base.html.twig' %}{% block title %}{% embed 'top.html.twig' %}{% block body %}{{ q }}{% endblock %}{% endembed %}{% endblock %}", "{% block body %}{% endblock %}{% block title %}{% endblock %}", "<script>{% block body %}{% endblock %}", "unknown", "unknown"},
		{"block in a text and in an attribute", "{% extends 'base.html.twig' %}{% block body %}<p title=\"{% block title %}{{ q }}{% endblock %}\">{% endblock %}", "{% block title %}{% endblock %}{% block body %}{% endblock %}", "", "unknown", "unknown"},
		{"name of the parent in an included template", "{% extends 'base.html.twig' %}{% block body %}{% include 'top.html.twig' %}{% endblock %}", "{% set start = _self.m('x') %}{% block body %}{% endblock %}", "{{ start }}{{ q }}", "unknown", "unknown"},
		{"captured block", "{% extends 'base.html.twig' %}{% set v %}{% block body %}{{ q }}{% endblock %}{% endset %}", "{% block body %}{% endblock %}", "", "unknown", "unknown"},
		{"grandparent", child, "{% extends 'top.html.twig' %}{% block main %}<i>{% block body %}{% endblock %}</i>{% endblock %}", "<b>{% block main %}{% endblock %}</b>", "encoded", "html_text"},
		{"grandparent with a script", child, "{% extends 'top.html.twig' %}{% block main %}{% block body %}{% endblock %}{% endblock %}", "<script>{% block main %}{% endblock %}", "unknown", "unknown"},
		{"included template that comes back", "{% include 'base.html.twig' %}{{ q }}", "<p>x</p>", "", "encoded", "html_text"},
		{"included template in a title that a field opens", "{{ '<title>' }}{% include 'base.html.twig' %}", "{{ q }}", "", "unknown", "unknown"},
		{"included template that opens", "{% include 'base.html.twig' %}{{ q }}", "<p><script>", "", "unknown", "unknown"},
		{"included template that is not found", "{% include 'gone.html.twig' %}{{ q }}", "", "", "unknown", "unknown"},
		{"escaped included template", "{{ include('base.html.twig')|upper }}{{ q }}", "<p>x</p>", "", "unknown", "unknown"},
		// The body of a script or a style that stays in it.
		{"branch in a script", "<script>var x = {% if a %}1{% else %}2{% endif %};</script><p>{{ q }}</p>", "", "", "encoded", "html_text"},
		{"loop in a script", "<script>{% for i in rows %}x.push({{ loop.index }});{% endfor %}</script><p>{{ q }}</p>", "", "", "encoded", "html_text"},
		{"branch in a style", "<style>{% if a %}p{color:red}{% endif %}</style>{{ q }}", "", "", "encoded", "html_text"},
		{"branch in a script of the parent", child, "<script>{% if a %}var x=1;{% endif %}</script>{% block body %}{% endblock %}", "", "encoded", "html_text"},
		{"branch that ends a script", "<script>{% if a %}</script>{% endif %}</script>{{ q }}", "", "", "unknown", "unknown"},
		{"branch that begins a comment in a script", "<script>{% if a %}<!--{% endif %}</script>{{ q }}", "", "", "unknown", "unknown"},
		{"branch that ends in a part of a tag", "<script>{% if a %}<{% endif %}/script>{{ q }}", "", "", "unknown", "unknown"},
		{"loop that ends a script", "<script>{% for i in rows %}</script>{% endfor %}{{ q }}", "", "", "unknown", "unknown"},
		{"branch in a noscript", "<noscript>{% if a %}<img src=\"x\"><!-- a -->{% endif %}</noscript>{{ q }}", "", "", "encoded", "html_text"},
		// The language gives the variable loop its numbers.
		{"numbers of a loop", "{% for i in rows %}<li>{{ loop.index }}{{ loop.index0 }}{{ loop.revindex }}{{ loop.revindex0 }}{{ loop.length }}{{ loop.first }}{{ loop.last }}</li>{{ q }}{% endfor %}", "", "", "encoded", "html_text"},
		{"numbers of a loop in a script", "<script>{% for i in rows %}{{ loop.index|raw }}{% endfor %}</script>{{ q }}", "", "", "encoded", "html_text"},
		{"other value of a loop", "{% for i in rows %}{{ loop.parent }}{{ q }}{% endfor %}", "", "", "unknown", "unknown"},
		{"loop itself", "{% for i in rows %}{{ loop }}{{ q }}{% endfor %}", "", "", "unknown", "unknown"},
		{"loop after the loop", "{% for i in rows %}{% endfor %}{{ loop.index }}{{ q }}", "", "", "unknown", "unknown"},
		{"other value with the name loop", "{% for i in rows %}{% set loop = {index: ext} %}{{ loop.index }}{{ q }}{% endfor %}", "", "", "unknown", "unknown"},
		{"index of another name", "{% for i in rows %}{{ ext.index }}{{ q }}{% endfor %}", "", "", "unknown", "unknown"},
		// Limits: these outputs are not read.
		{"field in a captured text", "{% set t %}<b>{{ q }}</b>{% endset %}{{ t }}", "", "", "unknown", "unknown"},
		{"calculation", "{{ 1 + 2 }}{{ q }}", "", "", "unknown", "unknown"},
		{"filter round", "{{ 3|round }}{{ q }}", "", "", "unknown", "unknown"},
		{"filter abs", "{{ 3|abs }}{{ q }}", "", "", "unknown", "unknown"},
		{"function max", "{{ max(1, 2) }}{{ q }}", "", "", "unknown", "unknown"},
		{"function random", "{{ random() }}{{ q }}", "", "", "unknown", "unknown"},
		{"function cycle", "{{ cycle(['a', 'b'], 1) }}{{ q }}", "", "", "unknown", "unknown"},
		{"name of the user", "{{ app.user.username }}{{ q }}", "", "", "unknown", "unknown"},
		{"tag trans", "{% trans %}Hello{% endtrans %}{{ q }}", "", "", "unknown", "unknown"},
		{"include as a tag with parentheses", "{%- include('base.html.twig') %}{{ q }}", "x", "", "unknown", "unknown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := twigPageReport(t, ` #[Route('/v0')]
 public function show(Request $request) {
  return $this->render('page.html.twig', ['q'=>$request->query->get('q'),'start'=>'<p>','rows'=>$this->svc->rows(),'list'=>$request->query->all('r'),'ext'=>$this->svc->load()]);
 }`, map[string]string{"page.html.twig": tc.page, "base.html.twig": tc.base, "top.html.twig": tc.top})
			uses := slices.DeleteFunc(twigUses(r), func(u analysis.CandidateUse) bool { return u.Sink.Text != "{{ q }}" })
			if len(uses) != 1 {
				t.Fatalf("got %d records of q, want 1", len(uses))
			}
			if u := uses[0]; u.XSS.Protection != tc.protection || u.XSS.OutputContext != tc.context || hasTwigGap(u) != (tc.context == "unknown") {
				t.Errorf("got %s in %s (limit %v), want %s in %s", u.XSS.Protection, u.XSS.OutputContext, hasTwigGap(u), tc.protection, tc.context)
			}
		})
	}
}

// TestTwigFieldAtTwoPlaces checks that a field that the walk reached at two
// places has none, also when it comes back to the first one.
func TestTwigFieldAtTwoPlaces(t *testing.T) {
	f := &twigField{}
	for i, before := range []string{"<p>", "<script>", "<p>"} {
		w := twigLayout{read: &twigRender{}}
		w.place.Text(before)
		if w.output(f); f.placed != (i == 0) {
			t.Errorf("after place %d: placed %v", i+1, f.placed)
		}
	}
}

// TestTwigBlockOfARender checks that a render of one block has no place: the
// text before the block is not written.
func TestTwigBlockOfARender(t *testing.T) {
	r := twigPageReport(t, ` #[Route('/v0')]
 public function show(Request $request) { return $this->renderBlock('page.html.twig', 'body', ['q'=>$request->query->get('q')]); }`,
		map[string]string{"page.html.twig": "<script>{% block title %}{% endblock %}</script>{% block body %}{{ q }}{% endblock %}"})
	if uses := twigUses(r); len(uses) != 1 || uses[0].XSS.Protection != "unknown" || !hasTwigGap(uses[0]) {
		t.Fatalf("got %d records", len(uses))
	}
}

// TestTwigNestedLoops checks that the time does not grow with the depth to the
// power of the runs of a body.
func TestTwigNestedLoops(t *testing.T) {
	const depth = 200
	for _, page := range []string{strings.Repeat("{% for i in rows %}<p>", depth) + "{{ q }}" + strings.Repeat("</p>{% endfor %}", depth),
		"<script>" + strings.Repeat("{% for i in rows %}a(", depth) + strings.Repeat(");{% endfor %}", depth) + "</script>{{ q }}"} {
		testTwigNestedLoops(t, page, depth)
	}
}

func testTwigNestedLoops(t *testing.T, page string, depth int) {
	t.Helper()
	start := time.Now()
	r := twigPageReport(t, ` #[Route('/v0')]
 public function show(Request $request) { return $this->render('page.html.twig', ['q'=>$request->query->get('q')]); }`, map[string]string{"page.html.twig": page})
	if uses := twigUses(r); len(uses) != 1 || uses[0].XSS.Protection != "encoded" {
		t.Fatalf("got %s", fmt.Sprint(len(uses)))
	}
	if took := time.Since(start); took > 20*time.Second {
		t.Errorf("%d loops took %s", depth, took)
	}
}
