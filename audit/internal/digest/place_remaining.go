package digest

import (
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

// placeRemaining applies the contradiction guard to one remaining entry's next steps, in
// their order, then chooses its route by the preference order and places the copy.
func (b *projectBuilder) placeRemaining(entry facts.RecommendationCopy, covered map[string]bool, planTarget, chosen map[pkgLoc]string) {
	if covered[entry.Location] {
		b.dropped += len(entry.NextSteps)
		return
	}
	c := b.affected[entry.Location]
	if c == nil || c.cleared != nil || c.reason != "" {
		return
	}
	// Rule: a copy the consolidated graph could not answer, and that has no step, is left with
	// its hold as the reason.
	if entry.Hold != "" && len(entry.NextSteps) == 0 {
		b.leave(c, code(entry.Hold), Route{Class: ClassNone, Package: c.c.Name, Change: changeNone})
		return
	}
	// Rule: a vendored copy whose owner's override release was verified from its archive is
	// cleared by the owner's override row; it never gets a set member of its own.
	if i := slices.IndexFunc(entry.NextSteps, func(s facts.RecommendationStep) bool { return s.Action == stepOwnerOverride }); i >= 0 &&
		entry.Reason == reasonVerifiedArchive && vendoredCopy(c) {
		s := entry.NextSteps[i]
		move := stepAction(s)
		r := b.packageRow(setOverride, s.Package)
		r.addMove(move, b)
		r.step, r.predicted = true, predictedUnknown
		b.choose(chosen, s, r)
		b.clear(c, r)
		return
	}
	var kept []facts.RecommendationStep
	var joiner *row
	var joined facts.RecommendationStep
	viaPlan := false
	for _, step := range entry.NextSteps {
		drop, mover, plan := b.contradicts(step, planTarget, chosen)
		switch {
		case mover != nil:
			if joiner == nil {
				joiner, joined, viaPlan = mover, step, plan
			}
		case drop:
			b.dropped++
		default:
			kept = append(kept, step)
		}
	}
	if joiner != nil {
		if viaPlan {
			b.planJoins++
		}
		b.join(c, joiner, joined)
		return
	}
	if len(entry.NextSteps) > 0 && len(kept) == 0 {
		b.leave(c, ReasonContradicts, Route{Class: ClassNone, Package: c.c.Name, Change: changeNone})
		return
	}
	step, rank := b.pick(kept, c)
	switch rank {
	case rankRefresh:
		r := b.packageRow(setRefresh, step.Package)
		r.addMove(stepAction(step), b)
		r.step = true
		b.choose(chosen, step, r)
		b.clear(c, r)
	case rankParent, rankParentBreaking:
		s := b.subjectAt(step.Location, nil)
		r := b.depRow(s)
		if r.own != nil && r.own.fromPlan {
			b.higher[s.id] = append(b.higher[s.id], step)
			b.leave(c, ReasonHigherStep, b.stepRoute(step, c))
			return
		}
		b.stepOwnAction(r, step)
		b.choose(chosen, step, r)
		b.clear(c, r)
	case rankOverride, rankOverrideBreaking:
		r := b.packageRow(setOverride, step.Package)
		r.addMove(stepAction(step), b)
		r.step = true
		r.predicted = predictedUnknown
		b.choose(chosen, step, r)
		b.clear(c, r)
	case rankReplace, rankBlocked:
		reason := step.Reason
		if reason == "" {
			reason = entry.Reason
		}
		b.leave(c, code(reason), b.stepRoute(step, c))
	default:
		route := Route{Class: ClassNone, Package: c.c.Name, Change: changeNone}
		if i := slices.IndexFunc(kept, partialStep); i >= 0 {
			route = b.stepRoute(kept[i], c)
		} else if len(kept) > 0 {
			route = b.stepRoute(kept[0], c)
		}
		b.leave(c, code(entry.Reason), route)
	}
}

// partialStep reports whether a step leaves other selectors that exclude every clearing release:
// it changes one parent chain and does not clear the copy alone.
func partialStep(s facts.RecommendationStep) bool { return len(s.RemainingSelectors) > 0 }

// choose records the route a step takes, so later steps at the same package and location
// are judged against it.
func (b *projectBuilder) choose(chosen map[pkgLoc]string, step facts.RecommendationStep, r *row) {
	key := pkgLoc{step.Package, step.Location}
	chosen[key] = b.higherOf(chosen[key], step.Target)
	if b.compare(step.Target, chosen[key]) == 0 || b.movers[key] == nil {
		b.movers[key] = r
	}
}

// join clears a copy whose step a move at the same package and location already reaches: the
// copy joins that move, whichever came first in the file. A lower parent step joining a
// step-derived dependency action is kept as a lower target, as when it came first.
func (b *projectBuilder) join(c *copyInfo, r *row, step facts.RecommendationStep) {
	if r.kind == KindDependency && r.own != nil && !r.own.fromPlan && (step.Action == "parent-upgrade" || step.Action == "manifest-edit") {
		b.stepOwnAction(r, step)
	}
	b.clear(c, r)
}

func stepAction(s facts.RecommendationStep) facts.RecommendationAction {
	target := s.Target
	if s.Action == "refresh" && s.ResolvesTo != "" {
		target = s.ResolvesTo
	}
	return facts.RecommendationAction{Action: s.Action, Package: s.Package, Location: s.Location, Current: s.Current, Target: target}
}

// stepOwnAction promotes a parent or manifest step naming a dependency without an own plan
// action: the highest target is the action, each lower target an alternative of kind minimum.
func (b *projectBuilder) stepOwnAction(r *row, step facts.RecommendationStep) {
	r.step = true
	if r.own == nil {
		r.own = &ownAction{target: step.Target, change: stepChange(step, b), breaking: stepBreaking(step), steps: []facts.RecommendationStep{step}}
		return
	}
	r.own.steps = append(r.own.steps, step)
	switch c := b.compare(step.Target, r.own.target); {
	case c > 0:
		previous := r.own.target
		r.own.lower = append(r.own.lower, facts.RecommendationStep{Package: step.Package, Target: previous, ChangeSize: r.own.change})
		r.own.target, r.own.change, r.own.breaking = step.Target, stepChange(step, b), stepBreaking(step)
	case c < 0:
		r.own.lower = append(r.own.lower, step)
	}
}

func stepChange(s facts.RecommendationStep, b *projectBuilder) string {
	if s.ChangeSize != "" {
		return s.ChangeSize
	}
	if s.Current != "" && s.Target != "" {
		return b.policy.ChangeSize(s.Current, s.Target)
	}
	return changeUnknown
}

func stepBreaking(s facts.RecommendationStep) bool {
	return s.ChangeSize == changeMajor || s.RefactorRequired
}

// contradicts is the guard. A step a move at that package and location already reaches (a
// selected action at the same or a higher target, or an earlier chosen route at a higher one)
// returns that move's row: the copy joins it, and plan reports that the move is a plan action.
// A step whose current release differs from what the plan leaves there is dropped. A step with
// remaining selectors never joins a move, because it does not clear the copy alone. From
// evaluator 6 the plan's steps are reconciled with the plan, so the plan half finds nothing;
// it stays for stored companions of earlier evaluators that report still reads.
func (b *projectBuilder) contradicts(s facts.RecommendationStep, planTarget, chosen map[pkgLoc]string) (bool, *row, bool) {
	key := pkgLoc{s.Package, s.Location}
	if s.Target != "" && !partialStep(s) {
		if t, ok := planTarget[key]; ok && b.compare(s.Target, t) <= 0 {
			return true, b.movers[key], true
		}
		if t, ok := chosen[key]; ok && b.compare(s.Target, t) < 0 {
			return true, b.movers[key], false
		}
	}
	if s.Current == "" || s.Location == "" {
		return false, nil, false
	}
	left := planTarget[key]
	if left == "" && b.nameAt(s.Location) == s.Package {
		left = b.versionAt(s.Location)
	}
	return left != "" && left != s.Current, nil, false
}

// Route preference ranks, first available wins.
const (
	rankNone = iota
	rankRefresh
	rankParent
	rankOverride
	rankParentBreaking
	rankOverrideBreaking
	rankReplace
	rankBlocked
)

// pick chooses a left copy's route: refresh, a parent move without a breaking boundary, an
// override without one, a parent move across one, an override across one, replace. A parent
// step naming a package that is not a declared dependency is not chosen, and an override is
// never written into a vendored copy.
func (b *projectBuilder) pick(steps []facts.RecommendationStep, c *copyInfo) (facts.RecommendationStep, int) {
	best, bestRank := facts.RecommendationStep{}, rankNone
	for _, s := range steps {
		rank := rankNone
		if partialStep(s) {
			// Rule: a step with remaining selectors is never a clearing route.
			continue
		}
		switch s.Action {
		case "refresh":
			if s.ResolvesStatus == predictedClears && s.Target != "" && !vendoredCopy(c) {
				rank = rankRefresh
			}
		case "parent-upgrade", "manifest-edit":
			if s.Target != "" && b.declared(s.Location) {
				rank = rankParent
				if stepBreaking(s) {
					rank = rankParentBreaking
				}
			}
		case "override":
			if s.Target != "" && (c.c.Bundled == nil || !*c.c.Bundled) {
				rank = rankOverride
				if stepBreaking(s) {
					rank = rankOverrideBreaking
				}
			}
		case "replace":
			rank = rankReplace
		case "upgrade-blocked":
			rank = rankBlocked
		}
		if rank != rankNone && (bestRank == rankNone || rank < bestRank) {
			best, bestRank = s, rank
		}
	}
	return best, bestRank
}

// stepRoute is the route object of a step: its class, the package it acts on, its target and
// change size.
func (b *projectBuilder) stepRoute(s facts.RecommendationStep, c *copyInfo) Route {
	route := Route{Package: s.Package, Target: s.Target, Change: s.ChangeSize}
	switch s.Action {
	case "refresh":
		route.Class = ClassRefresh
	case "override", stepOwnerOverride:
		route.Class = ClassOverride
	case "replace":
		route.Class, route.Target = ClassReplace, ""
	case "upgrade-blocked":
		route.Class = ClassNone
	default:
		switch {
		case stepBreaking(s):
			route.Class = ClassMajor
		case s.Package == c.c.Name:
			route.Class = ClassBump
		default:
			route.Class = ClassParent
		}
	}
	if route.Change == "" {
		route.Change = changeUnknown
		if route.Class == ClassReplace || route.Class == ClassNone {
			route.Change = changeNone
		}
	}
	return route
}
