package facts

import (
	"cmp"
	"maps"
	"slices"
)

// Group and controller outcomes of vendored copies.
const (
	outcomeRemoved     = "owner_removed"
	outcomeVerified    = "owner_updated_verified"
	outcomeUnverified  = "owner_updated_unverified"
	outcomeOverridden  = "owner_overridden"
	outcomeKept        = "owner_kept"
	outcomeNoLater     = "no_later_release"
	outcomeShared      = "shared_owner"
	vendoredCopyIDsCap = 50
)

// Rule: when no override-set member moves the owner, a group takes the outcome and route of its
// first controller in this order; shared_owner controllers take the combined route of the others.
var combiningOrder = []string{outcomeKept, outcomeNoLater, outcomeUnverified, outcomeRemoved, outcomeVerified, unknown}

// vendoredController is one controller of a group with its outcome and the release it rests on.
type vendoredController struct {
	VendoredController
	root            Edge
	owner           string
	version, reason string
}

// vendored groups the project's affected vendored copies by owner and, for each group the plan
// leaves open, sets the route its remaining copies carry: their reason and next step.
func (p *planSearch) vendored(plan *ConsolidatedPlan, recs []Recommendation) []VendoredGroup {
	if p == nil || p.search == nil || p.search.policy == nil || plan == nil {
		return nil
	}
	byOwner := map[string][]Copy{}
	for _, copy := range p.affected {
		if bundled(copy) {
			byOwner[copy.BundleOwner] = append(byOwner[copy.BundleOwner], copy)
		}
	}
	var out []VendoredGroup
	for _, owner := range slices.Sorted(maps.Keys(byOwner)) {
		out = append(out, p.vendoredGroup(owner, byOwner[owner], plan, recs))
	}
	return out
}

func (p *planSearch) vendoredGroup(owner string, copies []Copy, plan *ConsolidatedPlan, recs []Recommendation) VendoredGroup {
	s := p.search
	node := s.graph.nodes[owner]
	g := VendoredGroup{Owner: VendoredOwner{Name: node.Name, Version: node.Version, Location: owner}, Copies: len(copies)}
	if i := slices.IndexFunc(p.affected, func(c Copy) bool { return c.Location == owner }); i >= 0 {
		g.Owner.Copy = p.affected[i].ID
	}
	var ids []string
	worst := 0
	for _, copy := range copies {
		ids = append(ids, copy.ID)
		if copy.Record != nil {
			worst = max(worst, vendoredBand(p.severity[*copy.Record]))
		}
	}
	slices.Sort(ids)
	g.CopyIDs, g.More = ids, 0
	if len(ids) > vendoredCopyIDsCap {
		g.CopyIDs, g.More = slices.Clone(ids[:vendoredCopyIDsCap]), len(ids)-vendoredCopyIDsCap
	}
	g.WorstBand = bandNames[worst]
	controllers := p.vendoredControllers(owner, copies, plan, recs)
	g.Controllers = []VendoredController{}
	for _, c := range controllers {
		g.Controllers = append(g.Controllers, c.VendoredController)
	}
	covered := map[string]bool{}
	for _, location := range plan.Covered {
		covered[location] = true
	}
	var open []Copy
	for _, copy := range copies {
		if !covered[copy.Location] {
			open = append(open, copy)
		}
	}
	if len(open) == 0 {
		g.Outcome, g.Route = p.coveredRoute(copies[0].Location, plan, recs)
		return g
	}
	var by *vendoredController
	g.Outcome, g.Route, by = p.combine(owner, controllers, plan)
	g.Route = p.routeCopies(g, open, by, plan)
	return g
}

// bandNames names the ranks vendoredBand gives, unknown lowest.
var bandNames = []string{"unknown", "low", "moderate", "high", "critical"}

// vendoredBand ranks a SeverityRank so that unknown ranks lowest.
func vendoredBand(severity int) int {
	switch severity {
	case 5:
		return 4
	case 4:
		return 3
	case 3:
		return 2
	case 1, 2:
		return 1
	}
	return 0
}

// vendoredControllers lists the declared dependencies in scope whose paths reach the owner, in
// manifest and name order, each with its chain of package names and its outcome.
func (p *planSearch) vendoredControllers(owner string, copies []Copy, plan *ConsolidatedPlan, recs []Recommendation) []vendoredController {
	s := p.search
	var out []vendoredController
	for _, root := range s.graph.roots {
		if root.Manifest == "" || root.ExcludedBy != "" || root.To == "" || rootScope(root.Kind)&s.scope == 0 ||
			slices.ContainsFunc(out, func(c vendoredController) bool { return c.root.Manifest == root.Manifest && c.Name == root.Name }) {
			continue
		}
		chain := s.chainTo(root.To, owner)
		if chain == nil {
			continue
		}
		out = append(out, vendoredController{VendoredController: VendoredController{Manifest: root.Manifest, Name: root.Name, Chain: chain}, root: root, owner: owner})
	}
	slices.SortFunc(out, func(a, b vendoredController) int {
		return cmp.Or(cmp.Compare(a.Manifest, b.Manifest), cmp.Compare(a.Name, b.Name))
	})
	for i := range out {
		var rec *Recommendation
		for j := range recs {
			if c := recs[j].Controller; c.To == out[i].root.To && c.Manifest == out[i].Manifest && c.Name == out[i].Name {
				rec = &recs[j]
				break
			}
		}
		p.controllerOutcome(&out[i], owner, copies, rec, len(out) > 1, plan)
	}
	return out
}

// chainTo is the package names on a shortest path from a declaration's location to the owner,
// or nil when none.
func (s *candidateSearch) chainTo(from, owner string) []string {
	parent := map[string]string{from: ""}
	queue := []string{from}
	budget := candidateLimit * 20
	for i := 0; i < len(queue) && queue[i] != owner; i++ {
		for _, edge := range s.graph.outgoing[queue[i]] {
			if !spendVisit(&budget) {
				return nil
			}
			if _, seen := parent[edge.To]; seen || edge.To == "" || edge.ExcludedBy != "" || !traversable(edge.Kind) {
				continue
			}
			parent[edge.To] = queue[i]
			queue = append(queue, edge.To)
		}
	}
	if _, found := parent[owner]; !found {
		return nil
	}
	var chain []string
	for at := owner; at != ""; at = parent[at] {
		chain = append([]string{s.graph.nodes[at].Name}, chain...)
	}
	return chain
}

// controllerOutcome reads what the controller's selected target and the newest release of each
// line the search tried (the releases 06 projects) do to the owner.
func (p *planSearch) controllerOutcome(c *vendoredController, owner string, copies []Copy, rec *Recommendation, shared bool, plan *ConsolidatedPlan) {
	s := p.search
	if rec == nil {
		c.Outcome, c.reason = unknown, ""
		return
	}
	node := s.graph.nodes[c.root.To]
	var releases []string
	if rec.Status == candidateFound && len(rec.Actions) > 0 && rec.Actions[0].Location == c.root.To && rec.Actions[0].Target != "" {
		releases = append(releases, rec.Actions[0].Target)
	}
	if node.Public && s.validVersion(node.Version) {
		search := &coordinatedSearch{candidateSearch: s, root: c.root}
		if snapshot := s.snapshot(node); len(snapshot.Releases) > 0 {
			for _, line := range search.newestOfLines(node, snapshot) {
				if !slices.Contains(releases, line.version) {
					releases = append(releases, line.version)
				}
			}
		}
	}
	if len(releases) == 0 {
		c.Outcome = outcomeNoLater
		return
	}
	found := map[string]*ownerState{}
	at := map[string]string{}
	for _, version := range releases {
		state := ownerState{state: unknown}
		if i := slices.IndexFunc(rec.Evaluated, func(t RecommendationTrial) bool { return t.Target == version }); i >= 0 {
			if known, ok := rec.Evaluated[i].owners[owner]; ok {
				state = known
			}
		}
		if found[state.state] == nil {
			found[state.state], at[state.state] = &state, version
		}
	}
	switch {
	case found[ownerRemoved] != nil || found[ownerUpdated] != nil:
		if shared {
			c.Outcome = outcomeShared
			return
		}
		if found[ownerRemoved] != nil {
			c.Outcome, c.Target, c.version = outcomeRemoved, at[ownerRemoved], at[ownerRemoved]
			return
		}
		c.Target, c.version = at[ownerUpdated], found[ownerUpdated].version
		c.Outcome = outcomeVerified
		for _, copy := range copies {
			if result, _, _ := s.checkArchive(copy, s.graph.nodes[owner], c.version, bundleUpgrade, map[string]string{}); result == unknown {
				c.Outcome = outcomeUnverified
			}
		}
	case found[ownerShared] != nil:
		c.Outcome = outcomeShared
	case found[unknown] != nil:
		c.Outcome = unknown
		if found[unknown].projected {
			c.reason = found[unknown].reason
		}
	default:
		c.Outcome = outcomeKept
	}
}
