package facts

import (
	"maps"
	"slices"
	"strings"
)

// Reasons a joint set or its plan pick records.
const (
	reasonJointLimit      = "joint_limit"
	reasonNoAddedCoverage = "no_added_coverage"
	reasonSuperseded      = "superseded_by_joint"
	// reasonUncovers marks a combination that would leave a copy the plan covers.
	reasonUncovers = "uncovers_planned"
	// reasonNoTrialRelease marks a set with a member that has no trial release.
	reasonNoTrialRelease = "no_trial_release"
)

// Stages a failed combination reached, so a set records the reason of the one that got
// furthest: eligibility, selectors, the consolidated graph, introduced versions, coverage.
const (
	stageEligibility = iota + 1
	stageGraph
	stageSelection
	stageIntroduces
	stageCoverage
)

// jointEnabled lets a test judge Audit 11's reconciliation of a plan without the joint pass.
var jointEnabled = true

// cachedSource answers the joint pass from what the run already read: every snapshot the search
// read is in the search's own memo, so a lookup that reaches the source is one the run did not
// make; it is answered as incomplete without a fetch and kept in no memo (answersFromMemo).
type cachedSource struct{ misses int }

func (c *cachedSource) Releases(Node) ReleaseSnapshot {
	c.misses++
	return ReleaseSnapshot{Reason: projectionIncomplete}
}

func (c *cachedSource) Inspect(Node, string) ArchiveSnapshot {
	c.misses++
	return ArchiveSnapshot{Reason: projectionIncomplete}
}

// jointTrial is one combination judged on the consolidated graph of the plan with every member
// moved to its trial release.
type jointTrial struct {
	members        []jointMember
	status, reason string
	stage          int
	// covered is every copy the combination's plan covers; added the ones the plan does not.
	covered   map[string]bool
	added     []RecommendationCopy
	remaining []RecommendationCopy
	// actions lists each member's actions, by member.
	actions [][]RecommendationAction
}

// jointPass is the state of one project's joint pass: the plan Audit 11 reconciled, the
// recommendations and the picked ones, each controller's subtree and the source that answers
// only from what the run read.
type jointPass struct {
	*planSearch
	plan         *ConsolidatedPlan
	recs, picked []Recommendation
	subtrees     []map[string]bool
	source       *cachedSource
	// combination sums the visits of the combination being tried.
	combination int
}

// Rule: after single recommendations are picked and Audit 11 has reconciled the plan, sets of
// two or three controllers that evidence names are tried together. A combination is Audit 11's
// consolidated evaluation of the plan with every member moved to its trial release; it
// succeeds when it adds a covered copy, introduces no affected version and leaves no copy the
// plan covers. The pass reads only metadata the run already read.
func (p *planSearch) joint(plan *ConsolidatedPlan, recs, picked []Recommendation, rejected []PlanConflict) {
	if !jointEnabled || p == nil || p.search == nil || p.search.policy == nil || p.search.source == nil || plan == nil {
		return
	}
	pass := &jointPass{planSearch: p, plan: plan, recs: recs, picked: picked, subtrees: p.subtrees(recs), source: &cachedSource{}}
	saved := p.search.source
	p.search.source = pass.source
	defer func() { p.search.source, p.jointMisses = saved, pass.source.misses }()
	sets, limited := p.jointSets(plan, recs, pass.subtrees)
	p.jointLimit = limited
	if len(sets) == 0 {
		return
	}
	for _, set := range sets {
		p.joints = append(p.joints, pass.trySet(set))
	}
	p.pickJoints(plan, recs, picked, rejected)
}

// subtrees lists, per recommendation, the locked locations its controller reaches.
func (p *planSearch) subtrees(recs []Recommendation) []map[string]bool {
	out := make([]map[string]bool, len(recs))
	for i, rec := range recs {
		seen := map[string]bool{}
		queue := []string{rec.Controller.To}
		for j := 0; j < len(queue); j++ {
			if seen[queue[j]] || queue[j] == "" {
				continue
			}
			seen[queue[j]] = true
			for _, edge := range p.search.graph.outgoing[queue[j]] {
				if traversable(edge.Kind) && edge.ExcludedBy == "" && edge.To != "" && !seen[edge.To] {
					queue = append(queue, edge.To)
				}
			}
		}
		out[i] = seen
	}
	return out
}

// trySet tries a set's combinations in order and stops at the first success.
func (j *jointPass) trySet(set jointSet) JointRecommendation {
	union := map[string]bool{}
	peers := map[string]bool{}
	for _, m := range set.members {
		maps.Copy(union, j.subtrees[m])
		peers[j.search.graph.nodes[j.recs[m].Controller.To].Name] = true
	}
	versions := make([][]jointMember, len(set.members))
	for i, m := range set.members {
		own := maps.Clone(peers)
		delete(own, j.search.graph.nodes[j.recs[m].Controller.To].Name)
		versions[i] = j.jointVersions(j.recs, m, own)
	}
	entry := JointRecommendation{Origin: set.origin, Status: noneAvailable, Reason: reasonNoTrialRelease,
		Covered: []RecommendationCopy{}, Remaining: []RecommendationCopy{}, Actions: []RecommendationAction{}, UnmetPeers: []string{}}
	for _, m := range set.members {
		entry.Controllers = append(entry.Controllers, jointController(j.search, j.recs[m], ""))
	}
	entry.ID = jointID(entry.Controllers)
	best := 0
	for _, combo := range combinations(versions) {
		entry.Trials++
		j.combination = 0
		trial := j.trialOf(combo, union)
		j.jointWork.maxCombination = max(j.jointWork.maxCombination, j.combination)
		if trial.status == candidateFound {
			return j.successful(entry, trial)
		}
		if trial.stage > best {
			best = trial.stage
			entry.Status, entry.Reason = trial.status, trial.reason
		}
	}
	return entry
}

// successful fills a joint recommendation from its successful combination.
func (p *jointPass) successful(entry JointRecommendation, trial jointTrial) JointRecommendation {
	entry.Status, entry.Reason, entry.RequiresResolution = candidateFound, "", true
	entry.Controllers = nil
	for _, m := range trial.members {
		entry.Controllers = append(entry.Controllers, jointController(p.search, *m.rec, m.version))
		node := p.search.graph.nodes[m.location]
		cs := coordinatedSearch{candidateSearch: p.search}
		entry.ReleaseEvidence = append(entry.ReleaseEvidence, cs.releaseEvidence(node, releaseChoice{m.version, m.release}))
	}
	entry.ID = jointID(entry.Controllers)
	entry.Covered, entry.Added = append([]RecommendationCopy{}, trial.added...), len(trial.added)
	entry.Remaining = append([]RecommendationCopy{}, trial.remaining...)
	var peers []string
	for _, actions := range trial.actions {
		entry.Actions = append(entry.Actions, actions...)
		for _, a := range actions {
			peers = append(peers, a.UnmetPeers...)
		}
	}
	slices.Sort(peers)
	entry.UnmetPeers = append([]string{}, slices.Compact(peers)...)
	entry.trial = &trial
	return entry
}

func jointController(s *candidateSearch, rec Recommendation, target string) JointController {
	node := s.graph.nodes[rec.Controller.To]
	return JointController{Manifest: rec.Controller.Manifest, Name: rec.Controller.Name, Location: rec.Controller.To,
		Current: node.Version, Target: target}
}

// jointID is "j-" and 12 hex digits of the SHA-256 of the sorted controller identities and
// targets.
func jointID(controllers []JointController) string {
	sorted := slices.Clone(controllers)
	slices.SortFunc(sorted, func(a, b JointController) int {
		return strings.Compare(a.Manifest+"\x00"+a.Location+"\x00"+a.Name, b.Manifest+"\x00"+b.Location+"\x00"+b.Name)
	})
	return "j-" + evidenceID(sorted)[:12]
}

// clonePlan copies the plan's lists so a trial's reconciliation leaves the plan unchanged.
func clonePlan(plan *ConsolidatedPlan) *ConsolidatedPlan {
	out := *plan
	out.Actions = slices.Clone(plan.Actions)
	out.Covered = slices.Clone(plan.Covered)
	out.Remaining = slices.Clone(plan.Remaining)
	return &out
}
