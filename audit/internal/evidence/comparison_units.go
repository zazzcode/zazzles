package evidence

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/compare"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// Per-unit results.
const (
	unitFullyCleared      = "fully_cleared"
	unitPartiallyCleared  = "partially_cleared"
	unitRemoved           = "removed"
	unitUnchangedAffected = "unchanged_affected"
	unitInconclusive      = "inconclusive"
	// Runtime floor reasons and the fixed compatibility statement.
	floorUnavailable = "engine_constraint_unavailable"
	floorNoOption    = "no_runtime_option"
	floorNotInferred = "not_inferred"
)

// unitResults gives one entry per baseline-affected unit: its successors, every advisory it had
// and every advisory new on its successor, each with the row that decided it.
func unitResults(in ComparisonInput) ([]UnitResult, int) {
	aliases := newAliasIndex(in.Delta, in.Before.Findings, in.After.Findings)
	out := []UnitResult{}
	for _, c := range in.Delta.Correspondences() {
		for _, b := range c.Before {
			if len(b.Affected) == 0 {
				continue
			}
			out = append(out, correspondenceUnit(in, c, b, aliases))
		}
	}
	out = append(out, absentUnits(in, aliases)...)
	slices.SortStableFunc(out, func(a, b UnitResult) int {
		return cmp.Or(cmp.Compare(a.Project, b.Project), cmp.Compare(a.BeforeUnit.ID, b.BeforeUnit.ID))
	})
	if len(out) > unitsCap {
		return out[:unitsCap], len(out) - unitsCap
	}
	return out, 0
}

func unitRef(u compare.UnitView) UnitRef {
	return UnitRef{ID: u.ID, Name: u.Name, Version: u.Version, Location: optional(u.Location), Scope: u.Scope}
}

func correspondenceUnit(in ComparisonInput, c compare.Correspondence, b compare.UnitView, aliases aliasIndex) UnitResult {
	basis := c.Basis
	u := UnitResult{Project: c.Project, BeforeUnit: unitRef(b), AfterUnits: []UnitRef{}, MatchBasis: &basis, Advisories: []UnitAdvisory{}}
	successorKeys := map[string]bool{}
	for _, a := range c.After {
		u.AfterUnits = append(u.AfterUnits, unitRef(a))
		for _, k := range a.Affected {
			successorKeys[k] = true
		}
	}
	rows := map[string]*compare.Row{}
	for _, r := range c.Rows {
		if r.Advisory != nil {
			rows[r.Advisory.Key] = r
		}
	}
	own := map[string]bool{}
	for _, k := range b.Affected {
		own[k] = true
	}
	for _, k := range slices.Sorted(maps.Keys(rows)) {
		if !own[k] && !successorKeys[k] {
			continue
		}
		r := rows[k]
		var rowBasis *string
		if r.MatchBasis != "" {
			rowBasis = optional(r.MatchBasis)
		}
		u.Advisories = append(u.Advisories, UnitAdvisory{ID: primaryID(r.Advisory.IDs, k), Key: k,
			Aliases: aliases.lookup(c.Project, k), Outcome: r.Outcome, Basis: rowBasis, RowID: r.ID,
			SuccessorOnly: !own[k]})
	}
	u.UnitResult = unitResult(u.Advisories, len(c.After) > 0)
	if slices.ContainsFunc(u.Advisories, func(a UnitAdvisory) bool { return a.Outcome == compare.OutcomeRemaining }) && len(c.After) > 0 {
		u.RuntimeFloor, u.RuntimeFloorReason = runtimeFloor(in, c.Project, c.After[0])
	}
	return u
}

// unitResult applies §4.4 to a unit's advisory outcomes. A clear beside an inconclusive
// advisory, with nothing remaining, stays inconclusive: no rule credits it as a partial clear.
func unitResult(advisories []UnitAdvisory, successor bool) string {
	has := func(outcome string) bool {
		return slices.ContainsFunc(advisories, func(a UnitAdvisory) bool { return a.Outcome == outcome })
	}
	switch {
	case has(compare.OutcomeCleared) && !successor:
		return unitRemoved
	case has(compare.OutcomeCleared) && !has(compare.OutcomeRemaining) && !has(compare.OutcomeNew) && !has(compare.OutcomeInconclusive):
		return unitFullyCleared
	case has(compare.OutcomeCleared) && (has(compare.OutcomeRemaining) || has(compare.OutcomeNew)):
		return unitPartiallyCleared
	case has(compare.OutcomeInconclusive):
		return unitInconclusive
	default:
		return unitUnchangedAffected
	}
}

// absentUnits lists the affected units of a project present before only; the comparator writes
// a scope row for it and no advisory row.
func absentUnits(in ComparisonInput, aliases aliasIndex) []UnitResult {
	scopeRows := map[string]*compare.Row{}
	for _, r := range in.Result.Rows {
		if r.Kind == compare.KindScope && r.Subject == "project" {
			scopeRows[in.Delta.RowProject(r)] = r
		}
	}
	absent := map[string]bool{}
	for _, pp := range in.Pair.Projects {
		if pp.After == nil {
			absent[pp.Key] = true
		}
	}
	out := []UnitResult{}
	for _, b := range in.Delta.Units(0) {
		if !absent[b.Project] || len(b.Affected) == 0 {
			continue
		}
		u := UnitResult{Project: b.Project, BeforeUnit: unitRef(b), AfterUnits: []UnitRef{}, Advisories: []UnitAdvisory{},
			UnitResult: unitInconclusive}
		rowID := ""
		if r := scopeRows[b.Project]; r != nil {
			rowID = r.ID
		}
		for _, k := range b.Affected {
			id, _, _ := strings.Cut(k, "@")
			u.Advisories = append(u.Advisories, UnitAdvisory{ID: id, Key: k, Aliases: aliases.lookup(b.Project, k),
				Outcome: compare.OutcomeInconclusive, RowID: rowID})
		}
		out = append(out, u)
	}
	return out
}

// primaryID is the primary tool ID of a row's advisory.
func primaryID(ids []string, key string) string {
	if id := model.PrimaryAdvisoryID(ids); id != "" {
		return id
	}
	id, _, _ := strings.Cut(key, "@")
	return id
}

// runtimeFloor reads the after bundle's runtime option for the successor's controller, beside
// the declared and observed runtimes. It never judges compatibility.
func runtimeFloor(in ComparisonInput, project string, successor compare.UnitView) (*RuntimeFloor, *string) {
	if in.After.Candidates == nil {
		return nil, optional(floorUnavailable)
	}
	for _, pc := range in.After.Candidates {
		if compare.ProjectKey(pc.Dir, pc.Ecosystem) != project || pc.Recommendations == nil {
			continue
		}
		for _, r := range *pc.Recommendations {
			if r.RuntimeOption == nil || !controls(r, successor) {
				continue
			}
			f := &RuntimeFloor{Controller: r.Controller.Name, CandidateTarget: r.RuntimeOption.Target,
				CandidateEngines: maps.Clone(r.RuntimeOption.Engines), Compatibility: floorNotInferred,
				ObservedRuntime: observedRuntime(in.After.Findings, pc.Dir, pc.Ecosystem)}
			if f.CandidateEngines == nil {
				f.CandidateEngines = map[string]string{}
			}
			if rt := pc.Runtime; rt != nil && rt.Current != "" {
				f.DeclaredRuntime = &DeclaredRuntime{Runtime: rt.Runtime, Value: rt.Current, Source: rt.CurrentSource}
			}
			return f, nil
		}
	}
	return nil, optional(floorNoOption)
}

// controls reports whether a recommendation's controller is, or covers, the successor copy.
func controls(r facts.Recommendation, u compare.UnitView) bool {
	if r.Controller.To != "" && r.Controller.To == u.Location {
		return true
	}
	for _, c := range append(slices.Clone(r.Covered), r.Remaining...) {
		if u.Location != "" && c.Location == u.Location || u.Location == "" && c.Name == u.Name && c.Version == u.Version {
			return true
		}
	}
	return false
}

// observedRuntime is the runtime the run record observed for the project's tool.
func observedRuntime(f model.Findings, dir, ecosystem string) *string {
	if f.Run == nil {
		return nil
	}
	tool := ""
	for _, p := range f.Projects {
		if p.Dir == dir && p.Ecosystem == ecosystem {
			tool = p.Tool.Name
		}
	}
	for _, t := range f.Run.Tools {
		if t.Name == tool && t.Runtime != nil {
			return optional(t.Runtime.Name + " " + t.Runtime.Version)
		}
	}
	return nil
}

// aliasIndex joins both sides' enrichment aliases to the comparator's advisory key through
// the catalog's per-side key. Aliases are display data; they never join entries.
type aliasIndex map[string][]string

func newAliasIndex(d *compare.Delta, sides ...model.Findings) aliasIndex {
	idx := aliasIndex{}
	for side, f := range sides {
		for _, p := range f.Projects {
			project := compare.ProjectKey(p.Dir, p.Ecosystem)
			for _, l := range p.Libraries {
				for _, a := range l.Advisories {
					if a.Enrichment == nil || len(a.Enrichment.Aliases) == 0 {
						continue
					}
					key := d.AdvisoryKey(project, side, l.Name, a.IDs)
					if key == "" {
						key = model.PrimaryAdvisoryID(a.IDs) + "@" + p.Ecosystem + "/" + l.Name
					}
					idx[project+"\x00"+key] = append(idx[project+"\x00"+key], a.Enrichment.Aliases...)
				}
			}
		}
	}
	for k, v := range idx {
		slices.Sort(v)
		idx[k] = slices.Compact(v)
	}
	return idx
}

func (idx aliasIndex) lookup(project, key string) []string {
	if v := idx[project+"\x00"+key]; v != nil {
		return slices.Clone(v)
	}
	return []string{}
}
