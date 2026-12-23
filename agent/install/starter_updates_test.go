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

// Earlier texts are known only when each new text is added to the list with the change.
func TestStarterTextsAreListed(t *testing.T) {
	for _, s := range starters {
		if s.path != sensitivefields.File && !s.published(digest(s.body)) {
			t.Errorf("add this line to %s: %s  %s", filepath.Join("agent/install", "starters.sha256"), digest(s.body), strings.TrimPrefix(s.path, ".zazzles/"))
		}
	}
}
