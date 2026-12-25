package pipeline

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestWebUIContexts compares external scripts at the same path before and
// after adding a server. The template names establish layout only.
func TestWebUIContexts(t *testing.T) {
	const java = `class Page { String view() { return "page"; } }`
	const python = `from flask import Flask
app = Flask(__name__)
@app.get('/page')
def page():
    return 'Ready'
`
	const php = `<?php echo "Ready";`
	for _, tc := range []struct {
		name, ui, backend, source, template string
	}{
		{"JavaMVC", "src/main/resources/static/page.js", "src/main/java/Page.java", java, "src/main/resources/templates/page.html"},
		{"JavaSPA", "ui/src/page.ts", "api/src/main/java/Page.java", java, ""},
		{"PythonMVC", "site/static/page.js", "site/app.py", python, "site/templates/page.html"},
		{"PythonSPA", "ui/src/page.ts", "api/app.py", python, ""},
		{"DrupalTheme", "web/themes/custom/site/js/view.js", "web/index.php", php, "web/themes/custom/site/templates/page.html.twig"},
		{"SymfonyAssets", "assets/page.js", "public/index.php", php, "templates/page.html.twig"},
		{"PHPSPA", "ui/src/page.ts", "api/index.php", php, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			script := `const label = document.getElementById("status");`
			if filepath.Ext(tc.ui) == ".ts" {
				script = `const label: HTMLElement = document.getElementById("status")!;`
			}
			files := map[string]string{tc.ui: script + `
window.addEventListener("click", () => { label.textContent = "Ready"; });`}
			if tc.template != "" {
				files[tc.template] = `<p id="status">Waiting</p><script src="/` + tc.ui + `"></script>`
			}
			root := writeFixture(t, files)
			baseline := browserRecords(t, webScan(t, root, "", tc.ui, true), tc.ui)
			path := filepath.Join(root, tc.backend)
			if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(tc.source), 0644); err != nil {
				t.Fatal(err)
			}
			backend := webScan(t, root, tc.backend, tc.ui, false)
			mixed := webScan(t, root, "", tc.ui, true)
			checkWebBackend(t, tc.backend, backend, mixed)
			frontend := webScan(t, root, tc.ui, tc.ui, true)
			if len(frontend.Entries) != 1 || len(frontend.Callables) != 1 {
				t.Fatal("UI selector included the backend")
			}
			for _, r := range []*analysis.AnalysisReport{mixed, frontend} {
				if !bytes.Equal(baseline, browserRecords(t, r, tc.ui)) {
					t.Fatal("backend changed browser records")
				}
			}
		})
	}
}

func webScan(t *testing.T, root, entry, ui string, readUI bool) *analysis.AnalysisReport {
	t.Helper()
	var first []byte
	var report *analysis.AnalysisReport
	for _, workers := range []int{1, 2, 0} {
		inputs := analysis.NewInputRecorder(root)
		r, err := AnalyzeWithOptions(root, entry, nil, Options{Workers: workers, Inputs: inputs})
		if err != nil {
			t.Fatal(err)
		}
		snapshot := inputs.Snapshot()
		if slices.Contains(snapshot.Runners, "javascript") != readUI {
			t.Fatalf("entry %q runners %v", entry, snapshot.Runners)
		}
		if !slices.ContainsFunc(snapshot.Inputs, func(o analysis.InputObservation) bool {
			if o.Path != ui {
				return false
			}
			if readUI {
				return o.State == "read"
			}
			return o.State == "excluded" && o.Reason != nil && *o.Reason == "runner_not_selected"
		}) {
			t.Fatalf("entry %q unexpected scope for %s", entry, ui)
		}
		data, err := json.Marshal([]any{r, snapshot})
		if err != nil {
			t.Fatal(err)
		}
		if first != nil && !bytes.Equal(first, data) {
			t.Fatalf("%s workers %d changed report or inputs", entry, workers)
		}
		first, report = data, r
	}
	return report
}

func browserRecords(t *testing.T, r *analysis.AnalysisReport, ui string) []byte {
	t.Helper()
	if err := r.FilterEntries(analysis.EntrySelection{Kind: "browser"}); err != nil {
		t.Fatal(err)
	}
	if len(r.Entries) != 1 || len(r.Registrations) != 1 || len(r.DispatchBindings) != 1 || len(r.InvocationContexts) != 1 || len(r.Callables) != 1 {
		t.Fatal("expected one complete browser context")
	}
	e, b, c, ctx := r.Entries[0], r.DispatchBindings[0], r.Callables[0], r.InvocationContexts[0]
	if e.Browser == nil || e.Browser.Event != "click" || e.Location.Span.File != ui || len(e.Transports) != 0 {
		t.Fatalf("browser entry %+v", e)
	}
	if b.CallableID != c.ID || c.Definition.Span.File != ui || ctx.EntryID != e.ID || ctx.DispatchBindingID != b.ID || len(r.Uses)+len(r.Findings) != 0 {
		t.Fatal("invalid browser associations")
	}
	data, err := json.Marshal([]any{r.Entries, r.Registrations, r.DispatchBindings, r.Callables, r.InvocationContexts})
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func checkWebBackend(t *testing.T, file string, backend, mixed *analysis.AnalysisReport) {
	t.Helper()
	if len(backend.Callables) != 1 || len(mixed.Callables) != 2 || len(mixed.Entries) != len(backend.Entries)+1 ||
		len(mixed.InvocationContexts) != len(backend.InvocationContexts)+1 || len(mixed.Registrations) != len(backend.Registrations)+1 ||
		len(mixed.DispatchBindings) != len(backend.DispatchBindings)+1 {
		t.Fatal("unexpected mixed context")
	}
	c := backend.Callables[0]
	if c.Definition.Span.File != file || !slices.ContainsFunc(mixed.Callables, func(x analysis.Callable) bool { return x.ID == c.ID }) {
		t.Fatal("lost backend callable")
	}
	if filepath.Ext(file) == ".java" {
		if c.Language != "java" || len(backend.Entries)+len(backend.DispatchBindings)+len(backend.InvocationContexts) != 0 {
			t.Fatal("expected Java syntax only")
		}
		return
	}
	if len(backend.Entries) != 1 || backend.Entries[0].HTTP == nil {
		t.Fatal("expected one backend HTTP entry")
	}
	e := backend.Entries[0]
	if filepath.Ext(file) == ".py" && e.HTTP.Path != "/page" || filepath.Ext(file) == ".php" && e.HTTP.Framework != "php" {
		t.Fatalf("unexpected HTTP entry %+v", e)
	}
	if !slices.ContainsFunc(mixed.Entries, func(x analysis.EntryPoint) bool { return x.ID == e.ID }) {
		t.Fatal("lost backend route")
	}
}
