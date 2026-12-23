package compare

import (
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
	if b.sameMarkerResult(g) {
		return b.decidePredicate(g, e, g.before[0].version, g.after[0].version, prec)
	}
	if b.first == nil {
		return g.inconclusive(ReasonEnvironmentChanged)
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

// sameMarkerResult reports whether only the measured Python changed: the audit tool ran on the same
// interpreter, and each state's markers for the package give the same result on both Pythons. Then the
// package's own version decides, as on one runtime. A state that pins one version per Python fails
// this: there the other Python alone picks the other version.
func (b *builder) sameMarkerResult(g group) bool {
	if b.pp.Ecosystem != "python" {
		return false
	}
	var before, after model.PythonMarkers
	if json.Unmarshal([]byte(b.pp.Before.p.Runtime), &before) != nil || json.Unmarshal([]byte(b.pp.After.p.Runtime), &after) != nil {
		return false
	}
	tool, same := before, after
	tool.Measured, same.Measured = "", ""
	return tool == same && model.IsPythonVersion(tool.Version) &&
		sameOnBoth(b.pp.Before.p, g.before[0], &before, &after) && sameOnBoth(b.pp.After.p, g.after[0], &before, &after)
}

// sameOnBoth reports whether the project pins the unit's release and every pin of the package
// has the same known marker result on both Pythons.
func sameOnBoth(p *Project, u *unit, before, after *model.PythonMarkers) bool {
	found := false
	for _, pin := range p.Pins {
		if pin.Name != u.name {
			continue
		}
		was, wasKnown := python.MarkerActive(pin.Marker, before)
		is, isKnown := python.MarkerActive(pin.Marker, after)
		if !wasKnown || !isKnown || was != is {
			return false
		}
		found = found || pin.Version == u.version
	}
	return found
}

// droppedByMarker reports whether a package without a unit in the changed state is still listed
// there with a marker that the runtime before could satisfy, so that only the other runtime left it
// out. For a release that only the audit tool installed before, that is the tool's own Python too.
func (b *builder) droppedByMarker(g group) bool {
	if b.pp.Ecosystem != "python" || len(g.before) == 0 || b.pp.Before.p.Runtime == b.pp.After.p.Runtime {
		return false
	}
	u := g.before[0]
	var before model.PythonMarkers
	readable := json.Unmarshal([]byte(b.pp.Before.p.Runtime), &before) == nil
	toolOnly := slices.Contains(toolOnlyVersions(b.pp.Before.p)[u.name], u.version)
	return slices.ContainsFunc(b.pp.After.p.Pins, func(pin python.FlatEntry) bool {
		if pin.Name != u.name {
			return false
		}
		active, known := python.MarkerActive(pin.Marker, &before)
		return !readable || !known || active || toolOnly && python.ToolCanInstall(pin.Marker, &before)
	})
}

// toolOnlyVersions lists, by package, the pins that the measured Python does not install and the
// audit tool's own Python does, or can. The tool audited them, so their records need them in the
// inventory.
func toolOnlyVersions(p *Project) map[string][]string {
	var measured model.PythonMarkers
	if p.Ecosystem != "python" || json.Unmarshal([]byte(p.Runtime), &measured) != nil || measured.Measured == "" {
		return nil
	}
	out := map[string][]string{}
	for _, pin := range p.Pins {
		active, known := python.MarkerActive(pin.Marker, &measured)
		if !active && known && pin.Version != "" && python.ToolCanInstall(pin.Marker, &measured) {
			out[pin.Name] = append(out[pin.Name], pin.Version)
		}
	}
	return out
}

// leftOut reports whether the side installs the unit's release, or in its place another one of the
// package, that its audit tool left out.
func (s *state) leftOut(u *unit) bool {
	return slices.ContainsFunc(s.p.Unaudited, func(release string) bool {
		return release == u.name+" "+u.version || strings.HasPrefix(release, u.name+" ") && !slices.Contains(s.versions[u.name], u.version)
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
