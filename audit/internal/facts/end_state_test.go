package facts

import (
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func following(plan *ConsolidatedPlan) string {
	var out []string
	for _, a := range plan.Actions {
		for _, f := range a.Follows {
			out = append(out, strings.TrimPrefix(a.Package, "acme/")+": "+strings.TrimPrefix(f.Package+" "+f.Target, "acme/"))
		}
	}
	return strings.Join(out, ", ")
}

// What follows, what is fixed and what stays open are read from the project after every move.
func TestTheEndOfAPlan(t *testing.T) {
	type names = map[string]string
	type releases = map[string]map[string]Release
	abc := []string{"acme/a", "acme/b", "acme/c"}
	comesBack := flat{names: abc, bad: abc, under: names{"acme/c": "acme/b"}, releases: releases{
		"acme/a": {"1.4.0": at(names{"acme/c": "^1.0"}, names{"acme/b": "<1.4.0"})},
		"acme/b": {"1.0.0": at(names{"acme/c": "^1.0"}, nil), "1.4.0": release(nil)}}}
	movesToo := comesBack
	movesToo.releases = releases{"acme/a": comesBack.releases["acme/a"], "acme/b": comesBack.releases["acme/b"], "acme/c": {"1.4.0": release(nil)}}
	for name, tc := range map[string]struct {
		flat
		moves, follow, stays, reason string
	}{
		"what follows goes with the releases of the plan": {flat{names: abc, bad: abc[:1], releases: releases{
			"acme/a": {"1.4.0": at(names{"acme/b": "^1.1"}, nil), "1.5.0": at(nil, names{"acme/c": "<1.2.0"})},
			"acme/b": {"1.1.0": release(nil), "1.5.0": at(names{"acme/a": "^1.5"}, nil)},
			"acme/c": {"1.2.0": release(nil)}}},
			"a 1.4.0", "a: b 1.1.0", "", ""},
		"a move that edits the declaration has followers too": {flat{names: abc, bad: abc[:1], under: names{"acme/c": "acme/a"}, releases: releases{
			"acme/a": {"1.0.0": at(names{"acme/c": "^1.0"}, nil), "2.0.0": at(names{"acme/c": "^1.1"}, nil)},
			"acme/c": {"1.4.0": release(nil)}}},
			"a 2.0.0", "a: c 1.4.0", "", ""},
		"what follows has no release that fits": {flat{names: abc, bad: abc[:1], releases: releases{
			"acme/a": {"1.4.0": at(names{"acme/b": "^1.1"}, nil)},
			"acme/b": {"1.1.0": at(nil, names{"acme/a": ">=1.4.0"})}}},
			"a 1.4.0", "a: b ", "", ""},
		"a set that brings an affected version back is left out": {comesBack, "b 1.4.0", "", "a", "set_ends_worse:acme/c 1.0.0"},
		"what comes back moves too when a release fixes it":      {movesToo, "a 1.4.0, b 1.4.0, c 1.4.0", "", "", ""},
	} {
		plan, _ := tc.plan(t, composerPolicy())
		if targets(plan) != tc.moves || following(plan) != tc.follow || open(plan) != tc.stays || len(plan.Covered)+len(plan.Remaining) != len(tc.bad) {
			t.Errorf("%s: moves %q, follow %q, stays open %q, covered %v", name, targets(plan), following(plan), open(plan), plan.Covered)
		}
		if tc.reason != "" && (len(plan.Remaining) != 1 || plan.Remaining[0].NextSteps[0].Reason != tc.reason) {
			t.Errorf("%s: %+v", name, plan.Remaining)
		}
	}
}

// madeUp is a project of closely linked packages, installed at 1.0.0, that fit together today.
type madeUp struct {
	names    []string
	declared map[string]string
	below    map[string]string // the version that fixes an affected package
	releases map[string]map[string]Release
	// advisories are published for every package.
	advisories []PackageAdvisory
}

var madeUpVersions = []string{"1.0.0", "1.1.0", "1.2.0", "1.3.0", "1.4.0", "2.0.0"}

func makeUp(rng *rand.Rand) madeUp {
	for {
		p := madeUp{declared: map[string]string{}, below: map[string]string{}, releases: map[string]map[string]Release{}}
		for i := range 3 + rng.Intn(3) {
			p.names = append(p.names, "acme/"+string(rune('a'+i)))
		}
		for i, name := range p.names {
			p.declared[name] = []string{"^1.0", "^1.0", ">=1.0", "1.0.*"}[rng.Intn(4)]
			if i == 0 || rng.Intn(2) == 0 {
				p.below[name] = madeUpVersions[1+rng.Intn(4)]
			}
			p.releases[name] = map[string]Release{}
			for _, version := range madeUpVersions {
				needs, refuses := map[string]string{}, map[string]string{}
				for _, other := range p.names {
					if other == name {
						continue
					}
					switch limit := madeUpVersions[rng.Intn(5)]; rng.Intn(9) {
					case 0, 1:
						refuses[other] = "<" + limit
					case 2:
						refuses[other] = ">=" + madeUpVersions[2+rng.Intn(4)]
					case 3:
						needs[other] = "^" + limit
					}
				}
				p.releases[name][version] = at(needs, refuses)
			}
		}
		for i, name := range p.names { // Some are there only because an earlier one needs them.
			if i > 0 && rng.Intn(4) == 0 {
				delete(p.declared, name)
				p.releases[p.names[rng.Intn(i)]]["1.0.0"].Dependencies[name] = "^1.0"
			}
		}
		today := map[string]string{}
		for _, name := range p.names {
			today[name] = "1.0.0"
		}
		if there := p.there(today); len(there) == len(p.names) && len(p.broken(today, there)) == 0 {
			return p
		}
	}
}

// there are the packages that the declarations lead to.
func (p madeUp) there(versions map[string]string) map[string]bool {
	in := map[string]bool{}
	var visit func(string)
	visit = func(name string) {
		if !in[name] {
			in[name] = true
			for other := range p.releases[name][versions[name]].Dependencies {
				visit(other)
			}
		}
	}
	for name := range p.declared {
		visit(name)
	}
	return in
}

// broken lists the pairs of packages that do not go together.
func (p madeUp) broken(versions map[string]string, there map[string]bool) (pairs [][2]string) {
	match := composerPolicy().Match
	for name := range there {
		release := p.releases[name][versions[name]]
		for other, selector := range release.Dependencies {
			if ok, _ := match(versions[other], selector); !ok {
				pairs = append(pairs, [2]string{name, other})
			}
		}
		for other, selector := range release.Conflicts {
			if ok, _ := match(versions[other], selector); ok && there[other] {
				pairs = append(pairs, [2]string{name, other})
			}
		}
	}
	return pairs
}

func (p madeUp) plan(policy VersionPolicy) *ConsolidatedPlan {
	graph := Graph{Nodes: map[string]Node{}}
	evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{}}
	project := model.Project{Dir: ".", Ecosystem: "php", Status: "audited"}
	for _, name := range p.names {
		today := p.releases[name]["1.0.0"]
		graph.Nodes[name] = Node{Location: name, Name: name, Version: "1.0.0", Public: true, Ecosystem: "composer", Conflicts: today.Conflicts}
		if text := p.declared[name]; text != "" {
			graph.Edges = append(graph.Edges, Edge{Manifest: "composer.json", To: name, Name: name, Range: text, Kind: "prod"})
		}
		for _, other := range p.names {
			if text := today.Dependencies[other]; text != "" {
				graph.Edges = append(graph.Edges, Edge{From: name, To: other, Name: other, Range: text, Kind: "prod"})
			}
		}
		snapshot := available(p.releases[name])
		snapshot.Advisories, snapshot.AdvisoriesComplete = p.advisories, p.advisories != nil
		evidence.packages[name] = snapshot
		if fixed := p.below[name]; fixed != "" {
			project.Libraries = append(project.Libraries, flaggedProject(name, "1.0.0", "<"+fixed).Libraries...)
		}
	}
	for name, releases := range p.releases {
		if !slices.Contains(p.names, name) { // new to the project
			evidence.packages[name] = available(releases)
		}
	}
	return EvaluateRecommendations(graph, project, Assess(graph, project, "all", nil, policy.Match), "all", evidence, policy).Plan
}

// Which release of a new package the package manager takes is not known. So such a package never makes a set or a plan
// refuse anything, and a doubt is said only where it concerns the plan.
func TestWhatTheRunDoesNotKnowOfANewPackage(t *testing.T) {
	type names = map[string]string
	type releases = map[string]map[string]Release
	const v = "^1.0"
	hidden := at(names{"z": v}, nil)
	hidden.DependencyReason = "metadata_unavailable"
	a, z, none := names{"a": "1.4.0"}, names{"a": "1.4.0", "z": "1.4.0"}, map[string]Release{"1.0.0": release(nil)}
	for name, tc := range map[string]struct {
		madeUp
		covered, follow, doubt string
	}{
		"a lower release of the new package fits": {madeUp{names: []string{"a", "b", "c"}, declared: names{"b": v, "c": v}, below: names{"a": "1.3.0", "c": "1.2.0"}, releases: releases{
			"a": {"1.0.0": release(nil), "1.4.0": at(names{"x": "~1.1"}, nil)}, "b": {"1.0.0": at(names{"a": v}, nil)},
			"c": {"1.0.0": at(names{"a": v}, nil), "1.3.0": at(names{"a": v}, nil)}, "x": {"1.1.0": release(nil), "1.2.0": at(names{"c": ">=1.4"}, nil)}}}, "a c", "", ""},
		"what follows is fixed beside a need of today": {madeUp{names: []string{"a", "b", "d"}, declared: names{"a": v, "d": v}, below: names{"a": "1.4.0", "b": "1.4.0"}, releases: releases{
			"a": {"1.0.0": at(names{"b": v}, nil), "1.4.0": at(names{"b": "^1.4"}, nil)}, "b": {"1.0.0": release(nil), "1.4.0": release(nil)},
			"d": {"1.0.0": at(names{"composer-runtime-api": "^2.0"}, nil)}}}, "a b", "", ""},
		"what follows is fixed and brings a package that was not read": {madeUp{names: []string{"a", "b"}, declared: names{"a": v}, below: names{"a": "1.4.0", "b": "1.4.0"}, releases: releases{
			"a": {"1.0.0": at(names{"b": v}, nil), "1.4.0": at(names{"b": "^1.4"}, nil)}, "b": {"1.0.0": release(nil), "1.4.0": at(names{"new": v}, nil)}}}, "a b", "", ""},
		"a package that was not read cannot bring anything back": {madeUp{names: []string{"a"}, declared: names{"a": v}, below: a, releases: releases{
			"a": {"1.0.0": release(nil), "1.4.0": at(names{"new": v}, nil)}}}, "a", "", ""},
		"what follows brings a package that was not read, and z is gone": {madeUp{names: []string{"a", "f", "z"}, declared: names{"a": v}, below: z, releases: releases{
			"a": {"1.0.0": at(names{"f": v, "z": v}, nil), "1.4.0": at(names{"f": ">=1.1"}, nil)},
			"f": {"1.0.0": release(nil), "1.4.0": at(names{"new": v}, nil), "2.0.0": release(nil)}, "z": none}},
			"a z", "a: f 1.4.0", "a new " + projectionIncomplete},
		"the plan holds because a package that follows needs b no more": {madeUp{names: []string{"a", "b", "c"}, declared: names{"a": v, "c": v}, below: names{"a": "1.1.0", "b": "1.2.0"}, releases: releases{
			"a": {"1.0.0": at(names{"b": v}, nil), "1.1.0": release(nil)}, "b": {"1.0.0": release(nil), "1.2.0": at(names{"a": "^1.3"}, nil)},
			"c": {"1.0.0": at(names{"b": v}, nil), "1.3.0": release(nil)}}}, "a b", "b: c 1.3.0", ""},
		"what follows has no release whose needs were read": {madeUp{names: []string{"a", "f", "z"}, declared: names{"a": v}, below: z, releases: releases{
			"a": {"1.0.0": at(names{"f": v, "z": v}, nil), "1.4.0": at(names{"f": "^1.1"}, nil)}, "f": {"1.0.0": release(nil), "1.4.0": hidden}, "z": none}},
			"a z", "a: f ", "a f " + ReasonCanBeRefused + ": a 1.4.0 refuses f 1.0.0, and Audit could not check every version of f"},
	} {
		plan := tc.plan(composerPolicy())
		doubts := []string{}
		for _, u := range plan.Unconfirmed {
			doubts = append(doubts, strings.TrimSuffix(u.Location+" "+u.Package+" "+u.Reason+": "+u.Refuses, ": "))
		}
		if covered, doubt := strings.Join(plan.Covered, " "), strings.Join(doubts, ", "); covered != tc.covered || following(plan) != tc.follow || doubt != tc.doubt {
			t.Errorf("%s: covered %q, follow %q, doubt %q; moves %q, open %+v", name, covered, following(plan), doubt, targets(plan), plan.Remaining)
		}
	}
}

// The search for a project in which every claim is met ends at its limit, however large the project is. What it did
// not find out by then is not said.
func TestTheSearchEndsAtItsLimit(t *testing.T) {
	defer func(visits int) { togetherVisits = visits }(togetherVisits)
	type names = map[string]string
	// a and f cannot be solved. run counts how often a version is compared with a range.
	p := madeUp{names: []string{"a", "f"}, declared: names{"a": "^1.0"}, below: names{"a": "1.4.0"}, releases: map[string]map[string]Release{
		"a": {"1.0.0": at(names{"f": "^1.0"}, nil), "1.4.0": at(names{"f": "^1.4"}, nil)},
		"f": {"1.0.0": release(nil), "1.4.0": at(names{"a": "^2.0"}, nil)}}}
	run := func(visits int, want string) (compared int) {
		togetherVisits = visits
		policy := composerPolicy()
		match := policy.Match
		policy.Match = func(version, selector string) (bool, bool) {
			compared++
			return match(version, selector)
		}
		if doubts := p.plan(policy).Unconfirmed; len(doubts) == 0 || doubts[0].Refuses != want {
			t.Errorf("%d visits: %+v, want %q", visits, doubts, want)
		}
		return compared
	}
	run(0, "a 1.4.0 refuses f 1.0.0, and Audit could not check every version of f")
	run(50, "a 1.4.0 refuses f 1.0.0, and Audit found no version of f to go with the plan")

	p.below["f"] = "1.2.0"
	for i := range 20 { // Each one needs f too, so its other releases are tried.
		name := fmt.Sprintf("p%02d", i)
		p.names, p.declared[name], p.releases[name] = append(p.names, name), "^1.0", map[string]Release{}
		for minor := range 10 {
			p.releases[name][fmt.Sprintf("1.%d.0", minor)] = at(names{"f": "^1.0"}, nil)
		}
	}
	const both = "f 1.4.0 refuses a 1.4.0"
	if compared := run(50, both) - run(0, both); compared < 50*20 || compared > 50*40 { // The project has 22 claims.
		t.Errorf("%d comparisons for 50 visits", compared)
	}
}

// Two actions can move one package. It ends at one release.
func TestOnePackageHasOneRelease(t *testing.T) {
	policy := composerPolicy()
	plan := madeUp{names: []string{"a"}, declared: map[string]string{"a": "^1.0"}, below: map[string]string{"a": "1.2.0"},
		releases: map[string]map[string]Release{"a": {"1.0.0": release(nil), "1.4.0": release(nil)}}}.plan(policy)
	search := &together{coordinatedSearch: &coordinatedSearch{candidateSearch: &candidateSearch{policy: &policy, snapshots: map[string]ReleaseSnapshot{},
		graph: indexGraph(Graph{Nodes: map[string]Node{"a": {Name: "a", Version: "1.0.0"}}})}}, read: map[string][]claim{}}
	first, second := plan.Actions[0], plan.Actions[0]
	second.Target = "1.2.0"
	plan.Actions = []PlanAction{first, second}
	search.at = map[string]string{"a": "1.4.0"}
	search.finish(plan, nil)
	if targets(plan) != "a 1.4.0, a 1.4.0" {
		t.Errorf("moves %q", targets(plan))
	}
}

// Whatever a plan says, a count of its own agrees: a fixed package is gone or at a version with the fix, and two
// packages that do not go together at the end are named.
func TestTheEndOfRandomPlans(t *testing.T) {
	moved := 0
	for seed := range 1000 {
		p := makeUp(rand.New(rand.NewSource(int64(seed))))
		plan := p.plan(composerPolicy())
		if plan == nil {
			continue
		}
		versions := map[string]string{}
		for _, name := range p.names {
			versions[name] = "1.0.0"
		}
		planned := map[string]bool{}
		for _, a := range plan.Actions {
			if a.Target != "" {
				versions[a.Package], planned[a.Package] = a.Target, true
			}
		}
		for _, a := range plan.Actions {
			for _, f := range a.Follows {
				moved++
				if f.Target != "" {
					versions[f.Package] = f.Target
				}
				if planned[f.Package] {
					t.Errorf("seed %d: %s is planned and follows", seed, f.Package)
				}
			}
		}
		there := p.there(versions)
		text := fmt.Sprintf("seed %d: ends at %v, covered %v", seed, versions, plan.Covered)
		for name, fixed := range p.below {
			affected := there[name] && model.CompareComposerVersions(versions[name], fixed) < 0
			if slices.Contains(plan.Covered, name) == affected {
				t.Errorf("%s: %s is affected: %v", text, name, affected)
			}
		}
		for _, pair := range p.broken(versions, there) {
			said := func(u PlanUnconfirmed) bool {
				return u.Reason == ReasonCanBeRefused && strings.Contains(u.Refuses, pair[0]+" ") && strings.Contains(u.Refuses, " "+pair[1]+" ")
			}
			if !slices.ContainsFunc(plan.Unconfirmed, said) {
				t.Errorf("%s: %v do not go together and nothing says it", text, pair)
			}
		}
	}
	if moved < 50 {
		t.Errorf("%d packages follow: the projects show too little", moved)
	}
}

// An abandoned package has a fix like any other one, where the flag covers all its releases.
func TestFixOfAnAbandonedPackage(t *testing.T) {
	yes := true
	abandoned := release(nil)
	abandoned.Deprecated = &yes
	for npm, want := range map[bool]string{false: "upgrade-blocked 1.4.0 affected_release:GHSA-new", true: "replace  no_clearing_release_deprecated"} {
		policy := composerPolicy()
		policy.NPM = npm
		p := madeUp{names: []string{"acme/a"}, declared: map[string]string{"acme/a": "^1.0"}, below: map[string]string{"acme/a": "1.2.0"},
			releases: map[string]map[string]Release{"acme/a": {"1.0.0": abandoned, "1.2.0": abandoned, "1.4.0": abandoned}}}
		p.advisories = []PackageAdvisory{{ID: "GHSA-new", Affected: []model.OSVAffected{{Ecosystem: "Packagist", Package: "acme/a",
			Ranges: []model.OSVRange{{Type: "ECOSYSTEM", Events: []model.OSVRangeEvent{{Introduced: "1.2.0"}}}}}}}}
		step := p.plan(policy).Remaining[0].NextSteps[0]
		if got := step.Action + " " + step.Target + " " + step.Reason; got != want {
			t.Errorf("npm %v: %q, want %q", npm, got, want)
		}
	}
}
