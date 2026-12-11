package nativecandidate

import (
	"errors"
	"slices"
	"testing"
)

func TestNativeNodeRecipes(t *testing.T) {
	t.Run("frozen OCI fixture", func(t *testing.T) {
		qualifyFixture(t, "ZAZZLES_NATIVE_NODE_IMAGE", ociFixture{}, []string{"node", "/opt/fixture/qualify.mjs"}, "npm-v2-bulk", "npm-v3-bulk", "npm-v3-target", "pnpm-workspace-target")
	})
	r := fixtureRequest()
	for _, tc := range []struct {
		id, tool, ver string
		flags         []string
	}{
		{"npm.bulk", "npm", "12.2.0", []string{"audit", "fix", "--package-lock-only", "--ignore-scripts", "--json"}},
		{"npm.target", "npm", "12.2.0", []string{"update", "lib", "--package-lock-only", "--ignore-scripts"}},
		{"pnpm.bulk", "pnpm", "12.23.0", []string{"audit", "--fix=update", "--no-add-release-age-exclusions", "--ignore-scripts"}},
		{"pnpm.target", "pnpm", "12.23.0", []string{"update", "lib", "--lockfile-only", "--ignore-scripts", "--no-save"}},
	} {
		r.Ecosystem, r.Tool.Name, r.Tool.Version = tc.tool, tc.tool, tc.ver
		a := Attempt{Recipe: tc.id}
		if tc.id == "npm.target" || tc.id == "pnpm.target" {
			a.Target = "lib"
		}
		cmd, reason := recipeCommands(r, a)
		if reason != "" || !slices.Equal(cmd.Materialize, append([]string{tc.tool}, tc.flags...)) {
			t.Fatalf("%s: %v, %s", tc.id, cmd, reason)
		}
		if tc.id == "npm.bulk" && !slices.Contains(cmd.Observe, "--dry-run") {
			t.Fatal("missing npm observation")
		}
		r.Tool.Version = "99.0.0"
		if _, reason := recipeCommands(r, a); reason != "unsupported_tool_pin" {
			t.Fatal("admitted unqualified pin")
		}
	}
}

func TestNativePythonRecipes(t *testing.T) {
	t.Run("frozen OCI fixture", func(t *testing.T) {
		qualifyFixture(t, "ZAZZLES_NATIVE_PYTHON_IMAGE", ociFixture{loopbackPyPI: true}, []string{"python", "/opt/fixture/qualify.py"}, "python-hand", "python-compiled")
	})
	r := fixtureRequest()
	r.Ecosystem = "python"
	r.Tool.Name, r.Tool.Version = "pip-audit", "2.10.1"
	r.Inputs = []Input{{"requirements.txt", "pins", r.PolicyID}}
	r.AllowedPaths = []string{"requirements.txt"}
	cmd, reason := recipeCommands(r, Attempt{Recipe: "python.pins", Target: "fixture"})
	if reason != "" || !slices.Contains(cmd.Observe, "--dry-run") || slices.Contains(cmd.Materialize, "--dry-run") || !slices.Contains(cmd.Materialize, "--disable-pip") || !slices.Contains(cmd.Materialize, "requirements.txt") {
		t.Fatalf("handwritten pins: %+v %s", cmd, reason)
	}
	r.AllowedPaths = []string{"uv.lock"}
	r.Inputs = []Input{{"uv.lock", "lock", r.PolicyID}}
	if _, reason := recipeCommands(r, Attempt{Recipe: "python.pins", Target: "fixture"}); reason != "producer_owned_input" {
		t.Fatal("allowed direct fix on generator output")
	}
	r.Tool.Name, r.Tool.Version = "uv", "0.8.22"
	cmd, reason = recipeCommands(r, Attempt{Recipe: "python.uv", Target: "fixture"})
	if reason != "" || !slices.Equal(cmd.Materialize, []string{"uv", "lock", "--upgrade-package", "fixture", "--offline", "--no-build"}) {
		t.Fatalf("uv: %v %s", cmd, reason)
	}
	r.Tool.Name, r.Tool.Version = "poetry", "2.2.1"
	r.AllowedPaths = []string{"poetry.lock"}
	cmd, reason = recipeCommands(r, Attempt{Recipe: "python.poetry", Target: "fixture"})
	if reason != "" || !slices.Contains(cmd.Materialize, "--no-plugins") {
		t.Fatal("missing Poetry plugin protection")
	}
	r.Tool.Name = "pip-compile"
	if _, reason := recipeCommands(r, Attempt{Recipe: "python.compiled", Target: "fixture"}); reason != "producer_chain_unqualified" {
		t.Fatal("admitted unqualified producer chain")
	}
}

func TestNativeComposerPolicy(t *testing.T) {
	t.Run("frozen OCI fixture", func(t *testing.T) {
		qualifyFixture(t, "ZAZZLES_NATIVE_PHP_IMAGE", ociFixture{}, []string{"php", "/opt/fixture/qualify.php"}, "composer", "symfony")
	})
	t.Run("Composer plugin policy", func(t *testing.T) {
		for _, tc := range []struct {
			name, manifest, lock string
			hold                 error
		}{
			{"static maintained line", `{"require":{"symfony/http-foundation":"7.4.*"}}`, `{"packages":[]}`, nil},
			{"required Flex", `{"require":{"symfony/flex":"^2.0"}}`, `{"packages":[]}`, errFlexEquivalence},
			{"locked Flex", `{}`, `{"packages-dev":[{"name":"symfony/flex","type":"composer-plugin"}]}`, errFlexEquivalence},
			{"other locked plugin", `{}`, `{"packages":[{"name":"fixture/plugin","type":"composer-plugin"}]}`, errComposerPlugin},
		} {
			t.Run(tc.name, func(t *testing.T) {
				err := composerPluginPolicy([]byte(tc.manifest), []byte(tc.lock))
				if !errors.Is(err, tc.hold) {
					t.Fatalf("unexpected policy: %v", err)
				}
			})
		}
	})
	r := fixtureRequest()
	r.Ecosystem, r.Tool.Name, r.Tool.Version = "php", "composer", "2.11.4"
	a := Attempt{Recipe: "composer.target", Target: "vendor/pkg"}
	cmd, reason := recipeCommands(r, a)
	want := []string{"composer", "--no-interaction", "--no-plugins", "--no-scripts", "update", "vendor/pkg", "--no-install", "--minimal-changes", "--no-audit"}
	if reason != "" || !slices.Equal(cmd.Materialize, want) {
		t.Fatalf("Composer: %+v %s", cmd, reason)
	}
	r.Tool.Version = "2.11.3"
	if _, reason := recipeCommands(r, a); reason != "unsupported_tool_pin" {
		t.Fatal("admitted unpatched Composer")
	}
	r.Tool.Version = "2.11.4"
	a.Target = "--with-all-dependencies"
	if _, reason := recipeCommands(r, a); reason != "invalid_selector" {
		t.Fatal("accepted flag as a Composer target")
	}
}
