package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestInstallSourceNavigation(t *testing.T) {
	target := t.TempDir()
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, dir := range []string{skillDir, guidesDir} {
		card := readFixture(t, target, dir+"/references/sources.md")
		for _, phrase := range []string{"scan-inspect", "scan-locate", "entry_ambiguous", "scan-compare", "scan-verify", "source-only", "integrated revision"} {
			if !strings.Contains(card, phrase) {
				t.Errorf("%s source card omits %q", dir, phrase)
			}
		}
	}
}
