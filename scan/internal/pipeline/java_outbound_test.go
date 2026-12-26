package pipeline

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/report"
)

func TestJavaOutboundEntries(t *testing.T) {
	const source = `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.client.RestOperations;
@RestController class Pages { // café
 private final RestOperations client;
 @GetMapping("/first") public void first(@RequestParam("unused") String key) { relay("https://one.invalid/"); }
 @GetMapping("/second") public void second() { relay("https://two.invalid/"); }
 @GetMapping("/dynamic") public void dynamic(@RequestParam("target") String input) { relay(input); }
 @GetMapping("/direct") public void direct() { client.headForHeaders("https://direct.invalid/"); }
 private void relay(String target) { client.headForHeaders(target); }
}`
	const js = `window.addEventListener("click", () => { document.title = "Ready"; });`
	const ts = `const button: HTMLElement = document.getElementById("save")!;
window.addEventListener("click", () => { button.textContent = "Ready"; });`
	const helper = "client.headForHeaders(target)"
	const contract = "java-spring-head-observation-v1"
	for _, dir := range []string{"api/src/main/resources/static/", "ui/src/"} {
		t.Run(dir, func(t *testing.T) {
			root := writeFixture(t, map[string]string{javaOperandServer: source, dir + "page.js": js, dir + "page.ts": ts})
			scan := func(entry string) *analysis.AnalysisReport {
				return webScan(t, root, entry, dir+"page.js", entry != javaOperandServer)
			}
			single, mixed := scan(javaOperandServer), scan("")
			if len(single.Entries) != 4 || len(mixed.Entries) != 6 || !reflect.DeepEqual(single.Uses, mixed.Uses) || len(single.Uses) != 3 {
				t.Fatalf("entry counts %d/%d, uses %d/%d", len(single.Entries), len(mixed.Entries), len(single.Uses), len(mixed.Uses))
			}
			want := map[string]string{"/first": `"https://one.invalid/"`, "/second": `"https://two.invalid/"`, "/direct": `"https://direct.invalid/"`}
			for _, r := range []*analysis.AnalysisReport{single, mixed} {
				if err := r.ValidateUses(); err != nil {
					t.Fatal(err)
				}
				if !slices.ContainsFunc(r.Gaps, func(g analysis.Gap) bool {
					return g.Kind == "java_outbound_unresolved" && g.At.File == javaOperandServer && g.At.StartByte == strings.Index(source, helper) && g.At.EndByte == strings.Index(source, helper)+len(helper)
				}) {
					t.Fatal("missing destination gap", r.Gaps)
				}
				report.Enrich(r)
				if err := r.Catalog().Validate(); err != nil {
					t.Fatal(err)
				}
				if len(r.Findings) != 3 {
					t.Fatal(r.Findings)
				}
				seen := map[string]bool{}
				for _, u := range r.Uses {
					if u.EntryFacts == nil || u.EntryFacts.HTTP == nil || u.InvocationFacts == nil || u.InvocationFacts.EntryID != u.EntryID || u.InvocationFacts.ID != u.InvocationContextID || u.EntryFacts.ID != u.EntryID || u.Components == nil || u.Components.Failure != "" || u.Components.Pack.ID != "pack.outbound" || u.Kind != "outbound_http_candidate" || u.APIModel == nil || u.APIModel.ID != contract || u.APIModel.Library != "org.springframework.web.client.RestOperations" || len(u.Dependencies) != 0 {
						t.Fatal(u)
					}
					route := u.EntryFacts.HTTP.Path
					literal := want[route]
					if literal == "" || seen[route] {
						t.Fatal(route)
					}
					seen[route] = true
					o := u.Outbound
					if o == nil || o.Operation != "RestOperations.headForHeaders" || o.ContractID != contract || o.Transport != "" || o.DestinationOrigin != analysis.DestinationConstant || len(o.Paths) != 0 || o.Provenance == nil {
						t.Fatal(o)
					}
					p := o.Provenance
					operand := "target"
					if route == "/direct" {
						operand = literal
					}
					if len(p.Binding) == 0 || len(p.Origins) != 1 || p.Operand.Kind != "destination_operand" || p.Operand.Text != operand || u.Sink.Text != "client.headForHeaders("+operand+")" {
						t.Fatal(p)
					}
					origin := p.Origins[0]
					if origin.Origin != analysis.DestinationConstant || origin.Source.Kind != "destination_literal" || origin.Source.Text != literal || origin.Source.Span.StartByte != strings.Index(source, literal) || origin.Source.Span.File != javaOperandServer {
						t.Fatal(origin)
					}
					if !slices.ContainsFunc(r.Findings, func(f analysis.Finding) bool {
						return f.UseID == u.ID && f.EntryID == u.EntryID && f.InvocationContextID == u.InvocationContextID && f.AssessmentState == "not_run" && f.GroupedInto == ""
					}) {
						t.Fatal("missing independent finding", route)
					}
					if route != "/direct" && !slices.ContainsFunc(r.SharedCode.Places, func(p analysis.SharedPlace) bool {
						return p.Location == u.Sink.Span && len(p.Entries) == 2 && slices.ContainsFunc(p.Entries, func(e analysis.SharedPlaceEntry) bool {
							return e.EntryID == u.EntryID && slices.Equal(e.UseIDs, []string{u.ID})
						})
					}) {
						t.Fatal("lost shared caller", route)
					}
				}
			}
			for _, route := range []string{"/first", "/second", "/direct", "/dynamic"} {
				selected := scan("")
				if err := selected.FilterEntries(analysis.EntrySelection{Route: route}); err != nil {
					t.Fatal(err)
				}
				report.Enrich(selected)
				if len(selected.Entries) != 1 || len(selected.SharedCode.Places) != 0 {
					t.Fatal(route)
				}
				if route == "/dynamic" {
					if len(selected.Uses)+len(selected.Findings) != 0 {
						t.Fatal("dynamic observation", selected.Uses)
					}
					continue
				}
				if len(selected.Uses) != 1 || len(selected.Findings) != 1 || !slices.ContainsFunc(single.Uses, func(u analysis.CandidateUse) bool {
					return u.EntryID == selected.Entries[0].ID && reflect.DeepEqual(u, selected.Uses[0])
				}) {
					t.Fatal("changed route", route)
				}
			}
			for _, r := range []*analysis.AnalysisReport{scan(""), scan(dir + "page.js"), scan(dir + "page.ts")} {
				if err := r.FilterEntries(analysis.EntrySelection{Kind: "browser"}); err != nil {
					t.Fatal(err)
				}
				report.Enrich(r)
				if len(r.Entries) != 2 || len(r.Uses)+len(r.Findings)+len(r.SharedCode.Places) != 0 {
					t.Fatal("browser scope retained server observations")
				}
				for _, ext := range []string{".js", ".ts"} {
					if !slices.ContainsFunc(r.Entries, func(e analysis.EntryPoint) bool { return e.Browser != nil && e.Location.Span.File == dir+"page"+ext }) {
						t.Fatal("missing browser entry", ext)
					}
				}
			}
		})
	}
}
