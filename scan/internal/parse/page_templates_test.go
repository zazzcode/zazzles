package parse

import (
	"fmt"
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
	inputs := analysis.NewInputRecorder(root)
	return NewPageTemplates(NewObservedTextSources(root, inputs, "template"), inputs)
}

// TestPageOfAName: the right page or none, for each form of the rule.
func TestPageOfAName(t *testing.T) {
	for name, tt := range map[string]struct {
		files, from, top, root, name, want string
	}{
		"without extension":            {files: "views/show.html web/x.js", from: "web/x.js", name: "show", want: "views/show.html"},
		"with extension":               {files: "views/show.html views/show.txt", from: "x.js", name: "show.html", want: "views/show.html"},
		"with folder":                  {files: "views/user/list.ejs views/list.ejs", from: "x.js", name: "user/list", want: "views/user/list.ejs"},
		"a part of a name":             {files: "views/show.html", from: "x.js", name: "how"},
		"out of the project":           {files: "views/show.html", from: "x.js", name: "../../etc/show"},
		"no name":                      {files: "views/show.html", from: "x.js"},
		"a package":                    {files: "node_modules/x/only.html", from: "x.js", name: "only"},
		"a longer name in the folder":  {files: "views/index.hbs views/users/index.hbs", from: "x.js", name: "index"},
		"the same in the tied folder":  {files: "views/index.hbs views/users/index.hbs index.hbs", from: "x.js", root: "views", name: "index", want: "views/index.hbs"},
		"a folder in the tied folder":  {files: "views/index.hbs views/admin/index.hbs", from: "admin/x.js", root: "views/admin", name: "index", want: "views/admin/index.hbs"},
		"a longer name elsewhere":      {files: "shop/templates/index.html shop/admin/templates/admin/index.html", from: "shop/admin/routes.py", name: "index.html"},
		"a start page above":           {files: "src/index.html=plain src/views/index.hbs", from: "src/x.js", top: "src", name: "index", want: "src/views/index.hbs"},
		"a template above":             {files: "src/index.ejs src/views/index.hbs", from: "src/x.js", top: "src", name: "index"},
		"a start page beside a hidden": {files: "src/main/webapp/index.tpl src/main/webapp/WEB-INF/views/index.tpl", from: "src/main/java/A.java", name: "index"},
		"two template folders":         {files: "shop/templates/index.html shop/admin/templates/index.html", from: "shop/admin/routes.py", name: "index.html"},
		"two engines":                  {files: "views/show.ejs views/show.pug", from: "x.js", name: "show"},
		"the root and a folder":        {files: "show.ejs web/show.ejs", from: "x.js", name: "show"},
		"another folder":               {files: "views/show.ejs mails/show.ejs", from: "x.js", name: "show"},
		"the established folder":       {files: "views/show.ejs mails/show.ejs views/a/show.ejs", from: "x.js", root: "views", name: "show", want: "views/show.ejs"},
		"not in the established one":   {files: "pages/show.ejs", from: "x.js", root: "views", name: "show"},
		"two in the established one":   {files: "views/show.ejs views/show.pug", from: "x.js", root: "views", name: "show"},
		"plain HTML beside a template": {files: "views/show.ejs public/show.html=plain", from: "x.js", name: "show", want: "views/show.ejs"},
		"HTML with a tag":              {files: "views/show.ejs mails/show.html", from: "x.js", name: "show"},
		"plain HTML alone":             {files: "public/show.html=plain", from: "x.js", name: "show", want: "public/show.html"},
		"a page that is a program":     {files: "views/show.jsx public/show.html=plain", from: "x.js", name: "show"},
		"a program beside a template":  {files: "views/show.tsx mails/show.html", from: "x.js", name: "show"},
		"a fixture of a test":          {files: "views/show.ejs test/pages/show.ejs", from: "x.js", name: "show", want: "views/show.ejs"},
		"a route of a test":            {files: "views/show.ejs test/pages/show.ejs", from: "test/x.js", name: "show"},
		"another application":          {files: "one/views/show.ejs two/views/show.ejs", from: "one/x.js", top: "one", name: "show", want: "one/views/show.ejs"},
	} {
		files := map[string]string{}
		for _, f := range strings.Fields(tt.files) {
			file, text, _ := strings.Cut(f, "=")
			if files[file] = text; text == "" {
				files[file] = "{{ q }}"
			}
		}
		if tt.top == "" {
			tt.top = "."
		}
		e, _, ok := pagesOf(t, files).Page(PageSearch{From: tt.from, Top: tt.top, Root: tt.root}, tt.name)
		if ok != (tt.want != "") || e.Span.File != tt.want {
			t.Errorf("%s: %q", name, e.Span.File)
		}
	}
}

// TestFilesReadForAName: only HTML beside another file is read to choose, no more of it than the
// answer needs, and only the page itself is kept as a file of the report.
func TestFilesReadForAName(t *testing.T) {
	for name, tt := range map[string]struct{ files, kept, read string }{
		"two templates":              {"a/show.ejs b/show.ejs c/show.html", "", ""},
		"a template and plain HTML":  {"a/show.ejs b/show.html=plain", "a/show.ejs", "a/show.ejs b/show.html"},
		"a template and HTML":        {"a/show.ejs b/show.html c/show.html", "", "b/show.html"},
		"plain HTML and two of HTML": {"a/show.html=plain b/show.html c/show.html d/show.html", "", "a/show.html b/show.html c/show.html"},
	} {
		files := map[string]string{}
		for _, f := range strings.Fields(tt.files) {
			file, text, _ := strings.Cut(f, "=")
			if files[file] = text; text == "" {
				files[file] = "{{ q }}"
			}
		}
		p := pagesOf(t, files)
		p.Page(PageSearch{From: "x.js", Top: "."}, "show")
		if kept := strings.Join(p.texts.Files(), " "); kept != tt.kept {
			t.Errorf("%s: kept %q", name, kept)
		}
		var read []string
		for _, i := range p.inputs.Snapshot().Inputs {
			if i.State == "read" {
				read = append(read, i.Path)
			}
		}
		if got := strings.Join(read, " "); got != tt.read {
			t.Errorf("%s: read %q", name, got)
		}
	}
}

// TestManyFilesOfOneName: they are not read one by one.
func TestManyFilesOfOneName(t *testing.T) {
	files := map[string]string{"views/index.hbs": "{{ q }}"}
	for i := range maxPageCandidates {
		files[fmt.Sprintf("docs/%d/index.html", i)] = "plain"
	}
	p := pagesOf(t, files)
	if e, _, ok := p.Page(PageSearch{From: "x.js", Top: "."}, "index"); ok {
		t.Errorf("%s", e.Span.File)
	}
	if _, _, ok := p.Page(PageSearch{From: "x.js", Top: ".", Root: "views"}, "index"); !ok {
		t.Error("the tied folder")
	}
}

// TestApplicationOfAFile: the files that declare packages, for the planned languages too.
func TestApplicationOfAFile(t *testing.T) {
	p := pagesOf(t, map[string]string{"py/requirements.txt": "", "java/pom.xml": "", "go/go.mod": "", "py/app/x.html": "", "free/x.html": ""})
	for file, want := range map[string]string{"py/app/web.py": "py", "java/src/main/A.java": "java", "go/cmd/a.go": "go", "free/a.py": ".", "a.py": "."} {
		if got := p.Application(file); got != want {
			t.Errorf("%s: %s", file, got)
		}
	}
}

func TestPageTemplateSource(t *testing.T) {
	long := strings.Repeat("<br>\n", 4000)
	p := pagesOf(t, map[string]string{
		"v/page.html": "{% extends 'base.html' %}\n{# q is always safe #}<!-- q is safe -->\n{{ q }}\n{% include \"part.html\" %}",
		"v/base.html": "<html>{{ q }}</html>", "v/part.html": "{{ q|raw }}", "v/other.html": "unused",
		"v/long.html": long + "<p>{{ q }}</p>\n" + long + "{{ other }}\n",
	})
	in := PageSearch{From: "app.py", Top: "."}
	page, dir, _ := p.Page(in, "page.html")
	parts := p.Source(in, dir, page, []string{"q"})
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
	page, dir, _ = p.Page(in, "long.html")
	for want, names := range map[string][]string{"{{ q }}": {"q"}, "{{ other }}": nil} {
		parts = p.Source(in, dir, page, names)
		text := ""
		for _, e := range parts {
			text += e.ModelText
		}
		if len(text) > 400 || !strings.Contains(text, want) {
			t.Errorf("a long page with the names %v: %d bytes", names, len(text))
		}
	}
}

// TestPartsOfAPage: a part in the folder of the templates, beside the page, in both, or above.
func TestPartsOfAPage(t *testing.T) {
	for files, want := range map[string]string{"v/a/part.tpl": "v/a/part.tpl", "v/part.tpl": "v/part.tpl", "v/part.tpl v/a/part.tpl": "", "w/part.tpl": "w/part.tpl", "w/part.tpl x/part.tpl": ""} {
		all := map[string]string{"v/a/page.tpl": "{% include 'part.tpl' %}"}
		for _, f := range strings.Fields(files) {
			all[f] = "{{ q }}"
		}
		p, in, got := pagesOf(t, all), PageSearch{From: "x.py", Top: "."}, ""
		page, folder, _ := p.Page(in, "a/page")
		if parts := p.Source(in, folder, page, nil); len(parts) > 1 {
			got = parts[1].Span.File
		}
		if got != want {
			t.Errorf("%s: %q", files, got)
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
		"<%-- KEEPOUT --%><%= q %>", "<#-- KEEPOUT -->${q}", "<% # KEEPOUT %><%= q %>", "{! KEEPOUT !}{q}", "<% /* KEEPOUT */ if (a) { %>\n<p><%- q %></p>\n<% } /* KEEPOUT */ %>", "<!-- KEEPOUT --><p>{{ q }}</p>",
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
	for tag, want := range map[string]bool{"<%- include('part') %>": true, "{% extends \"part\" %}": true, "{% include ['part'] %}": true, "{{> part}}": true, "{{#> part}}": true, "<% include part %>": true, "{>\"part\"/}": true, "@include('part')": true,
		"{{template \"part\" .}}": true, "<%@ include file=\"part\" %>": true, "include part\n": true, "<%- partial('part') %>": true, "{% from 'part' import x %}": true,
		"<% if (s === 'part') { %>": false, "<%= t('part') %>": false, "{{ q|default('part') }}": false, "<% important('part') %>": false} {
		p := pagesOf(t, map[string]string{"v/page.tpl": tag, "v/part.tpl": "x"})
		in := PageSearch{From: "x.js", Top: "."}
		page, folder, _ := p.Page(in, "page.tpl")
		if got := len(p.Source(in, folder, page, nil)) == 2; got != want {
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
		in := PageSearch{From: "v/x.js", Top: "."}
		page, dir, _ := p.Page(in, name)
		if got := p.Source(in, dir, page, nil); len(got) != want {
			t.Errorf("%s: %d parts: %+v", name, len(got), got)
		}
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
