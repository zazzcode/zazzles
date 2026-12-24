package pipeline

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func TestLanguageModulesIsolation(t *testing.T) {
	t.Run("Express", func(t *testing.T) {
		rec := &recordingStages{ran: map[int]bool{}}
		root := filepath.Join(jsTestdata, "express-login")
		report, err := rec.stages().analyze(root, "", nil, Options{})
		if err != nil {
			t.Fatal(err)
		}
		if rec.walks != 1 || len(rec.ran) != 1 || !rec.ran[javascriptRunner] || report.SchemaVersion != analysis.ReportSchemaVersion || report.SensitiveFields == nil {
			t.Errorf("walks %d, runners %v, entries %d, uses %d", rec.walks, rec.ran, len(report.Entries), len(report.Uses))
		}
		t.Logf("walks %d, runners %v, entries %d, uses %d, gaps %d", rec.walks, rec.ran, len(report.Entries), len(report.Uses), len(report.Gaps))
		encoded, err := json.Marshal(report)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(encoded, reportJSON(t, root, Options{})) {
			t.Error("recorded Express scan differs from ordinary analysis")
		}
	})
	js := map[string]string{
		"server.js": "import express from 'express';import {send} from './send.js';const app=express();app.get('/js',(req,res)=>send(res,req.query.next));",
		"send.js":   "export function send(res,next){res.redirect(next)}",
	}
	ts := map[string]string{"server.ts": "import express, {Request,Response} from 'express';const app=express();app.get('/ts',(req:Request,res:Response)=>res.redirect(req.query.next as string));"}
	py := map[string]string{"app.py": "from flask import Flask,request,redirect\napp=Flask(__name__)\n@app.get('/py')\ndef show():\n    return redirect(request.args.get('next'))\n"}
	php := map[string]string{"index.php": "<?php echo $_GET['name'];"}
	mixed := map[string]string{"server.js": js["server.js"], "send.js": js["send.js"], "app.py": py["app.py"], "index.php": php["index.php"]}
	page := map[string]string{
		"app.py":              "from flask import Flask,render_template\napp=Flask(__name__)\n@app.get('/page')\ndef show():\n    return render_template('page.html')\n",
		"templates/page.html": "<html>\n<p>Prefix</p>\n<script>\nfunction render(e){document.body.innerHTML=e.data;}\nwindow.addEventListener('message',render);\n</script>\n</html>",
	}
	config := map[string]string{
		"composer.json": `{"require":{"symfony/framework-bundle":"^6.4"},"autoload":{"psr-4":{"App\\":"src/"}}}`,
		"config/routes.yaml": `page:
  path: /configured
  controller: App\Controller\Page::show
`,
	}
	base := []string{"javascript"}
	all := []string{"javascript", "python", "php"}
	routes := []string{"app.py /py", "index.php /index.php", "server.js /js"}
	jsUses := []string{"open_redirect_candidate send.js:1", "input_validation_candidate server.js:1"}
	pyUses := []string{"open_redirect_candidate app.py:5", "input_validation_candidate app.py:5"}
	phpUses := []string{"xss_candidate index.php:1"}
	for _, tc := range []struct {
		name                   string
		files                  map[string]string
		entry                  string
		runners, routes, sinks []string
	}{
		{"JS", js, "", base, []string{"server.js /js"}, jsUses},
		{"TS", ts, "", base, []string{"server.ts /ts"}, []string{"open_redirect_candidate server.ts:1", "input_validation_candidate server.ts:1"}},
		{"Python", py, "", []string{"javascript", "python"}, []string{"app.py /py"}, pyUses},
		{"PHP", php, "", []string{"javascript", "php"}, []string{"index.php /index.php"}, phpUses},
		{"mixed", mixed, "", all, routes, slices.Concat(jsUses, pyUses, phpUses)},
		{"entry JS", mixed, "server.js", base, routes, jsUses},
		{"entry Python", mixed, "app.py", []string{"python"}, routes, pyUses},
		{"entry PHP", mixed, "index.php", []string{"php"}, routes, phpUses},
		{"embedded", page, "", []string{"javascript", "python"}, []string{"app.py /page"}, []string{"xss_candidate templates/page.html:4"}},
		{"configuration", config, "", base, []string{"config/routes.yaml /configured"}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := writeFixture(t, tc.files)
			report := recordLanguageModules(t, root, tc.entry, tc.runners)
			var sinks []string
			for _, u := range report.Uses {
				sinks = append(sinks, fmt.Sprintf("%s %s:%d", u.Kind, u.Sink.Span.File, u.Sink.Span.StartLine))
			}
			t.Logf("uses %v", sinks)
			if !slices.Equal(sinks, tc.sinks) {
				t.Errorf("sinks %v, want %v", sinks, tc.sinks)
			}
			if tc.name == "embedded" && len(report.Uses) == 1 {
				u := report.Uses[0]
				span := u.Sink.Span
				source := tc.files[span.File]
				if span.StartByte < 0 || span.EndByte > len(source) || span.StartByte >= span.EndByte || source[span.StartByte:span.EndByte] != u.Sink.Text || u.EntryFacts == nil || u.EntryFacts.Location.Span.StartLine != 5 {
					t.Errorf("inline evidence %v, registration %v", span, u.EntryFacts)
				}
			}
			inv, err := Routes(root)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, route := range inv.Routes {
				got = append(got, route.Registration.File+" "+route.PathPattern)
			}
			t.Logf("routes %v", got)
			if !slices.Equal(got, tc.routes) {
				t.Errorf("routes %v, want %v", got, tc.routes)
			}
			if tc.name == "configuration" && !slices.ContainsFunc(inv.Gaps, func(g analysis.Gap) bool {
				return g.Kind == "symfony_controller_unresolved" && g.At.File == "config/routes.yaml"
			}) {
				t.Errorf("configuration gaps: %v", inv.Gaps)
			}
		})
	}
}

func recordLanguageModules(t *testing.T, root, entry string, want []string) *analysis.AnalysisReport {
	t.Helper()
	st := productionStages()
	walks := 0
	walk := st.walkObserved
	st.walkObserved = func(root string, inputs *analysis.InputRecorder) (parse.Inventory, error) {
		walks++
		return walk(root, inputs)
	}
	var calls []string
	for i, run := range st.runners {
		st.runners[i] = func(inv parse.Inventory, selected string, checks []analysis.Check, opts parse.Options) (*analysis.AnalysisReport, error) {
			calls = append(calls, []string{"javascript", "python", "php"}[i])
			if selected != entry {
				t.Errorf("runner entry %q, want %q", selected, entry)
			}
			return run(inv, selected, checks, opts)
		}
	}
	inputs := analysis.NewInputRecorder(root)
	got, err := st.analyze(root, entry, nil, Options{Workers: 1, Inputs: inputs})
	if err != nil {
		t.Fatal(err)
	}
	observed := inputs.Snapshot()
	var reads []string
	for _, input := range observed.Inputs {
		if input.State == "read" && input.Bytes != nil {
			reads = append(reads, input.Path)
		}
	}
	t.Logf("walks %d, selected %v, called %v, reads %v", walks, observed.Runners, calls, reads)
	if entry != "" {
		expected := []string{entry}
		if entry == "server.js" {
			expected = []string{"send.js", entry}
		}
		if !slices.Equal(reads, expected) {
			t.Errorf("read %v, want %v", reads, expected)
		}
	}
	if walks != 1 || !slices.Equal(observed.Runners, slices.Sorted(slices.Values(want))) || !slices.Equal(calls, want) {
		t.Errorf("want one walk and %v", want)
	}
	if got.SchemaVersion != analysis.ReportSchemaVersion || got.SensitiveFields == nil {
		t.Error("missing base report")
	}
	if entry != "" && (len(got.Entries) != 1 || got.Entries[0].Location.Span.File != entry) {
		t.Errorf("expected only %s, got %v", entry, got.Entries)
	}
	plain, err := Analyze(root, entry)
	if err != nil {
		t.Fatal(err)
	}
	a, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(plain)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) {
		t.Error("observed serial and unobserved production reports differ")
	}
	return got
}
