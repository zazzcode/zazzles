package langpy

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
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
		"a constant":                 {"PAGE = 'list.pt'\n", "o = show.page(PAGE, q=ARG); keep(o)", "show.page(PAGE, q=ARG) | web/list.pt | app.py 'list.pt'"},
		"a constant by keyword":      {"PAGE = 'list'\n", "o = show.page(name=PAGE, q=ARG); keep(o)", "show.page(name=PAGE, q=ARG) | web/list.pt | app.py 'list'"},
		"a helper in the call":       {helper, "o = show.page(at('list.pt'), q=ARG); keep(o)", "show.page(at('list.pt'), q=ARG) | web/list.pt |"},
		"two pages in a variable":    {"page = show.make('list.pt')\npage = show.make('mail.pt')\n", "o = page(q=ARG); keep(o)", ""},
		"a text that is changed":     {"PAGE = 'list.pt'\nPAGE += '.old'\n", "o = show.page(PAGE, q=ARG); keep(o)", ""},
		"another text made of it":    {"PAGE = 'list.pt'\n", "o = show.page(PAGE.replace('list', 'mail'), q=ARG); keep(o)", ""},
		"a new value on the way":     {"PAGE = 'list.pt'\nif (PAGE := BASE): pass\n", "o = show.page(PAGE, q=ARG); keep(o)", ""},
		"one of two names":           {"PAGE = 'list.pt' if BASE else 'mail.pt'\n", "o = show.page(PAGE, q=ARG); keep(o)", ""},
		"a key out of a call":        {"", "o = show.page(show.key('list'), q=ARG); keep(o)", ""},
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
}

// pageHeld reports a record that stays in Review because its page may have another value.
func pageHeld(u analysis.CandidateUse) bool {
	return slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool { return g.Kind == analysis.PageValueUnresolved })
}
