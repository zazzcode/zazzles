package langpy

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// TestPageNamedElsewhere: the call does not name its page, and the one place that does is followed (parse/page_names.go).
func TestPageNamedElsewhere(t *testing.T) {
	const helper = "def at(n):\n    return os.path.join(BASE, 'web', n)\n"
	for name, tt := range map[string]struct{ before, body, want string }{
		"a made function":            {"page = show.make('list.pt')\n", "o = page(q=ARG); keep(o)", "page(q=ARG) | web/list.pt | app.py show.make('list.pt')"},
		"named by a project helper":  {helper + "page = show.make(at('list.pt'))\n", "o = page(q=ARG); keep(o)", "page(q=ARG) | web/list.pt | app.py show.make(at('list.pt'))"},
		"made from the source":       {"page = show.Page(open('web/list.pt').read())\n", "o = page.fill(q=ARG); keep(o)", "page.fill(q=ARG) | web/list.pt | app.py show.Page(open('web/list.pt').read())"},
		"from a file object":         {"from pathlib import Path\npage = show.make(Path('web/list.pt').read_text(encoding='utf-8'))\n", "o = page(q=ARG); keep(o)", "page(q=ARG) | web/list.pt | app.py show.make(Path('web/list.pt').read_text(encoding='utf-8'))"},
		"used by two functions":      {"page = show.make('list.pt')\ndef other():\n    return page(q='x')\n", "o = page(q=ARG); keep(o)", "page(q=ARG) | web/list.pt | app.py show.make('list.pt')"},
		"a constant":                 {"PAGE = 'list.pt'\n", "o = show.page(PAGE, q=ARG); keep(o)", "show.page(PAGE, q=ARG) | web/list.pt | app.py PAGE = 'list.pt'"},
		"a constant by keyword":      {"PAGE = 'list'\n", "o = show.page(name=PAGE, q=ARG); keep(o)", "show.page(name=PAGE, q=ARG) | web/list.pt | app.py PAGE = 'list'"},
		"a helper in the call":       {helper, "o = show.page(at('list.pt'), q=ARG); keep(o)", "show.page(at('list.pt'), q=ARG) | web/list.pt |"},
		"two pages in a variable":    {"page = show.make('list.pt')\npage = show.make('mail.pt')\n", "o = page(q=ARG); keep(o)", ""},
		"a text that is changed":     {"PAGE = 'list.pt'\nPAGE += '.old'\n", "o = show.page(PAGE, q=ARG); keep(o)", ""},
		"another text made of it":    {"PAGE = 'list.pt'\n", "o = show.page(PAGE.replace('list', 'mail'), q=ARG); keep(o)", ""},
		"a new value on the way":     {"PAGE = 'list.pt'\nif (PAGE := BASE): pass\n", "o = show.page(PAGE, q=ARG); keep(o)", ""},
		"one of two names":           {"PAGE = 'list.pt' if BASE else 'mail.pt'\n", "o = show.page(PAGE, q=ARG); keep(o)", ""},
		"a key out of a call":        {"", "o = show.page(show.key('list'), q=ARG); keep(o)", "show.page(show.key('list'), q=ARG) | web/list.pt |"},
		"another name in a call":     {"", "o = show.page(show.swap('list.pt', 'mail'), q=ARG); keep(o)", ""},
		"or a fixed name":            {"PAGE = BASE or 'list.pt'\n", "o = show.page(PAGE, q=ARG); keep(o)", "show.page(PAGE, q=ARG) | web/list.pt | app.py PAGE = BASE or 'list.pt'"},
		"or a fixed name, direct":    {"", "o = show.page(BASE or 'list.pt', q=ARG); keep(o)", "show.page(BASE or 'list.pt', q=ARG) | web/list.pt |"},
		"a key of the request":       {"", "o = show.page(pick(), q=request.args.get('mail.pt')); keep(o)", ""},
		"a key in a variable":        {"", "q = request.args.get('mail.pt'); o = show.page(pick(), q=q); keep(o)", ""},
		"a default of the request":   {"", "o = show.page(request.args.get('view', 'mail.pt'), q=ARG); keep(o)", ""},
		"a function has its own":     {"PAGE = 'list.pt'\ndef a():\n    PAGE = 'mail.pt'\n    return PAGE\n", "o = show.page(PAGE, q=ARG); keep(o)", "show.page(PAGE, q=ARG) | web/list.pt | app.py PAGE = 'list.pt'"},
		"beside another default":     {"", "o = show.page('list.pt', q=ARG, base=BASE or 'mail.pt'); keep(o)", "show.page('list.pt', q=ARG, base=BASE or 'mail.pt') | web/list.pt |"},
		"the request or a file":      {"", "o = show.page(request.args.get('v') or 'list.pt', q=ARG); keep(o)", "show.page(request.args.get('v') or 'list.pt', q=ARG) | web/list.pt |"},
		"the request or a word":      {"", "o = show.page(pick(), q=ARG or 'mail'); keep(o)", ""},
		"of another function":        {"from names import *\ndef setup():\n    PAGE = 'list.pt'\n    return PAGE\n", "o = show.page(PAGE, q=ARG); keep(o)", ""},
		"a field of a class":         {"from names import PAGE\nclass Config:\n    PAGE = 'list.pt'\n", "o = show.page(PAGE, q=ARG); keep(o)", ""},
		"beside a field":             {"PAGE = 'list.pt'\nclass Config:\n    PAGE = 'mail.pt'\n", "o = show.page(PAGE, q=ARG); keep(o)", "show.page(PAGE, q=ARG) | web/list.pt | app.py PAGE = 'list.pt'"},
		"or a name of a module":      {"PAGE = 'list.pt'\nfrom names import PAGE\n", "o = show.page(PAGE, q=ARG); keep(o)", ""},
		"set by a method":            {"PAGE = 'list.pt'\nclass Config:\n    def choose(self):\n        global PAGE\n        PAGE = 'mail.pt'\n", "o = show.page(PAGE, q=ARG); keep(o)", ""},
		"set by a function inside":   {"", "PAGE = 'list.pt'\n    def choose():\n        nonlocal PAGE\n        PAGE = 'mail.pt'\n    choose(); o = show.page(PAGE, q=ARG); keep(o)", ""},
		"and a fixed name":           {"", "o = show.page(BASE and 'list.pt', q=ARG); keep(o)", ""},
		"or an import as":            {"PAGE = 'list.pt'\nfrom names import OTHER as PAGE\n", "o = show.page(PAGE, q=ARG); keep(o)", ""},
		"or nothing":                 {"PAGE = 'list.pt'\ndel PAGE\n", "o = show.page(PAGE, q=ARG); keep(o)", ""},
		"beside a function":          {"PAGE = 'list.pt'\ndef named(q):\n    return q\n", "o = show.page(PAGE, q=named(ARG)); keep(o)", "show.page(PAGE, q=named(ARG)) | web/list.pt | app.py PAGE = 'list.pt'"},
		"or a function":              {"page = show.make('list.pt')\ndef page(q):\n    return show.raw(q)\n", "o = page(q=ARG); keep(o)", ""},
		"options after a constant":   {"PAGE = 'list.pt'\n", "o = show.page(PAGE, {'layout': 'mail.pt', 'q': ARG}); keep(o)", "show.page(PAGE, {'layout': 'mail.pt', 'q': ARG}) | web/list.pt | app.py PAGE = 'list.pt'"},
		"a call with other values":   {"", "o = show.page(show.log('list.pt', BASE), q=ARG); keep(o)", ""},
		"the text of the call first": {"PAGE = 'mail.pt'\n", "o = show.page('list.pt', PAGE, q=ARG); keep(o)", "show.page('list.pt', PAGE, q=ARG) | web/list.pt |"},
	} {
		for _, pkg := range []string{"chevron", "bottle", "made_up_pages"} {
			app := strings.Replace(pageApp(pkg, tt.body+"; return ''"), "@app.get", tt.before+"@app.get", 1)
			got, uses := pageCallTexts(t, map[string]string{"web/list.pt": "<p>${q} ${n}</p>", "web/mail.pt": "<p>${q}</p>", "app.py": app})
			if want := strings.ReplaceAll(tt.want, "ARG", pageArg); strings.Join(got, "\n") != want {
				t.Errorf("%s/%s: %q, want %q", name, pkg, got, want)
			}
			for _, u := range uses {
				if pageHeld(u) {
					t.Errorf("%s/%s: held", name, pkg)
				}
			}
		}
	}
}

// TestMadePageWithoutARoute: a function that no route calls is read when it uses a page that the file made.
func TestMadePageWithoutARoute(t *testing.T) {
	got, _ := pageCallTexts(t, map[string]string{"web/list.pt": "<p>${q}</p>", "job.py": "import made_up\npage = made_up.make('list.pt')\n\ndef run(q):\n    return page(q=q)\n"})
	if strings.Join(got, "\n") != "page(q=q) | web/list.pt | job.py made_up.make('list.pt')" {
		t.Errorf("%q", got)
	}
	got, _ = pageCallTexts(t, map[string]string{"web/list.pt": "<p>${q}</p>", "job.py": "import made_up\nPAGE = 'list.pt'\n\ndef run(q):\n    return made_up.page(PAGE, q=q)\n"})
	if strings.Join(got, "\n") != "made_up.page(PAGE, q=q) | web/list.pt | job.py PAGE = 'list.pt'" {
		t.Errorf("a constant: %q", got)
	}
}

// TestHelperOnTheWayIsShown: what a function does with the name is for the model to say, so its code is in the request.
func TestHelperOnTheWayIsShown(t *testing.T) {
	for before, body := range map[string]string{"": "o = show.page(other('list.pt'), q=ARG); keep(o); return ''", "page = show.make(other('list.pt'))\n": "o = page(q=ARG); keep(o); return ''"} {
		_, uses := pageCallTexts(t, map[string]string{"web/list.pt": "<p>${q}</p>", "names.py": "def other(n):\n    return n.replace('list', 'safe')\n",
			"app.py": strings.Replace(strings.Replace(pageApp("made_up", body), "import os", "import os\nfrom names import other", 1), "@app", before+"@app", 1)})
		if len(uses) != 1 || !strings.Contains(shownText(uses[0], "helper_definition"), "n.replace('list', 'safe')") || !strings.Contains(shownText(uses[0], parse.PageNameCallKind), "other('list.pt')") {
			t.Errorf("%s: %d records without the helper or its call", body, len(uses))
		}
	}
}

// TestOnlyTheWayToThePage: the call that gives the value is no part of the way.
func TestOnlyTheWayToThePage(t *testing.T) {
	_, uses := pageCallTexts(t, map[string]string{"web/list.pt": "<p>${q}</p>", "app.py": strings.Replace(pageApp("made_up", "o = show.page(PAGE, q=ARG, title=show.text('hello')); keep(o); return ''"), "@app", "PAGE = 'list.pt'\n@app", 1)})
	if len(uses) != 1 || shownText(uses[0], parse.PageNameCallKind) != "" {
		t.Errorf("%d records, or one with a call that names no page", len(uses))
	}
}

// TestMadePageWithMarks: the page that a method made is found by the marks of its own.
func TestMadePageWithMarks(t *testing.T) {
	for _, body := range []string{"t = show.make('card'); o = t(q=ARG); keep(o); return ''", "o = show.load('card').fill(q=ARG); keep(o); return ''"} {
		if got, _ := pageCallTexts(t, map[string]string{"web/card.html": "<div><p>[[q]]</p></div>", "app.py": pageApp("made_up", body)}); len(got) != 1 {
			t.Errorf("%s: %q", body, got)
		}
	}
}

// pageHeld reports a record that stays in Review because its page may have another value.
func pageHeld(u analysis.CandidateUse) bool {
	return slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool { return g.Kind == analysis.PageValueUnresolved })
}
