package langpy

import "testing"

func TestPythonJinjaRenderVerifiedValues(t *testing.T) {
	const start = aroundFlask + "from jinja2 import Template\n@app.get('/v0')\ndef v0():\n    return "
	for _, tc := range []struct {
		name, expr string
		count      int
	}{
		{"closing tag in comment", "Template('<script>{{ part|safe }}{{ q }}', autoescape=True).render(part=Template('{# </script> #}').render(), q=request.args['q'])", 1},
		{"opening tag in comment", "Template('{{ part|safe }}{{ q }}</script>', autoescape=True).render(part=Template('{# <script> #}').render(), q=request.args['q'])", 1},
		{"changed template", "Template('{{ Q }}'.lower(), autoescape=True).render(Q=request.args['first'],q=request.args['second'])", 2},
		{"changed mapping", "Template('{{ row.q|safe }}').render(row=opaque({'q':request.args['first'],'other':request.args['second']}))", 2},
		{"nested partial", "Template('{{ row.data.q|safe }}').render(row={'data':{key:request.args['first'],'q':request.args['second']}})", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := pythonReport(t, map[string]string{"app.py": start + tc.expr + "\n"})
			u := usesOf(r, "xss_candidate", "")
			if len(u) != 1 || len(u[0].Dependencies) != tc.count || u[0].XSS.Protection != "unknown" || !gapKind(u[0].Gaps, "template_output_unresolved") {
				t.Errorf("expected %d inputs and a placement or binding gap, got %v", tc.count, readingEntries(t, r))
			}
		})
	}
	checkEntries(t, start+"render_template_string('{% autoescape false %}{# {% autoescape True %} #}{{ q }}{% endautoescape %}', q=request.args['q'])\n", "GET /v0 xss=raw")
	checkEntries(t, start+"Template('{{ row.data.q|safe }}',autoescape=True).render(row={'data':{'q':request.args['q']}})\n", "GET /v0 xss=raw")
}
