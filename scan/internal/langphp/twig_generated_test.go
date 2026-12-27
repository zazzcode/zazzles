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
	"{{ q }}", "{{- q -}}", "{{~ q ~}}", "{{ q|e }}", "{{ q|escape('html') }}", "{{ q|e('js') }}", "{{ q|upper }}", "{{ q|raw }}", "{{ q|raw -}}", "{{ q ? q : 'none' }}",
	"{{ lit }}", "{{ lit|raw }}", "{{ open }}", "{{ open|raw }}", "{{ open|raw -}}", "{{ open|e|raw }}", "{{ open|upper }}", "{{ ext|e }}", "{{ ext|e('js') }}",
	"{{ 'Title' }}", "{{ '<b>' }}", "{{ '</script>' }}", "{{ '#}' }}", "{{ path('home') }}", "{% autoescape false %}{{ open }}{{ q }}{% endautoescape %}",
	"{% autoescape 'js' %}{{ q }}{% endautoescape %}", "{% autoescape %}{{ lit }}{% endautoescape %}"}

var twigGeneratedUnread = []string{"{{ ext }}", "{{ ext|raw }}", "{{ ext|default('x') }}", "{{ mark(q) }}", "{{ open|upper|raw }}", "{{ ('<b>' ~ q)|raw }}", "{{ q|nl2br }}",
	`{{ '\x3cb>' }}`, `{{ "#{open}" }}`, "{{ q ? '<b>' : 'x' }}", "{{ _self.m('x') }}", "{% set v = _self.m('x') %}{{ v }}", "{{ 'a' # note\n }}", "{{ q + 1 }}",
	"{% if q %}<b>{% endif %}", "{% if q %}{{ q }}{% else %}<script>{% endif %}", "{% for i in rows %}{{ i }}{% endfor %}", "{% block b %}{{ q }}{% endblock %}",
	"{% include 'part.html.twig' %}", "{{ include('part.html.twig') }}", "{% extends 'part.html.twig' %}", "{% embed 'part.html.twig' %}{% endembed %}",
	"{% macro m(x) %}<script>{% endmacro %}", "{% set c %}<b>{% endset %}", "{% from 'part.html.twig' import m %}", "{% apply upper %}{{ q }}{% endapply %}", "{% widget %}"}

type twigGeneratedPage struct {
	text   string
	unread int // the offset of the first piece that is not read, or -1
}

func generateTwigPage(r *rand.Rand) twigGeneratedPage {
	page := twigGeneratedPage{unread: -1}
	for range 1 + r.Intn(7) {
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
	return page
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
			pages[i] = generateTwigPage(r)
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
		own := !strings.HasSuffix(u.Sink.Span.File, "part.html.twig")
		if own && (u.Sink.Span.EndByte > len(page.text) || page.text[at:u.Sink.Span.EndByte] != text) {
			problems = append(problems, "wrong span of "+text)
			continue
		}
		credit := u.XSS.Protection == "encoded" || u.XSS.Protection == "sanitized"
		if own && credit && page.unread >= 0 && at > page.unread {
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
	templates := map[string]string{"part.html.twig": "<i>{{ q }}</i>"}
	var body strings.Builder
	for i, page := range pages {
		templates[fmt.Sprintf("p%d.html.twig", i)] = page.text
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
