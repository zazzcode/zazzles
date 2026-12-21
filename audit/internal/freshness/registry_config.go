package freshness

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/run"
	"github.com/zazzcode/zazzles/audit/internal/sysenv"
	"gopkg.in/yaml.v3"
)

// PublicRegistryDefaults checks an npm or pnpm project for routine registry overrides before
// permitting package names to be sent to the public npm registry. It reads the process
// environment.
func PublicRegistryDefaults(project string) bool {
	return PublicRegistryFor(sysenv.Vars{}, project, model.EcosystemNPM)
}

// PublicRegistryFor checks a Node project for routine registry overrides. npm's and pnpm's
// settings are read for every Node project. Yarn's are read only for a Yarn project: .yarnrc
// (registry, @scope:registry) and .yarnrc.yml (npmRegistryServer, npmScopes) in the project, its
// ancestors and the home directory, and any YARN_ variable that names a registry or another
// settings file. Anything that names another host, or cannot be read, is not public. vars is
// the environment it reads.
func PublicRegistryFor(vars sysenv.Vars, project, ecosystem string) bool {
	yarnProject := ecosystem == model.EcosystemYarn
	for _, item := range vars.Environ() {
		key, value, _ := strings.Cut(item, "=")
		key = strings.ToLower(key)
		if yarnProject && strings.HasPrefix(key, "yarn_") {
			if key == "yarn_rc_filename" || strings.Contains(key, "registr") && !yarnPublicRegistry(value) {
				return false
			}
			continue
		}
		if !strings.HasPrefix(key, "npm_config_") && !strings.HasPrefix(key, "pnpm_config_") {
			continue
		}
		if strings.HasSuffix(key, "userconfig") || strings.HasSuffix(key, "globalconfig") || strings.HasSuffix(key, "_prefix") ||
			strings.Contains(key, "registr") && (!strings.HasSuffix(key, "registry") || !explicitPublicRegistry(value)) {
			return false
		}
	}
	home, err := vars.HomeDir()
	if err != nil || !filepath.IsAbs(home) {
		return false
	}
	pnpm, ok := run.PNPMConfigDir(vars, home)
	if !ok || !filepath.IsAbs(pnpm) {
		return false
	}
	paths := []string{"/etc/npmrc", filepath.Join(home, ".npmrc"), filepath.Join(pnpm, "rc"),
		filepath.Join(pnpm, ".npmrc"), filepath.Join(pnpm, "config.yaml")}
	if npm, err := vars.LookPath("npm"); err == nil && filepath.IsAbs(npm) {
		paths = append(paths, filepath.Join(filepath.Dir(filepath.Dir(npm)), "etc", "npmrc"))
	}
	var yarn []string
	if yarnProject {
		yarn = YarnSettingsFiles(home, project)
	}
	for dir := project; ; dir = filepath.Dir(dir) {
		paths = append(paths, filepath.Join(dir, ".npmrc"), filepath.Join(dir, "pnpm-workspace.yaml"))
		if dir == filepath.Dir(dir) {
			break
		}
	}
	read := func(path string) (string, bool, bool) {
		stat, err := os.Lstat(path)
		if errors.Is(err, os.ErrNotExist) {
			return "", false, true
		}
		if err != nil || !stat.Mode().IsRegular() || stat.Size() > 1024*1024 {
			return "", true, false
		}
		data, err := os.ReadFile(path)
		return string(data), true, err == nil
	}
	for _, path := range paths {
		data, present, ok := read(path)
		if !ok || present && !registrySettingsArePublic(data, filepath.Ext(path) == ".yaml") {
			return false
		}
	}
	for _, path := range yarn {
		data, present, ok := read(path)
		if !ok || present && !yarnSettingsArePublic(data, filepath.Ext(path) == ".yml") {
			return false
		}
	}
	return true
}

// YarnSettingsFiles lists the files Yarn reads its settings from, farthest first: .yarnrc and
// .yarnrc.yml in the home directory, then in each directory from the filesystem root down to the
// project. A nearer file's value wins.
func YarnSettingsFiles(home, project string) []string {
	var dirs []string
	for dir := project; ; dir = filepath.Dir(dir) {
		dirs = append(dirs, dir)
		if dir == filepath.Dir(dir) {
			break
		}
	}
	out := []string{filepath.Join(home, ".yarnrc"), filepath.Join(home, ".yarnrc.yml")}
	for _, dir := range slices.Backward(dirs) {
		out = append(out, filepath.Join(dir, ".yarnrc"), filepath.Join(dir, ".yarnrc.yml"))
	}
	return out
}

// yarnPublicRegistry accepts the public registry under either name Yarn uses for it.
func yarnPublicRegistry(value string) bool {
	value = strings.TrimSuffix(strings.Trim(strings.TrimSpace(value), "\"'"), "/")
	return value == strings.TrimSuffix(registry, "/") || value == "https://registry.yarnpkg.com"
}

// yarnSettingsArePublic checks a .yarnrc (v1: `key value` lines, either part quoted) or a
// .yarnrc.yml (Berry: npmRegistryServer at the top level or under npmScopes). Every setting whose
// name mentions a registry must name the public one.
func yarnSettingsArePublic(data string, yamlFormat bool) bool {
	if yamlFormat {
		var document yaml.Node
		return yaml.Unmarshal([]byte(data), &document) == nil && yarnYAMLIsPublic(&document)
	}
	for _, raw := range run.ConfigLines([]byte(data)) {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value := line, ""
		if strings.HasPrefix(line, "\"") {
			if end := strings.Index(line[1:], "\""); end >= 0 {
				key, value = line[:end+2], line[end+2:]
			}
		} else if i := strings.IndexAny(line, " \t"); i >= 0 {
			key, value = line[:i], line[i:]
		}
		key = strings.ToLower(strings.TrimLeft(strings.Trim(key, "\"'"), "-"))
		if strings.Contains(key, "registr") &&
			(!(key == "registry" || strings.HasSuffix(key, ":registry")) || !yarnPublicRegistry(value)) {
			return false
		}
	}
	return true
}

func yarnYAMLIsPublic(node *yaml.Node) bool {
	switch node.Kind {
	case yaml.AliasNode:
		return false
	case yaml.MappingNode:
		for i := 0; i < len(node.Content); i += 2 {
			key, value := node.Content[i], node.Content[i+1]
			name := strings.ToLower(key.Value)
			if strings.Contains(name, "registr") &&
				(name != "npmregistryserver" || value.Kind != yaml.ScalarNode || !yarnPublicRegistry(value.Value)) {
				return false
			}
			if !yarnYAMLIsPublic(value) {
				return false
			}
		}
	default:
		for _, child := range node.Content {
			if !yarnYAMLIsPublic(child) {
				return false
			}
		}
	}
	return true
}

func explicitPublicRegistry(value string) bool {
	value = strings.Trim(strings.TrimSpace(value), "\"'")
	return strings.TrimSuffix(value, "/") == strings.TrimSuffix(registry, "/")
}

func registrySettingsArePublic(data string, yamlFormat bool) bool {
	if yamlFormat {
		var document yaml.Node
		return yaml.Unmarshal([]byte(data), &document) == nil && yamlRegistryIsPublic(&document)
	}
	for _, raw := range run.ConfigLines([]byte(data)) {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		key, value, hasValue := strings.Cut(line, "=")
		key = strings.ToLower(strings.Trim(strings.TrimSpace(key), "\"'"))
		if strings.Contains(key, "registr") &&
			(!hasValue || !(key == "registry" || strings.HasSuffix(key, ":registry")) || !explicitPublicRegistry(value)) {
			return false
		}
	}
	return true
}

func yamlRegistryIsPublic(node *yaml.Node) bool {
	switch node.Kind {
	case yaml.AliasNode:
		return false
	case yaml.MappingNode:
		for i := 0; i < len(node.Content); i += 2 {
			key, value := node.Content[i], node.Content[i+1]
			name := strings.ToLower(key.Value)
			if strings.Contains(name, "registr") &&
				(name != "registry" || value.Kind != yaml.ScalarNode || !explicitPublicRegistry(value.Value)) {
				return false
			}
			if !yamlRegistryIsPublic(value) {
				return false
			}
		}
	default:
		for _, child := range node.Content {
			if !yamlRegistryIsPublic(child) {
				return false
			}
		}
	}
	return true
}
