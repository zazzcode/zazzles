package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sectionStart, sectionEnd = "<!-- zazzles:start -->", "<!-- zazzles:end -->\n"

func TestAgentFilesLifecycle(t *testing.T) {
	const rules = "# Our rules\n\nUse tabs.\n"
	windows := func(text string) string { return strings.ReplaceAll(text, "\n", "\r\n") }
	for _, c := range []struct{ name, agents, claude, wantAgents, wantClaude string }{
		{"neither file", "", "", agentsSection, agentsSection},
		{"only AGENTS.md", rules, "", rules + "\n" + agentsSection, agentsSection},
		{"only CLAUDE.md", "", rules, agentsSection, rules + "\n" + agentsSection},
		{"CLAUDE.md imports AGENTS.md", rules, "@AGENTS.md\n", rules + "\n" + agentsSection, "@AGENTS.md\n\n" + agentsSection},
		{"Windows line ends", windows(rules), windows(rules), windows(rules + "\n" + agentsSection), windows(rules + "\n" + agentsSection)},
		{"mixed line ends", "A\r\nB\n", rules, "A\r\nB\n" + windows("\n"+agentsSection), rules + "\n" + agentsSection},
		{"blank lines at the end", rules + "\n\n", "\n", rules + "\n\n\n" + agentsSection, "\n\n" + agentsSection},
		{"a rule names the markers", "Keep `" + sectionStart + "`.\n", rules, "Keep `" + sectionStart + "`.\n\n" + agentsSection, rules + "\n" + agentsSection},
	} {
		t.Run(c.name, func(t *testing.T) {
			source, target := fixtureSource(t), fixtureTarget(t)
			before := map[string]string{agentsFile: c.agents, claudeFile: c.claude}
			for name, text := range before {
				if text != "" {
					writeFixture(t, target, name, text, 0o640)
				}
			}
			same := func(when string, want map[string]string) {
				t.Helper()
				for name, text := range want {
					if text == "" {
						assertAbsent(t, target, name)
						continue
					}
					if got := readFixture(t, target, name); got != text {
						t.Errorf("%s: %s = %q, want %q", when, name, got, text)
					}
					if info, err := os.Lstat(filepath.Join(target, name)); err != nil || before[name] != "" && info.Mode() != 0o640 {
						t.Errorf("%s: %s has another mode: %v", when, name, err)
					}
				}
			}
			invoke(t, source, target, "install", "--detected", "--dry-run")
			same("dry run", before)
			installed := map[string]string{agentsFile: c.wantAgents, claudeFile: c.wantClaude}
			requirePhrases(t, "install", invoke(t, source, target, "install", "--detected"), "a separate draft pull request",
				"git add .agents .zazzles AGENTS.md CLAUDE.md")
			same("install", installed)
			if out := invoke(t, source, target, "install", "--detected"); !strings.Contains(out, "No changes to ") {
				t.Errorf("a repeat changes something:\n%s", out)
			}
			writeFixture(t, source, "agent/assets/remediate/references/recovery.md", "# Revised recovery\n", 0o644)
			for _, action := range []string{"install", "verify", "rollback", "verify"} {
				invoke(t, source, target, action, "--detected")
				same(action, installed)
			}
			invoke(t, source, target, "remove", "--detected", "--dry-run")
			same("dry run of remove", installed)
			invoke(t, source, target, "remove", "--detected")
			same("remove", before)
		})
	}
}

// The team's own rules, written around the section, stay in every step.
func TestAgentFilesKeepRulesAroundTheSection(t *testing.T) {
	source, target := fixtureSource(t), fixtureTarget(t)
	invoke(t, source, target, "install", "--detected")
	const old = sectionStart + "\nAn earlier text.\n" + sectionEnd
	saved := starterTexts
	starterTexts += digest([]byte(old)) + "  agents-section.md\n"
	t.Cleanup(func() { starterTexts = saved })
	writeFixture(t, target, agentsFile, "# Before\n\n"+old+"\n# After\n", 0o644)
	requirePhrases(t, "output", invoke(t, source, target, "install", "--detected"), "update AGENTS.md: only the Zazzles section")
	assertContents(t, target, agentsFile, "# Before\n\n"+agentsSection+"\n# After\n")
	invoke(t, source, target, "remove", "--detected")
	assertContents(t, target, agentsFile, "# Before\n\n# After\n")

	// Without a blank line before the section, the lines around it stay apart.
	writeFixture(t, target, agentsFile, "Use tabs.\n"+agentsSection+"Run make test.\n", 0o644)
	invoke(t, source, target, "remove", "--detected")
	assertContents(t, target, agentsFile, "Use tabs.\nRun make test.\n")
}

// The section names files of the bundle. An installation that fails must not leave it behind.
func TestAgentFilesWaitForTheBundle(t *testing.T) {
	source, target := fixtureSource(t), fixtureTarget(t)
	writeFixture(t, target, agentsFile, "# Rules\n", 0o644)
	writeFixture(t, target, blobDir+"/other", "", 0o600)
	chmodFixture(t, target, blobDir, 0o755)
	invokeFailure(t, source, target, "0700", "install", "--detected")
	assertContents(t, target, agentsFile, "# Rules\n")
	assertAbsent(t, target, claudeFile)
}

func TestAgentFilesThatStay(t *testing.T) {
	for _, c := range []struct{ name, text, reason string }{
		{"edited section", sectionStart + "\nOur own words.\n" + sectionEnd, "the text between its Zazzles markers is not from Zazzles"},
		{"empty section", sectionStart + "\n" + sectionEnd, "the text between its Zazzles markers is not from Zazzles"},
		{"markers of a formatter", strings.ReplaceAll(agentsSection, "<!-- zazzles:start -->", "<!--zazzles:start-->"), "the text between its Zazzles markers is not from Zazzles"},
		{"no end", "# Rules\n" + sectionStart + "\n", "markers are not one start and one end"},
		{"wrong order", sectionEnd + sectionStart + "\n", "markers are not one start and one end"},
		{"two sections", agentsSection + agentsSection, "markers are not one start and one end"},
		{"not text", "#\x00 \x00R\x00", "it is not plain text"},
	} {
		t.Run(c.name, func(t *testing.T) {
			source, target := fixtureSource(t), fixtureTarget(t)
			writeFixture(t, target, agentsFile, c.text, 0o644)
			for _, action := range []string{"install", "remove"} {
				requirePhrases(t, action, invoke(t, source, target, action, "--detected"), "keep AGENTS.md: ", c.reason)
				assertContents(t, target, agentsFile, c.text)
			}
		})
	}
}

func TestAgentFilesAndLinks(t *testing.T) {
	for link, file := range map[string]string{claudeFile: agentsFile, agentsFile: claudeFile} {
		t.Run(link+" is a link", func(t *testing.T) {
			source, target := fixtureSource(t), fixtureTarget(t)
			writeFixture(t, target, file, "# Rules\n", 0o644)
			if err := os.Symlink(file, filepath.Join(target, link)); err != nil {
				t.Fatal(err)
			}
			if out := invoke(t, source, target, "install", "--detected"); strings.Contains(out, "keep "+link) {
				t.Errorf("names a link that needs nothing:\n%s", out)
			}
			assertContents(t, target, link, "# Rules\n\n"+agentsSection)
			invoke(t, source, target, "remove", "--detected")
			assertContents(t, target, link, "# Rules\n")
		})
	}
	t.Run("a link to a missing file", func(t *testing.T) {
		source, target := fixtureSource(t), fixtureTarget(t)
		if err := os.Symlink(claudeFile, filepath.Join(target, agentsFile)); err != nil {
			t.Fatal(err)
		}
		invoke(t, source, target, "install", "--detected")
		assertContents(t, target, agentsFile, agentsSection)
	})
	t.Run("a link out of the project", func(t *testing.T) {
		source, target, outside := fixtureSource(t), fixtureTarget(t), filepath.Join(t.TempDir(), "rules.md")
		if err := os.WriteFile(outside, []byte("# Shared\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, filepath.Join(target, agentsFile)); err != nil {
			t.Fatal(err)
		}
		requirePhrases(t, "output", invoke(t, source, target, "install", "--detected"), "keep AGENTS.md: ")
		assertContents(t, target, agentsFile, "# Shared\n")
	})
}

// One section serves Audit and Code Scan work, and every file it names is installed.
func TestAgentsSectionLeadsToInstalledFiles(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected", "--separate-setup")
	text := normalizedGuide(readFixture(t, target, agentsFile))
	requirePhrases(t, "section", text, "an audit, a code scan or a security repair", "before any change to code")
	for _, name := range []string{guidesDir + "/SKILL.md", preferencesStandard, standardsIndex} {
		requirePhrases(t, "section", text, "`"+strings.ToLower(name)+"`")
		if readFixture(t, target, name) == "" {
			t.Errorf("%s is empty", name)
		}
	}
}
