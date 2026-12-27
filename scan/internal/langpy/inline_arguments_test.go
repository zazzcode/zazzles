package langpy

import "testing"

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

func TestPythonInlineArgumentsMutation(t *testing.T) {
	const start = aroundFlask + "@app.get('/v0')\ndef v0():\n    data = {'q': 'fixed'}\n"
	const end = "\n    return render_template_string(source='{{ q|safe }}', **data)\n"
	for _, change := range []string{"data.update(q=request.args['q'])", "data['q'] = request.args['q']", "edit(data)"} {
		r := pythonReport(t, map[string]string{"app.py": start + "    " + change + end})
		found := false
		for _, e := range r.Entries {
			if e.Name == "GET /v0" && gapKind(e.Gaps, "template_binding_unresolved") {
				found = true
			}
		}
		if !found {
			t.Errorf("mutation %q lost the mapping gap", change)
		}
	}
}

func TestPythonInlineArgumentsScope(t *testing.T) {
	const setup = "    ctx = {'q': request.args['q']}\n"
	const end = "    return render_template_string('{{ q|safe }}', **ctx)\n"
	source := aroundFlask + "@app.get('/a')\ndef changed():\n" + setup + "    edit(ctx)\n" + end +
		"@app.get('/b')\ndef stable():\n" + setup + end +
		"@app.get('/c')\ndef outer():\n" + setup + "    def child():\n        ctx = {}\n        edit(ctx)\n" + end +
		"@app.get('/d')\ndef shared():\n" + setup + "    def edit_local():\n        edit(ctx)\n    edit_local()\n" + end
	r := pythonReport(t, map[string]string{"app.py": source})
	want := map[string]bool{"GET /a": true, "GET /b": false, "GET /c": false, "GET /d": true}
	for _, e := range r.Entries {
		if open, ok := want[e.Name]; ok {
			if gapKind(e.Gaps, "template_binding_unresolved") != open {
				t.Errorf("%s should have gap = %v", e.Name, open)
			}
			delete(want, e.Name)
		}
	}
	if len(want) > 0 {
		t.Errorf("missing routes %v", want)
	}
}

func TestPythonInlineArgumentsDefaults(t *testing.T) {
	const head = aroundFlask + "@app.get('/v0')\ndef v0():\n    ctx = {'q': request.args['q']}\n"
	const end = "\n    return render_template_string('{{ q|safe }}', **ctx)\n"
	for _, tc := range []struct {
		declaration string
		open        bool
	}{
		{"def child(ctx=edit(ctx)): pass", true},
		{"def child(ctx: str=edit(ctx)): pass", true},
		{"def child(ctx=None): edit(ctx)", false},
		{"def child(ctx): edit(ctx)", false},
		{"child = lambda ctx=edit(ctx): 1", true},
		{"child = lambda ctx=None: edit(ctx)", false},
	} {
		r := pythonReport(t, map[string]string{"app.py": head + "    " + tc.declaration + end})
		var got bool
		for _, e := range r.Entries {
			if e.Name == "GET /v0" {
				got = gapKind(e.Gaps, "template_binding_unresolved")
			}
		}
		if got != tc.open {
			t.Errorf("%q mapping gap = %v, want %v", tc.declaration, got, tc.open)
		}
	}
}
