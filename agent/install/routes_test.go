package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// Follow the situation column, so a link elsewhere cannot mask a misrouted task.
func TestInstallRemediationRoutes(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	routes := []struct {
		task, card string
		proof      []string
	}{
		{"dependency upgrade", "strategy", []string{"installed graph", "both scopes", "(substitution.md#choose-the-replacement)"}},
		{"library substitution", "substitution", []string{"(migration.md)", "transitive", "both scopes", "(dependencies.md)"}},
		{"code scan remediation", "sources", []string{"(migration.md)", "scan-compare", "removal", "scan-verify"}},
		{"refactor sequence", "migration", []string{"independent review", "(behavior.md)", "(sources.md)"}},
		{"project's package manager", "ecosystems/index", []string{"(npm.md)", "(pnpm.md)", "(yarn.md)", "(python.md)", "(composer.md)", "never borrow another manager's commands"}},
		{"regression", "behavior", []string{"original input", "unchanged", "pr body", "same entry"}},
	}
	for _, dir := range []string{skillDir, guidesDir} {
		entry := strings.ToLower(readFixture(t, target, dir+"/SKILL.md"))
		for _, route := range routes {
			t.Run(dir+"/"+route.card, func(t *testing.T) {
				card := "references/" + route.card + ".md"
				var matches []string
				for row := range strings.SplitSeq(entry, "\n") {
					fields := strings.Split(row, "|")
					if len(fields) == 4 && strings.Contains(fields[1], route.task) {
						matches = append(matches, fields[2])
					}
				}
				if len(matches) != 1 || strings.Count(matches[0], "](") != 1 || !strings.Contains(matches[0], "]("+card+")") {
					t.Fatalf("want one route from %q to %s, got %v", route.task, card, matches)
				}
				body := strings.Join(strings.Fields(strings.ToLower(readFixture(t, target, dir+"/"+card))), " ")
				for _, want := range route.proof {
					if !strings.Contains(body, want) {
						t.Errorf("%s omits %q", card, want)
					}
				}
			})
		}
		t.Run(dir+"/strategy cards", func(t *testing.T) {
			// An item with a strategy opens its card; one without opens the index.
			var rows []string
			for row := range strings.SplitSeq(entry, "\n") {
				if fields := strings.Split(row, "|"); len(fields) == 4 && strings.Contains(fields[1], "code scan item") {
					rows = append(rows, fields[2])
				}
			}
			if len(rows) != 1 || !strings.Contains(rows[0], "`finding.strategy.cards`") ||
				strings.Count(rows[0], "](") != 1 || !strings.Contains(rows[0], "](references/strategies/index.md)") {
				t.Fatalf("want one strategy row to the card and the index, got %v", rows)
			}
			if !strings.Contains(entry, "](references/shared-code.md)") || !strings.Contains(entry, "[dependency upgrade strategy](references/strategy.md)") {
				t.Error("missing the shared-code route or the renamed dependency upgrade route")
			}
		})
		t.Run(dir+"/objective", func(t *testing.T) {
			body := strings.Join(strings.Fields(entry), " ")
			for _, want := range []string{"dependency-only", "combined by default", "pre-upgrade", "integrated dependency", "explicit", "source_only", "dependency readiness"} {
				if !strings.Contains(body, want) {
					t.Errorf("missing objective guidance %q", want)
				}
			}
		})
	}
}

// Keep regression failures separate from the controller's two successful runs.
func TestInstallRemediationProofBoundaries(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, dir := range []string{skillDir, guidesDir} {
		for _, check := range []struct {
			path, section string
			want          []string
		}{
			{"SKILL.md", "## Check prerequisites", []string{"source_only", "skip package selection", "dependency-only and combined"}},
			{"SKILL.md", "## Choose the repair", []string{"local", "pr body", "zazzles-spec-builder", "one draft", "tradeoffs"}},
			{"references/behavior.md", "## PR body", []string{"without a spec", "rationale", "link the spec", "reviewed revision", "same parent", "owner decides"}},
			{"references/sources.md", "## Recheck the same operation", []string{"judgment.uses", "family_filter", "evidence_gate", "observation_only", "request_cap", "request_preflight", "rerun", "no candidate", "zero requests", "approved_event", "coverage_row_ids"}},
			{"references/sources.md", "## Choose the repair", []string{"input-validation.md", "query-binding.md", "text-output.md", "zazzles-spec-builder", "source_only"}},
			{"references/project-settings.md", "## Customize project standards", []string{"index.yaml", "paths", "activities", "architecture", "preserve", "example"}},
			{"references/migration.md", "## Propose the design", []string{"source-only", "hold", "runtime migration"}},
			{"references/sources.md", "## Follow a caller", []string{
				"`batch` mode", "nonempty", "sorted", "distinct", "omit `work_ids`", "`source.state`", "`holds`", "`repairs_accepted`",
				"entire history", "`history`", "original `work_id`", "`accepted`", "exit 0",
				"`final` mode", "`purpose`", "audit execution", "both scopes",
			}},
			{"references/behavior.md", "## Signed dependency evidence", []string{"separate", "before", "after", "changereason", "both runs", "zero", "negative control", "(records.md)"}},
		} {
			t.Run(dir+"/"+check.path, func(t *testing.T) {
				text := readFixture(t, target, dir+"/"+check.path)
				_, section, ok := strings.Cut(text, check.section)
				if !ok {
					t.Fatalf("missing %q", check.section)
				}
				section, _, _ = strings.Cut(section, "\n## ")
				body := strings.Join(strings.Fields(strings.ToLower(section)), " ")
				for _, want := range check.want {
					if !strings.Contains(body, want) {
						t.Errorf("%s omits %q", check.section, want)
					}
				}
			})
		}
	}
}
