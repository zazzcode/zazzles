package langpy

import (
	"slices"
	"strings"
	"sync/atomic"
	"testing"
)

// inlinePage is what a scan says about the one route of a program.
type inlinePage struct {
	protections []string // of its HTML records
	sources     []string // the request reads in its HTML and template records
	gap         bool     // on the route, at the line of the render call
	unread      bool     // the report has a gap for an output of the template
}

// holds reports that each request read of the other page is here, or the container it reads from.
func (p inlinePage) holds(other inlinePage) bool {
	return !slices.ContainsFunc(other.sources, func(s string) bool {
		return !slices.ContainsFunc(p.sources, func(own string) bool { return strings.HasPrefix(s, own) })
	})
}

func readInlinePage(t *testing.T, body, call string) inlinePage {
	t.Helper()
	if !strings.Contains(body, "RENDER") {
		body += "    RENDER\n"
	}
	source := aroundFlask + "from markupsafe import Markup\nfrom pages import layout\n@app.get('/v0')\ndef v0():\n    q = request.args['q']\n" + body
	line := strings.Count(source[:strings.Index(source, "RENDER")], "\n") + 1
	source = strings.Replace(source, "RENDER", "return render_template_string("+call+")", 1)
	r := pythonReport(t, map[string]string{"app.py": source})
	page := inlinePage{}
	for _, g := range r.Gaps {
		page.unread = page.unread || g.Kind == "template_output_unresolved" || g.Kind == "template_binding_unresolved"
	}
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
				page.sources = append(page.sources, d.Source.Text)
			}
		}
	}
	return page
}

// TestPythonInlineArgumentsAgreeWithNamedForm builds each program twice: data and text given in
// some way, and the same with the text by position and the data by name. Another way to pass the
// arguments may cost precision. It may not credit an escape that the named form does not have, lose
// a raw value without the gap at the call, lose a request read at all, or leave nothing. A text
// that is not known always has the gap.
func TestPythonInlineArgumentsAgreeWithNamedForm(t *testing.T) {
	const ctx, list = "    ctx = {'q': q}\n", "    items = [escape(q)]\n    ctx = {'q': items}\n"
	const safe, nested = "    ctx = {'q': escape(q)}\n", "    ctx = {'q': {'name': q}}\n"
	// named is the value that the name q has in the template. Without one it cannot be written
	// as a value, and no output of it can be settled as escaped.
	datas := []struct {
		name, body, unpacked, named string
		notHeld                     bool // the reader does not have the value, so only the gap says it
	}{
		{"literal", "", "**{'q': q}", "q", false},
		{"literal, escaped", "", "**{'q': escape(q)}", "escape(q)", false},
		{"literal, nested", "", "**{'q': {'name': q}}", "{'name': q}", false},
		{"assigned", ctx, "**ctx", "q", false},
		{"assigned, nested", nested, "**ctx", "{'name': q}", false},
		{"entry set", safe + "    ctx['q'] = q\n", "**ctx", "q", false},
		{"entry set to markup", nested + "    ctx['q'] = Markup(q)\n", "**ctx", "Markup(q)", false},
		{"nested, updated", nested + "    ctx.update(load())\n", "**ctx", "", false},
		{"changed inside", safe + "    def change():\n        ctx['q'] = q\n    change()\n", "**ctx", "q", false},
		{"list, append", list + "    items.append(q)\n", "**ctx", "items", false},
		{"list, +=", list + "    items += [q]\n", "**ctx", "items", false},
		{"list, element", list + "    items[0] = q\n", "**ctx", "[q]", false},
		{"list, handed on", list + "    fill(items, q)\n", "**ctx", "items", false},
		{"list, changed inside", "    items = [escape(q)]\n    def fill():\n        items.append(q)\n    ctx = {'q': items}\n    fill()\n", "**ctx", "[q]", false},
		{"request", "", "**request.args", "request.args['q']", false},
		{"request, json", "    data = request.get_json()\n", "**data", "", false},
		{"request, copy", "", "**request.args.to_dict()", "", false},
		{"merged with the request", "", "**({'q': ''} | request.args)", "request.args['q']", false},
		{"merged over an escape", "", "**({'q': escape(q)} | {'q': request.form['z']})", "request.form['z']", false},
		{"request unpacked inside", "", "**{'q': '', **request.args}", "request.args['q']", true},
		{"used in the other branch", "    if load():\n        ctx = {'q': q}\n        RENDER\n    else:\n        log(q)\n    return ''\n", "**ctx", "q", false},
		{"used in the handler of an error", "    try:\n        ctx = {'q': q}\n        RENDER\n    except ValueError:\n        log(q)\n    return ''\n", "**ctx", "q", false},
		{"used later in a loop", "    ctx = {'q': q}\n    for i in load():\n        if i:\n            RENDER\n        log(q)\n    return ''\n", "**ctx", "q", false},
		{"dict call", "", "**dict(q=q)", "", false},
		{"helper", "", "**build(q)", "", false},
		{"comprehension", "", "**{k: q for k in ['q']}", "", false},
	}
	outputs := []string{"{{ q }}", "{{ q|safe }}", "{{ q|e }}", "{{ q.name }}", "{{ q.name|safe }}", "{{ q + 1 }}", "{% for i in q %}{{ i|safe }}{% endfor %}"}
	type template struct {
		body, text string
		known      bool
	}
	texts := []template{{"", "load()", false}, {"    T = open('x').read()\n", "T", false}, {"", "layout('<p>{{ q }}</p>')", false}}
	for _, output := range outputs {
		texts = append(texts, template{"", "'<p>" + output + "</p>'", true})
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
						case !text.known && !page.gap || !text.known && data.named != "" && !control.gap:
							wrong = "no gap for a text that is not known"
						case !page.holds(control) && !data.notHeld:
							wrong = "a request read is lost"
						case len(page.sources) == 0 && !page.gap && !(place.name == "by position" && page.unread):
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
