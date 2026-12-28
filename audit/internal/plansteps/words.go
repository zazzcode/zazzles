package plansteps

import (
	"fmt"
	"slices"

	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// outcome is what an action word of Audit becomes in the record. A word is data of the plan. Where
// a property of the action decides, such as its target or the manifest that it edits, the adapter
// reads the property, and the word says only what the property does not.
type outcome int

const (
	_ outcome = iota // the table does not have the word
	// ownMove moves the declared dependency that the recommendation is about.
	ownMove
	// moveAlong moves, or resolves again, another package of the same recommendation.
	moveAlong
	// raisesRuntime gives an entry of the runtimes and no step.
	raisesRuntime
	// removesValue takes a value of the project's own, its override, out of a manifest.
	removesValue
	// refreshesCopy and forcesCopy give a member of the refresh or of the override set.
	refreshesCopy
	forcesCopy
	// changesRow changes a declaration, and the row of that declaration is the step.
	changesRow
	// namesNoStep says why there is no release to go to.
	namesNoStep
)

// planWords has every word that Audit puts into plan.actions, and stepWords every word of
// plan.remaining[].next_steps.
var (
	planWords = map[string]outcome{
		"range-refresh":         ownMove,
		"direct-upgrade":        ownMove,
		"parent-upgrade":        ownMove,
		"bundle-owner-upgrade":  ownMove,
		"intermediate-refresh":  moveAlong,
		"child-refresh":         moveAlong,
		"dependency-resolution": moveAlong,
		"runtime-upgrade":       raisesRuntime,
		"remove-override":       removesValue,
	}
	stepWords = map[string]outcome{
		"refresh":         refreshesCopy,
		"override":        forcesCopy,
		"owner-override":  forcesCopy,
		"manifest-edit":   changesRow,
		"parent-upgrade":  changesRow,
		"owner-upgrade":   changesRow,
		"replace":         namesNoStep,
		"upgrade-blocked": namesNoStep,
	}
)

func (a action) becomes() outcome { return planWords[a.Action] }

// about says whether the recommendations of an action are about the declaration of the copy that it
// moves. Each recommendation is about one declared dependency, and one action moves that
// dependency's own copy. What else it moves comes with it, also where a manifest declares that too.
func (a action) about() bool { return a.becomes() == ownMove && a.Target != "" }

// unknownWord names the first action of the plan, or next step where those are read, whose word no
// table has. Nobody decided what it becomes.
func (p *planner) unknownWord() string {
	for _, a := range p.actions {
		if a.becomes() == 0 {
			return fmt.Sprintf("%s%s: the action %q of %s is not known", inPlan, a.source, a.Action, a.Package)
		}
	}
	for _, n := range p.next {
		if p.CopiesComputed && stepWords[n.Action] == 0 {
			return fmt.Sprintf("%sthe remaining entry of %s: the next step %q is not known", inPlan, n.entry.Name, n.Action)
		}
	}
	return ""
}

// removeValues makes the removing edits of an action: the project's own override, which holds a copy
// at a release that Audit cannot clear. They are edits of the step that carries the recommendation.
// Where no step does, the removal is a step of its own and needs nothing. One override can hold several
// copies, each with an action, and is removed once. It returns false when the action names no value.
//
// Audit credits no step with moving the copy that the override holds, so no step needs the removal.
func (p *planner) removeValues(a action, at int) bool {
	var edits []remediationplan.Edit
	for _, e := range a.ManifestEdits {
		edit := remediationplan.Edit{File: p.manifest(e), Value: e.Name, Before: e.Range, Removes: true}
		if !slices.Contains(p.removed, edit) {
			edits = append(edits, edit)
		}
	}
	if len(edits) == 0 {
		return len(a.ManifestEdits) > 0
	}
	p.removed = append(p.removed, edits...)
	if at < 0 {
		s := p.newStep(a.step(), a.source, remediationplan.KindRemove, a.Package)
		s.Clears = p.openCount(inPlan + a.source)
		if p.CopiesComputed {
			s.Clears = p.count(0, remediationplan.BasisCredited)
		}
		p.steps, at = append(p.steps, s), len(p.steps)
	}
	s := &p.steps[at]
	if s.Kind == remediationplan.KindRefresh {
		s.Kind = remediationplan.KindChange // It now changes what a person keeps in a file.
	}
	s.Edits = append(s.Edits, edits...)
	s.say(aboutMoves, remediationplan.ReasonPackageManagerDecides, inPlan+a.source+": what moves without the override of "+a.Package)
	return true
}
