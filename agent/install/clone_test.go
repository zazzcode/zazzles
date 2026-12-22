package main

import (
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	recoveryCard = "/references/recovery.md"
	triageCard   = "/references/triage.md"
	freshCard    = "/references/fresh.md"
)

func gitFixture(t *testing.T, dir string, args ...string) {
	t.Helper()
	shellFixture(t, dir, `exec git "$@"`, args...)
}

func shellFixture(t *testing.T, dir, script string, args ...string) {
	t.Helper()
	cmd := exec.Command("/bin/sh", append([]string{"-c", script, "sh"}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=fixture", "GIT_AUTHOR_EMAIL=fixture@example.invalid",
		"GIT_COMMITTER_NAME=fixture", "GIT_COMMITTER_EMAIL=fixture@example.invalid")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s %v: %v\n%s", script, args, err, out)
	}
}

func commitFixture(t *testing.T, dir string) {
	t.Helper()
	gitFixture(t, dir, "add", "--all")
	gitFixture(t, dir, "commit", "--quiet", "-m", "fixture")
}

func cloneFixture(t *testing.T, origin, mask string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "clone")
	shellFixture(t, origin, `umask "$1" && exec git clone --quiet . "$2"`, mask, dir)
	return dir
}

// committedInstall is an application that has the framework installed and
// committed, with one guide that the next version removes.
func committedInstall(t *testing.T) (origin, source string) {
	t.Helper()
	origin, source = t.TempDir(), fixtureSource(t)
	writeFixture(t, source, "agent/assets/remediate"+triageCard, "# Triage\n", 0o644)
	gitFixture(t, origin, "init", "--quiet")
	writeFixture(t, origin, "app.js", "application\n", 0o644)
	invoke(t, source, origin, "install", "--detected")
	commitFixture(t, origin)
	return origin, source
}

// nextSource changes, adds and removes one guide.
func nextSource(t *testing.T) string {
	t.Helper()
	source := fixtureSource(t)
	writeFixture(t, source, "agent/assets/remediate"+recoveryCard, "# Next recovery\n", 0o644)
	writeFixture(t, source, "agent/assets/remediate"+freshCard, "# Fresh\n", 0o644)
	return source
}

func assertNextGuides(t *testing.T, dir string) {
	t.Helper()
	for _, guides := range []string{skillDir, guidesDir} {
		assertContents(t, dir, guides+recoveryCard, "# Next recovery\n")
		assertContents(t, dir, guides+freshCard, "# Fresh\n")
		assertAbsent(t, dir, guides+triageCard)
	}
}

// snapshot holds every path outside .git with its mode and content.
func snapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(dir, func(name string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Name() == ".git" {
			return filepath.SkipDir
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		value := info.Mode().String()
		if info.Mode().IsRegular() {
			body, err := os.ReadFile(name)
			if err != nil {
				return err
			}
			value += " " + string(body)
		}
		files[name] = value
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func assertUnchanged(t *testing.T, dir string, before map[string]string) {
	t.Helper()
	after := snapshot(t, dir)
	if maps.Equal(before, after) {
		return
	}
	for _, name := range slices.Sorted(maps.Keys(after)) {
		if before[name] != after[name] {
			t.Errorf("changed %s", name)
		}
	}
	t.Fatalf("%s changed: %d paths before, %d after", dir, len(before), len(after))
}

func installError(t *testing.T, source, dir string, args ...string) string {
	t.Helper()
	err := run(append(args, "--detected"), source, dir, fakeBuild, io.Discard)
	if err == nil {
		t.Fatalf("%v succeeded", args)
	}
	return err.Error()
}

func TestInstallSameBundleInClone(t *testing.T) {
	origin, source := committedInstall(t)
	dir := cloneFixture(t, origin, "022")
	assertAbsent(t, dir, binDir)
	if got := installError(t, source, dir, "verify"); !strings.Contains(got, "not installed on this machine") || !strings.Contains(got, "install") {
		t.Fatalf("verify in a clone = %q", got)
	}
	before := snapshot(t, dir)
	preview := invoke(t, source, dir, "install", "--detected", "--dry-run")
	for _, want := range []string{"would adopt the unedited files listed in " + recordPath, "would add " + binDir + "/audit"} {
		if !strings.Contains(preview, want) {
			t.Errorf("preview omits %q:\n%s", want, preview)
		}
	}
	if strings.Contains(preview, "SKILL.md") {
		t.Errorf("preview changes an unchanged guide:\n%s", preview)
	}
	assertUnchanged(t, dir, before)

	invoke(t, source, dir, "install", "--detected")
	invoke(t, source, dir, "verify", "--detected")
	if got := control(t, dir, "remediate", "ready"); got != "remediate ready\n" {
		t.Fatalf("launcher output = %q", got)
	}
	shellFixture(t, dir, `test -z "$(git status --porcelain)"`)
	if got := invoke(t, source, dir, "install", "--detected"); !strings.Contains(got, "No changes") {
		t.Fatalf("repeated install = %q", got)
	}
	invokeFailure(t, source, dir, "no previous managed bundle", "rollback", "--detected")
}

func TestUpdateInClone(t *testing.T) {
	origin, source := committedInstall(t)
	dir, next := cloneFixture(t, origin, "022"), nextSource(t)
	preview := invoke(t, next, dir, "install", "--detected", "--dry-run")
	for _, want := range []string{"would update " + skillDir + recoveryCard, "would add " + skillDir + freshCard,
		"would remove " + skillDir + triageCard, "would update " + recordPath} {
		if !strings.Contains(preview, want) {
			t.Errorf("preview omits %q:\n%s", want, preview)
		}
	}
	invoke(t, next, dir, "install", "--detected")
	invoke(t, next, dir, "verify", "--detected")
	assertNextGuides(t, dir)
	assertContents(t, dir, "app.js", "application\n")

	// The next update has a previous bundle again.
	invoke(t, source, dir, "install", "--detected")
	invoke(t, source, dir, "rollback", "--detected")
	invoke(t, source, dir, "verify", "--detected")
	assertNextGuides(t, dir)
}

// TestInstallAfterPull has an installed checkout that receives another
// committed bundle through Git, while its own state still names the old one.
func TestInstallAfterPull(t *testing.T) {
	for _, version := range []string{"newer installer", "older installer"} {
		t.Run(version, func(t *testing.T) {
			origin, source := committedInstall(t)
			dir, next := cloneFixture(t, origin, "022"), nextSource(t)
			for _, installer := range []string{source, next, source} {
				invoke(t, installer, dir, "install", "--detected")
			}
			invoke(t, next, origin, "install", "--detected")
			commitFixture(t, origin)
			shellFixture(t, dir, "umask 022 && exec git pull --quiet --ff-only")
			assertNextGuides(t, dir)
			for _, action := range []string{"verify", "rollback"} {
				invokeFailure(t, source, dir, "another installation", action, "--detected")
			}
			installer := next
			if version == "older installer" {
				installer = source
			}
			invoke(t, installer, dir, "install", "--detected")
			invoke(t, installer, dir, "verify", "--detected")
			if version == "newer installer" {
				assertNextGuides(t, dir)
				invoke(t, installer, dir, "rollback", "--detected")
				invoke(t, installer, dir, "verify", "--detected")
			}
			assertContents(t, dir, guidesDir+recoveryCard, "# Recover the run\n")
			assertContents(t, dir, guidesDir+triageCard, "# Triage\n")
			assertAbsent(t, dir, guidesDir+freshCard)
		})
	}
}

func TestCloneListsEveryEditedFile(t *testing.T) {
	origin, source := committedInstall(t)
	dir := cloneFixture(t, origin, "022")
	edited := []string{guidesDir + "/SKILL.md", skillDir + recoveryCard}
	for _, name := range edited {
		writeFixture(t, dir, name, "local edit\n", 0o644)
	}
	before := snapshot(t, dir)
	for _, args := range [][]string{{"install"}, {"install", "--dry-run"}} {
		got := installError(t, nextSource(t), dir, args...)
		for _, name := range edited {
			if !strings.Contains(got, name+" was edited after installation") {
				t.Errorf("%v omits %s: %s", args, name, got)
			}
		}
		if strings.Contains(got, triageCard) {
			t.Errorf("%v names an unedited file: %s", args, got)
		}
		assertUnchanged(t, dir, before)
	}
	// Removal follows the rule for an installed checkout.
	out := invoke(t, source, dir, "remove", "--detected")
	for _, name := range edited {
		if !strings.Contains(out, "preserve "+name) {
			t.Errorf("remove does not name %s:\n%s", name, out)
		}
		assertContents(t, dir, name, "local edit\n")
	}
	assertAbsent(t, dir, skillDir+"/SKILL.md")
	assertAbsent(t, dir, recordPath)
	assertContents(t, dir, "app.js", "application\n")
}

// A target can ignore one of the two guide directories.
func TestCloneWithoutSomeRecordedFiles(t *testing.T) {
	origin, source := committedInstall(t)
	gitFixture(t, origin, "rm", "-r", "--quiet", "--cached", ".agents")
	gitFixture(t, origin, "commit", "--quiet", "-m", "fixture")
	dir := cloneFixture(t, origin, "022")
	assertAbsent(t, dir, ".agents")
	invoke(t, source, dir, "install", "--detected")
	invoke(t, source, dir, "verify", "--detected")
	assertContents(t, dir, skillDir+triageCard, "# Triage\n")
}

func TestCloneUnderPrivateMask(t *testing.T) {
	origin, source := committedInstall(t)
	dir := cloneFixture(t, origin, "077")
	before := snapshot(t, dir)
	const advice = "make a new clone under umask 022"
	for _, name := range []string{ignore, recordPath} {
		got := installError(t, source, dir, "install")
		if !strings.Contains(got, name+" has mode 0600, expected 0644") || !strings.Contains(got, advice) {
			t.Fatalf("mode of %s: %s", name, got)
		}
		assertUnchanged(t, dir, before)
		chmodFixture(t, dir, name, 0o644)
		before = snapshot(t, dir)
	}
	got := installError(t, source, dir, "install")
	for _, name := range []string{setupPath, skillDir + "/SKILL.md", guidesDir + triageCard} {
		if !strings.Contains(got, name+" has mode 0600, expected 0644") {
			t.Errorf("mode conflicts omit %s: %s", name, got)
		}
	}
	assertUnchanged(t, dir, before)
}

// Git keeps only the executable bit, and umask 002 is a common default.
func TestCloneUnderGroupMask(t *testing.T) {
	origin, source := committedInstall(t)
	dir, next := cloneFixture(t, origin, "002"), nextSource(t)
	invoke(t, source, dir, "install", "--detected")
	invoke(t, source, dir, "verify", "--detected")
	shellFixture(t, dir, "umask 002 && rm .zazzles/SETUP.md && git checkout --quiet -- .zazzles/SETUP.md")
	invoke(t, source, dir, "verify", "--detected")
	if got := invoke(t, source, dir, "install", "--detected"); !strings.Contains(got, "No changes") {
		t.Fatalf("repeated install = %q", got)
	}
	invoke(t, next, dir, "install", "--detected")
	invoke(t, next, dir, "verify", "--detected")
	assertNextGuides(t, dir)

	// Private files and executables keep their exact modes.
	for _, name := range []string{manifestPath, binDir + "/audit"} {
		info, err := os.Stat(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		chmodFixture(t, dir, name, 0o664)
		invokeFailure(t, next, dir, name, "verify", "--detected")
		chmodFixture(t, dir, name, info.Mode())
	}
	chmodFixture(t, dir, setupPath, 0o666)
	invokeFailure(t, next, dir, setupPath+" has mode 0666", "verify", "--detected")
}

// An installation from before the record stays refused in a clone, and moves
// as the guide says.
func TestCloneWithoutRecord(t *testing.T) {
	origin, source := committedInstall(t)
	gitFixture(t, origin, "rm", "--quiet", recordPath)
	gitFixture(t, origin, "commit", "--quiet", "-m", "fixture")
	dir := cloneFixture(t, origin, "022")
	before := snapshot(t, dir)
	got := installError(t, source, dir, "install")
	for _, want := range []string{skillDir + "/SKILL.md exists", setupPath + " exists", "Move or delete each listed file, then run the same command again", "docs/agent/installing.md"} {
		if !strings.Contains(got, want) {
			t.Errorf("refusal omits %q: %s", want, got)
		}
	}
	assertUnchanged(t, dir, before)
	invokeFailure(t, source, dir, "no installed bundle", "verify", "--detected")
	gitFixture(t, dir, "rm", "-r", "--quiet", skillDir, filepath.Dir(builderSkill), guidesDir, setupPath)
	invoke(t, source, dir, "install", "--detected")
	invoke(t, source, dir, "verify", "--detected")
}

func TestRecoverInterruptedAdoption(t *testing.T) {
	origin, _ := committedInstall(t)
	dir, next := cloneFixture(t, origin, "022"), nextSource(t)
	target, err := openTarget(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer target.root.Close()
	b, err := capture(next, dir, fakeBuild, false)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := target.prepare("install", manifest{Version: schemaVersion}, b)
	if err != nil {
		t.Fatal(err)
	}
	if err := target.begin(tx, b); err != nil {
		t.Fatal(err)
	}
	changes, err := target.changes(tx, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, change := range changes[:len(changes)-1] {
		if err := target.apply(change); err != nil {
			t.Fatal(err)
		}
	}
	got := invoke(t, next, dir, "install", "--detected")
	if !strings.Contains(got, "Recovered interrupted installation transaction") {
		t.Fatalf("recovery not reported in %q", got)
	}
	invoke(t, next, dir, "verify", "--detected")
	assertNextGuides(t, dir)
}

func TestAdoptionKeepsLateEdit(t *testing.T) {
	origin, _ := committedInstall(t)
	dir := cloneFixture(t, origin, "022")
	target, err := openTarget(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer target.root.Close()
	b, err := capture(nextSource(t), dir, fakeBuild, false)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := target.prepare("install", manifest{Version: schemaVersion}, b)
	if err != nil {
		t.Fatal(err)
	}
	writeFixture(t, dir, skillDir+triageCard, "late edit\n", 0o644)
	if err := target.begin(tx, b); err == nil || !strings.Contains(err.Error(), skillDir+triageCard) {
		t.Fatalf("late edit: %v", err)
	}
	assertContents(t, dir, skillDir+triageCard, "late edit\n")
	assertAbsent(t, dir, pendingPath)
}
