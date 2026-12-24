package facts

import (
	"cmp"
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

func peers(name, selector string) Release {
	release := deps()
	release.PeerDependencies = map[string]string{name: selector}
	return release
}

func optionalPeer(name, selector string) Release {
	release := peers(name, selector)
	release.OptionalPeers = []string{name}
	return release
}

// A copy is cleared only when nothing the plan installs selects its affected version again.
func TestPlanSelectsAffectedVersionAgain(t *testing.T) {
	cases := map[string]struct {
		shape againShape
		back  string // the copy that comes back, "" for none
		// version is what comes back, 1.0.0 when empty.
		version string
		stop    string // the package the check stops at, "" for none
		doubt   string // the copy that can stay at its old version, "" for none
		// yarnKeeps marks a copy that Yarn clears without doubt, which installs no missing peer
		// and reuses a locked copy only for a range the lockfile has.
		yarnKeeps bool
		// pnpmDoubt marks a copy that only a peer brings back: pnpm can take it from elsewhere.
		pnpmDoubt bool
	}{
		"the target needs a package that needs the old version": {back: "alpha", shape: againShape{
			locked: map[string]string{"alpha": "1.0.0"}, edges: []string{">alpha 1.0.0"}, affected: []string{"alpha <=1.9.9"},
			releases: map[string]Release{"alpha@1.0.0": deps(), "alpha@2.0.0": deps("compat", "^1.0.0"), "compat@1.0.0": deps("alpha", "^1.0.0")}}},
		"the target needs a package that needs another affected version": {back: "alpha", version: "1.5.0", shape: againShape{
			locked: map[string]string{"alpha": "1.0.0"}, edges: []string{">alpha 1.0.0"}, affected: []string{"alpha <=1.9.9"},
			releases: map[string]Release{"alpha@1.0.0": deps(), "alpha@1.5.0": deps(), "alpha@2.0.0": deps("compat", "^1.0.0"), "compat@1.0.0": deps("alpha", "1.5.0")}}},
		"the target needs a package that takes the new version": {shape: againShape{
			locked: map[string]string{"alpha": "1.0.0"}, edges: []string{">alpha 1.0.0"}, affected: []string{"alpha <=1.9.9"},
			releases: map[string]Release{"alpha@1.0.0": deps(), "alpha@2.0.0": deps("compat", "^1.0.0"), "compat@1.0.0": deps("alpha", "^2.0.0")}}},
		"the target needs a package whose metadata is missing": {stop: "compat", shape: againShape{
			locked: map[string]string{"alpha": "1.0.0"}, edges: []string{">alpha 1.0.0"}, affected: []string{"alpha <=1.9.9"},
			releases: map[string]Release{"alpha@1.0.0": deps(), "alpha@2.0.0": deps("compat", "^1.0.0")}}},
		"another upgrade takes the dropped package that holds it": {back: "child", shape: dropAndTake(deps("mid", "^1.0.0"), nil)},
		"another upgrade takes it in one order of the changes only": {doubt: "child", yarnKeeps: true,
			shape: dropAndTake(deps("mid", "^1.0.0"), map[string]Release{"mid@1.1.0": deps()})},
		"another upgrade takes a later release without it": {
			shape: dropAndTake(deps("mid", "^2.0.0"), map[string]Release{"mid@2.0.0": deps()})},
		"another upgrade needs a new package that needs it": {back: "child",
			shape: dropAndTake(deps("fresh", "^1.0.0"), map[string]Release{"fresh@1.0.0": deps("child", "1.0.0")})},
		"another upgrade needs a new package that reuses it from the lock": {doubt: "child", yarnKeeps: true,
			shape: dropAndTake(deps("fresh", "^1.0.0"), map[string]Release{"fresh@1.0.0": deps("child", "^1.0.0")})},
		"another upgrade needs a new package with the peer that is the old version": {back: "child", yarnKeeps: true, pnpmDoubt: true,
			shape: dropAndTake(deps("fresh", "^1.0.0"), map[string]Release{"fresh@1.0.0": peers("child", "1.0.0")})},
		"another upgrade needs a new package with an optional peer": {
			shape: dropAndTake(deps("fresh", "^1.0.0"), map[string]Release{"fresh@1.0.0": optionalPeer("child", "1.0.0")})},
		"another upgrade needs a new package that needs the fix": {
			shape: dropAndTake(deps("fresh", "^1.0.0"), map[string]Release{"fresh@1.0.0": deps("child", "1.0.1")})},
	}
	for name, c := range cases {
		for _, ecosystem := range []string{"npm", "pnpm", "yarn"} {
			t.Run(name+"/"+ecosystem, func(t *testing.T) {
				if c.yarnKeeps && ecosystem == "yarn" {
					c.back, c.doubt = "", ""
				}
				if c.pnpmDoubt && ecosystem == "pnpm" {
					c.back, c.doubt = "", c.back
				}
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
					if !ok || entry.Reason != ReasonSelectedAgain || entry.Target != cmp.Or(c.version, "1.0.0") || !slices.ContainsFunc(plan.Reconciled, func(r PlanReconciliation) bool {
						return r.Location == entry.Location && r.Change == "uncovered" && r.Reason == ReasonSelectedAgain && len(r.Recommendations) != 0
					}) {
						t.Errorf("remaining %+v, reconciled %+v", plan.Remaining, plan.Reconciled)
					}
				}
				stop, doubt := "", ""
				for _, u := range plan.Unconfirmed {
					switch {
					case u.Reason == ReasonAffectedMayRemain && u.Copy == c.shape.at(ecosystem, u.Package):
						doubt += u.Package
					case u.Reason == projectionIncomplete && u.Copy == "":
						stop += u.Package
					default:
						t.Errorf("unconfirmed %+v", u)
					}
					if len(u.Recommendations) == 0 {
						t.Errorf("unconfirmed without a recommendation: %+v", u)
					}
				}
				if stop != c.stop || doubt != c.doubt {
					t.Errorf("unconfirmed %+v, want a stop at %q and a doubt about %q", plan.Unconfirmed, c.stop, c.doubt)
				}
			})
		}
	}
}

// Which locked copy a new package reuses depends on where the copies are: npm takes the nearest
// one above the dependent, pnpm any. Only a copy that returns whatever the order of the upgrades
// loses its clear; one that can stay by the order keeps it, with a doubt. The results are those of
// real installs from a local registry.
func TestPlanSelectsAgainByPlacement(t *testing.T) {
	const n = "node_modules/"
	cases := map[string]struct {
		ecosystem, childAffected string
		nodes, edges             []string // "location=name@version"; "from>to selector", without from for a declaration
		releases                 map[string]Release
		override                 bool // a root override child: ^1.0.0
		covered                  []string
		doubt                    []string // copies that can stay or come back; "" for a release whose metadata was not read
	}{
		"npm does not reach a copy nested elsewhere that stays": {ecosystem: "npm", childAffected: "<=1.0.0",
			nodes:    []string{n + "child=child@1.0.0", n + "keep=keep@1.0.0", n + "keep/node_modules/child=child@1.2.0"},
			edges:    []string{n + "parent>" + n + "child 1.0.0", ">" + n + "keep 1.0.0", n + "keep>" + n + "keep/node_modules/child 1.2.0"},
			releases: map[string]Release{"host@1.0.1": deps("fresh", "^1.0.0"), "fresh@1.0.0": deps("child", "^1.0.0"), "keep@1.0.0": deps("child", "1.2.0")},
			covered:  []string{n + "child", n + "host"}, doubt: []string{n + "child"}},
		"npm does not reuse a dropped copy nested elsewhere": {ecosystem: "npm", childAffected: "<=1.0.0",
			nodes:    []string{n + "parent/node_modules/child=child@1.0.0", n + "child=child@2.0.0"},
			edges:    []string{n + "parent>" + n + "parent/node_modules/child 1.0.0", ">" + n + "child 2.0.0"},
			releases: map[string]Release{"host@1.0.1": deps("child", "^1.0.0"), "child@1.0.1": deps(), "child@2.0.0": deps()},
			covered:  []string{n + "host", n + "parent/node_modules/child"}},
		"only the version that returns is left": {ecosystem: "pnpm", childAffected: "1.0.0 || 2.0.0",
			nodes:    []string{"child@1.0.0=child@1.0.0", "child@2.0.0=child@2.0.0"},
			edges:    []string{"parent>child@1.0.0 1.0.0", ">child@2.0.0 ^2.0.0"},
			releases: map[string]Release{"host@1.0.1": deps("fresh", "1.0.0"), "fresh@1.0.0": deps("child", "1.0.0"), "child@2.0.0": deps(), "child@2.0.1": deps()},
			covered:  []string{"child@2.0.0", "host"}},
		"npm can keep the old version for a range that excludes the new one": {ecosystem: "npm", childAffected: "<=1.0.0",
			nodes:    []string{n + "child=child@1.0.0"},
			edges:    []string{n + "parent>" + n + "child 1.0.0"},
			releases: map[string]Release{"parent@1.0.1": deps("child", "^2.0.0"), "host@1.0.1": deps("child", "^1.0.0"), "child@2.0.0": deps()},
			covered:  []string{n + "child", n + "host"}, doubt: []string{n + "child"}},
		"npm moves the old version for a range that admits the new one": {ecosystem: "npm", childAffected: "<=1.0.0",
			nodes:    []string{n + "child=child@1.0.0"},
			edges:    []string{n + "parent>" + n + "child 1.0.0"},
			releases: map[string]Release{"parent@1.0.1": deps("child", "^1.2.0"), "host@1.0.1": deps("child", "^1.0.0")},
			covered:  []string{n + "child", n + "host"}},
		"pnpm can keep the old version for a range that admits it": {ecosystem: "pnpm", childAffected: "<=1.0.0",
			nodes:    []string{"child=child@1.0.0"},
			edges:    []string{"parent>child 1.0.0"},
			releases: map[string]Release{"parent@1.0.1": deps("child", "^1.2.0"), "host@1.0.1": deps("child", "^1.0.0")},
			covered:  []string{"child", "host"}, doubt: []string{"child"}},
		"pnpm can keep a replaced package that holds the old version": {ecosystem: "pnpm", childAffected: "<=1.0.0",
			nodes:    []string{"mid=mid@1.0.0", "child=child@1.0.0"},
			edges:    []string{"parent>mid 1.0.0", "mid>child 1.0.0"},
			releases: map[string]Release{"parent@1.0.0": deps("mid", "1.0.0"), "parent@1.0.1": deps("mid", "^1.1.0"), "mid@1.0.0": deps("child", "1.0.0"), "mid@1.1.0": deps(), "host@1.0.1": deps("mid", "^1.0.0")},
			covered:  []string{"child", "host"}, doubt: []string{"child"}},
		"npm can keep a replaced package for a range that excludes the new one": {ecosystem: "npm", childAffected: "<=1.0.0",
			nodes:    []string{n + "mid=mid@1.0.0", n + "child=child@1.0.0"},
			edges:    []string{n + "parent>" + n + "mid 1.0.0", n + "mid>" + n + "child 1.0.0"},
			releases: map[string]Release{"parent@1.0.0": deps("mid", "1.0.0"), "parent@1.0.1": deps("mid", "^1.1.0"), "mid@1.0.0": deps("child", "1.0.0"), "mid@1.0.1": deps(), "mid@1.1.0": deps(), "host@1.0.1": deps("mid", "~1.0.0")},
			covered:  []string{n + "child", n + "host"}, doubt: []string{n + "child"}},
		"pnpm can keep the old version of a declared package for a range that excludes the new one": {ecosystem: "pnpm", childAffected: "<=1.0.0",
			nodes:    []string{"child=child@1.0.0"},
			edges:    []string{">child 1.0.0"},
			releases: map[string]Release{"host@1.0.1": deps("child", "~1.0.0"), "child@1.0.5": deps(), "child@1.5.0": deps()},
			covered:  []string{"child", "host"}, doubt: []string{"child"}},
		"npm moves a declared package for every dependent": {ecosystem: "npm", childAffected: "<=1.0.0",
			nodes:    []string{n + "child=child@1.0.0"},
			edges:    []string{">" + n + "child 1.0.0"},
			releases: map[string]Release{"host@1.0.1": deps("child", "~1.0.0"), "child@1.0.5": deps(), "child@1.5.0": deps()},
			covered:  []string{n + "child", n + "host"}},
		"npm places a new package above the copy nested in its dependent": {ecosystem: "npm", childAffected: "<=1.0.0",
			nodes:    []string{n + "child=child@1.0.0", n + "host/node_modules/child=child@1.2.0"},
			edges:    []string{n + "parent>" + n + "child 1.0.0", n + "host>" + n + "host/node_modules/child 1.2.0"},
			releases: map[string]Release{"host@1.0.0": deps("child", "1.2.0"), "host@1.0.1": deps("child", "1.2.0", "fresh", "^1.0.0"), "fresh@1.0.0": deps("child", "^1.0.0")},
			covered:  []string{n + "child", n + "host"}, doubt: []string{n + "child"}},
		"pnpm gives a new package the copy its own upgrade installs": {ecosystem: "pnpm", childAffected: "<=1.0.0",
			nodes:    []string{"child=child@1.0.0"},
			edges:    []string{"host>child 1.0.0"},
			releases: map[string]Release{"host@1.0.0": deps("child", "1.0.0"), "host@1.0.1": deps("child", "^2.0.0", "wide", "^1.0.0"), "wide@1.0.0": deps("child", "^1.0.0 || ^2.0.0"), "child@2.0.0": deps()},
			covered:  []string{"child", "host"}, doubt: []string{"child"}},
		"npm gives a new peer the copy its own upgrade installs": {ecosystem: "npm", childAffected: "<=1.0.0",
			nodes:    []string{n + "child=child@1.0.0"},
			edges:    []string{n + "host>" + n + "child ^1.0.0"},
			releases: map[string]Release{"host@1.0.0": deps("child", "^1.0.0"), "host@1.0.1": deps("child", "^2.0.0", "plugin", "^1.0.0"), "plugin@1.0.0": peers("child", "^1.0.0 || ^2.0.0"), "child@2.0.0": deps()},
			covered:  []string{n + "child", n + "host"}, doubt: []string{n + "child"}},
		"npm installs a newer version for a peer that excludes the old one": {ecosystem: "npm", childAffected: "<=1.0.0",
			nodes:    []string{n + "child=child@1.0.0"},
			edges:    []string{n + "parent>" + n + "child 1.0.0"},
			releases: map[string]Release{"host@1.0.1": deps("fresh", "^1.0.0"), "fresh@1.0.0": peers("child", "^2.0.0"), "child@2.0.0": deps()},
			covered:  []string{n + "child", n + "host"}},
		"pnpm refreshes a declared package in every order": {ecosystem: "pnpm", childAffected: "<=1.0.0",
			nodes:    []string{"child=child@1.0.0"},
			edges:    []string{">child ^1.0.0"},
			releases: map[string]Release{"host@1.0.1": deps("child", "~1.0.0"), "child@1.0.5": deps(), "child@1.5.0": deps()},
			covered:  []string{"child", "host"}},
		"pnpm refreshes only after the upgrade that opens the range": {ecosystem: "pnpm", childAffected: "<=1.0.0",
			nodes:    []string{"child=child@1.0.0"},
			edges:    []string{"host>child 1.0.0"},
			releases: map[string]Release{"host@1.0.0": deps("child", "1.0.0"), "host@1.0.1": deps("bchild", "^1.0.0"), "bchild@1.0.0": deps("child", "^1.0.0"), "child@1.0.5": deps()},
			covered:  []string{"child", "host"}, doubt: []string{"child"}},
		"npm refreshes only after the upgrade that opens the range": {ecosystem: "npm", childAffected: "<=1.0.0",
			nodes:    []string{n + "child=child@1.0.0"},
			edges:    []string{n + "parent>" + n + "child 1.0.0"},
			releases: map[string]Release{"parent@1.0.1": deps("child", "^1.0.0"), "host@1.0.1": deps(), "child@1.0.5": deps()},
			covered:  []string{n + "child", n + "host"}, doubt: []string{n + "child"}},
		"npm shares the clean release another new package pins": {ecosystem: "npm", childAffected: "<=1.0.0",
			nodes:    []string{n + "child=child@1.0.0"},
			edges:    []string{n + "parent>" + n + "child 1.0.0"},
			releases: map[string]Release{"host@1.0.1": deps("fresh", "1.0.0", "other", "^1.0.0"), "other@1.0.0": deps("fresh", "^1.0.0 || ^2.0.0"), "fresh@1.0.0": deps(), "fresh@2.0.0": deps("child", "1.0.0")},
			covered:  []string{n + "child", n + "host"}, doubt: []string{n + "child"}},
		"a clean release fits beside the affected highest one": {ecosystem: "pnpm", childAffected: "<=1.0.0 || 1.5.0",
			nodes:    []string{"child=child@1.0.0"},
			edges:    []string{"parent>child 1.0.0"},
			releases: map[string]Release{"host@1.0.1": deps("fresh", "^1.0.0"), "fresh@1.0.0": deps("child", "^1.1.0"), "child@1.5.0": deps()},
			covered:  []string{"child", "host"}, doubt: []string{"child"}},
		"every release that fits brings the old version": {ecosystem: "npm", childAffected: "<=1.0.0",
			nodes:    []string{n + "child=child@1.0.0"},
			edges:    []string{n + "parent>" + n + "child 1.0.0"},
			releases: map[string]Release{"host@1.0.1": deps("fresh", "^1.0.0"), "fresh@1.0.0": deps("child", "1.0.0"), "fresh@1.1.0": deps("child", "1.0.0")},
			covered:  []string{n + "host"}},
		"npm refreshes before the upgrade that drops the old range": {ecosystem: "npm", childAffected: "<=1.0.0",
			nodes:    []string{n + "child=child@1.0.0", n + "keep=keep@1.0.0"},
			edges:    []string{n + "parent>" + n + "child 1.0.0", ">" + n + "keep 1.0.0", n + "keep>" + n + "child ^1.0.0"},
			releases: map[string]Release{"keep@1.0.0": deps("child", "^1.0.0"), "host@1.0.1": deps(), "child@1.0.5": deps()},
			covered:  []string{n + "child", n + "host"}, doubt: []string{n + "child"}},
		"npm refreshes a declared package before the upgrade that drops the pin": {ecosystem: "npm", childAffected: "<=1.0.0",
			nodes:    []string{n + "child=child@1.0.0"},
			edges:    []string{n + "parent>" + n + "child 1.0.0", ">" + n + "child ^1.0.0"},
			releases: map[string]Release{"host@1.0.1": deps(), "child@1.0.5": deps()},
			covered:  []string{n + "child", n + "host"}, doubt: []string{n + "child"}},
		"pnpm can keep the old version of a package an upgrade moves inside its range": {ecosystem: "pnpm", childAffected: "<=1.0.0",
			nodes:    []string{"mid=mid@1.0.0", "child=child@1.0.0"},
			edges:    []string{">mid ^1.0.0", "mid>child 1.0.0"},
			releases: map[string]Release{"mid@1.0.0": deps("child", "1.0.0"), "mid@1.0.5": deps(), "mid@1.5.0": deps(), "host@1.0.1": deps("mid", "~1.0.0")},
			covered:  []string{"child", "host"}, doubt: []string{"child"}},
		"pnpm keeps the old version for the peer of a package that stays": {ecosystem: "pnpm", childAffected: "<=1.0.0",
			nodes:    []string{"keep=keep@1.0.0", "child=child@1.0.0"},
			edges:    []string{">keep 1.0.0", "parent>child 1.0.0", "keep>child ^1.0.0 peer"},
			releases: map[string]Release{"keep@1.0.0": peers("child", "^1.0.0"), "host@1.0.1": deps(), "child@1.0.5": deps()},
			covered:  []string{"child", "host"}, doubt: []string{"child"}},
		"pnpm takes a peer from the dependent that provides another version": {ecosystem: "pnpm", childAffected: "<=1.9.9",
			nodes:    []string{"child=child@1.0.0"},
			edges:    []string{"parent>child 1.0.0"},
			releases: map[string]Release{"host@1.0.1": deps("child", "2.0.0", "plugin", "^1.0.0"), "plugin@1.0.0": peers("child", "^1.0.0"), "child@2.0.0": deps()},
			covered:  []string{"child", "host"}, doubt: []string{"child"}},
		"a cycle of new packages still brings the old version": {ecosystem: "pnpm", childAffected: "<=1.0.0",
			nodes: []string{"child=child@1.0.0"},
			edges: []string{"parent>child 1.0.0"},
			releases: map[string]Release{"host@1.0.1": deps("hub", "^1.0.0"), "hub@1.0.0": deps("pin", "1.0.0"), "hub@1.5.0": deps("ally", "1.0.0"),
				"pin@1.0.0": deps("ally", "1.0.0", "child", "1.0.0"), "ally@1.0.0": deps("pin", "1.0.0")},
			covered: []string{"host"}},
		"npm can add an affected version for a peer that excludes the installed one": {ecosystem: "npm", childAffected: "<=1.9.9",
			nodes:    []string{n + "child=child@2.0.0", n + "parent/node_modules/child=child@1.0.0"},
			edges:    []string{">" + n + "child ^2.0.0", n + "parent>" + n + "parent/node_modules/child 1.0.0"},
			releases: map[string]Release{"host@1.0.1": deps("plugin", "^1.0.0"), "plugin@1.0.0": peers("child", "^1.0.0"), "child@2.0.0": deps()},
			covered:  []string{n + "host", n + "parent/node_modules/child"}, doubt: []string{""}},
		"an override replaces the range of a new package": {ecosystem: "npm", childAffected: "<=1.0.0", override: true,
			nodes:    []string{n + "child=child@1.0.0"},
			edges:    []string{n + "parent>" + n + "child 1.0.0"},
			releases: map[string]Release{"host@1.0.1": deps("fresh", "1.0.0"), "fresh@1.0.0": deps("child", "1.0.0"), "child@1.0.1": deps()},
			covered:  []string{n + "child", n + "host"}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			prefix := map[string]string{"npm": n}[c.ecosystem]
			graph := Graph{Nodes: map[string]Node{}}
			project := model.Project{Dir: ".", Ecosystem: c.ecosystem, Status: "audited"}
			project.Libraries = append(project.Libraries, flaggedProject("host", "1.0.0", "<=1.0.0").Libraries...)
			for _, line := range append(c.nodes, prefix+"parent=parent@1.0.0", prefix+"host=host@1.0.0") {
				location, id, _ := strings.Cut(line, "=")
				name, version, _ := strings.Cut(id, "@")
				node := Node{Location: location, Name: name, Version: version, Public: true, Ecosystem: c.ecosystem}
				if name == "child" {
					if c.override {
						node.Override = &Override{Source: "package.json", Selector: "child", Range: "^1.0.0", Verified: true}
					}
					project.Libraries = append(project.Libraries, flaggedProject(name, version, c.childAffected).Libraries...)
				}
				graph.Nodes[location] = node
			}
			for _, line := range append(c.edges, ">"+prefix+"parent 1.0.0", ">"+prefix+"host 1.0.0") {
				from, rest, _ := strings.Cut(line, ">")
				to, selector, _ := strings.Cut(rest, " ")
				kind := "prod"
				if short, ok := strings.CutSuffix(selector, " peer"); ok {
					selector, kind = short, "peer"
				}
				edge := Edge{From: from, To: to, Name: graph.Nodes[to].Name, Range: selector, Kind: kind}
				if from == "" {
					edge.Manifest = "package.json"
				}
				graph.Edges = append(graph.Edges, edge)
			}
			evidence := newProjectionEvidence(map[string]ReleaseSnapshot{})
			for id, release := range map[string]Release{"parent@1.0.0": deps("child", "1.0.0"), "parent@1.0.1": deps(), "host@1.0.0": deps(), "child@1.0.0": deps(), "child@1.2.0": deps()} {
				name, version, _ := strings.Cut(id, "@")
				setRelease(evidence, name, version, release)
			}
			for id, release := range c.releases {
				name, version, _ := strings.Cut(id, "@")
				setRelease(evidence, name, version, release)
			}
			policy := projectionPolicy()
			policy.Match = func(version, selector string) (bool, bool) {
				if selector == "~1.0.0" {
					return strings.HasPrefix(version, "1.0."), true
				}
				if selector == "^1.0.0 || ^2.0.0" {
					return !strings.HasPrefix(version, "0."), true
				}
				return caretMatch(version, selector)
			}
			plan := evaluateProjection(graph, project, evidence, policy).Plan
			var doubt []string
			for _, u := range plan.Unconfirmed {
				if want := map[bool]string{true: projectionIncomplete, false: ReasonAffectedMayRemain}[u.Copy == ""]; u.Reason != want {
					t.Errorf("unconfirmed %+v", u)
				}
				doubt = append(doubt, u.Copy)
			}
			if !slices.Equal(plan.Covered, c.covered) || !slices.Equal(doubt, c.doubt) {
				t.Errorf("covered %q, want %q; doubt %q, want %q; remaining %+v, unconfirmed %+v", plan.Covered, c.covered, doubt, c.doubt, plan.Remaining, plan.Unconfirmed)
			}
		})
	}
}
