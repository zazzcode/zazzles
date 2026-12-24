// Package composer reads Composer's locked package and audit evidence.
package composer

import (
	"encoding/json"
	"errors"
	"regexp"
	"strings"
)

var packageName = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]*/[a-z0-9][a-z0-9_.-]*$`)
var versionLabel = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.+/#-]{0,199}$`)

func canonicalName(name string) string {
	name = strings.ToLower(name)
	if !packageName.MatchString(name) {
		return ""
	}
	return name
}

// ReadLockfile returns the exact locked versions and the set of development packages.
func ReadLockfile(data []byte) (versions map[string]string, dev map[string]bool, err error) {
	var lock map[string]json.RawMessage
	if json.Unmarshal(data, &lock) != nil || lock == nil {
		return nil, nil, errors.New("invalid composer.lock JSON")
	}
	versions, dev = map[string]string{}, map[string]bool{}
	for _, key := range []string{"packages", "packages-dev"} {
		var entries []map[string]json.RawMessage
		if json.Unmarshal(lock[key], &entries) != nil || entries == nil {
			return nil, nil, errors.New("composer.lock requires package arrays for both scopes")
		}
		for _, p := range entries {
			var name, version string
			if json.Unmarshal(p["name"], &name) != nil || json.Unmarshal(p["version"], &version) != nil {
				return nil, nil, errors.New("composer.lock contains invalid package metadata")
			}
			name = canonicalName(name)
			if name == "" || !versionLabel.MatchString(version) || versions[name] != "" {
				return nil, nil, errors.New("composer.lock contains invalid or duplicate package metadata")
			}
			if _, override := p["version_normalized"]; override {
				return nil, nil, errors.New("composer.lock overrides the version used for advisories")
			}
			if _, transport := p["transport-options"]; transport {
				return nil, nil, errors.New("composer.lock contains unverified package transport settings")
			}
			var dist struct{ Type string }
			if raw, ok := p["dist"]; ok && json.Unmarshal(raw, &dist) != nil {
				return nil, nil, errors.New("composer.lock contains invalid distribution metadata")
			}
			if dist.Type == "path" || dist.Type == "artifact" {
				return nil, nil, errors.New("composer.lock references a local package source")
			}
			versions[name] = version
			if key == "packages-dev" {
				dev[name] = true
			}
		}
	}
	return versions, dev, nil
}

// ReadManifest validates the public Packagist configuration and records direct requirements.
func ReadManifest(data []byte) (map[string]bool, error) {
	var root map[string]json.RawMessage
	if json.Unmarshal(data, &root) != nil || root == nil {
		return nil, errors.New("invalid composer.json JSON")
	}
	if repos, ok := root["repositories"]; ok && !emptyCollection(repos) {
		return nil, errors.New("Composer repository overrides are outside public Packagist coverage")
	}
	if raw, ok := root["config"]; ok {
		var config map[string]json.RawMessage
		if json.Unmarshal(raw, &config) != nil || config == nil {
			return nil, errors.New("invalid composer.json config")
		}
		for key := range config {
			switch key {
			case "allow-plugins", "sort-packages", "platform", "optimize-autoloader", "preferred-install",
				"classmap-authoritative", "apcu-autoloader":
				// These settings cannot alter repositories, paths or audit policy for a locked audit.
			case "audit", "policy":
				return nil, errors.New("Composer audit policy overrides are outside verified coverage")
			default:
				return nil, errors.New("Composer config contains an unverified setting")
			}
		}
	}
	direct := map[string]bool{}
	for _, key := range []string{"require", "require-dev"} {
		raw, ok := root[key]
		if !ok {
			continue
		}
		var requires map[string]string
		if json.Unmarshal(raw, &requires) != nil || requires == nil {
			return nil, errors.New("invalid Composer dependency constraints")
		}
		for name := range requires {
			if name := canonicalName(name); name != "" {
				direct[name] = true
			}
		}
	}
	return direct, nil
}

func emptyCollection(raw json.RawMessage) bool {
	var array []json.RawMessage
	var object map[string]json.RawMessage
	return json.Unmarshal(raw, &array) == nil && array != nil && len(array) == 0 ||
		json.Unmarshal(raw, &object) == nil && object != nil && len(object) == 0
}

// SourceAddresses returns the repository addresses each locked package states, by canonical name:
// source.url, then support.source.
func SourceAddresses(lock []byte) map[string][]string {
	type entry struct {
		Name    string
		Source  struct{ URL string }
		Support struct{ Source string }
	}
	var input struct {
		Prod []json.RawMessage `json:"packages"`
		Dev  []json.RawMessage `json:"packages-dev"`
	}
	out := map[string][]string{}
	if json.Unmarshal(lock, &input) != nil {
		return out
	}
	for _, raw := range append(input.Prod, input.Dev...) {
		var e entry
		// An unexpected type leaves its field empty and the others read.
		_ = json.Unmarshal(raw, &e)
		for _, address := range []string{e.Source.URL, e.Support.Source} {
			if name := canonicalName(e.Name); name != "" && address != "" {
				out[name] = append(out[name], address)
			}
		}
	}
	return out
}
