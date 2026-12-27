package langpy

import "testing"

func TestPythonJinjaRenderBindings(t *testing.T) {
	const start = aroundFlask + "import html\nfrom jinja2 import Template\n@app.get('/v0')\ndef v0():\n    key='q'\n    return "
	const render = ", autoescape=True).render(q=request.args['q'], part="
	for _, tc := range []struct{ name, source, want string }{
		{"escaped close", "Template('<script>{{ part|safe }}{{ q }}'" + render + "html.escape('</script>'))", "unknown"},
		{"escaped open", "Template('{{ part|safe }}{{ q }}</script>'" + render + "html.escape('<script>'))", "encoded"},
		{"inline flag", "render_template_string('{% autoescape  on %}{{ q }}{% endautoescape %}', on=False, q=request.args['q'])", "unknown"},
		{"inline tab", "render_template_string('{% autoescape\\ton %}{{ q }}{% endautoescape %}', on=False, q=request.args['q'])", "unknown"},
		{"literal flag", "render_template_string('{% autoescape True %}{{ q }}{% endautoescape %}', q=request.args['q'])", "encoded"},
	} {
		t.Run(tc.name, func(t *testing.T) { checkEntries(t, start+tc.source+"\n", "GET /v0 xss="+tc.want) })
	}
	for _, src := range []string{
		"{'q':request.args['first'], key:request.args['second']}",
		"{'q':request.args['first'], 'q':request.args['second']}",
		"{'q':request.args['first'], **{'q':request.args['second']}}",
	} {
		r := pythonReport(t, map[string]string{"app.py": start + "Template('{{ q|safe }}', autoescape=True).render(" + src + ")\n"})
		u := usesOf(r, "xss_candidate", "")
		if len(u) != 1 || len(u[0].Dependencies) != 2 || !gapKind(u[0].Gaps, "template_output_unresolved") {
			t.Errorf("%s: keep both fields and the reason for uncertainty", src)
		}
	}
}
