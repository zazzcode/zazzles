package langjs

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

const morganImport = "import access from 'morgan';"
const morganApp = morganImport + "\nimport express from 'express'; const app = express();\n"
const morganRoute = "app.get('/docs', handler)"

// Match a format at a real registration without depending on the route body.
func TestMorganFormats(t *testing.T) {
	for _, tc := range []struct {
		name, args string
		want       bool
	}{
		{"combined", "'combined'", true},
		{"common", "\"common\"", true},
		{"dev", "'dev'", true},
		{"short", "'short'", true},
		{"tiny", "'tiny'", true},
		{"Combined", "'Combined'", false},
		{"Common", "'Common'", false},
		{"Dev", "'Dev'", false},
		{"Short", "'Short'", false},
		{"Tiny", "'Tiny'", false},
		{"empty", "''", false},
		{"space", "' short '", false},
		{"prefix", "'tinylog'", false},
		{"escaped", `'d\x65v'`, false},
		{"template", "`combined`", false},
		{"dynamic", "fmt", false},
		{"joined", "'co' + 'mmon'", false},
		{"comment", "/*format*/ 'common'", false},
		{"second", "'plain', 'dev'", false},
		{"custom", "':method :url :status'", true},
		{"substring", "'x:urls'", true},
		{"capital", "':URL'", false},
		{"absent", "':method'", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			use := "app.use(access(" + tc.args + "))"
			f, route := logExample(t, morganApp+use+";\n"+morganRoute, morganRoute)
			got, binding, format, notes := f.set.requestLogger(f.module, route, "app", "/docs")
			if got == nil {
				if tc.want || binding != (analysis.Evidence{}) || format != (analysis.Evidence{}) || len(notes) != 0 {
					t.Fatalf("no registration for %s, binding %+v, format %+v, notes %+v", tc.args, binding, format, notes)
				}
				return
			}
			if !tc.want || got.Utf8Text(f.module.src) != use || binding.Text != morganImport || format.Text != tc.args || len(notes) != 0 {
				t.Errorf("registration for %s, binding %+v, format %+v, notes %+v", tc.args, binding, format, notes)
			}
		})
	}
}

func TestMorganRegistrations(t *testing.T) {
	const first = "app.use(access('tiny'))"
	const second = "app.use(access('short'))"
	for _, tc := range []struct {
		name, body, want string
	}{
		{"order", first + ";" + second + ";" + morganRoute, first},
		{"miss", "app.use(access('other'));" + second + ";" + morganRoute, second},
		{"late", morganRoute + ";" + first, ""},
		{"receiver", "other.use(access('tiny'));" + morganRoute, ""},
		{"module", "import other from 'elsewhere';app.use(other('tiny'));" + morganRoute, ""},
		{"named", "import {logger} from 'morgan';app.use(logger('tiny'));" + morganRoute, ""},
		{"shadow", "function setup(access){" + first + ";" + morganRoute + "}", ""},
		{"scope", first + ";function setup(){" + morganRoute + "}", ""},
		{"prefix", "app.use('/other', access('tiny'));" + second + ";" + morganRoute, second},
		{"wildcard", "app.use('*', access('dev'));" + morganRoute, "app.use('*', access('dev'))"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, route := logExample(t, morganApp+tc.body, morganRoute)
			call, _, _, _ := f.set.requestLogger(f.module, route, "app", "/docs")
			if got := textNode(call, f.module.src); got != tc.want {
				t.Errorf("selected %q, want %q", got, tc.want)
			}
		})
	}
}

// Two registrations share the same format. Pin the first occurrence and
// the order of the option and registration notes, including their spans.
func TestMorganEvidence(t *testing.T) {
	const option = "{skip: omit}"
	const use = "app.use(access('dev', " + option + "))"
	const source = morganApp + "if (active) { " + use + " }\napp.use(access('dev'))\n" + morganRoute
	f, route := logExample(t, source, morganRoute)
	call, binding, format, notes := f.set.requestLogger(f.module, route, "app", "/docs")
	span := func(text string, line int) analysis.Span {
		start := strings.Index(source, text)
		return analysis.Span{File: "calls.js", StartByte: start, EndByte: start + len(text), StartLine: line, EndLine: line}
	}
	wantImport := analysis.Evidence{Kind: "logger_binding", Text: morganImport, Span: span(morganImport, 1), SHA256: f.module.hash}
	wantFormat := analysis.Evidence{Kind: "log_format", Text: "'dev'", Span: span("'dev'", 3), SHA256: f.module.hash}
	if textNode(call, f.module.src) != use || binding != wantImport || format != wantFormat {
		t.Errorf("selected %q, binding %+v, format %+v", textNode(call, f.module.src), binding, format)
	}
	if len(notes) != 2 || notes[0].Kind != "log_request_line_conditional" || notes[1].Kind != "log_request_line_conditional" ||
		notes[0].At != span(option, 3) || notes[1].At != span(use, 3) {
		t.Errorf("registration notes out of order or misplaced: %+v", notes)
	}
}

// In one use call the wrapped literal is not eligible. Keep the first
// recognized format among the remaining arguments.
func TestMorganTypeScript(t *testing.T) {
	const use = "app.use(access('dev' as string), access('common'), access('short'))"
	f := independentModule(t, "formats.ts", morganApp+use+";\n"+morganRoute)
	root := f.module.tree.RootNode()
	route := root.NamedChild(root.NamedChildCount() - 1).NamedChild(0)
	if textNode(route, f.module.src) != morganRoute {
		t.Fatal("missing route")
	}
	call, _, format, _ := f.set.requestLogger(f.module, route, "app", "/docs")
	if textNode(call, f.module.src) != use || format.Text != "'common'" {
		t.Errorf("selected %q, format %+v", textNode(call, f.module.src), format)
	}
}
