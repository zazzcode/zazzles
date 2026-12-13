package python

import (
	"maps"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

func (g *graphReader) addEdge(from, manifest string, d lockDependency, kind, group, workspace string) {
	edge := facts.Edge{From: from, Manifest: manifest, Name: model.PythonPackage(d.Name), Kind: kind,
		Group: group, Workspace: workspace, Marker: d.Marker, Range: d.Specifier}
	safe := model.SafePythonMarker(edge.Marker)
	if !safe {
		edge.Marker = ""
		edge.Reason = "marker_unbound"
	}
	if edge.Name == "" {
		edge.Reason = "dependency_selector_unknown"
	}
	active, known := model.PythonMarker(d.Marker, g.environment)
	markerState := markerSelection(active, known && safe)
	var excluded *facts.Edge
	if !known {
		edge.Reason = "marker_unbound"
	} else if !active && edge.Reason == "" {
		edge.Reason, edge.ExcludedBy = "marker_excluded", "captured-python-marker"
		if !g.projection {
			g.Edges = append(g.Edges, edge)
			return
		}
		prior := edge
		excluded = &prior
	}
	if len(d.Extra) > 0 || d.Unbound {
		edge.Reason = "extra_unbound"
	}
	selectorKnown := true
	if edge.Range != "" {
		if _, valid := model.MatchPythonSpecifier("1.0.0", edge.Range); !valid {
			edge.Range = ""
			edge.Reason = "dependency_selector_unknown"
			selectorKnown = false
		}
	}
	var variants []MarkerCandidate
	selected, count := "", 0
	for _, location := range g.byName[edge.Name] {
		entry := g.entries[location]
		if !matchesDependency(d, edge, entry, group) {
			continue
		}
		marker, unbound := variantMarker(entry, group)
		active, known := model.PythonMarker(marker, g.environment)
		if g.projection && selectorKnown && (d.Marker != "" || len(d.Extra) > 0 || marker != "" || unbound) {
			safe := model.SafePythonMarker(marker)
			if !safe {
				marker = ""
			}
			variants = append(variants, MarkerCandidate{Location: location, Predicate: marker,
				State: markerSelection(active, known && !unbound && safe)})
		}
		if unbound || !known {
			edge.Reason = "marker_unbound"
			continue
		}
		if active {
			selected, count = location, count+1
		}
	}
	switch {
	case excluded != nil:
		edge = *excluded
	case edge.Reason == "marker_unbound" || edge.Reason == "extra_unbound":
	case count == 1:
		edge.To = selected
		if edge.Range == "" {
			edge.Reason = "unavailable_range"
		}
	case count > 1:
		edge.Reason = "ambiguous_package_variant"
	default:
		edge.Reason = "unresolved_dependency"
	}
	g.Edges = append(g.Edges, edge)
	if g.projection && edge.Name != "" && (d.Marker != "" || len(d.Extra) > 0 || len(variants) > 0) {
		if (!selectorKnown || d.Unbound) && markerState != "excluded" {
			markerState = "unknown"
		}
		g.Markers = append(g.Markers, MarkerDependency{Edge: edge, RootWorkspace: workspaceLocation(g.entries[from]),
			State: markerState, Extras: len(d.Extra) > 0, Candidates: variants})
	}
}

func markerSelection(active, known bool) string {
	switch {
	case !known:
		return "unknown"
	case active:
		return "active"
	default:
		return "excluded"
	}
}

func matchesDependency(d lockDependency, edge facts.Edge, entry lockEntry, group string) bool {
	if d.Version != "" {
		if order, valid := model.ComparePythonVersions(d.Version, entry.Version); !valid || order != 0 {
			return false
		}
	}
	if d.Source != nil && (entry.Source == nil || *d.Source != *entry.Source) {
		return false
	}
	if len(entry.Groups) > 0 && group != "" && !slices.Contains(entry.Groups, group) {
		return false
	}
	if edge.Range != "" {
		if matched, known := model.MatchPythonSpecifier(entry.Version, edge.Range); known && !matched {
			return false
		}
	}
	return true
}

func variantMarker(entry lockEntry, group string) (string, bool) {
	var parts []string
	if entry.Marker != "" {
		parts = append(parts, "("+entry.Marker+")")
	}
	switch markers := entry.Markers.(type) {
	case string:
		parts = append(parts, "("+markers+")")
	case map[string]any:
		if value, ok := markers[group].(string); ok {
			parts = append(parts, "("+value+")")
		} else {
			return "", true
		}
	case nil:
	default:
		return "", true
	}
	if len(entry.ResolutionMarkers) > 0 {
		parts = append(parts, "(("+strings.Join(entry.ResolutionMarkers, ") or (")+"))")
	}
	return strings.Join(parts, " and "), false
}

func requirement(raw string) lockDependency {
	r, known := model.ParsePythonRequirement(raw)
	dep := lockDependency{Name: r.Name, Specifier: r.Specifier, Marker: r.Marker}
	if r.Extras {
		dep.Extra = []string{"unbound"}
	}
	if !known {
		dep.Specifier = ""
	}
	return dep
}

func lockedDependencies(entry lockEntry) []lockDependency {
	var out []lockDependency
	metadata := append(slices.Clone(entry.Metadata.Requires), entry.Requires...)
	switch deps := entry.Dependencies.(type) {
	case []any:
		for _, value := range deps {
			switch d := value.(type) {
			case string:
				out = append(out, requirement(d))
			case map[string]any:
				dep := lockDependency{}
				dep.Name, _ = d["name"].(string)
				dep.Version, _ = d["version"].(string)
				dep.Marker, _ = d["marker"].(string)
				dep.Specifier, _ = d["specifier"].(string)
				if len(d) > 0 && d["extra"] != nil {
					dep.Extra = []string{"unbound"}
				}
				if source, ok := d["source"].(map[string]any); ok {
					dep.Source = &lockSource{}
					dep.Source.Registry, _ = source["registry"].(string)
					dep.Source.URL, _ = source["url"].(string)
				}
				for _, declared := range metadata {
					if declared.Name == dep.Name && (declared.Marker == "" || declared.Marker == dep.Marker) {
						if dep.Specifier != "" && dep.Specifier != declared.Specifier {
							dep.Specifier = ""
							break
						}
						dep.Specifier = declared.Specifier
					}
				}
				out = append(out, dep)
			default:
				out = append(out, lockDependency{})
			}
		}
	case map[string]any:
		for _, name := range slices.Sorted(maps.Keys(deps)) {
			out = append(out, poetryDependencies(name, deps[name])...)
		}
	case nil:
	default:
		out = append(out, lockDependency{})
	}
	return out
}

func poetryDependencies(name string, value any) []lockDependency {
	dep := lockDependency{Name: name}
	switch d := value.(type) {
	case string:
		dep.Specifier = poetrySpecifier(d)
	case map[string]any:
		version, _ := d["version"].(string)
		dep.Specifier = poetrySpecifier(version)
		dep.Marker, _ = d["markers"].(string)
		dep.Unbound = d["python"] != nil || d["platform"] != nil || d["optional"] == true
		if d["extras"] != nil {
			dep.Extra = []string{"unbound"}
		}
		if d["source"] != nil || d["url"] != nil || d["git"] != nil || d["path"] != nil {
			dep.Specifier = ""
		}
	case []any:
		var out []lockDependency
		for _, variant := range d {
			out = append(out, poetryDependencies(name, variant)...)
		}
		return out
	}
	return []lockDependency{dep}
}

func poetrySpecifier(value string) string {
	if _, known := model.MatchPythonSpecifier("1.0.0", value); known {
		return value
	}
	if value == "*" {
		return value
	}
	if strings.HasPrefix(value, "^") || strings.HasPrefix(value, "~") {
		// Convert the supported Poetry sugar before using the PEP 440 matcher.
		base := value[1:]
		if digits := strings.Split(base, "."); model.StablePythonVersion(base) && len(digits) > 0 {
			if value[0] == '~' && len(digits) > 1 {
				return "~=" + base + ".0"
			}
			if value[0] == '^' && digits[0] != "0" || value[0] == '~' && len(digits) == 1 {
				return "~=" + digits[0] + ".0"
			}
		}
	}
	return ""
}
