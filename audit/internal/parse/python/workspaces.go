package python

import (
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

// OwnProjects returns name@version of the application's own projects in uv.lock, which are the root
// and its workspace members. complete is false when another local package has no version, because
// the graph leaves it out.
func OwnProjects(data []byte) (own map[string]bool, complete bool) {
	var lock lockInput
	own, complete = map[string]bool{}, true
	if toml.Unmarshal(data, &lock) != nil {
		return own, complete
	}
	members := map[string]bool{}
	for _, name := range lock.Manifest.Members {
		members[model.PythonPackage(name)] = true
	}
	for _, entry := range append(lock.Package, lock.Packages...) {
		if entry.Source == nil || entry.Source.Editable == "" && entry.Source.Virtual == "" {
			continue
		}
		if name := model.PythonPackage(entry.Name); members[name] || workspaceLocation(entry) == "." {
			own[name+"@"+entry.Version] = true
		} else if !model.IsPythonVersion(entry.Version) {
			complete = false
		}
	}
	return own, complete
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
