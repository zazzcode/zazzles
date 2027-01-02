package facts

import (
	"cmp"
	"maps"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// Waiting is the step for a package that an action moves, and that cannot be done yet for a reason.
func (a PlanAction) Waiting(reason string) RecommendationStep {
	return RecommendationStep{Action: "upgrade-blocked", Package: a.Package, Location: a.Location, Target: a.Target, Reason: reason,
		Current: a.Current, ChangeSize: a.ChangeSize, RefactorRequired: refactorChange(a.ChangeSize, a.Current)}
}

// NameTheRest adds to a plan the vulnerable packages of one input that the plan neither clears nor names. So the
// plan says what becomes of every package, however the evaluation missed it. c is the evaluation of the input, and
// unassessed gives the reason for a location that it does not have, "" when nothing more is known.
func (p *ConsolidatedPlan) NameTheRest(input string, c ProjectCandidates, graph Graph, libraries []model.Library, unassessed func(location string) string) {
	if p == nil {
		return
	}
	known, assessed := map[string]bool{}, map[string]bool{}
	for _, a := range c.Assessments {
		assessed[a.Location] = true
	}
	for _, location := range p.Covered {
		known[location] = true
	}
	for _, c := range p.Remaining {
		known[c.Location] = true
	}
	for _, library := range libraries {
		if len(library.Advisories) == 0 {
			continue
		}
		var at, ids []string
		for _, location := range slices.Sorted(maps.Keys(graph.Nodes)) {
			if node := graph.Nodes[location]; node.Name == library.Name && node.Version == library.Version {
				at = append(at, location)
			}
		}
		if len(at) == 0 {
			at = []string{input + "#" + library.Name + "@" + library.Version}
		}
		for _, advisory := range library.Advisories {
			ids = append(ids, originalAdvisoryID(advisory.IDs))
		}
		slices.Sort(ids)
		for _, location := range at {
			if known[location] {
				continue
			}
			reason := model.ReasonNotPlanned + ":" + input
			if !assessed[location] {
				reason = cmp.Or(unassessed(location), model.ReasonNotAssessed)
			}
			p.Remaining = append(p.Remaining, RecommendationCopy{Location: location, Record: &RecordKey{Name: library.Name, Version: library.Version},
				Name: library.Name, Version: library.Version, AdvisoryIDs: slices.Compact(ids), Selectors: []Edge{}, Reason: reason})
		}
	}
}
