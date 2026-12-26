package compare

import (
	"cmp"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
)

// outcome is one advisory transition decision.
type outcome struct {
	result    string
	basis     string
	precision string
	reasons   []string
}

func (b *builder) groupRows(g group) {
	pp := b.pp
	keys := map[string]bool{}
	for _, u := range g.before {
		for k := range u.affected {
			keys[k] = true
		}
	}
	for _, u := range g.after {
		for k := range u.affected {
			keys[k] = true
		}
	}
	rowsFor := map[*unit][]*Row{}
	results := map[*unit][]string{}
	var written []*Row
	for _, k := range slices.Sorted(maps.Keys(keys)) {
		e := b.cat.entries[k]
		inBefore, inAfter := false, false
		for _, u := range g.before {
			inBefore = inBefore || u.affected[k]
		}
		for _, u := range g.after {
			inAfter = inAfter || u.affected[k]
		}
		o := b.decide(g, e, inBefore, inAfter)
		row := Row{Outcome: o.result, MatchBasis: o.basis, Precision: o.precision, Reasons: append(o.reasons, b.whyFor(o)...)}
		row.Reasons = append(row.Reasons, reachChanges(g)...)
		if e != nil {
			row.Advisory = &RowAdvisory{Key: k, IDs: entryIDs(e), Before: advisoryFacts(e.before), After: advisoryFacts(e.after)}
		} else {
			row.Advisory = &RowAdvisory{Key: k, IDs: []string{}}
		}
		evidence := []string{"advisory:" + k}
		for _, u := range g.before {
			row.Before.Units = append(row.Before.Units, rowUnit(u))
			row.Before.Affected = append(row.Before.Affected, slices.Sorted(maps.Keys(u.affected))...)
			row.Refs = append(row.Refs, findingRefs(pp.Before, u)...)
			evidence = append(evidence, "before:"+u.key)
		}
		for _, u := range g.after {
			row.After.Units = append(row.After.Units, rowUnit(u))
			row.After.Affected = append(row.After.Affected, slices.Sorted(maps.Keys(u.affected))...)
			row.Refs = append(row.Refs, findingRefs(pp.After, u)...)
			evidence = append(evidence, "after:"+u.key)
		}
		row.Before.Present, row.After.Present = len(g.before) != 0, len(g.after) != 0
		slices.SortFunc(row.Refs, func(x, y Ref) int { return cmp.Or(cmp.Compare(x.Side, y.Side), cmp.Compare(x.Key, y.Key)) })
		row.Refs = slices.Compact(row.Refs)
		r := b.d.addRow(pp, KindAdvisory, g.subject(), evidence, row, &rowMeta{before: g.before, after: g.after, entry: e})
		written = append(written, r)
		for _, u := range g.before {
			if u.affected[k] {
				rowsFor[u] = append(rowsFor[u], r)
				results[u] = append(results[u], o.result)
			}
		}
		for _, u := range g.after {
			if u.affected[k] {
				rowsFor[u] = append(rowsFor[u], r)
				results[u] = append(results[u], o.result)
			}
		}
	}
	b.d.groups = append(b.d.groups, recorded{pp: pp, g: g, rows: written})
	ambiguous := g.basis == BasisAmbiguous
	predecessorAffected := len(g.before) == 1 && len(g.before[0].affected) != 0
	successorAffected := len(g.after) == 1 && len(g.after[0].affected) != 0
	for i, units := range [][]*unit{g.before, g.after} {
		for _, u := range units {
			if len(u.affected) == 0 && !u.unknown {
				continue
			}
			lu := &ledgerUnit{pp: pp, side: i, u: u, affected: len(u.affected) != 0, unknown: u.unknown, rows: rowsFor[u], ambiguous: ambiguous}
			lu.band = b.unitBand(u)
			if lu.affected {
				lu.class = classify(i, results[u], ambiguous, predecessorAffected && len(g.after) == 1)
				// A matched successor that is still affected, by any advisory, keeps its
				// predecessor remaining: clearing one advisory does not clear the copy.
				if i == 0 && lu.class == OutcomeCleared && successorAffected {
					lu.class = OutcomeRemaining
				}
			}
			b.d.ledger = append(b.d.ledger, lu)
		}
	}
}

func (b *builder) unitBand(u *unit) string {
	best := "unknown"
	for k := range u.affected {
		if e := b.cat.entries[k]; e != nil && severityRank[e.band()] > severityRank[best] {
			best = e.band()
		}
	}
	return best
}

// reachChanges lists the members a matched unit gained or lost.
func reachChanges(g group) []string {
	if len(g.before) != 1 || len(g.after) != 1 || g.before[0].precision != PrecisionCopy {
		return nil
	}
	dirs := func(u *unit) map[string]bool {
		out := map[string]bool{}
		for _, m := range u.members {
			out[m.Dir] = true
		}
		return out
	}
	before, after := dirs(g.before[0]), dirs(g.after[0])
	var reasons []string
	for _, d := range slices.Sorted(maps.Keys(after)) {
		if !before[d] {
			reasons = append(reasons, ReasonReachGained+d)
		}
	}
	for _, d := range slices.Sorted(maps.Keys(before)) {
		if !after[d] {
			reasons = append(reasons, ReasonReachLost+d)
		}
	}
	return reasons
}

// classify turns a unit's per-advisory outcomes into its distinct-unit class.
func classify(side int, results []string, ambiguous, survivor bool) string {
	if side == 0 {
		switch {
		case ambiguous:
			return OutcomeInconclusive
		case slices.Contains(results, OutcomeRemaining):
			return OutcomeRemaining
		case slices.Contains(results, OutcomeInconclusive) || len(results) == 0:
			return OutcomeInconclusive
		default:
			return OutcomeCleared
		}
	}
	switch {
	case ambiguous:
		return "unresolved"
	case survivor:
		return "survivor"
	case len(results) != 0 && !slices.ContainsFunc(results, func(r string) bool { return r != OutcomeNew }):
		return OutcomeNew
	default:
		return "unresolved"
	}
}

func (g group) subject() string {
	for _, u := range g.before {
		return u.name
	}
	for _, u := range g.after {
		return u.name
	}
	return ""
}

func rowUnit(u *unit) RowUnit {
	members := []string{}
	for _, m := range u.members {
		members = append(members, m.Dir+":"+m.Scope)
	}
	id := strings.TrimPrefix(strings.TrimPrefix(u.key, "copy:"), "record:")
	return RowUnit{ID: id, Anchor: u.anchor, AnchorFallback: u.fallback, Location: u.location, Name: u.name, Version: u.version,
		Scope: u.scope, Members: sortedUnique(members)}
}

func (b *builder) whyFor(o outcome) []string {
	if o.result == OutcomeInconclusive && !b.comparable {
		return b.why
	}
	return nil
}

// decide applies the comparison rules to one advisory of one group. Without a bound pair the
// project lineage is unproven: a unit that is merely absent after earns no clear, and a clear on a
// matched unit carries the binding reason.
func (b *builder) decide(g group, e *entry, inBefore, inAfter bool) outcome {
	o := b.decideBound(g, e, inBefore, inAfter)
	if o.result != OutcomeCleared || b.d.Pair.Binding.Status == BindingBound {
		return o
	}
	// A lineage conflict makes the pair incomparable: no row of it may count as cleared.
	if len(g.after) == 0 || b.d.Pair.Binding.Status == BindingConflict {
		return outcome{result: OutcomeInconclusive, basis: g.basis, precision: PrecisionInconclusive, reasons: []string{bindingReason(b.d.Pair.Binding.Status)}}
	}
	o.reasons = append(slices.Clone(o.reasons), bindingReason(b.d.Pair.Binding.Status))
	return o
}

func (b *builder) decideBound(g group, e *entry, inBefore, inAfter bool) outcome {
	prec := PrecisionCopy
	if len(g.before) != 0 && g.before[0].precision == PrecisionRecord || len(g.after) != 0 && g.after[0].precision == PrecisionRecord {
		prec = PrecisionRecord
	}
	if g.reparented {
		return g.inconclusive(ReasonAmbiguousLineage, ReasonAmbiguousReplacement)
	}
	if g.basis == BasisAmbiguous || g.basis == BasisRecordAmbiguous {
		return g.inconclusive(ReasonAmbiguousLineage)
	}
	if e != nil && e.ambiguous != "" {
		return g.inconclusive(e.ambiguous)
	}
	if !inBefore && b.publisherOpen(0, g, e) || !inAfter && b.publisherOpen(1, g, e) {
		return g.inconclusive(ReasonPublisherIncomplete)
	}
	if !inBefore {
		return b.decideAfterOnly(g, prec)
	}
	if len(g.after) == 0 {
		return b.decideRemoved(g, prec)
	}
	return b.decideCopy(g, e, inAfter, prec)
}

// publisherOpen looks at a side on which the group does not have a publisher's advisory. Its absence
// proves nothing while the package is installed there, unless that side checked the publisher and
// the version is clear. A group without a unit on that side stands for every version installed there
// that does not have the advisory.
func (b *builder) publisherOpen(side int, g group, e *entry) bool {
	if e == nil {
		return false
	}
	states, units := [2]*state{b.pp.Before, b.pp.After}, [2][]*unit{g.before, g.after}
	other := 1 - side
	if !slices.ContainsFunc(units[other], func(u *unit) bool { return b.fromPublisher(other, u, e) }) {
		return false
	}
	s, name := states[side], units[other][0].name
	var versions []string
	for _, u := range units[side] {
		versions = append(versions, u.version)
	}
	if len(units[side]) == 0 {
		versions = slices.DeleteFunc(slices.Clone(s.versions[name]), func(v string) bool {
			return slices.ContainsFunc(s.units, func(u *unit) bool { return u.name == name && u.version == v && u.affected[e.key] })
		})
	}
	return slices.ContainsFunc(versions, func(v string) bool {
		return s.p.PublisherClear == nil || !s.p.PublisherClear(name, v, entryIDs(e))
	})
}

// fromPublisher reports whether a unit has the advisory from the package's publisher. Another version
// on the same side can have it from the audit tool.
func (b *builder) fromPublisher(side int, u *unit, e *entry) bool {
	return u.affected[e.key] && u.record != nil && slices.ContainsFunc(u.record.Advisories, func(a Advisory) bool {
		return a.Source == model.SourcePublisher && b.cat.keyOf(side, u.name, a) == e.key
	})
}

// inconclusive builds an inconclusive outcome for the group with the given reasons.
func (g group) inconclusive(reasons ...string) outcome {
	return outcome{result: OutcomeInconclusive, basis: g.basis, precision: PrecisionInconclusive, reasons: reasons}
}

// decideAfterOnly decides an advisory that affects an after unit only: new, or inconclusive.
func (b *builder) decideAfterOnly(g group, prec string) outcome {
	// The advisory affects an after unit only.
	var pred *unit
	if len(g.before) == 1 {
		pred = g.before[0]
	}
	switch {
	case !b.comparable:
		return g.inconclusive()
	case pred == nil && (g.basis == BasisNewInstall || g.basis == BasisSameVersionNewReport):
		if !b.pp.Before.complete {
			return g.inconclusive(ReasonBaselineIncomplete)
		}
		if g.basis == BasisSameVersionNewReport {
			return outcome{result: OutcomeNew, basis: g.basis, precision: prec, reasons: []string{ReasonNewlyReported}}
		}
		return outcome{result: OutcomeNew, basis: g.basis, precision: prec, reasons: []string{ReasonRemediationRegression, ReasonNewInstall}}
	case pred == nil:
		return g.inconclusive(ReasonBaselineIncomplete)
	case pred.unknown:
		return g.inconclusive(ReasonBeforeUnitUnknown)
	case pred.version == g.after[0].version:
		return outcome{result: OutcomeNew, basis: g.basis, precision: prec, reasons: []string{ReasonNewlyReported}}
	default:
		return outcome{result: OutcomeNew, basis: g.basis, precision: prec, reasons: []string{ReasonRemediationRegression}}
	}
}

// decideRemoved decides an advisory whose group has no after unit: a removed route or an incomplete after graph.
func (b *builder) decideRemoved(g group, prec string) outcome {
	switch {
	case g.basis != BasisRouteRemoved && g.basis != BasisRecordRemoved:
		return g.inconclusive(ReasonAfterGraphIncomplete)
	case !b.comparable:
		return g.inconclusive()
	default:
		return outcome{result: OutcomeCleared, basis: g.basis, precision: prec, reasons: []string{ReasonRouteRemoved}}
	}
}

// decideCopy decides an advisory present before with an after unit: remaining, or cleared by the before predicate.
func (b *builder) decideCopy(g group, e *entry, inAfter bool, prec string) outcome {
	a, before := g.after[0], g.before[0]
	switch {
	case inAfter:
		return outcome{result: OutcomeRemaining, basis: g.basis, precision: prec}
	case !b.comparable:
		return g.inconclusive()
	case a.unknown:
		return g.inconclusive(ReasonAfterUnitUnknown)
	case a.version == before.version:
		return g.inconclusive(ReasonFeedOmissionSameVersion)
	case prec == PrecisionRecord && b.pp.Before.p.Runtime != b.pp.After.p.Runtime:
		return b.decideRuntimeChanged(g, e, prec)
	case prec == PrecisionRecord && b.pp.Before.p.Runtime == "":
		// No captured markers or platform on either side: equal emptiness proves no environment.
		return g.inconclusive(ReasonEnvironmentUnobserved)
	case prec == PrecisionRecord && slices.Contains(b.pp.After.p.Provided, a.name):
		return g.inconclusive(ReasonReplacedOrProvided)
	}
	return b.decidePredicate(g, e, before.version, a.version, prec)
}

// decidePredicate evaluates the before predicate against the successor version and picks the clearing basis.
func (b *builder) decidePredicate(g group, e *entry, beforeVersion, afterVersion string, prec string) outcome {
	matcher := matcherFor(b.pp.Ecosystem)
	var predicate *Advisory
	if e != nil {
		predicate = e.before
	}
	if predicate == nil {
		return g.inconclusive(ReasonPredicateUnavailable)
	}
	verdict, supported := evaluate(matcher, b.pp.Ecosystem, predicate, beforeVersion, afterVersion)
	switch {
	case !supported:
		return g.inconclusive(ReasonPredicateUnsupported)
	case verdict:
		return g.inconclusive(ReasonPredicateContradictsDetector)
	case b.d.Pair.Frozen:
		return outcome{result: OutcomeCleared, basis: g.basis + BasisSuffixFrozenSource, precision: prec}
	case e.predicateEvidenced():
		return outcome{result: OutcomeCleared, basis: g.basis + BasisSuffixCommonPredicate, precision: prec}
	case !b.sameDetector:
		return g.inconclusive(ReasonDetectorVersionChanged, ReasonSuccessorOutsideBeforePredicate)
	case prerelease(b.pp.Ecosystem, afterVersion):
		// The matchers exclude prereleases as declared ranges do, but audit tools match them;
		// with nothing else evidencing the range, a prerelease successor stays undecided.
		return g.inconclusive(ReasonPrereleaseSuccessor, ReasonSuccessorOutsideBeforePredicate)
	case e.after != nil && !afterPredicateClears(matcher, b.pp.Ecosystem, e.after, beforeVersion, afterVersion):
		// Another unit still reports the advisory with a different range that covers the
		// successor, or that cannot be evaluated: the changed state contradicts the clear.
		return g.inconclusive(ReasonPredicateChanged)
	default:
		// On a live feed a complete fix stops the advisory from being reported, so nothing
		// evidences its range in the changed state. The version changed, the successor is outside
		// the range the baseline recorded, the same detector version ran a complete comparable
		// pass, and no other unit reports a contradicting range. That clears on its own, weaker
		// basis, so a reader can tell it from a frozen or two-sided clear (see the Audit 15
		// contract's change log for the owner's decision).
		return outcome{result: OutcomeCleared, basis: g.basis + BasisSuffixBeforePredicate, precision: prec,
			reasons: []string{ReasonSuccessorOutsideBeforePredicate}}
	}
}

// afterPredicateClears reports whether the advisory as the changed state reports it also puts
// the successor outside its predicate.
func afterPredicateClears(match matcher, ecosystem string, after *Advisory, from, version string) bool {
	affected, supported := evaluate(match, ecosystem, after, from, version)
	return supported && !affected
}

// OutsideRange reports whether version lies outside an advisory's affected range, by the matcher
// that decides a matched copy. readable is false when the range is missing, or it or the version
// cannot be evaluated. It is also false for a prerelease: the matchers exclude one from ordinary
// ranges, while audit tools report it.
func OutsideRange(ecosystem, affected, version string) (outside, readable bool) {
	if affected == "" || prerelease(ecosystem, version) {
		return false, false
	}
	inside, supported := matcherFor(ecosystem)(version, affected)
	return supported && !inside, supported
}

var pythonPrerelease = regexp.MustCompile(`(?i)(a|b|c|rc|alpha|beta|pre|preview|dev)\.?[0-9]*$`)

// prerelease reports whether version is a prerelease in its ecosystem's own notation.
func prerelease(ecosystem, version string) bool {
	v := strings.TrimPrefix(version, "v")
	switch {
	case model.NodeEcosystem(ecosystem):
		return strings.Contains(v, "-")
	case model.ComposerEcosystem(ecosystem):
		// evaluate already leaves such a version unsupported.
		return !model.IsComposerStable(v)
	case ecosystem == "python":
		return pythonPrerelease.MatchString(strings.SplitN(v, "+", 2)[0])
	}
	// Not known, so the version is never taken for a plain release.
	return true
}

type matcher func(version, constraint string) (bool, bool)

// matcherFor returns the range matcher of an ecosystem. One that decides nothing stands for an
// ecosystem without a matcher. These rules are explicit lists and not columns of the ecosystem
// table, because npm's matcher is in a package that imports model.
func matcherFor(ecosystem string) matcher {
	switch {
	case model.NodeEcosystem(ecosystem):
		return npm.MatchRange
	case model.ComposerEcosystem(ecosystem):
		return model.MatchComposerAdvisory
	case ecosystem == "python":
		return model.MatchPythonSpecifier
	}
	return func(string, string) (bool, bool) { return false, false }
}

// evaluate reports whether version is still inside an advisory's predicate: its affected
// range, or for fix-version evidence, whether no reported fix lies above from and at or below
// version.
func evaluate(match matcher, ecosystem string, a *Advisory, from, version string) (affected, supported bool) {
	if a.Affected != "" {
		return match(version, a.Affected)
	}
	if len(a.FixVersions) == 0 {
		return false, false
	}
	compare := func(x, y string) (int, bool) {
		switch {
		case model.NodeEcosystem(ecosystem):
			if !model.IsVersion(x) || !model.IsVersion(y) {
				return 0, false
			}
			return model.CompareVersions(x, y), true
		case model.ComposerEcosystem(ecosystem):
			if !model.IsComposerStable(x) || !model.IsComposerStable(y) {
				return 0, false
			}
			return model.CompareComposerVersions(x, y), true
		case ecosystem == "python":
			return model.ComparePythonVersions(x, y)
		}
		return 0, false
	}
	// One fix version: the successor is fixed when it reaches a fix above the baseline. Several
	// fix versions usually belong to separate release lines, so reaching a lower line's fix does
	// not fix a version on a higher line: the successor must reach the highest fix, or a fix on
	// its own major.minor line. Anything else is unsupported, never fixed.
	highest, line, raised := true, false, false
	for _, fix := range a.FixVersions {
		up, ok1 := compare(fix, version)
		above, ok2 := compare(fix, from)
		if !ok1 || !ok2 {
			return false, false
		}
		if up > 0 {
			highest = false
		}
		raised = raised || above > 0
		if up <= 0 && above > 0 && (len(a.FixVersions) == 1 || releaseLine(fix) != "" && releaseLine(fix) == releaseLine(version)) {
			line = true
		}
	}
	switch {
	case line || highest && raised && len(a.FixVersions) > 1:
		return false, true
	case len(a.FixVersions) > 1:
		return false, false
	default:
		return true, true
	}
}

// releaseLine is the major.minor prefix of a dotted numeric version, or "" when it has none.
func releaseLine(version string) string {
	parts := strings.SplitN(strings.TrimPrefix(version, "v"), ".", 3)
	if len(parts) < 2 {
		return ""
	}
	for _, p := range parts[:2] {
		if p == "" || strings.Trim(p, "0123456789") != "" {
			return ""
		}
	}
	return parts[0] + "." + parts[1]
}
