package compare

import (
	"cmp"
	"encoding/json"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/python"
)

// CompareChain computes the whole stack of a chain. first is the computed comparison from the
// baseline to the intermediate state and second the one from there to the changed state. They
// decide only advisory rows that a changed runtime alone would leave undecided.
func CompareChain(pair *Pair, first, second *Delta) (*Delta, error) {
	return compareWith(pair, first, second)
}

// clearSuffixes are the bases of a clear by version, strongest first.
var clearSuffixes = []string{BasisSuffixFrozenSource, BasisSuffixCommonPredicate, BasisSuffixBeforePredicate}

// decideRuntimeChanged decides a record whose version and runtime both changed. One comparison
// cannot tell which of the two stopped the report. In a chain the steps can: the first changed
// only the runtime and kept the advisory on the same version, and the second cleared it by version on one
// runtime. The baseline's own range must clear the successor too.
func (b *builder) decideRuntimeChanged(g group, e *entry, prec string) outcome {
	if b.onlyMeasuredChanged(g) {
		return b.decidePredicate(g, e, g.before[0].version, g.after[0].version, prec)
	}
	if b.first == nil {
		reasons := []string{ReasonEnvironmentChanged}
		if !auditedAsInstalled(b.pp.Before.p, g.subject()) || !auditedAsInstalled(b.pp.After.p, g.subject()) {
			reasons = append(reasons, ReasonAuditPythonDiffers)
		}
		return g.inconclusive(reasons...)
	}
	for _, s := range []*Side{b.first.Pair.Before, b.first.Pair.After, b.second.Pair.After} {
		if s.DiscoveryUnlocated {
			return g.inconclusive(ReasonEnvironmentChanged, ReasonDiscoveryIncomplete)
		}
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
	if slices.Index(clearSuffixes, step) > slices.Index(clearSuffixes, suffix) {
		suffix = step
	}
	if suffix == BasisSuffixBeforePredicate {
		o.reasons = []string{ReasonSuccessorOutsideBeforePredicate}
	}
	o.basis = g.basis + BasisPartRuntimeSteps + suffix
	// The clear counts, but the comparison is not complete: its status names the limit of the
	// intermediate state as it does for the two others.
	if b.first.Pair.After.DiscoveryIncomplete && !slices.Contains(b.d.reasons, ReasonDiscoveryIncomplete) {
		b.d.reasons = append(b.d.reasons, ReasonDiscoveryIncomplete)
	}
	return o
}

// provenOnPython keeps a cleared or new advisory of a Python project only when the saved pins prove
// it for the audit tool's Python and for the measured one. One rule holds for every way to write a
// pin: Audit can place each pin of the package, and its marker gives the same result on every
// Python involved.
func (b *builder) provenOnPython(g group, o outcome) outcome {
	if b.pp.Ecosystem != "python" || strings.Contains(o.basis, BasisPartRuntimeSteps) {
		// The steps of a chain were each decided by this rule.
		return o
	}
	before, after, name := b.pp.Before.p, b.pp.After.p, g.subject()
	proven := true
	switch {
	case o.result == OutcomeNew:
		// The baseline must have audited what it installed, or the advisory can be older.
		proven = auditedAsInstalled(before, name)
	case o.result == OutcomeCleared && len(g.after) == 0:
		// The removed pin needs no marker result. What the changed state still lists does.
		if droppedByMarker(before, after, name) {
			return g.inconclusive(ReasonPinDroppedByMarker)
		}
		proven = auditedAsInstalled(after, name)
	case o.result == OutcomeCleared:
		if slices.ContainsFunc(after.Pins, func(pin python.FlatEntry) bool {
			active, known := python.MarkerActive(pin.Marker, &interpreters(after)[0])
			return pin.Name == name && (!known || active && pin.Location == "")
		}) {
			// Audit cannot place this pin, so the compared version may not be the only one installed.
			return g.inconclusive(ReasonAfterGraphIncomplete)
		}
		all := append(interpreters(before), interpreters(after)...)
		proven = sameEverywhere(before, name, all) && sameEverywhere(after, name, all)
	}
	if !proven {
		return g.inconclusive(ReasonAuditPythonDiffers)
	}
	return o
}

// onlyMeasuredChanged reports whether the audit tool ran on the same interpreter in both states and
// every pin of the package holds alike on all Pythons. Then its own version decides, as on one runtime.
func (b *builder) onlyMeasuredChanged(g group) bool {
	if b.pp.Ecosystem != "python" {
		return false
	}
	before, after := interpreters(b.pp.Before.p), interpreters(b.pp.After.p)
	all := append(before, after...)
	return before[0] == after[0] && model.IsPythonVersion(before[0].Version) &&
		sameEverywhere(b.pp.Before.p, g.subject(), all) && sameEverywhere(b.pp.After.p, g.subject(), all)
}

// pythonOf reads the project's saved Python markers. Markers that cannot be read name no Python.
func pythonOf(p *Project) model.PythonMarkers {
	var markers model.PythonMarkers
	if json.Unmarshal([]byte(p.Runtime), &markers) != nil {
		return model.PythonMarkers{}
	}
	return markers
}

// interpreters are the Python that the audit tool ran on and the one that the application runs on.
// They are the same without a measured Python.
func interpreters(p *Project) []model.PythonMarkers {
	tool := pythonOf(p)
	application := tool
	application.Version = cmp.Or(tool.Measured, tool.Version)
	tool.Measured, application.Measured = "", ""
	return []model.PythonMarkers{tool, application}
}

// auditedAsInstalled reports whether the audit tool saw the package as the application installs it.
func auditedAsInstalled(p *Project, name string) bool {
	return sameEverywhere(p, name, interpreters(p))
}

// sameEverywhere reports whether every pin of the package can be placed and has the same known
// marker result on all the Pythons. A pin that none of them installs needs no place. When all are
// the same Python, there is nothing to prove.
func sameEverywhere(p *Project, name string, pythons []model.PythonMarkers) bool {
	if !slices.ContainsFunc(pythons, func(m model.PythonMarkers) bool { return m != pythons[0] }) {
		return true
	}
	return !slices.ContainsFunc(p.Pins, func(pin python.FlatEntry) bool {
		if pin.Name != name {
			return false
		}
		first, known := python.MarkerActive(pin.Marker, &pythons[0])
		return !known || first && pin.Location == "" || slices.ContainsFunc(pythons[1:], func(m model.PythonMarkers) bool {
			active, known := python.MarkerActive(pin.Marker, &m)
			return !known || active != first
		})
	})
}

// droppedByMarker reports whether the changed state still lists the package with a marker that no
// Python there satisfies and that one of the Pythons before did, or could.
func droppedByMarker(before, after *Project, name string) bool {
	return slices.ContainsFunc(after.Pins, func(pin python.FlatEntry) bool {
		off := func(m model.PythonMarkers) bool {
			active, known := python.MarkerActive(pin.Marker, &m)
			return known && !active
		}
		was, is := interpreters(before), interpreters(after)
		return pin.Name == name && off(is[0]) && off(is[1]) && !(off(was[0]) && off(was[1]))
	})
}

// runtimeOnlyStep returns "" when the first step changed the project's runtime and nothing else
// that a clear rests on, and otherwise the reason.
func (b *builder) runtimeOnlyStep() string {
	first := b.first.Pair
	i := slices.IndexFunc(first.Projects, func(pp *ProjectPair) bool { return pp.Key == b.pp.Key && pp.Before != nil && pp.After != nil })
	if i < 0 || first.Binding.Status != BindingBound {
		return ReasonFirstStepIncomplete
	}
	before, after := first.Projects[i].Before, first.Projects[i].After
	// The whole pair already needs a complete baseline detection to reach this decision.
	detected, _ := detectionComplete(after.p)
	switch {
	case !detected || !packagesKnown(before) || !packagesKnown(after) || !runtimeKnown(before.p) || !runtimeKnown(after.p):
		return ReasonFirstStepIncomplete
	case before.p.Tool != after.p.Tool || before.p.ToolVersion != after.p.ToolVersion:
		return ReasonFirstStepDetector
	case first.Before.Scope != first.After.Scope || len(missingScopePasses(before.p, after.p)) != 0:
		return ReasonFirstStepScope
	}
	if !slices.Equal(lockedPackages(before.p, false), lockedPackages(after.p, false)) ||
		!slices.Equal(before.p.BranchCommits, after.p.BranchCommits) {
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
// successor and advisory, or "" when that step is not bound or did not clear it by version.
func (b *builder) clearedInSecond(g group, e *entry) string {
	if e == nil || e.before == nil || b.second.Pair.Binding.Status != BindingBound {
		return ""
	}
	id := model.PrimaryAdvisoryID(e.before.IDs)
	for _, row := range b.second.Rows {
		// Only a cleared advisory row with one unit on each side has one of these suffixes.
		i := slices.IndexFunc(clearSuffixes, func(suffix string) bool { return strings.HasSuffix(row.MatchBasis, suffix) })
		if i < 0 {
			continue
		}
		m := b.second.meta[row]
		if m.pp.Key == b.pp.Key && m.before[0].key == g.before[0].key && m.after[0].key == g.after[0].key &&
			model.PrimaryAdvisoryID(m.entry.before.IDs) == id {
			return clearSuffixes[i]
		}
	}
	return ""
}

// runtimeKnown reports whether the project's saved runtime names a version. Audit saves Python
// markers also when it cannot read the interpreter's version, and Composer can disable PHP.
func runtimeKnown(p *Project) bool {
	if p.Ecosystem == "python" {
		var markers model.PythonMarkers
		return json.Unmarshal([]byte(p.Runtime), &markers) == nil && model.IsPythonVersion(markers.Version)
	}
	return p.Runtime != "" && p.Runtime != "php disabled"
}

// packagesKnown reports whether the saved lock names every locked package. composer.lock always
// does: the gaps of its graph are platform and virtual requirements, which most real projects
// have. A gap of a Python graph can hide a package.
func packagesKnown(s *state) bool {
	return s.complete || s.p.Ecosystem == "php" && s.p.Graph != nil
}

// lockedPackages lists a project's locked packages with their versions, and with their scope
// and whether the runtime's markers exclude them when scoped.
func lockedPackages(p *Project, scoped bool) []string {
	var out []string
	for _, n := range p.Graph.Nodes {
		line := n.Name + "@" + n.Version
		if scoped {
			line += " " + n.Scope + " " + n.ExcludedBy
		}
		out = append(out, line)
	}
	slices.Sort(out)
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
