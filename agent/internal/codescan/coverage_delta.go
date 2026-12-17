package codescan

import "slices"

// delta uses the reciprocal coverage references of each related claim. A global
// scope diagnostic cannot substitute for the evidence at the caller and check.
func (c coverageComparison) delta(original Item, candidate *Item) []Hold {
	out := []Hold{}
	add := func(reason string) { out = append(out, Hold{Subject: original.WorkID, Reason: reason}) }
	claim := c.before.claims[original.FindingID]
	if c.policy.scanner {
		add("scanner_changed")
	}
	// Completed requests still reflect the evaluator that produced them.
	// Physical workload is recorded separately and does not set these flags.
	if c.policy.caps {
		add("judgment_caps_changed")
	}
	if c.policy.discovery {
		add("discovery_policy_changed")
	}
	if c.policy.checks && claim.Descriptor.CheckID != nil {
		add("checks_changed")
	}
	// A name that is taken out of the list between the scans is no repair.
	if entries := c.before.index.uses[original.UseID].SensitiveFieldEntries; !c.after.report.SensitiveFields.Keeps(c.before.report.SensitiveFields, entries) {
		add("sensitive_fields_changed")
	}
	for _, reason := range c.before.local[original.FindingID] {
		add(reason)
	}
	if candidate == nil {
		if c.policy.runners && !c.after.runnerFor(original, c.before) {
			add("runner_scope_changed")
		}
		c.missingCandidateCoverage(original, claim, add)
		return orderedCoverageHolds(out)
	}
	for _, reason := range c.after.local[candidate.FindingID] {
		add(reason)
	}
	c.compareClaimPolicy(original, *candidate, add)
	return orderedCoverageHolds(out)
}

func (c comparisonCoverageSide) claimCoverageReasons(item Item) []string {
	var reasons []string
	add := func(reason string) { reasons = append(reasons, reason) }
	claim := c.claims[item.FindingID]
	if len(claim.Rows) == 0 {
		add("coverage_missing")
	}
	for _, ref := range claim.Rows {
		row := c.rows[ref]
		switch {
		case row.State == "excluded":
			add("caller_excluded")
		case !measuredCoverageRow(row):
			add("coverage_incomplete")
		}
	}
	u := c.index.uses[item.UseID]
	if c.claimEvidenceIncomplete(claim, u) {
		add("claim_evidence_incomplete")
	}
	inv := c.index.invocations[u.InvocationID]
	dispatch := c.index.dispatch[inv.DispatchID]
	for _, file := range [...]string{
		u.Sink.Span.File, c.index.callables[dispatch.CallableID].Definition.Span.File,
		c.index.registrations[dispatch.RegistrationID].Origin.Span.File, c.index.entries[u.EntryID].Location.Span.File,
	} {
		if file != "" && c.inputs[file] != "read" {
			add("input_path_missing")
			break
		}
	}
	return canonicalSet(reasons)
}

func (c capture) claimEvidenceIncomplete(claim scanClaim, u scanUse) bool {
	if len(claim.Blockers) != 0 || len(claim.Unclassified) != 0 {
		return true
	}
	if u.Completeness == nil || len(u.Completeness.Judged) == 0 {
		return false
	}
	finding := c.index.findings[claim.FindingID]
	resolved := make(map[gap]bool, len(claim.Resolved))
	for _, ref := range claim.Resolved {
		if g, ok := claimGap(c.report, u, finding, ref); ok {
			resolved[g] = true
		}
	}
	return slices.ContainsFunc(u.Completeness.Judged, func(g gap) bool { return !resolved[g] })
}

func (c comparisonCoverageSide) runnerFor(item Item, source comparisonCoverageSide) bool {
	file := source.index.entries[item.EntryID].Location.Span.File
	runner := manifestRunner(file)
	return runner == "" || slices.Contains(c.manifest.Scope.Applied.Runners, runner)
}

func (c coverageComparison) missingCandidateCoverage(original Item, claim scanClaim, add func(string)) {
	oldEntry := c.before.index.entries[original.EntryID]
	scope := c.after.manifest.Scope.Applied
	selectorExcludes := scope.Route != nil && (oldEntry.HTTP == nil || oldEntry.HTTP.Path != *scope.Route) ||
		scope.EntryKind != nil && oldEntry.Kind != *scope.EntryKind
	if selectorExcludes || c.after.excluded[original.EntryID] {
		add("caller_excluded")
		return
	}
	for _, ref := range claim.Rows {
		key := c.before.scopeKey(c.before.rows[ref])
		rows := c.after.byScope[key]
		switch {
		case len(rows) > 1:
			add("coverage_ambiguous")
		case len(rows) == 0:
			add("coverage_missing")
		case rows[0].State == "excluded":
			add("caller_excluded")
		case !measuredCoverageRow(rows[0]):
			add("coverage_incomplete")
		}
	}
}

func (c coverageComparison) compareClaimPolicy(original, candidate Item, add func(string)) {
	leftComponent, rightComponent := c.before.components[original.FindingID], c.after.components[candidate.FindingID]
	leftPolicy, rightPolicy := c.before.manifest.Judgment, c.after.manifest.Judgment
	before, after := c.before.judged[original.UseID], c.after.judged[candidate.UseID]
	switch {
	case leftComponent == "" || rightComponent == "":
		add("component_unrecorded")
	case leftComponent != rightComponent:
		add("component_changed")
	}
	if c.policy.runners && (!c.before.runnerFor(original, c.before) || !c.after.runnerFor(candidate, c.after)) {
		add("runner_scope_changed")
	}
	if c.policy.checks && c.after.claims[candidate.FindingID].Descriptor.CheckID != nil {
		add("checks_changed")
	}
	if c.policy.judgment && (leftPolicy.Stop.State != "disabled" || rightPolicy.Stop.State != "disabled") {
		add("judgment_policy_changed")
	}
	if leftPolicy.Stop.State == "disabled" && rightPolicy.Stop.State == "disabled" {
		return
	}
	switch {
	case !before.complete && !after.complete:
		add("judgment_incomplete_both")
	case !after.complete, before.followUp && !after.followUp:
		add("judgment_lost")
	case !before.complete, before.model == "", after.model == "", before.question == "", after.question == "",
		!before.requestKnown, !after.requestKnown:
		add("judgment_unrecorded")
	case before.model != after.model || before.question != after.question:
		add("judgment_policy_changed")
	}
}
