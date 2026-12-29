package planpage

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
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

var (
	tagForm   = regexp.MustCompile(`<[^>]*>`)
	spaceForm = regexp.MustCompile(`\s+`)
	styleForm = regexp.MustCompile(`(?s)<style>.*?</style>`)
	headForm  = regexp.MustCompile(`<h([1-6])[^>]*>`)
)

// plain gives what a person reads: the text without markup.
func plain(doc string) string {
	doc = tagForm.ReplaceAllString(styleForm.ReplaceAllString(doc, ""), " ")
	return strings.TrimSpace(spaceForm.ReplaceAllString(html.UnescapeString(doc), " "))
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
		"made-not-audited": emptyProject(t, plan.NoPlanProjectNotAudited)}
	for _, check := range []string{plan.CheckInput, plan.CheckRuntime, plan.CheckUnits, plan.CheckNeeds, plan.CheckBalance} {
		out["made-not-placed-"+check] = notPlaced(t, check)
	}
	for _, name := range slices.Concat(sampleNames, handNames) {
		out[name] = saved(t, name)
	}
	return out
}
