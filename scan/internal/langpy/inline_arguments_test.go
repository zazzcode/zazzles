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
			if tc.open || tc.name == "in a branch" { // no value is known where the branch is not taken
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
