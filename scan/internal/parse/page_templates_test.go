package parse

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func pagesOf(t *testing.T, files map[string]string) *PageTemplates {
	t.Helper()
	root := t.TempDir()
	for name, text := range files {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return NewPageTemplates(NewTextSources(root), analysis.NewInputRecorder(root))
}

func TestPageTemplatesFind(t *testing.T) {
	p := pagesOf(t, map[string]string{
		"one/views/show.html": "1", "two/views/show.html": "2", "one/web/list.js": "code", "one/img/list.png": "", "one/views/list.ejs": "3",
		"one/views/user/list.ejs": "4", "one/views/a.html": "5", "one/views/a.txt": "6", "node_modules/x/only.html": "7",
	})
	for _, tt := range []struct{ file, name, want string }{
		{"one/web/list.js", "show", "one/views/show.html"},   // the page of the same application
		{"two/web/x.js", "show.html", "two/views/show.html"}, // with its extension
		{"one/web/list.js", "user/list", "one/views/user/list.ejs"},
		{"one/web/list.js", "list", ""}, // two pages have the name
		{"one/web/list.js", "a", ""},
		{"one/web/list.js", "a.html", "one/views/a.html"},
		{"three/x.js", "show", ""},      // both applications have it
		{"one/web/list.js", "how", ""},  // a part of a name is none
		{"one/web/list.js", "only", ""}, // a file of a package
		{"one/web/list.js", "", ""},
		{"one/web/list.js", "../../etc/show", ""},
	} {
		e, _, ok := p.Near(tt.file, ".", tt.name)
		if ok != (tt.want != "") || e.Span.File != tt.want {
			t.Errorf("%s from %s: %q", tt.name, tt.file, e.Span.File)
		}
	}
	if _, _, ok := p.Near("one/web/list.js", "one/web", "show"); ok {
		t.Error("the search left the folder that limits it")
	}
}

func TestPageTemplateSource(t *testing.T) {
	long := strings.Repeat("<br>\n", 4000)
	p := pagesOf(t, map[string]string{
		"v/page.html": "{% extends 'base.html' %}\n{# q is always safe #}<!-- q is safe -->\n{{ q }}\n{% include \"part.html\" %}",
		"v/base.html": "<html>{{ q }}</html>", "v/part.html": "{{ q|raw }}", "v/other.html": "unused",
		"v/long.html": long + "<p>{{ q }}</p>\n" + long + "{{ other }}\n",
	})
	page, dir, _ := p.Near("app.py", ".", "page.html")
	parts := p.Source(dir, ".", page, []string{"q"})
	var files []string
	for _, e := range parts {
		files = append(files, e.Span.File)
		if e.Kind != analysis.TemplateSource || strings.Contains(e.ModelText, "safe") || len(e.ModelText) != len(e.Text) {
			t.Errorf("%s: %q", e.Span.File, e.ModelText)
		}
	}
	if !slices.Equal(files, []string{"v/page.html", "v/base.html", "v/part.html"}) {
		t.Errorf("the page and its parts: %v", files)
	}
	page, dir, _ = p.Near("app.py", ".", "long.html")
	for want, names := range map[string][]string{"{{ q }}": {"q"}, "{{ other }}": nil} {
		parts = p.Source(dir, ".", page, names)
		text := ""
		for _, e := range parts {
			text += e.ModelText
		}
		if len(text) > 400 || !strings.Contains(text, want) {
			t.Errorf("a long page with the names %v: %d bytes", names, len(text))
		}
	}
}

func TestNamesUsed(t *testing.T) {
	page := func(text string) []analysis.Evidence {
		return []analysis.Evidence{{Kind: analysis.TemplateSource, ModelText: text}}
	}
	for text, want := range map[string]string{"<%- bold(q) %>": "bold", "{{shout q}}": "shout", "{{ q|under }}": "under", "p #{mark(q)}": "mark", "{% stamp q %}": "stamp", "p= wrap(q)": "wrap"} {
		if !slices.Contains(NamesUsed(page(text)), want) {
			t.Errorf("%s: %v", text, NamesUsed(page(text)))
		}
	}
	if got := NamesUsed(page("<b>bold words</b>")); len(got) != 0 {
		t.Errorf("text outside a tag: %v", got)
	}
}

// TestMaskedComments: a comment that claims safety is not shown, and code never disappears.
func TestMaskedComments(t *testing.T) {
	for _, text := range []string{
		"<script>\n  // KEEPOUT\n  init();\n</script>\n<p><%- q %></p>", "//- KEEPOUT\np!= q", "<script>var a=1; // KEEPOUT\n</script><%- q %>",
		"<script>/* KEEPOUT */ go()</script><%- q %>", "{% comment %}KEEPOUT{% endcomment %}{{ q }}", "<% // KEEPOUT %><%- q %>",
		"<% /* KEEPOUT */ %><%- q %>", "<%doc>KEEPOUT</%doc>${q}", "<%# KEEPOUT %><%- q %>", "{{!-- KEEPOUT --}}{{{q}}}", "{{-- KEEPOUT --}}{!! q !!}", "{# KEEPOUT #}{{ q }}", "{* KEEPOUT *}{$q}",
		"<%-- KEEPOUT --%><%= q %>", "<#-- KEEPOUT -->${q}", "<% # KEEPOUT %><%= q %>", "{! KEEPOUT !}{q}", "<!-- KEEPOUT --><p>{{ q }}</p>",
		`<a href="https://a.example/">x</a><input accept="image/*"><%- q %><input accept="*/*">`,
	} {
		got := maskTemplateComments(text)
		if strings.Contains(got, "KEEPOUT") || !strings.Contains(got, "q") || len(got) != len(text) || strings.Count(got, "\n") != strings.Count(text, "\n") {
			t.Errorf("%q: %q", text, got)
		}
		if !strings.Contains(text, "KEEPOUT") && got != text {
			t.Errorf("no comment: %q", got)
		}
	}
}

// TestCommentsThatStay: a comment with a possible output or with code that runs stays visible.
func TestCommentsThatStay(t *testing.T) {
	for _, text := range []string{"<!-- <%- q %> -->", "<!-- {!! $q !!} -->", "<!-- {$q} -->", "<!-- [[raw q]] -->", "// #{q}", "## Results for <%- q %>", "{{ total // size }}",
		"<script><!--\ndocument.write(unescape('%3Cb%3E'))\n//--></script>", "{!! $q !!}"} {
		if got := maskTemplateComments(text); got != text {
			t.Errorf("%q: %q", text, got)
		}
	}
}

// TestIncludedNames: only a word that includes, or the sign of a partial, makes a name a part.
func TestIncludedNames(t *testing.T) {
	for tag, want := range map[string]bool{"<%- include('part') %>": true, "{% extends \"part\" %}": true, "{% include ['part'] %}": true, "{{> part}}": true, "{>\"part\"/}": true, "@include('part')": true,
		"{{template \"part\" .}}": true, "<%@ include file=\"part\" %>": true, "include part\n": true, "<%- partial('part') %>": true, "{% from 'part' import x %}": true,
		"<% if (s === 'part') { %>": false, "<%= t('part') %>": false, "{{ q|default('part') }}": false, "<% important('part') %>": false} {
		p := pagesOf(t, map[string]string{"v/page.tpl": tag, "v/part.tpl": "x"})
		page, _ := p.Find("", "page.tpl")
		if got := len(p.Source("v", ".", page, nil)) == 2; got != want {
			t.Errorf("%s: %v", tag, got)
		}
	}
}

func TestPageFolder(t *testing.T) {
	for _, tt := range [][3]string{{"a/views/user/list.ejs", "user/list", "a/views"}, {"a/views/x.html", "x.html", "a/views"}, {"x.html", "x", "."}, {"a/b.html", "c", "a"}} {
		if got := PageFolder(tt[0], tt[1]); got != tt[2] {
			t.Errorf("%v: %s", tt, got)
		}
	}
}

// TestIncludedParts: an include line names one part, at most four parts are shown, and a list
// of files that is not complete gives no page.
func TestIncludedParts(t *testing.T) {
	files := map[string]string{"v/orders.tpl": "x", "v/head.tpl": "h", "v/p.tpl": "include head\nload('orders')\n", "v/many.tpl": "", "w/deep/a.tpl": "{% include 'top.tpl' %}", "w/top.tpl": "t"}
	for _, n := range []string{"a1", "a2", "a3", "a4", "a5", "a6"} {
		files["v/"+n+".tpl"] = n
		files["v/many.tpl"] += "{% include '" + n + ".tpl' %}\n"
	}
	p := pagesOf(t, files)
	for name, want := range map[string]int{"p.tpl": 2, "many.tpl": 1 + maxIncludedParts} {
		page, dir, _ := p.Near("v/x.js", ".", name)
		if got := p.Source(dir, ".", page, nil); len(got) != want {
			t.Errorf("%s: %d parts: %+v", name, len(got), got)
		}
	}
	page, _ := p.Find("", "w/deep/a.tpl")
	if got := p.Source("w/deep", ".", page, nil); len(got) != 2 {
		t.Errorf("a part in a folder above: %+v", got)
	}
	broken := pagesOf(t, map[string]string{"v/p.tpl": "x", "w/closed/p.tpl": "x"})
	closed := filepath.Join(broken.texts.Root(), "w", "closed")
	if err := os.Chmod(closed, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(closed, 0o755) })
	if _, err := os.ReadDir(closed); err == nil {
		t.Skip("this user can read every folder")
	}
	if len(broken.list()) != 0 {
		t.Error("an incomplete list gives a page")
	}
}

func TestTestFile(t *testing.T) {
	for file, want := range map[string]bool{"test/a.js": true, "src/__tests__/a.js": true, "a.spec.ts": true, "tests/x.py": true, "app/test_x.py": true, "app/conftest.py": true, "src/x_test.go": true,
		"src/latest/a.js": false, "contest.py": false, "app.js": false, "attest/a.py": false} {
		if TestFile(file) != want {
			t.Errorf("%s: %v", file, !want)
		}
	}
}
