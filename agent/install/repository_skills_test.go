package main

import (
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The skills under .agents/skills in this repository are for work on zazzles.
// A target application gets only the two that agent/assets holds.
func TestInstallLeavesRepositorySkillsOut(t *testing.T) {
	source, target := filepath.Join("..", ".."), fixtureTarget(t)
	const loopSkill = "zazzles-improvement-loop"
	readFixture(t, source, ".agents/skills/"+loopSkill+"/SKILL.md")
	invoke(t, source, target, "install", "--detected")

	got, err := filepath.Glob(filepath.Join(target, ".agents", "skills", "*"))
	if err != nil {
		t.Fatal(err)
	}
	for i := range got {
		got[i] = filepath.Base(got[i])
	}
	if want := []string{"remediate", "zazzles-spec-builder"}; !slices.Equal(got, want) {
		t.Errorf("installed skills = %v, want %v", got, want)
	}
	for _, dir := range []string{".agents", ".zazzles"} {
		err := filepath.WalkDir(filepath.Join(target, dir), func(name string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if strings.Contains(entry.Name(), loopSkill) {
				t.Errorf("%s was installed in the target", name)
			}
			if filepath.Ext(name) == ".md" && strings.Contains(readFixture(t, filepath.Dir(name), entry.Name()), loopSkill) {
				t.Errorf("%s names a skill that the target does not have", name)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
