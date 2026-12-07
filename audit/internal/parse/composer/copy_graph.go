package composer

import (
	"encoding/json"
	"errors"
	"maps"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

type dependencyEntry struct {
	Name, Version             string
	Require, Provide, Replace map[string]string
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
func CopyGraph(manifest, lock []byte) (facts.Graph, error) {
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
	}
	var root struct {
		Require                    map[string]string
		RequireDev                 map[string]string `json:"require-dev"`
		Provide, Replace, Conflict map[string]string
		MinimumStability           string `json:"minimum-stability"`
		Config                     struct{ Platform map[string]any }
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
	for _, group := range []struct {
		scope   string
		entries []dependencyEntry
	}{{"prod", input.Prod}, {"dev", input.Dev}} {
		for _, entry := range group.entries {
			name := canonicalName(entry.Name)
			g.Nodes[name] = facts.Node{Location: name, Name: name, Version: entry.Version, Scope: group.scope, Public: publicComposerDist(entry),
				Ecosystem: "composer", Environment: g.environment}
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
