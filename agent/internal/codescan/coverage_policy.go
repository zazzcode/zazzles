package codescan

import (
	"maps"
	"slices"
	"strconv"
)

type coveragePolicyChanges struct {
	scanner, checks, judgment, caps, discovery, runners bool
}

func fullCoverageSelection(s AppliedScope) bool {
	return s.Entry == nil && s.Route == nil && s.EntryKind == nil && s.EntryID == nil &&
		len(s.OnlyFamilies) == 0 && len(s.SkipFamilies) == 0 && slices.Equal(s.EligibleEntries, s.SelectedEntries)
}

func (c *coverageComparison) comparePolicies() {
	a, b := c.before.manifest, c.after.manifest
	leftScope, rightScope := a.Scope.Applied, b.Scope.Applied
	left, right := a.Judgment, b.Judgment
	c.policy.scanner = !sameCoverageProducer(a.Producer, b.Producer)
	c.policy.checks = !sameCoverageChecks(a.Scope.Requested, b.Scope.Requested) ||
		!sameCoverageChecks(leftScope.ScopePolicy, rightScope.ScopePolicy)
	c.policy.judgment = !sameCoverageJudgePolicy(left, right)
	c.policy.caps = !maps.Equal(left.Caps, right.Caps)
	c.policy.discovery = !sameCoverageDiscovery(a.Scope.Requested, b.Scope.Requested) ||
		!sameCoverageDiscovery(leftScope.ScopePolicy, rightScope.ScopePolicy) || left.Discovery != right.Discovery
	c.policy.runners = !slices.Equal(leftScope.Runners, rightScope.Runners)
	c.evaluatorChanged = c.policy.scanner || c.policy.checks || c.policy.judgment || c.policy.caps || c.policy.discovery
	for _, policy := range []struct {
		subject, reason string
		changed         bool
	}{
		{"scanner", "scanner_changed", c.policy.scanner},
		{"checks", "checks_changed", c.policy.checks},
		{"judgment", "judgment_policy_changed", c.policy.judgment},
		{"judgment_caps", "judgment_caps_changed", c.policy.caps},
		{"discovery", "discovery_policy_changed", c.policy.discovery},
		{"runners", "runner_scope_changed", c.policy.runners},
	} {
		if policy.changed {
			c.recordCoverage(policy.subject, "prior", "changed", policy.reason, true)
		}
	}
	if !c.full {
		c.recordCoverage("scope", coverageSelectionState(leftScope), coverageSelectionState(rightScope), "scope_targeted", true)
	}
	c.compareJudgmentWorkload()
}

func sameCoverageProducer(before, after producer) bool {
	return str(before.Binary) == str(after.Binary) && str(before.BuildRevision) == str(after.BuildRevision) &&
		str(before.ScannerVersion) == str(after.ScannerVersion)
}

func sameCoverageChecks(before, after ScopePolicy) bool {
	return str(before.ChecksSHA256) == str(after.ChecksSHA256) && slices.Equal(before.CheckIDs, after.CheckIDs)
}

func sameCoverageDiscovery(before, after ScopePolicy) bool {
	if before.DiscoverRoutes != after.DiscoverRoutes || (before.DiscoveryLimit == nil) != (after.DiscoveryLimit == nil) {
		return false
	}
	return before.DiscoveryLimit == nil || *before.DiscoveryLimit == *after.DiscoveryLimit
}

func sameCoverageJudgePolicy(before, after *scanJudgment) bool {
	return str(before.Provider) == str(after.Provider) && str(before.Model) == str(after.Model) &&
		str(before.WireVersion) == str(after.WireVersion) && before.ReusePolicy == after.ReusePolicy &&
		slices.EqualFunc(before.Guidelines, after.Guidelines,
			func(a, b judgmentGuideline) bool {
				return a.ID == b.ID && a.Version == b.Version && slices.Equal(a.Languages, b.Languages)
			})
}

func coverageSelectionState(s AppliedScope) string {
	if fullCoverageSelection(s) {
		return "full"
	}
	return "targeted"
}

func (c *coverageComparison) compareJudgmentWorkload() {
	a, b := c.before.manifest.Judgment, c.after.manifest.Judgment
	if a.FollowUpBase != nil && b.FollowUpBase != nil && *a.FollowUpBase != *b.FollowUpBase {
		c.recordCoverage("judgment_workload:follow_up_base_requests", strconv.Itoa(*a.FollowUpBase), strconv.Itoa(*b.FollowUpBase), "judgment_workload_changed", false)
	}
	for _, field := range []string{
		"attempted_uses", "transport_attempts", "assessment_requests", "assessment_attempts", "split_requests",
		"split_attempts", "follow_up_requests", "follow_up_attempts", "discovery_requests", "discovery_attempts",
		"retries", "completed", "reused", "failed", "not_run", "skipped",
	} {
		if a.Counts[field] != b.Counts[field] {
			c.recordCoverage("judgment_workload:"+field, strconv.Itoa(a.Counts[field]), strconv.Itoa(b.Counts[field]), "judgment_workload_changed", false)
		}
	}
	if !slices.Equal(a.QuestionVersions, b.QuestionVersions) {
		// These catalogs record versions encountered by this run. They can
		// differ when a family has work on just one side.
		c.recordCoverage("judgment_workload:question_versions", "prior", "changed", "judgment_workload_changed", false)
	}
	before, after := c.before.judgmentCoverageState(), c.after.judgmentCoverageState()
	if before == "incomplete" || after == "incomplete" {
		c.recordCoverage("judgment_execution", before, after, "judgment_incomplete", true)
	}
}

type comparisonJudgment struct {
	complete, followUp, requestKnown bool
	model, question                  string
}

func ownJudgment(j judgmentUse, a assessment) comparisonJudgment {
	return comparisonJudgment{
		complete: completeComparisonJudgment(j), followUp: j.FollowUp != nil,
		requestKnown: j.RequestDigest != nil, model: a.Model, question: str(j.QuestionVersion),
	}
}

func (c comparisonCoverageSide) judgmentCoverageState() string {
	stop := c.manifest.Judgment.Stop.State
	if stop == "disabled" {
		return "disabled"
	}
	if stop == "stopped" {
		return "incomplete"
	}
	for _, evidence := range c.judged {
		if !evidence.complete {
			return "incomplete"
		}
	}
	return "complete"
}

func completeComparisonJudgment(j judgmentUse) bool {
	if j.Outcome != "completed" && (j.Outcome != "reused" || str(j.InheritedOutcome) != "completed") {
		return false
	}
	incomplete := func(g judgmentPathGroup) bool { return g.Status != "completed" }
	return !slices.ContainsFunc(j.PrimaryGroups, incomplete) &&
		(j.FollowUp == nil || j.FollowUp.Status == "completed" && !slices.ContainsFunc(j.FollowUp.Groups, incomplete))
}

func (c *coverageComparison) compareInputs() {
	for file, before := range c.before.inputs {
		after := c.after.inputs[file]
		if before == "read" && after != "read" || incompleteCoverageInput(before) || incompleteCoverageInput(after) {
			c.recordCoverage("path:"+framedDigest("comparison-input/v1", file), coverageInputState(before), coverageInputState(after), "input_path_missing", true)
		}
	}
	for file, after := range c.after.inputs {
		if c.before.inputs[file] == "" && incompleteCoverageInput(after) {
			c.recordCoverage("path:"+framedDigest("comparison-input/v1", file), "missing", coverageInputState(after), "input_path_missing", true)
		}
	}
}

func incompleteCoverageInput(state string) bool {
	return oneOf(state, "unreadable", "partial", "changed")
}

func coverageInputState(state string) string {
	if state == "" {
		return "missing"
	}
	return state
}
