package pipeline

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/report"
)

const javaPathHeader = `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;
import java.nio.file.Files;
import java.nio.file.Path;
@RestController class Pages {
`
const javaPathBrowser = `window.addEventListener("click", () => { document.title = "Ready"; });`

func TestJavaPathSelection(t *testing.T) {
	const server = "api/src/main/java/Pages.java"
	const script = "api/src/main/resources/static/page.js"
	const source = javaPathHeader + ` @GetMapping("/first")
 public void first(@RequestParam("file") String file) throws java.io.IOException {
  Files.readString(Path.of(file));
 }
 @GetMapping("/second")
 public void second(@RequestParam("other") String file) throws java.io.IOException {
  Files.readString(Path.of(file));
 }
 private void local(String file) throws java.io.IOException {
  Files.readString(Path.of(file));
 }
}`
	const ts = `const button: HTMLElement = document.getElementById("save")!;
window.addEventListener("click", () => { button.textContent = "Ready"; });`
	files := map[string]string{
		server: source, script: javaPathBrowser, "api/src/main/resources/static/page.ts": ts,
		"ui/src/page.js": javaPathBrowser, "ui/src/page.ts": ts,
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
	ids := javaPathIDs(t, explicit, want)
	if !maps.Equal(ids, javaPathIDs(t, mixed, want)) {
		t.Fatal("adding browser entries changed path identities")
	}
	for _, report := range []*analysis.AnalysisReport{explicit, mixed} {
		if err := report.FilterEntries(analysis.EntrySelection{Route: "/second"}); err != nil {
			t.Fatal(err)
		}
		if len(report.Entries) != 1 || len(report.Registrations) != 1 || len(report.DispatchBindings) != 1 || len(report.InvocationContexts) != 1 || len(report.Callables) != 1 {
			t.Fatal("route selection retained another context")
		}
		selected := javaPathIDs(t, report, map[string]string{"/second": want["/second"]})
		if selected["/second"] != ids["/second"] {
			t.Fatal("route selection changed the path identity")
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

func TestJavaPathCoverage(t *testing.T) {
	const logging = "Java analysis is partial. It covers annotated HTTP handlers and selected logging calls, directly or through one same-class helper."
	const script = "ui/page.js"
	root := writeFixture(t, map[string]string{
		"Pages.java": javaPathHeader + ` private final java.util.logging.Logger log = java.util.logging.Logger.getLogger("pages");
 @GetMapping("/log")
 public void record(@RequestParam("token") String message) { log.info(message); }
 @GetMapping("/read")
 public void read(@RequestParam("file") String file) throws java.io.IOException {
  Files.readString(Path.of(file));
 }
}`,
		script: javaPathBrowser,
	})
	for _, tc := range []struct {
		name  string
		scope analysis.EntrySelection
		sink  string
	}{
		{"read", analysis.EntrySelection{Route: "/read"}, "Files.readString(Path.of(file))"},
		{"browser", analysis.EntrySelection{Kind: "browser"}, ""},
		{"logging", analysis.EntrySelection{Route: "/log"}, "log.info(message)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := webScan(t, root, "", script, true)
			if err := r.FilterEntries(tc.scope); err != nil {
				t.Fatal(err)
			}
			if tc.sink == "" && len(r.Uses) != 0 || tc.sink != "" && (len(r.Uses) != 1 || r.Uses[0].Sink.Text != tc.sink) {
				t.Fatalf("unexpected selected uses %v", r.Uses)
			}
			report.Enrich(r)
			if strings.Contains(strings.Join(r.Limitations, " "), "Files.readString") {
				t.Error("read wording leaked into runner limitations")
			}
			if tc.name == "logging" && !slices.Contains(r.Limitations, logging) {
				t.Error("missing original logging limitation")
			}
			if !slices.ContainsFunc(r.FindingTypes, func(f analysis.FindingType) bool { return f.ID == "path-traversal" }) {
				t.Fatal("missing path traversal glossary entry")
			}
			for _, finding := range r.FindingTypes {
				want := tc.name == "read" && finding.ID == "path-traversal"
				if strings.Contains(finding.Coverage, "Files.readString") != want {
					t.Errorf("%s coverage %q", finding.ID, finding.Coverage)
				}
			}
		})
	}
}

func javaPathIDs(t *testing.T, report *analysis.AnalysisReport, want map[string]string) map[string][5]string {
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
			use.Kind != "path_traversal_candidate" || use.Path == nil || len(use.Dependencies) != 1 || use.Sink.Text != "Files.readString(Path.of(file))" {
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
