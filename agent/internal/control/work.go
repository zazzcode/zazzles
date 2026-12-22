package control

import (
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
)

func refactor(route string) bool {
	return slices.Contains([]string{"migrate", "runtime", "replace", "remove", "platform", "owned"}, route)
}
func allowedUpgrade(route string) bool {
	return slices.Contains([]string{"patch", "minor", "major", "parent", "refresh"}, route)
}

func (s *State) validatePlan(id string, p *Plan) error {
	w := s.Items[id]
	if p == nil || !filled(p.Spec) || !set(p.Paths) || p.Selected < 0 || p.Selected >= len(p.Trials) {
		return errors.New("missing exact plan, selection or trial")
	}
	if d := w.Design; d != nil {
		if p.Route != d.Route || p.Checks.validate(d.APIs, d.Gaps) != nil || w.Checks != nil && digest(w.Checks) != digest(p.Checks) {
			return errors.New("plan does not cover reviewed design and tests")
		}
	} else if !allowedUpgrade(p.Route) {
		return errors.New("unknown route or migration needs design")
	}
	if err := p.Checks.validate(nil, nil); err != nil {
		return err
	}
	for _, file := range p.Paths {
		if !safe(file) || !slices.Contains(s.Genesis.Paths[id], file) {
			return fmt.Errorf("path outside grant for %s: %s", id, file)
		}
		// A plan without a design changes only manifests and lockfiles, yarn.lock included now
		// that real Yarn confirmed its commands (Audit 22 D-12); precheck's checkYarnLocks admits
		// a yarn.lock only for a Yarn project the gate admitted. Yarn's settings (.yarnrc.yml,
		// .yarnrc) are registry and release-age policy, and Plug'n'Play files and the .yarn
		// folder are generated code and package archives: each still needs a design.
		if w.Design == nil && !slices.Contains([]string{"package.json", "package-lock.json", "pnpm-lock.yaml", "yarn.lock"}, path.Base(file)) {
			return errors.New("source changes require design")
		}
	}
	options := map[string]string{}
	identities := map[string]bool{}
	for _, t := range p.Trials {
		key := t.identity()
		repeated := slices.Contains(w.Failures, key) && (t.Outcome != "fail" || w.FailedTrials[key] != digest(t))
		if !s.validTrial(t) || options[t.Option] != "" || identities[key] || repeated {
			return errors.New("invalid, repeated or stale trial")
		}
		identities[key] = true
		options[t.Option] = t.Commit
	}
	if p.Trials[p.Selected].Outcome != "pass" || p.Comparable && (options["minimum"] == "" || options["latest"] == "") {
		return errors.New("missing successful trial or comparable alternative")
	}
	if p.Comparable && options["minimum"] == options["latest"] {
		return errors.New("identical alternatives")
	}
	return nil
}
func (t Trial) identity() string {
	return digest([]string{t.Base, t.Commit, t.Version, t.Resolver, t.Runtime})
}
func (s *State) validTrial(t Trial) bool {
	return t.Base == s.Genesis.Base && t.Commit != t.Base && commit(t.Commit) && hash(t.Resolver) && hash(t.Runtime) && hash(t.Evidence) && filled(t.Version) &&
		(t.Option == "minimum" || t.Option == "latest" || t.Option == "alternative") && (t.Outcome == "pass" || t.Outcome == "fail")
}
func (w *Item) approval(mode string) bool {
	if w.Plan.Consequential || w.Plan.Trials[w.Plan.Selected].Option != "minimum" || w.Design != nil && (mode == "all" || w.Design.Consequential) {
		return true
	}
	for _, c := range w.Plan.Checks.Cases {
		if c.Before != c.After {
			return true
		}
	}
	return false
}

func (s *State) apply(a Action) error {
	if s.Complete {
		return s.delivery(a)
	}
	if a.Kind == "finish" {
		return s.finish(a)
	}
	if !set(a.IDs) {
		return errors.New("sorted unique finding IDs required")
	}
	if a.Kind == "verify" {
		if err := s.verify(a); err != nil {
			return err
		}
	}
	// A signed action has one review subject. Hash the complete membership
	// once while retaining every member's grant, rejection and trial checks.
	first := s.Items[a.IDs[0]]
	if first == nil {
		return fmt.Errorf("unknown finding %s", a.IDs[0])
	}
	var subject string
	switch a.Kind {
	case "design":
		subject = digest([]any{a.IDs, a.Design})
	case "propose":
		subject = digest([]any{a.IDs, first.Design, a.Plan})
	}
	// Validate each member on a copy before changing any sibling.
	updates := map[string]*Item{}
	for _, id := range a.IDs {
		current := s.Items[id]
		if current == nil {
			return fmt.Errorf("unknown finding %s", id)
		}
		w := *current
		if len(w.Group) > 0 && (w.Group[0] != a.IDs[0] || len(w.Group) != len(a.IDs) || id == a.IDs[0] && !slices.Equal(w.Group, a.IDs)) {
			return errors.New("cannot split active group")
		}
		if a.Kind == "propose" && w.Design != first.Design {
			return errors.New("cannot mix distinct reviewed designs")
		}
		if err := s.transition(&w, id, a, subject); err != nil {
			return fmt.Errorf("%s (%s): %w", id, w.Next, err)
		}
		updates[id] = &w
	}
	if a.Kind == "reopen" {
		if err := s.invalidate(a.IDs, updates); err != nil {
			return err
		}
	}
	maps.Copy(s.Items, updates)
	return nil
}

func (s *State) transition(w *Item, id string, a Action, subject string) error {
	if w.Next == "escalate" || w.Next == "verified" && a.Kind != "reopen" {
		return errors.New("lineage closed for new work")
	}
	if a.Subject != w.Subject {
		return errors.New("stale subject")
	}
	switch a.Kind {
	case "design":
		d := a.Design
		if w.Next != "plan" && w.Next != "design" || d == nil || !refactor(d.Route) || !filled(d.Proposal) || !set(d.APIs) || !set(d.Callers) || len(d.Gaps) > 0 && !set(d.Gaps) {
			return errors.New("missing migration inventory")
		}
		for _, file := range d.Callers {
			if !safe(file) {
				return errors.New("invalid caller")
			}
		}
		w.Subject, w.designSubject = subject, subject
		if slices.Contains(w.Rejected, w.Subject) {
			return errors.New("unchanged rejected design")
		}
		w.Checks = nil
		w.Group, w.Design, w.Next = a.IDs, d, "review-design"
	case "review-design":
		if w.Next != "review-design" || !filled(a.Reason) {
			return errors.New("design review required")
		}
		w.Next = "plan"
		if len(w.Design.Gaps) > 0 {
			w.Next = "tests"
		}
	case "tests":
		if w.Next != "tests" || a.Checks == nil || a.Checks.validate(w.Design.APIs, w.Design.Gaps) != nil {
			return errors.New("gaps still open")
		}
		w.Checks, w.Next = a.Checks, "plan"
	case "propose":
		for _, dep := range s.Genesis.Requires[id] {
			if _, joint := slices.BinarySearch(a.IDs, dep); !joint && s.Items[dep].Next != "verified" {
				return fmt.Errorf("waiting for %s", dep)
			}
		}
		if w.Next != "plan" {
			return errors.New("plan is not eligible")
		}
		if err := s.validatePlan(id, a.Plan); err != nil {
			return err
		}
		w.Subject = subject
		if slices.Contains(w.Rejected, w.Subject) {
			return errors.New("unchanged rejected specification")
		}
		w.retainFailures(a.Plan.Trials)
		w.Group, w.Plan, w.Next = a.IDs, a.Plan, "review"
	case "review":
		if w.Next != "review" || !filled(a.Reason) {
			return errors.New("plan review required")
		}
		w.Next = "dispatch"
		if w.approval(s.Genesis.Approval) {
			w.Next = "approve"
		}
	case "approve":
		if w.Next != "approve" || !filled(a.Reason) {
			return errors.New("approval not applicable")
		}
		w.Next = "dispatch"
	case "reject":
		if !slices.Contains([]string{"review-design", "review", "approve", "dispatch"}, w.Next) || !filled(a.Reason) {
			return errors.New("no reviewable artifact")
		}
		w.Rejected = append(slices.Clone(w.Rejected), w.Subject)
		if w.Next == "review-design" {
			w.Design, w.Checks, w.Next, w.Subject, w.designSubject = nil, nil, "design", "", ""
		} else {
			w.reset()
		}
		if len(w.Rejected) >= s.Genesis.ReviewLimit {
			w.Next = "escalate"
		}
	case "dispatch":
		if w.Next != "dispatch" {
			return errors.New("dispatch requires independent review and applicable approval")
		}
		if id == a.IDs[0] {
			if err := s.reserve(a.IDs, w.Plan.Paths); err != nil {
				return err
			}
		}
		w.Claim, w.Next = digest([]any{s.Genesis.ID, w.Subject}), "observe"
	case "observe":
		if w.Next != "observe" {
			return errors.New("no open claim")
		}
		w.Next = "verify"
	case "absent", "failed":
		if (a.Kind == "absent" && w.Next != "observe") || (a.Kind == "failed" && w.Next != "verify") || !hash(a.Reason) {
			return errors.New("need observed failure evidence")
		}
		w.Failures = append(slices.Clone(w.Failures), w.Plan.Trials[w.Plan.Selected].identity())
		w.reset()
	case "verify":
		if w.Next != "verify" || a.Proof == nil || a.Proof.Commit != w.Plan.Trials[w.Plan.Selected].Commit {
			return errors.New("wrong candidate")
		}

		w.Verified, w.Next = a.Proof, "verified"
	case "reopen":
		if w.Next != "verified" || !filled(a.Reason) {
			return errors.New("independent reopening requires reason")
		}
		w.Verified = nil
		w.Rejected = append(slices.Clone(w.Rejected), w.Subject)
		w.reset()
	case "block":
		if err := s.block(w, a.Blocker); err != nil {
			return err
		}
	case "resume":
		if w.Next != "blocked" || !hash(a.Reason) || slices.Contains(w.Retries, a.Reason) {
			return errors.New("retry needs new evidence")
		}
		w.Retries = append(slices.Clone(w.Retries), a.Reason)
		w.ResumeFailureCount = len(w.Failures)
		w.Blocker, w.Next = nil, "plan"
		if w.Design != nil && w.Checks == nil {
			w.Next = "review-design"
		}
	default:
		return errors.New("unknown transition")
	}
	w.Reason = a.Reason
	return nil
}

func (w *Item) reset() {
	w.Next, w.Subject, w.Plan, w.Claim = "plan", "", nil, ""
	if w.Design != nil {
		w.Subject = w.designSubject
	} else {
		w.Group = nil
	}
}
func (s *State) reserve(group, paths []string) error {
	members := map[string]bool{}
	for _, id := range group {
		members[id] = true
	}
	for _, id := range group {
		for _, dep := range s.Genesis.Requires[id] {
			if !members[dep] && s.Items[dep].Next != "verified" {
				return fmt.Errorf("waiting for %s", dep)
			}
		}
	}
	for _, other := range slices.Sorted(maps.Keys(s.Items)) {
		o := s.Items[other]
		if members[other] || o.Next != "observe" && o.Next != "verify" && o.Next != "verified" {
			continue
		}
		for _, f := range paths {
			if slices.Contains(o.Plan.Paths, f) {
				return fmt.Errorf("resource reserved by %s", other)
			}
		}
	}
	return nil
}
func (s *State) block(w *Item, b *Blocker) error {
	if w.Next != "plan" || b == nil || !filled(b.Owner, b.Obstacle, b.Next, b.Retry) || len(b.Attempts) < 2 {
		return errors.New("technical hold requires owner, attempted alternatives, recovery and trigger")
	}
	seen := map[string]bool{}
	fresh := false
	for _, t := range b.Attempts {
		key := t.identity()
		index := slices.Index(w.Failures, key)
		if !s.validTrial(t) || t.Outcome != "fail" || seen[key] || index >= 0 && w.FailedTrials[key] != digest(t) {
			return errors.New("need distinct failed trials with exact evidence")
		}
		seen[key] = true
		fresh = fresh || index < 0 || index >= w.ResumeFailureCount
	}
	if !fresh {
		return errors.New("need new failure after resume")
	}
	w.retainFailures(b.Attempts)
	w.Blocker, w.Next = b, "blocked"
	return nil
}

// invalidate follows reverse prerequisites and shared review groups. A live
// claim must first be reconciled, so stage all changes until the walk succeeds.
func (s *State) invalidate(ids []string, updates map[string]*Item) error {
	reverse := map[string][]string{}
	for _, dep := range slices.Sorted(maps.Keys(s.Genesis.Requires)) {
		for _, id := range s.Genesis.Requires[dep] {
			reverse[id] = append(reverse[id], dep)
		}
	}
	queue := slices.Clone(ids)
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		for _, dep := range reverse[id] {
			if updates[dep] != nil {
				continue
			}
			group := s.Items[dep].Group
			if len(group) == 0 {
				group = []string{dep}
			}
			for _, member := range group {
				if updates[member] != nil {
					continue
				}
				w := *s.Items[member]
				switch w.Next {
				case "observe", "verify", "verified":
					return fmt.Errorf("reconcile dependent %s first", member)
				case "escalate", "design":
				case "blocked":
					w.Checks = nil
				default:
					w.reset()
					w.Checks = nil
					w.Reason = "prerequisite reopened"
					if w.Design != nil {
						w.Next = "review-design"
					}
				}
				updates[member] = &w
				queue = append(queue, member)
			}
		}
	}
	return nil
}

func (w *Item) retainFailures(trials []Trial) {
	cloned := false
	for _, t := range trials {
		if t.Outcome != "fail" {
			continue
		}
		key := t.identity()
		if w.FailedTrials[key] != "" {
			continue
		}
		if !cloned {
			w.Failures = slices.Clone(w.Failures)
			w.FailedTrials = maps.Clone(w.FailedTrials)
			if w.FailedTrials == nil {
				w.FailedTrials = map[string]string{}
			}
			cloned = true
		}
		w.FailedTrials[key] = digest(t)
		w.Failures = append(w.Failures, key)
	}
}
