package workflow

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

func consume[T any](event Event, expectedRole, role string, accept func(T) error) error {
	if role != expectedRole {
		return fmt.Errorf("%s requires %s authority", event.Action, expectedRole)
	}
	value, err := Decode[T](event.Data)
	if err != nil {
		return fmt.Errorf("invalid %s payload: %w", event.Action, err)
	}
	return accept(value)
}

func (s *State) transition(actor Actor, e Event) error {
	switch e.Action {
	case "draft-review":
		if e.Finding != "" {
			return errors.New("draft review identifies its entire finding set")
		}
		return consume(e, "reviewer", actor.Role, s.reviewDraft)
	case "draft-approve":
		if e.Finding != "" {
			return errors.New("draft approval uses the exact packet digest")
		}
		return consume(e, "operator", actor.Role, s.approveDraft)
	case "intake":
		if e.Finding != "" {
			return errors.New("unexpected finding on inventory")
		}
		return consume(e, "verifier", actor.Role, s.inventory)
	case "rebase":
		if e.Finding != "" {
			return errors.New("unexpected finding on rebase")
		}
		return consume(e, "operator", actor.Role, s.rebase)
	case "finalize":
		if e.Finding != "" {
			return errors.New("unexpected finding on finalization")
		}
		return consume(e, "verifier", actor.Role, s.finalize)
	}
	item := s.Items[e.Finding]
	if item == nil {
		return errors.New("unknown finding")
	}
	if actor.Role == "lead" && item.Owner != actor.ID {
		return errors.New("finding assigned to another lead")
	}
	if item.Disposition == "recheck" {
		switch e.Action {
		case "reaffirm":
			return consume(e, "verifier", actor.Role, func(v Verification) error { return s.reaffirm(item, v) })
		case "reopen":
			return consume(e, "verifier", actor.Role, func(v Refactor) error {
				if !isDigest(v.Evidence) || !label(v.Impact) {
					return errors.New("reopen requires observed regression or incomplete proof")
				}
				item.Disposition, item.Candidate, item.verifiedBefore = "open", "", ""
				item.Rounds = 0
				clear(item.reviewers)
				resetWork(item)
				return nil
			})
		default:
			return errors.New("reverify the finding on the rebased tree")
		}
	}
	if item.GroupedBy != "" && item.Disposition == "open" {
		return errors.New("finding belongs to an active parent-upgrade group")
	}
	if item.Disposition == "verified" {
		return errors.New("finding already verified")
	}
	if item.Blocker != nil && e.Action != "resume" {
		return errors.New("retry trigger required for blocked finding")
	}
	if item.execution != nil && e.Action != "dispatch" && e.Action != "applied" && e.Action != "resolve" && e.Action != "verify" {
		return errors.New("reconcile existing execution first")
	}
	switch e.Action {
	case "plan":
		return consume(e, "lead", actor.Role, func(plan Plan) error {
			if err := s.checkGroup(item, plan); err != nil {
				return err
			}
			return item.plan(plan)
		})
	case "refactor":
		return consume(e, "lead", actor.Role, item.refactor)
	case "artifact":
		return consume(e, "lead", actor.Role, item.artifact)
	case "review":
		return consume(e, "reviewer", actor.Role, func(v Review) error { return item.review(v, actor.ID) })
	case "approve":
		return consume(e, "operator", actor.Role, item.approve)
	case "request-changes", "decline":
		return consume(e, "operator", actor.Role, item.reject)

	case "coverage":
		return consume(e, "verifier", actor.Role, item.setCoverage)
	case "baseline":
		return consume(e, "verifier", actor.Role, func(v Behavior) error { return item.setBaseline(v, s.Base) })
	case "choose-trial":
		return consume(e, "lead", actor.Role, func(v TrialChoice) error {
			if !s.covered(item.Project) {
				return errors.New("project scope evidence unavailable")
			}
			return item.chooseTrial(v, s.Base)
		})
	case "trial":
		if !s.covered(item.Project) {
			return errors.New("project scope evidence unavailable")
		}
		return consume(e, "verifier", actor.Role, func(v Trial) error { return item.trial(v, s.Base) })
	case "begin":
		return consume(e, "executor", actor.Role, func(v Execution) error { return s.begin(item, v) })
	case "dispatch":
		return consume(e, "executor", actor.Role, func(v Execution) error {
			if err := s.beginPrerequisites(item); err != nil {
				return err
			}
			return item.dispatch(v, e.ID)
		})
	case "applied":
		return consume(e, "executor", actor.Role, item.markApplied)
	case "resolve":
		return consume(e, "verifier", actor.Role, func(v Resolve) error {
			if err := item.resolve(v, s.Base); err != nil {
				return err
			}
			if item.execution == nil {
				for _, id := range item.Plan.Covers {
					s.Items[id].GroupedBy = ""
				}
			}
			return nil
		})
	case "verify":
		return consume(e, "verifier", actor.Role, func(v Verification) error { return s.verify(item, v) })
	case "block":
		return consume(e, "lead", actor.Role, func(v Blocker) error { return item.block(v, s.Base) })
	case "resume":
		return consume(e, "lead", actor.Role, item.resume)
	default:
		return errors.New("unknown workflow action")
	}
}

func (i *Item) plan(plan Plan) error {
	if i.Capped {
		return errors.New("plan lineage stopped at review cap")
	}
	if !isDigest(plan.Digest) || plan.Digest == i.Plan.Digest || !slices.Contains(i.Routes, plan.Route) {
		return errors.New("invalid, repeated or unlisted plan")
	}
	if i.Rounds == 3 {
		return errors.New("plan lineage stopped at review cap")
	}
	if i.Plan.Route != plan.Route || !sameMembers(i.Plan.Covers, plan.Covers) {
		i.Trial = nil
	}
	i.Plan, i.PlanReview = plan, Review{}
	if routeKind(plan.Route) != DependencyOnly && !i.Refactor {
		i.Refactor = true
		i.Tasks = []string{"design", "coverage", "migration"}
		i.baseline = nil
	}
	delete(i.artifacts, "spec")
	delete(i.reviews, "spec")
	delete(i.approvals, "spec")
	return nil
}

func (i *Item) refactor(refactor Refactor) error {
	if !isDigest(refactor.Evidence) ||
		!slices.Contains([]string{"routine", "public-api", "auth", "data", "runtime", "trust", "irreversible"}, refactor.Impact) {
		return errors.New("invalid refactor diagnosis")
	}
	if i.diagnosis == refactor {
		return nil
	}
	i.Refactor, i.impact, i.diagnosis = true, refactor.Impact, refactor
	i.Tasks = []string{"design", "coverage", "migration"}
	i.baseline, i.coverage, i.Trial = nil, nil, nil
	clear(i.artifacts)
	clear(i.reviews)
	clear(i.approvals)
	return nil
}

func (i *Item) artifact(a Artifact) error {
	if !isDigest(a.Digest) || i.artifacts[a.Kind] == a {
		return errors.New("invalid or repeated artifact")
	}
	switch a.Kind {
	case "design":
		if !isDigest(i.diagnosis.Evidence) {
			return errors.New("design requires recorded refactor impact and evidence")
		}
		for _, kind := range []string{"test-spec", "spec"} {
			delete(i.artifacts, kind)
			delete(i.reviews, kind)
			delete(i.approvals, kind)
		}
		i.coverage, i.baseline = nil, nil
		i.Tasks = []string{"design", "coverage", "migration"}
	case "test-spec":
		if i.coverage == nil || !i.coverage.Gaps {
			return errors.New("test-spec requires a recorded coverage gap")
		}
		i.baseline = nil
		delete(i.artifacts, "spec")
		delete(i.reviews, "spec")
		delete(i.approvals, "spec")
	case "spec":
		if i.PlanReview.Verdict != "ready" || i.baseline == nil || i.Trial == nil || !i.Trial.Passed ||
			(i.Refactor && !i.reviewed("design")) {
			return errors.New("spec requires a ready plan, qualifying trial and baseline proof")
		}
	default:
		return errors.New("unknown artifact kind")
	}
	i.artifacts[a.Kind] = a
	delete(i.reviews, a.Kind)
	delete(i.approvals, a.Kind)
	return nil
}

func (i *Item) review(v Review, reviewer string) error {
	if !isDigest(v.Digest) || !isDigest(v.Evidence) ||
		!(v.Verdict == "ready" && v.Cause == "" || v.Verdict == "revise" &&
			slices.Contains([]string{"text", "check", "trial"}, v.Cause)) {
		return errors.New("invalid review verdict")
	}
	if v.Kind != "plan" {
		if v.Digest != i.artifacts[v.Kind].Digest || i.reviews[v.Kind].Verdict != "" {
			return errors.New("review requires an unreviewed exact artifact")
		}
		i.reviews[v.Kind] = v
		i.invalidateProof(v)
		return nil
	}
	if i.Capped || v.Digest != i.Plan.Digest || i.PlanReview.Verdict != "" || i.Rounds >= 3 {
		return errors.New("plan review requires an eligible exact revision")
	}
	if i.reviewers[reviewer] {
		return errors.New("plan requires a fresh reviewer")
	}
	i.reviewers[reviewer], i.PlanReview = true, v
	i.Rounds++
	if v.Verdict == "revise" {
		i.invalidateProof(v)
		i.Capped = i.Rounds == 3 || i.Rounds == 2 && v.Cause != "text"
	}
	return nil
}

func (i *Item) invalidateProof(v Review) {
	if v.Verdict == "revise" && (v.Cause == "check" || v.Cause == "trial") {
		i.rejectTrial()
		if v.Cause == "check" {
			i.baseline = nil
		}
	}
}

func (i *Item) reject(r OperatorReview) error {
	a := r.Artifact
	if (a.Kind != "spec" && a.Kind != "test-spec") || !isDigest(a.Digest) || i.artifacts[a.Kind] != a ||
		!isDigest(r.Evidence) || !label(r.Reason) || i.humanVetoes[a].Evidence != "" {
		return errors.New("operator decision requires an exact current specification and reason")
	}
	delete(i.approvals, a.Kind)
	i.humanVetoes[a] = r
	return nil
}

func (i *Item) approve(a Artifact) error {
	if i.humanVetoes[a].Evidence != "" {
		return errors.New("operator decision requires a revised specification")
	}
	if a.Kind != "spec" && a.Kind != "test-spec" {
		return errors.New("unsupported approval subject")
	}
	if !i.reviewed(a.Kind) || a != i.artifacts[a.Kind] || i.approvals[a.Kind] != "" {
		return errors.New("approval requires the exact reviewed digest and scope")
	}
	i.approvals[a.Kind] = a.Digest
	return nil
}

func (i *Item) reviewed(kind string) bool {
	v := i.reviews[kind]
	return v.Verdict == "ready" && v.Digest == i.artifacts[kind].Digest
}

func (i *Item) setCoverage(c Coverage) error {
	if !i.Refactor || !i.reviewed("design") || !isDigest(c.Check) || !isDigest(c.Evidence) || i.coverage != nil {
		return errors.New("coverage requires exact reviewed design")
	}
	i.coverage = &c
	if c.Gaps {
		i.Tasks = append(i.Tasks, "tests")
	}
	return nil
}

func (i *Item) setBaseline(b Behavior, base string) error {
	if !validBehavior(b, base) {
		return errors.New("baseline behavior was not proved")
	}
	if i.Refactor {
		if i.coverage == nil || i.coverage.Check != b.Check {
			return errors.New("baseline requires exact coverage checks")
		}
		if i.coverage.Gaps && (!i.reviewed("test-spec") || i.approvals["test-spec"] == "" || !b.Negative) {
			return errors.New("baseline requires approved test-spec and negative control")
		}
	}
	if i.baseline != nil && *i.baseline != b {
		delete(i.artifacts, "spec")
		delete(i.reviews, "spec")
		delete(i.approvals, "spec")
	}
	i.baseline = &b
	return nil
}

func validBehavior(b Behavior, tree string) bool {
	return b.Tree == tree && isDigest(b.Check) && isDigest(b.Evidence) && b.Setup &&
		b.Cases > 0 && b.Cases == b.Passed
}

func (i *Item) trial(t Trial, base string) error {
	if i.Capped || i.Plan.Route == "" || t.Route != i.Plan.Route || t.Base != base || !isDigest(t.Inputs) ||
		!isDigest(t.Evidence) || t.Passed && (!isDigest(t.Candidate) || t.Candidate == t.Base || t.Failure != "") ||
		!t.Passed && (t.Candidate != "" || t.NativeItem != "" || !label(t.Failure)) ||
		t.NativeItem != "" && (!isDigest(t.NativeItem) || t.Change != nil) {
		return errors.New("invalid, ineligible or unbound trial")
	}
	if t.Passed && len(i.Plan.Covers) != 0 && (!unique(t.Targets) ||
		!sameMembers(t.Targets, append([]string{i.ID}, i.Plan.Covers...))) {
		return errors.New("passing grouped trial must qualify every finding")
	}
	if _, exists := i.attempts[t.Evidence]; exists {
		return errors.New("trial evidence was already recorded")
	}
	for _, other := range i.attempts {
		if other.Base == t.Base && other.Route == t.Route && other.Inputs == t.Inputs {
			return errors.New("trial requires changed inputs")
		}
	}
	if t.Change != nil {
		if err := i.refactor(*t.Change); err != nil {
			return err
		}
	}
	i.attempts[t.Evidence], i.latest[t.Base+"\x00"+t.Route] = t, t.Evidence
	i.Trial = &t
	delete(i.artifacts, "spec")
	delete(i.reviews, "spec")
	delete(i.approvals, "spec")
	return nil
}

func (i *Item) chooseTrial(choice TrialChoice, base string) error {
	t, found := i.attempts[choice.Evidence]
	if i.Capped || !found || !t.Passed || i.rejectedTrials[t.Evidence] || t.Base != base ||
		t.Route != i.Plan.Route || !label(choice.Reason) ||
		len(i.Plan.Covers) != 0 && !sameMembers(t.Targets, append([]string{i.ID}, i.Plan.Covers...)) {
		return errors.New("trial choice requires a qualified same-base alternative and rationale")
	}
	if i.Trial == nil || i.Trial.Evidence != t.Evidence {
		i.Trial = &t
		delete(i.artifacts, "spec")
		delete(i.reviews, "spec")
		delete(i.approvals, "spec")
	}
	return nil
}

func (i *Item) rejectTrial() {
	if i.Trial != nil {
		i.rejectedTrials[i.Trial.Evidence] = true
		i.Trial = nil
	}
}

func (i *Item) needsHuman(policy string) bool {
	return i.Refactor && (policy == "all" || policy == "consequential" && i.impact != "routine")
}

func (s *State) beginPrerequisites(i *Item) error {
	if !s.Input.Execute {
		return errors.New("local execution grant required")
	}
	if i.Capped || i.PlanReview.Verdict != "ready" || !i.reviewed("spec") ||
		i.Trial == nil || !i.Trial.Passed || i.Trial.Base != s.Base || i.baseline == nil {
		return errors.New("execution requires a ready plan, spec, baseline and trial")
	}
	if i.humanVetoes[i.artifacts["spec"]].Evidence != "" {
		return errors.New("operator requested a revised specification")
	}
	if i.needsHuman(s.Input.Policy) && i.approvals["spec"] != i.artifacts["spec"].Digest {
		return errors.New("exact human approval required")
	}
	if !s.covered(i.Project) {
		return errors.New("project scope evidence unavailable")
	}
	if err := s.checkGroup(i, i.Plan); err != nil {
		return err
	}
	for _, d := range i.DependsOn {
		if s.Items[d].Disposition != "verified" {
			return fmt.Errorf("finding dependency %s is open", d)
		}
	}
	lockedBy := ""
	for _, other := range s.Items {
		if i != other && other.execution != nil && overlap(i.Paths, other.Paths) && (lockedBy == "" || other.ID < lockedBy) {
			lockedBy = other.ID
		}
	}
	if lockedBy != "" {
		return fmt.Errorf("shared paths held by %s; reconcile execution or rebase", lockedBy)
	}
	return nil
}

func (s *State) begin(i *Item, e Execution) error {
	if err := s.beginPrerequisites(i); err != nil {
		return err
	}
	if i.Trial.Candidate != e.Candidate || i.Trial.NativeItem != e.NativeItem || i.artifacts["spec"].Digest != e.Spec {
		return errors.New("execution differs from reviewed spec or exact trial")
	}
	if e.NativeItem != "" && (!isDigest(e.NativeItem) || s.Input.TargetRoot == "" || i.Refactor) {
		return errors.New("native item requires a pinned target and dependency-only route")
	}
	i.execution = &e
	for _, id := range i.Plan.Covers {
		s.Items[id].GroupedBy = i.ID
	}
	return nil
}

func (s *State) checkGroup(item *Item, plan Plan) error {
	if len(plan.Covers) == 0 {
		return nil
	}
	if plan.Route != "parent-upgrade" || !unique(plan.Covers) {
		return errors.New("only a parent-upgrade can group distinct related findings")
	}
	for _, id := range plan.Covers {
		child := s.Items[id]
		if child == nil || child == item || child.Owner != item.Owner || child.Project != item.Project ||
			child.Disposition != "open" || child.Capped || child.Refactor || child.Blocker != nil ||
			child.Plan.Digest != "" || child.GroupedBy != "" && child.GroupedBy != item.ID ||
			!slices.Contains(child.Routes, "parent-upgrade") {
			return errors.New("group requires eligible, independently unplanned child findings")
		}
		if child.baseline != nil && (item.baseline == nil || *child.baseline != *item.baseline) {
			return errors.New("group would discard a distinct child behavior baseline")
		}
		for _, p := range child.Paths {
			if !slices.Contains(item.Paths, p) {
				return errors.New("child finding has paths outside parent scope")
			}
		}
		for _, prerequisite := range child.DependsOn {
			if s.Items[prerequisite].Disposition != "verified" {
				return errors.New("child finding has an unresolved prerequisite")
			}
		}
	}
	return nil
}

func overlap(a, b []string) bool {
	for _, x := range a {
		for _, y := range b {
			if x == "." || y == "." || x == y || strings.HasPrefix(x, y+"/") || strings.HasPrefix(y, x+"/") {
				return true
			}
		}
	}
	return false
}

func (i *Item) dispatch(e Execution, claim string) error {
	if i.execution == nil || e != *i.execution || !isDigest(e.NativeItem) || i.dispatchClaim != "" || i.applied {
		return errors.New("dispatch requires an exact unused native execution intent")
	}
	i.dispatchClaim = claim
	return nil
}

func (i *Item) markApplied(e Execution) error {
	if i.execution == nil || *i.execution != e || i.applied || e.NativeItem != "" {
		return errors.New("applied result requires matching outstanding intent")
	}
	i.applied = true
	return nil
}

func (i *Item) resolve(r Resolve, base string) error {
	if i.execution == nil || *i.execution != r.Execution || !isDigest(r.Evidence) {
		return errors.New("recovery requires exact unresolved intent and evidence")
	}
	switch r.Outcome {
	case "applied":
		if i.applied || r.ObservedTree != i.execution.Candidate || i.execution.NativeItem != "" && i.dispatchClaim == "" {
			return errors.New("recovery did not observe the exact candidate")
		}
		i.applied = true
	case "absent", "restored":
		if (r.Outcome == "restored") != i.applied || r.ObservedTree != base {
			return errors.New("recovery did not observe the unchanged or restored base")
		}
		i.execution, i.dispatchClaim, i.applied = nil, "", false
		if r.Outcome == "restored" {
			i.rejectTrial()
			delete(i.artifacts, "spec")
			delete(i.reviews, "spec")
			delete(i.approvals, "spec")
		}
	default:
		return errors.New("unknown effect; retain the execution intent")
	}
	return nil
}

func (i *Item) block(b Blocker, base string) error {
	if i.execution != nil || b.Owner != i.Owner || !label(b.Failure) || !label(b.Capability) ||
		!label(b.Next) || !label(b.Trigger) || !unique(b.Alternatives) || !unique(b.Paths) || len(b.Paths) == 0 {
		return errors.New("blocker requires an exact failure, evidence, owner and recovery trigger")
	}
	for _, p := range b.Paths {
		if !slices.Contains(i.Paths, p) {
			return errors.New("blocker path is outside finding scope")
		}
	}
	rejected := map[string]bool{}
	for _, evidence := range b.Alternatives {
		trial, found := i.attempts[evidence]
		if !found || trial.Passed || trial.Base != base || i.latest[base+"\x00"+trial.Route] != evidence {
			return errors.New("blocker requires verified failed trials on current base")
		}
		rejected[trial.Route] = true
	}
	for _, attempt := range i.attempts {
		if attempt.Base == base && attempt.Passed && !i.rejectedTrials[attempt.Evidence] {
			return errors.New("a qualified route remains on the current base")
		}
	}
	if len(rejected) != len(i.Routes) {
		return errors.New("technical routes remain to be evaluated")
	}
	i.Blocker, i.Disposition = &b, "blocked"
	return nil
}

func (i *Item) resume(r Resume) error {
	if i.Blocker == nil || i.Blocker.Trigger != r.Trigger || !isDigest(r.Evidence) ||
		i.resumes[r.Evidence] || slices.Contains(i.Blocker.Alternatives, r.Evidence) {
		return errors.New("resume requires the recorded trigger and changed input")
	}
	i.resumes[r.Evidence] = true
	i.Blocker, i.Trial, i.Disposition = nil, nil, "open"
	return nil
}
