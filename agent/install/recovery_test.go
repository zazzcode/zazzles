package main

import (
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestRecoverPartialUpdateAndRefuseConcurrentEdit(t *testing.T) {
	dir, source := fixtureTarget(t), fixtureSource(t)
	invoke(t, source, dir, "install", "--detected")
	const changed = "references/recovery.md"
	const old, next = "# Recover the run\n", "# Revised instructions\n"
	writeFixture(t, source, "agent/assets/remediate/"+changed, next, 0o644)
	// A caller dying after applying one file leaves the archive, old manifest
	// and pending transaction. The next caller should use the existing intent.
	target, err := openTarget(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer target.root.Close()
	m, err := target.loadManifest()
	if err != nil {
		t.Fatal(err)
	}
	b, err := capture(source, dir, fakeBuild, false)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := target.prepare("install", m, b)
	if err != nil {
		t.Fatal(err)
	}
	if err := target.begin(tx, b); err != nil {
		t.Fatal(err)
	}
	changes, err := target.changes(tx, true)
	// The committed record changes with the two guide copies.
	changes = slices.DeleteFunc(changes, func(c fileChange) bool { return c.path == recordPath })
	if err != nil || len(changes) != 2 {
		t.Fatalf("expected two guide updates, got %v (%v)", changes, err)
	}
	if err := target.apply(changes[0]); err != nil {
		t.Fatal(err)
	}
	assertContents(t, dir, changes[0].path, next)
	assertContents(t, dir, changes[1].path, old)
	invokeFailure(t, source, dir, "interrupted", "verify", "--detected")
	cmd := exec.Command(filepath.Join(dir, binDir, "audit"), "test")
	if out, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "needs recovery") {
		t.Fatalf("launcher during pending update = %q, %v", out, err)
	}

	writeFixture(t, dir, changes[1].path, "user edit", 0o644)
	invokeFailure(t, source, dir, changes[1].path, "install", "--detected")
	assertContents(t, dir, changes[0].path, next)
	assertContents(t, dir, changes[1].path, "user edit")
	writeFixture(t, dir, changes[1].path, old, 0o644)
	got := invoke(t, source, dir, "install", "--detected")
	if !strings.Contains(got, "Recovered interrupted installation transaction") {
		t.Fatalf("recovery not reported in %q", got)
	}
	invoke(t, source, dir, "verify", "--detected")
	assertAbsent(t, dir, pendingPath)
	assertContents(t, dir, changes[1].path, next)
}

func TestLockBlocksCompetingUpdate(t *testing.T) {
	dir, source := fixtureTarget(t), fixtureSource(t)
	invoke(t, source, dir, "install", "--detected")
	target, err := openTarget(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer target.root.Close()
	release, err := target.acquire()
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	writeFixture(t, source, "agent/assets/remediate/references/recovery.md", "updated", 0o644)
	invokeFailure(t, source, dir, "acquire installation lock", "install", "--detected")
	assertAbsent(t, dir, pendingPath)
	assertContents(t, dir, guidesDir+"/references/recovery.md", "# Recover the run\n")
}

func TestDamagedAllowlistCannotClaimUserFiles(t *testing.T) {
	dir, source := fixtureTarget(t), fixtureSource(t)
	invoke(t, source, dir, "install", "--detected")
	const rules = "local operator rules"
	writeFixture(t, dir, "AGENTS.md", rules, 0o644)
	var m manifest
	if err := json.Unmarshal([]byte(readFixture(t, dir, manifestPath)), &m); err != nil {
		t.Fatal(err)
	}
	m.Current.Files["AGENTS.md"] = fingerprint{Digest: digest([]byte(rules)), Mode: 0o644}
	m.Current.ID = m.Current.fileID()
	tampered, err := encodeState(m)
	if err != nil {
		t.Fatal(err)
	}
	writeFixture(t, dir, manifestPath, string(tampered), 0o600)
	invokeFailure(t, source, dir, "outside the bundle allowlist", "remove", "--detected")
	assertContents(t, dir, "AGENTS.md", rules)
	assertContents(t, dir, guidesDir+"/references/recovery.md", "# Recover the run\n")
}

func TestExecutableAndRunsIgnoredInTarget(t *testing.T) {
	dir, source := t.TempDir(), fixtureSource(t)
	git := exec.Command("git", "init", "--quiet", dir)
	if out, err := git.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	invoke(t, source, dir, "install", "--detected")
	for _, file := range []string{binDir + "/audit", binDir + "/.remediate", manifestPath, ".zazzles/runs/future/events.jsonl"} {
		git := exec.Command("git", "check-ignore", "--quiet", "--", file)
		git.Dir = dir
		if out, err := git.CombinedOutput(); err != nil {
			t.Fatalf("git check-ignore %s: %v\n%s", file, err, out)
		}
	}
}

func TestInstalledLauncherRunsExternalCopy(t *testing.T) {
	target, source := fixtureTarget(t), fixtureSource(t)
	build := func(string, string) ([]byte, error) {
		return []byte("#!/bin/sh\nprintf '%s\\n' \"$0\"\n"), nil
	}
	if err := run([]string{"install", "--detected"}, source, target, build, io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(source, filepath.Join(t.TempDir(), "offline-source")); err != nil {
		t.Fatal(err)
	}
	installed := strings.TrimSpace(control(t, target, "remediate", "where"))
	if filepath.Base(installed) != "remediate" || !strings.HasPrefix(installed, "/tmp/zazzles-bin.") {
		t.Fatalf("launcher used unexpected path %q", installed)
	}
	// The launcher must stage its own copy outside the working tree and clean
	// that copy after execution.
	if _, err := os.Stat(installed); !os.IsNotExist(err) {
		t.Fatalf("external executable %q remains: %v", installed, err)
	}
}

func TestBuildFailureLeavesTargetUntouched(t *testing.T) {
	target, source := fixtureTarget(t), fixtureSource(t)
	builder := func(source, tool string) ([]byte, error) {
		if tool == "remediate" {
			return nil, os.ErrNotExist
		}
		return fakeBuild(source, tool)
	}
	err := run([]string{"install", "--detected"}, source, target, builder, io.Discard)
	if err == nil {
		t.Fatal("install succeeded with one missing binary")
	}
	assertAbsent(t, target, ".agents")
	assertAbsent(t, target, ".zazzles")
}

func TestNewFileAppearsBeforePublication(t *testing.T) {
	dir := t.TempDir()
	root, err := openTarget(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.root.Close()
	writeFixture(t, dir, "staged", "managed", 0600)
	writeFixture(t, dir, "new", "user", 0600)
	if err := root.publish("staged", "new", nil); err == nil {
		t.Fatal("replaced late user file")
	}
	assertContents(t, dir, "new", "user")
}

func TestRecoverAfterNewManagedFilePublication(t *testing.T) {
	dir, source := fixtureTarget(t), fixtureSource(t)
	target, err := openTarget(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer target.root.Close()
	bundle, err := capture(source, dir, fakeBuild, false)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := target.prepare("install", manifest{Version: schemaVersion}, bundle)
	if err != nil {
		t.Fatal(err)
	}
	layout, err := target.planLayout("install")
	if err != nil {
		t.Fatal(err)
	}
	if err := layout.apply(target); err != nil {
		t.Fatal(err)
	}
	if err := target.begin(tx, bundle); err != nil {
		t.Fatal(err)
	}

	// Stop just after publishing a new destination, before syncing the
	// directory or completing the transaction.
	const dest = skillDir + "/SKILL.md"
	const staged = skillDir + "/.install-fixture"
	writeFixture(t, dir, staged, "# Remediation\n", 0o644)
	chmodFixture(t, dir, staged, 0o644)
	if err := target.publishNew(staged, dest); err != nil {
		t.Fatal(err)
	}
	assertAbsent(t, dir, staged)
	if err := target.require(dest, ownedFile(tx.After.Current, dest)); err != nil {
		t.Fatalf("published file is not a single-link recovery candidate: %v", err)
	}

	invoke(t, source, dir, "install", "--detected")
	invoke(t, source, dir, "verify", "--detected")
	assertAbsent(t, dir, pendingPath)
	assertContents(t, dir, dest, "# Remediation\n")
}
