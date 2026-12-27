package langpy

import (
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// inlinePage is what a scan says about the one route of a program.
type inlinePage struct {
	protections []string // of its HTML records
	sources     int      // distinct request sources of its HTML and template records
	gap         bool     // on the route, at the line of the render call
}

func (p inlinePage) nothing() bool { return p.sources == 0 && !p.gap }

func readInlinePage(t *testing.T, body, call string) inlinePage {
	t.Helper()
	source := aroundFlask + "from markupsafe import Markup\n@app.get('/v0')\ndef v0():\n    q = request.args['q']\n" + body + "    return render_template_string(" + call + ")\n"
	line := strings.Count(source, "\n")
	r := pythonReport(t, map[string]string{"app.py": source})
	page, sources := inlinePage{}, map[analysis.Span]bool{}
	for _, e := range r.Entries {
		if e.Name != "GET /v0" {
			continue
		}
		for _, g := range e.Gaps {
			page.gap = page.gap || g.At.StartLine == line && (g.Kind == "template_binding_unresolved" || g.Kind == "template_parse_unresolved")
		}
		for _, u := range r.Uses {
			if u.EntryID != e.ID || u.XSS == nil && u.Kind != "template_injection_candidate" {
				continue
			}
			if u.XSS != nil {
				page.protections = append(page.protections, u.XSS.Protection)
			}
			for _, d := range u.Dependencies {
				sources[d.Source.Span] = true
			}
		}
	}
	page.sources = len(sources)
	return page
}

// TestPythonInlineArgumentsAgreeWithNamedForm builds each program twice: data and text given in
// some way, and the same with the text by position and the data by name. Another way to pass the
// arguments may cost precision. It may not credit an escape that the named form does not have,
// lose a raw value or a source without the gap at the call, or leave nothing.
func TestPythonInlineArgumentsAgreeWithNamedForm(t *testing.T) {
	const ctx, list = "    ctx = {'q': q}\n", "    items = [escape(q)]\n    ctx = {'q': items}\n"
	const safe, nested = "    ctx = {'q': escape(q)}\n", "    ctx = {'q': {'name': q}}\n"
	// named is the value that the name q has in the template. Without one it cannot be written
	// as a value, and no output of it can be settled as escaped.
	datas := []struct{ name, body, unpacked, named string }{
		{"literal", "", "**{'q': q}", "q"},
		{"literal, escaped", "", "**{'q': escape(q)}", "escape(q)"},
		{"literal, nested", "", "**{'q': {'name': q}}", "{'name': q}"},
		{"assigned", ctx, "**ctx", "q"},
		{"assigned, nested", nested, "**ctx", "{'name': q}"},
		{"grouped", ctx, "**(ctx)", "q"},
		{"entry set", safe + "    ctx['q'] = q\n", "**ctx", "q"},
		{"entry set to markup", nested + "    ctx['q'] = Markup(q)\n", "**ctx", "Markup(q)"},
		{"nested, updated", nested + "    ctx.update(load())\n", "**ctx", ""},
		{"changed inside", safe + "    def change():\n        ctx['q'] = q\n    change()\n", "**ctx", "q"},
		{"list, append", list + "    items.append(q)\n", "**ctx", "items"},
		{"list, +=", list + "    items += [q]\n", "**ctx", "items"},
		{"list, element", list + "    items[0] = q\n", "**ctx", "[q]"},
		{"list, handed on", list + "    fill(items, q)\n", "**ctx", ""},
		{"list, changed inside", "    items = [escape(q)]\n    def fill():\n        items.append(q)\n    ctx = {'q': items}\n    fill()\n", "**ctx", "[q]"},
		{"request", "", "**request.args", "request.args['q']"},
		{"request, json", "    data = request.get_json()\n", "**data", ""},
		{"request, copy", "", "**request.args.to_dict()", ""},
		{"dict call", "", "**dict(q=q)", ""},
		{"helper", "", "**build(q)", ""},
		{"comprehension", "", "**{k: q for k in ['q']}", ""},
	}
	outputs := []string{"{{ q }}", "{{ q|safe }}", "{{ q|e }}", "{{ q.name }}", "{{ q.name|safe }}", "{{ q + 1 }}", "{% for i in q %}{{ i|safe }}{% endfor %}"}
	texts := []struct{ body, text string }{{"", "load()"}, {"    T = open('x').read()\n", "T"}}
	for _, output := range outputs {
		texts = append(texts, struct{ body, text string }{"", "'<p>" + output + "</p>'"})
	}
	places := []struct {
		name string
		call func(text, data string) string
	}{
		{"by position", func(text, data string) string { return text + ", " + data }},
		{"by name", func(text, data string) string { return "source=" + text + ", " + data }},
		{"in a mapping", func(text, data string) string { return data + ", **{'source': " + text + "}" }},
	}
	var programs, failed atomic.Int32
	defer func() { t.Logf("%d of %d programs fail", failed.Load(), programs.Load()) }()
	t.Run("programs", func(t *testing.T) {
		for _, data := range datas {
			t.Run(data.name, func(t *testing.T) {
				t.Parallel()
				for _, text := range texts {
					body, control := text.body+data.body, inlinePage{}
					if data.named != "" {
						control = readInlinePage(t, body, text.text+", q="+data.named)
					}
					for _, place := range places {
						programs.Add(1)
						page := readInlinePage(t, body, place.call(text.text, data.unpacked))
						wrong := ""
						switch {
						case slices.Contains(page.protections, "encoded") && !slices.Contains(control.protections, "encoded"):
							wrong = "an escape that the named form does not have"
						case !page.gap && slices.Contains(control.protections, "raw") && !slices.Contains(page.protections, "raw"):
							wrong = "a raw value is lost without a gap"
						case !page.gap && page.sources < control.sources:
							wrong = "a source is lost without a gap"
						case page.nothing() && !(place.name == "by position" && data.named != "" && control.nothing()):
							wrong = "nothing"
						}
						if wrong != "" {
							failed.Add(1)
							t.Errorf("text %s %s: %s: %+v, named form %+v", place.name, text.text, wrong, page, control)
						}
					}
				}
			})
		}
	})
}
