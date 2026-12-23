package python

import (
	"cmp"
	"encoding/json"
	"path"
	"slices"
	"strings"

	"github.com/pelletier/go-toml/v2"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// WorkspaceDeclarations lists bounded declarations named by an uv lock and
// its captured workspace policy. Paths always remain relative to the project.
func WorkspaceDeclarations(lock, root []byte) []string {
	var input lockInput
	if toml.Unmarshal(lock, &input) != nil || input.Version != 1 {
		return nil
	}
	manifest, ok := readDeclarations(root)
	if !ok || len(manifest.Tool.UV.Workspace.Members) == 0 {
		return nil
	}
	var files []string
	for _, entry := range input.Package {
		location := workspaceLocation(entry)
		if location == "" || location == "." || !memberMatch(location, manifest.Tool.UV.Workspace.Members) ||
			memberMatch(location, manifest.Tool.UV.Workspace.Exclude) {
			continue
		}
		if len(input.Manifest.Members) == 0 || slices.Contains(input.Manifest.Members, model.PythonPackage(entry.Name)) {
			files = append(files, path.Join(location, "pyproject.toml"))
		}
	}
	slices.Sort(files)
	sorted := slices.Compact(files)
	return sorted[:min(len(sorted), 128)]
}

// LockedEntries lists every entry of a Python input as written, whatever its marker, group or
// source. The application's own projects are the root and the workspace members of uv.lock.
func LockedEntries(input string, data []byte) (entries []model.LockedEntry, err error) {
	switch input {
	case "uv.lock", "poetry.lock", "pdm.lock", "pylock.toml":
		var lock lockInput
		var raw struct{ Package, Packages []map[string]any }
		if err = cmp.Or(toml.Unmarshal(data, &lock), toml.Unmarshal(data, &raw)); err != nil {
			return nil, err
		}
		fields := append(raw.Package, raw.Packages...)
		for i, entry := range append(lock.Package, lock.Packages...) {
			e := model.LockedEntry{Name: model.PythonPackage(entry.Name), Version: entry.Version, Grouped: len(entry.Groups) > 0}
			e.Own = entry.Source != nil && entry.Source.Editable+entry.Source.Virtual != "" &&
				(slices.Contains(lock.Manifest.Members, e.Name) || workspaceLocation(entry) == ".")
			// pdm.lock names another source than an index beside the version.
			for _, key := range []string{"git", "hg", "svn", "bzr", "url", "path"} {
				e.Elsewhere = e.Elsewhere || fields[i][key] != nil
			}
			entries = append(entries, e)
		}
	case "Pipfile.lock":
		var groups map[string]map[string]json.RawMessage
		if err = json.Unmarshal(data, &groups); err != nil {
			return nil, err
		}
		delete(groups, "_meta")
		for _, group := range groups {
			for name, raw := range group {
				var entry pipenvEntry
				_ = json.Unmarshal(raw, &entry)
				entries = append(entries, model.LockedEntry{Name: model.PythonPackage(name), Version: strings.TrimPrefix(entry.Version, "==")})
			}
		}
	default:
		for line := range strings.Lines(string(data)) {
			if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
				r, _ := model.ParsePythonRequirement(line)
				entries = append(entries, model.LockedEntry{Name: r.Name, Version: strings.TrimPrefix(r.Specifier, "==")})
			}
		}
	}
	return entries, nil
}

func workspaceLocation(entry lockEntry) string {
	if entry.Source == nil {
		return ""
	}
	for _, location := range []string{entry.Source.Editable, entry.Source.Virtual} {
		if location != "" && validWorkspacePath(location) && !strings.ContainsAny(location, "*?[") {
			return location
		}
	}
	return ""
}

func validWorkspacePath(value string) bool {
	return value != "" && len(value) <= 256 && path.Clean(value) == value && !path.IsAbs(value) &&
		value != ".." && !strings.HasPrefix(value, "../") && !strings.ContainsAny(value, "\\:@\x00\r\n") &&
		model.CleanText(value) == value
}

func memberMatch(location string, patterns []string) bool {
	for _, pattern := range patterns {
		if !validWorkspacePath(pattern) {
			continue
		}
		if matches, err := path.Match(pattern, location); err == nil && matches {
			return true
		}
	}
	return false
}

func (g *graphReader) addWorkspaces(lock lockInput, lockBytes, declaration []byte, workspace map[string][]byte) {
	expected := WorkspaceDeclarations(lockBytes, declaration)
	if len(expected) == 128 {
		g.gap("workspace_declarations_limit")
	}
	rootManifest, _ := readDeclarations(declaration)
	seen := map[string]bool{}
	for _, file := range expected {
		dir := path.Dir(file)
		member, ok := readDeclarations(workspace[file])
		if !ok || member.Project == nil {
			g.Edges = append(g.Edges, facts.Edge{Manifest: file, Workspace: dir, Reason: "manifest_missing"})
			continue
		}
		name := model.PythonPackage(member.Project.Name)
		matched := slices.ContainsFunc(lock.Package, func(entry lockEntry) bool {
			return model.PythonPackage(entry.Name) == name && workspaceLocation(entry) == dir
		})
		if !matched || seen[name] {
			g.Edges = append(g.Edges, facts.Edge{Manifest: file, Workspace: dir, Reason: "workspace_identity_unverified"})
			continue
		}
		seen[name] = true
		g.addRoots(member, file, dir)
	}
	if rootManifest.Project != nil {
		seen[model.PythonPackage(rootManifest.Project.Name)] = true
	}
	for _, name := range lock.Manifest.Members {
		if !seen[model.PythonPackage(name)] {
			g.gap("workspace_declarations_missing")
		}
	}
	if len(expected) == 0 && len(rootManifest.Tool.UV.Workspace.Members) > 0 && len(lock.Manifest.Members) == 0 {
		g.gap("workspace_declarations_missing")
	}
}
