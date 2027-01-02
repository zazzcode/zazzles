package remediationplan

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// baseImage is a file that states the runtime of several projects.
const baseImage = "deploy/base.image"

// inFile gives a project the change of the engine to a line, in the file that states it.
func inFile(in ProjectInput, dir, ecosystem, file, line string) ProjectInput {
	in.Dir, in.Ecosystem = dir, ecosystem
	r := engine()
	r.StatedFile, r.TargetLine = file, line
	in.Runtimes = []Runtime{r}
	return in
}

// forest gives a line for each unit of a record: its project, its ID, what it stands on, and whom it is for.
func forest(r Record) []string {
	var lines []string
	for _, p := range r.Projects {
		for _, u := range p.Units {
			line := p.Dir + " " + u.ID
			if u.Parent != "" {
				on := p.Dir
				if u.ParentProject != nil {
					on = u.ParentProject.Dir
				}
				line += " on " + on + " " + u.Parent
			}
			for _, other := range u.SharedWith {
				line += " for " + other.Dir
			}
			lines = append(lines, line)
		}
	}
	return lines
}

func wantForest(t *testing.T, r Record, want ...string) {
	t.Helper()
	if got := forest(r); !slices.Equal(got, want) {
		t.Errorf("units\n  %s\nwant\n  %s", strings.Join(got, "\n  "), strings.Join(want, "\n  "))
	}
	if err := r.Check(); err != nil {
		t.Errorf("Check: %v", err)
	}
	if !r.Stands() {
		t.Error("something stands on nothing or on itself")
	}
}

// till and oven are two projects of different ecosystems with different packages.
func till(file, line string) ProjectInput {
	return inFile(project(step("coin"), step("receipt", waits)), ".", "tin", file, line)
}

func oven(file, line string) ProjectInput {
	return inFile(project(step("tray", removes), step("timer"), step("glass", leaves), step("probe", leaves, waits)), "oven", "clay", file, line)
}

// Two projects that take the runtime from one file share its pull request. It stands once in the record, on
// the trunks of both, and only what needs the new version stands on it.
func TestProjectsShareTheRuntimeOfOneFile(t *testing.T) {
	r := build(t, oven(baseImage, "17"), till(baseImage, "17"))
	wantForest(t, r,
		". tests", ". common on . tests", ". runtime:engine on oven common for oven", ". common-on-runtime on . runtime:engine",
		"oven tests on . common", "oven removals on oven tests", "oven common on oven removals",
		"oven option_b on oven common", "oven option_b-on-runtime on . runtime:engine")
	if p := r.Projects[1]; len(p.Runtimes) != 1 || p.Runtimes[0].StatedFile != baseImage {
		t.Errorf("the second project lost the facts of its runtime: %+v", p.Runtimes)
	}
	if got := r.Projects[0].Units[2].SharedWith[0]; got != (ProjectName{"oven", "clay"}) {
		t.Errorf("shared with %+v", got)
	}
	first := &r.Projects[0].Units[0]
	if first.Parent, first.ParentProject = "option_b-on-runtime", ptrTo(ProjectName{"oven", "clay"}); r.Stands() {
		t.Error("a circle through another project is not seen")
	}

	// A project whose support ends has the change too, and no step of it needs the new version.
	plain := inFile(project(step("lamp")), "lamp", "clay", baseImage, "17")
	wantForest(t, build(t, plain, oven(baseImage, "17")),
		"lamp tests", "lamp common on lamp tests", "lamp runtime:engine on oven common for oven",
		"oven tests on lamp common", "oven removals on oven tests", "oven common on oven removals",
		"oven option_b on oven common", "oven option_b-on-runtime on lamp runtime:engine")

	// Three projects are one line of trunks.
	wantForest(t, build(t, plain, till(baseImage, "17"), inFile(project(step("bolt", waits)), "zoo", "tin", baseImage, "17")),
		". tests", ". common on . tests", ". runtime:engine on zoo tests for lamp for zoo", ". common-on-runtime on . runtime:engine",
		"lamp tests on . common", "lamp common on lamp tests", "zoo tests on lamp common", "zoo common-on-runtime on . runtime:engine")
}

func TestWhatIsNotShared(t *testing.T) {
	apart := []string{
		". tests", ". common on . tests", ". runtime:engine on . common", ". common-on-runtime on . runtime:engine",
		"oven tests", "oven removals on oven tests", "oven common on oven removals", "oven runtime:engine on oven common",
		"oven option_b on oven common", "oven option_b-on-runtime on oven runtime:engine"}
	with := func(in ProjectInput, change func(*Runtime)) ProjectInput {
		change(&in.Runtimes[0])
		return in
	}
	for name, two := range map[string][2]ProjectInput{
		"other files":           {till("a/"+baseImage, "17"), oven("b/"+baseImage, "17")},
		"no file is known":      {till("", "17"), oven("", "17")},
		"one file is not known": {till(baseImage, "17"), oven("", "17")},
		"another runtime":       {till(baseImage, "17"), with(oven(baseImage, "17"), func(r *Runtime) { r.Name = "motor" })},
		"one target is open": {till(baseImage, "17"), with(oven(baseImage, ""), func(r *Runtime) {
			r.Open = append(r.Open, Open{"target_line", ReasonLineNotStated, "row of engine"})
		})},
	} {
		t.Run(name, func(t *testing.T) { wantForest(t, build(t, two[0], two[1]), apart...) })
	}

	// A project without a plan has no pull request to share.
	none := inFile(project(), "oven", "clay", baseImage, "17")
	none.Source, none.Plan, none.NoPlan = SourceNone, PlanInput{}, &Open{AboutPlan, NoPlanNoStepFound, "the rows"}
	wantForest(t, build(t, till(baseImage, "17"), none), apart[:4]...)
}

// One line of one file is changed twice when the targets differ. The higher target stands on the lower one,
// whichever project comes first, and a change of the publisher stands below the next line.
func TestTwoTargetsOfOneFileStandOnEachOther(t *testing.T) {
	trunks := func(runtimes ...string) []string {
		return []string{". tests", ". common on . tests", runtimes[0], ". common-on-runtime on . runtime:engine",
			"oven tests on . common", "oven removals on oven tests", "oven common on oven removals", runtimes[1],
			"oven option_b on oven common", "oven option_b-on-runtime on oven runtime:engine"}
	}
	lowFirst := trunks(". runtime:engine on oven common", "oven runtime:engine on . runtime:engine")
	highFirst := trunks(". runtime:engine on oven runtime:engine", "oven runtime:engine on oven common")
	for _, tc := range []struct {
		first, second string
		want          []string
	}{
		{"17", "21", lowFirst}, {"21", "17", highFirst}, {"9.x", "10.x", lowFirst}, {"10.x", "9.x", highFirst},
		{"8.10.x", "8.6.x", highFirst}, {"1.8", "17", lowFirst}, {"v020", "v3", highFirst}, {"new", "old", lowFirst},
	} {
		t.Run(tc.first+" and "+tc.second, func(t *testing.T) {
			wantForest(t, build(t, till(baseImage, tc.first), oven(baseImage, tc.second)), tc.want...)
		})
	}

	publisher := func(in ProjectInput, to string) ProjectInput {
		r := &in.Runtimes[0]
		r.Change, r.TargetLine, r.TargetPublisher = ChangeBuild, r.Line, to
		return in
	}
	wantForest(t, build(t, till(baseImage, "17"), publisher(oven(baseImage, ""), "guild")), highFirst...)
	wantForest(t, build(t, publisher(till(baseImage, ""), "works"), publisher(oven(baseImage, ""), "guild")), lowFirst...)

	// Two of three have one target.
	wantForest(t, build(t, till(baseImage, "21"), oven(baseImage, "17"), inFile(project(step("bolt", waits)), "zoo", "tin", baseImage, "21")),
		". tests", ". common on . tests", ". runtime:engine on oven runtime:engine for zoo", ". common-on-runtime on . runtime:engine",
		"oven tests on . common", "oven removals on oven tests", "oven common on oven removals", "oven runtime:engine on zoo tests",
		"oven option_b on oven common", "oven option_b-on-runtime on oven runtime:engine",
		"zoo tests on oven common", "zoo common-on-runtime on . runtime:engine")
}

// A project sees the shared pull request in its own place, with its own ID, and knows where the record has it.
func TestEachProjectSeesTheSharedRuntime(t *testing.T) {
	first, second := till(baseImage, "17"), oven(baseImage, "17")
	second.Runtimes[0].ID = "the-engine"
	second.Plan.Steps[3].Runtime.Runtime = "the-engine"
	r := build(t, first, second)
	for i, in := range []ProjectInput{first, second} {
		alone := build(t, in).Projects[0].Units
		seen := r.Seen(i)
		if len(seen) != len(alone) {
			t.Fatalf("%s sees %+v", in.Dir, seen)
		}
		for j, u := range seen {
			want := SeenUnit{Unit: alone[j], Project: i, Named: alone[j].ID}
			if u.Kind == UnitRuntime {
				want.Project, want.Named = 0, "runtime:engine"
			}
			if !reflect.DeepEqual(u, want) {
				t.Errorf("%s sees %+v, want %+v", in.Dir, u, want)
			}
		}
	}
}

// Over random plans: each step has one place, all trunks are below the runtime, only what waits stands on
// it, and a project sees the units that it has when it stands alone.
func TestSharedRuntimeInRandomPlans(t *testing.T) {
	rnd := rand.New(rand.NewSource(3))
	shared, stacked := 0, 0
	for n := range 3000 {
		var projects []ProjectInput
		for i := range 2 + rnd.Intn(3) {
			in := randomProject(rnd)
			in.Dir, in.Ecosystem = fmt.Sprintf("part-%d", i), []string{"tin", "clay", "wood"}[rnd.Intn(3)]
			for j := range in.Runtimes {
				in.Runtimes[j].StatedFile = []string{"", baseImage, baseImage, "other.image"}[rnd.Intn(4)]
				if in.Runtimes[j].Change == ChangeRaise && in.Runtimes[j].TargetLine != "" {
					in.Runtimes[j].TargetLine = []string{"17", "17", "21"}[rnd.Intn(3)]
				}
			}
			projects = append(projects, in)
		}
		r := build(t, projects...)
		if err := r.Check(); err != nil {
			t.Fatalf("plan %d: %v", n, err)
		}
		below := func(i int, u Unit) map[string]bool { // all that a unit stands on
			out := map[string]bool{}
			for u.Parent != "" {
				if u.ParentProject != nil {
					i = slices.IndexFunc(r.Projects, func(p Project) bool { return p.name() == *u.ParentProject })
				}
				u = r.Projects[i].unit(u.Parent)
				key := fmt.Sprint(i, " ", u.ID)
				if u.ID == "" || out[key] {
					t.Fatalf("plan %d: %q is no unit, or stands on itself", n, key)
				}
				out[key] = true
			}
			return out
		}
		for i, p := range r.Projects {
			alone := build(t, projects[i]).Projects[0]
			seen := r.Seen(i)
			for j, u := range seen {
				if !reflect.DeepEqual(u.Unit, alone.Units[j]) {
					t.Fatalf("plan %d: %s sees %+v, and alone it has %+v", n, p.Dir, u.Unit, alone.Units[j])
				}
				real := r.Projects[u.Project].unit(u.Named)
				on := below(u.Project, real)
				for at := u.Unit; at.Parent != ""; { // what it stands on alone is below it here too
					k := slices.IndexFunc(seen, func(s SeenUnit) bool { return s.ID == at.Parent })
					at = seen[k].Unit
					if !on[fmt.Sprint(seen[k].Project, " ", seen[k].Named)] {
						t.Fatalf("plan %d: %s %s does not stand on %s", n, p.Dir, u.ID, at.ID)
					}
				}
				waits := strings.Contains(u.ID, "on-runtime") || u.Kind == UnitRuntime || slices.Contains(u.Marks, MarkRuntime)
				for key := range on {
					if strings.Contains(key, " runtime:") && !waits {
						t.Fatalf("plan %d: %s %s does not need a runtime and stands on %s", n, p.Dir, u.ID, key)
					}
				}
				if len(real.SharedWith) > 0 && u.Project != i {
					shared++
				}
				if real.Kind == UnitRuntime && strings.HasPrefix(real.Parent, "runtime:") {
					stacked++
				}
			}
			if len(seen) != len(alone.Units) {
				t.Fatalf("plan %d: %s sees %d units of %d", n, p.Dir, len(seen), len(alone.Units))
			}
		}
	}
	if shared < 300 || stacked < 300 {
		t.Errorf("%d shared and %d stacked runtimes were seen", shared, stacked)
	}
}

// A record says of a shared runtime only what its own facts give.
func TestCheckRefusesAWrongShare(t *testing.T) {
	for name, change := range map[string]func(r *Record){
		"shared with nobody":              func(r *Record) { r.Projects[0].Units[2].SharedWith = nil },
		"shared with another folder":      func(r *Record) { r.Projects[0].Units[2].SharedWith[0].Dir = "shed" },
		"shared with another ecosystem":   func(r *Record) { r.Projects[0].Units[2].SharedWith[0].Ecosystem = "tin" },
		"shared with itself":              func(r *Record) { r.Projects[0].Units[2].SharedWith[0] = r.Projects[0].name() },
		"the parent of the runtime":       func(r *Record) { r.Projects[0].Units[2].ParentProject = nil },
		"the parent of the tests":         func(r *Record) { r.Projects[1].Units[0].Parent, r.Projects[1].Units[0].ParentProject = "", nil },
		"the parent in another ecosystem": func(r *Record) { r.Projects[1].Units[0].ParentProject.Ecosystem = "clay" },
		"the parent of what needs it":     func(r *Record) { r.Projects[1].Units[4].ParentProject = nil },
		"the file of one":                 func(r *Record) { r.Projects[1].Runtimes[0].StatedFile = "other.image" },
		"the file of both":                func(r *Record) { r.Projects[0].Runtimes[0].StatedFile, r.Projects[1].Runtimes[0].StatedFile = "", "" },
		"a file outside the folder":       func(r *Record) { r.Projects[0].Runtimes[0].StatedFile = "../base.image" },
	} {
		r := build(t, till(baseImage, "17"), oven(baseImage, "17"))
		if err := r.Check(); err != nil {
			t.Fatal(err)
		}
		change(&r)
		if err := r.Check(); err == nil {
			t.Errorf("%s: the record is accepted", name)
		}
	}
	refused(t, till("C:\\base.image", "17"), CheckInput, `stated_file is "C:\\base.image"`)
}

// The names of the ecosystems decide nothing.
func TestSharingAsksNoEcosystem(t *testing.T) {
	want := forest(build(t, till(baseImage, "17"), oven(baseImage, "17")))
	names := []string{"npm", "pypi", "packagist", "maven", "made-up"}
	for _, one := range names {
		for _, other := range names {
			a, b := till(baseImage, "17"), oven(baseImage, "17")
			a.Ecosystem, b.Ecosystem = one, other
			if got := forest(build(t, a, b)); !slices.Equal(got, want) {
				t.Errorf("%s and %s: %v", one, other, got)
			}
		}
	}
	// One folder can have two projects.
	a, b := till(baseImage, "17"), oven(baseImage, "17")
	b.Dir = "."
	r := build(t, a, b)
	if u := r.Projects[0].Units; r.Projects[0].Ecosystem != "clay" || !slices.ContainsFunc(u, func(u Unit) bool {
		return slices.Equal(u.SharedWith, []ProjectName{{".", "tin"}})
	}) {
		t.Errorf("one folder with two projects: %+v", u)
	}
}

// A saved record of two projects, made up, whose units a person read. It is read, and its units come from its own
// facts again: no other file is asked.
func TestASharedRuntimeIsReplayed(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "shared-runtime.json"))
	if err != nil {
		t.Fatal(err)
	}
	var saved bytes.Buffer
	if err := json.Compact(&saved, data); err != nil {
		t.Fatal(err)
	}
	// The file keeps the number under which it was written.
	today := strings.Replace(saved.String(), algorithmIs(8), algorithmIs(Algorithm), 1) + "\n"
	r, err := Decode([]byte(today))
	if err != nil {
		t.Fatal(err)
	}
	wantForest(t, r,
		". tests", ". common on . tests", ". runtime:engine on oven common for oven", ". common-on-runtime on . runtime:engine",
		"oven tests on . common", "oven removals on oven tests", "oven common on oven removals",
		"oven option_b on oven common", "oven option_b-on-runtime on . runtime:engine")
	if again := encoded(t, built(t, takenApart(r))); again != today {
		t.Errorf("made again\n%s\nsaved\n%s", again, today)
	}
}

// One real pull request changes the runtime of both projects. Its entry goes where the next plan has the planned
// one, and no second project keeps one that says the same.
func TestWorkOnASharedRuntimeIsCarriedOver(t *testing.T) {
	const unit = "runtime:engine"
	tillAlone := till(baseImage, "17")
	tillAlone.Runtimes, tillAlone.Plan = nil, plan(step("coin"))
	shared := build(t, till(baseImage, "17"), oven(baseImage, "17"))
	apart := build(t, till("till.image", "17"), oven("oven.image", "17"))
	unsaid := build(t, till("", "17"), oven("", "17")) // a plan that does not say the files
	two := func(file, forTill, forOven string) Record { return build(t, till(file, forTill), oven(file, forOven)) }
	of := func(dir, ecosystem string, requests ...Request) WorkProject {
		return WorkProject{Dir: dir, Ecosystem: ecosystem, Requests: requests}
	}
	onTill, onOven := of(".", "tin", became(unit, WorkOpen, 7)), of("oven", "clay", became(unit, WorkOpen, 8))
	left := func(number int, does string) WorkProject {
		e := Earlier{Request: became(unit, WorkClosed, number), Reason: EarlierNotNeeded, Does: does}
		return WorkProject{Dir: ".", Ecosystem: "tin", Requests: []Request{}, Earlier: []Earlier{e}}
	}
	does := shared.Projects[0].does(shared.Projects[0].unit(unit))
	for name, tc := range map[string]struct {
		old  Record
		work []WorkProject
		now  Record
		want string
	}{
		"shared before and after":              {shared, []WorkProject{onTill}, shared, ". 7"},
		"the first has no such change now":     {shared, []WorkProject{onTill}, build(t, tillAlone, oven(baseImage, "17")), "oven 7"},
		"the first is gone":                    {shared, []WorkProject{onTill}, build(t, oven(baseImage, "17")), "oven 7"},
		"the second is gone":                   {shared, []WorkProject{onTill}, build(t, till(baseImage, "17")), ". 7"},
		"each has its own now":                 {shared, []WorkProject{onTill}, apart, ". earlier 7 replaced"},
		"each has its own, and no file said":   {shared, []WorkProject{onTill}, unsaid, ". 7"},
		"the first has its own now":            {shared, []WorkProject{onTill}, build(t, till("till.image", "17"), oven(baseImage, "17")), "oven 7"},
		"another target now":                   {shared, []WorkProject{onTill}, build(t, till(baseImage, "21"), oven(baseImage, "21")), ". earlier 7 replaced"},
		"another target for the first now":     {shared, []WorkProject{onTill}, build(t, till(baseImage, "21"), oven(baseImage, "17")), "oven 7"},
		"two before, shared now":               {unsaid, []WorkProject{onTill, onOven}, shared, ". 7, oven earlier 8 duplicate"},
		"two before, one was begun":            {unsaid, []WorkProject{onOven}, shared, ". 8"},
		"two files before, one of them now":    {build(t, till("till.image", "17"), oven(baseImage, "17")), []WorkProject{onTill, onOven}, shared, ". earlier 7 duplicate, . 8"},
		"two files before, another one now":    {apart, []WorkProject{onTill, onOven}, shared, ". earlier 7 replaced, oven earlier 8 duplicate"},
		"two targets before, the higher now":   {two(baseImage, "17", "21"), []WorkProject{onTill, onOven}, two(baseImage, "21", "21"), ". earlier 7 duplicate, . 8"},
		"two targets before, the lower now":    {two(baseImage, "17", "21"), []WorkProject{onTill, onOven}, shared, ". 7, oven earlier 8 duplicate"},
		"two files before, and a new target":   {apart, []WorkProject{onTill, onOven}, two(baseImage, "21", "21"), ". earlier 7 replaced, oven earlier 8 duplicate"},
		"the file of the first is not known":   {build(t, till("", "17"), oven(baseImage, "17")), []WorkProject{onTill, onOven}, shared, ". earlier 7 duplicate, . 8"},
		"it is not known, and the other ended": {build(t, till("", "17"), oven(baseImage, "17")), []WorkProject{onTill, of("oven", "clay", became(unit, WorkClosed, 8))}, shared, ". 7, oven earlier 8 duplicate"},
		"the other one was not made":           {two(baseImage, "17", "21"), []WorkProject{onTill, of("oven", "clay", became(unit, WorkNotMade, 0))}, two(baseImage, "21", "21"), ". earlier 7 replaced, . 0"},
		"two planned, one real":                {unsaid, []WorkProject{onTill, of("oven", "clay", became(unit, WorkOpen, 7))}, shared, ". 7"},
		"two files, one real":                  {apart, []WorkProject{onTill, of("oven", "clay", became(unit, WorkOpen, 7))}, shared, ". earlier 7 replaced, oven earlier 7 replaced"},
		"one of an earlier plan comes back":    {shared, []WorkProject{left(3, does)}, shared, ". 3"},
		"one of this plan comes before it":     {unsaid, []WorkProject{left(3, does), onOven}, shared, ". earlier 3 duplicate, . 8"},
		"the closed one of an earlier target":  {shared, []WorkProject{left(3, strings.Repeat("0", 64))}, shared, ". earlier 3 replaced"},
	} {
		work := bakeryWork()
		work.Projects = tc.work
		var got []string
		next := carried(t, tc.old, work, tc.now)
		if again := Carry(tc.now, Work{Projects: next}, tc.now); standing(again) != standing(next) {
			t.Errorf("%s: the same plan again gives %q, and before %q", name, standing(again), standing(next))
		}
		for _, p := range next {
			for _, e := range p.Earlier {
				got = append(got, fmt.Sprintf("%s earlier %d %s", p.Dir, e.Number, e.Reason))
			}
			for _, r := range p.Requests {
				if r.Unit != unit {
					t.Errorf("%s: the entry is about %s", name, r.Unit)
				}
				got = append(got, fmt.Sprintf("%s %d", p.Dir, r.Number))
			}
		}
		if strings.Join(got, ", ") != tc.want {
			t.Errorf("%s: %q, want %q", name, strings.Join(got, ", "), tc.want)
		}
	}

	// The entry has one place. In the second project it is no pull request of the plan.
	work := bakeryWork()
	work.Projects = []WorkProject{onOven}
	if err := work.Check(shared); err == nil || !strings.Contains(err.Error(), `project "oven" (clay), unit "runtime:engine": the plan has it in project "." (tin), so its entry belongs there`) {
		t.Errorf("an entry under the second project: %v", err)
	}
}

// Three projects had an upgrade each, and the new plan has one for all of them. One that can still be merged, or was, has the
// place before one that is closed or was not made. Between equals it is the first one. The others are kept, and the reason
// says that the change is there.
func TestOneThatLivesHasThePlace(t *testing.T) {
	const unit = "runtime:engine"
	plans := func(file func(dir string) string) Record {
		loom := inFile(project(step("thread"), step("shuttle", waits)), "loom", "wool", file("loom"), "17")
		return build(t, till(file("till"), "17"), oven(file("oven"), "17"), loom)
	}
	apart, shared := plans(func(string) string { return "" }), plans(func(string) string { return baseImage })
	at := func(p Project) WorkProject {
		return WorkProject{Dir: p.Dir, Ecosystem: p.Ecosystem, Requests: []Request{}}
	}
	states := []string{WorkOpen, WorkReady, WorkMerged, WorkClosed, WorkNotMade}
	later := 0
	for number := range len(states) * len(states) * len(states) {
		work := bakeryWork()
		work.Projects = nil
		want, all := 0, []string{}
		for i, rest := 0, number; i < 3; i, rest = i+1, rest/len(states) {
			state, of := states[rest%len(states)], at(apart.Projects[i])
			all = append(all, state)
			if gone := func(s string) bool { return s == WorkClosed || s == WorkNotMade }; gone(all[want]) && !gone(state) {
				want = i
			}
			of.Requests = append(of.Requests, became(unit, state, 7+i))
			of.Requests[0].Note = of.Dir
			work.Projects = append(work.Projects, of)
		}
		if want > 0 {
			later++
		}
		next := carried(t, apart, work, shared)
		var got, left []string
		for _, p := range next {
			for _, r := range p.Requests {
				got = append(got, p.Dir+" "+r.Note+" "+r.State)
			}
			for _, e := range p.Earlier {
				left = append(left, e.Note+" "+e.Reason)
			}
		}
		if len(got) != 1 || got[0] != ". "+apart.Projects[want].Dir+" "+all[want] || len(left) != 2 || !strings.HasSuffix(left[0], " duplicate") || !strings.HasSuffix(left[1], " duplicate") {
			t.Errorf("%v: %q has the place, and %q are left", all, got, left)
		}
		work.Projects = next
		if again := Carry(shared, work, shared); standing(again) != standing(next) {
			t.Errorf("%v: the same plan again gives %q, and before %q", all, standing(again), standing(next))
		}
	}
	if later < 20 {
		t.Errorf("only %d times a later one", later)
	}

	// One of an earlier plan that is still open comes before one of this plan that the owner closed.
	work := bakeryWork()
	first, second := at(shared.Projects[0]), at(apart.Projects[1])
	first.Earlier = []Earlier{{Request: became(unit, WorkReady, 3), Reason: EarlierNoOrder, Does: shared.Projects[0].does(shared.Projects[0].unit(unit))}}
	second.Requests = []Request{became(unit, WorkClosed, 8)}
	work.Projects = []WorkProject{first, second}
	if got := standing(carried(t, apart, work, shared)); got != "requests runtime:engine ready, earlier runtime:engine closed duplicate" {
		t.Errorf("one of an earlier plan: %q", got)
	}
}

// A record that other rules made shows its own units, and nothing of it is looked up where it is not.
func TestSeenInARecordOfOtherRules(t *testing.T) {
	r := build(t, till(baseImage, "17"), oven(baseImage, "17"))
	r.Projects[1].Units[2].ID = "updates"
	for i, p := range r.Projects {
		seen := r.Seen(i)
		if i == 0 && len(seen) != len(p.Units) || i == 1 && (len(seen) != len(p.Units) || seen[2].Named != "updates" || seen[0].Parent != "") {
			t.Errorf("%s sees %+v", p.Dir, seen)
		}
	}
}
