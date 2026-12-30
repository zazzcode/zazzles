package facts

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// flat is a project of a package manager that installs one version of each package. Every package is
// declared and at 1.0.0. bad are the packages that are affected below 1.4.0.
type flat struct {
	names    []string
	bad      []string
	declared map[string]string             // the range of a declaration, "^1.0" where it is not here
	under    map[string]string             // the package that needs it, for one that is not declared
	releases map[string]map[string]Release // the newer releases by package and version
}

// at is a release that needs and that refuses the packages given.
func at(needs, refuses map[string]string) Release {
	r := release(needs)
	r.Conflicts = refuses
	return r
}

func (f flat) plan(t *testing.T, policy VersionPolicy) (*ConsolidatedPlan, ProjectCandidates) {
	t.Helper()
	graph := Graph{Nodes: map[string]Node{}}
	evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{}}
	project := model.Project{Dir: ".", Ecosystem: "php", Status: "audited"}
	for _, name := range f.names {
		graph.Nodes[name] = Node{Location: name, Name: name, Version: "1.0.0", Public: true, Ecosystem: "composer"}
		text := f.declared[name]
		if text == "" {
			text = "^1.0"
		}
		edge := Edge{Manifest: "composer.json", To: name, Name: name, Range: text, Kind: "prod"}
		if parent := f.under[name]; parent != "" {
			edge.Manifest, edge.From = "", parent
		}
		graph.Edges = append(graph.Edges, edge)
		releases := map[string]Release{"1.0.0": release(nil)}
		for version, r := range f.releases[name] {
			releases[version] = r
		}
		evidence.packages[name] = available(releases)
	}
	for _, name := range f.bad {
		project.Libraries = append(project.Libraries, flaggedProject(name, "1.0.0", "<1.4.0").Libraries...)
	}
	result := EvaluateRecommendations(graph, project, Assess(graph, project, "all", nil, policy.Match), "all", evidence, policy)
	return result.Plan, result
}

func targets(plan *ConsolidatedPlan) string {
	var out []string
	for _, a := range plan.Actions {
		if a.Target != "" {
			out = append(out, strings.TrimPrefix(a.Package, "acme/")+" "+a.Target)
		}
	}
	slices.Sort(out)
	return strings.Join(out, ", ")
}

func open(plan *ConsolidatedPlan) string {
	var out []string
	for _, c := range plan.Remaining {
		out = append(out, strings.TrimPrefix(c.Name, "acme/"))
	}
	return strings.Join(out, ", ")
}

// Each fixed release refuses what is installed beside it. Together they fit.
func TestPackagesThatRefuseEachOtherMoveTogether(t *testing.T) {
	type releases = map[string]map[string]Release
	below := func(version string, names ...string) map[string]string {
		out := map[string]string{}
		for _, name := range names {
			out["acme/"+name] = "<" + version
		}
		return out
	}
	for name, tc := range map[string]struct {
		flat
		moves, stays string
		joint        int
	}{
		"both ways": {flat{names: []string{"acme/core", "acme/codec"}, bad: []string{"acme/core", "acme/codec"}, releases: releases{
			"acme/core":  {"1.4.0": at(nil, below("1.4.0", "codec"))},
			"acme/codec": {"1.4.0": at(nil, below("1.4.0", "core"))},
		}}, "codec 1.4.0, core 1.4.0", "", 1},
		"with one that has no advisory": {flat{names: []string{"acme/core", "acme/shell"}, bad: []string{"acme/core"}, releases: releases{
			"acme/core":  {"1.4.0": at(nil, below("1.2.0", "shell"))},
			"acme/shell": {"1.1.0": release(nil), "1.2.0": release(nil), "1.3.0": release(nil)},
		}}, "core 1.4.0, shell 1.3.0", "", 1},
		"through a third one": {flat{names: []string{"acme/core", "acme/codec", "acme/shell"}, bad: []string{"acme/core"}, releases: releases{
			"acme/core":  {"1.4.0": at(nil, below("1.2.0", "codec"))},
			"acme/codec": {"1.2.0": at(map[string]string{"acme/shell": "^1.3"}, nil)},
			"acme/shell": {"1.3.0": release(nil)},
		}}, "codec 1.2.0, core 1.4.0, shell 1.3.0", "", 1},
		"a lower release fits where the highest does not": {flat{names: []string{"acme/core", "acme/shell"}, bad: []string{"acme/core"}, releases: releases{
			"acme/core":  {"1.4.0": at(nil, below("1.2.0", "shell")), "1.5.0": at(nil, below("1.9.0", "shell"))},
			"acme/shell": {"1.2.0": release(nil)},
		}}, "core 1.4.0, shell 1.2.0", "", 1},
		"the one in the way has no release that fits": {flat{names: []string{"acme/core", "acme/shell"}, bad: []string{"acme/core"}, releases: releases{
			"acme/core":  {"1.4.0": at(nil, below("1.2.0", "shell"))},
			"acme/shell": {"1.1.0": release(nil)},
		}}, "", "core", 0},
		"its release refuses the fixed one": {flat{names: []string{"acme/core", "acme/shell"}, bad: []string{"acme/core"}, releases: releases{
			"acme/core":  {"1.4.0": at(nil, below("1.2.0", "shell"))},
			"acme/shell": {"1.2.0": at(nil, map[string]string{"acme/core": ">=1.4.0"})},
		}}, "", "core", 0},
		"a declaration keeps the one in the way": {flat{names: []string{"acme/core", "acme/shell"}, bad: []string{"acme/core"},
			declared: map[string]string{"acme/shell": "1.0.*"}, releases: releases{
				"acme/core":  {"1.4.0": at(nil, below("1.2.0", "shell"))},
				"acme/shell": {"1.2.0": release(nil)},
			}}, "", "core", 0},
		"only another major version of it would fit": {flat{names: []string{"acme/core", "acme/shell"}, bad: []string{"acme/core"},
			declared: map[string]string{"acme/shell": ">=1.0"}, releases: releases{
				"acme/core":  {"1.4.0": at(nil, below("2.0.0", "shell"))},
				"acme/shell": {"2.0.0": release(nil)},
			}}, "", "core", 0},
	} {
		t.Run(name, func(t *testing.T) {
			plan, result := tc.plan(t, composerPolicy())
			if got := targets(plan); got != tc.moves {
				t.Errorf("moves %q, want %q", got, tc.moves)
			}
			if got := open(plan); got != tc.stays {
				t.Errorf("stays open %q, want %q", got, tc.stays)
			}
			if len(plan.Joint) != tc.joint || len(plan.Covered)+len(plan.Remaining) != len(tc.bad) {
				t.Errorf("joint %v, covered %v, remaining %v", plan.Joint, plan.Covered, plan.Remaining)
			}
			for _, id := range plan.Joint {
				i := slices.IndexFunc(result.Joint, func(j JointRecommendation) bool { return j.ID == id })
				if i < 0 || result.Joint[i].Origin != originConflict || len(result.Joint[i].Controllers) != len(plan.Actions) {
					t.Fatalf("joint %+v", result.Joint)
				}
				for _, a := range plan.Actions {
					if a.Joint != id || !slices.Contains(a.Recommendations, id) {
						t.Errorf("action %+v is not of %s", a, id)
					}
				}
			}
		})
	}
}

// A package that the plan moves already is no longer in the way. It belongs to the set, at the version
// that the plan has, and a package that is not in the way does not.
func TestTogetherWithThePlan(t *testing.T) {
	f := flat{names: []string{"acme/core", "acme/other", "acme/shell"}, bad: []string{"acme/core", "acme/other", "acme/shell"},
		releases: map[string]map[string]Release{
			"acme/core":  {"1.4.0": at(nil, map[string]string{"acme/shell": "<1.4.0"})},
			"acme/shell": {"1.4.0": release(nil)},
			"acme/other": {"1.4.0": release(nil)},
		}}
	plan, _ := f.plan(t, composerPolicy())
	if targets(plan) != "core 1.4.0, other 1.4.0, shell 1.4.0" || open(plan) != "" {
		t.Fatalf("moves %q, stays open %q", targets(plan), open(plan))
	}
	for _, a := range plan.Actions {
		if (a.Joint != "") != (a.Package != "acme/other") {
			t.Errorf("%s: joint %q", a.Package, a.Joint)
		}
	}

	// Where several versions of a package can stand beside each other, the pass does nothing.
	npm := composerPolicy()
	npm.NPM = true
	if plan, _ := f.plan(t, npm); open(plan) != "core" {
		t.Errorf("npm: stays open %q", open(plan))
	}
	// Out of tries, the copy stays open.
	defer func(visits int) { togetherVisits = visits }(togetherVisits)
	togetherVisits = 0
	if plan, _ := f.plan(t, composerPolicy()); open(plan) != "core" || targets(plan) != "other 1.4.0, shell 1.4.0" {
		t.Errorf("no tries: moves %q, stays open %q", targets(plan), open(plan))
	}
}

// A fix that nothing stands in the way of is in the plan, also when the search from its declaration did
// not follow what the fixed release needs. It is a move of its own.
func TestFixWithNothingInTheWayIsPlanned(t *testing.T) {
	needs := map[string]string{"acme/parser": "^1.0"}
	f := flat{names: []string{"acme/kit", "acme/crawler", "acme/parser"}, bad: []string{"acme/crawler", "acme/parser"},
		under: map[string]string{"acme/crawler": "acme/kit", "acme/parser": "acme/crawler"},
		releases: map[string]map[string]Release{
			"acme/kit":     {"1.0.0": at(map[string]string{"acme/crawler": "^1.0"}, nil)},
			"acme/crawler": {"1.0.0": at(needs, nil), "1.4.0": at(needs, nil)},
			"acme/parser":  {"1.4.0": release(nil)},
		}}
	plan, _ := f.plan(t, composerPolicy())
	if targets(plan) != "crawler 1.4.0, parser 1.4.0" || open(plan) != "" || len(plan.Joint) != 0 || len(plan.Covered) != 2 {
		t.Fatalf("moves %q, stays open %q, joint %v", targets(plan), open(plan), plan.Joint)
	}
	for _, a := range plan.Actions {
		if a.Joint != "" || a.Target != "" && len(a.Recommendations) == 0 {
			t.Errorf("%+v", a)
		}
	}
}

// What the installed release needs too is met today, where a lockfile shows it.
func TestRequirementOfToday(t *testing.T) {
	needing := func(text string) Release {
		r := release(nil)
		r.Engines = map[string]string{"ext-acme": text}
		return r
	}
	for name, tc := range map[string]struct {
		today Release
		npm   bool
		stays string
	}{
		"the same":               {needing(">=2.1"), false, ""},
		"another one":            {needing(">=2.0"), false, "core"},
		"none":                   {release(nil), false, "core"},
		"the lock shows nothing": {needing(">=2.1"), true, "core"},
	} {
		policy := composerPolicy()
		policy.NPM = tc.npm
		f := flat{names: []string{"acme/core"}, bad: []string{"acme/core"},
			releases: map[string]map[string]Release{"acme/core": {"1.0.0": tc.today, "1.4.0": needing(">=2.1")}}}
		if plan, _ := f.plan(t, policy); open(plan) != tc.stays {
			t.Errorf("%s: stays open %q, want %q", name, open(plan), tc.stays)
		}
	}
}
