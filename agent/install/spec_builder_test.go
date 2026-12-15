package main

import (
	"path/filepath"
	"strings"
	"testing"
)

const (
	builderPath    = ".agents/skills/zazzles-spec-builder/SKILL.md"
	builderCopy    = ".zazzles/docs/remediation/spec-builder.md"
	validationPath = ".zazzles/standards/input-validation.md"
)

func TestInstallSpecBuilder(t *testing.T) {
	source, dir := filepath.Join("..", ".."), fixtureTarget(t)
	preview := invoke(t, source, dir, "install", "--detected", "--dry-run")
	assertAbsent(t, dir, ".agents")
	for _, file := range []string{builderPath, builderCopy, validationPath} {
		if !strings.Contains(preview, file) {
			t.Errorf("preview omitted %s", file)
		}
	}
	invoke(t, source, dir, "install", "--detected")
	body := readFixture(t, dir, builderPath)
	assertContents(t, dir, builderCopy, body)
	if !strings.HasPrefix(body, "---\nname: zazzles-spec-builder\ndescription: \"") {
		t.Fatal("skill is missing its discovery header")
	}
	for _, phrase := range []string{"PR body", "specs-index.md", "independent review", "acceptance", "rollback", "source_only", "same parent", "tradeoffs"} {
		if !strings.Contains(strings.Join(strings.Fields(body), " "), phrase) {
			t.Errorf("builder omits %q", phrase)
		}
	}
	for _, phrase := range []string{"Zod", "parsed", "unknown", "rejection", "parameterized"} {
		if !strings.Contains(readFixture(t, dir, validationPath), phrase) {
			t.Errorf("missing validation guidance for %q", phrase)
		}
	}
	writeFixture(t, dir, builderPath, "local edit", 0o644)
	invokeFailure(t, source, dir, builderPath, "verify", "--detected")
	invoke(t, source, dir, "remove", "--detected")
	assertContents(t, dir, builderPath, "local edit")
	assertAbsent(t, dir, builderCopy)
	invokeFailure(t, source, dir, builderPath, "install", "--detected")
	assertContents(t, dir, builderPath, "local edit")
}

func TestSpecBuilderUpgrade(t *testing.T) {
	source, dir := fixtureSource(t), fixtureTarget(t)
	legacy, err := capture(source, dir, fakeBuild, false)
	if err != nil {
		t.Fatal(err)
	}
	delete(legacy.release.Files, builderPath)
	delete(legacy.release.Files, builderCopy)
	legacy.release.ID = legacy.release.fileID()
	root, err := openTarget(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.root.Close()
	// Leave an interrupted pre-builder install for the updated reader.
	tx, err := root.prepare("install", manifest{Version: schemaVersion}, legacy)
	if err != nil {
		t.Fatal(err)
	}
	if err = root.begin(tx, legacy); err != nil {
		t.Fatal(err)
	}
	invoke(t, source, dir, "install", "--detected")
	assertContents(t, dir, builderPath, readFixture(t, dir, builderCopy))
	invoke(t, source, dir, "verify", "--detected")
	invoke(t, source, dir, "rollback", "--detected")
	invoke(t, source, dir, "verify", "--detected")
	assertAbsent(t, dir, builderPath)
	assertAbsent(t, dir, builderCopy)
	invoke(t, source, dir, "rollback", "--detected")
	assertContents(t, dir, builderPath, readFixture(t, dir, builderCopy))
	invoke(t, source, dir, "remove", "--detected")
	assertAbsent(t, dir, builderPath)
}

func TestBuilderCannotReplaceReferences(t *testing.T) {
	b, err := capture(fixtureSource(t), fixtureTarget(t), fakeBuild, false)
	if err != nil {
		t.Fatal(err)
	}
	r := b.release
	delete(r.Files, builderCopy)
	r.ID = r.fileID()
	if r.validate() == nil {
		t.Fatal("accepted an unpaired skill")
	}
	r.Files[builderCopy] = r.Files[builderPath]
	for path := range r.Files {
		if strings.Contains(path, "/references/") {
			delete(r.Files, path)
		}
	}
	r.ID = r.fileID()
	if r.validate() == nil {
		t.Fatal("accepted a bundle with no reference cards")
	}
}

func TestCustomStandardsIndex(t *testing.T) {
	source, dir := fixtureSource(t), fixtureTarget(t)
	const local = "standards:\n  - file: boundaries.md\n    applies_to:\n      paths: [src/api/]\n      activities: [Changing validation]\n    purpose: Keep parsing in adapters.\n"
	writeFixture(t, dir, standardsIndex, local, 0o644)
	writeFixture(t, dir, ".zazzles/standards/boundaries.md", "Owner rules", 0o644)
	for _, args := range [][]string{{"install", "--detected", "--dry-run"}, {"install", "--detected"}} {
		report := invoke(t, source, dir, args...)
		if !strings.Contains(report, "review routes in "+standardsIndex) {
			t.Errorf("missing routing reminder in %q", report)
		}
		assertContents(t, dir, standardsIndex, local)
		assertContents(t, dir, ".zazzles/standards/boundaries.md", "Owner rules")
	}
	if got := invoke(t, source, dir, "install", "--detected"); strings.Contains(got, "review routes") {
		t.Error("repeat install suggested new routes without seeding standards")
	}
}
