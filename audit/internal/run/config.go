package run

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
)

var approvedRC = []string{"registry", "strict-ssl", "always-auth", "fetch-retries", "fetch-timeout",
	"fetch-retry-mintimeout", "fetch-retry-maxtimeout", "fetch-retry-factor", "audit-level", "save-exact"}

var workspaceKey = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]*:`)
var registryVersion = regexp.MustCompile(`^[0-9xXvV~^<>=*|. +\-a-zA-Z]+$`)

const unsupportedConfig = "unsupported package-manager configuration; audit scope and read-only execution could not be verified"

// releaseAgeScopeReason starts with its code, so the project's reason names it.
const releaseAgeScopeReason = ReleaseAgeScopeUnsupported + ": a minimum release age is read only from the audited repository's own .npmrc or pnpm-workspace.yaml"

// Verdicts of a configuration check.
const (
	configSafe = iota
	configUnsafe
	// configReleaseAgeScope is a release-age key in a file outside the supported locations.
	configReleaseAgeScope
)

func validatedConfig(name, dir, target, searchPath string) ([]string, bool, string) {
	switch projectConfig(name, dir, target) {
	case configUnsafe:
		return nil, false, unsupportedConfig
	case configReleaseAgeScope:
		return nil, false, releaseAgeScopeReason
	}
	env := make([]string, 0, len(os.Environ())+15)
	for _, item := range os.Environ() {
		key, _, _ := strings.Cut(item, "=")
		upper := strings.ToUpper(key)
		if strings.HasPrefix(upper, "NPM_CONFIG_") || strings.HasPrefix(upper, "PNPM_CONFIG_") {
			_, setting, _ := strings.Cut(strings.ToLower(key), "_config_")
			if slices.Contains(approvedRC, strings.ReplaceAll(setting, "_", "-")) && setting != "audit_level" {
				env = append(env, item)
			}
			continue
		}
		if strings.HasPrefix(upper, "COREPACK_") || strings.HasPrefix(upper, "DYLD_") ||
			strings.HasPrefix(upper, "LD_") || slices.Contains([]string{"PATH", "NODE_PATH", "NODE_OPTIONS",
			"NODE_ENV", "NVD_API_KEY", "FORCE_COLOR", "CLICOLOR_FORCE", "PNPM_WORKSPACE_DIR", "PNPM_PACKAGE_MANAGEMENT_CMD", "PNPM_SCRIPT_SRC_DIR", "BASH_ENV", "ENV"}, upper) {
			continue
		}
		env = append(env, item)
	}
	env = append(env, "PATH="+searchPath, "COREPACK_ENABLE_NETWORK=0", "COREPACK_ENABLE_DOWNLOAD_PROMPT=0",
		"COREPACK_ENV_FILE=0", "COREPACK_DEFAULT_TO_LATEST=0", "COREPACK_ENABLE_AUTO_PIN=0",
		"npm_config_ignore_scripts=true", "npm_config_audit_level=info", "NO_COLOR=1", "npm_config_color=false")
	if name == "npm" {
		home, err := os.UserHomeDir()
		if err != nil || !filepath.IsAbs(home) {
			return nil, false, "npm user configuration directory could not be verified"
		}
		user := filepath.Join(home, ".npmrc")
		data, ok := optionalConfig(user)
		verdict := checkRC(data, nil)
		if ok && verdict == configReleaseAgeScope {
			return nil, false, releaseAgeScopeReason
		}
		if !ok || verdict != configSafe {
			return nil, false, "unsupported npm user configuration"
		}
		env = append(env, "npm_config_userconfig="+user, "npm_config_globalconfig="+os.DevNull,
			"npm_config_package_lock=true", "npm_config_update_notifier=false")
	} else {
		env = append(env, "pnpm_config_dev=false", "pnpm_config_production=false", "pnpm_config_optional=true",
			"pnpm_config_audit_level=info", "pnpm_config_ignore_pnpmfile=true", "pnpm_config_pm_on_fail=error",
			"pnpm_config_manage_package_manager_versions=false", "npm_config_manage_package_manager_versions=false",
			"pnpm_config_color=false")
		if target != "" {
			env = append(env, "NPM_CONFIG_WORKSPACE_DIR="+dir)
		}
	}
	return env, canGenerate(dir), ""
}

func safeProjectConfig(name, dir, target string) bool {
	return projectConfig(name, dir, target) == configSafe
}

// projectConfig checks the configuration a package manager reads for a project. A release-age
// key is admitted with a valid value in the supported locations (release_age.go): the project
// directory and its ancestors inside the target. In any other file the gate reads it fails
// with configReleaseAgeScope.
func projectConfig(name, dir, target string) int {
	scope := false
	if name == "pnpm" {
		switch safePNPMConfig() {
		case configUnsafe:
			return configUnsafe
		case configReleaseAgeScope:
			scope = true
		}
	}
	for current := dir; ; current = filepath.Dir(current) {
		inside := target != "" && within(target, current)
		var setting *ReleaseAgeSetting
		if inside {
			setting = releaseAgeSetting(name, ".npmrc")
		}
		rc, ok := optionalConfig(filepath.Join(current, ".npmrc"))
		verdict := checkRC(rc, setting)
		if !ok || verdict == configUnsafe {
			return configUnsafe
		}
		scope = scope || verdict == configReleaseAgeScope
		if current != dir && target != "" {
			if !ordinaryAncestor(current, dir, name) {
				return configUnsafe
			}
			if inside && name == "pnpm" && !validAncestorWorkspace(current) {
				return configUnsafe
			}
		}
		if current == filepath.Dir(current) {
			break
		}
	}
	if scope {
		return configReleaseAgeScope
	}
	if target == "" {
		return configSafe
	}
	if name == "npm" {
		if _, err := os.Lstat(filepath.Join(dir, "npm-shrinkwrap.json")); !errors.Is(err, os.ErrNotExist) {
			return configUnsafe
		}
	} else {
		workspace, ok := optionalConfig(filepath.Join(dir, "pnpm-workspace.yaml"))
		if !ok || !safeProjectWorkspaceSettings(workspace) {
			return configUnsafe
		}
	}
	files := []string{"package.json"}
	if name == "pnpm" {
		files = append(files, "package.json5", "package.yaml")
	}
	for _, file := range files {
		data, ok := optionalConfig(filepath.Join(dir, file))
		if !ok || string(data) != "" && (file != "package.json" || !safeManifest(data)) {
			return configUnsafe
		}
	}
	return configSafe
}

// validAncestorWorkspace validates the release-age key of a pnpm-workspace.yaml in an ancestor
// inside the target, the one setting the reader takes from it.
func validAncestorWorkspace(dir string) bool {
	data, ok := optionalConfig(filepath.Join(dir, "pnpm-workspace.yaml"))
	if !ok {
		return false
	}
	setting := releaseAgeSetting("pnpm", "pnpm-workspace.yaml")
	value, found, readable := ReleaseAgeValue(setting.File, data, setting.Key)
	if !readable {
		return false
	}
	_, valid := ParseReleaseAge(value, setting.Unit)
	return !found || valid
}

func safeManifest(data []byte) bool {
	var m struct {
		Pin        string                     `json:"packageManager"`
		DevEngines map[string]json.RawMessage `json:"devEngines"`
		Engines    map[string]json.RawMessage `json:"engines"`
		PNPM       json.RawMessage            `json:"pnpm"`
	}
	return json.Unmarshal(data, &m) == nil && (m.Pin == "" || exactPin.MatchString(m.Pin)) &&
		m.DevEngines["packageManager"] == nil && m.DevEngines["runtime"] == nil &&
		m.Engines["runtime"] == nil && (m.PNPM == nil || safePNPMManifestSettings(m.PNPM))
}

// safePNPMManifestSettings accepts a package.json pnpm object that holds only overrides, the
// key the digest's override commands write: a flat object of plain selectors and versions.
func safePNPMManifestSettings(raw json.RawMessage) bool {
	var settings map[string]json.RawMessage
	if json.Unmarshal(raw, &settings) != nil {
		return false
	}
	for key, value := range settings {
		if key != "overrides" {
			return false
		}
		var overrides map[string]string
		if json.Unmarshal(value, &overrides) != nil {
			return false
		}
		for selector, version := range overrides {
			if !safeOverrideSelector(selector) || !safeOverrideValue(version) {
				return false
			}
		}
	}
	return true
}

// safeOverrideSelector accepts a package name, name@range or parent>name.
func safeOverrideSelector(selector string) bool {
	if model.IsNPMPackageName(selector) {
		return true
	}
	if parent, child, ok := strings.Cut(selector, ">"); ok {
		return safeOverrideSelector(parent) && model.IsNPMPackageName(child)
	}
	at := strings.LastIndexByte(selector, '@')
	return at > 0 && model.IsNPMPackageName(selector[:at]) && safeOverrideValue(selector[at+1:])
}

// safeOverrideValue accepts a version or range in the npm grammar, never a link, file,
// workspace, alias, URL or removal.
func safeOverrideValue(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" || value == "-" || len(value) > 256 || strings.Contains(value, ":") || strings.Contains(value, "/") {
		return false
	}
	_, supported := npm.MatchRange("0.0.0", value)
	return supported
}

func ordinaryAncestor(ancestor, project, name string) bool {
	if name == "pnpm" {
		// Preflight supplies the workspace directory explicitly for pnpm.
		return true
	}
	data, ok := optionalConfig(filepath.Join(ancestor, "package.json"))
	if !ok {
		return false
	}
	if _, err := os.Lstat(filepath.Join(project, "package.json")); errors.Is(err, os.ErrNotExist) {
		if data != nil {
			return false
		}
		if _, err := os.Lstat(filepath.Join(ancestor, "node_modules")); !errors.Is(err, os.ErrNotExist) {
			return false
		}
	}
	if data == nil {
		return true
	}
	var m manifest
	if json.Unmarshal(data, &m) != nil {
		return false
	}
	patterns, ok := npmPatterns(m.Workspaces)
	if !ok {
		return false
	}
	child, err := filepath.Rel(ancestor, project)
	if err != nil {
		return false
	}
	members, ok := matchMembers(".", patterns, []string{filepath.ToSlash(child)})
	return ok && len(members) == 1
}

func optionalConfig(filename string) ([]byte, bool) {
	data, err := ReadRegular(filename)
	if errors.Is(err, os.ErrNotExist) {
		return nil, true
	}
	return data, err == nil && len(data) <= 1024*1024
}

func safeRC(data []byte) bool { return checkRC(data, nil) == configSafe }

// checkRC checks an .npmrc. setting is the release-age key this location admits, nil outside
// the supported locations; its every assignment must hold a valid value. Another manager's
// release-age key is unsupported here, and any release-age key where none is admitted gives
// configReleaseAgeScope.
func checkRC(data []byte, setting *ReleaseAgeSetting) int {
	scope := false
	for line := range strings.SplitSeq(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		key = strings.ToLower(strings.TrimSpace(key))
		if !ok || strings.HasSuffix(line, "\\") {
			return configUnsafe
		}
		if slices.Contains(approvedRC, key) || strings.HasSuffix(key, ":registry") && strings.HasPrefix(key, "@") {
			continue
		}
		if strings.HasPrefix(key, "//") && (strings.HasSuffix(key, ":_authtoken") ||
			strings.HasSuffix(key, ":_auth") || strings.HasSuffix(key, ":_password") || strings.HasSuffix(key, ":username")) {
			continue
		}
		if setting != nil && key == setting.Key {
			if _, valid := ParseReleaseAge(value, setting.Unit); !valid {
				return configUnsafe
			}
			continue
		}
		if setting == nil && releaseAgeKey(key) {
			scope = true
			continue
		}
		return configUnsafe
	}
	if scope {
		return configReleaseAgeScope
	}
	return configSafe
}

// safePNPMConfig checks pnpm's user-level configuration, where a release-age key is outside
// the supported locations.
func safePNPMConfig() int {
	home, err := os.UserHomeDir()
	if err != nil {
		return configUnsafe
	}
	config, ok := PNPMConfigDir(home)
	if !ok {
		return configUnsafe
	}
	verdict := configSafe
	for _, file := range []string{filepath.Join(home, ".npmrc"), filepath.Join(config, "rc"), filepath.Join(config, ".npmrc")} {
		data, ok := optionalConfig(file)
		if !ok {
			return configUnsafe
		}
		if v := checkRC(data, nil); v != configSafe {
			if v == configUnsafe {
				return configUnsafe
			}
			verdict = v
		}
	}
	data, ok := optionalConfig(filepath.Join(config, "config.yaml"))
	if !ok {
		return configUnsafe
	}
	if v := workspaceSettings(data, false); v != configSafe {
		return v
	}
	return verdict
}

// PNPMConfigDir resolves the user-level pnpm configuration directory.
func PNPMConfigDir(home string) (string, bool) {
	config := filepath.Join(home, ".config", "pnpm")
	if runtime.GOOS == "darwin" {
		config = filepath.Join(home, "Library", "Preferences", "pnpm")
	}
	if runtime.GOOS == "windows" && os.Getenv("LOCALAPPDATA") != "" {
		config = filepath.Join(os.Getenv("LOCALAPPDATA"), "pnpm", "config")
	}
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		if !filepath.IsAbs(xdg) {
			return "", false
		}
		config = filepath.Join(xdg, "pnpm")
	}
	return config, true
}

func safeWorkspaceSettings(data []byte) bool { return workspaceSettings(data, false) == configSafe }

// safeProjectWorkspaceSettings also accepts, in a project's pnpm-workspace.yaml, the plan's own
// top-level overrides (plain selectors and versions), minimumReleaseAgeExclude (package names)
// and minimumReleaseAge (a valid release-age value).
func safeProjectWorkspaceSettings(data []byte) bool {
	return workspaceSettings(data, true) == configSafe
}

var workspaceEntry = regexp.MustCompile(`^ +(?:'([^']*)'|"([^"]*)"|([^'"\s:][^:]*?)) *: *(?:'([^']*)'|"([^"]*)"|([^'"\s#][^#]*?)) *$`)
var workspaceListItem = regexp.MustCompile(`^ +- +(?:'([^']*)'|"([^"]*)"|([^'"\s#][^#]*?)) *$`)

// workspaceSettings checks a pnpm YAML configuration file; outside a project (the user's
// config.yaml) minimumReleaseAge gives configReleaseAgeScope.
func workspaceSettings(data []byte, project bool) int {
	scope := false
	topKey := ""
	for line := range strings.SplitSeq(string(data), "\n") {
		value := strings.TrimSpace(line)
		if value == "" || strings.HasPrefix(value, "#") {
			continue
		}
		if strings.ContainsAny(value, "&!\t") || strings.HasPrefix(value, "*") || strings.HasPrefix(value, "<<:") {
			return configUnsafe
		}
		if line[0] == ' ' && (topKey == "packages" || topKey == "allowBuilds" || topKey == "onlyBuiltDependencies") {
			continue
		}
		if line[0] == ' ' && project && topKey == "overrides" {
			match := workspaceEntry.FindStringSubmatch(line)
			if match == nil || !safeOverrideSelector(match[1]+match[2]+match[3]) || !safeOverrideValue(match[4]+match[5]+match[6]) {
				return configUnsafe
			}
			continue
		}
		if line[0] == ' ' && project && topKey == "minimumReleaseAgeExclude" {
			match := workspaceListItem.FindStringSubmatch(line)
			if match == nil || !model.IsNPMPackageName(match[1]+match[2]+match[3]) {
				return configUnsafe
			}
			continue
		}
		match := workspaceKey.FindString(line)
		if match == "" {
			return configUnsafe
		}
		topKey = strings.TrimSuffix(match, ":")
		switch topKey {
		case "packages", "allowBuilds", "onlyBuiltDependencies", "saveExact", "registry", "strictSsl":
		case "minimumReleaseAge":
			if !project {
				scope = true
				continue
			}
			setting := releaseAgeSetting("pnpm", "pnpm-workspace.yaml")
			value, found, readable := ReleaseAgeValue(setting.File, data, setting.Key)
			if _, valid := ParseReleaseAge(value, setting.Unit); !found || !readable || !valid {
				return configUnsafe
			}
		case "overrides", "minimumReleaseAgeExclude":
			if !project || strings.TrimSpace(strings.TrimPrefix(line, match)) != "" {
				return configUnsafe
			}
		default:
			return configUnsafe
		}
	}
	if scope {
		return configReleaseAgeScope
	}
	return configSafe
}

func canGenerate(dir string) bool {
	data, err := ReadRegular(filepath.Join(dir, "package.json"))
	if err != nil {
		return false
	}
	if _, err := os.Lstat(filepath.Join(dir, "pnpm-workspace.yaml")); !errors.Is(err, os.ErrNotExist) {
		return false
	}
	var m map[string]json.RawMessage
	if json.Unmarshal(data, &m) != nil || m["workspaces"] != nil || m["overrides"] != nil {
		return false
	}
	for _, key := range []string{"dependencies", "devDependencies", "optionalDependencies", "peerDependencies"} {
		var dependencies map[string]string
		if raw := m[key]; raw != nil && json.Unmarshal(raw, &dependencies) != nil {
			return false
		}
		for _, version := range dependencies {
			if !registryVersion.MatchString(version) {
				return false
			}
		}
	}
	return true
}

// ReadOnlyConfigAccepted reports whether the read-only configuration gate accepts a project
// directory for the named package manager, as an audit run of that directory checks it.
func ReadOnlyConfigAccepted(tool, dir string) bool { return safeProjectConfig(tool, dir, dir) }
