package facts

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// againShape is a small project whose plan can bring an affected version back. Keys of locked
// are names; an edge is "from>to selector", without from for a declaration; affected holds
// "name selector" of the affected versions.
type againShape struct {
	locked   map[string]string
	edges    []string
	affected []string
	releases map[string]Release
}

func (r againShape) at(ecosystem, name string) string {
	if ecosystem == "npm" {
		return "node_modules/" + name
	}
	return name + "@" + r.locked[name]
}

func (r againShape) plan(t *testing.T, ecosystem string) *ConsolidatedPlan {
	t.Helper()
	graph := Graph{Nodes: map[string]Node{}}
	for name, version := range r.locked {
		location := r.at(ecosystem, name)
		graph.Nodes[location] = Node{Location: location, Name: name, Version: version, Public: true, Ecosystem: ecosystem}
	}
	for _, line := range r.edges {
		from, rest, _ := strings.Cut(line, ">")
		to, selector, _ := strings.Cut(rest, " ")
		edge := Edge{Manifest: "package.json", To: r.at(ecosystem, to), Name: to, Range: selector, Kind: "prod"}
		if from != "" {
			edge.Manifest, edge.From = "", r.at(ecosystem, from)
		}
		graph.Edges = append(graph.Edges, edge)
	}
	evidence := newProjectionEvidence(map[string]ReleaseSnapshot{})
	for id, release := range r.releases {
		name, version, _ := strings.Cut(id, "@")
		setRelease(evidence, name, version, release)
	}
	project := model.Project{Dir: ".", Ecosystem: ecosystem, Status: "audited"}
	for _, line := range r.affected {
		name, affected, _ := strings.Cut(line, " ")
		project.Libraries = append(project.Libraries, flaggedProject(name, r.locked[name], affected).Libraries...)
	}
	return evaluateProjection(graph, project, evidence, projectionPolicy()).Plan
}

// dropAndTake is a project in which one upgrade drops mid, and with it the affected child, and
// the upgrade of host depends on hostNeeds.
func dropAndTake(hostNeeds Release, more map[string]Release) againShape {
	shape := againShape{
		locked:   map[string]string{"parent": "1.0.0", "mid": "1.0.0", "child": "1.0.0", "host": "1.0.0"},
		edges:    []string{">parent 1.0.0", ">host 1.0.0", "parent>mid 1.0.0", "mid>child 1.0.0"},
		affected: []string{"child <=1.0.0", "host <=1.0.0"},
		releases: map[string]Release{"parent@1.0.0": deps("mid", "1.0.0"), "parent@1.0.1": deps(), "mid@1.0.0": deps("child", "1.0.0"),
			"child@1.0.0": deps(), "child@1.0.1": deps(), "host@1.0.0": deps(), "host@1.0.1": hostNeeds},
	}
	for id, release := range more {
		shape.releases[id] = release
	}
	return shape
}

// A copy is cleared only when nothing the plan installs selects its affected version again.
func TestPlanSelectsAffectedVersionAgain(t *testing.T) {
	cases := map[string]struct {
		shape againShape
		back  string // the copy that comes back, "" for none
		stop  string // the package the check stops at, "" for none
	}{
		"the target needs a package that needs the old version": {back: "alpha", shape: againShape{
			locked: map[string]string{"alpha": "1.0.0"}, edges: []string{">alpha 1.0.0"}, affected: []string{"alpha <=1.9.9"},
			releases: map[string]Release{"alpha@1.0.0": deps(), "alpha@2.0.0": deps("compat", "^1.0.0"), "compat@1.0.0": deps("alpha", "^1.0.0")}}},
		"the target needs a package that takes the new version": {shape: againShape{
			locked: map[string]string{"alpha": "1.0.0"}, edges: []string{">alpha 1.0.0"}, affected: []string{"alpha <=1.9.9"},
			releases: map[string]Release{"alpha@1.0.0": deps(), "alpha@2.0.0": deps("compat", "^1.0.0"), "compat@1.0.0": deps("alpha", "^2.0.0")}}},
		"the target needs a package whose metadata is missing": {stop: "compat", shape: againShape{
			locked: map[string]string{"alpha": "1.0.0"}, edges: []string{">alpha 1.0.0"}, affected: []string{"alpha <=1.9.9"},
			releases: map[string]Release{"alpha@1.0.0": deps(), "alpha@2.0.0": deps("compat", "^1.0.0")}}},
		"another upgrade takes the dropped package that holds it": {back: "child", shape: dropAndTake(deps("mid", "^1.0.0"), nil)},
		"another upgrade takes it in one order of the changes only": {back: "child",
			shape: dropAndTake(deps("mid", "^1.0.0"), map[string]Release{"mid@1.1.0": deps()})},
		"another upgrade takes a later release without it": {
			shape: dropAndTake(deps("mid", "^2.0.0"), map[string]Release{"mid@2.0.0": deps()})},
		"another upgrade needs a new package that needs it": {back: "child",
			shape: dropAndTake(deps("fresh", "^1.0.0"), map[string]Release{"fresh@1.0.0": deps("child", "1.0.0")})},
		"another upgrade needs a new package that reuses it from the lock": {back: "child",
			shape: dropAndTake(deps("fresh", "^1.0.0"), map[string]Release{"fresh@1.0.0": deps("child", "^1.0.0")})},
		"another upgrade needs a new package that needs the fix": {
			shape: dropAndTake(deps("fresh", "^1.0.0"), map[string]Release{"fresh@1.0.0": deps("child", "1.0.1")})},
	}
	for name, c := range cases {
		for _, ecosystem := range []string{"npm", "pnpm", "yarn"} {
			t.Run(name+"/"+ecosystem, func(t *testing.T) {
				plan := c.shape.plan(t, ecosystem)
				for _, line := range c.shape.affected {
					name, _, _ := strings.Cut(line, " ")
					location := c.shape.at(ecosystem, name)
					if covered := slices.Contains(plan.Covered, location); covered == (name == c.back) {
						t.Errorf("%s covered = %v: covered %v, remaining %+v", name, covered, plan.Covered, plan.Remaining)
					}
				}
				if c.back != "" {
					entry, ok := copyEntry(plan.Remaining, c.shape.at(ecosystem, c.back))
					if !ok || entry.Reason != ReasonSelectedAgain || !slices.ContainsFunc(plan.Reconciled, func(r PlanReconciliation) bool {
						return r.Location == entry.Location && r.Change == "uncovered" && r.Reason == ReasonSelectedAgain && len(r.Recommendations) != 0
					}) {
						t.Errorf("remaining %+v, reconciled %+v", plan.Remaining, plan.Reconciled)
					}
				}
				stop := ""
				for _, u := range plan.Unconfirmed {
					stop += u.Package
					if u.Reason != projectionIncomplete || len(u.Recommendations) == 0 {
						t.Errorf("unconfirmed %+v", u)
					}
				}
				if stop != c.stop {
					t.Errorf("unconfirmed %+v, want a stop at %q", plan.Unconfirmed, c.stop)
				}
			})
		}
	}
}
