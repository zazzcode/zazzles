package cli

import (
	"encoding/json"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/pelletier/go-toml/v2"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/composer"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
	"gopkg.in/yaml.v3"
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

// recommendedLine writes a line's first release ("24.0.0", "8.3.0") as the line ("24.x", "8.3.x").
func recommendedLine(runtime, first string) string {
	if first == "" {
		return ""
	}
	if runtime == "node" {
		major, _, _ := strings.Cut(first, ".")
		return major + ".x"
	}
	return strings.TrimSuffix(first, ".0") + ".x"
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
// year, or unbound is evaluated on the recommended line when that line is newer.
func buildBaseline(runtime, current, source string, at time.Time, compare func(a, b string) int, rebind bool) *facts.RuntimeBaseline {
	if current == "" {
		source = "unbound"
	}
	base := &facts.RuntimeBaseline{Runtime: runtime, Current: current, CurrentSource: source,
		Schedule: freshness.RuntimeSchedule(runtime), CurrentStatus: "unknown"}
	if current != "" {
		_, base.CurrentEOL, base.CurrentStatus = freshness.RuntimeLine(runtime, current, at)
	}
	first, eol := freshness.RecommendedRuntime(runtime, at)
	base.Recommended, base.RecommendedEOL = recommendedLine(runtime, first), eol
	base.Evaluated = current
	if rebind && first != "" && (current == "" ||
		(base.CurrentStatus == "eol" || base.CurrentStatus == "ending") && compare(first, current) > 0) {
		base.Evaluated = base.Recommended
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
	base := buildBaseline("node", current, source, b.assessedTime(), model.CompareVersions, true)
	if runtimeMove(base) != "" {
		if lock := b.Manifest.Projects[index].Lock; lock != nil {
			base.Impact = nodeLockImpact(b.Raw[lock.Path], b.Manifest.Projects[index].Project.Ecosystem, runtimeMove(base))
		}
	}
	return base
}

func (b bundle) phpBaseline(index int) *facts.RuntimeBaseline {
	pr := b.Manifest.Projects[index]
	if pr.Composer == nil || pr.Lock == nil {
		return nil
	}
	current, source := composer.DeclaredPHP(b.Raw[pr.Composer.Path], b.Raw[pr.Lock.Path])
	if current == "disabled" {
		return nil
	}
	base := buildBaseline("php", current, source, b.assessedTime(), model.CompareComposerVersions, true)
	if runtimeMove(base) != "" {
		base.Impact = composerLockImpact(b.Raw[pr.Composer.Path], b.Raw[pr.Lock.Path], runtimeMove(base))
	}
	return base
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
			for minor := 0; minor <= 14 && current == ""; minor++ {
				version := "3." + strconv.Itoa(minor) + ".0"
				if match, known := model.MatchPythonSpecifier(version, manifest.Project.RequiresPython); !known {
					break
				} else if match {
					current, source = version, "requires-python"
				}
			}
		}
	}
	return buildBaseline("python", current, source, b.assessedTime(), func(a, b string) int { return strings.Compare(a, b) }, false)
}

// attachRuntime records the project's runtime baseline and, when the evaluation moved to a
// supported runtime, makes that move the first action of the consolidated plan.
func (b bundle) attachRuntime(index int, p model.Project, candidates *facts.ProjectCandidates) {
	var base *facts.RuntimeBaseline
	switch p.Ecosystem {
	case "npm", "pnpm":
		base = b.nodeBaseline(index)
	case "php":
		base = b.phpBaseline(index)
	case "python":
		base = b.pythonBaseline(index)
	}
	candidates.Runtime = base
	if runtimeMove(base) == "" || candidates.Plan == nil {
		return
	}
	action := facts.PlanAction{RecommendationAction: facts.RecommendationAction{Action: "runtime-upgrade",
		Package: base.Runtime, Current: base.Current, Target: base.Recommended}, Recommendations: []string{}}
	candidates.Plan.Actions = slices.Insert(candidates.Plan.Actions, 0, action)
}

// nodeLockImpact lists locked packages whose declared Node range excludes the recommended runtime.
func nodeLockImpact(lock []byte, ecosystem, recommended string) []facts.RuntimeImpact {
	type entry struct {
		name, version string
		engines       any
	}
	rows := map[string]entry{}
	if ecosystem == "pnpm" {
		var input struct {
			Packages map[string]struct {
				Engines any `yaml:"engines"`
			} `yaml:"packages"`
		}
		if yaml.Unmarshal(lock, &input) != nil {
			return nil
		}
		for key, row := range input.Packages {
			at := strings.LastIndexByte(key, '@')
			if at <= 0 {
				continue
			}
			rows[key] = entry{name: key[:at], version: key[at+1:], engines: row.Engines}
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
			return nil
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
	return impact
}

// composerLockImpact lists locked packages whose require.php excludes the recommended PHP.
// The project's own composer.json require.php is listed first under the location composer.json.
func composerLockImpact(manifest, lock []byte, recommended string) []facts.RuntimeImpact {
	var input struct {
		Prod []composerLocked `json:"packages"`
		Dev  []composerLocked `json:"packages-dev"`
	}
	if json.Unmarshal(lock, &input) != nil {
		return nil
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
	return impact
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
