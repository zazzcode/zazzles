package codescan

import (
	"maps"
	"slices"
	"strconv"

	"github.com/zazzcode/zazzles/internal/sensitivefields"
)

type coveragePolicyChanges struct {
	scanner, checks, judgment, caps, discovery, runners, fields bool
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
	// Since 2026-12-15 runs record follow_up_percent 100: no share limits
	// follow-ups. An older run recorded 25. A different share changes the
	// evaluator only when it cut a follow-up on either side; otherwise it is
	// recorded as workload and holds nothing.
	shareChanged := left.Caps["follow_up_percent"] != right.Caps["follow_up_percent"]
	c.policy.caps = !maps.Equal(capsWithoutShare(left.Caps), capsWithoutShare(right.Caps)) ||
		shareChanged && (c.before.followUpShareCut() || c.after.followUpShareCut())
	if shareChanged && !c.policy.caps {
		c.recordCoverage("judgment_workload:follow_up_percent", strconv.Itoa(left.Caps["follow_up_percent"]),
			strconv.Itoa(right.Caps["follow_up_percent"]), "judgment_workload_changed", false)
	}
	c.policy.discovery = !sameCoverageDiscovery(a.Scope.Requested, b.Scope.Requested) ||
		!sameCoverageDiscovery(leftScope.ScopePolicy, rightScope.ScopePolicy) || left.Discovery != right.Discovery
	c.policy.runners = !sameCoverageRunners(c.before.capture, c.after.capture)
	c.policy.fields = !sameSensitiveFields(c.before.report.SensitiveFields, c.after.report.SensitiveFields)
	c.evaluatorChanged = c.policy.scanner || c.policy.checks || c.policy.judgment || c.policy.caps || c.policy.discovery || c.policy.fields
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
		{"sensitive_fields", "sensitive_fields_changed", c.policy.fields},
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

// Full scans schedule a JavaScript base report even for a repository with no
// JS/TS. A Python or PHP registration selection omits that empty runner.
func sameCoverageRunners(before, after capture) bool {
	full, scoped := before.manifest.Scope.Applied, after.manifest.Scope.Applied
	if slices.Equal(full.Runners, scoped.Runners) {
		return true
	}
	if full.Entry != nil {
		before, after = after, before
		full, scoped = scoped, full
	}
	if !sameCoverageProducer(before.manifest.Producer, after.manifest.Producer) ||
		!fullCoverageSelection(full) || before.manifest.Scope.Requested.Entry != nil || scoped.Entry == nil ||
		full.DiscoverRoutes || scoped.DiscoverRoutes {
		return false
	}
	file := *scoped.Entry
	runner := manifestRunner(file)
	if !oneOf(runner, "php", "python") || str(after.manifest.Scope.Requested.Entry) != file ||
		after.report.SelectedScope == nil || after.report.SelectedScope.File != file ||
		before.report.SelectedScope != nil && before.report.SelectedScope.File != "" ||
		!slices.Equal(full.Runners, []string{"javascript", runner}) || !slices.Equal(scoped.Runners, []string{runner}) {
		return false
	}
	return coverageShowsEmptyJavaScript(before, runner, "") && coverageShowsEmptyJavaScript(after, runner, file)
}

func coverageShowsEmptyJavaScript(c capture, runner, selectedFile string) bool {
	m := c.manifest
	t := m.Target
	if m.Profile != "coverage" || m.Coverage == nil || len(m.Coverage.Events) == 0 ||
		t == nil || t.Worktree != "clean" || t.RootChildren == nil || t.Inputs == nil ||
		!validTargetPins(t.targetState) || !sameTargetPins(t.targetState, t.Before) || !sameTargetPins(t.targetState, t.After) ||
		!oneOf(t.Before.Worktree, "clean", "unknown") || !oneOf(t.After.Worktree, "clean", "unknown") {
		return false
	}
	for _, limit := range m.Limits {
		if !oneOf(limit, "build_revision_unknown", "scanner_version_unknown", "entry_inventory_unrecorded") {
			return false
		}
	}
	if (selectedFile != "") != slices.Contains(m.Limits, "entry_inventory_unrecorded") ||
		selectedFile != "" && !completeRegistrationInputReads(selectedFile, t.Inputs) {
		return false
	}
	for _, o := range t.Inputs {
		if o.Path == ".git" && o.State == "excluded" && str(o.Reason) == "skipped_directory" {
			continue
		}
		switch o.State {
		case "read":
			if o.Children != nil {
				continue
			}
			if o.Digest == nil || o.Size == nil {
				return false
			}
			if sourceRunner := manifestRunner(o.Path); sourceRunner != "" && sourceRunner != runner {
				return false
			}
		case "missing":
		case "excluded":
			if selectedFile == "" || !registrationInputExclusion(o) || o.Roles[0] != "registration" {
				return false
			}
		default:
			return false
		}
	}
	return completeCleanInputMembership(*t) &&
		!slices.ContainsFunc(c.report.Entries, func(e entry) bool {
			return e.Kind == "browser" || e.Browser != nil || manifestRunner(e.Location.Span.File) == "javascript"
		}) &&
		!slices.ContainsFunc(m.Coverage.Events, func(e coverageEvent) bool {
			return e.Surface == "browser" || e.State == "unsupported"
		})
}

func sameCoverageProducer(before, after producer) bool {
	return str(before.Binary) == str(after.Binary) && str(before.BuildRevision) == str(after.BuildRevision) &&
		str(before.ScannerVersion) == str(after.ScannerVersion)
}

// sameSensitiveFields compares the lists of names. They decide log records only.
func sameSensitiveFields(before, after *sensitivefields.Summary) bool {
	if before == nil || after == nil {
		return before == after
	}
	return before.Source == after.Source && before.SHA256 == after.SHA256
}

func sameCoverageChecks(before, after ScopePolicy) bool {
	return str(before.ChecksSHA256) == str(after.ChecksSHA256) && slices.Equal(before.CheckIDs, after.CheckIDs) && slices.Equal(before.LoggingPrivacy, after.LoggingPrivacy)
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

func capsWithoutShare(caps map[string]int) map[string]int {
	out := maps.Clone(caps)
	delete(out, "follow_up_percent")
	return out
}

// followUpShareCut reports whether the run's follow-up share left a record's
// follow-up unsent (follow_up_cap_reached, written before 2026-12-15).
func (c comparisonCoverageSide) followUpShareCut() bool {
	for _, u := range c.index.uses {
		if f := u.Assessment.FollowUp; f != nil && f.Status == "follow_up_cap_reached" {
			return true
		}
	}
	return false
}
