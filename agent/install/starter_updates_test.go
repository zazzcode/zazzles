package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/sensitivefields"
)

func TestStarterUpdates(t *testing.T) {
	source, target := fixtureSource(t), fixtureTarget(t)
	invoke(t, source, target, "install", "--detected")
	if out := invoke(t, source, target, "install", "--detected"); strings.Contains(out, "keep ") || strings.Contains(out, "update .zazzles/s") {
		t.Fatalf("current starters are named:\n%s", out)
	}

	// An earlier text, made up here and listed for this test only.
	const old, edited = "# Earlier starter\n", "# Our own rules\n"
	saved := starterTexts
	starterTexts += digest([]byte(old)) + "  standards/text-output.md\n"
	t.Cleanup(func() { starterTexts = saved })
	const outdated, own, moved = ".zazzles/standards/text-output.md", ".zazzles/standards/index.yaml", ".zazzles/standards/query-binding.md"
	writeFixture(t, target, outdated, old, 0o644)
	writeFixture(t, target, own, edited, 0o644)
	writeFixture(t, target, moved, old, 0o644) // the earlier text of another starter
	preview := invoke(t, source, target, "install", "--detected", "--dry-run")
	assertContents(t, target, outdated, old)
	out := invoke(t, source, target, "install", "--detected")
	for _, text := range []string{preview, out} {
		requirePhrases(t, "output", text, "update "+outdated+": it was an earlier starter text that nobody changed",
			"keep "+own+": it is neither the current starter text nor an earlier one", "keep "+moved+": ")
	}
	current, err := os.ReadFile("standards/text-output.md")
	if err != nil {
		t.Fatal(err)
	}
	assertContents(t, target, outdated, string(current))
	assertContents(t, target, own, edited)
	assertContents(t, target, moved, old)
}

// A new standard beside an index that was renewed with it needs no review of the routes.
func TestRenewedIndexNeedsNoReview(t *testing.T) {
	source, target := fixtureSource(t), fixtureTarget(t)
	invoke(t, source, target, "install", "--detected")
	const old, index, added = "# Earlier index\n", ".zazzles/standards/index.yaml", ".zazzles/standards/text-output.md"
	saved := starterTexts
	starterTexts += digest([]byte(old)) + "  standards/index.yaml\n"
	t.Cleanup(func() { starterTexts = saved })
	writeFixture(t, target, index, old, 0o644)
	if err := os.Remove(filepath.Join(target, added)); err != nil {
		t.Fatal(err)
	}
	out := invoke(t, source, target, "install", "--detected")
	requirePhrases(t, "output", out, "add "+added, "update "+index)
	if strings.Contains(out, "review routes") {
		t.Errorf("asks to review a current index:\n%s", out)
	}
}

// A file that cannot be compared stays and is named. It does not stop the installation.
func TestStarterThatCannotBeComparedIsKept(t *testing.T) {
	source, target := fixtureSource(t), fixtureTarget(t)
	invoke(t, source, target, "install", "--detected")
	const linked = ".zazzles/standards/text-output.md"
	writeFixture(t, target, linked, "# Our own rules\n", 0o644)
	if err := os.Link(filepath.Join(target, linked), filepath.Join(target, "second-name.md")); err != nil {
		t.Fatal(err)
	}
	requirePhrases(t, "output", invoke(t, source, target, "install", "--detected"), "keep "+linked+": it cannot be compared: ")
	assertContents(t, target, linked, "# Our own rules\n")
}

// A file that changes between check and write stays, and the error names what was renewed before.
func TestStarterChangedDuringUpdate(t *testing.T) {
	source, dir := fixtureSource(t), fixtureTarget(t)
	invoke(t, source, dir, "install", "--detected")
	const old, first, second = "# Earlier starter\n", ".zazzles/standards/input-validation.md", ".zazzles/standards/text-output.md"
	saved := starterTexts
	starterTexts += digest([]byte(old)) + "  standards/input-validation.md\n" + digest([]byte(old)) + "  standards/text-output.md\n"
	t.Cleanup(func() { starterTexts = saved })
	writeFixture(t, dir, first, old, 0o644)
	writeFixture(t, dir, second, old, 0o644)
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	at := target{root: root}
	plan, err := at.planStarters()
	if err != nil {
		t.Fatal(err)
	}
	writeFixture(t, dir, second, "# Edited meanwhile\n", 0o644)
	err = plan.seed(at)
	if err == nil || !strings.Contains(err.Error(), second) || !strings.Contains(err.Error(), "already updated: "+first) {
		t.Fatalf("error = %v", err)
	}
	assertContents(t, dir, second, "# Edited meanwhile\n")
}

// The folder of the private run records explains itself. Records that are there stay as they are.
func TestRunsReadme(t *testing.T) {
	source, dir := fixtureSource(t), t.TempDir()
	initLayoutRepository(t, dir)
	const readme, record = targetRuns + "/README.md", targetRuns + "/remediation-log.md"
	writeFixture(t, dir, record, "# Our log\n", 0o600)
	requirePhrases(t, "preview", invoke(t, source, dir, "install", "--detected", "--dry-run"), "would add "+readme)
	assertAbsent(t, dir, readme)
	invoke(t, source, dir, "install", "--detected")
	requirePhrases(t, "readme", normalizedGuide(readFixture(t, dir, readme)), "git ignores this folder", "do not commit it",
		"`audit-before/`", "`remediation-log.md`", "`review/`", "delete nothing during a run", "keep `review/` as long as you work on code scan findings", "`.zazzles/ephemeral/`")
	assertLayoutVisibility(t, dir, readme, true)

	const edited = "# Our own note\n"
	writeFixture(t, dir, readme, edited, 0o644)
	requirePhrases(t, "output", invoke(t, source, dir, "install", "--detected"), "keep "+readme+": ")
	for _, args := range [][]string{{"verify", "--detected"}, {"remove", "--detected"}} {
		invoke(t, source, dir, args...)
		assertContents(t, dir, readme, edited)
		assertContents(t, dir, record, "# Our log\n")
	}
}

// Earlier texts are known only when each new text is added to the list with the change.
func TestStarterTextsAreListed(t *testing.T) {
	for _, s := range starters {
		if s.path != sensitivefields.File && !s.published(digest(s.body)) {
			t.Errorf("add this line to %s: %s  %s", filepath.Join("agent/install", "starters.sha256"), digest(s.body), strings.TrimPrefix(s.path, ".zazzles/"))
		}
	}
}
