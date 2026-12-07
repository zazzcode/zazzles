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
	if !model.SafePythonMarker(edge.Marker) {
		edge.Marker = ""
		edge.Reason = "marker_unbound"
	}
	if edge.Name == "" {
		edge.Reason = "dependency_selector_unknown"
	}
	if active, known := model.PythonMarker(d.Marker, g.environment); !known {
		edge.Reason = "marker_unbound"
	} else if !active && edge.Reason == "" {
		edge.Reason, edge.ExcludedBy = "marker_excluded", "captured-python-marker"
		g.Edges = append(g.Edges, edge)
		return
	}
	if len(d.Extra) > 0 {
		edge.Reason = "extra_unbound"
	}
	if edge.Range != "" {
		if _, valid := model.MatchPythonSpecifier("1.0.0", edge.Range); !valid {
			edge.Range = ""
			edge.Reason = "dependency_selector_unknown"
		}
	}
	var candidates []string
	for _, location := range g.byName[edge.Name] {
		entry := g.entries[location]
		if d.Version != "" {
			if order, valid := model.ComparePythonVersions(d.Version, entry.Version); !valid || order != 0 {
				continue
			}
		}
		if d.Source != nil && (entry.Source == nil || *d.Source != *entry.Source) {
			continue
		}
		if len(entry.Groups) > 0 && group != "" && !slices.Contains(entry.Groups, group) {
			continue
		}
		if edge.Range != "" {
			if matched, known := model.MatchPythonSpecifier(entry.Version, edge.Range); known && !matched {
				continue
			}
		}
		marker, unbound := variantMarker(entry, group)
		active, known := model.PythonMarker(marker, g.environment)
		if unbound || !known {
			edge.Reason = "marker_unbound"
			continue
		}
		if !active {
			continue
		}
		candidates = append(candidates, location)
	}
	switch {
	case edge.Reason == "marker_unbound" || edge.Reason == "extra_unbound":
	case len(candidates) == 1:
		edge.To = candidates[0]
		if edge.Range == "" {
			edge.Reason = "unavailable_range"
		}
	case len(candidates) > 1:
		edge.Reason = "ambiguous_package_variant"
	default:
		edge.Reason = "unresolved_dependency"
	}
	g.Edges = append(g.Edges, edge)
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
		if d["python"] != nil || d["platform"] != nil || d["optional"] == true || d["extras"] != nil {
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
