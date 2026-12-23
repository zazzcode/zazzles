package python

import (
	"maps"
	"slices"
	"strings"

	"github.com/pelletier/go-toml/v2"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

type declarations struct {
	Project *struct {
		Name           string
		Dependencies   []string
		Optional       map[string][]string `toml:"optional-dependencies"`
		RequiresPython string              `toml:"requires-python"`
	}
	Groups map[string][]any `toml:"dependency-groups"`
	Tool   struct {
		UV struct {
			Environments []string
			Dev          []string `toml:"dev-dependencies"`
			Sources      map[string]any
			Index        []any
			Workspace    struct{ Members, Exclude []string }
			Constraints  []string `toml:"constraint-dependencies"`
			Overrides    []string `toml:"override-dependencies"`
			Conflicts    []any
		}
		Poetry *struct {
			Dependencies map[string]any
			Dev          map[string]any `toml:"dev-dependencies"`
			Group        map[string]struct{ Dependencies map[string]any }
			Source       []any
		}
		PDM struct {
			Source []any
			Dev    map[string][]string `toml:"dev-dependencies"`
		}
	}
}

func readDeclarations(data []byte) (declarations, bool) {
	var result declarations
	if len(data) == 0 || toml.Unmarshal(data, &result) != nil {
		return result, false
	}
	return result, result.Project != nil || result.Tool.Poetry != nil || len(result.Tool.UV.Workspace.Members) > 0
}

func (m declarations) publicDefaults() bool {
	return len(m.Tool.UV.Index) == 0 && len(m.Tool.UV.Sources) == 0 && len(m.Tool.PDM.Source) == 0 &&
		(m.Tool.Poetry == nil || len(m.Tool.Poetry.Source) == 0)
}

// uvIndexes are uv's index settings other than its index tables.
type uvIndexes struct {
	URL       any `toml:"index-url"`
	Extra     any `toml:"extra-index-url"`
	FindLinks any `toml:"find-links"`
	NoIndex   any `toml:"no-index"`
}

func (u uvIndexes) public() bool {
	address, _ := u.URL.(string)
	return (u.URL == nil || publicIndex(address)) && u.Extra == nil && u.FindLinks == nil && u.NoIndex == nil
}

// PublicIndexOnly reports whether a pyproject.toml names no package index or source other than the
// public index. A file that cannot be read is no proof.
func PublicIndexOnly(data []byte) bool {
	var result declarations
	var settings struct {
		Tool struct {
			UV struct {
				uvIndexes
				Pip uvIndexes
			}
			PipTools map[string]any `toml:"pip-tools"`
		}
	}
	if toml.Unmarshal(data, &result) != nil {
		return false
	}
	result.Tool.UV.Index = slices.DeleteFunc(result.Tool.UV.Index, publicSource)
	result.Tool.PDM.Source = slices.DeleteFunc(result.Tool.PDM.Source, publicSource)
	if poetry := result.Tool.Poetry; poetry != nil {
		poetry.Source = slices.DeleteFunc(poetry.Source, publicSource)
	}
	return result.publicDefaults() &&
		toml.Unmarshal(data, &settings) == nil && settings.Tool.UV.public() && settings.Tool.UV.Pip.public() &&
		publicPipTools(settings.Tool.PipTools)
}

// publicSource reports whether an index or source table has the address of the public index.
func publicSource(entry any) bool {
	table, _ := entry.(map[string]any)
	address, _ := table["url"].(string)
	return publicIndex(address)
}

// publicPipTools reports whether the settings of pip-tools name no index but the public one. Names
// can be written as flags, in capitals or with underscores. Arguments for pip are not read, so they
// can hold an index.
func publicPipTools(settings map[string]any) bool {
	for key, value := range settings {
		switch strings.ToLower(strings.ReplaceAll(strings.TrimLeft(key, "-"), "_", "-")) {
		case "index-url":
			if address, _ := value.(string); !publicIndex(address) {
				return false
			}
		case "extra-index-url", "find-links", "no-index", "pip-args":
			return false
		case "compile", "sync":
			if table, _ := value.(map[string]any); !publicPipTools(table) {
				return false
			}
		}
	}
	return true
}

func (g *graphReader) addRoots(m declarations, file, workspace string) {
	primary := "default"
	if g.input == "poetry.lock" {
		primary = "main"
	}
	add := func(lines []string, kind, group string) {
		for _, line := range lines {
			g.addEdge("", file, requirement(line), kind, group, workspace)
		}
	}
	if m.Project != nil {
		if g.Projects == nil {
			g.Projects = make(map[string]string)
		}
		g.Projects[file] = model.PythonPackage(m.Project.Name)
		add(m.Project.Dependencies, "prod", primary)
		for _, group := range slices.Sorted(maps.Keys(m.Project.Optional)) {
			for _, raw := range m.Project.Optional[group] {
				declared := requirement(raw)
				declared.Unbound = true
				g.addEdge("", file, declared, "optional", group, workspace)
			}
		}
	}
	for _, group := range slices.Sorted(maps.Keys(m.Groups)) {
		for _, declared := range m.Groups[group] {
			if raw, ok := declared.(string); ok {
				add([]string{raw}, "dev", group)
			} else {
				g.gap("group_binding_unknown")
			}
		}
	}
	if g.input == "uv.lock" {
		add(m.Tool.UV.Dev, "dev", "dev")
		if len(m.Tool.UV.Constraints) > 0 || len(m.Tool.UV.Overrides) > 0 {
			g.gap("overrides_incompletely_captured")
		}
		if len(m.Tool.UV.Conflicts) > 0 {
			g.gap("declarations_unavailable")
		}
	}
	if g.input == "poetry.lock" && m.Tool.Poetry != nil {
		p := m.Tool.Poetry
		addPoetry := func(deps map[string]any, kind, group string) {
			for _, name := range slices.Sorted(maps.Keys(deps)) {
				if name == "python" || kind == "prod" && m.Project != nil && len(m.Project.Dependencies) > 0 {
					continue
				}
				for _, declared := range poetryDependencies(name, deps[name]) {
					g.addEdge("", file, declared, kind, group, workspace)
				}
			}
		}
		addPoetry(p.Dependencies, "prod", "main")
		addPoetry(p.Dev, "dev", "dev")
		for _, group := range slices.Sorted(maps.Keys(p.Group)) {
			addPoetry(p.Group[group].Dependencies, "dev", group)
		}
	}
	if g.input == "pdm.lock" {
		for _, group := range slices.Sorted(maps.Keys(m.Tool.PDM.Dev)) {
			add(m.Tool.PDM.Dev[group], "dev", group)
		}
	}
}

// SanitizeDeclarations captures only static declaration tables consumed by the
// adapter. Source overrides keep their presence without recording credentials.
func SanitizeDeclarations(data []byte) ([]byte, bool) {
	var root map[string]any
	if toml.Unmarshal(data, &root) != nil {
		return nil, false
	}
	safe := map[string]any{}
	copyTable := func(src map[string]any, keys ...string) map[string]any {
		dst := map[string]any{}
		for _, key := range keys {
			if value, ok := src[key]; ok {
				dst[key] = safeDeclaration(value)
			}
		}
		return dst
	}
	if project, ok := root["project"].(map[string]any); ok {
		safe["project"] = copyTable(project, "name", "dependencies", "optional-dependencies", "requires-python")
	}
	if groups, ok := root["dependency-groups"]; ok {
		safe["dependency-groups"] = safeDeclaration(groups)
	}
	if tool, ok := root["tool"].(map[string]any); ok {
		tables := map[string]any{}
		if uv, ok := tool["uv"].(map[string]any); ok {
			values := copyTable(uv, "environments", "dev-dependencies", "sources", "index", "constraint-dependencies", "override-dependencies", "conflicts")
			if workspace, ok := uv["workspace"].(map[string]any); ok {
				config := map[string]any{}
				for _, key := range []string{"members", "exclude"} {
					if patterns, ok := workspace[key].([]any); ok {
						paths := []string{}
						for _, pattern := range patterns {
							if name, ok := pattern.(string); ok && validWorkspacePath(name) {
								paths = append(paths, name)
							}
						}
						config[key] = paths
					}
				}
				values["workspace"] = config
			}
			tables["uv"] = values
		}
		if poetry, ok := tool["poetry"].(map[string]any); ok {
			tables["poetry"] = copyTable(poetry, "dependencies", "dev-dependencies", "group", "source")
		}
		if pdm, ok := tool["pdm"].(map[string]any); ok {
			tables["pdm"] = copyTable(pdm, "dev-dependencies", "source")
		}
		if len(tables) > 0 {
			safe["tool"] = tables
		}
	}
	out, err := toml.Marshal(safe)
	_, ok := readDeclarations(out)
	return out, ok && err == nil
}

func safeDeclaration(value any) any {
	switch v := value.(type) {
	case string:
		if v == "unavailable/invalid" || strings.HasSuffix(v, " @ unavailable") {
			return v
		}
		if len(v) > 512 || strings.ContainsAny(v, "\\\r\n\x00/@:") {
			if name, _, ok := strings.Cut(v, " @ "); ok && model.PythonPackage(strings.TrimSpace(name)) != "" {
				return strings.TrimSpace(name) + " @ unavailable"
			}
			return "unavailable/invalid"
		}
		return v
	case []any:
		out := make([]any, len(v))
		for i, entry := range v {
			out[i] = safeDeclaration(entry)
		}
		return out
	case map[string]any:
		out := map[string]any{}
		for key, entry := range v {
			if len(key) > 128 || strings.ContainsAny(key, "\\\r\n\x00/@:") {
				key = "unavailable"
			}
			out[key] = safeDeclaration(entry)
		}
		return out
	case bool:
		return v
	default:
		return "unavailable"
	}
}
