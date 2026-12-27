package pipeline

import (
	"maps"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestJavaSQLSelection(t *testing.T) {
	const server = "api/src/main/java/Pages.java"
	const script = "api/src/main/resources/static/page.js"
	const source = `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;
@RestController class Pages {
 @GetMapping("/first")
 public void first(@RequestParam("file") String file) {
  records.show("SELECT name FROM items WHERE title = " + file, file);
 }
 @GetMapping("/second")
 public void second(@RequestParam("other") String file) {
  records.show("SELECT name FROM items WHERE title = " + file, file);
 }
 private void local(String file) {
  records.show("SELECT name FROM items WHERE title = " + file, file);
 }
}`
	const js = `window.addEventListener("click", () => { document.title = "Ready"; });`
	const ts = `const button: HTMLElement = document.getElementById("save")!;
window.addEventListener("click", () => { button.textContent = "Ready"; });`
	files := map[string]string{
		server: source, script: js, "api/src/main/resources/static/page.ts": ts,
		"ui/src/page.js": js, "ui/src/page.ts": ts,
	}
	root := writeFixture(t, files)
	// webScan compares reports and input snapshots for one, two and default workers.
	explicit := webScan(t, root, server, script, false)
	mixed := webScan(t, root, "", script, true)
	want := map[string]string{
		"/first":  `@RequestParam("file") String file`,
		"/second": `@RequestParam("other") String file`,
	}
	if len(explicit.Entries) != 2 || len(mixed.Entries) != 6 {
		t.Fatalf("unexpected entry counts, explicit %d mixed %d", len(explicit.Entries), len(mixed.Entries))
	}
	ids := javaSQLIDs(t, explicit, want)
	if !maps.Equal(ids, javaSQLIDs(t, mixed, want)) {
		t.Fatal("adding browser entries changed SQL identities")
	}
	for _, report := range []*analysis.AnalysisReport{explicit, mixed} {
		if err := report.FilterEntries(analysis.EntrySelection{Route: "/second"}); err != nil {
			t.Fatal(err)
		}
		if len(report.Entries) != 1 || len(report.Registrations) != 1 || len(report.DispatchBindings) != 1 || len(report.InvocationContexts) != 1 || len(report.Callables) != 1 {
			t.Fatal("route selection retained another context")
		}
		selected := javaSQLIDs(t, report, map[string]string{"/second": want["/second"]})
		if selected["/second"] != ids["/second"] {
			t.Fatal("route selection changed the SQL identity")
		}
	}
	browser := webScan(t, root, "", script, true)
	if err := browser.FilterEntries(analysis.EntrySelection{Kind: "browser"}); err != nil {
		t.Fatal(err)
	}
	if len(browser.Entries) != 4 || len(browser.Uses) != 0 || len(browser.DispatchBindings) != 4 || len(browser.InvocationContexts) != 4 {
		t.Fatal("unexpected browser selection")
	}
	seen := make(map[string]bool)
	for _, entry := range browser.Entries {
		if entry.Browser == nil || len(entry.Transports) != 0 || entry.Location.Span.File == server {
			t.Fatal(entry)
		}
		seen[entry.Location.Span.File] = true
	}
	for file := range files {
		if file != server && !seen[file] {
			t.Errorf("missing browser entry for %s", file)
		}
	}
	const ui = "ui/src/page.ts"
	frontend := webScan(t, root, ui, ui, true)
	if len(frontend.Uses) != 0 || slices.ContainsFunc(frontend.Entries, func(e analysis.EntryPoint) bool {
		return e.Browser == nil || len(e.Transports) != 0
	}) {
		t.Fatal("UI file selection included server analysis")
	}
	if err := frontend.FilterEntries(analysis.EntrySelection{Kind: "browser", RegistrationFile: ui}); err != nil {
		t.Fatal(err)
	}
	browserRecords(t, frontend, ui)
}

func javaSQLIDs(t *testing.T, report *analysis.AnalysisReport, want map[string]string) map[string][5]string {
	t.Helper()
	if err := report.ValidateUses(); err != nil {
		t.Fatal(err)
	}
	if len(report.Uses) != len(want) {
		t.Fatalf("got %d uses, want %d", len(report.Uses), len(want))
	}
	ids := make(map[string][5]string)
	for _, use := range report.Uses {
		if use.EntryFacts == nil || use.EntryFacts.HTTP == nil || use.InvocationFacts == nil || use.DispatchFacts == nil || use.CallableFacts == nil ||
			use.Kind != "sql_query_candidate" || use.Components == nil || use.Components.Failure != "" || use.Components.Digest == "" || len(use.Dependencies) != 2 || use.Sink.Text != `records.show("SELECT name FROM items WHERE title = " + file, file)` ||
			use.Dependencies[0].SinkSlot != "sql_text" || use.Dependencies[1].SinkSlot != "sql_parameters" || use.Dependencies[0].Source != use.Dependencies[1].Source {
			t.Fatal(use)
		}
		path := use.EntryFacts.HTTP.Path
		dep := use.Dependencies[0]
		if dep.Source.Text != want[path] || !slices.ContainsFunc(use.InvocationFacts.Inputs, func(input analysis.InputBinding) bool {
			return input.Role == "http.query" && input.Parameter == "file" && len(input.Origin.Evidence) == 1 && input.Origin.Evidence[0].Span == dep.Source.Span
		}) {
			t.Fatalf("%s received %q", path, dep.Source.Text)
		}
		ids[path] = [5]string{use.EntryID, use.DispatchFacts.ID, use.CallableFacts.ID, use.InvocationContextID, use.ID}
	}
	if len(ids) != len(want) {
		t.Fatal(ids)
	}
	return ids
}
