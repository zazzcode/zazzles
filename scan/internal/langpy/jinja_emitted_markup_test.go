package langpy

import "testing"

func TestPythonJinjaRenderEmittedMarkup(t *testing.T) {
	const start = aroundFlask + "from jinja2 import Template\n@app.get('/v0')\ndef v0():\n    return Template("
	const end = ",autoescape=True).render(q=request.args['q'], start="
	for _, tc := range []struct{ name, template, prefix, want, context string }{
		{"literal opener", "{{ start|safe }}{{ q }}</script>", "'<script>'", "unknown", "script"},
		{"literal text", "{{ start|safe }}{{ q }}", "'<p>'", "encoded", "html_text"},
		{"escaped opener", "{{ start }}{{ q }}</script>", "'<script>'", "encoded", "html_text"},
		{"explicit escape then safe", "{{ q|escape|safe }}", "''", "encoded", "html_text"},
		{"safe then escape", "{{ q|safe|e }}", "''", "raw", "html_text"},
		{"force then safe", "{{ q|forceescape|safe }}", "''", "encoded", "html_text"},
		{"unknown prefix", "{{ start|safe }}{{ q }}", "get_prefix()", "unknown", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := checkEntries(t, start+"'"+tc.template+"'"+end+tc.prefix+")\n", "GET /v0 xss="+tc.want)
			u := usesOf(r, "xss_candidate", "")
			if len(u) != 1 || tc.context != "" && u[0].XSS.OutputContext != tc.context || tc.context == "" && !gapKind(u[0].Gaps, "template_output_unresolved") {
				t.Errorf("expected %s with placement or gap", tc.context)
			}
		})
	}
}
func TestPythonJinjaRenderEscapedSource(t *testing.T) {
	const source = aroundFlask + "from jinja2 import Template\n@app.get('/v0')\ndef v0():\n    return Template('{{ a }}\\x7b\\x7b b|safe }}',autoescape=True).render(a=request.args['a'], b=request.args['b'])\n"
	u := usesOf(pythonReport(t, map[string]string{"app.py": source}), "xss_candidate", "")
	if len(u) != 1 || len(u[0].Dependencies) != 2 || u[0].XSS.Protection != "unknown" || !gapKind(u[0].Gaps, "template_output_unresolved") {
		t.Error("keep both fields and explain why template spelling is uncertain")
	}
}
