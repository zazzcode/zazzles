package langphp

import (
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

var twigGeneratedMarkup = []string{"<p>", "</p>", " ", "\n", "a", "<", "< ", "<script>", "</script>", "<scr", "ipt>", "<style>", "</style>",
	"<a title=\"", "\">", "<a href='", "'>", "<a href=\"/go/", "<a title=", "<a ", "<b onclick=\"", "<!--", "-->", "<title>", "</title>", "</ti", "tle>",
	"<textarea>", "</textarea>", "<svg>", "</svg>", "<select>", "</select>", "}}", "%}", "<script>var a={b:{c:1}};</script>"}

// After a piece of the first list the place of a field can be known. lit and
// open are strings of the render call, ext comes from code that is not read.
var twigGeneratedKnown = []string{"{# note #}", "{# </script> {{ q }} #}", "{#- note -#}", "{% set t = 'Page' %}", "{%- set lit = open ~%}", "{% set v = ext %}",
	"{{ q }}", "{{- q -}}", "{{~ q ~}}", "{{ q|e }}", "{{ q|escape('html') }}", "{{ q|e('js') }}", "{{ q|upper }}", "{{ q ? q : 'none' }}",
	"{{ lit }}", "{{ lit|raw }}", "{{ open }}", "{{ open|raw }}", "{{ open|raw -}}", "{{ open|e|raw }}", "{{ open|upper }}", "{{ ext|e }}", "{{ ext|e('js') }}",
	"{{ 'Title' }}", "{{ '<b>' }}", "{{ '</script>' }}", "{{ '#}' }}", "{{ path('home') }}", "{% autoescape false %}{{ open }}{% endautoescape %}",
	"{% autoescape 'js' %}{{ q }}{% endautoescape %}", "{% autoescape %}{{ lit }}{% endautoescape %}", "{{ q|nl2br }}", "{% macro m(x) %}<script>{% endmacro %}",
	"{{ encore_entry_script_tags('app') }}", "{{ encore_entry_link_tags('app')|raw }}", "{% with {lit: open} %}{% endwith %}", "{% with {a: 1} %}{{ lit|raw }}{% endwith %}",
	"<script>var a = {% if q %}1{% else %}2{% endif %};</script>", "<script>{% for i in rows %}a({{ loop.index }});{% endfor %}</script>", "{% for i in rows %}{{ loop.index }}{{ q }}{% endfor %}",
	"{% set c %}<b>{% endset %}", "{% from 'part.html.twig' import m %}",
	twigGeneratedOpeners[0], twigGeneratedOpeners[1], twigGeneratedOpeners[2], twigGeneratedOpeners[3]}

// Each of these can leave something open in plain text. In an attribute or in a
// script it can be harmless.
var twigGeneratedOpeners = []string{"{% if q %}<script>{% endif %}", "{% if q %}b{% else %}<a {% endif %}", "{% for i in rows %}<a title='{% endfor %}", "{% include 'open.html.twig' %}",
	"{{ include('open.html.twig') }}", "{% block o %}{% if q %}<!--{% endif %}{% endblock %}", "<script>{% if q %}</script>{% endif %}", "<script>{% for i in rows %}</script>{% endfor %}"}

// Each pair can stand around other pieces. Its body can run once, never or
// more often, so a body with a delimiter that it does not close loses the place.
var twigGeneratedBodies = [][2]string{{"{% if q %}", "{% endif %}"}, {"{% if q %}<b>x</b>{% else %}", "{% endif %}"}, {"{% for i in rows %}", "{% endfor %}"},
	{"{% for i in rows %}<li>", "</li>{% else %}none{% endfor %}"}, {"{% with %}", "{% endwith %}"}, {"{% block n %}", "{% endblock %}"}, {"{% apply spaceless %}", "{% endapply %}"}}

var twigGeneratedUnread = []string{"{{ q|raw }}", "{{ q|raw }}", "{{ q|raw -}}", "{% autoescape false %}{{ q }}{% endautoescape %}", "<script>{{ encore_entry_script_tags('app') }}",
	"{% with {...vars} %}{{ lit|raw }}{% endwith %}", "{% with vars %}{{ lit }}{% endwith %}", "{% with {a: 1} only %}{{ lit|raw }}{% endwith %}", "{% if lit = open %}{% endif %}{{ lit|raw }}", "{% set v = (lit = open) %}{{ lit|raw }}",
	"{{ ext }}", "{{ ext|raw }}", "{{ ext|default('x') }}", "{{ mark(q) }}", "{{ open|upper|raw }}", "{{ ('<b>' ~ q)|raw }}",
	`{{ '\x3cb>' }}`, `{{ "#{open}" }}`, "{{ q ? '<b>' : 'x' }}", "{{ _self.m('x') }}", "{% set v = _self.m('x') %}{{ v }}", "{{ 'a' # note\n }}", "{{ q + 1 }}",
	"{% for i in rows %}{{ i }}{% endfor %}", "{% if q %}b{% else %}{{ ext }}{% endif %}", "{% include name %}", "{% embed 'part.html.twig' %}{% endembed %}",
	"{% set v %}<b>{% endset %}{{ v }}", "{% apply upper %}<b>{% endapply %}", "{% widget %}", "{{ parent() }}", "{% block b %}<script>{% endblock %}{{ block('b') }}"}

type twigGeneratedPage struct {
	text   string
	unread int // the offset of the first piece that is not read, or -1
	parent string
	lost   bool // the parent has no known place for the block of the page
}

// twigGeneratedParents have a block body. The place of the block is known in
// the first two.
var twigGeneratedParents = []string{"<title>{% block title %}{% endblock %}</title><p>{% block body %}{{ ext|raw }}{% endblock %}</p><script>x</script>",
	"{% if q %}<p>x</p>{% endif %}{% include 'part.html.twig' %}{% block body %}{% endblock %}{{ ext|raw }}",
	"<script>{% block body %}{% endblock %}</script>", "{{ ext|raw }}{% block body %}{% endblock %}", "{% include 'open.html.twig' %}{% block body %}{% endblock %}",
	"<a {% block body %}{% endblock %}>", "{% if q %}<script>{% endif %}{% block body %}{% endblock %}", "<p>{% block other %}{% endblock %}", "{% block body %}{% endblock %}<script>{{ block('body') }}"}

func generateTwigPage(r *rand.Rand, number int) twigGeneratedPage {
	page := twigGeneratedPage{unread: -1}
	n := r.Intn(3 * len(twigGeneratedParents))
	if n >= len(twigGeneratedParents) {
		if r.Intn(5) == 0 {
			page.text, page.unread = twigGeneratedOpeners[r.Intn(len(twigGeneratedOpeners))], 0
		}
		page.fill(r, 0)
		return page
	}
	page.parent, page.lost = twigGeneratedParents[n], n > 1
	page.text = fmt.Sprintf("{%% extends 'b%d.html.twig' %%}{%% block body %%}", number)
	page.fill(r, 0)
	page.text += "{% endblock %}"
	return page
}

func (page *twigGeneratedPage) fill(r *rand.Rand, depth int) {
	for range 1 + r.Intn(7) {
		if depth < 2 && r.Intn(8) == 0 {
			body := twigGeneratedBodies[r.Intn(len(twigGeneratedBodies))]
			start, known := len(page.text), page.unread < 0
			page.text += body[0]
			page.fill(r, depth+1)
			page.text += body[1]
			if known && page.unread >= 0 && strings.HasPrefix(body[0], "{% for") {
				page.unread = start // the next run comes after it
			}
			continue
		}
		switch n := r.Intn(20); {
		case n < 9:
			page.text += twigGeneratedMarkup[r.Intn(len(twigGeneratedMarkup))]
		case n < 18:
			page.text += twigGeneratedKnown[r.Intn(len(twigGeneratedKnown))]
		default:
			if page.unread < 0 {
				page.unread = len(page.text)
			}
			page.text += twigGeneratedUnread[r.Intn(len(twigGeneratedUnread))]
		}
	}
	page.text += "{{ q }}"
}

// TestTwigGeneratedPages checks what must hold for any page, without Twig: no
// page stops the reader, each record has its request value and its tag, each
// raw output keeps its raw record, nothing after an unread piece is credited,
// and a page that one action renders twice has the paths of both renders.
func TestTwigGeneratedPages(t *testing.T) {
	const batches, size = 16, 50
	r := rand.New(rand.NewSource(785))
	credited, failed := 0, 0
	for range batches {
		pages := make([]twigGeneratedPage, size)
		for i := range pages {
			pages[i] = generateTwigPage(r, i)
		}
		uses := generatedTwigUses(t, pages)
		for i, page := range pages {
			first, second, both := uses[fmt.Sprintf("/a%d", i)], uses[fmt.Sprintf("/b%d", i)], uses[fmt.Sprintf("/c%d", i)]
			problems := append(generatedTwigProblems(page, first), generatedTwigProblems(page, second)...)
			problems = append(problems, repeatedTwigProblems(first, second, both)...)
			for _, u := range first {
				if u.XSS.Protection == "encoded" {
					credited++
				}
			}
			if len(problems) > 0 {
				if failed++; failed <= 5 {
					t.Errorf("%q: %s", page.text, strings.Join(problems, "; "))
				}
			}
		}
	}
	if failed > 0 || credited < batches*size/4 {
		t.Errorf("%d of %d pages fail, %d outputs credited", failed, batches*size, credited)
	}
}

func generatedTwigProblems(page twigGeneratedPage, uses []analysis.CandidateUse) (problems []string) {
	raw := 0
	for _, u := range uses {
		text, at := u.Sink.Text, u.Sink.Span.StartByte
		if len(u.Dependencies) == 0 || slices.ContainsFunc(u.Dependencies, func(d analysis.Dependency) bool { return !strings.HasPrefix(d.Source.Text, "$request->query->get(") }) {
			problems = append(problems, "no request value at "+text)
		}
		own := strings.HasPrefix(u.Sink.Span.File, "templates/p") && !strings.HasPrefix(u.Sink.Span.File, "templates/pa")
		if own && (u.Sink.Span.EndByte > len(page.text) || page.text[at:u.Sink.Span.EndByte] != text) {
			problems = append(problems, "wrong span of "+text)
			continue
		}
		credit := u.XSS.Protection == "encoded" || u.XSS.Protection == "sanitized"
		if own && credit && (page.lost || page.unread >= 0 && at > page.unread) {
			problems = append(problems, fmt.Sprintf("%s at %d is credited after an unread piece at %d", text, at, page.unread))
		}
		if strings.HasPrefix(text, "{{ q|raw ") {
			raw++
			if u.XSS.Protection != "raw" {
				problems = append(problems, text+" is not raw")
			}
		}
	}
	if want := strings.Count(page.text, "{{ q|raw "); raw != want {
		problems = append(problems, fmt.Sprintf("%d records for %d raw outputs", raw, want))
	}
	return problems
}

// repeatedTwigProblems compares the records of an action that renders a page
// twice with those of the two actions that render it once.
func repeatedTwigProblems(first, second, both []analysis.CandidateUse) (problems []string) {
	rank := []string{"encoded", "unknown", "raw"}
	if len(first) != len(second) || len(first) != len(both) {
		return []string{fmt.Sprintf("%d, %d and %d records", len(first), len(second), len(both))}
	}
	for i, u := range both {
		a, b := first[i].XSS, second[i].XSS
		var got, want []string
		for _, p := range u.XSS.Paths {
			got = append(got, p.OutputContext+" "+p.Protection)
		}
		for _, p := range append(slices.Clone(a.Paths), b.Paths...) {
			want = append(want, p.OutputContext+" "+p.Protection)
		}
		if !slices.Equal(got, want) {
			problems = append(problems, fmt.Sprintf("%s has the paths %q, want %q", u.Sink.Text, got, want))
		}
		weakest := a
		if slices.Index(rank, b.Protection) > slices.Index(rank, a.Protection) {
			weakest = b
		}
		if u.XSS.Protection != weakest.Protection || u.XSS.OutputContext != weakest.OutputContext || u.XSS.ProtectionReason != weakest.ProtectionReason {
			problems = append(problems, fmt.Sprintf("%s says %s %s for two renders, want %s %s", u.Sink.Text, u.XSS.OutputContext, u.XSS.Protection, weakest.OutputContext, weakest.Protection))
		}
	}
	return problems
}

// generatedTwigUses reads all pages in one application. The routes /a and /b
// render a page with another string each, and /c renders it with both.
func generatedTwigUses(t *testing.T, pages []twigGeneratedPage) map[string][]analysis.CandidateUse {
	t.Helper()
	templates := map[string]string{"/composer.json": twigEncoreComposer, "part.html.twig": "<i>{{ q }}</i>", "open.html.twig": "<b><script>"}
	var body strings.Builder
	for i, page := range pages {
		templates[fmt.Sprintf("p%d.html.twig", i)] = page.text
		templates[fmt.Sprintf("b%d.html.twig", i)] = page.parent
		render := func(method, lit, q string) string {
			return fmt.Sprintf("$this->%s('p%d.html.twig', ['lit'=>'%s','open'=>'<script>','ext'=>$this->svc->load(),'rows'=>$this->svc->rows(),'q'=>$request->query->get('%s')])", method, i, lit, q)
		}
		for _, route := range []struct{ name, code string }{
			{"a", "return " + render("render", "<p>", "q")}, {"b", "return " + render("render", "<script>", "r")},
			{"c", render("renderView", "<p>", "q") + "; return " + render("render", "<script>", "r")},
		} {
			fmt.Fprintf(&body, " #[Route('/%s%d')]\n public function %s%d(Request $request) { %s; }\n", route.name, i, route.name, i, route.code)
		}
	}
	r := twigPageReport(t, body.String(), templates)
	names, out := map[string]string{}, map[string][]analysis.CandidateUse{}
	for _, e := range r.Entries {
		names[e.ID] = e.Name[strings.Index(e.Name, "/"):]
	}
	for _, u := range twigUses(r) {
		if u.Sink.Kind == "template_output" {
			out[names[u.EntryID]] = append(out[names[u.EntryID]], u)
		}
	}
	return out
}
