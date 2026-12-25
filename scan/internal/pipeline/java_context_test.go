package pipeline

import (
	"maps"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestJavaRouteContexts(t *testing.T) {
	const server = "api/Pages.java"
	const ui = "ui/page.ts"
	const source = `import example.web.Controller;
import example.web.Get;
import example.web.QueryValue;
@Controller("/pages") class Pages {
    private final java.util.logging.Logger log = java.util.logging.Logger.getLogger("pages");
    @Get("/first")
    public void first(@QueryValue("token") String value, @QueryValue("color") String shade) {
        save(shade, value);
    }
    @Get("/second")
    public void second(@QueryValue("color") String value, @QueryValue("token") String shade) {
        save(value, shade);
    }
    private void save(String label, String data) { log.info(data); }
}`
	root := writeFixture(t, map[string]string{
		server: source,
		ui: `const button: HTMLElement = document.getElementById("save")!;
window.addEventListener("click", () => { button.textContent = "Ready"; });`,
		"ui/other.js": `window.addEventListener("load", () => { document.title = "Ready"; });`,
	})
	inventory, err := Routes(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(inventory.Routes) != 2 || len(inventory.Gaps) != 0 {
		t.Fatal(inventory)
	}
	for i, route := range inventory.Routes {
		if route.Method != "GET" || route.Registration.File != server || route.PathPattern != "/pages/"+route.Handler.Name ||
			route.ID == "" || i > 0 && route.ID == inventory.Routes[0].ID {
			t.Fatal(route)
		}
	}

	// webScan compares the full serialized report and input snapshot across
	// one worker, two workers and the default scheduler.
	explicit := webScan(t, root, server, ui, false)
	mixed := webScan(t, root, "", ui, true)
	if len(explicit.Entries) != 2 || len(mixed.Entries) != 4 {
		t.Fatalf("explicit %v mixed %v", explicit.Entries, mixed.Entries)
	}
	for _, e := range mixed.Entries {
		if e.Kind == "browser" && len(e.Transports) != 0 {
			t.Fatal(e)
		}
	}
	want := map[string]string{
		"/pages/first":  `@QueryValue("token") String value`,
		"/pages/second": `@QueryValue("token") String shade`,
	}
	ids := javaContextIDs(t, explicit, want)
	if !maps.Equal(ids, javaContextIDs(t, mixed, want)) {
		t.Fatal("adding the UI changed Java identities")
	}
	for _, report := range []*analysis.AnalysisReport{explicit, mixed} {
		const path = "/pages/second"
		if err := report.FilterEntries(analysis.EntrySelection{Route: path}); err != nil {
			t.Fatal(err)
		}
		if len(report.Entries) != 1 || len(report.Registrations) != 1 || len(report.DispatchBindings) != 1 || len(report.InvocationContexts) != 1 || len(report.Callables) != 1 {
			t.Fatal("route selection retained a sibling context")
		}
		selected := javaContextIDs(t, report, map[string]string{path: want[path]})
		if selected[path] != ids[path] {
			t.Fatal("route selection changed Java identities")
		}
	}
}

func javaContextIDs(t *testing.T, report *analysis.AnalysisReport, want map[string]string) map[string][5]string {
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
			len(use.Dependencies) != 1 || use.Sink.Text != "log.info(data)" {
			t.Fatal(use)
		}
		path := use.EntryFacts.HTTP.Path
		dep := use.Dependencies[0]
		bound := slices.ContainsFunc(use.InvocationFacts.Inputs, func(input analysis.InputBinding) bool {
			return slices.Equal(input.Projection, []string{"token"}) && len(input.Origin.Evidence) == 1 && input.Origin.Evidence[0].Span == dep.Source.Span
		})
		if !bound || dep.Source.Text != want[path] || len(dep.Transfers) < 2 || dep.Transfers[len(dep.Transfers)-1].Text != "data" {
			t.Fatalf("%s received %q", path, dep.Source.Text)
		}
		ids[path] = [5]string{use.EntryID, use.DispatchFacts.ID, use.CallableFacts.ID, use.InvocationContextID, use.ID}
	}
	if len(ids) != len(want) {
		t.Fatal(ids)
	}
	return ids
}
