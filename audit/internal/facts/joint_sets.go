package facts

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// Origins of a joint set: the evidence that names the controllers.
const (
	originShared  = "shared_residual"
	originPeer    = "peer_link"
	originSibling = "sibling_target"
)

// Bounds of the joint pass.
const (
	// jointSetLimit is the most sets tried per project; more record joint_limit.
	jointSetLimit = 32
	// jointCombinationLimit is the most combinations tried per set.
	jointCombinationLimit = 9
	// jointMaxMembers is the most controllers in one set.
	jointMaxMembers = 3
)

// jointSet is a set of two or three controllers, by index into the project's recommendations,
// in controller location order, with the copies the plan leaves in their subtrees.
type jointSet struct {
	origin  string
	members []int
	prod    bool
	worst   int
	copies  int
	names   string
}

// jointSets builds the candidate sets from what the plan leaves: controllers sharing a
// remaining copy, controllers whose trial releases are held by a peer or selector of another,
// and controllers whose releases declare another. They are deduplicated, ordered and cut at
// jointSetLimit; limited reports that more existed.
func (p *planSearch) jointSets(plan *ConsolidatedPlan, recs []Recommendation, subtrees []map[string]bool) ([]jointSet, bool) {
	var sets []jointSet
	seen := map[string]bool{}
	add := func(origin string, members []int) {
		members = slices.Clone(members)
		slices.SortFunc(members, func(a, b int) int { return cmp.Compare(recs[a].Controller.To, recs[b].Controller.To) })
		members = slices.Compact(members)
		if len(members) < 2 || len(members) > jointMaxMembers {
			return
		}
		key := fmtMembers(members)
		if seen[key] {
			return
		}
		seen[key] = true
		sets = append(sets, jointSet{origin: origin, members: members})
	}
	// Rule: a remaining copy reached by two or three declared dependencies names them; one
	// reached by more is skipped.
	for _, entry := range plan.Remaining {
		var reachers []int
		for i := range recs {
			if subtrees[i][entry.Location] {
				reachers = append(reachers, i)
			}
		}
		if len(reachers) >= 2 && len(reachers) <= jointMaxMembers {
			add(originShared, reachers)
		}
	}
	for i := range recs {
		for _, j := range p.peerLinks(recs, i) {
			add(originPeer, []int{i, j})
		}
	}
	for i := range recs {
		for _, j := range p.siblingTargets(recs, i) {
			add(originSibling, []int{i, j})
		}
	}
	var out []jointSet
	for _, set := range sets {
		p.describeSet(&set, plan, recs, subtrees)
		if set.copies > 0 {
			out = append(out, set)
		}
	}
	slices.SortStableFunc(out, func(a, b jointSet) int {
		return cmp.Or(compareBool(b.prod, a.prod), cmp.Compare(b.worst, a.worst), cmp.Compare(b.copies, a.copies), cmp.Compare(a.names, b.names))
	})
	if len(out) > jointSetLimit {
		return out[:jointSetLimit], true
	}
	return out, false
}

func compareBool(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return 1
	}
	return -1
}

func fmtMembers(members []int) string {
	parts := make([]string, len(members))
	for i, m := range members {
		parts[i] = strconv.Itoa(m)
	}
	return strings.Join(parts, ",")
}

// describeSet records a set's sort keys: production scope, and the worst band and number of the
// copies the plan leaves in the members' subtrees, which only the set could clear.
func (p *planSearch) describeSet(set *jointSet, plan *ConsolidatedPlan, recs []Recommendation, subtrees []map[string]bool) {
	var names []string
	for _, m := range set.members {
		set.prod = set.prod || recs[m].Scope == "prod"
		names = append(names, recs[m].Controller.Name)
	}
	slices.Sort(names)
	set.names = strings.Join(names, "\x00")
	for _, entry := range plan.Remaining {
		if entry.Record == nil || !slices.ContainsFunc(set.members, func(m int) bool { return subtrees[m][entry.Location] }) {
			continue
		}
		set.copies++
		set.worst = max(set.worst, p.severity[*entry.Record])
	}
}

// controllerAt is the index of the recommendation whose controller is at a location, or -1.
func controllerAt(recs []Recommendation, location string) int {
	if location == "" {
		return -1
	}
	return slices.IndexFunc(recs, func(r Recommendation) bool { return r.Controller.To == location })
}

// controllersNamed lists the recommendations whose controller has a package name.
func (p *planSearch) controllersNamed(recs []Recommendation, name string) []int {
	var out []int
	for i, r := range recs {
		if p.search.graph.nodes[r.Controller.To].Name == name {
			out = append(out, i)
		}
	}
	return out
}

// peerLinks lists the other controllers a controller's trial releases are held by: an installed
// peer that a release does not admit, a selector of another controller that excludes a release,
// or an unmet peer its chosen actions name.
func (p *planSearch) peerLinks(recs []Recommendation, i int) []int {
	s := p.search
	rec := recs[i]
	node := s.graph.nodes[rec.Controller.To]
	node.Location = rec.Controller.To
	snapshot := s.snapshot(node)
	var out []int
	for _, trial := range rec.Evaluated {
		release, ok := snapshot.Releases[trial.Target]
		if trial.Target == "" || !ok {
			continue
		}
		for _, peer := range slices.Sorted(maps.Keys(release.PeerDependencies)) {
			for _, j := range p.controllersNamed(recs, peer) {
				installed := s.graph.nodes[recs[j].Controller.To].Version
				if match, known := s.match(installed, release.PeerDependencies[peer]); j != i && known && !match {
					out = append(out, j)
				}
			}
		}
		for _, edge := range s.selecting(rec.Controller.To) {
			j := controllerAt(recs, edge.From)
			if j < 0 || j == i {
				continue
			}
			if outcome, _ := s.checkSelector(node, trial.Target, edge, false); outcome == rejected {
				out = append(out, j)
			}
		}
	}
	for _, action := range rec.Actions {
		for _, peer := range action.UnmetPeers {
			for _, j := range p.controllersNamed(recs, unmetPeerName(peer)) {
				if j != i {
					out = append(out, j)
				}
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// unmetPeerName is the peer an unmet-peer entry "dependent version → peer selector (installed
// version)" names.
func unmetPeerName(entry string) string {
	_, rest, found := strings.Cut(entry, "→ ")
	if !found {
		return ""
	}
	name, _, _ := strings.Cut(rest, " ")
	return name
}

// siblingTargets lists the other controllers a controller's trial releases declare as a
// dependency, optional dependency or peer: a configuration or plugin package of its host.
func (p *planSearch) siblingTargets(recs []Recommendation, i int) []int {
	var out []int
	for _, m := range p.jointVersions(recs, i, nil) {
		deps, _ := releaseDependencies(m.release)
		for _, dep := range deps {
			for _, j := range p.controllersNamed(recs, dep.name) {
				if j != i {
					out = append(out, j)
				}
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// jointMember is one controller of a combination at its trial release. own marks the
// controller's own selected target, whose changes and actions are its recommendation's.
type jointMember struct {
	index      int
	rec        *Recommendation
	location   string
	version    string
	release    Release
	distance   int
	own        bool
	projection *Projection
}

// jointVersions lists a controller's trial releases, at most three: its selected target, the
// newest eligible release of its installed line and the newest eligible release of the next
// breaking line that has one. A release is used only when the controller's search evaluated or projected
// it, so a joint trial reads no metadata the search did not; a projection that stopped is not
// used. Peers on the named packages are not held against eligibility here: the trial checks
// them against the other members' trial releases.
func (p *planSearch) jointVersions(recs []Recommendation, i int, peers map[string]bool) []jointMember {
	s := p.search
	rec := &recs[i]
	location := rec.Controller.To
	node := s.graph.nodes[location]
	node.Location = location
	cs := &coordinatedSearch{candidateSearch: s, root: rec.Controller, budget: recommendationBudget}
	snapshot := s.snapshot(node)
	evaluated := map[string]bool{}
	for _, trial := range rec.Evaluated {
		evaluated[trial.Target] = trial.Target != ""
	}
	var out []jointMember
	use := func(version string, own bool) {
		release, ok := snapshot.Releases[version]
		if version == "" || !ok || slices.ContainsFunc(out, func(m jointMember) bool { return m.version == version }) {
			return
		}
		m := jointMember{index: i, rec: rec, location: location, version: version, release: release, own: own,
			distance: cs.lineDistance(node, snapshot, version)}
		if own {
			m.projection = rec.projection
		} else if projected := s.projectionMemo[location+"\x00"+version]; projected != nil {
			if projected.Stop != "" {
				return
			}
			m.projection = projected
		}
		out = append(out, m)
	}
	if rec.Status == candidateFound && len(rec.Actions) > 0 && rec.Actions[0].Location == location && s.newer(node.Version, rec.Actions[0].Target) {
		use(rec.Actions[0].Target, true)
	}
	newest := func(line []string) string {
		for _, version := range slices.Backward(line) {
			if evaluated[version] && p.memberEligible(node, version, snapshot.Releases[version], peers) {
				return version
			}
		}
		return ""
	}
	lines := cs.releaseLines(node, snapshot)
	if len(lines) > 0 && s.compatible(node.Version, lines[0][0]) {
		use(newest(lines[0]), false)
		lines = lines[1:]
	}
	// Rule: the next breaking line is the nearest later line with an eligible release the search
	// evaluated; a line whose every release is deprecated or held does not stop the pass.
	for _, line := range lines {
		if version := newest(line); version != "" {
			use(version, false)
			break
		}
	}
	return out
}

// memberEligible applies the eligibility a single trial does to a member release, with peers on
// the named packages left to the trial.
func (p *planSearch) memberEligible(node Node, version string, release Release, peers map[string]bool) bool {
	if len(peers) > 0 {
		release.PeerDependencies = maps.Clone(release.PeerDependencies)
		for name := range peers {
			delete(release.PeerDependencies, name)
		}
	}
	if eligibility, _ := p.search.eligibilityAt(node, version, release); eligibility != "eligible" {
		return false
	}
	status, _ := p.search.proposedAdvisories(node, version)
	return status != rejected
}

// combinations lists a set's trial combinations, one release per member, in order of total
// breaking distance ascending and then of each member's release order, at most
// jointCombinationLimit.
func combinations(versions [][]jointMember) [][]jointMember {
	combos := [][]jointMember{{}}
	for _, options := range versions {
		var next [][]jointMember
		for _, combo := range combos {
			for _, option := range options {
				next = append(next, append(slices.Clone(combo), option))
			}
		}
		combos = next
	}
	distance := func(combo []jointMember) int {
		total := 0
		for _, m := range combo {
			total += m.distance
		}
		return total
	}
	slices.SortStableFunc(combos, func(a, b []jointMember) int { return cmp.Compare(distance(a), distance(b)) })
	if len(combos) > jointCombinationLimit {
		combos = combos[:jointCombinationLimit]
	}
	return combos
}
