package langpy

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestPythonInlineArguments(t *testing.T) {
	const start = aroundFlask + "@app.get('/v0')\ndef v0():\n"
	const text = "'<p>{{ q|safe }}</p>'"
	const call = "    return render_template_string("
	const data = "request.args['value']"
	const dict = "{'q': " + data + "}"
	const raw = "GET /v0 xss=raw"
	for _, tc := range []struct {
		name, body, args string
		source           bool
	}{
		{"positional", "", text + ", q=" + data, false},
		{"keyword", "", "source=" + text + ", q=" + data, false},
		{"keyword last", "", "q=" + data + ", source=" + text, false},
		{"source", "", "source=" + data, true},
		{"positional source", "", data, true},
		{"starred source", "", "*[" + data + "]", true},
		{"mapped source", "", "**{'source': " + data + "}", true},
		{"mapped arguments", "", "**{'source': " + text + ", 'q': " + data + "}", false},
		{"mapping", "    ctx = " + dict + "\n", text + ", **ctx", false},
		{"literal mapping", "", text + ", **" + dict, false},
		{"keyword and mapping", "    ctx = " + dict + "\n", "source=" + text + ", **ctx", false},
		{"comment", "", "# template\n        source=" + text + ", q=" + data, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := checkEntries(t, start+tc.body+call+tc.args+")\n", raw)
			if tc.name != "starred source" {
				for _, e := range r.Entries {
					if gapKind(e.Gaps, "template_binding_unresolved") {
						t.Error("unexpected mapping gap")
					}
				}
			}
			if found := len(usesOf(r, "template_injection_candidate", "")); found > 1 || (found == 1) != tc.source {
				t.Errorf("source records %d, expected source = %t", found, tc.source)
			}
		})
	}
	checkEntries(t, start+call+"source='{{ other }}', **{'other': "+data+"})\n", "GET /v0 xss=encoded")
	for _, expr := range []string{"request.args", "load()", "{name: " + data + "}"} {
		t.Run(expr, func(t *testing.T) {
			r := pythonReport(t, map[string]string{"app.py": start + call + text + ", **" + expr + ")\n"})
			for _, e := range r.Entries {
				if e.Name != "GET /v0" {
					continue
				}
				for _, g := range e.Gaps {
					if g.Kind == "template_binding_unresolved" && g.At.StartLine == 7 {
						return
					}
				}
			}
			t.Error("missing mapping gap at the route's render call")
		})
	}
}

// inlineRoute is a handler that builds ctx, does what body says and renders it.
func inlineRoute(body, template, args string) string {
	return aroundFlask + "@app.get('/v0')\ndef v0():\n    q = request.args['q']\n" + body + "    return render_template_string('" + template + "', " + args + ")\n"
}

func inlineOpen(r *analysis.AnalysisReport, route string) bool {
	return slices.ContainsFunc(r.Entries, func(e analysis.EntryPoint) bool {
		return e.Name == route && gapKind(e.Gaps, "template_binding_unresolved")
	})
}

// A dictionary is read when its name is only assigned once and unpacked. Any other use of the
// name keeps the values that were read and opens the mapping: raw stays raw, and an output
// that escapes is not settled.
func TestPythonInlineArgumentsOnlyDictionary(t *testing.T) {
	const ctx = "    ctx = {'q': q}\n"
	for _, tc := range []struct {
		name, body string
		open       bool
	}{
		{"only unpacked", ctx, false},
		{"unpacked twice", ctx + "    log(**ctx)\n", false},
		{"annotated", "    ctx: dict = {'q': q}\n", false},
		{"in a branch", "    if q:\n        ctx = {'q': q}\n    else:\n        abort(404)\n", false},
		{"update", ctx + "    ctx.update(load())\n", true},
		{"entry set", ctx + "    ctx['q'] = load()\n", true},
		{"entry changed inside", ctx + "    ctx['q']['name'] = load()\n", true},
		{"entry read", ctx + "    print(ctx['q'])\n", true}, // limit: it can hand on what the entry holds
		{"handed on", ctx + "    edit(ctx)\n", true},
		{"second name", ctx + "    other = ctx\n    other.clear()\n", true},
		{"second target", "    other = ctx = {'q': q}\n    other.clear()\n", true},
		{"merged", ctx + "    ctx |= load()\n", true},
		{"assigned twice", ctx + "    ctx = {'q': q}\n", true},
		{"deleted entry", ctx + "    del ctx['q']\n", true},
		{"loop target", ctx + "    for ctx['q'] in load():\n        pass\n", true},
		{"function inside", ctx + "    def change():\n        ctx['q'] = load()\n    change()\n", true},
		{"default value", ctx + "    def child(ctx=edit(ctx)): pass\n", true},
		{"typed default value", ctx + "    def child(ctx: str=edit(ctx)): pass\n", true},
		{"lambda default value", ctx + "    child = lambda ctx=edit(ctx): 1\n", true},
		{"reached by text", ctx + "    locals()['ctx']['q'] = load()\n", true},
		// Limits: the name is another variable there, and the reader does not say so.
		{"class body", ctx + "    class Page:\n        ctx = {}\n        edit(ctx)\n", true},
		{"local of a function inside", ctx + "    def child():\n        ctx = {}\n        edit(ctx)\n", true},
		{"parameter of a function inside", ctx + "    def child(ctx): edit(ctx)\n", true},
		{"comprehension", ctx + "    [edit(ctx) for ctx in load()]\n", true},
		{"name of an argument", ctx + "    log(ctx=1)\n", true},
		{"value used since", ctx + "    log(q)\n", true}, // a list could have changed; the reader does not say what q is
		{"value used since in a loop", "    items = [q]\n    ctx = {'q': items}\n    while load():\n        items.append(q)\n", true},
		// What cannot change the dictionary leaves it read.
		{"value used before", "    log(q)\n" + ctx, false},
		{"import used since", "    ctx = {'q': request.args['q']}\n    log(request.method)\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// The record is the one of the same value given by name. A call that gets the value and
			// is not read can be a check of it, so that one can be unknown for both.
			named := pythonReport(t, map[string]string{"app.py": inlineRoute(tc.body, "{{ q|safe }}", "q=q")})
			entries := slices.DeleteFunc(readingEntries(t, named), func(e string) bool { return !strings.HasPrefix(e, "GET ") })
			if len(entries) != 1 || !strings.Contains(entries[0], " xss=") {
				t.Fatalf("control %q", entries)
			}
			raw := checkEntries(t, inlineRoute(tc.body, "{{ q|safe }}", "**ctx"), entries...)
			if got := inlineOpen(raw, "GET /v0"); got != tc.open {
				t.Errorf("mapping gap = %v, want %v", got, tc.open)
			}
			want := "GET /v0 xss=encoded"
			if strings.HasPrefix(tc.name, "value used since") {
				want = "GET /v0 xss=encoded" // the entry is the same object, and the page escapes its text
			} else if tc.open || tc.name == "in a branch" { // no value is known where the branch is not taken
				want = "GET /v0 xss=unknown"
			}
			checkEntries(t, inlineRoute(tc.body, "{{ q }}", "**ctx"), want)
		})
	}
}

// Another handler with a dictionary of the same name has no part in it.
func TestPythonInlineArgumentsOtherHandler(t *testing.T) {
	const setup = "    ctx = {'q': request.args['q']}\n"
	const end = "    return render_template_string('{{ q|safe }}', **ctx)\n"
	r := pythonReport(t, map[string]string{"app.py": aroundFlask + "@app.get('/a')\ndef changed():\n" + setup + "    edit(ctx)\n" + end +
		"@app.get('/b')\ndef stable():\n" + setup + end})
	if !inlineOpen(r, "GET /a") || inlineOpen(r, "GET /b") {
		t.Error("only the handler that hands its dictionary on has a gap")
	}
}

// What a dictionary holds is not always known where it is unpacked.
func TestPythonInlineArgumentsEntries(t *testing.T) {
	nothing := []string{"GET /v0"}
	for _, tc := range []struct {
		name, body, args string
		want             []string
		open             bool
	}{
		{"value not known", "", "**{'q': load()}", nothing, true},
		{"value in a value not known", "", "**{'q': {'name': load()}}", nothing, true},
		{"other value not known", "", "**{'q': q, 'user': load()}", []string{"GET /v0 xss=raw"}, false},
		{"constant", "", "**{'q': 'fixed'}", nothing, false},
		{"unpacked inside", "", "**{'q': q, **load()}", []string{"GET /v0 xss=raw"}, true},
		{"list filled before", "    items = [q]\n    items.append(q)\n    ctx = {'q': items}\n", "**ctx", []string{"GET /v0 xss=raw"}, false},
		{"empty list filled after", "    items = []\n    ctx = {'q': items}\n    items.append(q)\n", "**ctx", nothing, true},
		{"escaped list filled after", "    items = [escape(q)]\n    ctx = {'q': items}\n    items.append(q)\n", "**ctx", []string{"GET /v0 xss=unknown"}, true},
		{"in the function around", "    ctx = {'q': q}\n    def page():\n        return render_template_string('{{ q|safe }}', **ctx)\n    return page()\n", "**ctx", []string{"GET /v0 xss=raw"}, true},
		{"assigned in a function inside", "    ctx = {'q': escape(q)}\n    ctx['q'] = q\n    def page():\n        def other():\n            ctx = {'q': 1}\n        return render_template_string('{{ q|safe }}', **ctx)\n    return page()\n", "**ctx", []string{"GET /v0 xss=unknown"}, true},
		{"grouped", "    ctx = {'q': q}\n", "**(ctx)", []string{"GET /v0 xss=raw"}, true},
		{"value used after the call", "    ctx = {'q': q}\n    page = render_template_string('{{ q|safe }}', **ctx)\n    log(q)\n    return page\n", "**{}", []string{"GET /v0 xss=raw"}, false},
		{"value used after the call in a loop", "    for i in load():\n        ctx = {'q': q}\n        page = render_template_string('{{ q|safe }}', **ctx)\n        log(q)\n    return page\n", "**{}", []string{"GET /v0 xss=unknown"}, true},
		{"parameter", "    def page(ctx):\n        return render_template_string('{{ q|safe }}', **ctx)\n    return page({'q': q})\n", "**{}", []string{"GET /v0 xss=raw"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := inlineOpen(checkEntries(t, inlineRoute(tc.body, "{{ q|safe }}", tc.args), tc.want...), "GET /v0"); got != tc.open {
				t.Errorf("mapping gap = %v, want %v", got, tc.open)
			}
		})
	}
}

// A mapping that is not read can hold the template text, so it stays the template as a whole.
func TestPythonInlineArgumentsOpenSource(t *testing.T) {
	for _, args := range []string{"**request.args", "**(request.args)"} {
		r := checkEntries(t, aroundFlask+"@app.get('/v0')\ndef v0():\n    return render_template_string("+args+")\n", "GET /v0 xss=raw")
		if len(usesOf(r, "template_injection_candidate", "")) != 1 || !inlineOpen(r, "GET /v0") {
			t.Errorf("%s: want one template record and a gap", args)
		}
	}
}

// The gap is about the mapping: a value given by name keeps what it has without one.
func TestPythonInlineArgumentsNamedBeside(t *testing.T) {
	r := checkEntries(t, inlineRoute("", "{{ q|safe }}{{ user }}", "user=load(), **{'q': q}"), "GET /v0 xss=raw")
	if inlineOpen(r, "GET /v0") {
		t.Error("a value given by name opens the mapping")
	}
}

// The first argument can be the template text. Next to a text given in another way its record
// goes away only where outputs of a known text are recorded with all of its sources.
func TestPythonInlineArgumentsKeepsTemplateRecord(t *testing.T) {
	const q, two = "**{'q': q}", "**{'q': q, 'u': request.args['u']}"
	for _, tc := range []struct {
		name, args string
		want       string
		kept       bool
	}{
		{"written", "source='{{ q|safe }}', " + q, "GET /v0 xss=raw", false},
		{"written with an escape", "source='{{ q }}', " + q, "GET /v0 xss=encoded", false},
		{"written from a mapping that is not read", "source='{{ q|safe }}', **request.args", "GET /v0 xss=raw", false},
		{"one of two written", "source='{{ q }}', " + two, "GET /v0 xss=encoded xss=raw", true},
		{"both written", "source='{{ q }}{{ u }}', " + two, "GET /v0 xss=encoded xss=encoded", false},
		{"expression", "source='{{ q + 1 }}', " + q, "GET /v0 xss=raw", true},
		{"text not known", "source=load(), " + q, "GET /v0 xss=raw", true},
		{"text not known in the mapping", "**{'source': load(), 'q': q}", "GET /v0 xss=raw", true},
		{"text from the request", "source=request.args['t'], " + q, "GET /v0 xss=raw xss=raw", true},
		{"text in a second mapping", "**{'x': 'y'}, **{'source': q}", "GET /v0 xss=raw", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := aroundFlask + "@app.get('/v0')\ndef v0():\n    q = request.args['q']\n    return render_template_string(" + tc.args + ")\n"
			if n := len(usesOf(checkEntries(t, source, tc.want), "template_injection_candidate", "")); n > 1 || (n == 1) != tc.kept {
				t.Errorf("%d template records, want one = %v", n, tc.kept)
			}
		})
	}
}

// A use of a value after the dictionary is built can change the object and not which object the
// entry is. An output that escapes the whole entry stays escaped, with the gap. An object of a
// call that is not read can say itself that it is markup, so that one does not.
func TestPythonInlineArgumentsChangedObject(t *testing.T) {
	const list, object = "    v = [q]\n    ctx = {'q': v}\n    fill(v)\n", "    v = build(q)\n    ctx = {'q': v}\n    v.__html__ = load()\n"
	for _, tc := range []struct{ name, body, output, want string }{
		{"text", "    ctx = {'q': q}\n    log(q)\n", "{{ q }}", "encoded"},
		{"number", "    v = int(q)\n    ctx = {'q': v}\n    log(v)\n", "{{ q }}", "encoded"},
		{"list", list, "{{ q }}", "encoded"},
		{"dictionary", "    v = {'name': q}\n    ctx = {'q': v}\n    fill(v)\n", "{{ q }}", "encoded"},
		{"object of a call that is not read", object, "{{ q }}", "unknown"},
		{"field of the entry", "    v = {'name': escape(q)}\n    ctx = {'q': v}\n    fill(v)\n", "{{ q.name }}", "unknown"},
		{"not escaped", "    v = [escape(q)]\n    ctx = {'q': v}\n    fill(v)\n", "{{ q|safe }}", "unknown"},
		{"entry set too", list + "    ctx['q'] = load()\n", "{{ q }}", "unknown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if r := checkEntries(t, inlineRoute(tc.body, tc.output, "**ctx"), "GET /v0 xss="+tc.want); !inlineOpen(r, "GET /v0") {
				t.Error("no gap at the call")
			}
		})
	}
}

// Request data next to a text that is not known gives a gap, in the plain form too. What a call
// that is not read gets is not what it returns: a layout, a translation, the file of that name.
func TestPythonInlineArgumentsUnknownText(t *testing.T) {
	const plain, layout = "GET /v0", "layout('<p>{{ q }}</p>')"
	for _, tc := range []struct {
		name, body, args, want string
		known                  bool
	}{
		{"call", "", "load(), q=q", plain, false},
		{"file", "", "open('page.html').read(), q=q", plain, false},
		{"file by name", "", "source=open('page.html').read(), q=q", plain, false},
		{"file in with", "    with open('page.html') as fh:\n        t = fh.read()\n", "t, q=q", plain, false},
		{"file and a mapping", "    ctx = {'q': q}\n", "open('page.html').read(), **ctx", plain, false},
		{"layout", "", layout + ", q=q", "GET /v0 xss=encoded", false},
		{"layout by name", "", "source=" + layout + ", **{'q': q}", "GET /v0 xss=encoded xss=raw", false},
		{"layout in a name", "    T = " + layout + "\n    ctx = {'q': q}\n", "source=T, **ctx", "GET /v0 xss=encoded xss=raw", false},
		{"layout in the mapping", "", "**{'source': " + layout + ", 'q': q}", "GET /v0 xss=encoded xss=raw", false},
		{"other letters", "", "'<p>{{ q }}</p>'.lower(), q=q", "GET /v0 xss=encoded", false},
		{"no outer space", "", "' <p>{{ q }}</p> '.strip(), q=q", "GET /v0 xss=encoded", false},
		{"constant", "", "'<p>{{ q }}</p>', q=q", "GET /v0 xss=encoded", true},
		{"no request data", "", "load(), q=1", plain, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := aroundFlask + "from pages import layout\n@app.get('/v0')\ndef v0():\n    q = request.args['q']\n" + tc.body + "    return render_template_string(" + tc.args + ")\n"
			r := checkEntries(t, source, tc.want)
			if got := !slices.ContainsFunc(r.Entries, func(e analysis.EntryPoint) bool {
				return e.Name == plain && gapKind(e.Gaps, "template_parse_unresolved")
			}); got != tc.known {
				t.Errorf("text known = %v, want %v", got, tc.known)
			}
			if kept := strings.Contains(tc.want, "xss=raw"); kept != (len(usesOf(r, "template_injection_candidate", "")) == 1) {
				t.Errorf("want one template record = %v", kept)
			}
		})
	}
}

// A template name that no mapping holds says nothing about a mapping that is read.
func TestPythonInlineArgumentsOtherNames(t *testing.T) {
	for _, output := range []string{"{{ request.path }}", "{% for i in [1] %}{{ i }}{% endfor %}", "{% set t = 1 %}{{ t }}"} {
		if r := checkEntries(t, inlineRoute("", output, "**{'q': q}"), "GET /v0"); inlineOpen(r, "GET /v0") {
			t.Errorf("%s: a gap for a mapping that is read", output)
		}
	}
}

// A template text is known where it is written in the code: a literal or a join of literals, in the
// call or as the only binding of a name. For any other text the template record of the first
// argument stays, and the route has a gap, whatever constant the reader has for it.
func TestPythonInlineArgumentsWrittenText(t *testing.T) {
	const text = "'<p>{{ q }}</p>'"
	const one = "    T = " + text + "\n"
	files := map[string]string{"pages.py": "CARD = " + text + "\n"}
	for _, tc := range []struct {
		name, module, body, text string
		known                    bool
	}{
		{"literal", "", "", text, true},
		{"grouped", "", "", "(" + text + ")", true},
		{"literals next to each other", "", "", "('<p>'\n        # the value\n        '{{ q }}</p>')", true},
		{"literals joined", "", "", "'<p>' + '{{ q }}</p>'", true},
		{"name", "", one, "T", true},
		{"grouped name", "", one, "(T)", true},
		{"name with a type", "", "    T: str = " + text + "\n", "T", true},
		{"name of joined literals", "", "    T = ('<p>' '{{ q }}</p>')\n", "T", true},
		{"name that is read", "", one + "    log(T, T.strip(), len(T))\n", "T", true},
		{"second name", "", "    T = u = " + text + "\n", "u", true},
		{"name of the file", "T = " + text + "\n", "", "T", true},
		// The value is one of several, whatever the reader has for it.
		{"or", "", one, "load() or T", false},
		{"or in a name", "", one + "    t = load() or T\n", "t", false},
		{"conditional", "", one + "    t = load() if app.debug else T\n", "t", false},
		{"fallback", "", "    t = load()\n    if not t:\n        t = " + text + "\n", "t", false},
		{"error", "", "    try:\n        t = load()\n    except OSError:\n        t = " + text + "\n", "t", false},
		{"set twice", "", "    t = " + text + "\n    t = " + text + "\n", "t", false},
		{"extended", "", "    t = " + text + "\n    t += load()\n", "t", false},
		{"set with others", "", "    t, u = " + text + ", 1\n", "t", false},
		{"set in a function inside", "", "    t = " + text + "\n    def change():\n        nonlocal t\n        t = load()\n    change()\n", "t", false},
		{"matched", "", "    t = " + text + "\n    match load():\n        case t:\n            pass\n", "t", false},
		{"opened", "", "    t = " + text + "\n    with load() as t:\n        pass\n", "t", false},
		{"loop variable of the call", "T = " + text + "\n", "    [T for T in load()]\n", "T", false},
		{"named in the function without a value", "T = " + text + "\n", "    T: str\n", "T", false},
		{"deleted", "", "    t = " + text + "\n    del t\n", "t", false},
		{"element", "", "    d = {'t': " + text + "}\n    d['t'] = load()\n", "d['t']", false},
		{"fallback of the file", "try:\n    T = open('page.html').read()\nexcept OSError:\n    T = " + text + "\n", "", "T", false},
		{"extended in the file", "T = " + text + "\nT += open('foot.html').read()\n", "", "T", false},
		{"loop variable of the file", "for T in " + text + ":\n    pass\n", "", "T", false},
		{"set by another function", "T = " + text + "\ndef change():\n    global T\n    T = load()\n", "", "T", false},
		{"set by an import *", "T = " + text + "\nfrom other import *\n", "", "T", false},
		{"set by an import * or else here", "try:\n    from pages import *\nexcept ImportError:\n    T = " + text + "\n", "", "T", false},
		{"set here in a branch after an import *", "from pages import *\nif load():\n    T = " + text + "\n", "", "T", false},
		{"set by another file", "PAGE = " + text + "\n", "", "PAGE", false},
		{"set by its text", "T = " + text + "\nglobals()['T'] = load()\n", "", "T", false},
		// Limits: these are constant, and the rule does not ask for them.
		{"name of a name", "", one + "    t = T\n", "t", false},
		{"join with a name", "H = '<h1>x</h1>'\n", "", "H + " + text, false},
		{"text of a call", "from textwrap import dedent\n", one, "dedent(T)", false},
		{"text of a method", "", one, "T.strip()", false},
		{"formatted", "", "", "'<p>%s{{ q }}</p>' % 'x'", false},
		{"constant of another file", "from pages import CARD\n", "", "CARD", false},
		{"set after an import *", "from pages import *\nT = " + text + "\n", "", "T", false},
		{"mix of both joins", "", "", "'<p>' + ('{{ q }}' '</p>')", false},
		{"formatted without a value", "", "", "f'<p>{{{{ q }}}}</p>'", false},
		{"next to a part with a value", "", "", "('<p>{{ q }}' f'{load()}')", false},
		{"entry of a container of the file", "D = {'t': " + text + "}\n", "", "D['t']", false},
		{"attribute of a class", "class Page:\n    t = " + text + "\n", "", "Page.t", false},
		{"same name in another function", "T = " + text + "\ndef other():\n    T = 1\n", "", "T", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files["setup.py"] = "import app\napp.PAGE = load()\n"
			for _, args := range []string{"source=" + tc.text + ", **{'q': q}", "source=" + tc.text + ", **ctx", "**{'source': " + tc.text + ", 'q': q}", "**{'q': q}, **{'source': " + tc.text + "}"} {
				files["app.py"] = aroundFlask + tc.module + "@app.get('/v0')\ndef v0():\n    q = request.args['q']\n    ctx = {'q': q}\n" + tc.body + "    return render_template_string(" + args + ")\n"
				r := pythonReport(t, files)
				gap := slices.ContainsFunc(r.Entries, func(e analysis.EntryPoint) bool {
					return e.Name == "GET /v0" && gapKind(e.Gaps, "template_parse_unresolved")
				})
				raw := slices.ContainsFunc(xssUses(r), func(u analysis.CandidateUse) bool { return u.XSS.Protection == "raw" })
				if kept := len(usesOf(r, "template_injection_candidate", "")) > 0; gap == tc.known || kept == tc.known || raw == tc.known {
					t.Errorf("%s: gap %v, template record %v, raw %v, want each %v", args, gap, kept, raw, !tc.known)
				}
			}
		})
	}
}

// The reader has the source text of a literal. It is known when it is the text that Python has: the
// literal is raw or has no backslash. For any other one the record by position is the one of the text
// as it is spelled, as before, and the gap says that Python can have another one.
func TestPythonInlineArgumentsEscapedText(t *testing.T) {
	const encoded, unknown = "GET /v0 xss=encoded", "GET /v0 xss=unknown"
	for _, tc := range []struct {
		name, text, want string
		known            bool
	}{
		{"no backslash", `"<a class='x'>— {{ q }}</a>"`, encoded, true},
		{"several lines", "'''\n<a\n  class=\"{{ q }}\">x</a>\n'''", encoded, true},
		{"several lines in a tag", "'''<p>{{\n  q\n}}</p>'''", encoded, true},
		{"raw literal", `r'{{ q }}\x7b\x7b q|safe \x7d\x7d'`, encoded, true},
		{"raw literal, upper case", `R'{{ q }}\x7b\x7b q|safe \x7d\x7d'`, encoded, true},
		{"raw bytes", `bR'<p>\d {{ q }}</p>'`, encoded, true},
		{"raw literals joined", `r'<p>\d ' + '{{ q }}</p>'`, encoded, true},
		{"raw literal, setting with an escape", `r'{% autoescape f\x61lse %}{{ q }}'`, unknown, true}, // no text of Jinja
		{"output after the others", `'{{ q }}\x7b\x7b q|safe \x7d\x7d'`, encoded, false},
		{"output with one escape", `'{{ q }}\u007b{ q|safe }}'`, encoded, false},
		{"octal", `'{{ q }}\173{ q|safe }}'`, encoded, false},
		{"tag", `'{\x25 autoescape false %}{{ q }}'`, encoded, false},
		{"tag over two lines", "'{\\\n% autoescape false %}{{ q }}'", encoded, false},
		{"tag over two lines with CR LF", "'{\\\r\n% autoescape false %}{{ q }}'", encoded, false},
		{"attribute", `'\x3ca title="{{ q }}">x</a>'`, encoded, false},
		{"attribute, other escape", `'\u003ca title="{{ q }}">x</a>'`, encoded, false},
		{"filter", `'{{ q|s\x61fe }}'`, unknown, false},
		{"in the second of two", `'{{ q }}' + '\x7b{ q|safe }}'`, encoded, false},
		{"half of a tag in the first of two", `'\N{LEFT CURLY BRACKET}' + '{ q|safe }}{{ q }}'`, encoded, false},
		{"script", `'\x3cscript>{{ q }}</script>'`, encoded, false},
		{"handler of an event", `'<a\nonclick="{{ q }}">x</a>'`, encoded, false},
		// Limits: the page is the same, and the reader does not say so.
		{"end of a line", `'<p>{{ q }}</p>\n'`, encoded, false},
		{"space before a tag", `'<p>\n\t{{ q }}\n</p>'`, encoded, false},
		{"quotes", `'<a class=\"x\">it\'s {{ q }}</a>'`, encoded, false},
		{"attribute on a new line", `'<a\nclass="{{ q }}">x</a>'`, encoded, false},
		{"character", `'<p>\u2014 \xa9 {{ q }}</p>'`, encoded, false},
		{"backslash", `'<p>C:\\x {{ q }}</p>'`, encoded, false},
		{"no escape", `'<p>\d {{ q }}</p>'`, encoded, false},
		{"line that goes on", "'''\\\n<p>{{ q }}</p>'''", encoded, false},
		{"escape in one of two", `r'<p>\d ' + '{{ q }}</p>\n'`, encoded, false},
		{"character by its name", `'<p>\N{COPYRIGHT SIGN} {{ q }}</p>'`, encoded, false},
		{"short octal", `'<p>\0 {{ q }}</p>'`, encoded, false},
		{"line that goes on with CR LF", "'<p>\\\r\n{{ q }}</p>'", encoded, false},
		{"quotes around an output", `'<a class=\"{{ q }}\">x</a>'`, unknown, false},
		{"quotes in a tag", `'<a href="{{ url_for(\'home\') }}">{{ q }}</a>'`, encoded, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			start := aroundFlask + "@app.get('/v0')\ndef v0():\n    q = request.args['q']\n    ctx = {'q': q}\n    return render_template_string("
			for _, args := range []string{tc.text + ", q=q", "source=" + tc.text + ", **{'q': q}", "source=" + tc.text + ", **ctx", "**{'source': " + tc.text + ", 'q': q}"} {
				want, named := tc.want, !strings.HasPrefix(args, tc.text)
				if named && !tc.known {
					want += " xss=raw"
				}
				r := checkEntries(t, start+args+")\n", want)
				gap := slices.ContainsFunc(r.Entries, func(e analysis.EntryPoint) bool {
					return e.Name == "GET /v0" && gapKind(e.Gaps, "template_parse_unresolved")
				})
				if kept := len(usesOf(r, "template_injection_candidate", "")) == 1; gap == tc.known || kept != (named && !tc.known) {
					t.Errorf("%s: gap %v, template record %v", args, gap, kept)
				}
			}
		})
	}
}

// An escape can hide more than a tag: an attribute, for which a value that is escaped for text is
// not escaped, or an event handler in the place that a parent template gives.
func TestPythonInlineArgumentsHiddenPlace(t *testing.T) {
	const quoted, plain = "html.escape(request.args['q'], quote=False)", "request.args['q']"
	for _, tc := range []struct{ name, value, text, positional, named string }{
		{"attribute", quoted, `'\x3ca title="{{ s|safe }}">x</a>'`, "GET /v0 xss=encoded", "GET /v0 xss=encoded xss=unknown"},
		{"attribute, other escape", quoted, `'\u003ca title="{{ s|safe }}">x</a>'`, "GET /v0 xss=encoded", "GET /v0 xss=encoded xss=unknown"},
		{"place in the parent", plain, `'{% extends "attrs.html" %}{% block attrs %}\nonload="init({{ s }})"{% endblock %}'`, "GET /v0 xss=encoded", "GET /v0 xss=encoded xss=raw"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for i, args := range []string{tc.text + ", s=s", "source=" + tc.text + ", **{'s': s}", "**{'source': " + tc.text + ", 's': s}"} {
				r := pythonReport(t, map[string]string{
					"app.py":               "import html\n" + aroundFlask + "@app.get('/v0')\ndef v0():\n    s = " + tc.value + "\n    return render_template_string(" + args + ")\n",
					"templates/attrs.html": "<body {% block attrs %}{% endblock %}>x</body>",
				})
				want := tc.named
				if i == 0 {
					want = tc.positional
				}
				if got := readingEntries(t, r); !slices.Contains(got, want) {
					t.Errorf("%s: %q, want %q", args, got, want)
				}
				if !slices.ContainsFunc(r.Entries, func(e analysis.EntryPoint) bool {
					return e.Name == "GET /v0" && gapKind(e.Gaps, "template_parse_unresolved")
				}) || (len(usesOf(r, "template_injection_candidate", "")) == 1) != (i > 0) {
					t.Errorf("%s: want the gap, and the template record next to a text by name", args)
				}
			}
		})
	}
}

// A text that the function around binds is not accepted: the reader does not say when it runs.
func TestPythonInlineArgumentsTextAround(t *testing.T) {
	r := pythonReport(t, map[string]string{"app.py": around(aroundFlask, "", "    card = '<p>{{ q }}</p>'\n", "        return render_template_string(source=card, **{'q': request.args['q']})\n", "")})
	if len(usesOf(r, "template_injection_candidate", "")) != 1 {
		t.Errorf("the template record is lost: %q", readingEntries(t, r))
	}
}
