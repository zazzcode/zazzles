package langpy

import (
	"strings"
	"testing"
)

func TestPythonJinjaRender(t *testing.T) {
	const start = aroundFlask + "import jinja2\n@app.get('/v0')\ndef v0():\n    page = jinja2.Template("
	const end = ")\n    return page.render(label=request.args['q'])\n"
	const ordinary = "'<p>{{ label }}</p>'"
	for _, tc := range []struct{ name, src, option, want string }{
		{"safe", "'<p>{{ label|safe }}</p>'", "True", "raw"},
		{"plain", ordinary, "True", "encoded"},
		{"disabled inside", "'{% autoescape false %}{{ label }}{% endautoescape %}'", "True", "raw"},
		{"force", "'{{ label|forceescape }}'", "False", "encoded"},
		{"disabled", ordinary, "False", "raw"},
		{"unknown option", ordinary, "settings", "unknown"},
		{"file", "open('card.html').read()", "True", "unknown"},
		{"opaque transform", "transform('<p>{{ label }}</p>')", "True", "unknown"},
		{"custom delimiters", ordinary + ", variable_start_string='[['", "True", "unknown"},
		{"unknown helper", "read_page()", "True", "unknown"},
		{"other filter", "'{{ label|convert }}'", "True", "unknown"},
		{"complex output", "'{{ show(label) }}'", "True", "unknown"},
		{"active context", "'<script>{{ label }}</script>'", "True", "unknown"},
		{"keyword", "source='<p>{{ label|safe }}</p>'", "True", "raw"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkEntries(t, start+tc.src+", autoescape="+tc.option+end, "GET /v0 xss="+tc.want)
		})
	}
	checkEntries(t, start+ordinary+end, "GET /v0 xss=raw")
	checkEntries(t, start+"'{{ label }} {{ title|safe }}', autoescape=True)\n    return page.render(label='ok', title=request.args['title'])\n", "GET /v0 xss=raw")
}

func TestPythonJinjaRenderInputs(t *testing.T) {
	const start = aroundFlask + "from jinja2 import Template\n@app.get('/v0')\ndef v0():\n    return Template("
	const render = ",autoescape=True).render(label=request.args['value'])\n"
	for _, source := range []string{"request.args['template']", "source=request.args['template']"} {
		r := checkEntries(t, start+source+render, "GET /v0 xss=raw")
		if len(usesOf(r, "template_injection_candidate", "")) != 1 {
			t.Error("missing template source record")
		}
	}
	checkEntries(t, start+"'{{ absent }}{{ label|safe }}'"+render, "GET /v0 xss=raw")
	checkEntries(t, start+"'{{ label }}{{ label|safe }}'"+render, "GET /v0 xss=raw")
	active := checkEntries(t, start+"'<script>{{ label }}</script>'"+render, "GET /v0 xss=unknown")
	if u := usesOf(active, "xss_candidate", ""); len(u) != 1 || u[0].XSS.OutputContext != "script" {
		t.Error("script context was lost")
	}
	checkEntries(t, start+"'"+strings.Repeat("{{ label }}", 129)+"'"+render, "GET /v0 xss=unknown")
	r := checkEntries(t, start+"unread()"+render, "GET /v0 xss=unknown")
	if u := usesOf(r, "xss_candidate", ""); len(u) != 1 || !gapKind(u[0].Gaps, "template_output_unresolved") {
		t.Error("missing gap for unread template text")
	}
}

func TestPythonJinjaRenderContexts(t *testing.T) {
	const start = aroundFlask + "from jinja2 import Template\n@app.get('/v0')\ndef v0():\n    return Template("
	const render = ").render(a=request.args.get('first'), b=request.args.get('second'))\n"
	checkEntries(t, start+"'{# {% autoescape true %} #}{{ a }}'"+render, "GET /v0 xss=raw")
	checkEntries(t, start+"'{% autoescape\tfalse %}{{ a }}{% endautoescape %}', autoescape=True"+render, "GET /v0 xss=raw")
	for _, src := range []string{
		"'{% set a = b %}{{ a|safe }}'",
		"'{{ a }} [[ b ]]', variable_start_string='[[', variable_end_string=']]'",
	} {
		r := checkEntries(t, start+src+render, "GET /v0 xss=unknown")
		u := usesOf(r, "xss_candidate", "")
		if len(u) != 1 || len(u[0].Gaps) == 0 || len(u[0].Dependencies) != 2 ||
			u[0].Dependencies[0].Source.Span.StartByte != strings.Index(start+src+render, "request.args") ||
			u[0].Dependencies[1].Source.Span.StartByte != strings.LastIndex(start+src+render, "request.args") {
			t.Errorf("%s must keep both render inputs with a gap", src)
		}
	}
	source := start + "'{{ a }}<script>{{ b }}</script>',autoescape=True" + render
	r := checkEntries(t, source, "GET /v0 xss=unknown")
	u := usesOf(r, "xss_candidate", "")
	if len(u) != 1 || len(u[0].XSS.Paths) != 2 {
		t.Fatal("expected two render paths")
	}
	for _, p := range u[0].XSS.Paths {
		src := u[0].Dependencies[p.Dependency].Source.Span.StartByte
		if !(src == strings.Index(source, "request.args") && p.OutputContext == "html_text" && p.Protection == "encoded" ||
			src == strings.LastIndex(source, "request.args") && p.OutputContext == "script" && p.Protection == "unknown") {
			t.Errorf("%d got %s %s", src, p.OutputContext, p.Protection)
		}
	}
}

func TestPythonJinjaRenderPlacement(t *testing.T) {
	const start = aroundFlask + "from jinja2 import Template\n@app.get('/v0')\ndef v0():\n    text = Template("
	const end = ",autoescape=True).render(q=request.args['value'], on=False)\n    return "
	for _, tc := range []struct{ name, template, result, context string }{
		{"variable setting", "{% autoescape on %}{{ q }}{% endautoescape %}", "text", ""},
		{"comment", "<scr{# note #}ipt>{{ q }}</script>", "text", "script"},
		{"whitespace control", "<scr  {#- note -#}  ipt>{{ q }}</script>", "text", "script"},
		{"directive", "<scr{% autoescape true %}ipt>{{ q }}{% endautoescape %}</script>", "text", "script"},
		{"outer script", "{{ q }}", "f'<script>{text}</script>'", "script"},
		{"outer link", "{{ q }}", "f'<a href=\"{text}\">'", "url"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := checkEntries(t, start+"'"+tc.template+"'"+end+tc.result+"\n", "GET /v0 xss=unknown")
			u := usesOf(r, "xss_candidate", "")
			if len(u) != 1 || len(u[0].XSS.Paths) != 1 {
				t.Fatal("expected one render path")
			}
			path := u[0].XSS.Paths[0]
			if tc.context == "" {
				if len(u[0].Gaps) == 0 {
					t.Error("missing gap for variable option")
				}
			} else if u[0].XSS.OutputContext != tc.context || path.OutputContext != tc.context || path.Protection != "unknown" {
				t.Errorf("output %s, path %s %s", u[0].XSS.OutputContext, path.OutputContext, path.Protection)
			}
		})
	}
}
