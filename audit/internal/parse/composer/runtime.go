package composer

import (
	"encoding/json"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// RuntimeInput contains the runtime binding, platform and PHP requirements read from an already
// captured manifest and lock. A baseline can test several versions against these requirements.
type RuntimeInput struct {
	Current, Source string
	Environment     map[string]string
	Requirements    []facts.RuntimeImpact
}

func ReadRuntimeInput(manifest, lock []byte) (RuntimeInput, bool) {
	return ReadRuntimeInputOn(manifest, lock, "")
}

// ReadRuntimeInputOn is ReadRuntimeInput with the platform on the given PHP version instead of the
// declared one, as in CopyGraphOn. Current and Source stay the declared ones.
func ReadRuntimeInputOn(manifest, lock []byte, php string) (RuntimeInput, bool) {
	var input struct {
		Prod      []dependencyEntry `json:"packages"`
		Dev       []dependencyEntry `json:"packages-dev"`
		Platform  map[string]any    `json:"platform-overrides"`
		PluginAPI string            `json:"plugin-api-version"`
	}
	var root struct {
		Version string
		Require map[string]string
		Config  struct{ Platform map[string]any }
	}
	if json.Unmarshal(lock, &input) != nil || json.Unmarshal(manifest, &root) != nil {
		return RuntimeInput{}, false
	}
	environment := platformEnvironment(input.Platform, root.Config.Platform, input.PluginAPI)
	current, source := platformPHP(environment, root.Require["php"])
	if current != "" {
		environment["php"] = current
	}
	if php != "" {
		movePHP(environment, current, php)
	}
	entries := append(input.Prod, input.Dev...)
	bindDeclaredRuntime(environment, root.Require, entries)
	out := RuntimeInput{Current: current, Source: source, Environment: environment}
	for _, entry := range entries {
		if requirement := entry.Require["php"]; requirement != "" {
			out.Requirements = append(out.Requirements, facts.RuntimeImpact{Package: entry.Name, Version: entry.Version,
				Location: strings.ToLower(entry.Name), Requires: requirement})
		}
	}
	if requirement := root.Require["php"]; requirement != "" {
		out.Requirements = append(out.Requirements, facts.RuntimeImpact{Package: "php", Version: root.Version,
			Location: "composer.json", Requires: requirement})
	}
	return out, true
}

func platformEnvironment(lock, manifest map[string]any, pluginAPI string) map[string]string {
	environment := map[string]string{}
	for _, values := range []map[string]any{lock, manifest} {
		for key, data := range values {
			if version, ok := data.(string); ok && model.IsComposerStable(version) {
				environment[key] = version
			} else if data == false {
				environment[key] = "disabled"
			}
		}
	}
	// The lock records the plugin API of the Composer used to resolve the project.
	if environment["composer-plugin-api"] == "" && model.IsComposerStable(pluginAPI) {
		environment["composer-plugin-api"] = pluginAPI
	}
	return environment
}

func platformPHP(environment map[string]string, requirement string) (version, source string) {
	if version := environment["php"]; version != "" {
		return version, "platform"
	}
	if floor := declaredPHPFloor(requirement); floor != "" {
		return floor, "require"
	}
	return "", ""
}
