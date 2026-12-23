package compare

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// CompareChain computes the whole stack of a chain. first is the computed comparison from the
// baseline to the intermediate state and second the one from there to the changed state. They
// decide only advisory rows that a changed runtime alone would leave undecided.
func CompareChain(pair *Pair, first, second *Delta) (*Delta, error) {
	return compareWith(pair, first, second)
}

// decideRuntimeChanged decides a record whose version and runtime both changed. One comparison
// cannot tell which of the two stopped the report. In a chain the steps can: the first changed
// only the runtime and kept the advisory on the same version, and the second cleared it by version on one
// runtime. The baseline's own range must clear the successor too.
func (b *builder) decideRuntimeChanged(g group, e *entry, prec string) outcome {
	if b.first == nil || b.second == nil {
		return g.inconclusive(ReasonEnvironmentChanged)
	}
	if reason := b.runtimeOnlyStep(); reason != "" {
		return g.inconclusive(ReasonEnvironmentChanged, reason)
	}
	step := b.clearedInSecond(g, e)
	if step == "" {
		return g.inconclusive(ReasonEnvironmentChanged, ReasonSecondStepNotCleared)
	}
	o := b.decidePredicate(g, e, g.before[0].version, g.after[0].version, prec)
	if o.result != OutcomeCleared {
		return o
	}
	suffix := strings.TrimPrefix(o.basis, g.basis)
	if step == BasisSuffixBeforePredicate && suffix != step {
		suffix = step
		o.reasons = append(slices.Clone(o.reasons), ReasonSuccessorOutsideBeforePredicate)
	}
	o.basis = g.basis + BasisPartRuntimeSteps + suffix
	return o
}

// runtimeOnlyStep returns "" when the first step changed the project's runtime and nothing else
// that a clear rests on, and otherwise the reason.
func (b *builder) runtimeOnlyStep() string {
	first, second := b.first.Pair, b.second.Pair
	i := slices.IndexFunc(first.Projects, func(pp *ProjectPair) bool { return pp.Key == b.pp.Key })
	if i < 0 || first.Projects[i].Before == nil || first.Projects[i].After == nil {
		return ReasonFirstStepIncomplete
	}
	// A step whose capture is weaker than the whole pair's must not lend it a clear.
	for _, step := range []*Pair{first, second} {
		if s := step.Binding.Status; s != BindingBound && s != b.d.Pair.Binding.Status {
			return ReasonFirstStepIncomplete
		}
	}
	before, after := first.Projects[i].Before, first.Projects[i].After
	okBefore, _ := detectionComplete(before.p)
	okAfter, _ := detectionComplete(after.p)
	switch {
	case !okBefore || !okAfter || !before.complete || !after.complete || before.p.Runtime == "" || after.p.Runtime == "":
		return ReasonFirstStepIncomplete
	case before.p.Tool != after.p.Tool || before.p.ToolVersion != after.p.ToolVersion:
		return ReasonFirstStepDetector
	case first.Before.Scope != first.After.Scope || len(missingScopePasses(before.p, after.p)) != 0:
		return ReasonFirstStepScope
	}
	if !slices.Equal(lockedPackages(before.p, false), lockedPackages(after.p, false)) {
		return ReasonFirstStepPackages
	}
	if !slices.Equal(reportedAdvisories(before.p, false), reportedAdvisories(after.p, false)) {
		return ReasonFirstStepAdvisories
	}
	if !slices.Equal(lockedPackages(before.p, true), lockedPackages(after.p, true)) ||
		!slices.Equal(reportedAdvisories(before.p, true), reportedAdvisories(after.p, true)) {
		return ReasonFirstStepScope
	}
	return ""
}

// clearedInSecond returns the clearing suffix of the second step's row for the same version,
// successor and advisory, or "" when that step did not clear it by version.
func (b *builder) clearedInSecond(g group, e *entry) string {
	if e == nil || e.before == nil {
		return ""
	}
	id := model.PrimaryAdvisoryID(e.before.IDs)
	for _, row := range b.second.Rows {
		m := b.second.meta[row]
		if row.Kind != KindAdvisory || row.Outcome != OutcomeCleared || m == nil || m.pp.Key != b.pp.Key ||
			m.entry == nil || m.entry.before == nil || model.PrimaryAdvisoryID(m.entry.before.IDs) != id ||
			len(m.before) != 1 || len(m.after) != 1 || m.before[0].key != g.before[0].key ||
			m.after[0].name != g.after[0].name || m.after[0].version != g.after[0].version {
			continue
		}
		for _, suffix := range []string{BasisSuffixFrozenSource, BasisSuffixCommonPredicate, BasisSuffixBeforePredicate} {
			if strings.HasSuffix(row.MatchBasis, suffix) {
				return suffix
			}
		}
	}
	return ""
}

// lockedPackages lists a project's locked packages with their versions, and with their scope
// and whether the runtime's markers exclude them when scoped.
func lockedPackages(p *Project, scoped bool) []string {
	var out []string
	for _, location := range slices.Sorted(maps.Keys(p.Graph.Nodes)) {
		n := p.Graph.Nodes[location]
		if n.Name == "" {
			continue
		}
		line := n.Name + "@" + n.Version
		if scoped {
			line += " " + n.Scope + " " + n.ExcludedBy
		}
		out = append(out, line)
	}
	slices.SortFunc(out, cmp.Compare[string])
	return out
}

// reportedAdvisories lists what the detector reported: each package version with the primary ID
// of each advisory, and with its scope when scoped.
func reportedAdvisories(p *Project, scoped bool) []string {
	var out []string
	for _, r := range p.Records {
		for _, a := range r.Advisories {
			line := r.Name + "@" + r.Version + " " + model.PrimaryAdvisoryID(a.IDs)
			if scoped {
				line += " " + r.Scope
			}
			out = append(out, line)
		}
	}
	return sortedUnique(out)
}
