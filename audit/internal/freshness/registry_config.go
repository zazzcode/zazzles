package freshness

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/run"
	"gopkg.in/yaml.v3"
)

// PublicRegistryDefaults checks for routine npm/pnpm registry overrides before
// permitting package names to be sent to the public npm registry.
func PublicRegistryDefaults(project string) bool {
	for _, item := range os.Environ() {
		key, value, _ := strings.Cut(item, "=")
		key = strings.ToLower(key)
		if !strings.HasPrefix(key, "npm_config_") && !strings.HasPrefix(key, "pnpm_config_") {
			continue
		}
		if strings.HasSuffix(key, "userconfig") || strings.HasSuffix(key, "globalconfig") || strings.HasSuffix(key, "_prefix") ||
			strings.Contains(key, "registr") && (!strings.HasSuffix(key, "registry") || !explicitPublicRegistry(value)) {
			return false
		}
	}
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) {
		return false
	}
	pnpm, ok := run.PNPMConfigDir(home)
	if !ok || !filepath.IsAbs(pnpm) {
		return false
	}
	paths := []string{"/etc/npmrc", filepath.Join(home, ".npmrc"), filepath.Join(pnpm, "rc"),
		filepath.Join(pnpm, ".npmrc"), filepath.Join(pnpm, "config.yaml")}
	if npm, err := exec.LookPath("npm"); err == nil && filepath.IsAbs(npm) {
		paths = append(paths, filepath.Join(filepath.Dir(filepath.Dir(npm)), "etc", "npmrc"))
	}
	for dir := project; ; dir = filepath.Dir(dir) {
		paths = append(paths, filepath.Join(dir, ".npmrc"), filepath.Join(dir, "pnpm-workspace.yaml"))
		if dir == filepath.Dir(dir) {
			break
		}
	}
	for _, path := range paths {
		stat, err := os.Lstat(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil || !stat.Mode().IsRegular() || stat.Size() > 1024*1024 {
			return false
		}
		data, err := os.ReadFile(path)
		if err != nil || !registrySettingsArePublic(string(data), filepath.Ext(path) == ".yaml") {
			return false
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
