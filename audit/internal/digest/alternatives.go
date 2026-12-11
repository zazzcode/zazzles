package digest

import (
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

type trial = facts.RecommendationTrial

// alternatives builds at most three alternatives for a decision-set dependency row: the best
// within-line release when the row's target crosses a breaking boundary, the recommendation's
// own minimum and full-coverage alternatives, the lower step targets as minimum, and the
// full-coverage target of a higher_step_available step. Projected alternatives come first: the
// installed line's newest release as within-line, then a later line's as full-coverage, then the
// minimum; a step full-coverage of the same target is dropped, and of two full-coverage
// alternatives that clear as much the nearer line stays. It also returns the note codes.
func (b *projectBuilder) alternatives(r *row) ([]Alternative, []string) {
	s := r.subject
	projected := projectedAlternatives(s.rec)
	if r.own == nil && len(b.higher[r.id]) == 0 && len(projected) == 0 && !hasIntroductions(s.rec) {
		return nil, nil
	}
	target := ""
	if r.own != nil {
		target = r.own.target
	}
	var out []Alternative
	var notes []string
	rec := s.rec
	held := map[string][]string{}
	if rec != nil {
		for _, trial := range rec.Evaluated {
			if slices.Contains(trial.Held, reasonIntroducesAffected) {
				held[trial.Target] = trial.Blockers
			}
		}
	}
	written := map[string]bool{target: true}
	add := func(a Alternative) {
		if a.Target == "" || written[a.Target] {
			return
		}
		if blockers, unsafe := held[a.Target]; unsafe {
			if a.Reason != reasonIntroducesAffected {
				return
			}
			a.Blockers = blockers
		}
		written[a.Target] = true
		out = append(out, a)
	}
	for _, a := range projected {
		if a.Kind == "within_line" {
			add(b.alternative(r, alternativeWithin, a.Target, a.Coverage, code(a.Reason), a.Covered))
		}
	}
	if r.own != nil && r.own.breaking && !slices.ContainsFunc(out, func(a Alternative) bool { return a.Kind == alternativeWithin }) {
		within, evaluated := b.withinLine(s, rec)
		switch {
		case within != nil:
			add(b.alternative(r, alternativeWithin, within.Target, within.Coverage, "", within.Covered))
		case evaluated:
			notes = append(notes, NoteNoWithinLineCandidate)
		default:
			notes = append(notes, NoteNoWithinLineEvaluated)
		}
	}
	for _, a := range projected {
		if a.Kind == "full_coverage" {
			add(b.alternative(r, alternativeFull, a.Target, a.Coverage, code(a.Reason), a.Covered))
		}
	}
	// A row without its own action that lists projected alternatives also lists its
	// recommendation's own, so a clean minimum is not lost beside them.
	if rec != nil && (r.own != nil && r.own.fromPlan || r.own == nil && len(projected) > 0) {
		for _, a := range rec.Alternatives {
			kind := ""
			switch {
			case a.Projected:
				continue
			case a.Kind == "minimum":
				kind = alternativeMinimum
			case a.Kind == "full_coverage":
				kind = alternativeFull
			default:
				continue
			}
			add(b.alternative(r, kind, a.Target, a.Coverage, code(a.Reason), a.Covered))
		}
	}
	if r.own != nil {
		for _, step := range r.own.lower {
			add(b.alternative(r, alternativeMinimum, step.Target, coverageUnknown, "", -1))
		}
	}
	for _, step := range b.higher[r.id] {
		add(b.alternative(r, alternativeFull, step.Target, coverageUnknown, "", -1))
	}
	if rec != nil {
		for _, trial := range rec.Evaluated {
			if _, unsafe := held[trial.Target]; !unsafe {
				continue
			}
			kind := alternativeFull
			if sameLine(s.installed, trial.Target) {
				kind = alternativeWithin
			}
			change := b.policy.ChangeSize(s.installed, trial.Target)
			if change == "" {
				change = changeUnknown
			}
			add(Alternative{Kind: kind, Target: trial.Target, Change: change,
				Status: coverageUnknown, Reason: reasonIntroducesAffected})
		}
	}
	out = b.nearestFullCoverage(out, projected)
	// Rule: a planner can act only on a clean alternative, so one that introduces affected
	// versions or whose advisory coverage is partial ranks after every clean one; the order
	// above holds inside each group.
	slices.SortStableFunc(out, func(x, y Alternative) int { return boolRank(unusable(x)) - boolRank(unusable(y)) })
	if len(out) > capAlternatives {
		out = out[:capAlternatives]
	}
	for _, a := range out {
		if a.Leaves == nil {
			notes = append(notes, NoteAlternativeLeaves)
			break
		}
	}
	return out, notes
}

// withinLine picks, among the evaluated releases that found a candidate, are eligible and name
// a target, the one inside the installed line with the highest coverage, the lowest on a tie.
// evaluated reports whether any release of the installed line was evaluated at all.
func (b *projectBuilder) withinLine(s *subject, rec *facts.Recommendation) (*trial, bool) {
	if rec == nil {
		return nil, false
	}
	var best *trial
	evaluated := false
	for i := range rec.Evaluated {
		t := &rec.Evaluated[i]
		if t.Target == "" {
			// The in-place trial, with the controller where it is, is a trial of the installed line.
			evaluated = true
			continue
		}
		if !sameLine(s.installed, t.Target) {
			continue
		}
		evaluated = true
		if t.Status != "candidate-found" || t.Eligibility != "eligible" {
			continue
		}
		if best == nil || t.Covered > best.Covered || t.Covered == best.Covered && b.compare(t.Target, best.Target) < 0 {
			best = t
		}
	}
	return best, evaluated
}

// alternative counts one alternative as if it were the only action applied: clears is the
// coordinated trial's covered copies reachable from the dependency, leaves the reachable
// affected copies minus them. Without a replayable trial only the stored count is known.
func (b *projectBuilder) alternative(r *row, kind, target, coverage, reason string, stored int) Alternative {
	s := r.subject
	a := Alternative{Kind: kind, Target: target, Change: b.policy.ChangeSize(s.installed, target), Status: coverageOrUnknown(coverage)}
	if reason != "" && reason != "unknown" {
		a.Reason = reason
	}
	if a.Change == "" {
		a.Change = changeUnknown
	}
	reachable := b.reachable(s.id)
	if b.in.Trial != nil {
		if covered, ok := b.in.Trial(b.index, s.location, target); ok {
			clears, left := 0, []*copyInfo{}
			for _, c := range reachable {
				if slices.Contains(covered, c.c.Location) {
					clears++
				} else {
					left = append(left, c)
				}
			}
			a.Clears = clears
			n := len(left)
			a.Leaves = &n
			if n > 0 {
				a.LeavesWorst = worstOf(left)
			}
			return a
		}
	}
	if stored > 0 {
		a.Clears = min(stored, len(reachable))
	}
	return a
}

func coverageOrUnknown(coverage string) string {
	switch coverage {
	case "complete", "partial":
		return coverage
	}
	return coverageUnknown
}

// projectedAlternatives lists a recommendation's projected alternatives.
func projectedAlternatives(rec *facts.Recommendation) []facts.RecommendationAlternative {
	if rec == nil {
		return nil
	}
	var out []facts.RecommendationAlternative
	for _, a := range rec.Alternatives {
		if a.Projected {
			out = append(out, a)
		}
	}
	return out
}

func hasIntroductions(rec *facts.Recommendation) bool {
	return rec != nil && slices.ContainsFunc(rec.Evaluated, func(t facts.RecommendationTrial) bool {
		return slices.Contains(t.Held, reasonIntroducesAffected)
	})
}

// unusable reports an alternative a planner cannot act on as it stands.
func unusable(a Alternative) bool {
	return a.Reason == reasonIntroducesAffected || a.Reason == "advisory_scope_partial"
}

func boolRank(v bool) int {
	if v {
		return 1
	}
	return 0
}

// nearestFullCoverage drops a full-coverage alternative when another on a nearer line clears
// the same number of copies and either of the two is projected.
func (b *projectBuilder) nearestFullCoverage(alts []Alternative, projected []facts.RecommendationAlternative) []Alternative {
	isProjected := func(target string) bool {
		return slices.ContainsFunc(projected, func(p facts.RecommendationAlternative) bool { return p.Target == target })
	}
	all := slices.Clone(alts)
	return slices.DeleteFunc(alts, func(a Alternative) bool {
		return a.Kind == alternativeFull && slices.ContainsFunc(all, func(o Alternative) bool {
			return o.Kind == alternativeFull && o.Target != a.Target && o.Clears == a.Clears && b.compare(o.Target, a.Target) < 0 &&
				(isProjected(a.Target) || isProjected(o.Target))
		})
	})
}
