package scanplan

import (
	"github.com/zazzcode/zazzles/agent/internal/codescan"
	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

var strategyRework = map[string]string{
	// Likely rework: stored data or login changes.
	"store-passwords-with-a-slow-hash": ReworkLikely,
	"protect-account-recovery":         ReworkLikely,
	"parse-plain-data":                 ReworkLikely,
	// Not known: depends on application rules only the owner knows.
	"limit-records-to-the-caller": ReworkNotKnown,
	"remove-dynamic-code":         ReworkNotKnown,
	// None expected: local fix at the place.
	"bind-values":                ReworkNoneExpected,
	"build-structure-in-code":    ReworkNoneExpected,
	"constrain-the-process-call": ReworkNoneExpected,
	"contain-file-paths":         ReworkNoneExpected,
	"copy-named-fields":          ReworkNoneExpected,
	"encode-for-the-output":      ReworkNoneExpected,
	"enforce-the-field-policy":   ReworkNoneExpected,
	"escape-or-compare-patterns": ReworkNoneExpected,
	"guard-object-keys":          ReworkNoneExpected,
	"hide-account-existence":     ReworkNoneExpected,
	"keep-secrets-out-of-output": ReworkNoneExpected,
	"map-names-to-a-list":        ReworkNoneExpected,
	"restrict-destination":       ReworkNoneExpected,
	"restrict-stored-files":      ReworkNoneExpected,
	"secure-the-setting":         ReworkNoneExpected,
}

// ReworkForStrategy returns the rework classification for a known strategy ID.
// ok is false when strategyID is unknown.
func ReworkForStrategy(strategyID string) (string, bool) {
	rw, ok := strategyRework[strategyID]
	return rw, ok
}

func openProblemsOf(problems []codescan.PlanProblem) []codescan.PlanProblem {
	var out []codescan.PlanProblem
	for _, p := range problems {
		if isOpenOutcome(p.Worst) {
			out = append(out, p)
		}
	}
	return out
}

func isOpenOutcome(o scanmeaning.Outcome) bool {
	return o == scanmeaning.OutcomeConfirmed ||
		o == scanmeaning.OutcomeExposed ||
		o == scanmeaning.OutcomePoorPractice ||
		o == scanmeaning.OutcomeReview
}

func isConfirmedOutcome(o scanmeaning.Outcome) bool {
	return o == scanmeaning.OutcomeConfirmed || o == scanmeaning.OutcomeExposed
}

func isRepairOutcome(o scanmeaning.Outcome) bool {
	return o == scanmeaning.OutcomeConfirmed ||
		o == scanmeaning.OutcomeExposed ||
		o == scanmeaning.OutcomePoorPractice
}

func computeSuggestedPhase(it *draftItem) int {
	if it.kind == KindProtection {
		return 0
	}
	hasConfirmed, hasPoor := false, false
	for _, f := range it.findings {
		if isConfirmedOutcome(f.worst) {
			hasConfirmed = true
		} else if f.worst == scanmeaning.OutcomePoorPractice {
			hasPoor = true
		}
	}
	if hasConfirmed {
		if it.kind == KindSetting || it.shared || (it.kind == KindFunction && it.registered) {
			return 1
		}
		return 2
	}
	if hasPoor {
		return 3
	}
	return 4
}

func computeRework(it *draftItem) string {
	if it.kind == KindProtection {
		return ReworkNotKnown
	}
	hasRepair := false
	rework := ReworkNoneExpected
	for _, f := range it.findings {
		if !isRepairOutcome(f.worst) {
			continue
		}
		hasRepair = true
		rw, ok := ReworkForStrategy(f.plan.Strategy)
		if !ok {
			rw = ReworkNotKnown
		}
		if rw == ReworkLikely {
			return ReworkLikely
		}
		if rw == ReworkNotKnown {
			rework = ReworkNotKnown
		}
	}
	if !hasRepair {
		return ReworkNotKnown
	}
	return rework
}
