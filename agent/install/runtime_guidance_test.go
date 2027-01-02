package main

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestInstallRuntimeLifecycleGuidance(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")

	checks := []struct {
		path    string
		want    []string
		ordered []string
	}{
		{"SKILL.md", []string{
			"references/runtimes.md", "every remediation pass", "zero package findings", "node.js, python and php",
			"before package selection or resolution",
		}, nil},
		{"references/dependencies.md", []string{
			"runtimes.md", "zero package findings", "exact integrated commit", "unresolved runtime",
			"only `dependent` actions", "[one rule](stack.md#what-a-draft-stands-on) says what each draft stands on",
			"audit compare --before", "--parent", "--format evidence", "--advisory", "--library",
		}, []string{
			"check [runtime lifecycle](runtimes.md)", "[run audit](#run-audit) at that clean revision",
			"make the runtime upgrade the first implementation layer", "select and resolve the dependent package changes on the new runtime",
			"compare both scopes to the original baseline",
		}},
		{"references/runtimes.md", []string{
			"development, test, ci, build and deployment", "base images", "version files", "support documentation",
			"compatibility floors", "local interpreter", "broad range", "engine declaration",
			"https://nodejs.org/en/about/previous-releases", "https://github.com/nodejs/release#release-schedule",
			"https://devguide.python.org/versions/", "https://www.php.net/supported-versions.php", "https://www.php.net/eol.php",
			"observation date", "security-maintained", "vendor support", "hold only the affected work",
			"use the audit target by default", "node.js lts", "without waiting for owner approval",
			"independently reviewed design", "authorized draft", "signed gates", "original advisory ids",
			"actual runtime", "lockfiles", "all and production scopes", "final head", "report unresolved",
			"audit query runtime --bundle", "recommendation_evidence.lifecycle", "runtime_layer", "schedule_stale:<runtime>",
			"90 days", "`unknown`", "newer line", "`required`", "`floor_only`", "`unverified`", "`none`",
			"recommended_below_locked_minimum", "--runtime-evidence",
			"always makes the state `required`", "still act on any `eol` or `ending` lifecycle row for another environment",
			"has enough support: more than 6 months", "planning decision, not missing evidence", "do not recapture for it",
		}, []string{
			"before package selection or resolution", "retain the original runtime and dependency baselines",
			"audit query runtime", "reread the live upstream sources only", "first implementation layer", "select the dependent package changes and regenerate their lockfiles on the new runtime",
			"compare both scopes against the original baselines",
		}},
	}
	for _, dir := range []string{skillDir, guidesDir} {
		for _, check := range checks {
			path := dir + "/" + check.path
			t.Run(path, func(t *testing.T) {
				body := strings.Join(strings.Fields(strings.ToLower(readFixture(t, target, path))), " ")
				for _, phrase := range check.want {
					if !strings.Contains(body, phrase) {
						t.Errorf("installed guidance omits %q", phrase)
					}
				}
				remaining := body
				for _, milestone := range check.ordered {
					var found bool
					_, remaining, found = strings.Cut(remaining, milestone)
					if !found {
						t.Fatalf("installed guidance omits or misorders %q", milestone)
					}
				}
			})
		}
		// Package selection on the moved runtime applies to dependent actions only; independent
		// actions are planned on the base. No sentence selects or trials packages there unqualified.
		paths := append([]string{dir + "/SKILL.md"}, referenceFiles(t, target, dir)...)
		for _, path := range paths {
			body := strings.Join(strings.Fields(strings.ToLower(readFixture(t, target, path))), " ")
			for sentence := range strings.SplitSeq(body, ". ") {
				if unqualifiedMovedRuntimeSelection(sentence) {
					t.Errorf("%s selects packages on the moved runtime without limiting it to dependent actions: %q", path, sentence)
				}
			}
		}
	}
}

var dependentAction = regexp.MustCompile(`\bdependent\b`)

func unqualifiedMovedRuntimeSelection(sentence string) bool {
	selects := strings.Contains(sentence, "select") || strings.Contains(sentence, "trials")
	moved := slices.ContainsFunc([]string{"new runtime", "verified runtime", "verified line", "upgraded runtime", "new base"},
		func(s string) bool { return strings.Contains(sentence, s) })
	return selects && moved && !dependentAction.MatchString(sentence)
}

func TestMovedRuntimeSelectionScope(t *testing.T) {
	for _, tc := range []struct {
		sentence string
		rejected bool
	}{
		{"use the same new base for both trials of independent strategies", true},
		{"use the same new base for both trials of dependent strategies", false},
		{"select independent actions on the original base", false},
	} {
		if got := unqualifiedMovedRuntimeSelection(tc.sentence); got != tc.rejected {
			t.Errorf("%q: rejected = %t, want %t", tc.sentence, got, tc.rejected)
		}
	}
}

func TestInstallRuntimeTargetGuidance(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	checks := []struct {
		path string
		want []string
	}{
		{"SKILL.md", []string{"audit target by default", "another supported line only for a recorded reason"}},
		{"references/runtimes.md", []string{
			"audit target by default", "another supported line only for a recorded reason", "framework's supported runtime range",
			"unrelated platform changes", "deployment constraint", "the smallest supported", "`runtime.upgrade_months_before_eol`",
			"node.js lts", "python stable", "php supported branch",
		}},
		{"references/recommendations.md", []string{"audit target", "another supported line only for a recorded reason", "recommended_reason"}},
		{"references/strategy.md", []string{"audit target", "another supported line"}},
		{"references/stack.md", []string{"audit target", "another supported line"}},
		{"references/dependencies.md", []string{"audit target", "another supported line"}},
	}
	for _, dir := range []string{skillDir, guidesDir} {
		for _, check := range checks {
			path := dir + "/" + check.path
			t.Run(path, func(t *testing.T) {
				body := strings.Join(strings.Fields(strings.ToLower(readFixture(t, target, path))), " ")
				for _, phrase := range check.want {
					if !strings.Contains(body, phrase) {
						t.Errorf("installed guidance omits %q", phrase)
					}
				}
				for _, stale := range []string{"smallest maintained line", "latest node.js lts", "the fallback only", "the newest maintained", "12 months of security support",
					"fallback projection", "every_maintained_line_excluded", "no_forward_runtime_target"} {
					if strings.Contains(body, stale) {
						t.Errorf("installed guidance retains %q", stale)
					}
				}
			})
		}
	}
}
