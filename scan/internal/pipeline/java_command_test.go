package pipeline

import (
	"maps"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

func TestJavaCommandSelection(t *testing.T) {
	const server = "api/src/main/java/Launch.java"
	const ui = "ui/src/page.js"
	const call = `Runtime.getRuntime().exec(new String[]{"/example/tool", item})`
	const source = `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;
import java.lang.Runtime;
@RestController class Launch {
 private final java.util.logging.Logger log = java.util.logging.Logger.getLogger("launch");
 @GetMapping("/first")
 public void first(@RequestParam("left") String item) throws java.io.IOException {
  ` + call + `;
 }
 @GetMapping("/second")
 public void second(@RequestParam("right") String item) throws java.io.IOException {
  ` + call + `;
 }
 @GetMapping("/log")
 public void record(@RequestParam("token") String item) { log.info(item); }
 @GetMapping("/fixed")
 public void fixed(@RequestParam("ignored") String item) throws java.io.IOException {
  Runtime.getRuntime().exec(new String[]{"/example/tool", "fixed"});
 }
}`
	root := writeFixture(t, map[string]string{server: source, ui: `window.addEventListener("click", () => { document.title = "Ready"; });`})
	want := map[string]string{"/first": `@RequestParam("left") String item`, "/second": `@RequestParam("right") String item`}
	// webScan compares reports and input snapshots across one, two and default workers.
	explicit := webScan(t, root, server, ui, false)
	mixed := webScan(t, root, "", ui, true)
	if len(explicit.Entries) != 4 || len(mixed.Entries) != 5 {
		t.Fatalf("entry counts %d and %d", len(explicit.Entries), len(mixed.Entries))
	}
	ids := javaCommandIDs(t, explicit, want, call)
	if !maps.Equal(ids, javaCommandIDs(t, mixed, want, call)) {
		t.Fatal("browser input changed Java identities")
	}
	for _, r := range []*analysis.AnalysisReport{explicit, mixed} {
		if err := r.FilterEntries(analysis.EntrySelection{Route: "/second"}); err != nil {
			t.Fatal(err)
		}
		selected := javaCommandIDs(t, r, map[string]string{"/second": want["/second"]}, call)
		if len(r.Entries) != 1 || len(r.Uses) != 1 || len(r.DispatchBindings) != 1 || len(r.InvocationContexts) != 1 || selected["/second"] != ids["/second"] {
			t.Fatal("route selection changed the command or retained another context")
		}
	}
	browserRecords(t, webScan(t, root, "", ui, true), ui)
	browserRecords(t, webScan(t, root, ui, ui, true), ui)
	for _, route := range []string{"/log", "/fixed"} {
		r := webScan(t, root, "", ui, true)
		if err := r.FilterEntries(analysis.EntrySelection{Route: route}); err != nil {
			t.Fatal(err)
		}
		if len(r.Entries) != 1 || route == "/log" && (len(r.Uses) != 1 || r.Uses[0].Sink.Text != "log.info(item)") || route == "/fixed" && len(r.Uses) != 0 {
			t.Fatalf("unexpected %s selection: %v", route, r.Uses)
		}
	}
}

func javaCommandIDs(t *testing.T, r *analysis.AnalysisReport, want map[string]string, call string) map[string][5]string {
	t.Helper()
	if err := r.ValidateUses(); err != nil {
		t.Fatal(err)
	}
	ids := map[string][5]string{}
	for _, u := range r.Uses {
		if u.Kind != "command_execution_candidate" {
			continue
		}
		if u.EntryFacts == nil || u.EntryFacts.HTTP == nil || u.InvocationFacts == nil || u.DispatchFacts == nil || u.CallableFacts == nil || u.Sink.Text != call ||
			u.Command == nil || u.Command.ContractID != analysispacks.JavaRuntimeContract || len(u.Command.Operands) != 2 || len(u.Dependencies) != 1 {
			t.Fatal(u)
		}
		route := u.EntryFacts.HTTP.Path
		dep := u.Dependencies[0]
		arg := u.Command.Operands[1]
		if dep.Source.Text != want[route] || dep.SinkSlot != "argument:1" || arg.Slot != dep.SinkSlot || !slices.Equal(arg.Dependencies, []int{0}) ||
			len(u.Command.Operands[0].Dependencies) != 0 || !slices.ContainsFunc(u.InvocationFacts.Inputs, func(in analysis.InputBinding) bool {
			return in.Role == "http.query" && in.Parameter == "item" && len(in.Origin.Evidence) == 1 && in.Origin.Evidence[0].Span == dep.Source.Span
		}) {
			t.Fatalf("%s received %q at %s", route, dep.Source.Text, dep.SinkSlot)
		}
		if _, ok := ids[route]; ok {
			t.Fatalf("duplicate command on %s", route)
		}
		ids[route] = [5]string{u.EntryID, u.DispatchFacts.ID, u.CallableFacts.ID, u.InvocationContextID, u.ID}
	}
	if len(ids) != len(want) {
		t.Fatal(ids)
	}
	return ids
}
