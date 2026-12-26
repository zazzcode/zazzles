package pipeline

import (
	"crypto/sha256"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/report"
)

const javaOperandImports = `import example.web.Controller;
import example.web.Get;
import example.web.QueryValue;
import example.web.Header;
`

const javaOperandHandlers = `@Controller("/pages") class Pages { // café
    @Get("/first") public void first(@QueryValue("source") String text) { run(text); }
    @Get("/second") public void second(@Header("Script") String value) { run(value); }
    @Get("/fixed") public void fixed(@QueryValue("unused") String ignored) { run("constant"); }
`

func TestJavaCodeEntries(t *testing.T) {
	checkJavaOperandEntries(t, "import javax.script.ScriptEngine;", "private final ScriptEngine engine;",
		"private void run(String script) { engine.eval(script); }", func(t *testing.T, u analysis.CandidateUse) {
			const contract = "java-script-engine-v1"
			c := u.Code
			if u.Kind != "code_execution_candidate" || u.Sink.Text != "engine.eval(script)" || u.APIModel == nil || u.APIModel.ID != contract || u.APIModel.Library != "javax.script.ScriptEngine" ||
				c == nil || c.ContractID != contract || c.Operation != "ScriptEngine.eval" || c.ExecutionContext != "server" || c.Shape != "whole_program" ||
				len(c.Paths) != 1 || c.Paths[0].Operand != "code" || c.Paths[0].Dependency != 0 || c.Paths[0].Protection != "raw" {
				t.Fatalf("wrong script binding for %s: %+v", u.ID, c)
			}
			dep := u.Dependencies[0]
			steps := dep.Transfers
			if dep.SinkSlot != "code" || len(steps) != 3 || steps[1].Text != "String script" || steps[2].Kind != "code_operand" || steps[2].Text != "script" ||
				!slices.Equal(u.Completeness.Evidence["code_operand"], []analysis.Evidence{steps[2]}) {
				t.Fatalf("wrong operand for %s: %+v", u.ID, dep)
			}
		})
}

const javaOperandServer = "api/src/main/java/Pages.java"

// The same three handlers exercise one helper with a query, a header and a
// literal. Only the two request operands belong on the shared operation card.
func checkJavaOperandEntries(t *testing.T, imports, field, helper string, check func(*testing.T, analysis.CandidateUse)) {
	t.Helper()
	source := javaOperandImports + imports + "\n" + javaOperandHandlers + "    " + field + "\n    " + helper + "\n}\n" + javaRegistrationHooks
	const js = `window.addEventListener("click", () => { document.title = "Ready"; });`
	const ts = `const button: HTMLElement = document.getElementById("save")!;
window.addEventListener("click", () => { button.textContent = "Ready"; });`
	for _, dir := range []string{"api/src/main/resources/static/", "ui/src/"} {
		t.Run(dir, func(t *testing.T) {
			root := writeFixture(t, map[string]string{javaOperandServer: source, dir + "page.js": js, dir + "page.ts": ts})
			scan := func(entry string) *analysis.AnalysisReport {
				return webScan(t, root, entry, dir+"page.js", entry != javaOperandServer)
			}
			explicit, mixed := scan(javaOperandServer), scan("")
			for _, r := range []*analysis.AnalysisReport{explicit, mixed} {
				checkJavaOperandOwners(t, r, source, helper, check, "")
			}
			if len(explicit.Entries) != 3 || len(mixed.Entries) != 5 || !reflect.DeepEqual(explicit.Uses, mixed.Uses) {
				t.Fatal("mixed scan changed HTTP uses or entry counts")
			}
			for _, route := range []string{"/first", "/second", "/fixed"} {
				selected := scan("")
				if err := selected.FilterEntries(analysis.EntrySelection{Route: "/pages" + route}); err != nil {
					t.Fatal(err)
				}
				checkJavaOperandOwners(t, selected, source, helper, check, route)
				standalone := scan(javaOperandServer)
				if err := standalone.FilterEntries(analysis.EntrySelection{Route: "/pages" + route}); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(selected.Catalog(), standalone.Catalog()) {
					t.Fatalf("%s changed entry associations", route)
				}
				for _, u := range selected.Uses {
					if !slices.ContainsFunc(explicit.Uses, func(original analysis.CandidateUse) bool { return reflect.DeepEqual(original, u) }) {
						t.Fatalf("%s changed its operation after filtering", route)
					}
				}
			}
			browser := scan("")
			if err := browser.FilterEntries(analysis.EntrySelection{Kind: "browser"}); err != nil {
				t.Fatal(err)
			}
			// A full scan retains the untied handoff even after entry filtering.
			checkJavaRegistrationRows(t, browser, javaOperandServer, source, 1)
			for _, r := range []*analysis.AnalysisReport{browser, scan(dir + "page.js"), scan(dir + "page.ts")} {
				report.Enrich(r)
				if r != browser {
					checkJavaRegistrationRows(t, r, javaOperandServer, source, 0)
				}
				if !reflect.DeepEqual(browser.Catalog(), r.Catalog()) {
					t.Fatal("browser scope changed entry ownership")
				}
				if err := r.Catalog().Validate(); err != nil {
					t.Fatal(err)
				}
				if len(r.Entries) != 2 || len(r.Callables) != 2 || len(r.Registrations) != 2 || len(r.DispatchBindings) != 2 || len(r.InvocationContexts) != 2 ||
					len(r.Uses)+len(r.Findings)+len(r.Functions)+len(r.SharedCode.Cards)+len(r.SharedCode.Places) != 0 {
					t.Fatal("browser scope retained server evidence")
				}
				for _, file := range []string{dir + "page.js", dir + "page.ts"} {
					if !slices.ContainsFunc(r.Entries, func(e analysis.EntryPoint) bool {
						return e.Browser != nil && e.Browser.Event == "click" && e.Location.Span.File == file && len(e.Transports) == 0
					}) {
						t.Fatalf("missing independent event for %s", file)
					}
				}
			}
		})
	}
}

func checkJavaOperandOwners(t *testing.T, r *analysis.AnalysisReport, source, helper string, check func(*testing.T, analysis.CandidateUse), route string) {
	t.Helper()
	if err := r.ValidateUses(); err != nil {
		t.Fatal(err)
	}
	checkJavaRegistrationRows(t, r, javaOperandServer, source, 1)
	report.Enrich(r)
	if err := analysis.ValidateFunctions(r); err != nil {
		t.Fatal(err)
	}
	if err := r.Catalog().Validate(); err != nil {
		t.Fatal(err)
	}
	if len(r.Registrations) != len(r.Entries) || len(r.DispatchBindings) != len(r.Entries) || len(r.InvocationContexts) != len(r.Entries) ||
		route != "" && (len(r.Entries) != 1 || len(r.Callables) != 1) {
		t.Fatal("unexpected entry associations")
	}
	want := map[string]struct{ role, key, arg, declaration string }{
		"/first":  {"http.query", "source", "text", `@QueryValue("source") String text`},
		"/second": {"http.header", "Script", "value", `@Header("Script") String value`},
		"/fixed":  {"http.query", "unused", "ignored", `@QueryValue("unused") String ignored`},
	}
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(source)))
	start := strings.Index(source, helper)
	fn := analysis.FunctionID(javaOperandServer, digest, start, start+len(helper))
	seen := map[string]bool{}
	for _, entry := range r.Entries {
		if entry.HTTP == nil {
			continue
		}
		path := strings.TrimPrefix(entry.HTTP.Path, "/pages")
		caller, ok := want[path]
		if !ok || seen[path] || entry.HTTP.Path != "/pages"+path || route != "" && path != route {
			t.Fatal(entry)
		}
		seen[path] = true
		if path == "/fixed" {
			continue
		}
		idx := slices.IndexFunc(r.Uses, func(u analysis.CandidateUse) bool { return u.EntryID == entry.ID })
		if idx < 0 {
			t.Fatalf("%s missing use", path)
		}
		u := r.Uses[idx]
		ctx, b, c := u.InvocationFacts, u.DispatchFacts, u.CallableFacts
		if ctx == nil || b == nil || c == nil || u.EntryFacts == nil || u.EntryFacts.ID != entry.ID ||
			ctx.ID != u.InvocationContextID || ctx.EntryID != entry.ID || ctx.DispatchBindingID != b.ID || b.EntryID != entry.ID || b.CallableID != c.ID ||
			c.Definition.SHA256 != digest || c.Definition.Span.File != javaOperandServer || !strings.Contains(c.Definition.Text, "void "+path[1:]+"(") || u.FunctionID != fn || u.Components == nil || u.Components.Failure != "" || u.Components.Digest == "" ||
			len(u.Dependencies) != 1 || len(ctx.Inputs) != 1 || u.Completeness == nil {
			t.Fatalf("wrong owner for %s", path)
		}
		if !slices.ContainsFunc(r.Registrations, func(reg analysis.EntryRegistration) bool {
			return reg.EntryID == entry.ID && reg.ID == b.RegistrationID && reg.Origin.Text == `@Get("`+path+`")` && reg.Origin.SHA256 == digest
		}) {
			t.Fatalf("%s lost its registration", path)
		}
		dep, in := u.Dependencies[0], ctx.Inputs[0]
		if in.Role != caller.role || in.Parameter != caller.arg || !slices.Equal(in.Projection, []string{caller.key}) || in.Origin.Kind != "external" ||
			in.Origin.RelatedEntryID != "" || dep.Source.Text != caller.declaration || !slices.Equal(in.Origin.Evidence, []analysis.Evidence{dep.Source}) ||
			len(dep.Transfers) == 0 || dep.Transfers[0].Text != caller.arg || !slices.Equal(u.Completeness.Evidence["input_source"], []analysis.Evidence{dep.Source}) {
			t.Fatalf("%s lost its request origin", path)
		}
		call := "run(" + caller.arg + ")"
		invoked := u.Completeness.Evidence["invoked_callable"]
		if len(invoked) != 1 || !strings.Contains(invoked[0].Text, caller.declaration) || !strings.Contains(invoked[0].Text, "void "+path[1:]+"(") {
			t.Fatalf("%s wrong handler evidence", path)
		}
		if !slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool {
			return e.Kind == "helper_call" && e.Text == call && e.Span.StartByte == strings.Index(source, call)
		}) {
			t.Fatalf("%s lost its helper call", path)
		}
		for _, e := range slices.Concat([]analysis.Evidence{dep.Source, u.Sink}, dep.Transfers, u.Context, u.Completeness.Evidence["invoked_callable"]) {
			s := e.Span
			if e.SHA256 != digest || s.File != javaOperandServer || s.StartByte < 0 || s.StartByte >= s.EndByte || s.EndByte > len(source) || source[s.StartByte:s.EndByte] != e.Text {
				t.Fatalf("%s wrong evidence for %q", path, e.Text)
			}
		}
		check(t, u)
	}
	if route == "" && len(seen) != 3 || route != "" && !seen[route] {
		t.Fatal(seen)
	}
	n := len(seen)
	if seen["/fixed"] {
		n--
	}
	if len(r.Uses) != n || len(r.Findings) != n || len(r.Functions) != min(n, 1) {
		t.Fatal("unexpected operation count")
	}
	for _, u := range r.Uses {
		if !slices.ContainsFunc(r.Findings, func(f analysis.Finding) bool {
			return f.UseID == u.ID && f.EntryID == u.EntryID && f.InvocationContextID == u.InvocationContextID
		}) {
			t.Fatalf("missing finding for %s", u.ID)
		}
	}
	shared := r.SharedCode
	if n < 2 {
		if len(shared.Cards)+len(shared.Places) != 0 {
			t.Fatal("route retained a shared operation")
		}
		return
	}
	if len(shared.Cards) != 1 || len(shared.Places) != 1 || shared.Cards[0].FunctionID != fn || shared.Cards[0].ID != analysis.CardID(fn, "") || !slices.Equal(shared.Cards[0].PlaceIDs, []string{shared.Places[0].ID}) || len(shared.Places[0].Entries) != n {
		t.Fatal("missing shared operation")
	}
	for _, u := range r.Uses {
		if shared.Places[0].ID != analysis.SharedPlaceID(analysis.SharedRoleOperation, u.Sink.Span, digest) || !slices.ContainsFunc(shared.Places[0].Entries, func(e analysis.SharedPlaceEntry) bool {
			return e.EntryID == u.EntryID && slices.Equal(e.UseIDs, []string{u.ID})
		}) {
			t.Fatalf("missing %s from shared operation", u.ID)
		}
	}
}
