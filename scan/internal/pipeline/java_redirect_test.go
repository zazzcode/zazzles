package pipeline

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

const javaRedirectHeader = `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RequestHeader;
import jakarta.servlet.http.HttpServletResponse;
import java.nio.file.Files;
import java.nio.file.Path;
@RestController class Pages { // café
 private final java.util.logging.Logger log = java.util.logging.Logger.getLogger("pages");
`

func TestJavaRedirectEntries(t *testing.T) {
	const server = "api/src/main/java/Pages.java"
	const source = javaRedirectHeader + ` @GetMapping("/first")
 public void first(HttpServletResponse left, @RequestParam("next") String x) { jump(left, x); }
 @GetMapping("/second")
 public void second(@RequestHeader("Link") String y, HttpServletResponse right) { jump(right, y); }
 @GetMapping("/fixed")
 public void fixed(HttpServletResponse out, @RequestParam("unused") String z) { jump(out, "/local"); }
 private void jump(HttpServletResponse response, String target) { response.sendRedirect(target); }
}`
	const js = `window.addEventListener("click", () => { document.title = "Ready"; });`
	const ts = `const button: HTMLElement = document.getElementById("save")!;
window.addEventListener("click", () => { button.textContent = "Ready"; });`
	scripts := map[string]string{
		"api/src/main/resources/static/page.js": js, "api/src/main/resources/static/page.ts": ts,
		"ui/src/page.js": js, "ui/src/page.ts": ts,
	}
	files := maps.Clone(scripts)
	files[server] = source
	root := writeFixture(t, files)
	const ui = "ui/src/page.js"
	// webScan compares the report and input snapshot across one, two and default workers.
	explicit := webScan(t, root, server, ui, false)
	mixed := webScan(t, root, "", ui, true)
	if len(explicit.Entries) != 3 || len(mixed.Entries) != 7 {
		t.Fatalf("entries %d and %d", len(explicit.Entries), len(mixed.Entries))
	}
	want := map[string]javaRedirectCaller{
		"/first":  {"first", "left", "x", "http.query", "next", `@RequestParam("next") String x`},
		"/second": {"second", "right", "y", "http.header", "Link", `@RequestHeader("Link") String y`},
	}
	ids := javaRedirectIDs(t, explicit, source, want)
	if !maps.Equal(ids, javaRedirectIDs(t, mixed, source, want)) {
		t.Fatal("browser entries changed Java identities")
	}
	for _, r := range []*analysis.AnalysisReport{explicit, mixed} {
		if err := r.FilterEntries(analysis.EntrySelection{Route: "/second"}); err != nil {
			t.Fatal(err)
		}
		if len(r.Entries) != 1 || len(r.Registrations) != 1 || len(r.DispatchBindings) != 1 || len(r.InvocationContexts) != 1 || len(r.Callables) != 1 {
			t.Fatal("route retained another caller")
		}
		selected := javaRedirectIDs(t, r, source, map[string]javaRedirectCaller{"/second": want["/second"]})
		if selected["/second"] != ids["/second"] {
			t.Fatal("route changed redirect identity")
		}
	}
	browser := webScan(t, root, "", ui, true)
	if err := browser.FilterEntries(analysis.EntrySelection{Kind: "browser"}); err != nil {
		t.Fatal(err)
	}
	if len(browser.Entries) != len(scripts) || len(browser.Uses) != 0 || len(browser.InvocationContexts) != len(scripts) || len(browser.DispatchBindings) != len(scripts) {
		t.Fatal("unexpected browser selection")
	}
	seen := map[string]bool{}
	for _, e := range browser.Entries {
		if e.Browser == nil || len(e.Transports) != 0 || seen[e.Location.Span.File] {
			t.Fatal(e)
		}
		seen[e.Location.Span.File] = true
	}
	for file := range scripts {
		if !seen[file] {
			t.Errorf("missing browser entry for %s", file)
		}
		frontend := webScan(t, root, file, file, true)
		if len(frontend.Uses) != 0 || slices.ContainsFunc(frontend.Entries, func(e analysis.EntryPoint) bool { return e.Browser == nil || len(e.Transports) != 0 }) {
			t.Fatalf("%s script file included server analysis", file)
		}
		selected := webScan(t, root, "", file, true)
		for _, r := range []*analysis.AnalysisReport{frontend, selected} {
			if err := r.FilterEntries(analysis.EntrySelection{Kind: "browser", RegistrationFile: file}); err != nil {
				t.Fatal(err)
			}
		}
		standalone := browserRecords(t, frontend, file)
		if !bytes.Equal(standalone, browserRecords(t, selected, file)) {
			t.Errorf("changed browser records for %s", file)
		}
	}
}

type javaRedirectCaller struct {
	name, response, parameter, role, key, declaration string
}

func javaRedirectIDs(t *testing.T, r *analysis.AnalysisReport, source string, want map[string]javaRedirectCaller) map[string][7]string {
	t.Helper()
	if err := r.ValidateUses(); err != nil {
		t.Fatal(err)
	}
	if len(r.Uses) != len(want) {
		t.Fatalf("got %d uses, want %d", len(r.Uses), len(want))
	}
	ids := map[string][7]string{}
	for _, u := range r.Uses {
		if u.EntryFacts == nil || u.EntryFacts.HTTP == nil || u.DispatchFacts == nil || u.InvocationFacts == nil || u.CallableFacts == nil ||
			u.Kind != "open_redirect_candidate" || u.Redirect == nil || u.Redirect.ContractID != "java-servlet-redirect-v1" || u.Sink.Text != "response.sendRedirect(target)" || len(u.Dependencies) != 1 || u.Completeness == nil {
			t.Fatal(u)
		}
		route := u.EntryFacts.HTTP.Path
		caller, ok := want[route]
		if !ok || ids[route] != [7]string{} {
			t.Fatalf("unexpected or repeated route %s", route)
		}
		ctx, dispatch := u.InvocationFacts, u.DispatchFacts
		if ctx.EntryID != u.EntryID || ctx.ID != u.InvocationContextID || ctx.DispatchBindingID != dispatch.ID || dispatch.EntryID != u.EntryID || dispatch.CallableID != u.CallableFacts.ID ||
			!strings.Contains(u.CallableFacts.Definition.Text, "void "+caller.name+"(") || !slices.ContainsFunc(r.Registrations, func(reg analysis.EntryRegistration) bool {
			return reg.ID == dispatch.RegistrationID && reg.EntryID == u.EntryID
		}) {
			t.Fatalf("%s lost its caller", route)
		}
		dep := u.Dependencies[0]
		if len(ctx.Inputs) != 1 || dep.SinkSlot != "destination" || dep.Source.Text != caller.declaration {
			t.Fatalf("%s input %q", route, dep.Source.Text)
		}
		in := ctx.Inputs[0]
		if in.Role != caller.role || in.Parameter != caller.parameter || !slices.Equal(in.Projection, []string{caller.key}) || !slices.Equal(in.Origin.Evidence, []analysis.Evidence{dep.Source}) {
			t.Fatal(in)
		}
		var transfers []string
		for _, e := range dep.Transfers {
			transfers = append(transfers, e.Text)
		}
		if !slices.Equal(transfers, []string{caller.parameter, "String target", "target"}) {
			t.Fatal(transfers)
		}
		for role, expected := range map[string][]string{
			"input_source": {caller.declaration}, "redirect_operand": {"target"},
			"sink_binding": {"response.sendRedirect", "HttpServletResponse " + caller.response, caller.response, "HttpServletResponse response", "import jakarta.servlet.http.HttpServletResponse;"},
			"control_flow": {u.Sink.Text},
		} {
			var texts []string
			for _, e := range u.Completeness.Evidence[role] {
				texts = append(texts, e.Text)
			}
			if !slices.Equal(texts, expected) {
				t.Errorf("%s %s got %q", route, role, texts)
			}
		}
		invoked := u.Completeness.Evidence["invoked_callable"]
		if len(invoked) != 1 || !strings.HasPrefix(invoked[0].Text, `@GetMapping("`+route+`")`) || !strings.Contains(invoked[0].Text, "void "+caller.name+"(") || !strings.Contains(invoked[0].Text, caller.declaration) {
			t.Fatalf("%s wrong handler %v", route, invoked)
		}
		call := "jump(" + caller.response + ", " + caller.parameter + ")"
		if !slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool {
			return e.Kind == "helper_call" && e.Text == call && e.Span.StartByte == strings.Index(source, call)
		}) || !slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool {
			return e.Kind == "helper_signature" && e.Text == "private void jump(HttpServletResponse response, String target)"
		}) {
			t.Fatalf("missing %s", call)
		}
		for _, e := range slices.Concat([]analysis.Evidence{dep.Source, u.Sink}, dep.Transfers, u.Context, u.Completeness.Evidence["invoked_callable"]) {
			if e.SHA256 != fmt.Sprintf("%x", sha256.Sum256([]byte(source))) || e.Span.File != u.Sink.Span.File || e.Span.EndByte > len(source) || e.Span.StartByte < 0 || e.Span.StartByte >= e.Span.EndByte || source[e.Span.StartByte:e.Span.EndByte] != e.Text {
				t.Fatalf("wrong source for %q", e.Text)
			}
		}
		digest := ""
		if u.Components == nil || u.Components.Failure != "" || u.Components.Digest == "" {
			t.Errorf("%s redirect selection: %+v", route, u.Components)
		} else {
			digest = u.Components.Digest
		}
		ids[route] = [7]string{u.EntryID, dispatch.RegistrationID, dispatch.ID, u.CallableFacts.ID, ctx.ID, u.ID, digest}
	}
	if len(ids) == 2 {
		first, second := ids["/first"], ids["/second"]
		for i := 0; i < 6; i++ {
			if first[i] == "" || first[i] == second[i] {
				t.Fatalf("missing or shared caller identity at %d", i)
			}
		}
	}
	return ids
}

func TestJavaRedirectEntriesContinuity(t *testing.T) {
	const signature = ` @GetMapping("/later")
 public void later(HttpServletResponse out, @RequestParam("next") String url, @RequestParam("token") String token, @RequestParam("file") String file, @RequestParam("name") String name) {
 `
	const log = "log.info(token)"
	const read = "Files.readString(Path.of(file))"
	const query = `desk.send("SELECT name FROM items WHERE name = " + name)`
	const redirect = "out.sendRedirect(url)"
	for _, tc := range []struct {
		name, call string
		limit      bool
	}{
		{"plain", "", false},
		{"fixed", `out.sendRedirect("/local")`, false},
		{"redirect", redirect, false},
		{"excerpt", "out.sendRedirect(/*" + strings.Repeat("x", 4096) + "*/url)", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const server = "Pages.java"
			const ui = "ui/page.js"
			src := javaRedirectHeader + signature + tc.call + ";" + log + ";" + read + ";" + query + ";}}"
			if tc.call == "" {
				src = strings.Replace(src, "HttpServletResponse out, ", "", 1)
				src = strings.Replace(src, ";"+log, log, 1)
			}
			root := writeFixture(t, map[string]string{server: src, ui: `window.addEventListener("click", () => { document.title = "Ready"; });`})
			r := webScan(t, root, server, ui, false)
			if err := r.ValidateUses(); err != nil {
				t.Fatal(err)
			}
			var sinks []string
			for _, u := range r.Uses {
				if u.EntryFacts == nil || u.EntryFacts.HTTP == nil || u.EntryFacts.HTTP.Path != "/later" || u.Components == nil || u.Components.Failure != "" {
					t.Errorf("unexpected selection for %q", u.Sink.Text)
				}
				sinks = append(sinks, u.Sink.Text)
			}
			want := []string{log, read, query}
			if tc.call == redirect {
				want = append([]string{redirect}, want...)
			}
			if !slices.Equal(sinks, want) {
				t.Fatalf("sinks %q, want %q", sinks, want)
			}
			if slices.ContainsFunc(r.Gaps, func(g analysis.Gap) bool { return g.Kind == "work_limit" }) != tc.limit {
				t.Fatal(r.Gaps)
			}
		})
	}
}
