package nativecandidate

import (
	"path"
	"slices"
	"strings"
)

// Command vectors in a held attempt's private manifest describe the recipe
// considered. A vector is never itself permission to execute the recipe.
type RecipeCommands struct {
	Observe     []string `json:"observe,omitempty"`
	Materialize []string `json:"materialize,omitempty"`
}

func recipeCommands(r Request, a Attempt) (RecipeCommands, string) {
	spec, ok := recipes[a.Recipe]
	if !ok || spec.tool != r.Tool.Name || spec.ecosystem != r.Ecosystem {
		return RecipeCommands{}, "unsupported_recipe"
	}
	empty := RecipeCommands{}
	switch a.Recipe {
	case "npm.bulk", "npm.target", "pnpm.bulk", "pnpm.target":
		pin := "12.2.0"
		if r.Ecosystem == "pnpm" {
			pin = "12.23.0"
		}
		if r.Tool.Version != pin {
			return empty, "unsupported_tool_pin"
		}
		if strings.HasSuffix(a.Recipe, ".target") && (!npmName.MatchString(a.Target) || len(a.Target) > 214) {
			return empty, "invalid_selector"
		}
		switch a.Recipe {
		case "npm.bulk":
			return RecipeCommands{Observe: []string{"npm", "audit", "fix", "--dry-run", "--json", "--package-lock-only", "--ignore-scripts"}, Materialize: []string{"npm", "audit", "fix", "--package-lock-only", "--ignore-scripts", "--json"}}, ""
		case "npm.target":
			return RecipeCommands{Materialize: []string{"npm", "update", a.Target, "--package-lock-only", "--ignore-scripts"}}, ""
		case "pnpm.bulk":
			return RecipeCommands{Materialize: []string{"pnpm", "audit", "--fix=update", "--no-add-release-age-exclusions", "--ignore-scripts"}}, ""
		default:
			return RecipeCommands{Materialize: []string{"pnpm", "update", a.Target, "--lockfile-only", "--ignore-scripts", "--no-save"}}, ""
		}

	case "python.pins", "python.uv", "python.poetry", "python.compiled":
		if !pythonName.MatchString(a.Target) || len(a.Target) > 214 {
			return empty, "invalid_selector"
		}
		if a.Recipe == "python.compiled" {
			return empty, "producer_chain_unqualified"
		}
		want := map[string]string{"python.pins": "2.10.1", "python.uv": "0.8.22", "python.poetry": "2.2.1"}[a.Recipe]
		if r.Tool.Version != want {
			return empty, "unsupported_tool_pin"
		}
		switch a.Recipe {
		case "python.pins":
			if !slices.Equal(r.AllowedPaths, []string{path.Join(r.Project, "requirements.txt")}) {
				return empty, "producer_owned_input"
			}
			args := []string{"pip-audit", "-r", "requirements.txt", "--no-deps", "--disable-pip", "--strict", "--fix"}
			return RecipeCommands{Observe: append(slices.Clone(args), "--dry-run", "-f", "json"), Materialize: append(args, "-f", "json")}, ""
		case "python.uv":
			return RecipeCommands{Materialize: []string{"uv", "lock", "--upgrade-package", a.Target, "--offline", "--no-build"}}, ""
		default:
			return RecipeCommands{Materialize: []string{"poetry", "--no-plugins", "update", a.Target, "--lock"}}, ""
		}
	case "composer.target":
		if r.Tool.Version != "2.11.4" {
			return empty, "unsupported_tool_pin"
		}
		if !composerName.MatchString(a.Target) || len(a.Target) > 214 {
			return empty, "invalid_selector"
		}
		return RecipeCommands{Materialize: []string{"composer", "--no-interaction", "--no-plugins", "--no-scripts", "update", a.Target, "--no-install", "--minimal-changes", "--no-audit"}}, ""
	}
	return empty, "unsupported_recipe"
}

// PreparedAttempt records planned argv privately. Executed remains false for
// a hold. Real invocation receipts are required before changing that state.
type PreparedAttempt struct {
	Attempt  Attempt        `json:"attempt"`
	Commands RecipeCommands `json:"planned_commands"`
	Reason   string         `json:"recipe_status_reason"`
	Executed bool           `json:"executed"`
}

func preparedAttempts(req Request) []PreparedAttempt {
	var records []PreparedAttempt
	for _, a := range PlanAttempts(req) {
		commands, reason := recipeCommands(req, a)
		if reason == "" {
			reason = "pin_unqualified"
		}
		records = append(records, PreparedAttempt{Attempt: a, Commands: commands, Reason: reason})
	}
	return records
}
