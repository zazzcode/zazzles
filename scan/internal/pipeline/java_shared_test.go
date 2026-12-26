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
	"github.com/zazzcode/zazzles/scan/internal/report"
)

type javaLogSite struct{ path, sink string }
type javaLogInput struct{ field, argument, call string }
type javaLogIDs struct{ entry, invocation, use string }

func TestJavaSharedMethod(t *testing.T) {
	const server = "api/Pages.java"
	const ui = "ui/page.ts"
	const script = `const label: HTMLElement = document.getElementById("status")!;
window.addEventListener("click", () => { label.textContent = "Ready"; });`
	const head = `import example.web.Controller;
import example.web.Get;
import example.web.QueryValue;
@Controller("/pages") class Pages {
    private final java.util.logging.Logger log = java.util.logging.Logger.getLogger("pages");
`
	const first = `    @Get("/first")
    public void first(@QueryValue("token") String red, @QueryValue("password") String pin) {
        save(red, pin);
    }
`
	const second = `    @Get("/second")
    public void second(@QueryValue("token") String blue, @QueryValue("password") String code) {
        save(blue, "fixed");
    }
`
	const helper = `private void save(String a, String b) { log.info(a); log.info(b); }`
	const one, two = "/pages/first", "/pages/second"
	const a, b = "log.info(a)", "log.info(b)"
	want := map[javaLogSite]javaLogInput{
		{one, a}: {"token", "red", "save(red, pin)"},
		{one, b}: {"password", "pin", "save(red, pin)"},
		{two, a}: {"token", "blue", `save(blue, "fixed")`},
	}
	// Move the second argument to the other caller. The number of uses and
	// the number reaching each site stay the same.
	moved := map[javaLogSite]javaLogInput{
		{one, a}: {"token", "red", `save(red, "fixed")`},
		{two, a}: {"token", "blue", "save(blue, code)"},
		{two, b}: {"password", "code", "save(blue, code)"},
	}
	for _, tc := range []struct {
		name, handlers string
		want           map[javaLogSite]javaLogInput
	}{
		{"first", first + second, want},
		{"reversed", second + first, want},
		{"second", strings.Replace(first, "red, pin", `red, "fixed"`, 1) + strings.Replace(second, `blue, "fixed"`, "blue, code", 1), moved},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := head + tc.handlers + "    " + helper + "\n}"
			root := writeFixture(t, map[string]string{server: source, ui: script})
			start := strings.Index(source, helper)
			digest := fmt.Sprintf("%x", sha256.Sum256([]byte(source)))
			fn := analysis.FunctionID(server, digest, start, start+len(helper))
			explicit := webScan(t, root, server, ui, false)
			mixed := webScan(t, root, "", ui, true)
			if len(explicit.Entries) != 2 || len(mixed.Entries) != 3 {
				t.Fatal("expected two routes and one sibling browser entry")
			}
			ids := checkJavaLogSites(t, explicit, tc.want)
			if !maps.Equal(ids, checkJavaLogSites(t, mixed, tc.want)) {
				t.Fatal("adding a browser changed Java identities")
			}
			t.Run("card", func(t *testing.T) {
				for _, r := range []*analysis.AnalysisReport{explicit, mixed} {
					report.Enrich(r)
					checkJavaLogCard(t, r, fn)
				}
			})
			checkJavaLogSelection(t, root, ui, fn, tc.want, ids)
		})
	}
}

func checkJavaLogSites(t *testing.T, r *analysis.AnalysisReport, want map[javaLogSite]javaLogInput) map[javaLogSite]javaLogIDs {
	t.Helper()
	if err := r.ValidateUses(); err != nil {
		t.Fatal(err)
	}
	ids := make(map[javaLogSite]javaLogIDs)
	for _, u := range r.Uses {
		if u.EntryFacts == nil || u.EntryFacts.HTTP == nil || u.InvocationFacts == nil || len(u.Dependencies) != 1 {
			t.Fatalf("incomplete Java use %s", u.ID)
		}
		site := javaLogSite{u.EntryFacts.HTTP.Path, u.Sink.Text}
		input, ok := want[site]
		if !ok || ids[site] != (javaLogIDs{}) {
			t.Fatalf("unexpected or duplicate site %+v", site)
		}
		dep := u.Dependencies[0]
		bound := slices.ContainsFunc(u.InvocationFacts.Inputs, func(in analysis.InputBinding) bool {
			return in.Parameter == input.argument && slices.Equal(in.Projection, []string{input.field}) &&
				len(in.Origin.Evidence) == 1 && in.Origin.Evidence[0] == dep.Source
		})
		call := slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool {
			return e.Kind == "helper_call" && e.Text == input.call
		})
		formal := strings.TrimSuffix(strings.TrimPrefix(site.sink, "log.info("), ")")
		steps := dep.Transfers
		source := fmt.Sprintf(`@QueryValue("%s") String %s`, input.field, input.argument)
		if !bound || dep.Source.Text != source || !call || len(steps) != 3 ||
			steps[0].Kind != "argument" || steps[0].Text != input.argument ||
			steps[1].Kind != "parameter" || steps[1].Text != "String "+formal ||
			steps[2].Kind != "log_argument" || steps[2].Text != formal {
			t.Fatalf("%+v got %q via %v, want %+v", site, dep.Source.Text, steps, input)
		}
		ids[site] = javaLogIDs{u.EntryID, u.InvocationContextID, u.ID}
	}
	if len(ids) != len(want) {
		t.Fatalf("sites %v, want %v", ids, want)
	}
	return ids
}

func checkJavaLogCard(t *testing.T, r *analysis.AnalysisReport, fn string) {
	t.Helper()
	s := r.SharedCode
	if len(s.Cards) != 1 || s.Cards[0].FunctionID != fn || s.Cards[0].ID != analysis.CardID(fn, "") || len(s.Cards[0].PlaceIDs) != 2 {
		t.Fatalf("cards %+v, want one card of %s with both operations", s.Cards, fn)
	}
	if err := analysis.ValidateFunctions(r); err != nil {
		t.Fatal(err)
	}
	if len(r.Functions) != 1 || r.Functions[0].ID != fn || r.Functions[0].Name != "Pages.save" {
		t.Fatalf("functions %+v", r.Functions)
	}
	homes, err := analysis.BuildHomes(r)
	if err != nil {
		t.Fatal(err)
	}
	if len(homes.Cards) != 1 || len(homes.Cards[0].Operations) != 2 || len(homes.Cards[0].Entries) != 2 || len(r.Findings) != len(r.Uses) {
		t.Fatalf("homes %+v", homes.Cards)
	}
	for i, f := range r.Findings {
		if homes.Of[i] != (analysis.Home{Kind: analysis.HomeCard, ID: s.Cards[0].ID}) || f.Status != "needs_review" {
			t.Fatalf("finding %s at %v with status %s", f.ID, homes.Of[i], f.Status)
		}
	}
	for _, u := range r.Uses {
		id := analysis.SharedPlaceID(analysis.SharedRoleOperation, u.Sink.Span, u.Sink.SHA256)
		index := slices.IndexFunc(s.Places, func(p analysis.SharedPlace) bool { return p.ID == id })
		if u.FunctionID != fn || !slices.Contains(s.Cards[0].PlaceIDs, id) || index < 0 {
			t.Fatalf("use %s missing from the helper card", u.ID)
		}
		p := s.Places[index]
		n := 1
		if u.Sink.Text == "log.info(a)" {
			n = 2
		}
		if len(p.Entries) != n || !slices.ContainsFunc(p.Entries, func(e analysis.SharedPlaceEntry) bool {
			return e.EntryID == u.EntryID && slices.Equal(e.UseIDs, []string{u.ID}) && slices.Equal(e.Statuses, []string{"needs_review"})
		}) {
			t.Fatalf("%s reach %+v, missing %s for %s", u.Sink.Text, p.Entries, u.ID, u.EntryID)
		}
	}
}

func checkJavaLogSelection(t *testing.T, root, ui, fn string, want map[javaLogSite]javaLogInput, ids map[javaLogSite]javaLogIDs) {
	t.Helper()
	for _, path := range []string{"/pages/first", "/pages/second"} {
		r := webScan(t, root, "", ui, true)
		if err := r.FilterEntries(analysis.EntrySelection{Route: path}); err != nil {
			t.Fatal(err)
		}
		if len(r.Entries) != 1 || len(r.Registrations) != 1 || len(r.DispatchBindings) != 1 || len(r.Callables) != 1 || len(r.InvocationContexts) != 1 {
			t.Fatalf("%s retained a sibling", path)
		}
		selected := maps.Clone(want)
		maps.DeleteFunc(selected, func(s javaLogSite, _ javaLogInput) bool { return s.path != path })
		for site, got := range checkJavaLogSites(t, r, selected) {
			if got != ids[site] {
				t.Fatalf("%+v changed identity", site)
			}
		}
		report.Enrich(r)
		if len(r.Findings) != len(selected) || len(r.SharedCode.Cards)+len(r.SharedCode.Places) != 0 {
			t.Fatalf("%s findings %d shared %+v", path, len(r.Findings), r.SharedCode)
		}
		if len(r.Functions) != 1 || r.Functions[0].ID != fn {
			t.Errorf("%s lost its method", path)
		}
		for _, f := range r.Findings {
			if f.EntryID != r.Entries[0].ID || f.InvocationContextID != r.InvocationContexts[0].ID ||
				!slices.ContainsFunc(r.Uses, func(u analysis.CandidateUse) bool { return u.ID == f.UseID }) {
				t.Fatalf("%s retained a sibling finding %s", path, f.ID)
			}
		}
		for _, u := range r.Uses {
			if u.FunctionID != fn {
				t.Errorf("%s use %s lost its method reference", path, u.ID)
			}
		}
	}
	mixed := webScan(t, root, "", ui, true)
	browser := webScan(t, root, ui, ui, true)
	if !bytes.Equal(browserRecords(t, mixed, ui), browserRecords(t, browser, ui)) {
		t.Fatal("Java changed the browser context")
	}
	for _, r := range []*analysis.AnalysisReport{mixed, browser} {
		report.Enrich(r)
		if len(r.Functions)+len(r.SharedCode.Cards)+len(r.SharedCode.Places) != 0 {
			t.Fatal("browser selection retained Java shared code")
		}
	}
}

// Two modules can contain identical controllers. The file remains part of
// the method's identity even when the name, range and source digest agree.
func TestJavaSharedMethodFiles(t *testing.T) {
	const controller = `import example.web.Controller;
import example.web.Get;
import example.web.QueryValue;
@Controller("/pages") class Pages {
    private final java.util.logging.Logger log = java.util.logging.Logger.getLogger("pages");
    @Get("/first") public void first(@QueryValue("token") String value) { log.info(value); }
}`
	root := writeFixture(t, map[string]string{
		"a/Pages.java": controller,
		"b/Pages.java": controller,
		"c/Empty.java": "class Empty {}",
	})
	r, err := Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Uses) != 2 || len(r.Functions) != 2 || r.Functions[0].ID >= r.Functions[1].ID {
		t.Fatalf("got %d uses and functions %+v", len(r.Uses), r.Functions)
	}
	if err := analysis.ValidateFunctions(r); err != nil {
		t.Fatal(err)
	}
	for _, use := range r.Uses {
		if !slices.ContainsFunc(r.Functions, func(f analysis.EnclosingFunction) bool {
			return f.ID == use.FunctionID && f.Span.File == use.Sink.Span.File && f.Name == "Pages.first"
		}) {
			t.Fatalf("wrong method for %s in %s", use.ID, use.Sink.Span.File)
		}
	}
}
