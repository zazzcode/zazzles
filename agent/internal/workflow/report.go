package workflow

import (
	"cmp"
	"slices"
)

type Report struct {
	Schema   string        `json:"schema"`
	Pin      string        `json:"pin"`
	Head     string        `json:"head"`
	Base     string        `json:"base"`
	Sequence int           `json:"sequence"`
	Outcome  string        `json:"outcome"`
	Final    string        `json:"final_tree,omitempty"`
	Items    []Work        `json:"items"`
	Drafts   []DraftStatus `json:"drafts,omitempty"`
	Coverage []Scope       `json:"coverage"`
}

type DraftStatus struct {
	Digest   string      `json:"digest"`
	Verdict  string      `json:"verdict"`
	Approved bool        `json:"approved"`
	Intent   DraftIntent `json:"intent"`
}

type Work struct {
	Alternatives []Trial    `json:"qualified_alternatives,omitempty"`
	Item         *Item      `json:"item"`
	Action       string     `json:"next_action"`
	Reason       string     `json:"reason,omitempty"`
	Execution    *Execution `json:"execution_intent,omitempty"`
	Claim        string     `json:"dispatch_claim,omitempty"`
}

// Report shows the next prerequisite for each finding. Stable output order
// is for replay and display. The Lead chooses which eligible work to advance.
func (s *State) Report() Report {
	report := Report{Schema: Schema, Pin: s.Pin, Head: s.Head, Base: s.Base,
		Sequence: s.Sequence, Outcome: "partial", Final: s.final, Items: []Work{}, Coverage: []Scope{}}
	if s.final != "" {
		report.Outcome = "verified"
	}
	for digest, review := range s.draftReviews {
		report.Drafts = append(report.Drafts, DraftStatus{Digest: digest, Verdict: review.Verdict,
			Approved: s.draftApprovals[digest] != "", Intent: review.Intent})
	}
	slices.SortFunc(report.Drafts, func(a, b DraftStatus) int { return cmp.Compare(a.Digest, b.Digest) })
	for _, item := range s.Items {
		action, reason := s.next(item)
		work := Work{Item: item, Action: action, Reason: reason, Execution: item.execution, Claim: item.dispatchClaim}
		for _, attempt := range item.attempts {
			if attempt.Base == s.Base && attempt.Passed && !item.rejectedTrials[attempt.Evidence] {
				work.Alternatives = append(work.Alternatives, attempt)
			}
		}
		slices.SortFunc(work.Alternatives, func(a, b Trial) int { return cmp.Compare(a.Evidence, b.Evidence) })
		report.Items = append(report.Items, work)
	}
	slices.SortFunc(report.Items, func(a, b Work) int { return cmp.Compare(a.Item.ID, b.Item.ID) })
	for _, p := range s.Input.Projects {
		for _, scope := range []string{"all", "production"} {
			entry, ok := s.coverage[scopeKey(p, scope)]
			if !ok {
				entry = Scope{Project: p, Scope: scope, Status: "missing", Reason: "expected scope receipt not recorded"}
			}
			report.Coverage = append(report.Coverage, entry)
		}
	}
	return report
}

func (s *State) next(i *Item) (string, string) {
	switch {
	case i.Disposition == "recheck":
		return "reaffirm", "verify the earlier fix on the new base or reopen the finding"
	case i.Disposition == "verified":
		return "verified", ""
	case i.GroupedBy != "":
		return "grouped", "await exact verification by controlling parent " + i.GroupedBy
	case i.execution != nil && i.applied:
		return "verify", "inspect the exact applied tree and target"
	case i.execution != nil && i.execution.NativeItem != "" && i.dispatchClaim == "":
		return "dispatch", "submit the exact reviewed native item and a fresh signed dispatch event"
	case i.execution != nil:
		return "resolve", "inspect the recorded intent before retrying"
	case i.Blocker != nil:
		return "wait_for_retry_trigger", i.Blocker.Trigger
	case i.Capped:
		return "escalate_review", "record cap and outstanding findings for the operator"
	case i.Refactor && !isDigest(i.diagnosis.Evidence):
		return "diagnose_refactor", "record affected callers, impact and supporting evidence"
	case i.Refactor && i.artifacts["design"].Digest == "":
		return "design", "prepare the design and rollback"
	case i.Refactor && !i.reviewed("design"):
		return "review_design", "resolve findings and review the exact design"
	case i.Refactor && i.coverage == nil:
		return "coverage", "map required behavior to existing assertions and gaps"
	case i.coverage != nil && i.coverage.Gaps && i.artifacts["test-spec"].Digest == "":
		return "test_spec", "write a tests-only specification for uncovered behavior"
	case i.coverage != nil && i.coverage.Gaps && !i.reviewed("test-spec"):
		return "review_test_spec", "resolve findings and review the exact tests-only specification"
	case i.coverage != nil && i.coverage.Gaps && i.humanVetoes[i.artifacts["test-spec"]].Evidence != "":
		return "revise_test_spec", i.humanVetoes[i.artifacts["test-spec"]].Reason
	case i.coverage != nil && i.coverage.Gaps && i.approvals["test-spec"] == "":
		return "approve_test_spec", "operator decision on the tests-only change"
	case i.Plan.Digest == "" || i.PlanReview.Verdict == "revise":
		return "plan", "select or revise the route on current inputs"
	case i.PlanReview.Verdict != "ready":
		return "review_plan", "obtain a fresh exact-plan review"
	case !s.covered(i.Project):
		return "qualify_scope", "both project scopes must be audited"
	case i.baseline == nil:
		return "baseline", "record nonempty behavior proof on the current base"
	case i.Trial == nil || !i.Trial.Passed:
		return "trial_or_recover", "compare another qualified route or report technical evidence"
	case i.artifacts["spec"].Digest == "":
		return "spec", "prepare the exact implementation or migration specification"
	case !i.reviewed("spec"):
		return "review_spec", "resolve findings and review the exact specification"
	case i.humanVetoes[i.artifacts["spec"]].Evidence != "":
		return "revise_spec", i.humanVetoes[i.artifacts["spec"]].Reason
	case i.needsHuman(s.Input.Policy) && i.approvals["spec"] == "":
		return "approve_spec", "await a human decision on the exact refactor"
	}
	if err := s.beginPrerequisites(i); err != nil {
		return "hold", err.Error()
	}
	return "begin", ""
}
