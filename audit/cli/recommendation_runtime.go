package cli

import (
	"encoding/json"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/pelletier/go-toml/v2"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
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
	line, end, reason := schedule.Recommend(runtime, "", at)
	ending := base.CurrentStatus == "eol" || base.CurrentStatus == "ending"
	if rebind && ending {
		if from, fromEnd, fromReason := schedule.Recommend(runtime, current, at); from != "" {
			line, end = from, fromEnd
		} else {
			reason = fromReason
		}
	}
	// An unavailable destination is explained: no line (at or above an ending or end-of-life
	// current one, when the runtime may move) has twelve months of support left.
	if reason != "" {
		base.Limits = append(base.Limits, reason)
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

// pythonBaseline binds the current Python release or line from the project's lifecycle
// declarations: an exact or line .python-version governs, then an exact or line lock record,
// then the project's Requires-Python floor. A local and a lock value on different lines leave
// the runtime unbound with the limit python_current_conflict. The detector interpreter never
// binds, the value is never padded, and Python is never rebound to the recommended line: the
// projection evaluates it.
func (b bundle) pythonBaseline(index int) *facts.RuntimeBaseline {
	current, source, basis, limit := b.pythonBinding(index)
	base := buildBaseline(b.runtimeSnapshot(), "python", current, source, b.assessedTime(), nil, false)
	base.CurrentBasis = basis
	if limit != "" {
		base.Limits = append(base.Limits, limit)
	}
	return base
}

// pythonBinding returns the bound value, its source, its basis and a conflict limit.
func (b bundle) pythonBinding(index int) (current, source, basis, limit string) {
	dir := b.Manifest.Projects[index].Project.Dir
	type bound struct{ value, line, file string }
	var local, lock *bound
	if derived, _ := b.derivedLifecycle(); derived != nil {
		for _, d := range derived.Declarations {
			if d.Project != dir || d.Runtime != "python" || len(d.Normalized) != 1 || d.Kind != "exact" && d.Kind != "line" {
				continue
			}
			value := d.Normalized[0]
			if d.Kind == "exact" {
				value = strings.TrimSpace(d.Declaration)
			}
			entry := &bound{value: value, line: d.Normalized[0], file: path.Base(d.File)}
			switch {
			case d.Environment == "local" && local == nil:
				local = entry
			case d.Environment == "lock" && d.Source == "lock_requires_python" && lock == nil:
				lock = entry
			}
		}
	}
	kind := func(value string) string {
		if strings.Count(value, ".") >= 2 {
			return "exact"
		}
		return "line"
	}
	switch {
	case local != nil && lock != nil && local.line != lock.line:
		return "", "", "unbound", "python_current_conflict:" + model.CleanText(local.value) + "|" + model.CleanText(lock.value)
	case local != nil:
		return model.CleanText(local.value), local.file, kind(local.value), ""
	case lock != nil:
		return model.CleanText(lock.value), lock.file, kind(lock.value), ""
	}
	if floor := b.pythonFloor(index); floor != "" {
		return floor, "requires-python", "floor", ""
	}
	return "", "", "unbound", ""
}

// pythonFloorClause is a single inclusive lower bound as written.
var pythonFloorClause = regexp.MustCompile(`^\s*(?:>=|~=|==)\s*([0-9]+(?:\.[0-9]+){1,2})\s*$`)

// pythonFloor is the project's Requires-Python floor: a single >=, ~= or == bound as written,
// otherwise the key of the lowest schedule line the specifier admits.
func (b bundle) pythonFloor(index int) string {
	ref := b.Manifest.Projects[index].PythonDeclarations
	if ref == nil {
		return ""
	}
	declarations, _ := loadPythonDeclarations(b.Raw[ref.Path])
	var manifest struct {
		Project struct {
			RequiresPython string `toml:"requires-python"`
		}
	}
	if toml.Unmarshal(declarations.Manifest, &manifest) != nil || strings.TrimSpace(manifest.Project.RequiresPython) == "" {
		return ""
	}
	spec := manifest.Project.RequiresPython
	if parts := pythonFloorClause.FindStringSubmatch(spec); parts != nil {
		return parts[1]
	}
	rt := b.runtimeSnapshot().Runtime("python")
	if rt == nil {
		return ""
	}
	lines := make([]string, 0, len(rt.Lines))
	for _, entry := range rt.Lines {
		lines = append(lines, entry.Line)
	}
	slices.SortFunc(lines, freshness.CompareLineKeys)
	for _, line := range lines {
		switch on, _ := model.PythonSpecifierOnLine(spec, line); on {
		case model.LineAll, model.LineSome:
			return line
		case model.LineUnknown:
			return ""
		}
	}
	return ""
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
