package langjs

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

const expressVerbApp = "import express from 'express';\nconst app = express();\n"

func TestExpressVerbGaps(t *testing.T) {
	for _, tc := range []struct{ name, prefix, call, kind string }{
		{"path", "", "app.get(path,h)", "dynamic_path"},
		{"setting", "", "app.get('setting')", ""},
		{"middleware", "", "app.use(gate)", ""},
		{"two handlers", "", "app.use(() => {}, h)", ""},
		{"loop", "for (const gate of handlers) ", "app.use(gate)", "dynamic_registration_unresolved"},
		{"non-use loop", "for (const gate of handlers) ", "app.get(gate)", ""},
		{"computed middleware", "", "app[use](() => {}, h)", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			prefix := expressVerbApp + tc.prefix
			f, call := expressVerbCall(t, prefix+tc.call, tc.call)
			m := f.module
			reg, ok := readRegistration(m.src, call)
			if !ok {
				reg, ok = computedRegistration(m, call)
			}
			if !ok {
				t.Fatal("missing registration")
			}
			var out analysis.AnalysisReport
			f.set.registrationGap(&out, m, reg)
			if tc.kind == "" {
				if len(out.Gaps) != 0 {
					t.Errorf("unexpected gaps %+v", out.Gaps)
				}
				return
			}
			span := analysis.Span{
				File: "calls.js", StartLine: 3, EndLine: 3,
				StartByte: len(prefix), EndByte: len(prefix) + len(tc.call),
			}
			if len(out.Gaps) != 1 || out.Gaps[0].Kind != tc.kind || out.Gaps[0].At != span {
				t.Errorf("gaps %+v, want %s at %+v", out.Gaps, tc.kind, span)
			}
		})
	}
}

// Check the assembled entries separately from inventory. In particular,
// the raw index get wins over its bound value, while verb has no such match.
func TestExpressVerbEntries(t *testing.T) {
	const source = expressVerbApp + `function h(req, res) {}
const verb = 'post', get = 'put';
app.get('/lower',h);
app[get]('/raw',h);
app[verb]('/resolved',h);
app['TRACE']('/upper',h);
app[unknown]('/unknown',h);
app.GET('/other',h);
app.route('/chain').get(h).post(h);
app.use(h);
app.use('/base',h);
app.head('/head',h);
app.options('/options',h);
app.trace('/trace',h);
app.del('/del',h);
app.delete('/delete',h);
app.all('/all',h);
app.patch('/patch',h);
app.put('/put',h);
app.get('setting');
`
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "verbs.ts"), []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	report, err := Analyze(root, "verbs.ts")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"app.get('/lower',h)":       "GET /lower",
		"app[get]('/raw',h)":        "GET /raw",
		"app[verb]('/resolved',h)":  "POST /resolved",
		"app['TRACE']('/upper',h)":  "TRACE /upper",
		"app.GET('/other',h)":       "GET /other",
		"get(h)":                    "GET /chain",
		"post(h)":                   "POST /chain",
		"app.use('/base',h)":        "USE /base",
		"app.head('/head',h)":       "HEAD /head",
		"app.options('/options',h)": "OPTIONS /options",
		"app.trace('/trace',h)":     "TRACE /trace",
		"app.del('/del',h)":         "DELETE /del",
		"app.delete('/delete',h)":   "DELETE /delete",
		"app.all('/all',h)":         "ALL /all",
		"app.patch('/patch',h)":     "PATCH /patch",
		"app.put('/put',h)":         "PUT /put",
	}
	for _, e := range report.Entries {
		text, span := e.Location.Text, e.Location.Span
		methodPath, ok := want[text]
		start := strings.Index(source, text)
		if !ok || e.HTTP == nil || e.HTTP.Method+" "+e.HTTP.Path != methodPath ||
			span.File != "verbs.ts" || start < 0 || span.StartByte != start || span.EndByte != start+len(text) {
			t.Errorf("entry %q at %+v = %+v", text, span, e.HTTP)
		}
		delete(want, text)
	}
	if len(want) != 0 {
		t.Errorf("missing entries %v", want)
	}
	unknown := "app[unknown]('/unknown',h)"
	from := strings.Index(source, unknown)
	var kinds []string
	for _, g := range report.Gaps {
		if g.At.File != "verbs.ts" || g.At.StartByte != from || g.At.EndByte != from+len(unknown) {
			t.Errorf("gap at %+v", g.At)
		}
		kinds = append(kinds, g.Kind)
	}
	if !slices.Equal(kinds, []string{"dynamic_path", "dynamic_registration_unresolved"}) {
		t.Errorf("gaps %v", kinds)
	}
}

func TestExpressVerbHandlers(t *testing.T) {
	for _, v := range expressVerbExamples {
		t.Run(v.name, func(t *testing.T) {
			source := expressVerbApp + "app.all('/p', first); app." + v.name + "('/p', one, two); " +
				"app.post('/q', other); other.post('/p', outside); app.GET('/p', upper); " +
				"app.del('/p', alias); finish(); app.all('/p', late);"
			f, call := expressVerbCall(t, source, "finish()")
			m := f.module
			for _, method := range slices.Compact([]string{v.method, "DELETE", "OTHER"}) {
				want := []string{"first"}
				if v.method == method || v.method == "ALL" {
					want = append(want, "one", "two")
				}
				if method == "DELETE" {
					want = append(want, "alias")
				}
				_, nodes := f.set.generatedAccess(m, call, "app", generatedEndpoint{method: method, path: "/p"})
				var got []string
				for _, n := range nodes {
					text := n.Utf8Text(m.src)
					if int(n.StartByte()) != strings.Index(source, text) {
						t.Errorf("wrong %q at %d", text, n.StartByte())
					}
					got = append(got, text)
				}
				if !slices.Equal(got, want) {
					t.Errorf("%s handlers %q, want %q", method, got, want)
				}
			}
		})
	}
}
