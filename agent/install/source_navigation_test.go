package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestInstallSourceNavigation(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, dir := range []string{skillDir, guidesDir} {
		card := readFixture(t, target, dir+"/references/sources.md")
		for _, phrase := range []string{"scan-inspect --evidence", "execution_complete", "reused_from", "scan-locate", "entry_ambiguous", "scan-compare", "scan-verify", "source-only", "integrated revision"} {
			if !strings.Contains(card, phrase) {
				t.Errorf("%s source card omits %q", dir, phrase)
			}
		}
	}
}

func TestInstallSourceDisposition(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, dir := range []string{skillDir, guidesDir} {
		body := readFixture(t, target, dir+"/references/sources.md")
		for _, check := range []struct {
			action string
			want   []string
		}{
			{"investigate", []string{"`investigation`", "exact comparison", "`claim_missing`", "no repair credit"}},
			{"repair", []string{"`remove`", "`retire`", "`accept_repair`", "each caller"}},
		} {
			t.Run(dir+"/"+check.action, func(t *testing.T) {
				_, section, found := strings.Cut(body, "### `"+check.action+"`")
				if !found {
					t.Fatalf("missing decision for %s", check.action)
				}
				section, _, _ = strings.Cut(section, "\n##")
				section = strings.Join(strings.Fields(strings.ToLower(section)), " ")
				for _, word := range check.want {
					if !strings.Contains(section, word) {
						t.Errorf("%s decision omits %q", check.action, word)
					}
				}
			})
		}
	}
}
