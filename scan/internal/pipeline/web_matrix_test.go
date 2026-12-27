package pipeline

import (
	"bytes"
	"encoding/json"
	"maps"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestWebMatrix(t *testing.T) {
	const java = `import example.web.Controller;
import example.web.Get;
import example.web.QueryValue;
@Controller("/pages") class Page {
    @Get("/view") public void view(@QueryValue("color") String shade) {}
}`
	const python = `from flask import Flask
app = Flask(__name__)
@app.get('/pages/view')
def view():
    return 'Ready'
`
	const php = `<?php echo "Ready";`
	for _, tc := range []struct {
		name, language, server, source, ui, route, template string
	}{
		{"JavaMVC", "java", "src/main/java/Page.java", java, "src/main/resources/static/", "/pages/view", "src/main/resources/templates/page.html"},
		{"JavaSPA", "java", "api/Page.java", java, "ui/src/", "/pages/view", ""},
		{"PythonMVC", "python", "site/app.py", python, "site/static/", "/pages/view", "site/templates/page.html"},
		{"PythonSPA", "python", "api/app.py", python, "ui/src/", "/pages/view", ""},
		{"PHPMVC", "php", "public/index.php", php, "assets/", "/public/index.php", "templates/page.html.twig"},
		{"PHPSPA", "php", "api/index.php", php, "ui/src/", "/api/index.php", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			js, ts := tc.ui+"page.js", tc.ui+"page.ts"
			files := map[string]string{
				tc.server: tc.source,
				js:        `window.addEventListener("click", () => { document.title = "Ready"; });`,
				ts: `const label: HTMLElement = document.getElementById("status")!;
window.addEventListener("click", () => { label.textContent = "Done"; });`,
			}
			if tc.template != "" {
				files[tc.template] = `<p id="status">Waiting</p><script src="/` + js + `"></script><script src="/` + ts + `"></script>`
			}
			root := writeFixture(t, files)
			ui := map[string]string{js: "javascript", ts: "typescript"}
			server := map[string]string{tc.server: tc.language}
			all := maps.Clone(ui)
			maps.Copy(all, server)
			mixed := matrixScan(t, root, "", all, all, tc.route)
			backend := matrixScan(t, root, tc.server, all, server, tc.route)
			for _, file := range []string{js, ts} {
				frontend := matrixScan(t, root, file, all, ui, tc.route)
				for path, record := range frontend {
					if !bytes.Equal(record, mixed[path]) {
						t.Fatalf("%s changed in mixed report", path)
					}
				}
			}
			if !bytes.Equal(backend[tc.server], mixed[tc.server]) {
				t.Fatal("backend changed in mixed report")
			}
		})
	}
}

func matrixScan(t *testing.T, root, entry string, all, want map[string]string, route string) map[string][]byte {
	t.Helper()
	var first []byte
	var records map[string][]byte
	for _, workers := range []int{1, 2, 0} {
		inputs := analysis.NewInputRecorder(root)
		r, err := AnalyzeWithOptions(root, entry, nil, Options{Workers: workers, Inputs: inputs})
		if err != nil {
			t.Fatal(err)
		}
		snapshot := inputs.Snapshot()
		data, err := json.Marshal([]any{r, snapshot})
		if err != nil {
			t.Fatal(err)
		}
		if first != nil && !bytes.Equal(first, data) {
			t.Fatalf("%s workers %d changed report or scope", entry, workers)
		}
		first = data
		checkMatrixInputs(t, snapshot, entry, all, want)
		checkMatrixCounts(t, r, entry, want)
		records = make(map[string][]byte)
		for file, language := range want {
			records[file] = matrixRecord(t, r, file, language, route)
		}
		if entry == "" {
			if err := r.FilterEntries(analysis.EntrySelection{Kind: "browser"}); err != nil {
				t.Fatal(err)
			}
			if len(r.Entries) != 2 || len(r.Callables) != 2 || len(r.Registrations) != 2 || len(r.DispatchBindings) != 2 || len(r.InvocationContexts) != 2 {
				t.Fatal("browser filter retained backend")
			}
			for file, language := range want {
				if language != "javascript" && language != "typescript" {
					continue
				}
				if !bytes.Equal(records[file], matrixRecord(t, r, file, language, route)) {
					t.Fatalf("browser filter changed %s", file)
				}
			}
		}
	}
	return records
}

func checkMatrixInputs(t *testing.T, snapshot analysis.InputSet, entry string, all, want map[string]string) {
	t.Helper()
	// Both browser languages use the JavaScript runner.
	var runners []string
	for file, language := range all {
		selected := want[file] != ""
		if selected && language != "typescript" {
			runners = append(runners, language)
		}
		if !slices.ContainsFunc(snapshot.Inputs, func(o analysis.InputObservation) bool {
			return o.Path == file && (selected && o.State == "read" || !selected && o.State == "excluded" && o.Reason != nil && *o.Reason == "runner_not_selected")
		}) {
			t.Fatalf("%s unexpected scope for %s", entry, file)
		}
	}
	slices.Sort(runners)
	if !slices.Equal(snapshot.Runners, runners) {
		t.Fatal(snapshot.Runners)
	}
}

func checkMatrixCounts(t *testing.T, r *analysis.AnalysisReport, entry string, want map[string]string) {
	t.Helper()
	files := make(map[string]bool)
	for _, f := range r.Files {
		files[f.Span.File] = true
	}
	n := len(want)
	if len(files) != n || len(r.Files) != n || len(r.Entries) != n || len(r.Registrations) != n ||
		len(r.Callables) != n || len(r.DispatchBindings) != n || len(r.InvocationContexts) != n ||
		len(r.Uses)+len(r.Findings) != 0 {
		t.Fatalf("%s unexpected record counts for %d files", entry, n)
	}

	for file := range want {
		if !files[file] {
			t.Fatalf("missing %s in %s", file, entry)
		}
	}
}

// A file selects its runner. A registration filter selects one event.
// Clone the slices that FilterEntries compacts in place.
func matrixRecord(t *testing.T, r *analysis.AnalysisReport, file, language, route string) []byte {
	t.Helper()
	selected := *r
	selected.Entries = slices.Clone(r.Entries)
	selected.Registrations = slices.Clone(r.Registrations)
	selected.DispatchBindings = slices.Clone(r.DispatchBindings)
	selected.Callables = slices.Clone(r.Callables)
	selected.InvocationContexts = slices.Clone(r.InvocationContexts)
	scope := analysis.EntrySelection{Kind: "browser", RegistrationFile: file}
	if language != "javascript" && language != "typescript" {
		scope = analysis.EntrySelection{Route: route}
	}
	if err := selected.FilterEntries(scope); err != nil {
		t.Fatal(err)
	}
	if len(selected.Entries) != 1 || len(selected.Registrations) != 1 || len(selected.Callables) != 1 ||
		len(selected.DispatchBindings) != 1 || len(selected.InvocationContexts) != 1 {
		t.Fatalf("unexpected scope %s: %+v", file, selected)
	}
	e, reg := selected.Entries[0], selected.Registrations[0]
	b, c, ctx := selected.DispatchBindings[0], selected.Callables[0], selected.InvocationContexts[0]
	if e.Location.Span.File != file || reg.Origin.Span.File != file || c.Definition.Span.File != file || c.Language != language ||
		len(e.Transports) != 0 || b.Resolution != "resolved" ||
		reg.EntryID != e.ID || b.EntryID != e.ID || b.RegistrationID != reg.ID || b.CallableID != c.ID ||
		ctx.EntryID != e.ID || ctx.DispatchBindingID != b.ID {
		t.Fatalf("wrong owner for %s: %+v", file, selected)
	}
	for _, input := range ctx.Inputs {
		if input.Origin.RelatedEntryID != "" && input.Origin.RelatedEntryID != e.ID {
			t.Fatalf("cross-entry origin for %s", file)
		}
	}
	if scope.Kind == "browser" && (e.HTTP != nil || e.Browser == nil || e.Browser.Event != "click" || e.Browser.Target != "window") {
		t.Fatal(e)
	}
	if scope.Route != "" && (e.Browser != nil || e.HTTP == nil || e.HTTP.Path != route) {
		t.Fatal(e)
	}
	data, err := json.Marshal([]any{e, reg, b, c, ctx})
	if err != nil {
		t.Fatal(err)
	}
	return data
}
