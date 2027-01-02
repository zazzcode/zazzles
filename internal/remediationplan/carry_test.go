package remediationplan

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// bakery is a plan with the tests, two pull requests with a step each, and a runtime.
func bakery() Record {
	flour := Step{ID: "s1", Place: PlaceCommon, Kind: KindChange, Name: "flour", Edits: []Edit{{File: "recipe.txt", Value: "flour", Before: "1.0", Target: "1.2"}}}
	yeast := Step{ID: "s2", Place: PlaceOptionB, Kind: KindChange, Name: "yeast", Edits: []Edit{{File: "recipe.txt", Value: "yeast", Before: "3.0", Target: "4.0"}}}
	return Record{Schema: Schema, Projects: []Project{{Dir: ".", Ecosystem: "bread", Steps: []Step{flour, yeast},
		Runtimes: []Runtime{{ID: "oven", Name: "oven", Change: ChangeRaise, TargetLine: "17"}},
		Units: []Unit{{ID: "tests", Kind: UnitTests, Place: PlaceCommon}, {ID: "common", Kind: UnitSteps, Place: PlaceCommon, Steps: []string{"s1"}},
			{ID: "option_b", Kind: UnitSteps, Place: PlaceOptionB, Steps: []string{"s2"}}, {ID: "runtime:oven", Kind: UnitRuntime, Place: PlaceOptionB, Runtime: "oven"}}}}}
}

// with gives the bakery with a change to its project.
func with(change func(*Project)) Record {
	r := bakery()
	change(&r.Projects[0])
	return r
}

func without(unit string) Record {
	return with(func(p *Project) { p.Units = slices.DeleteFunc(p.Units, func(u Unit) bool { return u.ID == unit }) })
}

func noPlan(reason string) Record {
	return with(func(p *Project) {
		*p = Project{Dir: p.Dir, Ecosystem: p.Ecosystem, NoPlan: &Open{About: AboutPlan, Reason: reason, Look: "the run"}}
	})
}

// bakeryWork is a record of the work on the bakery.
func bakeryWork(requests ...Request) Work {
	return Work{Schema: WorkSchema, PlanSHA256: strings.Repeat("ab", 32), ReadAt: "2027-01-01T12:00:00Z", Projects: []WorkProject{{Dir: ".", Ecosystem: "bread", Requests: requests}}}
}

// became is the entry of a unit in a state, with the number of its pull request when that state has one.
func became(unit, state string, number int) Request {
	r := Request{Unit: unit, Title: "The title of " + unit, State: state, URL: NoAddress, Tests: TestsNotRun, Note: "Told by a person."}
	if r.Made() {
		r.Number, r.URL, r.Tests = number, fmt.Sprintf("https://git.example/bakery/pull/%d", number), TestsPassed
	}
	return r
}

// carried carries the work over and holds what is true of every result: it fits the new plan, and nothing that
// somebody wrote is lost.
func carried(t *testing.T, old Record, work Work, now Record) []WorkProject {
	t.Helper()
	if err := work.Check(old); err != nil && work.Written() {
		t.Fatalf("the old work does not fit its plan: %v", err)
	}
	out := Work{Schema: WorkSchema, PlanSHA256: work.PlanSHA256, ReadAt: work.ReadAt, Projects: Carry(old, work, now)}
	if out.Written() {
		if err := out.Check(now); err != nil {
			t.Errorf("the new work does not fit the new plan: %v", err)
		}
	}
	var requests []Request
	var earlier []Earlier
	for _, p := range out.Projects {
		requests, earlier = append(requests, p.Requests...), append(earlier, p.Earlier...)
	}
	told := func(r Request) bool { // by an entry with the same words, or by the entry in requests about the same pull request
		same := func(o Request) bool { return o.sameAs(r) && o.Note == r.Note }
		return slices.ContainsFunc(requests, func(o Request) bool { return same(o) || o.real(r) }) ||
			slices.ContainsFunc(earlier, func(o Earlier) bool { return same(o.Request) || o.real(r) })
	}
	for _, p := range work.Projects {
		for _, r := range p.Requests {
			if r.Begun() && !told(r) {
				t.Errorf("%s is lost: %+v", r.Unit, r)
			}
		}
		for _, e := range p.Earlier {
			if !told(e.Request) {
				t.Errorf("the earlier %s is lost: %+v", e.Unit, e)
			}
		}
	}
	return out.Projects
}

// standing says in one line where each entry stands after the work was carried over.
func standing(projects []WorkProject) string {
	var out []string
	for _, p := range projects {
		for _, r := range p.Requests {
			out = append(out, "requests "+r.Unit+" "+r.State)
		}
		for _, e := range p.Earlier {
			out = append(out, "earlier "+e.Unit+" "+e.State+" "+e.Reason)
		}
	}
	return strings.Join(out, ", ")
}

// Each state of an entry, against a new plan that has the same pull request, one with other steps under its ID, and none.
func TestWorkIsCarriedOver(t *testing.T) {
	other := with(func(p *Project) { p.Steps[1].Edits[0].Target = "5.0" })
	for _, c := range []struct{ state, same, other, none string }{
		{WorkPlanned, "requests option_b planned", "earlier option_b planned replaced", "earlier option_b planned not_needed"},
		{WorkOpen, "requests option_b open", "earlier option_b open replaced", "earlier option_b open not_needed"},
		{WorkReady, "requests option_b ready", "earlier option_b ready replaced", "earlier option_b ready not_needed"},
		{WorkMerged, "requests option_b merged", "earlier option_b merged done", "earlier option_b merged done"},
		{WorkClosed, "requests option_b closed", "earlier option_b closed replaced", "earlier option_b closed not_needed"},
		{WorkNotMade, "requests option_b not_made", "earlier option_b not_made done", "earlier option_b not_made done"},
	} {
		work := bakeryWork(became("option_b", c.state, 7))
		for name, at := range map[string]struct {
			now  Record
			want string
		}{
			"the same": {bakery(), c.same}, "other steps": {other, c.other}, "none": {without("option_b"), c.none},
			"clean":    {noPlan(NoPlanNothingAffected), c.none},
			"failed":   {noPlan(NoPlanProjectNotAudited), "earlier option_b " + c.state + " no_order"},
			"no order": {noPlan(NoPlanPinsWithoutOrder), "earlier option_b " + c.state + " no_order"},
			"gone":     {Record{Projects: []Project{{Dir: "cellar", Ecosystem: "bread"}}}, "earlier option_b " + c.state + " no_order"},
		} {
			got := carried(t, bakery(), work, at.now)
			if standing(got) != at.want {
				t.Errorf("%s, %s: %q, want %q", c.state, name, standing(got), at.want)
			}
		}
	}
	// Nobody wrote anything about it.
	untouched := Untouched("option_b")
	untouched.Title = "Yeast"
	for name, now := range map[string]Record{"the same": bakery(), "other steps": other, "none": without("option_b"), "failed": noPlan(NoPlanProjectNotAudited)} {
		if got := carried(t, bakery(), bakeryWork(untouched), now); len(got) != 0 {
			t.Errorf("one that nobody began, %s: %q", name, standing(got))
		}
	}
}

// The pull request is the same by what it does. Neither its ID, nor the order, the IDs and the place of its steps count.
func TestTheSamePullRequest(t *testing.T) {
	pair := func(p *Project) {
		p.Steps = append(p.Steps, Step{ID: "s3", Place: PlaceOptionB, Kind: KindRemove, Name: "salt", Edits: []Edit{{File: "recipe.txt", Value: "salt", Removes: true}}})
		p.Units[2].Steps = []string{"s2", "s3"}
	}
	for name, c := range map[string]struct {
		unit   string
		change func(*Project)
		want   string
	}{
		"another ID and place": {"option_b", func(p *Project) {
			p.Steps[1].ID, p.Steps[1].Place, p.Steps[2].Place = "x", PlaceCommon, PlaceCommon
			p.Units[2] = Unit{ID: "common-2", Kind: UnitSteps, Place: PlaceCommon, Steps: []string{"x", "s3"}}
		}, "requests common-2 open"},
		"another order of the steps": {"option_b", func(p *Project) { slices.Reverse(p.Steps); p.Units[2].Steps = []string{"s3", "s2"} }, "requests option_b open"},
		"another text today":         {"option_b", func(p *Project) { p.Steps[1].Edits[0].Before = "3.9" }, "requests option_b open"},
		"another package":            {"option_b", func(p *Project) { p.Steps[1].Name = "rye" }, "earlier option_b open replaced"},
		"another file":               {"option_b", func(p *Project) { p.Steps[1].Edits[0].File = "cellar/recipe.txt" }, "earlier option_b open replaced"},
		"one step less":              {"option_b", func(p *Project) { p.Units[2].Steps = []string{"s2"} }, "earlier option_b open replaced"},
		"another kind":               {"option_b", func(p *Project) { p.Units[2].Kind = UnitForced }, "earlier option_b open replaced"},
		"the tests":                  {"tests", func(p *Project) { p.Steps[1].Name = "rye" }, "requests tests open"},
		"the runtime":                {"runtime:oven", func(p *Project) { p.Runtimes[0].Line = "12" }, "requests runtime:oven open"},
		"a newer runtime":            {"runtime:oven", func(p *Project) { p.Runtimes[0].TargetLine = "21" }, "earlier runtime:oven open replaced"},
		"another build of it":        {"runtime:oven", func(p *Project) { p.Runtimes[0].Change = ChangeBuild }, "earlier runtime:oven open replaced"},
		"another publisher of it":    {"runtime:oven", func(p *Project) { p.Runtimes[0].TargetPublisher = "Smith" }, "earlier runtime:oven open replaced"},
		"two that do the same": {"option_b", func(p *Project) {
			same := p.Units[2]
			same.ID = "option_a"
			p.Units = slices.Insert(p.Units, 0, same)
		}, "requests option_b open"},
	} {
		old, now := with(pair), with(pair)
		c.change(&now.Projects[0])
		if got := standing(carried(t, old, bakeryWork(became(c.unit, WorkOpen, 7)), now)); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
	// What an entry says stays as it is, apart from the names that the old page gave it.
	entry := became("option_b", WorkOpen, 7)
	entry.Name = "Pull request 3 of 4"
	got := carried(t, bakery(), bakeryWork(entry), bakery())[0].Requests[0]
	if entry.Name, entry.Title = "", ""; got != entry {
		t.Errorf("the entry is %+v, want %+v", got, entry)
	}
}

// An entry of earlier goes back when a plan has the same one again, with what was written since.
func TestAnEntryComesBack(t *testing.T) {
	failed := noPlan(NoPlanProjectNotAudited)
	work := bakeryWork(became("option_b", WorkOpen, 7))
	work.Projects = carried(t, bakery(), work, failed)
	if got := carried(t, failed, work, failed); standing(got) != "earlier option_b open no_order" {
		t.Errorf("after a second failure %q", standing(got))
	}
	work.Projects[0].Earlier[0].State = WorkMerged
	if got := carried(t, failed, work, bakery()); standing(got) != "requests option_b merged" {
		t.Errorf("after the project is back %q", standing(got))
	}
	// Without it, the reason is no longer that nobody knows.
	if got := carried(t, failed, work, without("option_b")); standing(got) != "earlier option_b merged done" {
		t.Errorf("with another plan %q", standing(got))
	}
	// Its work ended, and a later plan did not ask for it. The one that asks again needs it again, also after a failure between.
	// A closed one goes back: the owner decided.
	clean := noPlan(NoPlanNothingAffected)
	for state, want := range map[string]string{WorkClosed: "requests option_b closed", WorkNotMade: "earlier option_b not_made done", WorkMerged: "earlier option_b merged done"} {
		work = bakeryWork(became("option_b", state, 7))
		work.Projects = carried(t, bakery(), work, clean)
		work.Projects = carried(t, clean, work, failed)
		if got := carried(t, failed, work, bakery()); standing(got) != want {
			t.Errorf("%s, and needed again: %q", state, standing(got))
		}
	}
	work = bakeryWork(became("option_b", WorkMerged, 7))
	work.Projects = carried(t, bakery(), work, clean)
	// Somebody corrects its state: it was never merged.
	work.Projects[0].Earlier[0].State = WorkOpen
	if got := carried(t, failed, work, bakery()); standing(got) != "requests option_b open" {
		t.Errorf("after its state was corrected %q", standing(got))
	}
	// Every plan asks for the tests, so that a clean one does not says nothing.
	work = bakeryWork(became("tests", WorkMerged, 7))
	work.Projects = carried(t, bakery(), work, clean)
	if got := carried(t, clean, work, bakery()); standing(got) != "requests tests merged" {
		t.Errorf("the tests after a clean plan %q", standing(got))
	}
	// Somebody wrote a new entry for it. Then that one counts, and the older one stays where it is.
	old := without("option_b")
	work = bakeryWork(became("option_b", WorkClosed, 7))
	work.Projects = carried(t, bakery(), work, old)
	back := Work{Schema: WorkSchema, PlanSHA256: work.PlanSHA256, ReadAt: work.ReadAt, Projects: work.Projects}
	back.Projects[0].Requests = []Request{became("option_b", WorkOpen, 8)}
	if got := carried(t, bakery(), back, bakery()); standing(got) != "requests option_b open, earlier option_b closed duplicate" {
		t.Errorf("beside a new entry %q", standing(got))
	}
}

// Each one whose work ended and that the plan asks for is named with its project, and the tests are not.
func TestStillAsked(t *testing.T) {
	r := bakery()
	second := without("option_b").Projects[0]
	second.Dir = "cellar\x1b"
	r.Projects = append(r.Projects, second)
	work := bakeryWork(became("tests", WorkMerged, 1), became("common", WorkReady, 2), became("option_b", WorkMerged, 3))
	work.Projects = append(work.Projects, WorkProject{Dir: second.Dir, Ecosystem: "bread", Requests: []Request{became("common", WorkNotMade, 0)}})
	want := []string{`project "." (bread), unit "option_b" (merged)`, `project "cellar\x1b" (bread), unit "common" (not_made)`}
	if got := work.StillAsked(r); !slices.Equal(got, want) {
		t.Errorf("it names %q, want %q", got, want)
	}
}

// One real pull request stands once. The entry in requests is the newer word on it.
func TestOneRealPullRequestStandsOnce(t *testing.T) {
	other := with(func(p *Project) { p.Steps[1].Edits[0].Target = "5.0" })
	work := bakeryWork(became("option_b", WorkOpen, 7))
	work.Projects = carried(t, bakery(), work, other)
	again := became("option_b", WorkReady, 7)
	again.Number, again.URL = 0, "https://git.example/Bakery/pull/7/"
	work.Projects[0].Requests = []Request{again}
	if got := standing(work.Once().Projects); got != "requests option_b ready" {
		t.Errorf("the page has %q", got)
	}
	if got := standing(carried(t, other, work, bakery())); got != "earlier option_b ready replaced" {
		t.Errorf("the next plan has %q", got)
	}
	// One draft stands for two planned ones, and the new plan has only one of them.
	both := bakeryWork(became("common", WorkOpen, 7), became("option_b", WorkOpen, 7))
	if got := standing(carried(t, bakery(), both, without("option_b"))); got != "requests common open" {
		t.Errorf("one draft for two planned ones gives %q", got)
	}
	// The same number at another address is another pull request.
	work.Projects[0].Requests[0].URL = "https://git.example/cafe/pull/7"
	if got := standing(work.Once().Projects); got != "requests option_b ready, earlier option_b open replaced" {
		t.Errorf("with another address the page has %q", got)
	}

	// Two projects share one. The audit of the second one fails, and the work goes on in the first one.
	two := func(second Record) Record {
		r := bakery()
		second.Projects[0].Dir = "cellar"
		r.Projects = append(r.Projects, second.Projects[0])
		return r
	}
	shared := bakeryWork(became("runtime:oven", WorkOpen, 9))
	shared.Projects = append(shared.Projects, WorkProject{Dir: "cellar", Ecosystem: "bread", Requests: []Request{became("runtime:oven", WorkOpen, 9)}})
	failed := two(noPlan(NoPlanProjectNotAudited))
	shared.Projects = carried(t, two(bakery()), shared, failed)
	if got := standing(shared.Projects); got != "requests runtime:oven open, earlier runtime:oven open no_order" {
		t.Errorf("after the failure %q", got)
	}
	shared.Projects[0].Requests[0].State = WorkMerged
	if got := standing(carried(t, failed, shared, two(bakery()))); got != "requests runtime:oven merged, requests runtime:oven merged" {
		t.Errorf("after the project is back %q", got)
	}
}

// Over many plans and states, nothing that somebody wrote is lost, and the same plan again changes nothing.
func TestNothingWrittenIsLost(t *testing.T) {
	random := rand.New(rand.NewPCG(7, 11))
	states := []string{WorkPlanned, WorkOpen, WorkReady, WorkMerged, WorkClosed, WorkNotMade}
	plans := []func() Record{bakery, func() Record { return without("option_b") }, func() Record { return without("common") },
		func() Record { return with(func(p *Project) { p.Steps[1].Edits[0].Target = "5.0" }) },
		func() Record { return with(func(p *Project) { p.Runtimes[0].TargetLine = "21" }) },
		func() Record { return with(func(p *Project) { p.Units[1].ID, p.Units[2].ID = "option_b", "common" }) },
		func() Record { return noPlan(NoPlanNothingAffected) }, func() Record { return noPlan(NoPlanNoStepFound) }}
	number := 100
	for range 300 {
		old, work := bakery(), bakeryWork()
		for range 8 {
			// Somebody works on the plan: a new entry for some units, and another state for some old ones.
			for _, p := range old.Projects {
				for _, u := range p.Units {
					at := slices.IndexFunc(work.Projects, func(o WorkProject) bool { return o.Dir == p.Dir })
					if at < 0 {
						work.Projects, at = append(work.Projects, WorkProject{Dir: p.Dir, Ecosystem: p.Ecosystem, Requests: []Request{}}), len(work.Projects)
					}
					if random.IntN(2) == 0 && !slices.ContainsFunc(work.Projects[at].Requests, func(r Request) bool { return r.Unit == u.ID }) {
						number++
						work.Projects[at].Requests = append(work.Projects[at].Requests, became(u.ID, states[random.IntN(len(states))], number))
					}
				}
			}
			for _, p := range work.Projects {
				for i := range p.Requests {
					p.Requests[i].Title = "The title on the page"
				}
			}
			now := plans[random.IntN(len(plans))]()
			next := carried(t, old, work, now)
			work.Projects = next
			if again := Carry(now, work, now); standing(again) != standing(next) {
				t.Fatalf("the same plan again gives %q, and before %q", standing(again), standing(next))
			}
			old = now
		}
		if t.Failed() {
			return
		}
	}
}

// A file with earlier entries: what the reader takes, and what it refuses. One of the schema before has none.
func TestEarlierInTheRecord(t *testing.T) {
	file := func(schema, requests, earlier string) string {
		return `{"schema":"` + schema + `","plan_sha256":"` + strings.Repeat("ab", 32) + `","read_at":"2027-01-01T12:00:00Z","projects":[{"dir":"cellar","ecosystem":"bread","requests":[` + requests + `]` + earlier + `}]}`
	}
	entry := `{"unit":"option_b","title":"Yeast","state":"open","url":"https://git.example/bakery/pull/7","tests":"passed","note":"","reason":"no_order","does":"` + strings.Repeat("cd", 32) + `"}`
	list := `,"earlier":[` + entry + `]`
	read := func(text string, plan Record) error {
		w, err := DecodeWork([]byte(text))
		if err == nil && w.Schema != WorkSchema {
			t.Errorf("read as %s", w.Schema)
		}
		if err == nil {
			err = w.Check(plan)
		}
		return err
	}
	for name, plan := range map[string]Record{"a project that the plan does not have": bakery(), "a plan without a pull request": noPlan(NoPlanNothingAffected)} {
		if err := read(file(WorkSchema, "", list), plan); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	cellar := with(func(p *Project) { p.Dir = "cellar" })
	begun := `{"unit":"tests","state":"open","url":"https://git.example/bakery/pull/8","tests":"passed","note":""}`
	if err := read(file("zazzles.remediation.plan-work/v2", begun, ""), cellar); err != nil {
		t.Errorf("a file of the schema before: %v", err)
	}
	for name, c := range map[string]struct {
		text string
		plan Record
		says string
	}{
		"the list in the schema before":  {file("zazzles.remediation.plan-work/v2", "", list), bakery(), `"projects/0/earlier" is no field of zazzles.remediation.plan-work/v2`},
		"an empty list":                  {file(WorkSchema, "", `,"earlier":[]`), cellar, "projects/0/earlier has no value"},
		"nothing of a project":           {file(WorkSchema, "", ""), bakery(), "is not in the plan"},
		"a request of no project":        {file(WorkSchema, begun, list), bakery(), "is not in the plan"},
		"nothing at all":                 {file(WorkSchema, "", ""), noPlan(NoPlanNothingAffected), "the plan has no pull request"},
		"an unknown reason":              {strings.Replace(file(WorkSchema, "", list), "no_order", "lost", 1), bakery(), `earlier unit "option_b": reason is "lost"`},
		"no name for the reader":         {strings.Replace(file(WorkSchema, "", list), "Yeast", " ", 1), bakery(), "it has no title"},
		"a file outside the project":     {strings.Replace(file(WorkSchema, "", list), `,"does"`, `,"stated_file":"/etc/engine","does"`, 1), bakery(), `its stated_file is "/etc/engine"`},
		"no digest":                      {strings.Replace(file(WorkSchema, "", list), "cdcd", "CDCD", 1), bakery(), "its does is no SHA-256"},
		"a state that its tests refuse":  {strings.NewReplacer(`"open"`, `"ready"`, `"passed"`, `"failed"`).Replace(file(WorkSchema, "", list)), bakery(), "its tests did not pass"},
		"an address that is no address":  {strings.Replace(file(WorkSchema, "", list), "https:", "javascript:", 1), bakery(), "its address is not plain HTTPS"},
		"an entry without what it does ": {strings.Replace(file(WorkSchema, "", list), `,"does"`, `,"did"`, 1), bakery(), "did"},
	} {
		if err := read(c.text, c.plan); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: %v, want %s", name, err, c.says)
		}
	}
}
