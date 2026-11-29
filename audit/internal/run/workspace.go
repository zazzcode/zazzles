package run

import (
	"bufio"
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

func workspaceMembers(root string, d *directory, order []string, manager string) ([]string, bool) {
	switch manager {
	case "npm":
		patterns, ok := npmPatterns(d.manifest.Workspaces)
		if !ok {
			return []string{"."}, false
		}
		return matchMembers(d.relative, patterns, order)
	case "pnpm":
		if d.regular("pnpm-lock.yaml") {
			members, ok := pnpmImporters(filepath.Join(root, d.relative, "pnpm-lock.yaml"))
			if !ok && d.files["pnpm-workspace.yaml"] == nil && members == nil {
				// Historical standalone lockfiles have no importers mapping.
				return []string{"."}, true
			}
			return members, ok
		}
		if d.regular("pnpm-workspace.yaml") {
			return pnpmManifestMembers(filepath.Join(root, d.relative, "pnpm-workspace.yaml"), d.relative, order)
		}
	}
	return []string{"."}, true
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

func pnpmImporters(filename string) ([]string, bool) {
	f, err := os.Open(filename)
	if err != nil {
		return []string{"."}, false
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	var members []string
	seenRoot := false
	for scanner.Scan() {
		line := strings.TrimRight(scanner.Text(), " \t\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		if members == nil {
			if line == "importers:" {
				members = []string{"."}
			} else if strings.HasPrefix(line, "importers:") {
				return []string{"."}, false
			}
			continue
		}
		if line[0] != ' ' {
			break
		}
		if !strings.HasPrefix(line, "  ") || len(line) < 3 {
			return []string{"."}, false
		}
		if line[2] == ' ' {
			continue
		}
		key := strings.TrimSpace(strings.TrimSuffix(strings.TrimSuffix(line[2:], " {}"), ":"))
		if len(key) == len(line)-2 || !safeMember(yamlScalar(key)) {
			return []string{"."}, false
		}
		if key = yamlScalar(key); key != "." {
			members = append(members, key)
		} else {
			seenRoot = true
		}
	}
	if scanner.Err() != nil {
		return []string{"."}, false
	}
	if members == nil {
		return nil, false
	}
	slices.Sort(members[1:])
	return slices.Compact(members), seenRoot
}

func pnpmManifestMembers(filename, root string, order []string) ([]string, bool) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return []string{"."}, false
	}
	var patterns []string
	inPackages := false
	for line := range strings.SplitSeq(string(data), "\n") {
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
