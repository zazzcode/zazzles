package facts

import "slices"

// combine gives an open group its outcome and route. Rule: an override-set member that moves
// the owner is the group's route, ahead of replace, by the route preference; otherwise the first
// controller in the combining order decides, and a group whose every controller only shares the
// owner has no route.
func (p *planSearch) combine(owner string, controllers []vendoredController, plan *ConsolidatedPlan) (string, VendoredRoute, *vendoredController) {
	node := p.search.graph.nodes[owner]
	if step := p.ownerOverride(owner, plan); step != nil {
		return outcomeOverridden, VendoredRoute{Kind: "owner-override", Package: node.Name, Target: step.Target, Reason: reasonOwnerOverride}, nil
	}
	for _, outcome := range combiningOrder {
		i := slices.IndexFunc(controllers, func(c vendoredController) bool { return c.Outcome == outcome })
		if i < 0 {
			continue
		}
		c := &controllers[i]
		switch outcome {
		case outcomeKept:
			return outcome, VendoredRoute{Kind: "replace-controller", Controller: c.Name, Reason: reasonOwnerKept}, c
		case outcomeNoLater:
			return outcome, VendoredRoute{Kind: "replace-controller", Controller: c.Name, Reason: reasonNoRoute}, c
		case outcomeUnverified:
			return outcome, VendoredRoute{Kind: "controller-upgrade", Controller: c.Name, Target: c.Target, Outcome: outcome, Reason: reasonOwnerUpdateUnverified}, c
		case outcomeRemoved:
			return outcome, VendoredRoute{Kind: "controller-upgrade", Controller: c.Name, Target: c.Target, Outcome: outcome, Reason: reasonOwnerRemoved}, c
		case outcomeVerified:
			return outcome, VendoredRoute{Kind: "controller-upgrade", Controller: c.Name, Target: c.Target, Outcome: outcome, Reason: reasonVerifiedArchive}, c
		default:
			return unknown, VendoredRoute{Kind: "none", Reason: fallbackReason(c.reason, p.unknownReason(controllers))}, c
		}
	}
	return outcomeShared, VendoredRoute{Kind: "none", Reason: reasonOwnerShared}, nil
}

// Route preference ranks of a left copy's next steps, first available wins; RankNone is not a
// route. The digest picks a left copy's route by the same ranks.
const (
	RankNone = iota
	RankRefresh
	RankParent
	RankOverride
	RankParentBreaking
	RankOverrideBreaking
	RankReplace
	RankBlocked
)

// StepRank is the route preference rank of a step: a refresh that clears, a parent move inside
// the breaking line, an override inside it, a parent move across it, an override across it,
// replace, then upgrade-blocked. A step with remaining selectors is never a route, a parent step
// must name a declared dependency, and a vendored copy is never refreshed or overridden.
func StepRank(s RecommendationStep, declared, vendored bool) int {
	breaking := s.ChangeSize == "major" || s.RefactorRequired
	switch {
	case len(s.RemainingSelectors) > 0:
	case s.Action == "refresh" && s.ResolvesStatus == clears && s.Target != "" && !vendored:
		return RankRefresh
	case (s.Action == "parent-upgrade" || s.Action == "manifest-edit") && s.Target != "" && declared:
		if breaking {
			return RankParentBreaking
		}
		return RankParent
	case s.Action == "override" && s.Target != "" && !vendored:
		if breaking {
			return RankOverrideBreaking
		}
		return RankOverride
	case s.Action == "replace":
		return RankReplace
	case s.Action == "upgrade-blocked":
		return RankBlocked
	}
	return RankNone
}

// unknownReason is the stop reason of the first controller whose projection stopped, else
// bundle_unverified: no controller of the group was projected.
func (p *planSearch) unknownReason(controllers []vendoredController) string {
	for _, c := range controllers {
		if c.Outcome == unknown && c.reason != "" {
			return c.reason
		}
	}
	return reasonBundleUnverified
}

// ownerOverride is the override step the plan's route for the owner's own affected copy takes,
// by the route preference order, or nil.
func (p *planSearch) ownerOverride(owner string, plan *ConsolidatedPlan) *RecommendationStep {
	i := slices.IndexFunc(plan.Remaining, func(c RecommendationCopy) bool { return c.Location == owner })
	if i < 0 || plan.Remaining[i].Hold != "" {
		return nil
	}
	var best *RecommendationStep
	bestRank := RankNone
	for j, step := range plan.Remaining[i].NextSteps {
		rank := StepRank(step, p.search.declared(step.Location), false)
		if rank != RankNone && (best == nil || rank < bestRank) {
			best, bestRank = &plan.Remaining[i].NextSteps[j], rank
		}
	}
	if best == nil || best.Action != "override" || best.Target == p.search.graph.nodes[owner].Version {
		return nil
	}
	return best
}

// coveredRoute names the outcome of a group the plan covers and the controller action that
// covers it.
func (p *planSearch) coveredRoute(location string, plan *ConsolidatedPlan, recs []Recommendation) (string, VendoredRoute) {
	reason, controller, target := "", "", ""
	for _, rec := range recs {
		if !slices.Contains(plan.Recommendations, rec.ID) {
			continue
		}
		if i := slices.IndexFunc(rec.Covered, func(c RecommendationCopy) bool { return c.Location == location }); i >= 0 {
			reason, controller = rec.Covered[i].Reason, rec.Controller.Name
			if len(rec.Actions) > 0 {
				target = rec.Actions[0].Target
			}
			break
		}
	}
	for _, entry := range plan.Reconciled {
		if entry.Location == location && entry.Change == "covered" {
			reason = entry.Reason
		}
	}
	for _, j := range p.joints {
		if slices.Contains(plan.Joint, j.ID) && slices.ContainsFunc(j.Covered, func(c RecommendationCopy) bool { return c.Location == location }) {
			c := j.Covered[slices.IndexFunc(j.Covered, func(c RecommendationCopy) bool { return c.Location == location })]
			reason, controller, target = c.Reason, j.Controllers[0].Name, j.Controllers[0].Target
		}
	}
	outcome := outcomeRemoved
	if reason == reasonVerifiedArchive {
		outcome = outcomeVerified
	}
	return outcome, VendoredRoute{Kind: "controller-upgrade", Controller: controller, Target: target, Outcome: outcome, Reason: reason}
}

// routeCopies writes the group's route into the plan's remaining entries of its open copies:
// the reason, and the one next step a planner takes for them. Rule: a vendored copy never gets
// an override or refresh step of its own. When the archive shows every open copy affected at
// the route's release, the group has no route, with that reason.
func (p *planSearch) routeCopies(g VendoredGroup, open []Copy, by *vendoredController, plan *ConsolidatedPlan) VendoredRoute {
	s := p.search
	owner := s.graph.nodes[g.Owner.Location]
	routed, affected := false, ""
	for _, copy := range open {
		i := slices.IndexFunc(plan.Remaining, func(c RecommendationCopy) bool { return c.Location == copy.Location })
		if i < 0 || plan.Remaining[i].Hold != "" {
			continue
		}
		entry := &plan.Remaining[i]
		entry.Reason, entry.NextSteps = g.Route.Reason, nil
		switch g.Route.Kind {
		case "owner-override":
			step := RecommendationStep{Action: stepOwnerOverride, Package: owner.Name, Location: g.Owner.Location, Target: g.Route.Target,
				Current: owner.Version, ChangeSize: s.changeSize(owner.Version, g.Route.Target), Reason: reasonOwnerOverride, Verify: verifyArchives}
			step.RefactorRequired = refactorChange(step.ChangeSize, owner.Version)
			p.settleArchive(entry, copy, owner, g.Route.Target, &step)
		case "controller-upgrade":
			if by == nil {
				continue
			}
			step := p.controllerStep(by, plan)
			switch g.Outcome {
			case outcomeUnverified:
				if step != nil {
					step.Action, step.Owner, step.Verify = stepOwnerUpgrade, &StepOwner{Name: owner.Name, Version: by.version}, verifyArchives
					step.Reason = reasonOwnerUpdateUnverified
				}
				p.settleArchive(entry, copy, owner, by.version, step)
			case outcomeVerified:
				p.settleArchive(entry, copy, owner, by.version, step)
			default:
				if step != nil {
					entry.NextSteps = []RecommendationStep{*step}
				}
			}
		}
		routed = routed || len(entry.NextSteps) > 0 || entry.Reason != "affected_release"
		if entry.Reason == "affected_release" {
			affected = entry.Reason
		}
	}
	if affected != "" && !routed {
		return VendoredRoute{Kind: "none", Reason: affected}
	}
	return g.Route
}

// controllerStep is the parent upgrade of a group's controller to the release its outcome rests
// on, from the release the plan leaves it at. Rule: it is nil when that release is at or below
// the plan's target for the controller, or when the release's projected tree keeps the owner.
func (p *planSearch) controllerStep(c *vendoredController, plan *ConsolidatedPlan) *RecommendationStep {
	s := p.search
	current := s.graph.nodes[c.root.To].Version
	for _, a := range plan.Actions {
		if a.Location == c.root.To && a.Target != "" {
			current = a.Target
		}
	}
	step := RecommendationStep{Action: "parent-upgrade", Package: c.Name, Location: c.root.To, Target: c.Target,
		Selectors: s.selecting(c.root.To), Reason: reasonOwnerRemoved, Current: current, ChangeSize: s.changeSize(current, c.Target)}
	if c.Outcome == outcomeVerified {
		step.Reason = reasonVerifiedArchive
	}
	step.RefactorRequired = refactorChange(step.ChangeSize, current)
	if c.Target == "" || !s.newer(current, c.Target) {
		return nil
	}
	if projected := s.projectionMemo[c.root.To+"\x00"+c.Target]; projected != nil && projected.Stop == "" {
		owner := s.graph.nodes[c.owner]
		if projected.reusedAt[c.owner] || slices.ContainsFunc(projected.Packages[owner.Name], func(pkg ProjectedPackage) bool {
			return pkg.Version == owner.Version || pkg.Reused && pkg.Location == c.owner
		}) {
			return nil
		}
	}
	return &step
}

// settleArchive applies the owner's archive at the release a step moves it to: a clear vendored
// version gives verified_archive and the step without verify, an affected one the classify
// reason and no step, and an unverified archive the step as given.
func (p *planSearch) settleArchive(entry *RecommendationCopy, copy Copy, owner Node, version string, step *RecommendationStep) {
	result, reason, _ := p.search.checkArchive(copy, owner, version, bundleUpgrade, map[string]string{})
	switch {
	case result == rejected:
		entry.Reason = reason
	case step == nil:
	case result == clears:
		entry.Reason = reasonVerifiedArchive
		settled := *step
		settled.Verify = ""
		if settled.Action == stepOwnerUpgrade {
			settled.Action, settled.Owner, settled.Reason = "parent-upgrade", nil, reasonVerifiedArchive
		}
		entry.NextSteps = []RecommendationStep{settled}
	default:
		entry.NextSteps = []RecommendationStep{*step}
	}
}
