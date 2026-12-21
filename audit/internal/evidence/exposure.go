package evidence

import (
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// Units, a closed list.
const (
	unitCopies       = "affected_copies"
	unitAssociations = "advisory_associations"
	unitRecords      = "affected_records"
	unitAdvisories   = "distinct_advisories"
	unitNative       = "native_records"
)

var unitDefinitions = []UnitDefinition{
	{unitCopies, copiesDefinition},
	{unitAssociations, "Advisory x affected copy pairs at copy precision; advisory x affected record pairs at record precision; labelled per project"},
	{unitRecords, "Distinct package name and version with an advisory, per project"},
	{unitAdvisories, "Distinct primary advisory IDs"},
	{unitNative, "The native tool's own printed total, per project and tool, in that tool's unit"},
}

// Null reasons of a count, in the order a total reports them.
const (
	reasonScopeNotAudited   = "scope_not_audited"
	reasonDetector          = "detector_not_complete"
	reasonCopies            = "copies_not_computed"
	reasonRecordScope       = "record_scope_not_tracked"
	precisionCopy           = "copy"
	precisionRecord         = "record"
	statusAffected          = "affected"
	statusUnknown           = "unknown"
	reasonOutOfScope        = "out_of_scope"
	reasonUnmatchedAdvisory = "unmatched_advisory"
)

var nullOrder = []string{reasonDetector, reasonCopies, reasonRecordScope}

// projectView is one selected project with what it can supply.
type projectView struct {
	index   int
	project model.Project
	// records is true when the detector supplies the project's records; copies holds its
	// computed copies, nil at record precision.
	records bool
	copies  *facts.ProjectCopies
}

// The affected-copies unit names the managers whose copies it counts. A Yarn copy is one locked
// resolution, so a bundle with a Yarn project names Yarn too; any other bundle keeps the text
// it had before Yarn copies were computed.
const (
	copiesDefinition     = "Distinct affected installed locations: remediation.json copies with status affected (npm, pnpm)"
	copiesDefinitionYarn = "Distinct affected installed locations: remediation.json copies with status affected (npm, pnpm, yarn)"
)

// units are the unit definitions of a bundle with these projects.
func units(projects []model.Project) []UnitDefinition {
	out := slices.Clone(unitDefinitions)
	if slices.ContainsFunc(projects, func(p model.Project) bool { return p.Ecosystem == model.EcosystemYarn }) {
		out[slices.IndexFunc(out, func(u UnitDefinition) bool { return u.Unit == unitCopies })].Definition = copiesDefinitionYarn
	}
	return out
}

// computedCopies returns project i's copies when the companion computed them.
func computedCopies(in Input, i int, p model.Project) *facts.ProjectCopies {
	if !model.NodeEcosystem(p.Ecosystem) || i >= len(in.Copies) {
		return nil
	}
	c := &in.Copies[i]
	if c.Dir != p.Dir || c.Ecosystem != p.Ecosystem || c.Status != "computed" && c.Status != "partial" ||
		slices.Contains(c.Reasons, "lockfile_unavailable") || slices.Contains(c.Reasons, "lockfile_graph_unavailable") {
		return nil
	}
	return c
}

// audited reports whether the run audited a scope: every scope for --scope all, else only the
// requested one.
func audited(runScope, scope string) bool { return runScope == "all" || runScope == scope }

// supply is one project's contribution to one count: a value or the reason it has none.
type supply struct {
	value  int
	ids    []string
	reason string
}

func (v projectView) supply(unit, scope string) supply {
	if !v.records {
		return supply{reason: reasonDetector}
	}
	if unit == unitCopies || unit == unitAssociations && v.copies != nil {
		if v.copies == nil {
			return supply{reason: reasonCopies}
		}
		n := 0
		for _, c := range v.copies.Copies {
			if c.Status == statusAffected && (scope == "all" || c.Scope == scope) {
				if unit == unitCopies {
					n++
				} else {
					n += len(c.AdvisoryIDs)
				}
			}
		}
		return supply{value: n}
	}
	if scope == statusUnknown {
		return supply{reason: reasonRecordScope}
	}
	s := supply{}
	for _, l := range scopeLibraries(v.project.Libraries, scope) {
		switch unit {
		case unitAssociations:
			s.value += len(l.Advisories)
		case unitRecords:
			s.value++
		case unitAdvisories:
			for _, a := range l.Advisories {
				s.ids = append(s.ids, a.ID())
			}
		}
	}
	return s
}

// count totals one unit in one scope over the selected projects.
func count(views []projectView, runScope, unit, scope string) Count {
	c := Count{ProjectsTotal: len(views)}
	if !audited(runScope, scope) {
		c.Reason = text(reasonScopeNotAudited)
		return c
	}
	total := 0
	var ids []string
	reasons := map[string]bool{}
	for _, v := range views {
		s := v.supply(unit, scope)
		if s.reason != "" {
			reasons[s.reason] = true
			continue
		}
		c.ProjectsCovered++
		total += s.value
		ids = append(ids, s.ids...)
	}
	for _, reason := range nullOrder {
		if reasons[reason] {
			c.Reason = text(reason)
			return c
		}
	}
	if unit == unitAdvisories {
		slices.Sort(ids)
		total = len(slices.Compact(ids))
	}
	c.Value = &total
	return c
}

func scopeCounts(views []projectView, runScope, scope string) ScopeCounts {
	return ScopeCounts{
		AffectedCopies:       count(views, runScope, unitCopies, scope),
		AdvisoryAssociations: count(views, runScope, unitAssociations, scope),
		AffectedRecords:      count(views, runScope, unitRecords, scope),
		DistinctAdvisories:   count(views, runScope, unitAdvisories, scope),
	}
}

// widest is the broadest scope the run audited.
func widest(runScope string) string {
	if runScope == "prod" || runScope == "dev" {
		return runScope
	}
	return "all"
}

// overlap states the non-additive relations between units over the widest audited scope.
func overlap(views []projectView, runScope string, scopes Scopes) []Overlap {
	base := scopes.All
	switch widest(runScope) {
	case "prod":
		base = scopes.Prod
	case "dev":
		base = scopes.Dev
	}
	copyFact := func(fact string, units []string, counted func(facts.ProjectCopies) int) Overlap {
		o := Overlap{Fact: fact, Units: units}
		if base.AffectedCopies.Value == nil {
			o.Reason = base.AffectedCopies.Reason
			return o
		}
		n := 0
		for _, v := range views {
			n += counted(*v.copies)
		}
		o.Value = &n
		return o
	}
	copies := func(keep func(facts.Copy) bool) func(facts.ProjectCopies) int {
		return func(p facts.ProjectCopies) int {
			n := 0
			for _, c := range p.Copies {
				if c.Status == statusAffected && keep(c) {
					n++
				}
			}
			return n
		}
	}
	return []Overlap{
		bothScopes(views, runScope, scopes),
		copyFact("records_with_several_copies", []string{unitRecords, unitCopies}, func(p facts.ProjectCopies) int {
			n := 0
			for _, r := range p.Records {
				if r.Affected > 1 {
					n++
				}
			}
			return n
		}),
		copyFact("copies_with_several_advisories", []string{unitCopies, unitAssociations}, copies(func(c facts.Copy) bool { return len(c.AdvisoryIDs) > 1 })),
		copyFact("copies_shared_by_members", []string{unitCopies}, copies(func(c facts.Copy) bool { return len(c.Members) > 1 })),
	}
}

// bothScopes counts primary advisory IDs reported on production and on development records.
func bothScopes(views []projectView, runScope string, scopes Scopes) Overlap {
	o := Overlap{Fact: "advisories_in_both_scopes", Units: []string{unitAdvisories}}
	switch {
	case runScope != "all":
		o.Reason = text(reasonScopeNotAudited)
		return o
	case scopes.All.DistinctAdvisories.Value == nil:
		o.Reason = scopes.All.DistinctAdvisories.Reason
		return o
	}
	ids := func(scope string) map[string]bool {
		out := map[string]bool{}
		for _, v := range views {
			for _, id := range v.supply(unitAdvisories, scope).ids {
				out[id] = true
			}
		}
		return out
	}
	prod, dev := ids("prod"), ids("dev")
	n := 0
	for id := range prod {
		if dev[id] {
			n++
		}
	}
	o.Value = &n
	return o
}

// notCovered names each selected or excluded project a count does not cover, and why.
func notCovered(views []projectView, excluded []string) []NotCovered {
	out := []NotCovered{}
	for _, dir := range excluded {
		out = append(out, NotCovered{Project: dir, Reason: "excluded"})
	}
	for _, v := range views {
		switch {
		case !v.records:
			out = append(out, NotCovered{Project: v.project.Dir, Reason: reasonDetector})
		case v.copies == nil:
			out = append(out, NotCovered{Project: v.project.Dir, Reason: reasonCopies})
		}
	}
	return out
}

func precision(views []projectView) []Precision {
	out := []Precision{}
	for _, v := range views {
		p := Precision{Project: v.project.Dir, Precision: precisionRecord}
		if v.copies != nil {
			p.Precision = precisionCopy
		}
		out = append(out, p)
	}
	return out
}
