package run

import (
	"encoding/json"
	"errors"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/parse/pnpm"
)

var errWorkspaceMembership = errors.New("workspace membership could not be established")

func workspaceMembers(root string, d *directory, order []string, manager string) ([]string, error) {
	var members []string
	var valid bool
	switch manager {
	case "npm":
		patterns, ok := npmPatterns(d.manifest.Workspaces)
		if !ok {
			return nil, errWorkspaceMembership
		}
		members, valid = matchMembers(d.relative, patterns, order)
	case "pnpm":
		if d.regular("pnpm-lock.yaml") {
			members, err := pnpmImporters(filepath.Join(root, d.relative, "pnpm-lock.yaml"))
			if err != nil {
				return nil, err
			}
			if len(members) == 0 {
				if d.files["pnpm-workspace.yaml"] != nil {
					return nil, errWorkspaceMembership
				}
				return []string{"."}, nil
			}
			return members, nil
		}
		if d.regular("pnpm-workspace.yaml") {
			members, valid = pnpmManifestMembers(filepath.Join(root, d.relative, "pnpm-workspace.yaml"), d.relative, order)
		} else {
			return []string{"."}, nil
		}
	default:
		return []string{"."}, nil
	}
	if !valid {
		return nil, errWorkspaceMembership
	}
	return members, nil
}

func npmPatterns(raw json.RawMessage) ([]string, bool) {
	if raw == nil {
		return nil, true
	}
	var patterns []string
	if json.Unmarshal(raw, &patterns) == nil && patterns != nil {
		return patterns, true
	}
	var wrapper struct{ Packages []string }
	if json.Unmarshal(raw, &wrapper) == nil && wrapper.Packages != nil {
		return wrapper.Packages, true
	}
	return nil, false
}

func pnpmImporters(filename string) ([]string, error) {
	data, err := ReadRegular(filename)
	if err != nil {
		return nil, errWorkspaceMembership
	}
	docs, err := pnpm.SelectLockDocuments(data)
	if err != nil {
		return nil, err
	}
	members, err := docs.Importers()
	if err != nil || len(members) == 0 {
		return members, err
	}
	result := []string{"."}
	hasRoot := false
	for _, member := range members {
		if !safeMember(member) {
			return nil, errWorkspaceMembership
		}
		if member == "." {
			hasRoot = true
		} else {
			result = append(result, member)
		}
	}
	if !hasRoot {
		return nil, errWorkspaceMembership
	}
	return result, nil
}

func pnpmManifestMembers(filename, root string, order []string) ([]string, bool) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return []string{"."}, false
	}
	var patterns []string
	inPackages := false
	for _, line := range ConfigLines(data) {
		value := strings.TrimSpace(line)
		switch {
		case value == "" || strings.HasPrefix(value, "#"):
			continue
		case line == "packages:":
			inPackages = true
		case inPackages && strings.HasPrefix(value, "- "):
			patterns = append(patterns, yamlScalar(strings.TrimSpace(value[2:])))
		case inPackages:
			if line[0] == ' ' {
				return []string{"."}, false
			}
			inPackages = false
		case strings.HasPrefix(line, "packages:") && strings.TrimSpace(line[len("packages:"):]) != "[]":
			return []string{"."}, false
		}
	}
	return matchMembers(root, patterns, order)
}

func yamlScalar(s string) string {
	if len(s) >= 2 && s[0] == '\'' && s[len(s)-1] == '\'' {
		return strings.ReplaceAll(s[1:len(s)-1], "''", "'")
	}
	if strings.HasPrefix(s, "\"") {
		s, _ = strconv.Unquote(s)
	}
	return s
}

func safeMember(s string) bool {
	return s != "" && !path.IsAbs(s) && path.Clean(s) == s && s != ".." && !strings.HasPrefix(s, "../") &&
		!strings.ContainsAny(s, "\\:\x00\n\r")
}

func matchMembers(root string, patterns, order []string) ([]string, bool) {
	for _, pattern := range patterns {
		p := strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(pattern, "!"), "./"), "/")
		if !safeMember(p) || strings.ContainsAny(p, "[]{}()!#") {
			return []string{"."}, false
		}
		for part := range strings.SplitSeq(p, "/") {
			if strings.Contains(part, "**") && part != "**" {
				return []string{"."}, false
			}
		}
	}
	members := []string{"."}
	for _, dir := range order {
		if root != "." && !strings.HasPrefix(dir, root+"/") || dir == root {
			continue
		}
		rel := dir
		if root != "." {
			rel = strings.TrimPrefix(dir, root+"/")
		}
		matched := false
		for _, raw := range patterns {
			p := strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(raw, "!"), "./"), "/")
			if matchGlob(strings.Split(p, "/"), strings.Split(rel, "/")) {
				matched = !strings.HasPrefix(raw, "!")
			}
		}
		if matched {
			members = append(members, rel)
		}
	}
	return members, true
}

func matchGlob(pattern, filename []string) bool {
	if len(pattern) == 0 {
		return len(filename) == 0
	}
	if pattern[0] == "**" {
		for start := 0; start <= len(filename); start++ {
			if matchGlob(pattern[1:], filename[start:]) {
				return true
			}
		}
		return false
	}
	if len(filename) == 0 {
		return false
	}
	matched, _ := path.Match(pattern[0], filename[0])
	return matched && matchGlob(pattern[1:], filename[1:])
}
