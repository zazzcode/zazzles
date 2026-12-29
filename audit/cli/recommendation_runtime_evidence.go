package cli

import (
	"cmp"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/lifecycle"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
)

// impactLine is a version impact is computed on and its line key. bound marks the current bound
// value, whose line can still admit a later patch; the move target stands above every release
// of its line.
type impactLine struct {
	version, line string
	bound         bool
}

func prospectiveImpactLine(line string) impactLine {
	return impactLine{version: lineCeiling(recommendedLine(line)), line: line}
}

// cachedLockImpact shares immutable rows for each evaluated release within one baseline.
func cachedLockImpact(requirements []facts.RuntimeImpact, rules rangeRules) func(impactLine) []facts.RuntimeImpact {
	byRelease := make(map[impactLine][]facts.RuntimeImpact)
	return func(at impactLine) []facts.RuntimeImpact {
		rows, ok := byRelease[at]
		if !ok {
			rows = impactOn(requirements, at, rules)
			byRelease[at] = rows
		}
		return rows
	}
}

// impactLines lists the target, each newer line it stepped over, and the current bound value.
// The bound value may admit different packages from the prospective release on its line.
func impactLines(base *facts.RuntimeBaseline, choice freshness.Choice, legacyTargets bool) []impactLine {
	var lines []impactLine
	current := ""
	if base.Current != "" {
		current = freshness.LineKey(base.Runtime, base.Current)
	}
	if target := freshness.LineKey(base.Runtime, base.Recommended); !legacyTargets && target != "" {
		lines = append(lines, prospectiveImpactLine(target))
	} else if move := runtimeMove(base); legacyTargets && move != "" {
		lines = append(lines, impactLine{version: move, line: freshness.LineKey(base.Runtime, base.Evaluated)})
	}
	for _, line := range choice.SteppedOver {
		lines = append(lines, prospectiveImpactLine(line))
	}
	if base.Current != "" {
		lines = append(lines, impactLine{version: base.Current, line: current, bound: true})
	}
	return lines
}

// lineAdmission is the target policy's admission of a line by the project's locked packages:
// a row on the line's newest release with excludes_line excludes it, one with requires_newer
// needs a newer line. The project's own range and platform pin (own) are what a move edits, so
// they never block a line. A lock that cannot be read admits every line; impact marks it.
func lineAdmission(impact func(impactLine) []facts.RuntimeImpact, own func(location string) bool) func(line string) freshness.Admission {
	return func(line string) freshness.Admission {
		var admission freshness.Admission
		for _, row := range impact(prospectiveImpactLine(line)) {
			if own(row.Location) {
				continue
			}
			switch row.Reason {
			case "excludes_line":
				admission.Excluded = true
			case "requires_newer":
				admission.NeedsNewer = true
			}
		}
		return admission
	}
}

const phpPlatformLocation = "composer.json config.platform"

// phpOwnLocation reports the project's own require.php and config.platform pin.
func phpOwnLocation(location string) bool {
	return location == "composer.json" || location == phpPlatformLocation
}

// applyLockImpact keeps target, current and step-down evidence in the baseline. Fallback
// evidence belongs to the fallback so it is never used for prerequisite links.
func applyLockImpact(base *facts.RuntimeBaseline, choice freshness.Choice, impact func(impactLine) []facts.RuntimeImpact,
	readable bool, own func(location string) bool, legacyTargets bool) {
	lines := impactLines(base, choice, legacyTargets)
	base.ImpactUnavailable = !readable && (len(lines) > 0 || base.Fallback != nil)
	for _, at := range lines {
		base.Impact = append(base.Impact, impact(at)...)
	}
	if base.Fallback != nil {
		base.Fallback.Impact = append(base.Fallback.Impact, impact(prospectiveImpactLine(choice.Fallback))...)
	}
	finishImpact(base, own, legacyTargets)
}

// rangeRules reads one runtime's ranges for impact reasons: the lowest release a range admits,
// whether it admits a release of a line above a version, and version order.
type rangeRules struct {
	runtime    string
	match      func(version, requires string) (bool, bool)
	minimum    func(requires string) string
	laterPatch func(requires, version, line string) bool
}

var (
	nodeRanges = rangeRules{runtime: "node", match: npm.MatchRange, minimum: npm.MinimumVersion, laterPatch: nodeLaterPatch}
	phpRanges  = rangeRules{runtime: "php", match: model.MatchComposerConstraint,
		minimum: func(s string) string { return model.MinimumComposerPHP(s, "") }, laterPatch: phpLaterPatch}
)

// impactOn filters saved requirements for the line they were evaluated on and why the range does not
// admit the evaluated version: requires_newer when the lowest release the range admits is above
// every release of the line; requires_newer_patch when the range admits a later patch of the
// bound value's line; excludes_line otherwise, when an upper bound or exclusion removes the line.
func impactOn(requirements []facts.RuntimeImpact, at impactLine, rules rangeRules) []facts.RuntimeImpact {
	var impact []facts.RuntimeImpact
	for _, row := range requirements {
		if match, known := rules.match(at.version, row.Requires); match || !known {
			continue
		}
		row.Line, row.Reason = at.line, "excludes_line"
		if at.bound && rules.laterPatch(row.Requires, at.version, at.line) {
			row.Reason = "requires_newer_patch"
		} else if lowest := freshness.LineKey(rules.runtime, rules.minimum(row.Requires)); lowest != "" &&
			freshness.CompareLineKeys(lowest, at.line) > 0 {
			row.Reason = "requires_newer"
		}
		row.Package, row.Version = model.CleanText(row.Package), model.CleanText(row.Version)
		row.Location, row.Requires = model.CleanText(row.Location), model.CleanText(row.Requires)
		impact = append(impact, row)
	}
	sortImpact(impact)
	return impact
}

// nodeLaterPatch reports whether a Node range admits a release of line above version. The lowest
// such release is the next patch of version, a version the range names, or the release right
// after one, so only those are tried.
func nodeLaterPatch(requires, version, line string) bool {
	major, err := strconv.Atoi(line)
	if err != nil {
		return false
	}
	next := strconv.Itoa(major+1) + ".0.0"
	var tried []string
	for _, token := range append(versionTokens.FindAllString(requires, -1), version) {
		parts := strings.Split(token, ".")
		for len(parts) < 3 {
			parts = append(parts, "0")
		}
		tried = append(tried, strings.Join(parts, "."))
		for i := range parts {
			n, err := strconv.Atoi(parts[i])
			if err != nil {
				break
			}
			after := append(append([]string{}, parts[:i]...), strconv.Itoa(n+1))
			for len(after) < 3 {
				after = append(after, "0")
			}
			tried = append(tried, strings.Join(after, "."))
		}
	}
	return slices.ContainsFunc(tried, func(candidate string) bool {
		if model.CompareVersions(candidate, version) <= 0 || model.CompareVersions(candidate, next) >= 0 {
			return false
		}
		match, known := npm.MatchRange(candidate, requires)
		return known && match
	})
}

// versionTokens finds the numeric versions a range names.
var versionTokens = regexp.MustCompile(`\d+(?:\.\d+){0,2}`)

// phpLaterPatch reports whether the constraint admits a later release on the same PHP line.
func phpLaterPatch(requires, version, line string) bool {
	later := model.MinimumComposerPHP(requires, version)
	return later != "" && freshness.LineKey("php", later) == line
}

// finishImpact orders impact by line, then by location and version, and adds the limit
// recommended_below_locked_minimum when a row on the recommended line needs a newer line.
func finishImpact(base *facts.RuntimeBaseline, own func(location string) bool, legacyTargets bool) {
	slices.SortStableFunc(base.Impact, func(a, b facts.RuntimeImpact) int {
		return freshness.CompareLineKeys(a.Line, b.Line)
	})
	if !legacyTargets {
		sortImpact(base.Impact)
		base.Impact = slices.Compact(base.Impact)
	}
	recommended := freshness.LineKey(base.Runtime, base.Recommended)
	if recommended != "" && slices.ContainsFunc(base.Impact, func(row facts.RuntimeImpact) bool {
		return row.Line == recommended && row.Reason == "requires_newer" && (legacyTargets || !own(row.Location))
	}) {
		base.Limits = append(base.Limits, "recommended_below_locked_minimum")
	}
}

// evaluatedImpact shows what blocks the actual evaluation. When it kept the bound release,
// a prospective requirement on that same line can have a different outcome.
func evaluatedImpact(base *facts.RuntimeBaseline) []facts.RuntimeImpact {
	line := freshness.LineKey(base.Runtime, base.Evaluated)
	var rows []facts.RuntimeImpact
	for _, row := range base.Impact {
		if row.Line == "" || row.Line == line {
			rows = append(rows, row)
		}
	}
	if len(rows) == 0 || line == "" || base.Evaluated != base.Current ||
		freshness.LineKey(base.Runtime, base.Recommended) != line {
		return rows
	}
	var rules rangeRules
	switch base.Runtime {
	case "node":
		rules = nodeRanges
	case "php":
		rules = phpRanges
	default:
		return rows
	}
	return slices.Compact(impactOn(rows, impactLine{version: base.Current, line: line, bound: true}, rules))
}

// attachLifecycle records the project's lifecycle conflicts and measured releases on its
// baseline. A lifecycle object that cannot be derived on the bundle's schedule leaves both empty
// and adds the limit runtime_lifecycle_unavailable, so it never reads as "no conflicts".
func (b bundle) attachLifecycle(base *facts.RuntimeBaseline, project string) {
	derived, ok := b.derivedLifecycle()
	if !ok {
		base.Conflicts, base.Observed = []facts.RuntimeConflict{}, []facts.RuntimeObserved{}
		if !slices.Contains(base.Limits, "runtime_lifecycle_unavailable") {
			base.Limits = append(base.Limits, "runtime_lifecycle_unavailable")
		}
		return
	}
	base.Conflicts, base.Observed = lifecycleEvidence(derived, project, base.Runtime)
}

// derivedLifecycle derives the bundle's runtime lifecycle object once per assessment, on the
// schedule it is read against. It reports nil and true for a bundle without the object, and
// false when the object cannot be derived.
func (b bundle) derivedLifecycle() (*model.Runtimes, bool) {
	if b.candidates != nil && b.candidates.lifecycle != nil {
		return b.candidates.lifecycle.runtimes, b.candidates.lifecycle.ok
	}
	view := &derivedLifecycle{ok: true}
	if raw := b.Manifest.RuntimeLifecycle; raw != nil {
		schedule := b.lifecycleSchedule
		if schedule == nil {
			schedule = b.runtimeSnapshot()
		}
		derived, err := lifecycle.Derive(*raw, schedule)
		view.runtimes, view.ok = &derived, err == nil
	}
	if b.candidates != nil {
		b.candidates.lifecycle = view
	}
	return view.runtimes, view.ok
}

// derivedLifecycle is the bundle's derived runtime lifecycle object and whether it derived.
type derivedLifecycle struct {
	runtimes *model.Runtimes
	ok       bool
}

// lifecycleEvidence reads one project's runtime from the derived lifecycle object: the summary
// rows whose single-valued declarations conflict, and each measured release with its line's
// status from the measured row. Neither binds the runtime.
func lifecycleEvidence(derived *model.Runtimes, project, runtime string) ([]facts.RuntimeConflict, []facts.RuntimeObserved) {
	conflicts, observed := []facts.RuntimeConflict{}, []facts.RuntimeObserved{}
	if derived == nil {
		return conflicts, observed
	}
	byID := map[string]model.RuntimeDeclaration{}
	for _, d := range derived.Declarations {
		byID[d.ID] = d
	}
	for _, row := range derived.Summary {
		if row.Project != project || row.Runtime != runtime {
			continue
		}
		if environment, measured := strings.CutPrefix(row.Environment, "observed:"); measured {
			for _, id := range row.Declarations {
				d := byID[id]
				if d.Source != "runtime_evidence" || len(d.Normalized) != 1 {
					continue
				}
				entry := facts.RuntimeObserved{Environment: environment, Version: d.Declaration, Line: d.Normalized[0], Status: "unknown"}
				if at := slices.IndexFunc(row.Lines, func(l model.RuntimeLine) bool { return l.Line == entry.Line }); at >= 0 {
					line := row.Lines[at]
					entry.Status = line.Status
					if line.Status != "unknown" && line.End != "" {
						entry.End, entry.EndPrecision = line.End, line.Precision
					}
				}
				observed = append(observed, entry)
			}
		}
		if !row.Conflict {
			continue
		}
		conflict := facts.RuntimeConflict{Environment: row.Environment, Declarations: slices.Clone(row.Declarations), Lines: []string{}}
		for _, id := range row.Declarations {
			conflict.Lines = append(conflict.Lines, byID[id].Normalized...)
		}
		slices.SortFunc(conflict.Lines, freshness.CompareLineKeys)
		conflict.Lines = slices.Compact(conflict.Lines)
		conflicts = append(conflicts, conflict)
	}
	slices.SortFunc(observed, func(a, c facts.RuntimeObserved) int {
		return cmp.Or(strings.Compare(a.Environment, c.Environment), strings.Compare(a.Version, c.Version))
	})
	return conflicts, observed
}

// prerequisiteMatch compares a release's need with a runtime whose move links the actions of a plan.
// Python has no entry: its current actions were judged on the current environment.
var prerequisiteMatch = map[string]func(version, requirement string) (bool, bool){
	"node": npm.MatchRange,
	"php":  model.MatchComposerConstraint,
}

type packageRelease struct{ name, version string }

// evidenceNeeds gives what each release needs of the runtime by the evidence of the recommendations.
func evidenceNeeds(candidates *facts.ProjectCandidates) map[packageRelease]map[string]string {
	needs := map[packageRelease]map[string]string{}
	record := func(evidence []facts.RecommendationRelease) {
		for _, e := range evidence {
			needs[packageRelease{e.Package, e.Version}] = e.Engines
		}
	}
	if candidates.Recommendations != nil {
		for _, r := range *candidates.Recommendations {
			record(r.ReleaseEvidence)
		}
	}
	for _, j := range candidates.Joint {
		record(j.ReleaseEvidence)
	}
	return needs
}

// needsFromSavedInputs is the one value of a project's release_requirements in raw/run.json.
const needsFromSavedInputs = "saved_inputs"

// releaseNeed is what the saved candidate inputs say that a release needs of the runtime: empty when it
// asks for nothing, nil when its need was not read.
type releaseNeed struct {
	release packageRelease
	engines map[string]string
}

// savedNeeds asks the saved candidate inputs about each release of the plan whose evidence states no
// need, and gives the answers that differ from the evidence. The project records that there is one. A
// replay asks only when the run recorded that, so the plan of an older run stays as it was.
func (b bundle) savedNeeds(index int, ecosystem string, candidates *facts.ProjectCandidates) []releaseNeed {
	project := &b.Manifest.Projects[index]
	if s := b.candidates; s == nil || s.live == nil && !s.reevaluate && project.ReleaseRequirements == "" {
		return nil
	}
	project.ReleaseRequirements = ""
	if runtimeMove(candidates.Runtime) == "" || candidates.Plan == nil || prerequisiteMatch[candidates.Runtime.Runtime] == nil {
		return nil
	}
	evidence := evidenceNeeds(candidates)
	var out []releaseNeed
	for _, action := range candidates.Plan.Actions {
		release := packageRelease{action.Package, action.Target}
		stated, found := evidence[release]
		if action.Target == "" || len(stated) > 0 {
			continue
		}
		node := facts.Node{Ecosystem: cmp.Or(model.EcosystemOf(ecosystem).GraphName, ecosystem), Name: release.name, Public: true}
		engines, held := b.candidates.savedNeed(node, release.version)
		if held && (len(engines) > 0 || found != (engines != nil)) {
			out = append(out, releaseNeed{release, engines})
			project.ReleaseRequirements = needsFromSavedInputs
		}
	}
	return out
}

// linkPrerequisites checks each package action of a plan that moves Node.js or PHP against the
// current runtime with the same range matching as eligibility: an action whose target release
// declares no runtime requirement, or admits the current bound value, stays independent; one
// admitted only on the evaluated runtime names the runtime-upgrade action, with the reason
// release_requirement_unknown when the release has no evidence or its requirement cannot be
// matched. An unset or unbound current runtime links every other package action with the
// reason current_runtime_unknown. Actions and their order are unchanged. An entry of saved replaces
// the evidence of its release.
func linkPrerequisites(base *facts.RuntimeBaseline, platform map[string]string, candidates *facts.ProjectCandidates, saved ...releaseNeed) {
	match := prerequisiteMatch[base.Runtime]
	if match == nil {
		return
	}
	if platform == nil {
		platform = map[string]string{base.Runtime: base.Current}
	}
	requires := evidenceNeeds(candidates)
	for _, s := range saved {
		if s.engines == nil {
			delete(requires, s.release)
		} else {
			requires[s.release] = s.engines
		}
	}
	unknown := base.Current == "" || base.CurrentBasis == "unbound"
	for i := range candidates.Plan.Actions {
		action := &candidates.Plan.Actions[i]
		engines, found := requires[packageRelease{action.Package, action.Target}]
		if base.Runtime == "node" {
			// Audit's Node graph binds the Node selector.
			if node := strings.TrimSpace(engines["node"]); node != "" {
				engines = map[string]string{"node": node}
			} else {
				engines = nil
			}
		}
		if action.Target != "" && found && len(engines) == 0 {
			// A release that declares no runtime requirement works on any runtime.
			continue
		}
		if unknown {
			action.Basis, action.Prerequisite, action.PrerequisiteReason = "runtime", "runtime-upgrade", "current_runtime_unknown"
			continue
		}
		if action.Target == "" {
			continue
		}
		eligibility, _ := facts.RuntimeEligibility(platform, engines, match)
		if found && eligibility == "eligible" {
			continue
		}
		action.Basis, action.Prerequisite = "runtime", "runtime-upgrade"
		if !found || eligibility == "unknown" {
			action.PrerequisiteReason = "release_requirement_unknown"
		}
	}
}
