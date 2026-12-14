package codescan

import (
	"cmp"
	"slices"
	"strings"
)

// CoverageChange records the effective state around a coverage or policy subject.
type CoverageChange struct {
	Subject string `json:"subject"`
	Before  string `json:"before"`
	After   string `json:"after"`
	Reason  string `json:"reason"`
}

type coverageComparison struct {
	before, after    comparisonCoverageSide
	policy           coveragePolicyChanges
	holds            []Hold
	changes          []CoverageChange
	evaluatorChanged bool
	sameTree         bool
	full             bool
	measured         bool
}

type comparisonCoverageSide struct {
	capture
	rows       map[string]coverageRow
	byScope    map[coverageScopeKey][]coverageRow
	declared   map[string]bool
	claims     map[string]scanClaim
	local      map[string][]string
	components map[string]string
	excluded   map[string]bool
	judged     map[string]comparisonJudgment
	inputs     map[string]string
	contexts   map[[2]string]string
}

type coverageScopeKey struct {
	context, surface, check, component, selector string
}

func compareCoverage(before, after boundCapture, b *budget) (coverageComparison, error) {
	p := newFactPool()
	return compareCoverageWithFacts(before, after, b, newIdentityBuilder(before.index, b, p), newIdentityBuilder(after.index, b, p))
}

func compareCoverageWithFacts(before, after boundCapture, b *budget, leftFacts, rightFacts *identityBuilder) (coverageComparison, error) {
	left, err := newComparisonCoverageSide(before.capture, b, leftFacts)
	if err != nil {
		return coverageComparison{}, err
	}
	right, err := newComparisonCoverageSide(after.capture, b, rightFacts)
	if err != nil {
		return coverageComparison{}, err
	}
	c := coverageComparison{
		before: left, after: right, changes: []CoverageChange{}, holds: []Hold{},
		sameTree: str(before.pin.Tree) != "" && str(before.pin.Tree) == str(after.pin.Tree),
		full:     fullCoverageSelection(left.manifest.Scope.Applied) && fullCoverageSelection(right.manifest.Scope.Applied),
	}
	c.comparePolicies()
	c.compareScopeRows()
	c.compareInputs()
	c.reportCoverageGaps()
	sortCoverageChanges(c.changes)
	c.holds = orderedCoverageHolds(c.holds)
	c.measured = c.full && len(c.holds) == 0 && left.hasMeasuredCheck() && right.hasMeasuredCheck()
	return c, nil
}

func newComparisonCoverageSide(source capture, b *budget, facts *identityBuilder) (comparisonCoverageSide, error) {
	m := source.manifest
	if err := b.add(len(m.Coverage.Rows) + len(m.Claims) + len(m.Judgment.Uses) + len(m.Target.Inputs) +
		len(m.Scope.Applied.Exclusions) + len(source.report.Gaps)); err != nil {
		return comparisonCoverageSide{}, err
	}
	c := comparisonCoverageSide{
		capture: source, rows: map[string]coverageRow{}, byScope: map[coverageScopeKey][]coverageRow{},
		declared: map[string]bool{}, claims: map[string]scanClaim{}, judged: map[string]comparisonJudgment{},
		local: map[string][]string{}, components: map[string]string{}, excluded: map[string]bool{},
		inputs: map[string]string{}, contexts: map[[2]string]string{},
	}
	for _, row := range m.Coverage.Rows {
		c.rows[row.ID] = row
		if err := c.rememberContext(row, facts); err != nil {
			return comparisonCoverageSide{}, err
		}
		key := c.scopeKey(row)
		c.byScope[key] = append(c.byScope[key], row)
		_, declared := slices.BinarySearch(m.Scope.Applied.CheckIDs, key.check)
		if declared && measuredCoverageRow(row) && !strings.HasPrefix(key.context, "snapshot:") {
			c.declared[key.context] = true
		}
	}
	for _, claim := range m.Claims {
		c.claims[claim.FindingID] = claim
		d := claim.Descriptor
		if d.ComponentSHA256 != nil {
			refs := comparisonValue([]any{d.ComponentPack, d.Components})
			c.components[claim.FindingID] = framedDigest(*d.ComponentSHA256, refs)
		}
	}
	for _, judgment := range m.Judgment.Uses {
		c.judged[judgment.UseID] = ownJudgment(judgment, c.index.uses[judgment.UseID].Assessment)
	}
	for _, cut := range m.Scope.Applied.Exclusions {
		if cut.EntryID != nil {
			c.excluded[*cut.EntryID] = true
		}
	}
	for _, input := range m.Target.Inputs {
		if input.Path == ".git" || inputProbe(input) {
			continue
		}
		if current := c.inputs[input.Path]; current == "" || input.State == "read" {
			c.inputs[input.Path] = input.State
		}
	}
	for _, item := range c.items {
		c.local[item.FindingID] = c.claimCoverageReasons(item)
	}
	return c, nil
}

func (c comparisonCoverageSide) scopeKey(row coverageRow) coverageScopeKey {
	key := coverageScopeKey{surface: row.Surface, check: str(row.CheckID), component: str(row.ComponentID)}
	if row.Selector != nil {
		key.selector = row.Selector.ID
	}
	ent, inv := str(row.EntryID), str(row.InvocationID)
	if ent == "" {
		return key
	}
	key.context = c.contexts[[2]string{ent, inv}]
	if key.context == "" {
		key.context = "snapshot:" + framedDigest(ent, inv)
	}
	return key
}

func (c comparisonCoverageSide) rememberContext(row coverageRow, facts *identityBuilder) error {
	entryID, invocationID := str(row.EntryID), str(row.InvocationID)
	if entryID == "" || invocationID == "" {
		return nil
	}
	snapshot := [2]string{entryID, invocationID}
	if _, prior := c.contexts[snapshot]; prior {
		return nil
	}
	observation, err := facts.observation(Item{EntryID: entryID, InvocationContextID: invocationID})
	if err != nil {
		return err
	}
	context := ""
	if observation.ingress.ok && observation.caller.common != nil {
		if err := facts.budget.add(1); err != nil {
			return err
		}
		caller := facts.instance(observation.entry, observation.caller.common, true).fallback
		if caller != nil {
			context = framedDigest("comparison-coverage-context/v1", observation.ingress.digest, caller.hash)
		}
	}
	c.contexts[snapshot] = context
	return nil
}

func measuredCoverageRow(row coverageRow) bool {
	return row.Complete && row.CheckID != nil && row.EntryID != nil && row.InvocationID != nil &&
		oneOf(row.State, "observed", "checked_zero")
}

func (c comparisonCoverageSide) hasMeasuredCheck() bool { return len(c.declared) != 0 }

func (c *coverageComparison) compareScopeRows() {
	uncovered := make(map[string]bool)
	for key, left := range c.before.byScope {
		right := c.after.byScope[key]
		if !genericScopeKey(key) && !comparableScopeRows(left, right) {
			uncovered[key.context] = true
		}
	}
	for key := range c.after.byScope {
		if !genericScopeKey(key) && len(c.before.byScope[key]) == 0 {
			uncovered[key.context] = true
		}
	}
	for key, left := range c.before.byScope {
		c.compareScopeBucket(key, left, c.after.byScope[key], uncovered[key.context])
	}
	for key, right := range c.after.byScope {
		if len(c.before.byScope[key]) == 0 {
			c.compareScopeBucket(key, nil, right, uncovered[key.context])
		}
	}
	if !c.before.hasMeasuredCheck() || !c.after.hasMeasuredCheck() {
		c.recordCoverage("scope", measuredCoverageState(c.before), measuredCoverageState(c.after), "coverage_unmeasured", true)
	}
}

func comparableScopeRows(left, right []coverageRow) bool {
	return len(left) == 1 && len(right) == 1 && measuredCoverageRow(left[0]) && measuredCoverageRow(right[0])
}

func genericScopeKey(key coverageScopeKey) bool {
	return key.check == "" && key.component == "" && key.selector == ""
}

func measuredCoverageState(c comparisonCoverageSide) string {
	if c.hasMeasuredCheck() {
		return "measured"
	}
	return "unmeasured"
}

func (c *coverageComparison) compareScopeBucket(key coverageScopeKey, left, right []coverageRow, uncovered bool) {
	if len(left) > 1 || len(right) > 1 {
		for _, row := range left {
			c.recordCoverage(row.ID, row.State, "ambiguous", "coverage_ambiguous", true)
		}
		for _, row := range right {
			c.recordCoverage(row.ID, "ambiguous", row.State, "coverage_ambiguous", true)
		}
		return
	}
	var a, b coverageRow
	if len(left) == 1 {
		a = left[0]
	}
	if len(right) == 1 {
		b = right[0]
	}
	subject := a.ID
	if subject == "" {
		subject = b.ID
	}
	before, after := a.State, b.State
	if before == "" {
		before = "missing"
	}
	if after == "" {
		after = "missing"
	}
	switch {
	case before == "excluded" || after == "excluded":
		c.recordCoverage(subject, before, after, "caller_excluded", true)
	case before == "missing" || after == "missing":
		c.recordCoverage(subject, before, after, "coverage_missing", true)
	case !uncovered && c.genericDiscovery(key, a, b):
		c.recordCoverage(subject, before, after, "discovery_unmeasured", false)
	case !measuredCoverageRow(a) || !measuredCoverageRow(b) || strings.HasPrefix(key.context, "snapshot:"):
		c.recordCoverage(subject, before, after, "coverage_incomplete", true)
	case before != after:
		c.recordCoverage(subject, before, after, "coverage_changed", false)
	}
}

func (c coverageComparison) genericDiscovery(key coverageScopeKey, before, after coverageRow) bool {
	informational := func(row coverageRow) bool {
		return row.State == "unknown" && len(row.UseIDs) == 0 && len(row.GapRefs) == 0 &&
			slices.Equal(row.Reasons, []string{"coverage_completion_unrecorded"})
	}
	return genericScopeKey(key) && c.before.declared[key.context] && c.after.declared[key.context] && informational(before) && informational(after)
}

func (c *coverageComparison) reportCoverageGaps() {
	gaps := func(r report) []string {
		var out []string
		for _, g := range r.Gaps {
			switch g.Kind {
			case "parse_error", "client_parse_error", "client_source_limit", "coverage_limit", "discovery_failed",
				"dependency_limit", "gap_limit", "check_context_unresolved", "check_operation_missing",
				"python_check_unresolved", "python_registration_unresolved", "transfer_limit", "work_limit":
				out = append(out, "scope_gap:"+framedDigest("comparison-gap/v1", g.Kind, g.At.File))
			}
		}
		return canonicalSet(out)
	}
	left, right := gaps(c.before.report), gaps(c.after.report)
	union := canonicalSet(append(slices.Clone(left), right...))
	for _, subject := range union {
		before, after := "unrecorded", "unrecorded"
		if _, ok := slices.BinarySearch(left, subject); ok {
			before = "incomplete"
		}
		if _, ok := slices.BinarySearch(right, subject); ok {
			after = "incomplete"
		}
		c.recordCoverage(subject, before, after, "coverage_incomplete", true)
	}
}

func (c *coverageComparison) recordCoverage(subject, before, after, reason string, held bool) {
	c.changes = append(c.changes, CoverageChange{Subject: subject, Before: before, After: after, Reason: reason})
	if held {
		c.holds = append(c.holds, Hold{Subject: subject, Reason: reason})
	}
}

func sortCoverageChanges(changes []CoverageChange) {
	slices.SortFunc(changes, func(a, b CoverageChange) int {
		return cmp.Or(cmp.Compare(a.Subject, b.Subject), cmp.Compare(a.Reason, b.Reason),
			cmp.Compare(a.Before, b.Before), cmp.Compare(a.After, b.After))
	})
}

func orderedCoverageHolds(holds []Hold) []Hold {
	slices.SortFunc(holds, func(a, b Hold) int {
		return cmp.Or(cmp.Compare(a.Subject, b.Subject), cmp.Compare(a.Reason, b.Reason))
	})
	return slices.Compact(holds)
}
