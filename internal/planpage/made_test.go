package planpage

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// The records of the samples, and those that a person wrote for the shapes that no sample has.
var (
	sampleNames = []string{"capital", "juice-shop", "python-eol-plan", "vuln-nextjs", "vuln-symfony", "vuln-yarn-berry", "vuln-yarn-classic"}
	handNames   = []string{"F1", "F2", "M1", "M2", "N"}
)

// saved reads a record. A record that a person wrote has an earlier number of the rules, so it is read
// without the question for that number.
func saved(t *testing.T, name string) plan.Record {
	t.Helper()
	file := filepath.Join("testdata", "records", name+".json")
	if slices.Contains(handNames, name) {
		file = filepath.Join("..", "remediationplan", "testdata", "records", name+".json")
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(handNames, name) {
		r, err := plan.Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	var r plan.Record
	if err := json.Unmarshal(data, &r); err != nil {
		t.Fatal(err)
	}
	return r
}

// drawn gives the page of a record.
func drawn(t *testing.T, r plan.Record) string {
	t.Helper()
	var b bytes.Buffer
	if err := Write(&b, r); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

var headForm = regexp.MustCompile(`<h([1-6])[^>]*>`)

// plain gives what a person reads: the text without markup. An element for code stands inside a word
// or a sentence, so it leaves no space.
func plain(doc string) string {
	doc = shown(doc)
	if i := strings.Index(doc, "<style>"); i >= 0 {
		doc = doc[:i] + doc[strings.Index(doc, "</style>"):]
	}
	var out strings.Builder
	for doc != "" {
		text, tag, more := strings.Cut(doc, "<")
		out.WriteString(text)
		if !more {
			break
		}
		tag, doc, _ = strings.Cut(tag, ">")
		if tag != "code" && tag != "/code" {
			out.WriteByte(' ')
		}
	}
	return strings.Join(strings.Fields(html.UnescapeString(out.String())), " ")
}

// part cuts out what stands below the heading with an ID, up to the next heading of its level or higher.
func part(t *testing.T, doc, id string) string {
	t.Helper()
	at := regexp.MustCompile(`<h([1-6]) id="` + regexp.QuoteMeta(id) + `">`).FindStringSubmatchIndex(doc)
	if at == nil {
		t.Fatalf("the page has no heading %q", id)
	}
	level, rest := doc[at[2]:at[3]], doc[at[1]:]
	rest = rest[strings.Index(rest, "</h"+level+">")+len("</h1>"):]
	for _, next := range headForm.FindAllStringSubmatchIndex(rest, -1) {
		if rest[next[2]:next[3]] <= level {
			return rest[:next[0]]
		}
	}
	return rest
}

func has(t *testing.T, where, text string, wanted ...string) {
	t.Helper()
	for _, want := range wanted {
		if !strings.Contains(text, want) {
			t.Errorf("%s lacks %q\n%s", where, want, short(text))
		}
	}
}

func lacks(t *testing.T, where, text string, unwanted ...string) {
	t.Helper()
	for _, not := range unwanted {
		if strings.Contains(text, not) {
			t.Errorf("%s has %q\n%s", where, not, short(text))
		}
	}
}

func short(text string) string {
	if len(text) > 3000 {
		return text[:3000] + " …"
	}
	return text
}

// ---- made-up plans ----

func ptr[T any](v T) *T { return &v }

func count(n int, basis string) plan.Count {
	return plan.Count{Value: &n, Of: plan.OfPackages, Basis: basis}
}

// madeStep is an ordinary step inside its line that is credited with one package.
func madeStep(id string, change ...func(*plan.Step)) plan.Step {
	s := plan.Step{ID: id, Source: "search:" + id, Kind: plan.KindChange, Name: id, Forced: plan.ForcedNo, Line: plan.LineInside,
		Edits:          []plan.Edit{{File: "ledger.toml", Value: id, Before: "2.0.0", After: "2.0.4", Target: "2.0.4"}},
		Moves:          []plan.Move{{Name: id, From: "2.0.0", To: "2.0.4", Line: plan.LineInside}},
		InstalledAfter: plan.InstalledAfter{Form: plan.InstalledPackageDigest, Digest: "d-" + id},
		Runtime:        plan.StepRuntime{State: plan.RuntimeMet}, Clears: count(1, plan.BasisCredited)}
	for _, c := range change {
		c(&s)
	}
	return s
}

func leaves(s *plan.Step) {
	s.Line = plan.LineLeaves
	s.Edits[0].After, s.Edits[0].Target = "3.0.0", "3.0.0"
	s.Moves[0].To, s.Moves[0].Line = "3.0.0", plan.LineLeaves
}

func forced(s *plan.Step) { s.Forced, s.Edits[0].Forces = plan.ForcedYes, true }

func notRead(s *plan.Step) {
	forced(s)
	s.Forced = plan.ForcedNotKnown
	s.Open = append(s.Open, plan.Open{About: "forced", Reason: plan.ReasonRangeNotRead, Look: "the ranges of " + s.ID})
}

func noLine(s *plan.Step) { s.Line, s.Moves[0].Line = plan.LineNotStated, plan.LineNotStated }

// lineOpen gives a step a line that nobody knows, in a project whose versions state lines.
func lineOpen(s *plan.Step) {
	noLine(s)
	for _, about := range []string{"line", "moves.line"} {
		s.Open = append(s.Open, plan.Open{About: about, Reason: plan.ReasonLineNotStated, Look: "both texts of " + s.ID})
	}
}

func waits(s *plan.Step) {
	s.Runtime = plan.StepRuntime{State: plan.RuntimeNeeded, Runtime: "kiln", Requires: "9"}
}

func kiln() plan.Runtime {
	return plan.Runtime{ID: "kiln", Name: "kiln", Change: plan.ChangeRaise, Line: "7", LineStatus: plan.StatusEOL, TargetLine: "9",
		PublisherStatus: plan.StatusUnknown, Source: "search:kiln",
		Open: []plan.Open{{About: "publisher", Reason: plan.ReasonPublisherNotRead, Look: "the images of the project"}}}
}

func planInput(steps ...plan.Step) plan.PlanInput {
	sum := 0
	for _, s := range steps {
		if s.Clears.Value != nil {
			sum += *s.Clears.Value
		}
	}
	return plan.PlanInput{Steps: steps, Cleared: count(sum, plan.BasisCredited)}
}

// madeProject has one plan and two packages more than it clears.
func madeProject(dir string, steps ...plan.Step) plan.ProjectInput {
	p := planInput(steps...)
	return plan.ProjectInput{Dir: dir, Ecosystem: "made-up", Source: plan.SourcePlanner, VersionsStateLines: true,
		Affected: count(*p.Cleared.Value+2, plan.BasisEvaluated), Plan: p}
}

func without(dir, about, reason string) plan.ProjectInput {
	return plan.ProjectInput{Dir: dir, Ecosystem: "made-up", Source: plan.SourceNone, Affected: count(3, plan.BasisEvaluated),
		NoPlan: &plan.Open{About: about, Reason: reason, Look: "the saved reasons of " + dir}}
}

// made builds a record and puts beside each project values that fit its counts.
func made(t *testing.T, projects ...plan.ProjectInput) plan.Record {
	t.Helper()
	r, err := plan.Build(plan.Input{Identity: plan.Identity{Target: "clay-shop", Build: plan.ToolBuild{AuditVersion: "0.0.0"}}, Projects: projects})
	if err != nil {
		t.Fatal(err)
	}
	r.Run = &plan.Run{AuditVersion: "0.0.0", Scope: "prod", Sources: []plan.AdvisorySource{{Name: "Slate List", Statuses: []string{"fetched"}}}, Limits: []string{}}
	for i, p := range r.Projects {
		r.Projects[i] = p.WithBeside(fitting(p))
		if r.Projects[i].Beside == nil {
			t.Fatalf("the made-up values do not fit: %+v", r.Projects[i].Open)
		}
	}
	return r
}

func fitting(p plan.Project) plan.Beside {
	b := plan.Beside{Severity: []plan.SeverityRow{}, StaysOpen: []plan.StaysOpen{}, Support: []plan.Support{}, Targets: []plan.TargetRelease{},
		Exploited: plan.Exploited{List: plan.ListRead, Entries: []plan.ExploitedEntry{}}, Fit: []plan.Note{}, Pins: []plan.Pin{},
		ReleaseAge: plan.ReleaseAge{State: plan.AgeNotApplied, PassedOver: []plan.PackageRelease{}},
		Checks:     plan.Checks{Done: []string{"The kiln was looked at."}, NotDone: []string{"The glaze was not looked at."}}}
	if p.Affected.Value == nil || *p.Affected.Value == 0 {
		return b
	}
	b.Severity = append(b.Severity, plan.SeverityRow{At: plan.AtToday, High: *p.Affected.Value})
	for _, end := range p.Ends {
		open := *p.Affected.Value - *end.Cleared.Value
		b.Severity = append(b.Severity, plan.SeverityRow{At: end.Place, High: open})
		if open > 0 {
			b.StaysOpen = append(b.StaysOpen, plan.StaysOpen{Source: "left:" + end.Place, Count: open, Severity: plan.SeverityHigh,
				Packages:   []plan.PackageCount{{Name: "old-shard-" + end.Place, Version: "0.4", Count: open}},
				Advisories: []plan.Advisory{{ID: "SLATE-9"}}, Reason: plan.Note{Code: "none", Text: "No release clears it."},
				Way: plan.Way{Action: plan.WayReplace, Text: "Replace it."}, OpenAt: []string{end.Place}})
		}
	}
	return b
}

// changed puts other values beside the first project.
func changed(t *testing.T, r plan.Record, change func(*plan.Beside)) plan.Record {
	t.Helper()
	r.Projects = slices.Clone(r.Projects)
	b := *r.Projects[0].Beside
	change(&b)
	r.Projects[0] = r.Projects[0].WithBeside(b)
	if r.Projects[0].Beside == nil {
		t.Fatalf("the changed values do not fit: %+v", r.Projects[0].Open)
	}
	return r
}

// withoutSums puts numbers beside each plan that do not add up.
func withoutSums(r plan.Record) plan.Record {
	r.Projects = slices.Clone(r.Projects)
	for i, p := range r.Projects {
		p.Beside = nil
		b := plan.Beside{Severity: []plan.SeverityRow{{At: plan.AtToday, High: 999}}}
		r.Projects[i] = p.WithBeside(b)
	}
	return r
}

// The made-up plans, one for each state that no sample shows.
func noLines(t *testing.T) plan.Record {
	in := madeProject("bakery", madeStep("flour", noLine), madeStep("yeast", noLine))
	in.VersionsStateLines = false
	return made(t, in)
}

func forcedLeaves(t *testing.T) plan.Record {
	return made(t, madeProject("harbor", madeStep("rope"), madeStep("anchor", forced, leaves)))
}

func forcedOnlyInA(t *testing.T) plan.Record {
	in := madeProject("mill", madeStep("wheel"), madeStep("stone", leaves), madeStep("belt", leaves))
	in.OptionA = ptr(planInput(madeStep("wheel"), madeStep("shaft", forced)))
	return made(t, in)
}

func largePlan(t *testing.T) plan.Record {
	var steps []plan.Step
	for i := range 400 {
		change := func(*plan.Step) {}
		if i%2 == 1 {
			change = forced
		}
		steps = append(steps, madeStep(fmt.Sprintf("tile-%03d", i), change))
	}
	return made(t, madeProject("floor", steps...))
}

func notPlaced(t *testing.T, check string) plan.Record {
	return made(t, without("attic", check, plan.NoPlanNotPlaced), madeProject("cellar", madeStep("shelf"), madeStep("lamp", leaves)))
}

func emptyProject(t *testing.T, reason string) plan.Record {
	in := without("empty", plan.AboutPlan, reason)
	in.Affected = count(0, plan.BasisEvaluated)
	return made(t, in)
}

// forcedOfB has a forced version of Option B on the common trunk, because the major upgrade waits for a
// runtime and the forced version does not.
func forcedOfB(t *testing.T) plan.Record {
	in := madeProject("yard", madeStep("rope"), madeStep("nail", forced), madeStep("mast", leaves, waits), madeStep("hook", forced, leaves))
	in.Runtimes = []plan.Runtime{kiln()}
	return made(t, in)
}

// twoOnOne has a common step that waits for a runtime and a major upgrade that does not, so two pull
// requests stand on one.
func twoOnOne(t *testing.T) plan.Record {
	in := madeProject("yard", madeStep("rope"), madeStep("wire", waits), madeStep("mast", leaves))
	in.Runtimes = []plan.Runtime{kiln()}
	return made(t, in)
}

func oneNotAudited(t *testing.T) plan.Record {
	web := without("web", plan.AboutPlan, plan.NoPlanProjectNotAudited)
	web.Affected = count(0, plan.BasisEvaluated)
	return made(t, madeProject("api", madeStep("rope")), web)
}

func forkWithValues(t *testing.T) plan.Record {
	t.Helper()
	r := saved(t, "F1")
	r.Algorithm = plan.Algorithm
	for i, p := range r.Projects {
		b := fitting(p)
		b.Severity = []plan.SeverityRow{{At: plan.AtToday, Critical: 4, High: 9, Moderate: 5, Low: 1, Unknown: 1},
			{At: plan.PlaceOptionA, Critical: 3, High: 5, Moderate: 2, Unknown: 1}, {At: plan.PlaceOptionB, Critical: 1, High: 3, Moderate: 1, Low: 1}}
		r.Projects[i] = p.WithBeside(b)
		if r.Projects[i].Beside == nil {
			t.Fatal(r.Projects[i].Open)
		}
	}
	return r
}

// everyPage has a record for each sample, each hand record and each state that neither has.
func everyPage(t *testing.T) map[string]plan.Record {
	out := map[string]plan.Record{"made-no-lines": noLines(t), "made-forced-leaves": forcedLeaves(t), "made-forced-only-in-A": forcedOnlyInA(t),
		"made-400-steps": largePlan(t), "made-fork-with-values": forkWithValues(t), "made-nothing-affected": emptyProject(t, plan.NoPlanNothingAffected),
		"made-not-audited":              emptyProject(t, plan.NoPlanProjectNotAudited),
		"made-forced-of-B-on-the-trunk": forcedOfB(t), "made-two-on-one": twoOnOne(t), "made-one-not-audited": oneNotAudited(t),
		"made-rich-stack": richStack(t), "made-rich-fork": richFork(t), "made-one-affected": oneAffected(t),
		"made-pins-and-nothing-counted": pinsAlone(t, count(0, plan.BasisEvaluated)),
		"made-pins-and-no-count":        pinsAlone(t, dice{}.open("affected")),
		"made-declared-and-forced":      declaredAndForced(t), "made-two-separate-plans": twoPlans(t), "made-forced-below": forcedBelow(t), "made-thin-pieces": thinPieces(t)}
	for _, check := range []string{plan.CheckInput, plan.CheckRuntime, plan.CheckUnits, plan.CheckNeeds, plan.CheckBalance} {
		out["made-not-placed-"+check] = notPlaced(t, check)
	}
	for _, status := range []string{plan.StatusSupported, plan.StatusEnding, plan.StatusEOL} {
		out["made-runtime-of-today-"+status] = runtimeOfToday(t, status)
	}
	for name, r := range map[string]plan.Record{"stack": richStack(t), "fork": richFork(t), "fork-with-values": forkWithValues(t)} {
		out["made-sums-did-not-hold-"+name] = withoutSums(r)
	}
	for _, name := range slices.Concat(sampleNames, handNames) {
		out[name] = saved(t, name)
	}
	return out
}

// drawnPage is a record with its drawn page.
type drawnPage struct {
	name, doc string
	record    plan.Record
}

var chosen, all []drawnPage

// chosenPages has the pages of everyPage. They are drawn once for all tests, which only read them.
func chosenPages(t *testing.T) []drawnPage {
	t.Helper()
	if chosen == nil {
		records := everyPage(t)
		for _, name := range slices.Sorted(maps.Keys(records)) {
			chosen = append(chosen, drawnPage{name, drawn(t, records[name]), records[name]})
		}
	}
	return chosen
}

// allPages adds those of the records that are made at random.
func allPages(t *testing.T) []drawnPage {
	t.Helper()
	if all == nil {
		out := slices.Clone(chosenPages(t))
		for i := range randomPages {
			r := randomRecord(t, uint64(i))
			out = append(out, drawnPage{fmt.Sprintf("random-%03d", i), drawn(t, r), r})
		}
		all = out
	}
	return all
}

func forge() plan.Runtime {
	r := kiln()
	r.ID, r.Name, r.Source, r.Line, r.LineStatus = "forge", "forge", "search:forge", "", plan.StatusUnknown
	r.Open = append([]plan.Open{{About: "line", Reason: plan.ReasonRuntimeNotStated, Look: "the files of the project"}}, r.Open...)
	return r
}

func needing(ids ...string) func(*plan.Step) {
	return func(s *plan.Step) { s.Needs = ids }
}

func credited(n int) func(*plan.Step) {
	return func(s *plan.Step) { s.Clears = count(n, plan.BasisCredited) }
}

func notCredited(s *plan.Step) {
	s.Clears = plan.Count{Of: plan.OfPackages, Basis: plan.BasisNotKnown, Open: &plan.Open{About: "clears", Reason: plan.ReasonCountNotWorkedOut, Look: "the credit of " + s.ID}}
}

func taking(from string) func(*plan.Step) {
	return func(s *plan.Step) {
		s.Kind, s.Line, s.Moves = plan.KindRemove, plan.LineNoValue, nil
		s.Edits = []plan.Edit{{File: from, Value: s.Name, Removes: true, Before: "2.0.0"}}
		s.Open = append(s.Open, plan.Open{About: "moves", Reason: plan.ReasonPackageManagerDecides, Look: "the lockfile"})
	}
}

// richStack is one stack with two places to stop. No two of its parts have the same number, some parts
// have two rows, and each value beside the plan is there.
func richStack(t *testing.T) plan.Record {
	twoFiles := func(s *plan.Step) {
		s.Edits = append(s.Edits, plan.Edit{File: "second.toml", Value: s.Name, Absent: true, After: "2.0.4", Target: "2.0.4"},
			plan.Edit{File: "second.toml", Value: s.Name + "-core", Before: "1", After: "^2", Target: "2.1"})
		s.Commands = []string{"mason set " + s.Name + " 2.0.4", "mason lock"}
		s.Moves = append(s.Moves, plan.Move{Name: "grout", From: "1.0", To: "3.0", Line: plan.LineLeaves})
	}
	in := madeProject("yard", madeStep("weed", taking("ledger.toml"), credited(2)), madeStep("rubble", taking("third.toml"), credited(1)),
		madeStep("brick", twoFiles, credited(4)), madeStep("mortar", needing("brick"), credited(3)), madeStep("slab", notCredited),
		madeStep("nail", forced, credited(5)), madeStep("screw", notRead, credited(6)), madeStep("bolt", forced, leaves, credited(7)),
		madeStep("vault", leaves, waits, needing("brick"), credited(8)), madeStep("arch", leaves, credited(9)), madeStep("beam", needing("arch"), credited(10)),
		madeStep("rivet", forced, needing("vault"), credited(11)), madeStep("clamp", forced, needing("arch"), credited(12)),
		madeStep("latch", forced, leaves, waits, credited(13)))
	in.Runtimes = []plan.Runtime{kiln(), forge()}
	r := made(t, in)
	if r.Projects[0].NoPlan != nil {
		t.Fatalf("the made-up stack has no plan: %+v", *r.Projects[0].NoPlan)
	}
	r.Identity.Revision, r.Identity.Evaluator = ptr("c0ffee"), ptr(7)
	r.Identity.Build = plan.ToolBuild{AuditVersion: "0.0.1", VCSRevision: "beef", VCSModified: ptr(true)}
	r.Run.AssessedAt, r.Run.Limits = ptr("2026-02-03T04:05:06Z"), []string{"One folder was skipped.", "One list was cut."}
	r.Run.Sources = append(r.Run.Sources, plan.AdvisorySource{Name: "Chalk List", Statuses: []string{"cached", "not_applicable"}}, plan.AdvisorySource{Name: "Dust List", Statuses: []string{}})
	return changed(t, r, func(b *plan.Beside) {
		richValues(r.Projects[0], b)
		b.Support = []plan.Support{
			{Runtime: ptr("kiln"), Name: "kiln", Today: &plan.SupportLine{Line: "7", Status: plan.StatusEOL, End: ptr("2024-01")}, Suggested: &plan.SupportLine{Line: "9", Status: plan.StatusSupported, End: ptr("2031-05-06")},
				Fallback: &plan.SupportLine{Line: "8", Status: plan.StatusSupported, End: ptr("2029-05")}, DeclaredIn: []string{"a", "b", "c", "d", "e"}, ScheduleRead: ptr("2026-01-01")},
			{Name: "loom", Suggested: &plan.SupportLine{Line: "3", Status: plan.StatusUnknown}, Fallback: &plan.SupportLine{Line: "3", Status: plan.StatusSupported}, DeclaredIn: []string{"loom.cfg"}, ScheduleURL: ptr("https://loom.example/schedule")}}
	})
}

// pinsAlone has a fixed release for a pinned package, and a count that does not fit it.
func pinsAlone(t *testing.T, affected plan.Count) plan.Record {
	in := without("quarry", plan.AboutPlan, plan.NoPlanPinsWithoutOrder)
	in.Affected = affected
	return changed(t, made(t, in), func(b *plan.Beside) { b.Pins = []plan.Pin{{Package: "chisel", Today: "0.3", Fixed: "0.4"}} })
}

func oneAffected(t *testing.T) plan.Record {
	in := madeProject("stile", madeStep("post"))
	in.Affected = count(1, plan.BasisEvaluated)
	return made(t, in)
}

// runtimeOfToday has a plan that changes no runtime, and one that is in use with a state of its support.
func runtimeOfToday(t *testing.T, status string) plan.Record {
	return changed(t, made(t, madeProject("pottery", madeStep("glaze"))), func(b *plan.Beside) {
		b.Support = []plan.Support{{Name: "kiln", Today: &plan.SupportLine{Line: "7", Status: status, End: ptr("2027-04")}, DeclaredIn: []string{"kiln.cfg"}}}
	})
}

// writing gives a step the package that it writes, with its texts of today and of tomorrow.
func writing(name, before, after string) func(*plan.Step) {
	return func(s *plan.Step) {
		s.Name = name
		s.Edits[0].Value, s.Edits[0].Before, s.Edits[0].After, s.Edits[0].Target = name, before, after, after
		if before == "" {
			s.Open = append(s.Open, plan.Open{About: "edits.before", Reason: plan.ReasonValueNotRead, Look: "ledger.toml"})
		}
	}
}

// declaredAndForced has two options that both declare mast and force it in one file, each with releases of its own.
// Each text of today is known of one option only. Option A writes one release in two entries, and takes a third out.
func declaredAndForced(t *testing.T) plan.Record {
	in := madeProject("wharf", madeStep("mast", leaves, writing("mast", "", "3.0.0")), madeStep("mast-forced", forced, leaves, writing("mast", "1.9.0", "3.0.1")),
		madeStep("boom", forced, lineOpen), madeStep("gaff", forced, lineOpen))
	in.OptionA = ptr(planInput(madeStep("mast", writing("mast", "2.0.0", "2.0.4")), madeStep("mast-again", writing("mast", "2.0.0", "2.0.4")), madeStep("mast-forced", forced, writing("mast", "", "2.0.5")),
		madeStep("mast-too", func(s *plan.Step) { s.Name = "mast" }, taking("ledger.toml"))))
	return made(t, in)
}

// thinPieces has two bars with a piece at the edge of what the drawing can show: one is as wide as its number needs
// and no wider, and one would have no width.
func thinPieces(t *testing.T) plan.Record {
	project := func(dir string, affected int) plan.ProjectInput {
		in := madeProject(dir, madeStep("post"))
		in.Affected = count(affected, plan.BasisEvaluated)
		return in
	}
	r := made(t, project("mole", 39), project("weir", 900)) // of 590, one of 39 has 15 and one of 900 none
	for i, p := range r.Projects {
		b := *p.Beside
		b.Severity = slices.Clone(b.Severity)
		for j := range b.Severity {
			b.Severity[j].Critical, b.Severity[j].High = 1, b.Severity[j].High-1
		}
		if r.Projects[i] = p.WithBeside(b); r.Projects[i].Beside == nil {
			t.Fatal(r.Projects[i].Open)
		}
	}
	return r
}

// forcedBelow has only a forced version below the major upgrade, and nobody worked out what the end clears.
func forcedBelow(t *testing.T) plan.Record {
	in := madeProject("reef", madeStep("kelp", forced), madeStep("coral", leaves))
	in.Plan.Cleared = dice{}.open("cleared")
	r, err := plan.Build(plan.Input{Identity: plan.Identity{Target: "clay-shop", Build: plan.ToolBuild{AuditVersion: "0.0.0"}}, Projects: []plan.ProjectInput{in}})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// twoPlans has a fork of which no two parts share a word: each step, package, file and address says whose it is. Each
// option has two steps that wait for the raise, one that does not, and forced versions beside each.
func twoPlans(t *testing.T) plan.Record {
	of := func(part string, change ...func(*plan.Step)) []plan.Step {
		var out []plan.Step
		for _, step := range []plan.Step{madeStep(part+"-wait", waits), madeStep(part+"-wait-too", waits), madeStep(part + "-free"),
			madeStep(part+"-force", forced), madeStep(part+"-force-on", forced, needing(part+"-wait")), madeStep(part+"-unread", notRead)} {
			step.Edits[0].File = part + "-file.toml"
			step.Moves = append(step.Moves, plan.Move{Name: part + "-moved", From: "1", To: "2", Line: plan.LineLeaves})
			for _, c := range change {
				c(&step)
			}
			out = append(out, step)
		}
		return out
	}
	in := madeProject("delta", append(of("trunk"), of("east", leaves)...)...)
	in.OptionA = ptr(planInput(append(of("trunk"), of("west")...)...))
	in.Affected, in.Runtimes = count(20, plan.BasisEvaluated), []plan.Runtime{kiln()}
	r := made(t, in)
	return changed(t, r, func(b *plan.Beside) {
		richValues(r.Projects[0], b)
		b.JudgedOn = &plan.JudgedOn{Name: "kiln", Line: ptr("7"), IsToday: plan.IsTodayYes}
		for i, part := range []string{"west", "east"} {
			installed := plan.PackageCount{Name: part + "-wait", Version: "2.0.0", Count: 1}
			b.StaysOpen[i].Packages = []plan.PackageCount{installed, installed} // two copies, in two places
		}
	})
}

// richValues gives each step a time of its own, and limits, young releases and facts beside the plan.
func richValues(p plan.Project, b *plan.Beside) {
	for i, s := range p.Steps {
		if s.Kind != plan.KindRemove {
			b.Targets = append(b.Targets, plan.TargetRelease{Place: s.Place, Step: s.ID, Package: s.Name, Version: s.Edits[0].Target, Published: ptr(fmt.Sprintf("2026-01-%02dT10:20:30Z", i+1))})
		}
	}
	b.Limits = &plan.PlannerLimits{State: plan.LimitsPartial, Reasons: []plan.Note{{Code: "one", Text: "one was late"}, {Code: "two", Text: "two was cut"}}}
	b.ReleaseAge = plan.ReleaseAge{State: plan.AgeApplied, Minutes: ptr(90), Source: ptr("yard.toml"), PassedOver: []plan.PackageRelease{{Package: "slab", Version: "9"}}}
	b.Fit = []plan.Note{{Code: "peer", Text: "grout wants sand 1"}}
	for i := range b.StaysOpen {
		b.StaysOpen[i].Severity = []string{plan.SeverityLow, plan.SeverityCritical}[i%2]
	}
}

// richFork has two options that differ in every number, beside a project with one stack. One package
// stays open whichever option is merged.
func richFork(t *testing.T) plan.Record {
	in := madeProject("barge", madeStep("rope", credited(2)), madeStep("mast", leaves, waits, credited(5)), madeStep("sail", leaves, credited(3)),
		madeStep("hook", forced, needing("sail"), credited(1)), madeStep("ring", forced, credited(1)), madeStep("tiller", forced, credited(1)))
	in.OptionA = ptr(planInput(madeStep("rope", credited(2)), madeStep("mast", credited(1)), madeStep("tar", forced, credited(2))))
	in.Affected, in.Runtimes = count(20, plan.BasisEvaluated), []plan.Runtime{kiln(), forge()}
	r := made(t, in, madeProject("pier", madeStep("plank")))
	if shape := r.Projects[0].Shape; shape != plan.ShapeFork {
		t.Fatalf("the made-up fork is %s", shape)
	}
	return changed(t, r, func(b *plan.Beside) {
		richValues(r.Projects[0], b)
		both := b.StaysOpen[0]
		both.Source, both.Count, both.Severity, both.OpenAt = "left:both", 3, plan.SeverityModerate, []string{plan.PlaceOptionA, plan.PlaceOptionB}
		both.Packages, both.Reason.Text, both.Way.Text = []plan.PackageCount{{Name: "gull", Version: "1", Count: 1}, {Name: "gull", Version: "2", Count: 2}}, "Nobody looked.", "Wait."
		for i := range b.StaysOpen {
			b.StaysOpen[i].Count, b.StaysOpen[i].Packages[0].Count = b.StaysOpen[i].Count-3, b.StaysOpen[i].Packages[0].Count-3
		}
		b.StaysOpen = append(b.StaysOpen, both)
		b.Severity = []plan.SeverityRow{{At: plan.AtToday, Critical: 2, High: 6, Moderate: 7, Low: 4, Unknown: 1},
			{At: plan.PlaceOptionA, Critical: 1, High: 5, Moderate: 5, Low: 4}, {At: plan.PlaceOptionB, High: 1, Moderate: 3, Low: 2, Unknown: 1}}
	})
}
