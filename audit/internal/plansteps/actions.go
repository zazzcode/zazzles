package plansteps

import (
	"fmt"
	"path"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

const planActions = "plan.actions["

// action is one action of the consolidated plan. held says that a row, a member or a step has it.
type action struct {
	facts.PlanAction
	source string
	held   bool
}

// step is the ID of the step that is made from the action alone.
func (a action) step() string { return a.Action + ":" + a.Location }

// nextStep is a step that Audit names for a copy that the plan leaves open.
type nextStep struct {
	facts.RecommendationStep
	entry facts.RecommendationCopy
}

func newPlanner(s Source) *planner {
	p := &planner{Source: s, of: remediationplan.OfPackages}
	if s.CopiesComputed {
		p.of = remediationplan.OfAffectedCopies
	}
	if s.Candidates == nil || s.Candidates.Plan == nil {
		return p
	}
	for i, a := range s.Candidates.Plan.Actions {
		p.actions = append(p.actions, action{PlanAction: a, source: fmt.Sprintf("%s%d]", planActions, i)})
		p.raises = p.raises || planWords[a.Action] == raisesRuntime
	}
	if base := s.Candidates.Runtime; base != nil && base.Current == "" {
		p.raises = p.raises || base.Evaluated != "" || len(base.Projections) > 0
	}
	for _, entry := range s.Candidates.Plan.Remaining {
		for _, step := range entry.NextSteps {
			p.next = append(p.next, nextStep{step, entry})
		}
	}
	return p
}

// declares says whether an edge is a declaration in a manifest of the project.
func declares(e facts.Edge) bool { return e.From == "" && e.Manifest != "" }

// manifest is the path of a declaration's file from the root of the target. An edge has it from the
// project's folder.
func (p *planner) manifest(e facts.Edge) string { return path.Join(p.Dir, e.Manifest) }

// movesDeclared says whether an action moves a declared dependency's own copy.
func movesDeclared(a facts.PlanAction) bool {
	return a.Declaration != "" || slices.ContainsFunc(a.Selectors, declares)
}

// need says what the plan saved about the runtime of an action's release.
func (p *planner) need(a facts.PlanAction) need {
	switch {
	case a.PrerequisiteReason == "current_runtime_unknown":
		return need{remediationplan.RuntimeNotVerified, remediationplan.ReasonRuntimeNotStated}
	case !p.raises || a.Prerequisite == "":
		return need{state: remediationplan.RuntimeMet}
	case a.PrerequisiteReason == "":
		return need{state: remediationplan.RuntimeNeeded}
	}
	return need{remediationplan.RuntimeNotVerified, remediationplan.ReasonRuntimeRequirementUnknown}
}

// fromActions makes the steps of a project whose installed copies are not known. The plan judged
// them together, so it has a count and no single action has one.
func (p *planner) fromActions() (remediationplan.Count, string) {
	declared := map[string][]string{}
	for _, a := range p.actions {
		if a.about() {
			for _, id := range a.Recommendations {
				declared[id] = append(declared[id], a.step())
			}
		}
	}
	for i := range p.actions {
		a := &p.actions[i]
		switch {
		case a.becomes() == raisesRuntime:
			a.held = true
			p.raise(a.source, a.Target)
		case a.Target != "":
			a.held = true
			s := p.actionStep(*a)
			if a.about() {
				// A joint recommendation is about several declared dependencies, which move together.
				for _, id := range a.Recommendations {
					s.Needs = union(s.Needs, declared[id])
				}
				s.Needs = slices.DeleteFunc(s.Needs, func(id string) bool { return id == s.ID })
			} else {
				s.Needs = following(a.Recommendations, declared)
			}
			p.steps = append(p.steps, s)
		}
	}
	p.joinSets()
	unbalanced := p.carryRest(nil, nil)
	p.notConfirmed()
	return p.count(p.clearedPackages(), remediationplan.BasisEvaluated), unbalanced
}

// clearedPackages counts the packages that the plan clears. A package can have several copies, also in several
// lockfiles. It counts once, and only when no copy of it stays open.
func (s Source) clearedPackages() int {
	plan := s.Candidates.Plan
	if plan == nil {
		return 0
	}
	records := map[string]facts.RecordKey{}
	for _, a := range s.Candidates.Assessments {
		records[a.Location] = a.Record
	}
	var cleared []facts.RecordKey
	for _, location := range plan.Covered {
		record, known := records[location]
		if !known {
			record.Name = location // It counts for itself.
		}
		same := func(key facts.RecordKey) bool { return s.samePackage(key, record) }
		if !slices.ContainsFunc(cleared, same) &&
			!slices.ContainsFunc(plan.Remaining, func(c facts.RecommendationCopy) bool { return same(keyOf(c.Record, c.Name, c.Version)) }) {
			cleared = append(cleared, record)
		}
	}
	return len(cleared)
}

// notConfirmed says at each step what the plan asks to check before its fix is trusted. A row has that from the
// digest, and these steps have no row.
func (p *planner) notConfirmed() {
	if p.Candidates.Plan == nil {
		return
	}
	for _, u := range p.Candidates.Plan.Unconfirmed {
		reason, look := remediationplan.ReasonClearsUnconfirmed, p.inLockfile(u.Package)
		if u.Reason == facts.ReasonCanBeRefused {
			reason, look = remediationplan.ReasonCanBeRefused, u.Refuses
		}
		for _, a := range p.actions {
			for i := range p.steps {
				s := &p.steps[i]
				if a.Location == u.Location && slices.ContainsFunc(s.Moves, func(m remediationplan.Move) bool { return m.Name == a.Package && m.To == a.Target }) {
					s.say(aboutClears, reason, look)
				}
			}
		}
	}
}

// joinSets makes each step of a joint recommendation of the plan need all the others: they hold together only.
func (p *planner) joinSets() {
	if p.Candidates == nil || p.Candidates.Plan == nil {
		return
	}
	for _, id := range p.Candidates.Plan.Joint {
		var set []string
		for _, s := range p.steps {
			if slices.Contains(s.recommendations, id) {
				set = append(set, s.ID)
			}
		}
		for i := range p.steps {
			if s := &p.steps[i]; slices.Contains(set, s.ID) {
				s.Needs = slices.DeleteFunc(union(s.Needs, set), func(id string) bool { return id == s.ID })
			}
		}
	}
}

func (p *planner) actionStep(a action) made {
	kind := remediationplan.KindRefresh
	if a.ManifestEdit {
		kind = remediationplan.KindChange
	}
	s := p.newStep(a.step(), a.source, kind, a.Package)
	s.recommendations = a.Recommendations
	if a.about() {
		s.about = a.Recommendations
	}
	line := p.line(a.ChangeSize, a.Current)
	if movesDeclared(a.PlanAction) {
		s.Line = line
	}
	s.move(a.Package, a.Current, a.Target, line)
	for _, f := range a.Follows {
		s.move(f.Package, f.Current, f.Target, p.line(p.size(f.Current, f.Target), f.Current))
	}
	for _, e := range a.ManifestEdits {
		s.Edits = append(s.Edits, remediationplan.Edit{File: p.manifest(e), Value: e.Name, Before: e.Range, Target: a.Target})
	}
	if len(s.Edits) == 0 {
		s.Edits = []remediationplan.Edit{{File: p.Lockfile, Value: a.Package, Before: a.Current, Target: a.Target}}
	}
	p.waits(&s, p.need(a.PlanAction), "", a.Package+" "+a.Target)
	s.Clears = p.openCount(inPlan + a.source)
	return s
}

// carryRest gives each action that no step holds to the step that carries it. A removal can have taken
// the place of the upgrade that a recommendation is about (replaced), or of another action that it asks
// for. Where that holds for every recommendation that asks for an action (without), and no step carries
// the action, it is not applied. An action that edits a manifest is never a side effect of another step,
// nor of a removal: it is lost, unless it takes a value out. It returns the first action that is lost.
func (p *planner) carryRest(replaced, without []string) string {
	applied := func(id string) bool { return !slices.Contains(without, id) }
	for i := range p.actions {
		a := p.actions[i]
		if a.held {
			continue
		}
		at := p.carrier(a, replaced)
		switch {
		case a.becomes() == removesValue:
			if !p.removeValues(a, at) {
				return p.lost(a)
			}
		case a.ManifestEdit || len(a.Recommendations) == 0:
			return p.lost(a)
		case at >= 0:
			s := &p.steps[at]
			s.move(a.Package, a.Current, a.Target, p.line(a.ChangeSize, a.Current))
			p.waits(s, p.need(a.PlanAction), "", a.Package+" "+a.Target)
		case slices.ContainsFunc(a.Recommendations, applied):
			return p.lost(a)
		}
	}
	return ""
}

func (p *planner) lost(a action) string {
	return fmt.Sprintf("%s%s: no step has the %s of %s", inPlan, a.source, a.Action, a.Package)
}

// carrier finds the step that carries an action, or gives -1. Of the steps that hold an action of one of
// its recommendations it is the one that Audit credits with the copy. Where no such step has the credit,
// it is the step that moves the declaration which a recommendation is about, one of the plan before one of
// a next step. Else it is the first step of a recommendation that no removal replaced.
func (p *planner) carrier(a action, replaced []string) int {
	asking := slices.DeleteFunc(slices.Clone(a.Recommendations), func(id string) bool { return slices.Contains(replaced, id) })
	for _, carries := range []func(made) bool{
		func(s made) bool { return common(s.recommendations, a.Recommendations) && p.clears(s, a.Location) },
		func(s made) bool { return common(s.about, a.Recommendations) && !s.later },
		func(s made) bool { return common(s.about, a.Recommendations) },
		func(s made) bool { return common(s.recommendations, asking) },
	} {
		if at := slices.IndexFunc(p.steps, carries); at >= 0 {
			return at
		}
	}
	return -1
}

// clears says whether Audit credits the copy at a location to the row that a step was made from.
func (p *planner) clears(s made, location string) bool {
	i := slices.IndexFunc(p.Records, func(r digest.Record) bool { return r.ID == s.Source })
	return i >= 0 && slices.ContainsFunc(cleared(p.Records[i]).Refs, func(id string) bool { return p.locationOf(id) == location })
}

func common(a, b []string) bool {
	return slices.ContainsFunc(a, func(id string) bool { return slices.Contains(b, id) })
}
