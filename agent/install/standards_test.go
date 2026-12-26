package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

const (
	queryStandard        = ".zazzles/standards/query-binding.md"
	textStandard         = ".zazzles/standards/text-output.md"
	importsStandard      = ".zazzles/standards/python-imports.md"
	testsStandard        = ".zazzles/standards/writing-tests.md"
	testsJavaScript      = ".zazzles/standards/writing-tests-javascript.md"
	testsPython          = ".zazzles/standards/writing-tests-python.md"
	testsPHP             = ".zazzles/standards/writing-tests-php.md"
	projectSettings      = ".zazzles/settings.yaml"
	fieldPolicy          = ".zazzles/policies/pii-redacted-fields.yaml"
	preferredFieldPolicy = ".zazzles/policies/sensitive-data-fields.yaml"
	loggingStandard      = ".zazzles/standards/sensitive-data-logging.md"
	standardsIndex       = ".zazzles/standards/index.yaml"
)

func TestInstallRemediationStandards(t *testing.T) {
	source, target := filepath.Join("..", ".."), fixtureTarget(t)
	preview := invoke(t, source, target, "install", "--detected", "--dry-run")
	assertAbsent(t, target, ".zazzles")
	for _, file := range []string{loggingStandard, validationPath, queryStandard, documentStandard, textStandard, importsStandard, testsStandard, testsJavaScript, testsPython, testsPHP, preferencesStandard, standardsReadme, standardsIndex, projectSettings, fieldPolicy, preferredFieldPolicy} {
		if !strings.Contains(preview, "would add "+file) {
			t.Errorf("preview omitted %s", file)
		}
	}
	invoke(t, source, target, "install", "--detected")
	for _, dir := range []string{skillDir, guidesDir} {
		for file, want := range map[string]string{"SKILL.md": standardsIndex, "references/sources.md": loggingStandard} {
			if !strings.Contains(readFixture(t, target, dir+"/"+file), want) {
				t.Errorf("%s/%s omits %s", dir, file, want)
			}
		}
	}
	for _, name := range []string{"username", "password", "ssn", "tin", "itin", "ein", "tax_id", "email", "token"} {
		if !strings.Contains(readFixture(t, target, fieldPolicy), name) {
			t.Errorf("missing seed %s", name)
		}
	}
	if !strings.Contains(readFixture(t, target, projectSettings), "[REDACTED]") {
		t.Error("missing default marker")
	}
	for _, dir := range []string{skillDir, guidesDir} {
		doc := readFixture(t, target, dir+"/references/project-settings.md")
		for _, name := range []string{projectSettings, preferredFieldPolicy, fieldPolicy, standardsIndex} {
			if !strings.Contains(doc, name) {
				t.Errorf("missing update guidance for %s", name)
			}
		}
	}
	var index struct {
		Standards []struct {
			File      string
			AppliesTo struct{ Paths, Activities []string } `yaml:"applies_to"`
			Purpose   string
		}
	}
	if err := yaml.Unmarshal([]byte(readFixture(t, target, standardsIndex)), &index); err != nil {
		t.Fatal(err)
	}
	routed := map[string]bool{}
	for _, rule := range index.Standards {
		if len(rule.AppliesTo.Activities) > 0 && rule.AppliesTo.Paths != nil && rule.Purpose != "" {
			routed[rule.File] = true
		}
	}
	for _, file := range []string{loggingStandard, validationPath, queryStandard, documentStandard, textStandard, importsStandard, testsStandard, testsJavaScript, testsPython, testsPHP, preferencesStandard} {
		if readFixture(t, target, file) == "" {
			t.Errorf("empty standard %s", file)
		}
		if !routed[filepath.Base(file)] {
			t.Errorf("no activity route to %s", file)
		}
	}
	requirePhrases(t, "standards README", readFixture(t, target, standardsReadme), "`AGENTS.md` or `CLAUDE.md`",
		"read `"+preferencesStandard+"`", "`"+standardsIndex+"`, and each standard")
	standard := readFixture(t, target, loggingStandard)
	for _, word := range []string{"[REDACTED]", "Social Security", "tax", "username", "password", "approved_event", "logging_privacy", "MUST", "caller"} {
		if !strings.Contains(standard, word) {
			t.Errorf("missing logging guidance for %q", word)
		}
	}
	for _, path := range []string{manifestPath, ignore} {
		if strings.Contains(readFixture(t, target, path), "standards/") {
			t.Errorf("project standards must be editable and visible to Git")
		}
	}
}

func TestOwnerStandardsSurviveInstallation(t *testing.T) {
	for _, owner := range []string{loggingStandard, validationPath, queryStandard, documentStandard, textStandard, importsStandard, testsStandard, testsJavaScript, testsPython, testsPHP, preferencesStandard, standardsReadme, standardsIndex, projectSettings, fieldPolicy, preferredFieldPolicy} {
		t.Run(filepath.Base(owner), func(t *testing.T) {
			source, target := fixtureSource(t), fixtureTarget(t)
			missing := loggingStandard
			if owner == missing {
				missing = standardsIndex
			}
			writeFixture(t, target, owner, "Owner content\n", 0o640)
			existing := filepath.Join(target, owner)
			initial, err := os.Lstat(existing)
			if err != nil {
				t.Fatal(err)
			}
			invoke(t, source, target, "install", "--detected")
			first := readFixture(t, target, missing)
			if first == "" {
				t.Fatal("missing starter")
			}
			if err := os.Remove(filepath.Join(target, missing)); err != nil {
				t.Fatal(err)
			}
			invoke(t, source, target, "install", "--detected")
			assertContents(t, target, missing, first)
			writeFixture(t, source, "agent/assets/remediate/references/recovery.md", "# Revised recovery\n", 0o644)
			for _, action := range []string{"install", "verify", "rollback", "verify", "remove"} {
				invoke(t, source, target, action, "--detected")
				now, err := os.Lstat(existing)
				if err != nil || !os.SameFile(initial, now) || initial.Mode() != now.Mode() || !initial.ModTime().Equal(now.ModTime()) {
					t.Fatalf("%s changed owner file", action)
				}
				assertContents(t, target, owner, "Owner content\n")
				assertContents(t, target, missing, first)
			}
		})
	}
}

func TestStandardsRejectUnsafePaths(t *testing.T) {
	for _, p := range []string{".zazzles/standards", ".zazzles/policies", standardsIndex, loggingStandard, validationPath, queryStandard, documentStandard, textStandard, importsStandard, testsStandard, testsJavaScript, testsPython, testsPHP, preferencesStandard, standardsReadme, projectSettings, fieldPolicy, preferredFieldPolicy} {
		t.Run(p, func(t *testing.T) {
			source, target, other := fixtureSource(t), fixtureTarget(t), t.TempDir()
			full := filepath.Join(target, p)
			if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(other, full); err != nil {
				t.Fatal(err)
			}
			invokeFailure(t, source, target, p, "install", "--detected", "--dry-run")
			invokeFailure(t, source, target, p, "install", "--detected")
			assertAbsent(t, target, ".agents")
			assertAbsent(t, target, ignore)
			assertAbsent(t, target, ".zazzles/specs")
			if entries, err := os.ReadDir(other); err != nil || len(entries) != 0 {
				t.Fatalf("external directory changed: %v", err)
			}
		})
	}
}
