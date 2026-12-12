package evidence

import (
	"cmp"
	"maps"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/compare"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// Tracking statuses, strengths and reasons (Audit 18B §4.10).
const (
	trackNew        = "new"
	trackPartial    = "partially_remediated"
	trackOpen       = "open"
	trackUnverified = "unverified"
	trackRemediated = "remediated"

	// Strengths from strongest to weakest; strengthOrder ranks them.
	strengthFrozen   = "frozen_source"
	strengthTwoSided = "two_sided_predicate"
	strengthRemoval  = "removal"
	strengthLiveFeed = "live_feed_range"

	trackRemainingUnits = "remaining_units"
	trackNewUnits       = "new_units"
	trackUnitsUnknown   = "units_unknown"
	// trackNoRow marks a key of a project on both sides that no comparator row decided; it never
	// reads remediated.
	trackNoRow = "no_comparator_row"

	basisRowUnits = "row_units"
)

var strengthOrder = []string{strengthFrozen, strengthTwoSided, strengthRemoval, strengthLiveFeed}

// trackFacts is what the status rules read about one advisory key of one project.
type trackFacts struct {
	outcomes                compare.Transitions
	unitsBefore, unitsAfter int
	unknown                 [2]int
	// absent is the project_absent_* reason of a project on one side only.
	absent string
	// bases are the cleared rows' match bases; mapped the inconclusive rows' §4.3 reasons.
	bases  []string
	mapped []string
	frozen bool
	// unbound is a pair whose binding is not bound.
	unbound bool
}

// trackStatus applies §4.10's advisory rules in order, the first match winning, and names the
// weakest clearing basis. It reads the comparator's row outcomes and never re-decides them.
func trackStatus(f trackFacts) (string, []string, *string) {
	o := f.outcomes
	rows := o.Cleared + o.Remaining + o.New + o.Inconclusive
	reasons := []string{}
	var status string
	switch {
	case f.unitsBefore == 0 && o.New > 0:
		status = trackNew
	case o.Cleared > 0 && (o.Remaining > 0 || o.New > 0):
		status = trackPartial
		if o.Remaining > 0 {
			reasons = append(reasons, trackRemainingUnits)
		}
		if o.New > 0 {
			reasons = append(reasons, trackNewUnits)
		}
	case o.Remaining > 0 || o.New > 0:
		status = trackOpen
	case o.Inconclusive > 0 || f.absent != "" || f.unknown[0] > 0 || f.unknown[1] > 0 || rows == 0:
		status = trackUnverified
		if f.absent != "" {
			reasons = append(reasons, f.absent)
		} else if rows == 0 {
			reasons = append(reasons, trackNoRow)
		}
		if f.unknown[0] > 0 || f.unknown[1] > 0 {
			reasons = append(reasons, trackUnitsUnknown)
		}
		reasons = append(reasons, f.mapped...)
	default:
		status = trackRemediated
	}
	if o.Cleared > 0 && f.unbound {
		reasons = append(reasons, claimBindingNotBound)
	}
	slices.Sort(reasons)
	return status, slices.Compact(reasons), weakest(clearStrengths(f.bases, f.frozen))
}

// clearStrengths names the strength of each cleared row's basis. A removal clear is as strong
// as the frozen pair it was decided on, and otherwise rests on a complete graph alone.
func clearStrengths(bases []string, frozen bool) []string {
	var out []string
	for _, b := range bases {
		switch clearBasis(b) {
		case compare.BasisSuffixFrozenSource:
			out = append(out, strengthFrozen)
		case compare.BasisSuffixCommonPredicate:
			out = append(out, strengthTwoSided)
		case compare.BasisRouteRemoved, compare.BasisRecordRemoved:
			out = append(out, map[bool]string{true: strengthFrozen, false: strengthRemoval}[frozen])
		case compare.BasisSuffixBeforePredicate:
			out = append(out, strengthLiveFeed)
		}
	}
	return out
}

// weakest returns the weakest of the strengths, or nil for none.
func weakest(strengths []string) *string {
	rank := -1
	for _, s := range strengths {
		rank = max(rank, slices.Index(strengthOrder, s))
	}
	if rank < 0 {
		return nil
	}
	return optional(strengthOrder[rank])
}

// libraryStatus applies §4.10's library rules in order to its advisories' statuses.
func libraryStatus(statuses []string, cleared, unknown bool) string {
	actionable := slices.ContainsFunc(statuses, func(s string) bool { return s == trackOpen || s == trackPartial || s == trackNew })
	switch {
	case len(statuses) > 0 && !slices.ContainsFunc(statuses, func(s string) bool { return s != trackNew }):
		return trackNew
	case actionable && cleared:
		return trackPartial
	case actionable:
		return trackOpen
	case slices.Contains(statuses, trackUnverified) || unknown:
		return trackUnverified
	default:
		return trackRemediated
	}
}

// trackAcc collects one advisory entry while the rows and units are read.
type trackAcc struct {
	t     AdvisoryTrack
	f     trackFacts
	units [2]map[string]bool
}

// add counts one of the key's advisory rows by outcome and keeps its ID.
func (a *trackAcc) add(r *compare.Row) {
	a.t.IDs = append(a.t.IDs, r.Advisory.IDs...)
	a.t.RowsTotal++
	if len(a.t.RowIDs) < rowIDLimit {
		a.t.RowIDs = append(a.t.RowIDs, r.ID)
	} else {
		a.t.RowIDsOmitted++
	}
	switch r.Outcome {
	case compare.OutcomeCleared:
		a.t.Outcomes.Cleared++
		a.f.bases = append(a.f.bases, r.MatchBasis)
		if basis := clearBasis(r.MatchBasis); basis != "" {
			a.t.BasisCounts[basis]++
		}
	case compare.OutcomeRemaining:
		a.t.Outcomes.Remaining++
	case compare.OutcomeNew:
		a.t.Outcomes.New++
	case compare.OutcomeInconclusive:
		a.t.Outcomes.Inconclusive++
		a.f.mapped = append(a.f.mapped, mappedReasons(r.Reasons)...)
	}
}

// finish sets the unit counts from the collected units and the package's unknown units, and
// applies the status rules.
func (a *trackAcc) finish(pu [2]packageUnits) AdvisoryTrack {
	a.t.UnitsBefore, a.t.UnitsAfter = len(a.units[0]), len(a.units[1])
	a.t.UnitsUnknownBefore, a.t.UnitsUnknownAfter = len(pu[0].unknown), len(pu[1].unknown)
	a.f.outcomes, a.f.unitsBefore, a.f.unitsAfter = a.t.Outcomes, a.t.UnitsBefore, a.t.UnitsAfter
	a.f.unknown = [2]int{a.t.UnitsUnknownBefore, a.t.UnitsUnknownAfter}
	slices.Sort(a.t.IDs)
	a.t.IDs = slices.Compact(a.t.IDs)
	a.t.Status, a.t.Reasons, a.t.Strength = trackStatus(a.f)
	return a.t
}

// unitIndex holds, per project and package, each side's units: affected IDs, unknown IDs and
// versions.
type unitIndex map[string]*[2]packageUnits

type packageUnits struct {
	affected, unknown map[string]bool
	versions          []string
}

func newUnitIndex(d *compare.Delta) unitIndex {
	idx := unitIndex{}
	for side := range 2 {
		for _, u := range d.Units(side) {
			k := u.Project + "\x00" + u.Name
			if idx[k] == nil {
				idx[k] = &[2]packageUnits{{affected: map[string]bool{}, unknown: map[string]bool{}}, {affected: map[string]bool{}, unknown: map[string]bool{}}}
			}
			p := &idx[k][side]
			if u.Unknown {
				p.unknown[u.ID] = true
			} else if len(u.Affected) > 0 {
				p.affected[u.ID] = true
			}
			if u.Version != "" {
				p.versions = append(p.versions, u.Version)
			}
		}
	}
	for _, sides := range idx {
		for i := range sides {
			slices.Sort(sides[i].versions)
			sides[i].versions = slices.Compact(sides[i].versions)
		}
	}
	return idx
}

func (idx unitIndex) get(project, pkg string) [2]packageUnits {
	if p := idx[project+"\x00"+pkg]; p != nil {
		return *p
	}
	return [2]packageUnits{}
}

// tracking groups the comparator's advisory rows by project and key, and the entries by
// library. Unit counts are distinct comparator units; outcomes count rows.
func tracking(in ComparisonInput, aliases aliasIndex) Tracking {
	d, pair := in.Delta, in.Pair
	frozen, unbound := pair.Frozen, in.Result.Summary.Binding.Status != compare.BindingBound
	projects := map[string]*compare.ProjectPair{}
	for _, pp := range pair.Projects {
		projects[pp.Key] = pp
	}
	entries := map[string]*trackAcc{}
	entry := func(project, key, name string) *trackAcc {
		id := project + "\x00" + key
		if a := entries[id]; a != nil {
			return a
		}
		pp := projects[project]
		a := &trackAcc{units: [2]map[string]bool{{}, {}}, f: trackFacts{frozen: frozen, unbound: unbound}}
		a.t = AdvisoryTrack{Project: project, Key: key, Package: name, IDs: []string{}, Aliases: aliases.lookup(project, key),
			ScopeBefore: pair.Before.Scope, ScopeAfter: pair.After.Scope, UnitsBasis: basisRowUnits, OutcomesBasis: basisComparatorRows,
			BasisCounts: map[string]int{}, RowIDs: []string{}}
		for _, b := range clearBases {
			a.t.BasisCounts[b] = 0
		}
		if pp != nil {
			a.t.Ecosystem = pp.Ecosystem
			switch {
			case pp.Before == nil:
				a.f.absent = compare.ReasonProjectAbsentBefore
			case pp.After == nil:
				a.f.absent = compare.ReasonProjectAbsentAfter
			}
		}
		if pkg, before, after, ok := d.TrackedAdvisory(project, key); ok {
			a.t.Package = pkg
			for _, facts := range []*compare.AdvisoryFacts{before, after} {
				if facts != nil {
					a.t.IDs = append(a.t.IDs, facts.IDs...)
				}
			}
			if before != nil {
				a.t.BandBefore = optional(before.Band)
			}
			if after != nil {
				a.t.BandAfter = optional(after.Band)
			}
		}
		entries[id] = a
		return a
	}
	for side := range 2 {
		for _, u := range d.Units(side) {
			for _, k := range u.Affected {
				entry(u.Project, k, u.Name).units[side][u.ID] = true
			}
		}
	}
	for _, r := range in.Result.Rows {
		if r.Kind != compare.KindAdvisory || r.Advisory == nil {
			continue
		}
		entry(d.RowProject(r), r.Advisory.Key, r.Subject).add(r)
	}
	units := newUnitIndex(d)
	out := Tracking{Advisories: []AdvisoryTrack{}, Libraries: []LibraryTrack{},
		AliasesEnriched: AliasSides{Before: model.EnrichedDetails(in.Before.Findings.AdvisoryDetails), After: model.EnrichedDetails(in.After.Findings.AdvisoryDetails)}}
	for _, id := range slices.Sorted(maps.Keys(entries)) {
		a := entries[id]
		out.Advisories = append(out.Advisories, a.finish(units.get(a.t.Project, a.t.Package)))
	}
	slices.SortFunc(out.Advisories, func(x, y AdvisoryTrack) int {
		return cmp.Or(cmp.Compare(x.Project, y.Project), cmp.Compare(x.Key, y.Key))
	})
	out.Libraries = libraries(out.Advisories, units)
	return out
}

// libraries gives one entry per project, ecosystem and package with an advisory entry.
func libraries(advisories []AdvisoryTrack, units unitIndex) []LibraryTrack {
	type libKey struct{ project, ecosystem, pkg string }
	byLib := map[libKey][]AdvisoryTrack{}
	for _, a := range advisories {
		k := libKey{a.Project, a.Ecosystem, a.Package}
		byLib[k] = append(byLib[k], a)
	}
	keys := slices.SortedFunc(maps.Keys(byLib), func(x, y libKey) int {
		return cmp.Or(cmp.Compare(x.project, y.project), cmp.Compare(x.ecosystem, y.ecosystem), cmp.Compare(x.pkg, y.pkg))
	})
	out := []LibraryTrack{}
	for _, k := range keys {
		pu := units.get(k.project, k.pkg)
		l := LibraryTrack{Project: k.project, Ecosystem: k.ecosystem, Package: k.pkg, VersionsBefore: nonNil(pu[0].versions),
			VersionsAfter: nonNil(pu[1].versions), UnitsBasis: basisRowUnits, UnitsBefore: len(pu[0].affected), UnitsAfter: len(pu[1].affected),
			UnitsUnknownBefore: len(pu[0].unknown), UnitsUnknownAfter: len(pu[1].unknown), Advisories: []LibraryAdvisory{}}
		var statuses, strengths []string
		cleared := false
		for _, a := range byLib[k] {
			l.Advisories = append(l.Advisories, LibraryAdvisory{Key: a.Key, Status: a.Status, Strength: a.Strength})
			statuses = append(statuses, a.Status)
			if a.Strength != nil {
				strengths = append(strengths, *a.Strength)
			}
			cleared = cleared || a.Outcomes.Cleared > 0
		}
		l.Status = libraryStatus(statuses, cleared, l.UnitsUnknownBefore+l.UnitsUnknownAfter > 0)
		l.Strength = weakest(strengths)
		out = append(out, l)
	}
	return out
}

func nonNil(list []string) []string {
	if list == nil {
		return []string{}
	}
	return list
}
