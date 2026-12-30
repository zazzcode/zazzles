package cli

import (
	"cmp"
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
	"github.com/zazzcode/zazzles/audit/internal/parse/pnpm"
	"github.com/zazzcode/zazzles/internal/projectsettings"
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
	return facts.NewestOfLine(line)
}

// assessedTime is the candidate assessment time, never the wall clock, so replay is identical.
func (b bundle) assessedTime() time.Time {
	if b.candidates == nil {
		return time.Time{}
	}
	return b.candidates.assessedAt.UTC()
}

// buildBaseline applies the rule for the end of life (freshness.Snapshot.Target). A nil rule is the
// default one without locked packages. With an upgrade, or when the version is not known, a runtime
// that rebinds is evaluated on the target. Every other one stays on its version, so nothing is
// ever downgraded, and its target is information.
// The returned choice names the lines that the locked packages refuse and the larger ones to try.
func buildBaseline(schedule *freshness.Snapshot, runtime, current, source string, at time.Time, compare func(a, b string) int,
	rebind bool, rule *freshness.TargetRule, legacyTargets bool) (*facts.RuntimeBaseline, freshness.Choice) {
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
	if rule == nil {
		rule = &freshness.TargetRule{Months: projectsettings.DefaultUpgradeMonths}
	}
	var choice freshness.Choice
	moves := false
	if legacyTargets {
		ending := base.CurrentStatus == "eol" || base.CurrentStatus == "ending"
		choice = previousRuntimeChoice(schedule, runtime, current, at, rebind && ending)
		moves = choice.Line != "" && (current == "" || ending && compare(firstRelease(runtime, choice.Line), current) > 0)
	} else {
		choice = schedule.Target(runtime, current, at, *rule)
		switch {
		case choice.Line == "" || current == "":
		case choice.Due != "":
			base.Upgrade = choice.Due
		case rule.Line != "":
			base.Upgrade = facts.UpgradeNeededByStep
		}
		moves = base.Upgrade != "" || current == "" && choice.Line != ""
	}
	// The limits say why there is no target.
	base.Limits = append(base.Limits, choice.Limits...)
	base.Recommended, base.RecommendedEOL, base.RecommendedEndPrecision = recommendedLine(choice.Line), choice.End, freshness.Precision(choice.End)
	base.RecommendedReason = choice.Reason
	if choice.Newest != "" {
		base.Newest = &facts.RuntimeNewest{Line: recommendedLine(choice.Newest), End: choice.NewestEnd}
	}
	base.Evaluated = current
	if rebind && moves {
		base.Evaluated = base.Recommended
	}
	return base, choice
}

// previousRuntimeChoice reproduces the saved recommendation policy for earlier companions.
func previousRuntimeChoice(schedule *freshness.Snapshot, runtime, current string, at time.Time, move bool) freshness.Choice {
	line, end, reason := schedule.Recommend(runtime, "", at)
	if move {
		if from, fromEnd, fromReason := schedule.Recommend(runtime, current, at); from != "" {
			line, end = from, fromEnd
		} else {
			reason = fromReason
		}
	}
	choice := freshness.Choice{Line: line, End: end}
	if reason != "" {
		choice.Limits = []string{reason}
	}
	return choice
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
	base, next := b.baselineOn(index, ecosystem, "")
	if c := b.candidates; c != nil {
		// A reader of a saved plan brings the saved baselines, and only those.
		if c.runtimes == nil {
			c.runtimes = map[int]*facts.RuntimeBaseline{}
		}
		if c.nextLines == nil {
			c.nextLines = map[int][]string{}
		}
		c.runtimes[index], c.nextLines[index] = base, next
	}
	return base
}

// baselineOn builds the baseline with a line that a step needs as its target, "" for the line of the
// rule. It also gives the larger lines that a step can need.
func (b bundle) baselineOn(index int, ecosystem, line string) (*facts.RuntimeBaseline, []string) {
	var base *facts.RuntimeBaseline
	var choice freshness.Choice
	switch {
	case model.NodeEcosystem(ecosystem):
		base, choice = b.nodeBaseline(index, line)
	case ecosystem == "php":
		base, choice = b.phpBaseline(index, line)
	case ecosystem == "python":
		base, choice = b.pythonBaseline(index, line)
	}
	return base, choice.Next
}

// declaredNode reads the Node pin or floor recorded in the project's saved declarations.
func (b bundle) declaredNode(index int) runtimeBinding {
	var declarations copyDeclarations
	if ref := b.Manifest.Projects[index].CopyDeclarations; ref != nil {
		declarations, _ = loadCopyDeclarations(b.Raw[ref.Path])
	}
	current := declarations.Environment["node"]
	source := declarations.EnvironmentSources["node"]
	if current != "" && source == "" {
		source = "declared"
	}
	return runtimeBinding{current, source, nodeCurrentBasis(current, source)}
}

// nodeFloor reads the lowest Node that the project allows from its saved engines declaration. A pin
// takes its place in declaredNode.
func (b bundle) nodeFloor(index int) runtimeBinding {
	dir := b.Manifest.Projects[index].Project.Dir
	if raw := b.Manifest.RuntimeLifecycle; raw != nil {
		for _, d := range raw.Declarations {
			if d.Project != dir || d.Source != "engines" {
				continue
			}
			source := "engines"
			if above := path.Dir(d.File); above != dir {
				source = "ancestor-engines:" + above
			}
			current := enginesFloor(d.Declaration)
			return runtimeBinding{current, source, nodeCurrentBasis(current, source)}
		}
	}
	return runtimeBinding{basis: "unbound"}
}

// nodeBaseline builds the baseline on the Node version that the project's declarations state.
func (b bundle) nodeBaseline(index int, line string) (*facts.RuntimeBaseline, freshness.Choice) {
	pr := b.Manifest.Projects[index]
	bound, statedBy := b.statedRuntime(index, "node", b.declaredNode(index), b.nodeFloor(index))
	p := pr.Project
	var requirements []facts.RuntimeImpact
	var readable bool
	if pr.Lock != nil {
		requirements, readable = nodeLockRequirements(b.Raw[pr.Lock.Path], p.Ecosystem)
	}
	if !b.legacyRuntimeTargets {
		requirements = b.withNodeManifestImpact(p, requirements)
	}
	editable := map[string]bool{"package.json": true}
	if p.Ecosystem == "npm" {
		for _, member := range p.Workspaces {
			editable[member] = true
		}
	}
	own := func(location string) bool { return editable[location] }
	impact := cachedLockImpact(requirements, nodeRanges)
	rule := &freshness.TargetRule{Months: b.upgradeMonths(), Admit: lineAdmission(impact, own), Line: line}
	base, choice := buildBaseline(b.runtimeSnapshot(), "node", bound.current, bound.source, b.assessedTime(), bound.compare(model.CompareVersions), true, rule, b.legacyRuntimeTargets)
	base.CurrentBasis, base.StatedBy = bound.basis, statedBy
	if pr.Lock != nil || len(requirements) > 0 {
		applyLockImpact(base, choice, impact, readable, own, b.legacyRuntimeTargets)
	}

	return base, choice
}

// withNodeManifestImpact uses the captured root declaration, replacing the npm lock mirror when
// present. Captures without a usable declaration can still use the lock mirror.
func (b bundle) withNodeManifestImpact(p model.Project, requirements []facts.RuntimeImpact) []facts.RuntimeImpact {
	raw := b.Manifest.RuntimeLifecycle
	if raw == nil {
		return requirements
	}
	file := path.Join(p.Dir, "package.json")
	for _, d := range raw.Declarations {
		if d.Runtime != "node" || d.Project != p.Dir || d.Source != "engines" || d.File != file ||
			d.Binding != "direct" || d.Kind == "unresolved" {
			continue
		}
		for i := range requirements {
			if requirements[i].Location == "package.json" {
				requirements[i].Requires = d.Declaration
				return requirements
			}
		}
		return append(requirements, facts.RuntimeImpact{Package: p.Name, Location: "package.json", Requires: d.Declaration})
	}
	return requirements
}

func (b bundle) phpBaseline(index int, line string) (*facts.RuntimeBaseline, freshness.Choice) {
	pr := b.Manifest.Projects[index]
	if pr.Composer == nil || pr.Lock == nil {
		return nil, freshness.Choice{}
	}
	input, ok := composer.ReadRuntimeInput(b.Raw[pr.Composer.Path], b.Raw[pr.Lock.Path])
	current, source := input.Current, input.Source
	disabled := current == "disabled"
	if disabled {
		// Keep the baseline unbound and Composer eligibility on the disabled platform.
		current, source = "", ""
	}
	bound, statedBy := runtimeBinding{current, source, phpCurrentBasis(current, source)}, (*facts.StatedBy)(nil)
	if !disabled {
		bound, statedBy = b.statedRuntime(index, "php", bound, bound)
	}
	if ok && bound.current != current {
		input, _ = composer.ReadRuntimeInputOn(b.Raw[pr.Composer.Path], b.Raw[pr.Lock.Path], bound.release())
	}
	if b.candidates != nil && ok {
		if b.candidates.phpPlatforms == nil {
			b.candidates.phpPlatforms = make(map[int]map[string]string)
		}
		b.candidates.phpPlatforms[index] = input.Environment
	}
	requirements := input.Requirements
	if source == "platform" && !b.legacyRuntimeTargets {
		// Project moves can edit the pin. Like its own require.php, the pin is impact,
		// but it never determines compatibility of the lock.
		requirements = append(requirements, facts.RuntimeImpact{Package: "php", Version: current,
			Location: phpPlatformLocation, Requires: current})
	}
	impact := cachedLockImpact(requirements, phpRanges)
	rule := &freshness.TargetRule{Months: b.upgradeMonths(), Admit: lineAdmission(impact, phpOwnLocation), Line: line}
	base, choice := buildBaseline(b.runtimeSnapshot(), "php", bound.current, bound.source, b.assessedTime(), bound.compare(model.CompareComposerVersions), !disabled, rule, b.legacyRuntimeTargets)
	base.CurrentBasis, base.StatedBy = bound.basis, statedBy
	if disabled {
		base.CurrentSource = "platform-disabled"
	}
	if b.legacyRuntimeTargets {
		if disabled {
			return base, choice
		}
		if runtimeMove(base) != "" && source == "platform" {
			requirements = append(requirements, facts.RuntimeImpact{Package: "php", Version: current,
				Location: phpPlatformLocation, Requires: current})
			impact = cachedLockImpact(requirements, phpRanges)
		}
	}
	applyLockImpact(base, choice, impact, ok, phpOwnLocation, b.legacyRuntimeTargets)

	return base, choice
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

// pythonBaseline builds the baseline on the Python version that the project's declarations state. A
// local and a lock value on different lines leave the runtime unbound with the limit
// python_current_conflict. The detector interpreter never binds, the value is never padded, and
// Python is never rebound to the recommended line: the projection evaluates it.
func (b bundle) pythonBaseline(index int, line string) (*facts.RuntimeBaseline, freshness.Choice) {
	bound, limit := b.declaredPython(index)
	var statedBy *facts.StatedBy
	if limit == "" {
		bound, statedBy = b.statedRuntime(index, "python", bound, b.declaredPythonFloor(index))
	}
	rule := &freshness.TargetRule{Months: b.upgradeMonths(), Line: line}
	base, choice := buildBaseline(b.runtimeSnapshot(), "python", bound.current, bound.source, b.assessedTime(), nil, false, rule, b.legacyRuntimeTargets)
	base.CurrentBasis, base.StatedBy = bound.basis, statedBy
	if limit != "" {
		base.Limits = append(base.Limits, limit)
	}
	return base, choice
}

// declaredPython reads the project's own pin or floor: an exact or line .python-version governs, then
// an exact or line lock record, then the Requires-Python floor. It also gives the limit of a conflict.
func (b bundle) declaredPython(index int) (runtimeBinding, string) {
	dir := b.Manifest.Projects[index].Project.Dir
	type bound struct{ value, line, file, kind string }
	var local, lock *bound
	if derived, _ := b.derivedLifecycle(); derived != nil {
		for _, d := range derived.Declarations {
			if d.Project != dir || d.Runtime != "python" || len(d.Normalized) != 1 || d.Kind != "exact" && d.Kind != "line" {
				continue
			}
			value := d.Normalized[0]
			if d.Kind == "exact" {
				value = strings.TrimSpace(strings.TrimLeft(d.Declaration, "="))
			}
			entry := &bound{value: value, line: d.Normalized[0], file: path.Base(d.File), kind: d.Kind}
			switch {
			case d.Environment == "local" && local == nil:
				local = entry
			case d.Environment == "lock" && d.Source == "lock_requires_python" && lock == nil:
				lock = entry
			}
		}
	}
	switch {
	case local != nil && lock != nil && local.line != lock.line:
		return runtimeBinding{basis: "unbound"}, "python_current_conflict:" + model.CleanText(local.value) + "|" + model.CleanText(lock.value)
	case local != nil:
		return runtimeBinding{model.CleanText(local.value), local.file, local.kind}, ""
	case lock != nil:
		return runtimeBinding{model.CleanText(lock.value), lock.file, lock.kind}, ""
	}
	return b.declaredPythonFloor(index), ""
}

func (b bundle) declaredPythonFloor(index int) runtimeBinding {
	if floor := b.pythonFloor(index); floor != "" {
		return runtimeBinding{floor, "requires-python", "floor"}
	}
	return runtimeBinding{basis: "unbound"}
}

// pythonFloorClause is a single inclusive lower bound as written.
var pythonFloorClause = regexp.MustCompile(`^\s*(?:>=|~=|==)\s*([0-9]+(?:\.[0-9]+){1,2})\s*$`)

// pythonFloor is the project's Requires-Python floor: a single >=, ~= or == bound as written,
// otherwise the key of the lowest schedule line the specifier admits.
func (b bundle) pythonFloor(index int) string {
	spec := b.requiresPython(index)
	if spec == "" {
		return ""
	}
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

// requiresPython is the project's requires-python as written, "" without one.
func (b bundle) requiresPython(index int) string {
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
	return manifest.Project.RequiresPython
}

// attachRuntime records the project's runtime baseline with its lifecycle conflicts and measured
// releases. When the plan was evaluated on another line than today's, it marks the package actions
// that need it. From a version that is known that is an upgrade of the runtime, the first action of the
// consolidated plan.
func (b bundle) attachRuntime(index int, p model.Project, candidates *facts.ProjectCandidates) {
	base := candidates.Runtime
	if base == nil {
		base = b.runtimeBaseline(index, p.Ecosystem)
		candidates.Runtime = base
	}
	if base != nil {
		b.attachLifecycle(base, p.Dir)
	}
	defer planUpgradeAlone(candidates, p)
	if candidates.Plan == nil || runtimeMove(base) == "" {
		return
	}
	var platform map[string]string
	if b.candidates != nil {
		platform = b.candidates.phpPlatforms[index]
	}
	linkPrerequisites(base, platform, candidates, b.savedNeeds(p.Ecosystem, candidates)...)
	if base.Current != "" || b.legacyRuntimeTargets {
		candidates.Plan.Actions = slices.Insert(candidates.Plan.Actions, 0, upgradeAction(base))
	}
}

// limitUpgradeWithoutOrder says that the support of the runtime ends and that no plan can have a step for it.
const limitUpgradeWithoutOrder = "upgrade_without_order"

// planUpgradeAlone gives a project without another update a plan with the upgrade of its runtime. That is
// a plan only when it names each vulnerable package that stays open, else it would read as the whole. When
// it cannot, or the project was not audited, there is no upgrade and a limit says so.
func planUpgradeAlone(candidates *facts.ProjectCandidates, p model.Project) {
	base, plan := candidates.Runtime, candidates.Plan
	if base == nil || base.Recommended == "" || base.Upgrade == "" && base.CurrentStatus != "ending" ||
		plan != nil && slices.ContainsFunc(plan.Actions, func(a facts.PlanAction) bool { return a.Action != "runtime-upgrade" }) {
		return
	}
	switch {
	case p.Status != "audited" || slices.ContainsFunc(p.Libraries, func(l model.Library) bool {
		return len(l.Advisories) > 0 && (plan == nil || !slices.ContainsFunc(plan.Remaining, func(open facts.RecommendationCopy) bool {
			return open.Record != nil && *open.Record == facts.RecordKey{Name: l.Name, Version: l.Version}
		}))
	}):
		// The baseline is shared by different views of the assessment.
		unplanned := *base
		unplanned.Upgrade, unplanned.Limits = "", append(slices.Clone(base.Limits), limitUpgradeWithoutOrder)
		candidates.Runtime = &unplanned
		if plan != nil {
			plan.Actions = []facts.PlanAction{}
		}
	case plan == nil && base.Upgrade != "":
		candidates.Plan = &facts.ConsolidatedPlan{Recommendations: []string{}, Actions: []facts.PlanAction{upgradeAction(base)},
			Covered: []string{}, Remaining: []facts.RecommendationCopy{}}
	}
}

func upgradeAction(base *facts.RuntimeBaseline) facts.PlanAction {
	return facts.PlanAction{RecommendationAction: facts.RecommendationAction{Action: "runtime-upgrade",
		Package: base.Runtime, Current: base.Current, Target: base.Recommended}, Recommendations: []string{}}
}

// maxTriedLines bounds the runtime lines on which one project's plan is evaluated.
const maxTriedLines = 3

// noteUntriedLines adds the limit that a larger line can be enough for what is still open and was not tried.
func noteUntriedLines(base *facts.RuntimeBaseline, open bool, untried int) *facts.RuntimeBaseline {
	if !open || untried <= 0 {
		return base
	}
	noted := *base
	noted.Limits = append(slices.Clone(base.Limits), "projection_lines_bounded")
	return &noted
}

// evaluateOnRuntime evaluates a project's plan on the line that its baseline gives. While a copy stays
// open only because its fixed release needs a newer line, it tries the next one. It keeps the smallest
// line that clears the most copies.
func (b bundle) evaluateOnRuntime(index int, p model.Project, evaluate func() facts.ProjectCandidates) facts.ProjectCandidates {
	c := b.candidates
	// An earlier evaluation of the same bundle can have left the line of a step.
	delete(c.runtimes, index)
	best := evaluate()
	kept, lines := c.runtimes[index], c.nextLines[index]
	switch {
	case kept == nil || kept.Evaluated != kept.Current:
	case kept.Recommended == "" || slices.Contains(kept.Limits, freshness.LimitNoCompatibleLine) || slices.Contains(kept.Limits, freshness.LimitBelowMinimum):
		lines = nil
	default:
		// Nothing moved yet, so the target itself is the next line.
		lines = append([]string{strings.TrimSuffix(kept.Recommended, ".x")}, lines...)
	}
	open := b.needsNewerLine(kept, p.Ecosystem, best.Plan)
	tried := min(len(lines), maxTriedLines-1)
	for i := 0; open && i < tried; i++ {
		moved, _ := b.baselineOn(index, p.Ecosystem, lines[i])
		c.runtimes[index] = moved
		next := evaluate()
		if next.Plan != nil && len(next.Plan.Covered) > len(best.Plan.Covered) {
			best, kept = next, moved
		}
		open = b.needsNewerLine(moved, p.Ecosystem, next.Plan)
	}
	kept = noteUntriedLines(kept, open, len(lines)-tried)
	c.runtimes[index] = kept
	return best
}

// needsNewerLine says whether a copy stays open because no release of the evaluated line is enough for
// its fixed release. A later release of the same line can be, and then no newer line is needed.
func (b bundle) needsNewerLine(base *facts.RuntimeBaseline, ecosystem string, plan *facts.ConsolidatedPlan) bool {
	if base == nil || plan == nil || cmp.Or(base.Evaluated, base.Current) == "" {
		return false
	}
	match := versionPolicy(ecosystem).Match
	line := facts.NewestOfLine(freshness.LineKey(base.Runtime, cmp.Or(base.Evaluated, base.Current)))
	return slices.ContainsFunc(plan.Remaining, func(open facts.RecommendationCopy) bool {
		return slices.ContainsFunc(open.NextSteps, func(step facts.RecommendationStep) bool {
			// The reason names the selector, which starts with the name of the runtime, and the range.
			need, held := strings.CutPrefix(step.Reason, "runtime_incompatible:"+base.Runtime)
			_, requires, _ := strings.Cut(need, " ")
			enough, known := match(line, requires)
			return held && known && !enough
		})
	})
}

// nodeLockRequirements extracts the declared engines once for all versions tested by a baseline.
// yarn.lock records no engines in either format, and an npm lockfile without packages none either, so
// the impact is not readable there.
func nodeLockRequirements(lock []byte, ecosystem string) ([]facts.RuntimeImpact, bool) {
	type entry struct {
		name, version string
		engines       any
	}
	rows := map[string]entry{}
	if ecosystem == model.EcosystemYarn {
		return nil, false
	}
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
		if json.Unmarshal(lock, &input) != nil || input.Packages == nil {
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
	var requirements []facts.RuntimeImpact
	for location, row := range rows {
		engines, ok := row.engines.(map[string]any)
		if !ok {
			continue
		}
		requires, ok := engines["node"].(string)
		if !ok || strings.TrimSpace(requires) == "" {
			continue
		}
		requirements = append(requirements, facts.RuntimeImpact{Package: row.name, Version: row.version,
			Location: location, Requires: requires})
	}
	return requirements, true
}

func sortImpact(impact []facts.RuntimeImpact) {
	slices.SortFunc(impact, func(a, b facts.RuntimeImpact) int {
		return cmp.Or(freshness.CompareLineKeys(a.Line, b.Line), strings.Compare(a.Location, b.Location),
			strings.Compare(a.Version, b.Version), strings.Compare(a.Package, b.Package),
			strings.Compare(a.Requires, b.Requires), strings.Compare(a.Reason, b.Reason))
	})
}

// evaluatedRelease is the release that the recommendations are judged on, "" for an unknown runtime.
func evaluatedRelease(base *facts.RuntimeBaseline) string {
	if base == nil {
		return ""
	}
	return cmp.Or(runtimeMove(base), base.CurrentRelease())
}

// environmentOn clones a node environment and sets Node to the evaluated runtime.
func environmentOn(environment map[string]string, base *facts.RuntimeBaseline) map[string]string {
	result := maps.Clone(environment)
	if result == nil {
		result = map[string]string{}
	}
	if release := evaluatedRelease(base); release != "" {
		result["node"] = release
	}
	return result
}
