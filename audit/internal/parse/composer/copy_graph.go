package composer

import (
	"encoding/json"
	"errors"
	"maps"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

type dependencyEntry struct {
	Name, Version             string
	Require, Provide, Replace map[string]string
	Conflict                  map[string]string
	Notification              string `json:"notification-url"`
	Dist                      struct{ Type, URL, Reference string }
}

type composerCopyReader struct {
	facts.Graph
	providers   map[string][]string
	environment map[string]string
}

var sourceReference = regexp.MustCompile(`^[a-f0-9]{40}(?:[a-f0-9]{24})?$`)

// CopyGraph keeps locked package relationships distinct from root prod and dev
// requirements, using only the validated inputs from the audit.
func CopyGraph(manifest, lock []byte) (facts.Graph, error) { return CopyGraphOn(manifest, lock, "") }

// CopyGraphOn is CopyGraph with PHP bound to the given version instead of the declared one.
// Every platform extension bound to the declared PHP version moves with it, because bundled
// extensions report the PHP version. An empty version keeps the declared binding.
func CopyGraphOn(manifest, lock []byte, php string) (facts.Graph, error) {
	if _, err := ReadManifest(manifest); err != nil {
		return facts.Graph{}, err
	}
	if _, _, err := ReadLockfile(lock); err != nil {
		return facts.Graph{}, err
	}
	var input struct {
		Prod             []dependencyEntry `json:"packages"`
		Dev              []dependencyEntry `json:"packages-dev"`
		Aliases          []struct{ Package, Version, Alias string }
		MinimumStability string         `json:"minimum-stability"`
		StabilityFlags   map[string]int `json:"stability-flags"`
		Platform         map[string]any `json:"platform-overrides"`
		PluginAPI        string         `json:"plugin-api-version"`
	}
	var root struct {
		Require                    map[string]string
		RequireDev                 map[string]string `json:"require-dev"`
		Provide, Replace, Conflict map[string]string
		MinimumStability           string `json:"minimum-stability"`
		Config                     struct{ Platform map[string]any }
		Extra                      struct {
			Symfony struct {
				Require string `json:"require"`
			} `json:"symfony"`
		}
	}
	if json.Unmarshal(lock, &input) != nil || json.Unmarshal(manifest, &root) != nil {
		return facts.Graph{}, errors.New("invalid Composer recommendation evidence")
	}
	g := composerCopyReader{Graph: facts.Graph{Nodes: make(map[string]facts.Node)}, providers: make(map[string][]string), environment: map[string]string{}}
	for _, values := range []map[string]any{input.Platform, root.Config.Platform} {
		for key, data := range values {
			if version, ok := data.(string); ok && model.IsComposerStable(version) {
				g.environment[key] = version
			} else if data == false {
				g.environment[key] = "disabled"
			}
		}
	}
	// The lock records the plugin API of the Composer that resolved it, which is the
	// Composer the project installs with.
	if g.environment["composer-plugin-api"] == "" && model.IsComposerStable(input.PluginAPI) {
		g.environment["composer-plugin-api"] = input.PluginAPI
	}
	if php != "" {
		old := g.environment["php"]
		if old == "" {
			old = declaredPHPFloor(root.Require["php"])
		}
		for key, version := range g.environment {
			if strings.HasPrefix(key, "ext-") && version == old {
				g.environment[key] = php
			}
		}
		g.environment["php"] = php
	}
	bindDeclaredRuntime(g.environment, root.Require, append(input.Prod, input.Dev...))
	flexRequire := ""
	if slices.ContainsFunc(append(input.Prod, input.Dev...), func(entry dependencyEntry) bool { return canonicalName(entry.Name) == "symfony/flex" }) {
		flexRequire = strings.TrimSpace(root.Extra.Symfony.Require)
	}
	for _, group := range []struct {
		scope   string
		entries []dependencyEntry
	}{{"prod", input.Prod}, {"dev", input.Dev}} {
		for _, entry := range group.entries {
			name := canonicalName(entry.Name)
			g.Nodes[name] = facts.Node{Location: name, Name: name, Version: entry.Version, Scope: group.scope, Public: publicComposerDist(entry),
				Ecosystem: "composer", Environment: g.environment, Conflicts: lockedConflicts(entry.Conflict)}
			if flexRequire != "" && strings.HasPrefix(name, "symfony/") {
				node := g.Nodes[name]
				node.FlexRequire = flexRequire
				g.Nodes[name] = node
			}
			for _, names := range []map[string]string{entry.Provide, entry.Replace} {
				for virtual := range names {
					g.providers[virtual] = append(g.providers[virtual], name)
				}
			}
		}
	}
	for _, group := range []struct {
		kind     string
		requires map[string]string
	}{{"prod", root.Require}, {"dev", root.RequireDev}} {
		g.addEdges("", group.kind, group.requires)
	}
	for _, entry := range append(input.Prod, input.Dev...) {
		g.addEdges(canonicalName(entry.Name), "prod", entry.Require)
	}
	for _, alias := range input.Aliases {
		if name := canonicalName(alias.Package); name != "" {
			// An aliased lock entry remains a distinct uncertainty for any
			// declaration that could reuse it in static selection.
			g.Edges = append(g.Edges, facts.Edge{Manifest: "composer.json", Name: name, To: name, Kind: "prod", Reason: "alias_resolution_unverified"})
		}
	}
	if input.MinimumStability != "" && input.MinimumStability != "stable" || len(input.StabilityFlags) > 0 ||
		root.MinimumStability != "" && root.MinimumStability != "stable" {
		g.Edges = append(g.Edges, facts.Edge{Manifest: "composer.json", Kind: "prod", Reason: "nonstable_release_space"})
	}
	if len(root.Provide) > 0 || len(root.Replace) > 0 || len(root.Conflict) > 0 {
		g.Edges = append(g.Edges, facts.Edge{Manifest: "composer.json", Kind: "prod", Reason: "virtual_or_conflicting_dependency"})
	}
	return g.Graph, nil
}

// lockedConflicts keeps the `conflict` entries of a lock package under canonical package names.
// A constraint that does not parse is kept as written so that the evaluator holds on it instead
// of treating the entry as absent.
func lockedConflicts(conflict map[string]string) map[string]string {
	var result map[string]string
	for name, constraint := range conflict {
		canonical := canonicalName(name)
		if canonical == "" {
			continue
		}
		if result == nil {
			result = make(map[string]string)
		}
		result[canonical] = strings.TrimSpace(constraint)
	}
	return result
}

func publicComposerDist(entry dependencyEntry) bool {
	if entry.Notification != "https://packagist.org/downloads/" ||
		entry.Dist.Type != "zip" && entry.Dist.Type != "tar" ||
		!sourceReference.MatchString(entry.Dist.Reference) {
		return false
	}
	u, err := url.Parse(entry.Dist.URL)
	return err == nil && u.Scheme == "https" && u.User == nil && u.RawQuery == "" && u.Fragment == "" &&
		slices.Contains([]string{"api.github.com", "github.com", "gitlab.com", "bitbucket.org"}, u.Host) &&
		strings.HasSuffix(strings.TrimSuffix(u.Path, ".zip"), "/"+entry.Dist.Reference)
}

func (g *composerCopyReader) addEdges(from, kind string, requires map[string]string) {
	for _, name := range slices.Sorted(maps.Keys(requires)) {
		selector := requires[name]
		edge := facts.Edge{From: from, Name: name, Kind: kind, Range: selector}
		if from == "" {
			edge.Manifest = "composer.json"
		}
		if !model.IsComposerPackage(name) {
			if isPlatformRequirement(name) {
				if version := g.environment[name]; version != "" && version != "disabled" {
					match, known := model.MatchComposerConstraint(version, selector)
					if known && match {
						continue
					}
				}
				edge.Reason = "target_unbound"
			} else {
				edge.Name = ""
				edge.Reason = "dependency_selector_unknown"
			}
		} else if len(g.providers[name]) > 0 {
			edge.Reason = "virtual_provider_unverified"
		} else if _, ok := g.Nodes[name]; ok {
			edge.To = name
		} else {
			edge.Reason = "unresolved_dependency"
		}
		if _, known := model.MatchComposerConstraint("1.0.0", selector); !known {
			edge.Range = ""
			if edge.Reason == "" {
				edge.Reason = "dependency_selector_unknown"
			}
		}
		g.Edges = append(g.Edges, edge)
	}
}

func isPlatformRequirement(name string) bool {
	return name == "php" || name == "composer" || strings.HasPrefix(name, "ext-") || strings.HasPrefix(name, "lib-") ||
		strings.HasPrefix(name, "php-") || strings.HasPrefix(name, "composer-")
}

// phpLines lists the PHP release lines a declared floor is searched over, oldest first.
var phpLines = []string{"5.3", "5.4", "5.5", "5.6", "7.0", "7.1", "7.2", "7.3", "7.4", "8.0", "8.1", "8.2", "8.3", "8.4", "8.5", "8.6"}

// bindDeclaredRuntime binds the runtime a candidate release must stay compatible with when the
// project sets no exact platform version. PHP binds to the lowest release the root `require.php`
// admits: the declared floor is what binds the current runtime, and the runtime baseline may move the evaluation to a newer supported line. An extension
// the root declares, or one an installed package already requires, binds to that PHP version,
// which is the version PHP's bundled extensions report. Other platform packages stay unbound.
func bindDeclaredRuntime(environment, rootRequire map[string]string, installed []dependencyEntry) {
	if environment["php"] == "" {
		if floor := declaredPHPFloor(rootRequire["php"]); floor != "" {
			environment["php"] = floor
		}
	}
	php := environment["php"]
	if php == "" || php == "disabled" {
		return
	}
	extensions := map[string]bool{}
	for name := range rootRequire {
		extensions[name] = true
	}
	for _, entry := range installed {
		for name := range entry.Require {
			extensions[name] = true
		}
	}
	for name := range extensions {
		if strings.HasPrefix(name, "ext-") && environment[name] == "" {
			environment[name] = php
		}
	}
}

// MinimumPHP returns the lowest PHP release a require.php constraint admits, searched over the
// known PHP lines, or "" when none is found or the constraint cannot be read.
func MinimumPHP(constraint string) string {
	return declaredPHPFloor(constraint)
}

func declaredPHPFloor(constraint string) string {
	if strings.TrimSpace(constraint) == "" {
		return ""
	}
	for _, line := range phpLines {
		for patch := 0; patch <= 40; patch++ {
			version := line + "." + strconv.Itoa(patch)
			if match, known := model.MatchComposerConstraint(version, constraint); !known {
				return ""
			} else if match {
				return version
			}
		}
	}
	return ""
}

// DeclaredPHP returns the PHP version a project binds without an override and where it came
// from: "platform" for a config.platform pin (the version "disabled" when the platform package
// is disabled) or "require" for the lowest release the root require.php admits.
func DeclaredPHP(manifest, lock []byte) (version, source string) {
	var input struct {
		Platform map[string]any `json:"platform-overrides"`
	}
	var root struct {
		Require map[string]string
		Config  struct{ Platform map[string]any }
	}
	if json.Unmarshal(lock, &input) != nil || json.Unmarshal(manifest, &root) != nil {
		return "", ""
	}
	for _, values := range []map[string]any{input.Platform, root.Config.Platform} {
		if pinned, ok := values["php"].(string); ok && model.IsComposerStable(pinned) {
			version, source = pinned, "platform"
		} else if values["php"] == false {
			version, source = "disabled", "platform"
		}
	}
	if version == "" {
		if floor := declaredPHPFloor(root.Require["php"]); floor != "" {
			return floor, "require"
		}
	}
	return version, source
}
