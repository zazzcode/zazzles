package pipeline

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/report"
)

const javaRegistrationController = `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;
@RestController class C {
    private final java.util.logging.Logger log = java.util.logging.Logger.getLogger("pages");
    @GetMapping("/x") public void run(@RequestParam("token") String tint) { log.info(tint); }
}
`

const javaRegistrationHooks = `class Hooks {
    private void observe() {}
    void assign() {
        final Bus bus = new Bus();
        bus.install(this::observe);
    }
}
class Bus { void install(Runnable task) {} }`

func TestJavaRegistrationOwnership(t *testing.T) {
	const server, ui = "api/C.java", "ui/page.ts"
	const script = `const label: HTMLElement = document.getElementById("status")!;
window.addEventListener("click", () => { label.textContent = "Ready"; });`
	const handoff = "bus.install(this::observe);"
	for _, tc := range []struct {
		name, hooks string
		want        int
	}{
		{"handoff", javaRegistrationHooks, 1},
		{"independent call", strings.Replace(javaRegistrationHooks, handoff, handoff+"\n        this.observe();", 1), 0},
		{"same spelling in another class", javaRegistrationHooks + "\nclass Other { private void observe() {} void run() { this.observe(); } }", 1},
		{"unresolved receiver", strings.Replace(javaRegistrationHooks, "final Bus bus = new Bus();", "", 1), 0},
		{"direct call only", strings.Replace(javaRegistrationHooks, handoff, "this.observe();", 1), 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := javaRegistrationController + tc.hooks
			root := writeFixture(t, map[string]string{server: source, ui: script})
			explicit := webScan(t, root, server, ui, false)
			mixed := webScan(t, root, "", ui, true)
			frontend := webScan(t, root, ui, ui, true)
			checkJavaRegistrationRows(t, frontend, server, source, 0)
			for _, r := range []*analysis.AnalysisReport{explicit, mixed} {
				checkJavaRegistrationRows(t, r, server, source, tc.want)
				if len(r.Uses) != 1 || r.Uses[0].Sink.Text != "log.info(tint)" {
					t.Fatalf("unexpected operation: %+v", r.Uses)
				}
			}
			if len(explicit.Entries) != 1 || len(mixed.Entries) != 2 || len(mixed.InvocationContexts) != 2 {
				t.Fatal("expected one HTTP handler and one independent browser entry")
			}
			if err := mixed.FilterEntries(analysis.EntrySelection{Route: "/x"}); err != nil {
				t.Fatal(err)
			}
			checkJavaRegistrationRows(t, mixed, server, source, tc.want)
			if !reflect.DeepEqual(analysis.BuildRegistrationView(explicit).Saved, analysis.BuildRegistrationView(mixed).Saved) ||
				!reflect.DeepEqual(explicit.InvocationContexts, mixed.InvocationContexts) ||
				!reflect.DeepEqual(explicit.Uses, mixed.Uses) {
				t.Fatal("selecting the HTTP handler changed its handoff or invocation")
			}
			if !bytes.Equal(browserRecords(t, frontend, ui), browserRecords(t, webScan(t, root, "", ui, true), ui)) {
				t.Fatal("Java handoff changed the browser context")
			}
		})
	}

	t.Run("independent handler", func(t *testing.T) {
		// Keep the handler's bytes and file digest fixed when changing the handoff.
		scan := func(hooks string, want int) *analysis.AnalysisReport {
			t.Helper()
			root := writeFixture(t, map[string]string{"C.java": javaRegistrationController, "Hooks.java": hooks})
			check := analysis.Check{ID: "audit", Method: "GET", Path: "/x", LoggingPrivacy: &analysis.LoggingPrivacyPolicy{ApprovedEvent: "read"}}
			r, err := AnalyzeWithChecks(root, "", []analysis.Check{check})
			if err != nil {
				t.Fatal(err)
			}
			checkJavaRegistrationRows(t, r, "Hooks.java", hooks, want)
			report.Enrich(r)
			if len(r.Uses) != 1 || len(r.Findings) != 1 || len(r.CheckMatches) != 1 || len(r.SharedCode.Registrations) != want {
				t.Fatal("unexpected findings or saved registrations")
			}
			return r
		}
		with := scan(javaRegistrationHooks, 1)
		without := scan(strings.Replace(javaRegistrationHooks, handoff, "this.observe();", 1), 0)
		if !reflect.DeepEqual(with.Entries, without.Entries) ||
			!reflect.DeepEqual(with.DispatchBindings, without.DispatchBindings) ||
			!reflect.DeepEqual(with.InvocationContexts, without.InvocationContexts) ||
			!reflect.DeepEqual(with.CheckMatches, without.CheckMatches) ||
			!reflect.DeepEqual(with.Uses, without.Uses) || !reflect.DeepEqual(with.Findings, without.Findings) {
			t.Fatal("the handoff changed the independent handler or its assessment")
		}
	})

	t.Run("sibling routes", func(t *testing.T) {
		// The second handler has the registered method's name but belongs to C.
		controller := strings.TrimSuffix(javaRegistrationController, "}\n") + `
    @GetMapping("/y") public void observe(@RequestParam("password") String pin) { log.info(pin); }
}
`
		source := controller + javaRegistrationHooks
		root := writeFixture(t, map[string]string{server: source, ui: script})
		full := webScan(t, root, "", ui, true)
		if len(full.Entries) != 3 || len(full.Uses) != 2 {
			t.Fatal("expected two independent logging uses and a browser entry")
		}
		checkJavaRegistrationRows(t, full, server, source, 1)
		for route, sink := range map[string]string{"/x": "log.info(tint)", "/y": "log.info(pin)"} {
			selected, err := Analyze(root, "")
			if err != nil {
				t.Fatal(err)
			}
			if err := selected.FilterEntries(analysis.EntrySelection{Route: route}); err != nil {
				t.Fatal(err)
			}
			checkJavaRegistrationRows(t, selected, server, source, 1)
			if len(selected.Entries) != 1 || len(selected.InvocationContexts) != 1 || len(selected.Uses) != 1 {
				t.Fatalf("%s retained a sibling context", route)
			}
			u := selected.Uses[0]
			if u.EntryID != selected.Entries[0].ID || u.InvocationContextID != selected.InvocationContexts[0].ID ||
				u.Sink.Text != sink || !slices.ContainsFunc(full.Uses, func(before analysis.CandidateUse) bool {
				return before.ID == u.ID && before.EntryID == u.EntryID && before.InvocationContextID == u.InvocationContextID
			}) {
				t.Fatalf("%s changed the proven invocation: %+v", route, u)
			}
		}
	})

	t.Run("bounds and unread source", func(t *testing.T) {
		// The first definition reaches both budgets. The second loses its
		// only line to the file budget, independently of the definition cut.
		calls := strings.Repeat(handoff+"\n", 65) + "bus.install(this::finish);"
		source := strings.Replace(javaRegistrationController+javaRegistrationHooks, handoff, calls, 1)
		source = strings.Replace(source, "private void observe() {}", "private void observe() {}\n    private void finish() {}", 1)
		root := writeFixture(t, map[string]string{server: source, "Broken.java": "class Broken {"})
		r, err := Analyze(root, "")
		if err != nil {
			t.Fatal(err)
		}
		g := r.Registered
		if g == nil || len(g.Registrations) != 64 || g.UntiedLeftOut != 1 || len(g.Objects) != 1 {
			t.Fatalf("unexpected file budget: %+v", g)
		}
		for i, row := range g.Registrations {
			want := []string{analysis.RegistrationLimitFilesUnread}
			wantCuts := 0
			if i == 63 {
				wantCuts = 1
				want = append(want, analysis.RegistrationLimitLinesLeftOut)
			}
			if row.Name == nil || *row.Name != "observe" || !slices.Equal(row.Limits, want) ||
				row.LinesLeftOut != wantCuts || row.Site.StartByte != strings.Index(source, handoff)+i*(len(handoff)+1) {
				t.Fatalf("row %d: %+v", i, row)
			}
		}
	})
}

func checkJavaRegistrationRows(t *testing.T, r *analysis.AnalysisReport, file, source string, want int) {
	t.Helper()
	g := analysis.BuildRegistrationView(r).Saved
	if len(g.Registrations) != want || len(g.Objects) != want {
		t.Fatalf("expected %d saved rows and objects, got %+v", want, g)
	}
	if want == 0 {
		return
	}
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(source)))
	check := func(loc analysis.Location, text string) {
		t.Helper()
		start := strings.Index(source, text)
		line := strings.Count(source[:start], "\n") + 1
		span := analysis.Span{File: file, StartByte: start, EndByte: start + len(text), StartLine: line, EndLine: line}
		if loc.Span != span || loc.SHA256 != digest {
			t.Fatalf("expected %q at %+v, got %+v", text, span, loc)
		}
	}
	row, object := g.Registrations[0], g.Objects[0]
	check(row.Site, "bus.install(this::observe)")
	check(row.Definition, "private void observe() {}")
	check(object.Binding, "final Bus bus = new Bus();")
	if row.SiteKind != analysis.RegistrationSiteValue || row.Name == nil || *row.Name != "observe" ||
		row.ObjectTie != analysis.ObjectTieNone || row.ObjectID == nil || *row.ObjectID != object.ID ||
		object.ID != analysis.ObjectID(object.Binding.Span, digest) ||
		len(row.EntryIDs)+len(object.EntryIDs)+len(row.Limits) != 0 || row.Placement != nil || row.ResultHanded {
		t.Fatalf("unexpected registration %+v on object %+v", row, object)
	}
}
