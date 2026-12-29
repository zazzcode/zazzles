package planpage

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
	"github.com/zazzcode/zazzles/internal/reportview"
)

var (
	iconForm   = regexp.MustCompile(`<link rel="icon" href="data:image/svg\+xml,[^"]+">`)
	policyForm = regexp.MustCompile(`<meta http-equiv="Content-Security-Policy" content="([^"]*)">`)
	hrefForm   = regexp.MustCompile(`\shref="([^"]*)"`)
	valueForm  = regexp.MustCompile(`="[^"]*"`) // a value of an attribute cannot add another one: its quotes are escaped
	idForm     = regexp.MustCompile(`\sid="([^"]*)"`)
	foldForm   = regexp.MustCompile(`<details( open)?><summary>[^<]`)
)

// inert says what in a page could load or run something.
func inert(t *testing.T, name, doc string) {
	t.Helper()
	if n := len(iconForm.FindAllString(doc, -1)); n != 1 {
		t.Errorf("%s has %d icons", name, n)
	}
	policy := policyForm.FindStringSubmatch(doc)
	if policy == nil || !strings.Contains(policy[1], "default-src &#39;none&#39;") && !strings.Contains(policy[1], "default-src 'none'") || strings.Contains(policy[1], "script-src") {
		t.Errorf("%s has the policy %q", name, policy)
	}
	rest := iconForm.ReplaceAllString(doc, "")
	if found := regexp.MustCompile(`(?i)<(script|iframe|link|img|object|embed|base|form)\b|<[^>]*\s(src|srcset|style|on[a-z]+)\s*=|@import|url\(`).FindString(valueForm.ReplaceAllString(rest, `=""`)); found != "" {
		t.Errorf("%s has %q", name, found)
	}
	for _, href := range hrefForm.FindAllStringSubmatch(rest, -1) {
		if !strings.HasPrefix(href[1], "#") && !strings.HasPrefix(href[1], "https://") {
			t.Errorf("%s links %q", name, href[1])
		}
	}
}

func TestPageLoadsNothing(t *testing.T) {
	for _, at := range allPages(t) {
		inert(t, at.name, at.doc)
	}
}

func TestOnlyAPlainHTTPSAddressIsLinked(t *testing.T) {
	for address, want := range map[string]bool{"https://registry.example/a/1": true, "http://registry.example/a/1": false, "javascript:alert(1)": false,
		"https://name:word@registry.example/": false, "//registry.example/a": false, "https:///a": false, "https://:443/x": false, "https://registry.example/%zz": false, "data:text/html,x": false, "": false} {
		if got := linked("a 1", &address); (got.URL != "") != want || got.Text != "a 1" {
			t.Errorf("%q gives %+v", address, got)
		}
	}
	r := changed(t, noLines(t), func(b *plan.Beside) {
		b.Targets = []plan.TargetRelease{
			{Place: plan.PlaceCommon, Step: "flour", Package: "flour", Version: "2.0.4", URL: ptr("ftp://mill.example/flour")},
			{Place: plan.PlaceCommon, Step: "yeast", Package: "yeast", Version: "2.0.4"}}
	})
	references := fold(t, drawn(t, r), "p1", "References")
	has(t, "references", plain(references), "flour 2.0.4", "yeast 2.0.4")
	lacks(t, "references", references, "mill.example", "ZgotmplZ")
}

// hostile gives a record in which every text that is not of a closed set tries to be active.
func hostile(t *testing.T) (plan.Record, string) {
	t.Helper()
	long := strings.Repeat("z", 5000)
	attack := "\"'><script>alert(1)</script><img src=x onerror=alert(1)>\u202e\u2066\u3164\ufe0f" + long
	address := ptr("javascript:alert(1)//" + attack)
	runtime := kiln()
	runtime.ID, runtime.Name, runtime.Line, runtime.TargetLine, runtime.Source = attack, attack, attack, attack, attack
	runtime.Publisher, runtime.Open = attack, []plan.Open{{About: attack, Reason: plan.ReasonListCut, Look: attack}}
	step := func(id string, change ...func(*plan.Step)) plan.Step {
		return madeStep(id+attack, append(change, func(s *plan.Step) {
			s.Runtime = plan.StepRuntime{State: plan.RuntimeNeeded, Runtime: attack, Requires: attack}
			s.Commands = []string{attack}
			s.Edits[0].File, s.Edits[0].Before, s.Edits[0].After, s.Edits[0].Target = attack, attack, attack+id, attack
			s.Moves = []plan.Move{{Name: attack, From: attack, To: attack, Line: plan.LineLeaves}}
			s.Open = append(s.Open, plan.Open{About: attack, Reason: plan.ReasonListCut, Look: attack})
		})...)
	}
	in := madeProject(attack, step("1"), step("2", leaves), step("3", forced))
	in.Ecosystem, in.Runtimes = attack, []plan.Runtime{runtime}
	none := without("other"+attack, plan.AboutPlan, plan.NoPlanPinsWithoutOrder)
	none.Ecosystem, none.NoPlan.Look = attack, attack
	r := made(t, in, none)
	r.Identity = plan.Identity{Target: attack, Revision: &attack, Build: plan.ToolBuild{AuditVersion: attack, VCSRevision: attack}}
	r.Run = &plan.Run{AssessedAt: &attack, AuditVersion: attack, Scope: "all", Sources: []plan.AdvisorySource{{Name: attack, Statuses: []string{attack}}}, Limits: []string{attack}}
	for i, p := range r.Projects {
		b := *p.Beside
		note := []plan.Note{{Code: attack, Text: attack}}
		at := []plan.StateAt{}
		for _, end := range p.Ends {
			at = append(at, plan.StateAt{Place: end.Place, State: plan.ExploitedNotKnown})
		}
		b.Exploited.Entries = []plan.ExploitedEntry{{ID: attack, URL: address, Package: attack, Version: attack, At: at}}
		b.Limits, b.Fit = &plan.PlannerLimits{State: plan.LimitsPartial, Reasons: note}, note
		b.JudgedOn = &plan.JudgedOn{Name: attack, Line: &attack, IsToday: plan.IsTodayNo}
		b.Support = []plan.Support{{Name: attack, Today: &plan.SupportLine{Line: attack, Status: plan.StatusEOL}, DeclaredIn: []string{attack}, ScheduleURL: address, ScheduleRead: &attack}}
		b.ReleaseAge = plan.ReleaseAge{State: plan.AgeApplied, Source: &attack, PassedOver: []plan.PackageRelease{{Package: attack, Version: attack}}}
		b.Checks = plan.Checks{Done: []string{attack}, NotDone: []string{attack}}
		for j := range b.StaysOpen {
			e := &b.StaysOpen[j]
			e.Source, e.Packages[0].Name, e.Packages[0].Version, e.Advisories = attack, attack, attack, []plan.Advisory{{ID: attack, URL: address}}
			e.Reason, e.Way.Text = note[0], attack
		}
		for _, s := range p.Steps {
			b.Targets = append(b.Targets, plan.TargetRelease{Place: s.Place, Step: s.ID, Package: attack, Version: attack, Published: &attack, URL: address})
		}
		if p.NoPlan != nil {
			b.Pins = []plan.Pin{{Package: attack, Today: attack, Fixed: attack}}
		}
		if r.Projects[i] = p.WithBeside(b); r.Projects[i].Beside == nil {
			t.Fatal(r.Projects[i].Open)
		}
	}
	return r, long
}

func TestPageHostileText(t *testing.T) {
	r, long := hostile(t)
	doc := drawn(t, r)
	inert(t, "the page", strings.ReplaceAll(doc, long, "z"))
	lacks(t, "the page", doc, "\u202e", "\u2066", "\u3164", "\ufe0f", "<script", "<img", "ZgotmplZ", `href="javascript`)
	has(t, "the page", doc, "&lt;script&gt;alert(1)", long)

	spaced := noLines(t)
	spaced.Identity.Target = "two\u00a0words\tapart\u2003here"
	has(t, "other spaces", drawn(t, spaced), "<h1>two words apart here</h1>")
}

// TestNoCountIsBelowZero: the count of an end can be larger than that of today, when the two were taken in two ways.
func TestNoCountIsBelowZero(t *testing.T) {
	below, look := regexp.MustCompile(`(^|\s)-\d+ `), regexp.MustCompile(`Where to look: <code>.*?</code>`) // the record's own words name the sum that failed
	for _, at := range allPages(t) {
		if found := below.FindString(plain(look.ReplaceAllString(at.doc, ""))); found != "" {
			t.Errorf("%s has the count %q", at.name, found)
		}
	}
	in := madeProject("shed", madeStep("nail", credited(5)))
	in.Affected = count(3, plan.BasisEvaluated)
	r, err := plan.Build(plan.Input{Identity: plan.Identity{Target: "shed", Build: plan.ToolBuild{AuditVersion: "0.0.0"}}, Projects: []plan.ProjectInput{in}})
	if err != nil {
		t.Fatal(err)
	}
	doc := drawn(t, r)
	has(t, "more fixed than affected", readCard(t, doc, "p1", "The plan"), "Fixes 5 vulnerable packages Rework", "Still open Not known: more is counted as cleared than is affected today.")
	lacks(t, "more fixed than affected", plain(doc), "5 of 3")
	lacks(t, "more fixed than affected", doc, "<svg class") // a bar cannot show more than there is
}

func TestPageStructure(t *testing.T) {
	for _, at := range allPages(t) {
		name, r, doc := at.name, at.record, at.doc
		levels := headForm.FindAllStringSubmatch(doc, -1)
		if len(levels) == 0 || levels[0][1] != "1" {
			t.Fatalf("%s does not begin with its title", name)
		}
		for i := 1; i < len(levels); i++ {
			if levels[i][1] == "1" || levels[i][1] > strconv.Itoa(int(levels[i-1][1][0]-'0')+1) {
				t.Errorf("%s: heading %d has level %s after %s", name, i, levels[i][1], levels[i-1][1])
			}
		}
		// What stands above the text that told reads, and the parts of a page that a reader can jump to.
		for _, once := range []string{`<html lang="en">`, `<meta charset="utf-8">`, `<meta name="viewport" content="width=device-width, initial-scale=1">`, "<header>", "<main>", "<footer>"} {
			if n := strings.Count(doc, once); n != 1 {
				t.Errorf("%s has %s %d times", name, once, n)
			}
		}
		if folds, named := strings.Count(doc, "<details"), len(foldForm.FindAllString(doc, -1)); folds != named {
			t.Errorf("%s has %d folds and %d with a name", name, folds, named)
		}
		if empty := regexp.MustCompile(`<(p|li|dt|dd|td|th|h[1-6]|summary|caption|ul|ol)\b[^>]*>\s*</`).FindString(doc); empty != "" {
			t.Errorf("%s has an element without a text: %s", name, empty)
		}
		ids := map[string]bool{}
		for _, id := range idForm.FindAllStringSubmatch(doc, -1) {
			if ids[id[1]] {
				t.Errorf("%s has the ID %q twice", name, id[1])
			}
			ids[id[1]] = true
		}
		for _, href := range hrefForm.FindAllStringSubmatch(doc, -1) {
			if target, ok := strings.CutPrefix(href[1], "#"); ok {
				if !ids[target] {
					t.Errorf("%s: the link %q has no target", name, href[1])
				}
			}
		}
		for i, p := range r.Projects {
			id := fmt.Sprintf("p%d", i+1)
			at := strings.Index(doc, `<h2 id="`+id+`"`)
			for _, section := range []string{"-path", "-open", "-details"} {
				next := strings.Index(doc, `<h3 id="`+id+section+`"`)
				if next < 0 && p.NoPlan != nil {
					continue
				}
				if next < at {
					t.Errorf("%s: section %s%s stands at %d, after %d", name, id, section, next, at)
				}
				at = next
			}
		}
		if strings.Index(doc, `<h2 id="source"`) < strings.LastIndex(doc, `<h2 id="p`) {
			t.Errorf("%s: what the page says of itself does not stand last", name)
		}
	}
}

const agentSaid = "The remediation Agent does not follow this page yet. It can group and order its pull requests in another way."

func TestPageSaysAgentIsBehind(t *testing.T) {
	for _, at := range allPages(t) {
		if n := strings.Count(plain(at.doc), agentSaid); n != 1 {
			t.Errorf("%s has the text %d times", at.name, n)
		}
		own := regexp.MustCompile(`(?s)<p [^>]*id="agent-is-behind">(.*?)</p>`).FindStringSubmatch(at.doc)
		if own == nil || plain(own[1]) != agentSaid {
			t.Errorf("%s: its element holds %q", at.name, own)
		}
	}
}

// TestPageClaimsNoWork: before the work nothing of the plan is made. The two sentences on what is prepared are the
// owner's, and each stands once in a part.
func TestPageClaimsNoWork(t *testing.T) {
	for _, at := range allPages(t) {
		text := plain(at.doc)
		has(t, at.name, text, "This is a plan: nothing has been installed or tested, and no pull request exists yet.")
		text = strings.ReplaceAll(text, agentSaid, "")
		for _, of := range []string{"One plan, in two phases. Phase 2 builds on Phase 1. All pull requests are prepared.", "Two separate plans. Both are prepared, and you merge one of them."} {
			text = strings.ReplaceAll(text, of, "")
		}
		lacks(t, at.name, text, "Agent", "the agent", "prepare", "opened by", "was built", "was merged", "were merged") // a package can have "agent" in its name
	}
}

// TestLabelDecidesNothing gives each project another ecosystem. Only the label may change: beside the name of the part,
// and in brackets where a name alone would not tell two parts from each other.
func TestLabelDecidesNothing(t *testing.T) {
	for _, name := range slices.Concat(sampleNames, handNames) {
		r := saved(t, name)
		if r.Run != nil {
			r.Run.Limits = []string{} // Audit's own texts can name an ecosystem in the same form
		}
		before := drawn(t, r)
		want := before
		for i, p := range r.Projects {
			label := fmt.Sprintf("label-%d", i)
			if !strings.Contains(before, "<small>"+p.Ecosystem+" · ") {
				t.Errorf("%s does not print the label %q", name, p.Ecosystem)
			}
			want = strings.NewReplacer("<small>"+p.Ecosystem+" · ", "<small>"+label+" · ", "("+p.Ecosystem+")", "("+label+")").Replace(want)
			r.Projects[i].Ecosystem = label
		}
		if got := drawn(t, r); !sameLabels(got, want) {
			t.Errorf("%s: another label changes more than the label", name)
		}
	}
}

// sameLabels compares two pages without the number of a label: two projects can have had one label.
func sameLabels(a, b string) bool {
	number := regexp.MustCompile(`label-\d`)
	return number.ReplaceAllString(a, "label") == number.ReplaceAllString(b, "label")
}

func TestWriteRefusesARecordThatDoesNotHold(t *testing.T) {
	for name, spoil := range map[string]func(*plan.Record){
		"another schema":                 func(r *plan.Record) { r.Schema = "zazzles.audit.remediation-plan/v2" },
		"a shape that its places do not": func(r *plan.Record) { r.Projects[0].Shape = plan.ShapeOneStack },
		"a step that no unit has":        func(r *plan.Record) { r.Projects[0].Units[1].Steps = r.Projects[0].Units[1].Steps[1:] },
		"a count that is no sum":         func(r *plan.Record) { r.Projects[0].Parts[0].Clears.Value = ptr(99) },
		"an unknown reason":              func(r *plan.Record) { r.Projects[0].Steps[0].Open[0].Reason = "somebody_knows" },
		"a severity that does not add up": func(r *plan.Record) {
			r.Projects[0].Beside.Severity[0].Critical++
		},
		"a mark that its unit does not have": func(r *plan.Record) { r.Projects[0].Units[0].Marks = []string{plan.MarkRuntime} },
		"another scope":                      func(r *plan.Record) { r.Run.Scope = "some" },
		"a project twice":                    func(r *plan.Record) { r.Projects = append(r.Projects, r.Projects[0]) },
	} {
		r := saved(t, "vuln-nextjs")
		spoil(&r)
		var b bytes.Buffer
		if err := Write(&b, r); err == nil || !strings.HasPrefix(err.Error(), "the record does not hold: ") || b.Len() > 0 {
			t.Errorf("%s: error %v, %d bytes written", name, err, b.Len())
		}
	}
}

// TestAPageThatIsNotWholeIsNotWritten draws with a template that breaks off after its first text.
func TestAPageThatIsNotWholeIsNotWritten(t *testing.T) {
	whole := page
	page = template.Must(template.New("page").Parse(`begun {{.Nowhere}}`))
	defer func() { page = whole }()
	var b bytes.Buffer
	if err := Write(&b, saved(t, "vuln-nextjs")); err == nil || b.Len() > 0 {
		t.Errorf("error %v, %d bytes written", err, b.Len())
	}
}

func TestPageIsAFunctionOfTheRecord(t *testing.T) {
	r := saved(t, "juice-shop")
	before, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	if one, two := drawn(t, r), drawn(t, r); one != two {
		t.Error("two pages of one record differ")
	}
	if after, _ := json.Marshal(r); !bytes.Equal(before, after) {
		t.Error("drawing the page changed the record")
	}
}

// ---- colors ----

var (
	ruleForm     = regexp.MustCompile(`([^{}]+)\{([^{}]*)\}`)
	variableForm = regexp.MustCompile(`(--[a-z0-9-]+):([^;}]+)`)
	commentForm  = regexp.MustCompile(`(?s)/\*.*?\*/`)
)

func luminance(t *testing.T, color string) float64 {
	t.Helper()
	hex := strings.TrimPrefix(color, "#")
	if len(hex) == 3 {
		hex = string([]byte{hex[0], hex[0], hex[1], hex[1], hex[2], hex[2]})
	}
	n, err := strconv.ParseUint(hex, 16, 32)
	if err != nil || len(hex) != 6 {
		t.Fatalf("%q is no color that this test reads", color)
	}
	part := func(shift uint) float64 {
		c := float64(n>>shift&255) / 255
		if c <= 0.04045 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*part(16) + 0.7152*part(8) + 0.0722*part(0)
}

// hue names a color by its three parts: gray when they are nearly one, and else by which is the largest and which the
// smallest. The pale grounds are nearly white, so they have a hue and are not gray.
func hue(t *testing.T, color string) string {
	t.Helper()
	var red, green, blue int
	if n, err := fmt.Sscanf(color, "#%02x%02x%02x", &red, &green, &blue); n != 3 {
		t.Fatalf("%q is no color that this test reads: %v", color, err)
	}
	most, least := max(red, green, blue), min(red, green, blue)
	switch {
	case (most-least)*6 < most && most < 200:
		return "gray"
	case blue == least:
		return "amber"
	case green == most:
		return "green"
	case green == least:
		return "violet"
	}
	return "blue"
}

func contrast(t *testing.T, a, b string) float64 {
	x, y := luminance(t, a), luminance(t, b)
	return (max(x, y) + 0.05) / (min(x, y) + 0.05)
}

func TestPageColorsAreReadable(t *testing.T) {
	if got := contrast(t, "#fff", "#000"); math.Abs(got-21) > 0.01 {
		t.Fatalf("white on black has %f", got)
	}
	variables := map[string]string{}
	for _, v := range variableForm.FindAllStringSubmatch(string(reportview.Styles())+pageStyles, -1) {
		variables[v[1]] = strings.TrimSpace(v[2])
	}
	value := func(text string) string {
		if name, ok := strings.CutPrefix(text, "var("); ok {
			text = variables[strings.TrimSuffix(name, ")")]
		}
		if text == "white" {
			return "#fff"
		}
		return text
	}
	property := func(rule, name string) string {
		found := regexp.MustCompile(`(?:^|[;\s])` + name + `:\s*([^;]+)`).FindStringSubmatch(rule)
		if found == nil {
			return ""
		}
		return value(strings.TrimSpace(found[1]))
	}
	enough := func(what, text, ground string) {
		if got := contrast(t, text, ground); got < 4.5 {
			t.Errorf("%s: %s on %s has %.2f to 1", what, text, ground, got)
		}
	}
	// One blue from dark to light and gray for unknown, amber or gray for a warning, green for Phase 1 and Option A, violet for Phase 2 and Option B.
	for i, severity := range plan.Severities[:4] {
		if i > 0 && luminance(t, variables["--s-"+severity]) <= luminance(t, variables["--s-"+plan.Severities[i-1]]) {
			t.Errorf("%s is not lighter than %s", severity, plan.Severities[i-1])
		}
	}
	for name, want := range map[string]string{"--s-critical": "blue", "--s-high": "blue", "--s-moderate": "blue", "--s-low": "blue", "--s-unknown": "gray",
		"--warn-line": "amber", "--warn-bg": "amber", "--a": "green", "--a-bg": "green", "--b": "violet", "--b-bg": "violet"} {
		if got := hue(t, variables[name]); got != want {
			t.Errorf("%s is %s, want %s", name, got, want)
		}
	}
	own := map[string]string{".warn.info": "border-left-color:#9fb4ba", ".warn": "border-left:6px solid var(--warn-line)", ".ask summary": "background:var(--warn-bg)",
		".card": "border-top:6px solid var(--a)", ".card.b": "border-top-color:var(--b)", ".card h3": "color:var(--a)", ".card.b h3": "color:var(--b)",
		".fill-a": "fill:var(--a)", ".fill-b": "fill:var(--b)", ".dot.a": "background:var(--a)", ".dot.b": "background:var(--b)", ".phase.a": "color:var(--a)", ".phase.b": "color:var(--b)",
		".step.a": "border-color:var(--a);background:var(--a-bg)", ".step.b": "border-color:var(--b);background:var(--b-bg)",
		".tag.a": "background:var(--a-bg);color:var(--a)", ".tag.b": "background:var(--b-bg);color:var(--b)", ".scroll": "overflow-x:auto"} // and what is wide scrolls by itself
	for _, severity := range plan.Severities {
		own[".tag.sev-"+severity] = "background:var(--s-" + severity + ")"
	}
	for selector, want := range own {
		if !regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(selector) + `\{([^}]*;)?` + regexp.QuoteMeta(want) + `[;}]`).MatchString(pageStyles) {
			t.Errorf("%s does not have %s", selector, want)
		}
	}
	if gray := hue(t, "#9fb4ba"); gray != "gray" {
		t.Errorf("a warning that informs is %s", gray)
	}
	if hidden := regexp.MustCompile(`display:\s*none|visibility:|opacity:|font-size:\s*0`).FindString(pageStyles); hidden != "" {
		t.Errorf("the styles hide something: %s", hidden)
	}
	light := []string{value("var(--paper)"), value("var(--bg)"), value("var(--head-bg)"), value("var(--warn-bg)"), value("var(--a-bg)"), value("var(--b-bg)"), value("var(--alarm-bg)")}
	plainText := []string{value("var(--ink)"), value("var(--muted)"), value("var(--green)"), value("var(--a)"), value("var(--b)")}
	for _, text := range plainText {
		for _, ground := range light {
			enough("plain text", text, ground)
		}
	}
	fills := map[string]string{}
	checked := 0
	for _, rule := range ruleForm.FindAllStringSubmatch(commentForm.ReplaceAllString(pageStyles, ""), -1) {
		text, ground := property(rule[2], "color"), property(rule[2], "background")
		selector := strings.TrimSpace(rule[1])
		if fill := property(rule[2], "fill"); fill != "" {
			for _, s := range strings.Split(selector, ",") {
				fills[strings.TrimSpace(s)] = fill
			}
		}
		switch {
		case text != "" && ground != "":
			enough(selector, text, ground)
			checked++
		case text != "" && !slices.Contains(plainText, text):
			t.Errorf("%s has the color %s and no background", selector, text)
		case ground != "" && !slices.Contains(light, ground):
			t.Errorf("%s has the background %s and no text color", selector, ground)
		}
	}
	for _, piece := range []string{"a", "b", "open"} {
		enough("a number in the bar, "+piece, fills[".on-"+piece], fills[".fill-"+piece])
	}
	if checked < 10 {
		t.Errorf("only %d rules set a text on a background", checked)
	}
}

// TestPagesForALook writes every page into the folder that PLANPAGE_OUT names, for a person to look at.
func TestPagesForALook(t *testing.T) {
	folder := os.Getenv("PLANPAGE_OUT")
	if folder == "" {
		t.Skip("PLANPAGE_OUT names no folder")
	}
	for _, at := range chosenPages(t) {
		if err := os.WriteFile(filepath.Join(folder, at.name+".html"), []byte(at.doc), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
