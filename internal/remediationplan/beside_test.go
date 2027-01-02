package remediationplan

import (
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// openCopy is a made-up affected copy, with the ends at which it is still open. The expected numbers
// of a test are counted from such copies, and not from the record.
type openCopy struct {
	name, severity string
	openAt         []string
}

// besideOf counts the copies by hand: a row for today and for each end, and an entry for each copy that
// stays open somewhere.
func besideOf(p Project, copies ...openCopy) Beside {
	b := Beside{Severity: []SeverityRow{}, StaysOpen: []StaysOpen{}, Exploited: Exploited{List: ListRead, Entries: []ExploitedEntry{}},
		Support: []Support{}, ReleaseAge: ReleaseAge{State: AgeNotKnown, PassedOver: []PackageRelease{}}, Targets: []TargetRelease{},
		Fit: []Note{}, Pins: []Pin{}, Checks: Checks{Done: []string{}, NotDone: []string{}}}
	places := []string{AtToday}
	for _, e := range p.Ends {
		places = append(places, e.Place)
	}
	for _, place := range places {
		n := map[string]int{}
		for _, c := range copies {
			if place == AtToday || slices.Contains(c.openAt, place) {
				n[c.severity]++
			}
		}
		b.Severity = append(b.Severity, SeverityRow{At: place, Critical: n["critical"], High: n["high"], Moderate: n["moderate"], Low: n["low"], Unknown: n["unknown"]})
	}
	for _, c := range copies {
		if len(c.openAt) > 0 {
			b.StaysOpen = append(b.StaysOpen, StaysOpen{Source: "copy of " + c.name, Packages: []PackageCount{{Name: c.name, Version: "1", Count: 1}},
				Count: 1, Severity: c.severity, Advisories: []Advisory{}, Reason: Note{Code: "left", Text: "Left."}, Way: Way{Action: WayNone}, OpenAt: c.openAt})
		}
	}
	return b
}

// forkOfFive has five affected copies. Option A clears three of them and Option B four.
func forkOfFive(t *testing.T) (Project, Beside) {
	t.Helper()
	in := withEngine(withOptionA(project(step("base", writes(edit("a.txt", "base", "3", "3")), leaves)), step("base", writes(edit("a.txt", "base", "2", "2")))))
	in.Dir, in.Affected, in.Plan.Cleared, in.OptionA.Cleared = "fork", judged(5), judged(4), judged(3)
	p := planned(t, in)
	if p.Shape != ShapeFork || len(p.Ends) != 2 {
		t.Fatalf("shape %s, ends %+v", p.Shape, p.Ends)
	}
	return p, besideOf(p, openCopy{"red", "critical", nil}, openCopy{"blue", "high", []string{PlaceOptionA}}, openCopy{"green", "high", nil},
		openCopy{"gray", "unknown", []string{PlaceOptionA, PlaceOptionB}}, openCopy{"pale", "low", nil})
}

// kept is the project without what stands beside it and without the counts of what it clears: the plan that no
// value of Beside may change.
func kept(t *testing.T, p Project) string {
	t.Helper()
	p.Beside = nil
	p.Ends, p.Parts, p.Steps = slices.Clone(p.Ends), slices.Clone(p.Parts), slices.Clone(p.Steps)
	for _, c := range countsOf(&p) {
		*c = Count{}
	}
	p.Open = slices.DeleteFunc(slices.Clone(p.Open), func(o Open) bool { return o.Reason == ReasonBesideNotBalanced })
	return inJSON(t, p)
}

// countsOf are the counts of what a plan clears: at its ends, in its parts and of its steps.
func countsOf(p *Project) []*Count {
	var out []*Count
	for i := range p.Ends {
		out = append(out, &p.Ends[i].Cleared)
	}
	for i := range p.Parts {
		out = append(out, &p.Parts[i].Clears, &p.Parts[i].ForcedClears)
	}
	for i := range p.Steps {
		out = append(out, &p.Steps[i].Clears)
	}
	return out
}

// valuesOf are the numbers of those counts, -1 for one that is not known.
func valuesOf(p Project) []int {
	var out []int
	for _, c := range countsOf(&p) {
		if c.Value == nil {
			out = append(out, -1)
		} else {
			out = append(out, *c.Value)
		}
	}
	return out
}

// clone copies a value, so that a case changes only its own.
func clone(t *testing.T, b Beside) Beside {
	t.Helper()
	var out Beside
	if err := json.Unmarshal([]byte(inJSON(t, b)), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestBesideAddsUp(t *testing.T) {
	p, sound := forkOfFive(t)
	stack := project(step("x"))
	stack.Dir, stack.Affected = "stack", judged(2)
	other := planned(t, stack)
	left := besideOf(other, openCopy{"one", "moderate", []string{PlaceCommon}}, openCopy{"two", "low", nil})

	if got := p.WithBeside(sound); got.Beside == nil || !reflect.DeepEqual(*got.Beside, sound) || len(got.Open) != len(p.Open) {
		t.Fatalf("the sums hold, and the project has %+v, open %+v", got.Beside, got.Open)
	}

	text := func(s string) *string { return &s }
	cases := map[string]struct {
		change func(*Beside)
		look   string
	}{
		"the entry of one end":   {func(b *Beside) { b.StaysOpen[0].Count++ }, "stays_open: the entries at option_a add up to 3, and the plan leaves 2 open"},
		"the entry of both ends": {func(b *Beside) { b.StaysOpen[1].Count++ }, "stays_open: the entries at option_a add up to 3, and the plan leaves 2 open"},
		"an entry is missing":    {func(b *Beside) { b.StaysOpen = b.StaysOpen[:1] }, "stays_open: the entries at option_a add up to 1, and the plan leaves 2 open"},
		"an entry of the last end only": {func(b *Beside) { b.StaysOpen[1].OpenAt = []string{PlaceOptionA} },
			"stays_open: the entries at option_b add up to 0, and the plan leaves 1 open"},
		"an entry that is open nowhere": {func(b *Beside) { b.StaysOpen[0].OpenAt = []string{} }, "is open at 0 ends"},
		"an entry at no end":            {func(b *Beside) { b.StaysOpen[0].OpenAt = []string{PlaceCommon} }, `open at "common"`},
		"an entry at one end twice":     {func(b *Beside) { b.StaysOpen[0].OpenAt = []string{PlaceOptionA, PlaceOptionA} }, "stands twice"},
		"an entry without a count":      {func(b *Beside) { b.StaysOpen[0].Count = 0 }, "stays_open: the count of copy of blue is 0, below 1"},
		"a number below 0":              {func(b *Beside) { b.Severity[1].Critical--; b.Severity[1].High++ }, "severity: critical at option_a is -1, below 0"},
		"packages left out below 0":     {func(b *Beside) { b.StaysOpen[0].PackagesMore = -1 }, "stays_open: the packages_more of copy of blue is -1, below 0"},
		"advisories left out below 0":   {func(b *Beside) { b.StaysOpen[1].AdvisoriesMore = -1 }, "stays_open: the advisories_more of copy of gray is -1, below 0"},
		"a package counted below 0":     {func(b *Beside) { b.StaysOpen[0].Packages[0].Count = -1 }, "stays_open: the count of blue 1 of copy of blue is -1, below 0"},
		"a row is missing":              {func(b *Beside) { b.Severity = b.Severity[:2] }, `severity: it has rows at ["today" "option_a"]`},
		"the rows in another order":     {func(b *Beside) { b.Severity[1], b.Severity[2] = b.Severity[2], b.Severity[1] }, "severity: it has rows at"},
		"a release of no step":          {func(b *Beside) { b.Targets = []TargetRelease{{Place: PlaceOptionA, Step: "nobody"}} }, "targets: the plan has no step nobody at option_a"},
		"a release of another place":    {func(b *Beside) { b.Targets = []TargetRelease{{Place: PlaceCommon, Step: "base"}} }, "targets: the plan has no step base at common"},
		"a runtime that nobody plans":   {func(b *Beside) { b.Support = []Support{{Runtime: text("other"), DeclaredIn: []string{}}} }, "support: the project has no runtime other"},
		"pins beside an order":          {func(b *Beside) { b.Pins = []Pin{{"a", "1", "2"}} }, "pins: the project has an order"},
		"a severity that is no word":    {func(b *Beside) { b.StaysOpen[0].Severity = "medium" }, `the severity of copy of blue is "medium"`},
		"a way that is no word":         {func(b *Beside) { b.StaysOpen[0].Way.Action = "major" }, `the way.action of copy of blue is "major"`},
		"a state that is no word": {func(b *Beside) {
			b.Exploited.Entries = []ExploitedEntry{{ID: "E-1", At: []StateAt{{PlaceOptionA, ExploitedOpen}, {PlaceOptionB, "gone"}}}}
		}, `the state of E-1 is "gone"`},
		"a status of the suggested line that is no word": {func(b *Beside) {
			b.Support = []Support{{Name: "engine", Suggested: &SupportLine{Line: "17", Status: "fine"}, DeclaredIn: []string{}}}
		}, `the status of engine 17 is "fine"`},
		"a status of the fallback line that is no word": {func(b *Beside) {
			b.Support = []Support{{Name: "engine", Fallback: &SupportLine{Line: "15", Status: ""}, DeclaredIn: []string{}}}
		}, `the status of engine 15 is ""`},
		"a list that was not made":        {func(b *Beside) { b.Checks.Done = nil }, "/checks/done is no list"},
		"a list deeper that was not made": {func(b *Beside) { b.StaysOpen[1].Advisories = nil }, "/stays_open/1/advisories is no list"},
		"an exploited one without a state": {func(b *Beside) {
			b.Exploited.Entries = []ExploitedEntry{{ID: "E-1", At: []StateAt{{PlaceOptionA, ExploitedOpen}}}}
		},
			`exploited: E-1 has a state at ["option_a"]`},
		"an exploited one with a state where the plan does not end": {func(b *Beside) {
			b.Exploited.Entries = []ExploitedEntry{{ID: "E-1", At: []StateAt{{PlaceOptionA, ExploitedOpen}, {PlaceCommon, ExploitedOpen}}}}
		}, `exploited: E-1 has a state at ["option_a" "common"], and the plan ends at ["option_a" "option_b"]`},
		"an exploited one with its states in another order": {func(b *Beside) {
			b.Exploited.Entries = []ExploitedEntry{{ID: "E-1", At: []StateAt{{PlaceOptionB, ExploitedOpen}, {PlaceOptionA, ExploitedOpen}}}}
		}, `exploited: E-1 has a state at ["option_b" "option_a"]`},
		"an end of support that is no day": {func(b *Beside) {
			b.Support = []Support{{Name: "engine", Today: &SupportLine{Line: "11", Status: StatusEOL, End: text("soon")}, DeclaredIn: []string{}}}
		}, `the end of engine 11 is "soon"`},
	}
	// Each number of each row, below 0 with the sum unchanged, and raised by one.
	for i, row := range sound.Severity {
		for j, severity := range Severities {
			cases[fmt.Sprintf("%s at %s below 0", severity, row.At)] = struct {
				change func(*Beside)
				look   string
			}{func(b *Beside) {
				number, next := b.Severity[i].Of(severity), b.Severity[i].Of(Severities[(j+1)%len(Severities)])
				*number, *next = -1, *next+*number+1
			}, fmt.Sprintf("severity: %s at %s is -1, below 0", severity, row.At)}
			cases[fmt.Sprintf("%s at %s", severity, row.At)] = struct {
				change func(*Beside)
				look   string
			}{func(b *Beside) { *b.Severity[i].Of(severity)++ }, fmt.Sprintf("severity: the numbers at %s add up to %d", row.At, row.Total()+1)}
		}
	}
	// Here the numbers still add up, so the counts of the plan stay.
	addsUp := []string{"a release of no step", "a release of another place", "a runtime that nobody plans", "pins beside an order",
		"a severity that is no word", "a way that is no word", "a state that is no word", "a status of the suggested line that is no word",
		"a status of the fallback line that is no word", "a list that was not made", "a list deeper that was not made",
		"an exploited one without a state", "an exploited one with a state where the plan does not end",
		"an exploited one with its states in another order", "an end of support that is no day"}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			changed := clone(t, sound)
			tc.change(&changed)
			r := Record{Projects: []Project{p.WithBeside(changed), other.WithBeside(left)}}
			got := r.Projects[0]
			if got.Beside != nil || kept(t, got) != kept(t, p) {
				t.Errorf("the project has %+v beside it, or lost a part of its plan", got.Beside)
			}
			counts := valuesOf(got)
			if slices.Contains(addsUp, name) {
				if !slices.Equal(counts, valuesOf(p)) {
					t.Errorf("the plan clears %d, want %d", counts, valuesOf(p))
				}
			} else if slices.Max(counts[:len(got.Ends)]) >= 0 || slices.ContainsFunc(got.Steps, func(s Step) bool { return s.Clears.Value != nil }) {
				t.Errorf("the numbers do not add up, and the plan clears %d", counts)
			}
			if err := got.checkAgainst(buildProject(got.input())); err != nil {
				t.Errorf("the record is refused: %v", err)
			}
			last := got.Open[len(got.Open)-1]
			if len(got.Open) != len(p.Open)+1 || last.About != "beside" || last.Reason != ReasonBesideNotBalanced ||
				!strings.HasPrefix(last.Look, "project fork, ") || !strings.Contains(last.Look, tc.look) {
				t.Errorf("it says %+v, want %q", last, tc.look)
			}
			if r.Projects[1].Beside == nil || !reflect.DeepEqual(*r.Projects[1].Beside, left) {
				t.Error("the other project lost its own")
			}
		})
	}
	if len(p.Open) != 0 || p.Beside != nil {
		t.Errorf("the project that was asked has changed: %+v", p.Open)
	}
}

// A clean project and one whose affected count is not known have no row.
func TestBesideWithoutACount(t *testing.T) {
	clean := build(t, ProjectInput{Dir: "clean", Ecosystem: "any", Source: SourceNone, Affected: judged(0),
		NoPlan: &Open{About: AboutPlan, Reason: NoPlanNothingAffected, Look: "the findings"}}).Projects[0]
	open := clean
	open.Affected = openCount("the findings")
	for name, p := range map[string]Project{"clean": clean, "not known": open} {
		none := besideOf(p)
		none.Severity = []SeverityRow{}
		if p.WithBeside(none).Beside == nil {
			t.Errorf("%s: no row is refused", name)
		}
		if p.WithBeside(besideOf(p)).Beside != nil {
			t.Errorf("%s: a row for today is taken", name)
		}
	}
}

// Where the count of an end is not known, no numbers can stand at it, whatever they add up to.
func TestNumbersAtAnEndWithoutACount(t *testing.T) {
	p, sound := forkOfFive(t)
	p.Ends[1].Cleared = openCount("the credits")
	got := p.WithBeside(sound)
	if last := got.Open[len(got.Open)-1]; got.Beside != nil || !strings.Contains(last.Look, "severity: the numbers at option_b") {
		t.Errorf("%+v", last)
	}
	// Without the count of today there is no row, and what stays open cannot be compared either.
	p.Affected = openCount("the findings")
	sound.Severity = []SeverityRow{}
	got = p.WithBeside(sound)
	if last := got.Open[len(got.Open)-1]; got.Beside != nil || !strings.Contains(last.Look, "stays_open: the entries at option_a") {
		t.Errorf("%+v", last)
	}
}

// A saved record that Build did not make says what is broken, and in which project.
func TestCheckNamesWhatIsBroken(t *testing.T) {
	two := func() Record {
		p := project(step("x"))
		p.Dir = "yard"
		clean := project(step("y"))
		clean.Dir = "garden"
		return build(t, clean, p)
	}
	yard := func(r *Record) *Project {
		return &r.Projects[slices.IndexFunc(r.Projects, func(p Project) bool { return p.Dir == "yard" })]
	}
	if err := two().Check(); err != nil {
		t.Fatal(err)
	}
	for name, tc := range map[string]struct {
		change func(*Record)
		want   string
	}{
		"a need of nobody": {func(r *Record) { yard(r).Steps[0].Needs = []string{"nobody"} }, `project yard, step x of row of x (wanted.txt): it needs "nobody", which is no step of its plan`},
		"another unit":     {func(r *Record) { yard(r).Units[0].ID = "moved" }, "project yard, its places, units or counts are not those that its steps give"},
		"a sum beside it": {func(r *Record) {
			b := besideOf(*yard(r))
			b.Severity = b.Severity[:0]
			yard(r).Beside = &b
		}, "project yard, severity: it has rows at"},
	} {
		r := two()
		tc.change(&r)
		if err := r.Check(); err == nil || !strings.HasPrefix(err.Error(), tc.want) || strings.Count(err.Error(), "yard") != 1 {
			t.Errorf("%s: %v, want %q", name, err, tc.want)
		}
	}
}

// The check asks what is told about the run, too.
func TestCheckAsksAboutTheRun(t *testing.T) {
	r := build(t, project(step("x")))
	r.Run = &Run{Scope: "some", Sources: []AdvisorySource{}, Limits: []string{}}
	if err := r.Check(); err == nil || err.Error() != `run: scope is "some"` {
		t.Errorf("%v", err)
	}
}

// Without a plan nothing can stay open after it.
func TestNothingStaysOpenWithoutAPlan(t *testing.T) {
	p := build(t, ProjectInput{Dir: ".", Ecosystem: "any", Source: SourceNone, Affected: judged(1),
		NoPlan: &Open{About: AboutPlan, Reason: NoPlanNoStepFound, Look: "the plan"}}).Projects[0]
	for _, at := range [][]string{{PlaceCommon}, {}} {
		b := besideOf(p, openCopy{"one", "low", nil})
		if p.WithBeside(b).Beside == nil {
			t.Fatal("the values without an entry are refused")
		}
		b.StaysOpen = []StaysOpen{{Source: "one", Packages: []PackageCount{}, Count: 1, Severity: "low", Advisories: []Advisory{}, Way: Way{Action: WayNone}, OpenAt: at}}
		if p.WithBeside(b).Beside != nil {
			t.Errorf("an entry that is open at %q is taken", at)
		}
	}
}

// Two answers about one project do not share the list of what is open.
func TestRefusedValuesShareNoList(t *testing.T) {
	p, sound := forkOfFive(t)
	p.Open = make([]Open, 0, 4)
	one, other := clone(t, sound), clone(t, sound)
	one.Severity[0].Low++
	other.StaysOpen[0].Count = 0
	first := p.WithBeside(one)
	look := first.Open[0].Look
	if p.WithBeside(other); first.Open[0].Look != look {
		t.Errorf("the first answer now says %q", first.Open[0].Look)
	}
}

// What stands beside a plan changes no place, unit or order of it, whether it fits or not. It changes no count
// when it fits.
func TestBesideChangesNoPlan(t *testing.T) {
	for _, name := range handRecords {
		for _, p := range rebuilt(t, name).Projects {
			before, plan := inJSON(t, p), kept(t, p)
			var copies []openCopy
			for i := range *p.Affected.Value {
				c := openCopy{name: fmt.Sprint("copy ", i), severity: Severities[i%len(Severities)]}
				for _, e := range p.Ends {
					if e.Cleared.Value != nil && i >= *e.Cleared.Value {
						c.openAt = append(c.openAt, e.Place)
					}
				}
				copies = append(copies, c)
			}
			fits := besideOf(p, copies...)
			got := p.WithBeside(fits)
			if got.Beside == nil {
				t.Fatalf("%s, %s: %+v", name, p.Dir, got.Open)
			}
			broken := clone(t, fits)
			broken.Severity[0].Low++
			for _, after := range []Project{got, p.WithBeside(broken)} {
				if kept(t, after) != plan {
					t.Errorf("%s, %s: the plan has changed\nbefore %s\nafter  %s", name, p.Dir, plan, kept(t, after))
				}
			}
			if !slices.Equal(valuesOf(got), valuesOf(p)) {
				t.Errorf("%s, %s: the counts have changed from %d to %d", name, p.Dir, valuesOf(p), valuesOf(got))
			}
			if inJSON(t, p) != before {
				t.Errorf("%s, %s: the caller's project has changed", name, p.Dir)
			}
		}
	}
}

// An exploited package that no step names, because it stays open, and one of a project without an
// order, are kept.
func TestExploitedNeedsNoStep(t *testing.T) {
	p, b := forkOfFive(t)
	b.Exploited.Entries = []ExploitedEntry{{ID: "E-1", Package: "in-no-step", Version: "1",
		At: []StateAt{{PlaceOptionA, ExploitedOpen}, {PlaceOptionB, ExploitedNotKnown}}}}
	if got := p.WithBeside(b); got.Beside == nil || !reflect.DeepEqual(got.Beside.Exploited, b.Exploited) {
		t.Errorf("a package that stays open: %+v", got.Open)
	}
	pins := build(t, ProjectInput{Dir: ".", Ecosystem: "any", Source: SourceNone, Affected: judged(1),
		NoPlan: &Open{About: AboutPlan, Reason: NoPlanPinsWithoutOrder, Look: "the groups"}}).Projects[0]
	b = besideOf(pins, openCopy{"pinned", "critical", nil})
	b.Exploited.Entries = []ExploitedEntry{{ID: "E-2", Package: "pinned", Version: "1", At: []StateAt{}}}
	b.Pins = []Pin{{Package: "pinned", Today: "1", Fixed: "2"}}
	if got := pins.WithBeside(b); got.Beside == nil || !reflect.DeepEqual(*got.Beside, b) {
		t.Errorf("a project without an order: %+v", got.Open)
	}
}

// exampleOfBeside is the example of the specification: four affected copies, three of them cleared.
const exampleOfBeside = `{
  "severity": [
    {"at": "today", "critical": 1, "high": 2, "moderate": 1, "low": 0, "unknown": 0},
    {"at": "option_b", "critical": 0, "high": 1, "moderate": 0, "low": 0, "unknown": 0}
  ],
  "stays_open": [{
    "source": "dep:package.json:old-template",
    "packages": [{"name": "old-template", "version": "1.3.0", "count": 1}], "packages_more": 0,
    "count": 1, "severity": "high",
    "advisories": [{"id": "EXAMPLE-0001", "url": null}], "advisories_more": 0,
    "reason": {"code": "no_clearing_release", "text": "No release clears it."},
    "way": {"action": "replace", "package": "old-template", "target": null, "text": "Replace the package."},
    "open_at": ["option_b"]
  }],
  "exploited": {"list": "read", "entries": []},
  "limits": {"state": "complete", "reasons": []},
  "judged_on": {"name": "node", "line": "24", "is_today": "yes"},
  "support": [{
    "runtime": null, "name": "node",
    "today": {"line": "24", "status": "supported", "end": "2028-04-30"}, "suggested": null, "fallback": null,
    "declared_in": ["package.json"], "schedule_url": null, "schedule_read": "2026-12-12"
  }],
  "release_age": {"state": "applied", "minutes": 1440, "source": "default", "passed_over": [], "new_unchecked": false},
  "targets": [{
    "place": "option_b", "step": "dep:package.json:oak-forms", "package": "oak-forms", "version": "5.0.2",
    "published": "2026-10-08T18:26:16Z", "url": null
  }],
  "fit": [],
  "pins": [],
  "checks": {"done": ["All steps were judged together."], "not_done": ["That the project installs or runs."]}
}`

// exampleRecord stands the example beside the plan that it is about, and gives the run a value of each field.
func exampleRecord(t *testing.T) Record {
	t.Helper()
	in := project(step("dep:package.json:oak-forms", leaves))
	in.Affected, in.Plan.Cleared = judged(4), judged(3)
	r := build(t, in)
	var b Beside
	if err := json.Unmarshal([]byte(exampleOfBeside), &b); err != nil {
		t.Fatal(err)
	}
	if r.Projects[0] = r.Projects[0].WithBeside(b); r.Projects[0].Beside == nil {
		t.Fatalf("the example is refused: %+v", r.Projects[0].Open)
	}
	r.Run = &Run{AssessedAt: ptr("2026-12-12T00:00:00Z"), AuditVersion: "1.0.0", Scope: "all",
		Sources: []AdvisorySource{{Name: "a source", Statuses: []string{"fetched"}}}, Limits: []string{"a limit"}}
	return r
}

// fits checks a value against the draft schema, as far as the schema uses its keywords.
func (s draftSchema) fits(n *schemaNode, value any, at string) string {
	if n.Ref != "" {
		n = s.Defs[strings.TrimPrefix(n.Ref, "#/$defs/")]
	}
	names := map[string]string{"string": "string", "float64": "integer", "bool": "boolean", "map[string]interface {}": "object", "[]interface {}": "array"}
	name := "null"
	if value != nil {
		name = names[reflect.TypeOf(value).String()]
	}
	if types, several := n.Type.([]any); n.Type != name && !(several && slices.Contains(types, any(name))) {
		return at + " is " + name
	}
	switch v := value.(type) {
	case string:
		if n.Enum != nil && !slices.Contains(n.Enum, v) {
			return at + " is " + v
		}
	case []any:
		for i, item := range v {
			if found := s.fits(n.Items, item, fmt.Sprint(at, "/", i)); found != "" {
				return found
			}
		}
	case map[string]any:
		for _, key := range n.Required {
			if _, ok := v[key]; !ok {
				return at + "/" + key + " is missing"
			}
		}
		for _, key := range slices.Sorted(maps.Keys(v)) {
			if n.Properties[key] == nil {
				return at + "/" + key + " is unknown"
			}
			if found := s.fits(n.Properties[key], v[key], at+"/"+key); found != "" {
				return found
			}
		}
	}
	return ""
}

func TestBesideFitsTheSchema(t *testing.T) {
	schema := readDraftSchema(t)
	at := append([]string{AtToday}, planPlaces...)
	for field, words := range map[string][]string{
		"Run.scope": scopes, "SeverityRow.at": at, "StaysOpen.severity": Severities, "Way.action": ways, "Exploited.list": listStates,
		"StateAt.place": planPlaces, "StateAt.state": exploitedStates, "PlannerLimits.state": limitStates, "JudgedOn.is_today": todayStates,
		"SupportLine.status": statuses, "ReleaseAge.state": ageStates, "TargetRelease.place": planPlaces,
	} {
		def, name, _ := strings.Cut(field, ".")
		if got := schema.Defs[def].Properties[name].Enum; !slices.Equal(got, words) {
			t.Errorf("%s: the schema has %v, the types %v", field, got, words)
		}
	}
	if got := schema.Defs["StaysOpen"].Properties["open_at"].Items.Enum; !slices.Equal(got, planPlaces) {
		t.Errorf("open_at: the schema has %v", got)
	}

	r := exampleRecord(t)
	data := encoded(t, r)
	if read, err := Decode([]byte(data)); err != nil || !reflect.DeepEqual(read, r) {
		t.Fatalf("the example is not read back: %v", err)
	}
	var saved map[string]any
	if err := json.Unmarshal([]byte(data), &saved); err != nil {
		t.Fatal(err)
	}
	if broken := schema.fits(&schema.schemaNode, saved, ""); broken != "" {
		t.Fatalf("the example does not fit the schema: %s", broken)
	}

	// Every value of the two objects, at every depth: left out, null, of another type. The reader of the
	// record refuses what the schema refuses, and takes what the schema takes.
	taken, refused := 0, 0
	try := func(what string) {
		t.Helper()
		_, err := Decode([]byte(inJSON(t, saved)))
		broken := schema.fits(&schema.schemaNode, saved, "")
		if (err == nil) != (broken == "") {
			t.Errorf("%s: the reader says %v, and the schema %q", what, err, broken)
		}
		if err == nil {
			taken++
		} else {
			refused++
		}
	}
	var walk func(at string, value any)
	walk = func(at string, value any) {
		switch v := value.(type) {
		case map[string]any:
			for _, key := range slices.Sorted(maps.Keys(v)) {
				was, place := v[key], at+"/"+key
				delete(v, key)
				try(place + " left out")
				v[key] = nil
				try(place + " null")
				v[key] = map[string]any{"surprise": 1}
				try(place + " of another type")
				if _, text := was.(string); text {
					v[key] = 7
					try(place + " as a number")
				}
				v[key] = was
				walk(place, was)
			}
			v["surprise"] = 1
			try(at + " with an unknown field")
			delete(v, "surprise")
		case []any:
			for i, item := range v {
				v[i] = nil
				try(fmt.Sprint(at, "/", i, " null"))
				v[i] = item
				walk(fmt.Sprint(at, "/", i), item)
			}
		}
	}
	beside := saved["projects"].([]any)[0].(map[string]any)["beside"].(map[string]any)
	// Nullable objects that the example leaves out, so that their fields are walked too.
	beside["support"].([]any)[0].(map[string]any)["suggested"] = map[string]any{"line": "26", "status": "supported", "end": "2029-04"}
	beside["exploited"].(map[string]any)["entries"] = []any{map[string]any{"id": "E-1", "url": nil, "package": "a", "version": "1",
		"at": []any{map[string]any{"place": "option_b", "state": "cleared"}}}}
	try("the example with more values")
	// The two objects themselves: a record can lack each, and none is null or of another type.
	project := saved["projects"].([]any)[0].(map[string]any)
	for name, holder := range map[string]map[string]any{"run": saved, "beside": project} {
		was := holder[name]
		for _, value := range []any{nil, "", 7.0, []any{}, map[string]any{}} {
			holder[name] = value
			before := refused
			try(fmt.Sprintf("%s is %#v", name, value))
			if refused != before+1 {
				t.Errorf("%s is %#v, and it is taken", name, value)
			}
		}
		delete(holder, name)
		before := taken
		try(name + " left out")
		if taken != before+1 {
			t.Errorf("a record without %s is refused", name)
		}
		holder[name] = was
	}
	walk("/run", saved["run"])
	walk("/beside", beside)
	if taken < 15 || refused < 200 {
		t.Errorf("the walk did not reach every part: %d taken, %d refused", taken, refused)
	}
}

// A word that stands in no closed set is refused in a saved record too.
func TestSavedBesideHasTheWords(t *testing.T) {
	data := encoded(t, exampleRecord(t))
	for old, new := range map[string]string{`"scope":"all"`: `"scope":"some"`, `"list":"read"`: `"list":"seen"`, `"action":"replace"`: `"action":"major"`,
		`"is_today":"yes"`: `"is_today":"maybe"`, `"state":"applied"`: `"state":"on"`, `"end":"2028-04-30"`: `"end":"2028"`,
		`"severity":"high"`: `"severity":"medium"`, `"state":"complete"`: `"state":"done"`} {
		if strings.Count(data, old) != 1 {
			t.Fatalf("the record has %s %d times", old, strings.Count(data, old))
		}
		if r, err := Decode([]byte(strings.Replace(data, old, new, 1))); err == nil || !reflect.DeepEqual(r, Record{}) {
			t.Errorf("%s is taken", new)
		}
	}
}
