package cli

import (
	"cmp"
	"encoding/json"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/pelletier/go-toml/v2"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/lifecycle"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/composer"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
	"github.com/zazzcode/zazzles/audit/internal/parse/pnpm"
)

// runtimeMove returns the runtime version the recommendations are evaluated on when it differs
// from the declared binding, or "" when the declared binding stays. A recommended line such as
// "24.x" stands for its newest release: an upgrade installs the current patch, and packages
// commonly require a minimum patch within a line (Angular declares ^24.15.0).
func runtimeMove(base *facts.RuntimeBaseline) string {
	if base == nil || base.Evaluated == base.Current {
		return ""
	}
	return lineCeiling(base.Evaluated)
}

// recommendedLine writes a schedule line ("24", "8.3") as the line ("24.x", "8.3.x").
func recommendedLine(line string) string {
	if line == "" {
		return ""
	}
	return line + ".x"
}

// firstRelease is a line's first release ("24.0.0", "8.3.0"), which a move compares with the
// bound version.
func firstRelease(runtime, line string) string {
	if runtime == "node" && !strings.Contains(line, ".") {
		return line + ".0.0"
	}
	return line + ".0"
}

// lineCeiling turns a line ("24.x", "8.3.x") into a version above every release of that line,
// used only to match runtime selectors; a bound version is returned unchanged.
func lineCeiling(version string) string {
	line, ok := strings.CutSuffix(version, ".x")
	if !ok {
		return version
	}
	if strings.Contains(line, ".") {
		return line + ".99999"
	}
	return line + ".99999.0"
}

// assessedTime is the candidate assessment time, never the wall clock, so replay is identical.
func (b bundle) assessedTime() time.Time {
	if b.candidates == nil {
		return time.Time{}
	}
	return b.candidates.assessedAt.UTC()
}

// buildBaseline applies the move policy: a bound runtime that is end-of-life, ending within a
// year, or unbound is evaluated on the recommended line when that line is newer. A bound runtime
// that is itself past or near its end of support is moved to the oldest qualifying line at or
// above its own, so a newer end-of-life runtime still moves and nothing is ever downgraded.
// Status and the recommendation follow the snapshot's one boundary rule at the instant.
func buildBaseline(schedule *freshness.Snapshot, runtime, current, source string, at time.Time, compare func(a, b string) int, rebind bool) *facts.RuntimeBaseline {
	if current == "" {
		source = "unbound"
	}
	base := &facts.RuntimeBaseline{Runtime: runtime, Current: current, CurrentSource: source,
		Schedule: schedule.SourceURL(runtime), CurrentStatus: "unknown",
		ScheduleID: schedule.ID, ScheduleSHA256: schedule.SHA256(), Limits: schedule.RuntimeLimits(runtime, at),
		Conflicts: []facts.RuntimeConflict{}, Observed: []facts.RuntimeObserved{}}
	if schedule.Retrieved != nil {
		base.ScheduleRetrieved = *schedule.Retrieved
	}
	if current != "" {
		status := schedule.Status(runtime, current, at)
		base.CurrentStatus = status.Status
		if status.Status != "unknown" && status.End != "" {
			base.CurrentEOL, base.CurrentEndPrecision = status.End, status.Precision
		}
	}
	line, end, _ := schedule.Recommend(runtime, "", at)
	ending := base.CurrentStatus == "eol" || base.CurrentStatus == "ending"
	if rebind && ending {
		if from, fromEnd, _ := schedule.Recommend(runtime, current, at); from != "" {
			line, end = from, fromEnd
		}
	}
	base.Recommended, base.RecommendedEOL, base.RecommendedEndPrecision = recommendedLine(line), end, freshness.Precision(end)
	base.Evaluated = current
	if rebind && line != "" && (current == "" || ending && compare(firstRelease(runtime, line), current) > 0) {
		base.Evaluated = base.Recommended
	}
	return base
}

// runtimeBaseline builds the project's baseline once and reuses it for graph construction and
// for attachRuntime, so lockfiles are parsed once per project. Replay is unaffected: the cache
// lives only for one assessment, whose time source is the candidate assessment time.
func (b bundle) runtimeBaseline(index int, ecosystem string) *facts.RuntimeBaseline {
	if b.candidates != nil {
		if base, ok := b.candidates.runtimes[index]; ok {
			return base
		}
	}
	var base *facts.RuntimeBaseline
	switch ecosystem {
	case "npm", "pnpm":
		base = b.nodeBaseline(index)
	case "php":
		base = b.phpBaseline(index)
	case "python":
		base = b.pythonBaseline(index)
	}
	if b.candidates != nil {
		if b.candidates.runtimes == nil {
			b.candidates.runtimes = map[int]*facts.RuntimeBaseline{}
		}
		b.candidates.runtimes[index] = base
	}
	return base
}

// nodeBaseline reads the Node binding recorded in the project's saved declarations.
func (b bundle) nodeBaseline(index int) *facts.RuntimeBaseline {
	var declarations copyDeclarations
	if ref := b.Manifest.Projects[index].CopyDeclarations; ref != nil {
		declarations, _ = loadCopyDeclarations(b.Raw[ref.Path])
	}
	current := declarations.Environment["node"]
	source := declarations.EnvironmentSources["node"]
	if current != "" && source == "" {
		source = "declared"
	}
	base := buildBaseline(b.runtimeSnapshot(), "node", current, source, b.assessedTime(), model.CompareVersions, true)
	base.CurrentBasis = nodeCurrentBasis(current, source)
	if lock := b.Manifest.Projects[index].Lock; lock != nil {
		for _, at := range impactLines(base) {
			rows, ok := nodeLockImpact(b.Raw[lock.Path], b.Manifest.Projects[index].Project.Ecosystem, at.version)
			base.ImpactUnavailable = base.ImpactUnavailable || !ok
			base.Impact = append(base.Impact, lineImpact(rows, at, nodeRanges)...)
		}
	}
	finishImpact(base)
	return base
}

func (b bundle) phpBaseline(index int) *facts.RuntimeBaseline {
	pr := b.Manifest.Projects[index]
	if pr.Composer == nil || pr.Lock == nil {
		return nil
	}
	current, source := composer.DeclaredPHP(b.Raw[pr.Composer.Path], b.Raw[pr.Lock.Path])
	if current == "disabled" {
		// config.platform.php false: the baseline stays visible, unbound and never moved, and
		// Composer eligibility keeps runtime_incompatible.
		base := buildBaseline(b.runtimeSnapshot(), "php", "", "", b.assessedTime(), model.CompareComposerVersions, false)
		base.CurrentSource, base.CurrentBasis = "platform-disabled", "unbound"
		return base
	}
	base := buildBaseline(b.runtimeSnapshot(), "php", current, source, b.assessedTime(), model.CompareComposerVersions, true)
	base.CurrentBasis = phpCurrentBasis(current, source)
	move := runtimeMove(base)
	for _, at := range impactLines(base) {
		rows, ok := composerLockImpact(b.Raw[pr.Composer.Path], b.Raw[pr.Lock.Path], at.version)
		base.ImpactUnavailable = base.ImpactUnavailable || !ok
		if at.version == move && source == "platform" {
			// The move edits the project's own PHP platform pin, so the planner sees it as impact.
			rows = append(rows, facts.RuntimeImpact{Package: "php", Version: model.CleanText(current),
				Location: "composer.json config.platform", Requires: model.CleanText(current)})
			sortImpact(rows)
		}
		base.Impact = append(base.Impact, lineImpact(rows, at, phpRanges)...)
	}
	finishImpact(base)
	return base
}

// phpCurrentBasis names the kind of the bound PHP value: a platform pin or lock override is
// exact, a require.php lower bound is a floor.
func phpCurrentBasis(current, source string) string {
	switch {
	case current == "":
		return "unbound"
	case source == "platform":
		return "exact"
	case source == "require":
		return "floor"
	}
	return ""
}

// impactLine is a version impact is computed on and its line key. bound marks the current bound
// value, whose line can still admit a later patch; the move target stands above every release
// of its line.
type impactLine struct {
	version, line string
	bound         bool
}

// impactLines lists the versions impact is computed on: the move target, as a version above
// every release of its line, and the current bound value whenever it is set.
func impactLines(base *facts.RuntimeBaseline) []impactLine {
	var lines []impactLine
	if move := runtimeMove(base); move != "" {
		lines = append(lines, impactLine{version: move, line: freshness.LineKey(base.Runtime, base.Evaluated)})
	}
	if base.Current != "" {
		lines = append(lines, impactLine{version: base.Current, line: freshness.LineKey(base.Runtime, base.Current), bound: true})
	}
	return lines
}

// rangeRules reads one runtime's ranges for impact reasons: the lowest release a range admits,
// whether it admits a release of a line above a version, and version order.
type rangeRules struct {
	minimum    func(requires string) string
	laterPatch func(requires, version, line string) bool
	compare    func(a, b string) int
}

var (
	nodeRanges = rangeRules{minimum: npm.MinimumVersion, laterPatch: nodeLaterPatch, compare: model.CompareVersions}
	phpRanges  = rangeRules{minimum: composer.MinimumPHP, laterPatch: phpLaterPatch, compare: model.CompareComposerVersions}
)

// lineImpact marks impact rows with the line they were evaluated on and why the range does not
// admit the evaluated version: requires_newer when the lowest release the range admits is above
// every release of the line; requires_newer_patch when the range admits a later patch of the
// bound value's line; excludes_line otherwise, when an upper bound or exclusion removes the line.
func lineImpact(rows []facts.RuntimeImpact, at impactLine, rules rangeRules) []facts.RuntimeImpact {
	ceiling := lineCeiling(at.line + ".x")
	for i := range rows {
		rows[i].Line, rows[i].Reason = at.line, "excludes_line"
		switch lowest := rules.minimum(rows[i].Requires); {
		case lowest != "" && rules.compare(lowest, ceiling) > 0:
			rows[i].Reason = "requires_newer"
		case at.bound && rules.laterPatch(rows[i].Requires, at.version, at.line):
			rows[i].Reason = "requires_newer_patch"
		}
	}
	return rows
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

// phpLaterPatch reports whether a Composer constraint admits a patch of line above version,
// trying patches 0 to 99.
func phpLaterPatch(requires, version, line string) bool {
	for patch := 0; patch <= 99; patch++ {
		candidate := line + "." + strconv.Itoa(patch)
		if model.CompareComposerVersions(candidate, version) <= 0 {
			continue
		}
		if match, known := model.MatchComposerConstraint(candidate, requires); known && match {
			return true
		}
	}
	return false
}

// finishImpact orders impact by line, then by location and version, and adds the limit
// recommended_below_locked_minimum when a row on the recommended line needs a newer line.
func finishImpact(base *facts.RuntimeBaseline) {
	slices.SortStableFunc(base.Impact, func(a, b facts.RuntimeImpact) int { return freshness.CompareLineKeys(a.Line, b.Line) })
	recommended := freshness.LineKey(base.Runtime, base.Recommended)
	if recommended != "" && slices.ContainsFunc(base.Impact, func(row facts.RuntimeImpact) bool {
		return row.Line == recommended && row.Reason == "requires_newer"
	}) {
		base.Limits = append(base.Limits, "recommended_below_locked_minimum")
	}
}

// newestPythonMinor is the highest 3.x minor in the bundle's Python schedule, which bounds the
// search for the lowest release a requires-python specifier admits.
func (b bundle) newestPythonMinor() int {
	newest := 0
	rt := b.runtimeSnapshot().Runtime("python")
	if rt == nil {
		return newest
	}
	for _, entry := range rt.Lines {
		line := entry.Line
		if minor, ok := strings.CutPrefix(line, "3."); ok {
			if n, err := strconv.Atoi(minor); err == nil {
				newest = max(newest, n)
			}
		}
	}
	return newest
}

// pythonBaseline reports status and the recommended line only; Python is never rebound.
func (b bundle) pythonBaseline(index int) *facts.RuntimeBaseline {
	current, source := "", ""
	if ref := b.Manifest.Projects[index].PythonDeclarations; ref != nil {
		declarations, _ := loadPythonDeclarations(b.Raw[ref.Path])
		var manifest struct {
			Project struct {
				RequiresPython string `toml:"requires-python"`
			}
		}
		if toml.Unmarshal(declarations.Manifest, &manifest) == nil && manifest.Project.RequiresPython != "" {
			for minor := 0; minor <= b.newestPythonMinor() && current == ""; minor++ {
				version := "3." + strconv.Itoa(minor) + ".0"
				if match, known := model.MatchPythonSpecifier(version, manifest.Project.RequiresPython); !known {
					break
				} else if match {
					current, source = version, "requires-python"
				}
			}
		}
	}
	return buildBaseline(b.runtimeSnapshot(), "python", current, source, b.assessedTime(), nil, false)
}

// attachRuntime records the project's runtime baseline with its lifecycle conflicts and measured
// releases and, when the evaluation moved to a supported runtime, makes that move the first
// action of the consolidated plan and links the package actions that need it.
func (b bundle) attachRuntime(index int, p model.Project, candidates *facts.ProjectCandidates) {
	base := b.runtimeBaseline(index, p.Ecosystem)
	candidates.Runtime = base
	if base != nil {
		b.attachLifecycle(base, p.Dir)
	}
	if runtimeMove(base) == "" || candidates.Plan == nil {
		return
	}
	linkPrerequisites(base, candidates)
	action := facts.PlanAction{RecommendationAction: facts.RecommendationAction{Action: "runtime-upgrade",
		Package: base.Runtime, Current: base.Current, Target: base.Recommended}, Recommendations: []string{}}
	candidates.Plan.Actions = slices.Insert(candidates.Plan.Actions, 0, action)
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

// linkPrerequisites checks each package action of a plan that moves Node.js or PHP against the
// current runtime with the same range matching as eligibility: an action whose target release
// declares no runtime requirement, or admits the current bound value, stays independent; one
// admitted only on the evaluated runtime names the runtime-upgrade action, with the reason
// release_requirement_unknown when the release has no evidence or its requirement cannot be
// matched. An unset or unbound current runtime links every other package action with the
// reason current_runtime_unknown. Actions and their order are unchanged.
func linkPrerequisites(base *facts.RuntimeBaseline, candidates *facts.ProjectCandidates) {
	var match func(version, requirement string) (bool, bool)
	switch base.Runtime {
	case "node":
		match = npm.MatchRange
	case "php":
		match = model.MatchComposerConstraint
	default:
		// Python's current actions were judged on the current environment.
		return
	}
	type release struct{ name, version string }
	requires := map[release]map[string]string{}
	record := func(evidence []facts.RecommendationRelease) {
		for _, e := range evidence {
			requires[release{e.Package, e.Version}] = e.Engines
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
	unknown := base.Current == "" || base.CurrentBasis == "unbound"
	for i := range candidates.Plan.Actions {
		action := &candidates.Plan.Actions[i]
		engines, found := requires[release{action.Package, action.Target}]
		requirement := strings.TrimSpace(engines[base.Runtime])
		if action.Target != "" && found && requirement == "" {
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
		admitted, known := match(base.Current, requirement)
		if found && known && admitted {
			continue
		}
		action.Basis, action.Prerequisite = "runtime", "runtime-upgrade"
		if !found || !known {
			action.PrerequisiteReason = "release_requirement_unknown"
		}
	}
}

// nodeLockImpact lists locked packages whose declared Node range excludes the recommended runtime.
// It reports false when the lock cannot be read, so the caller marks impact unavailable, not none.
func nodeLockImpact(lock []byte, ecosystem, recommended string) ([]facts.RuntimeImpact, bool) {
	type entry struct {
		name, version string
		engines       any
	}
	rows := map[string]entry{}
	if ecosystem == "pnpm" {
		engines, err := pnpm.LockEngines(lock)
		if err != nil {
			return nil, false
		}
		for key, value := range engines {
			at := strings.LastIndexByte(key, '@')
			if at <= 0 {
				continue
			}
			rows[key] = entry{name: key[:at], version: key[at+1:], engines: value}
		}
	} else {
		var input struct {
			Packages map[string]struct {
				Name    string `json:"name"`
				Version string `json:"version"`
				Link    bool   `json:"link"`
				Engines any    `json:"engines"`
			} `json:"packages"`
		}
		if json.Unmarshal(lock, &input) != nil {
			return nil, false
		}
		for key, row := range input.Packages {
			if row.Link {
				continue
			}
			if key == "" {
				// The root entry carries the project's own engines; moving the runtime edits them.
				key = "package.json"
			}
			name := row.Name
			if at := strings.LastIndex(key, "node_modules/"); name == "" && at >= 0 {
				name = key[at+len("node_modules/"):]
			}
			rows[key] = entry{name: name, version: row.Version, engines: row.Engines}
		}
	}
	var impact []facts.RuntimeImpact
	for location, row := range rows {
		engines, ok := row.engines.(map[string]any)
		if !ok {
			continue
		}
		requires, ok := engines["node"].(string)
		if !ok || strings.TrimSpace(requires) == "" {
			continue
		}
		if match, known := npm.MatchRange(recommended, requires); known && !match {
			impact = append(impact, facts.RuntimeImpact{Package: model.CleanText(row.name), Version: model.CleanText(row.version),
				Location: model.CleanText(location), Requires: model.CleanText(requires)})
		}
	}
	sortImpact(impact)
	return impact, true
}

// composerLockImpact lists locked packages whose require.php excludes the recommended PHP.
// The project's own composer.json require.php is listed first under the location composer.json.
// It reports false when the lock cannot be read.
func composerLockImpact(manifest, lock []byte, recommended string) ([]facts.RuntimeImpact, bool) {
	var input struct {
		Prod []composerLocked `json:"packages"`
		Dev  []composerLocked `json:"packages-dev"`
	}
	if json.Unmarshal(lock, &input) != nil {
		return nil, false
	}
	rows := append(input.Prod, input.Dev...)
	var root composerLocked
	if json.Unmarshal(manifest, &root) == nil && root.Require["php"] != "" {
		root.Name = "composer.json"
		rows = append(rows, root)
	}
	var impact []facts.RuntimeImpact
	for _, row := range rows {
		requires := row.Require["php"]
		if requires == "" {
			continue
		}
		if match, known := model.MatchComposerConstraint(recommended, requires); known && !match {
			name, location := row.Name, strings.ToLower(row.Name)
			if row.Name == "composer.json" {
				name, location = "php", "composer.json"
			}
			impact = append(impact, facts.RuntimeImpact{Package: model.CleanText(name), Version: model.CleanText(row.Version),
				Location: model.CleanText(location), Requires: model.CleanText(requires)})
		}
	}
	sortImpact(impact)
	return impact, true
}

type composerLocked struct {
	Name, Version string
	Require       map[string]string
}

func sortImpact(impact []facts.RuntimeImpact) {
	slices.SortFunc(impact, func(a, b facts.RuntimeImpact) int {
		if c := strings.Compare(a.Location, b.Location); c != 0 {
			return c
		}
		return strings.Compare(a.Version, b.Version)
	})
}

// environmentOn clones a node environment and moves Node to the evaluated runtime.
func environmentOn(environment map[string]string, base *facts.RuntimeBaseline) map[string]string {
	result := maps.Clone(environment)
	if result == nil {
		result = map[string]string{}
	}
	if move := runtimeMove(base); move != "" {
		result["node"] = move
	}
	return result
}
