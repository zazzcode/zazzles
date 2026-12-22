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
	for _, want := range []string{"would adopt 10 committed files listed in " + recordPath, "would add " + binDir + "/audit"} {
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

func TestCloneModesAreReported(t *testing.T) {
	origin, source := committedInstall(t)
	for mask, mode := range map[string]string{"077": "0600", "002": "0664"} {
		t.Run(mask, func(t *testing.T) {
			dir := cloneFixture(t, origin, mask)
			before := snapshot(t, dir)
			invokeFailure(t, source, dir, ignore+" has mode "+mode+", expected 0644", "install", "--detected")
			assertUnchanged(t, dir, before)
			chmodFixture(t, dir, ignore, 0o644)
			invokeFailure(t, source, dir, recordPath+" has mode "+mode+", expected 0644", "install", "--detected")
			chmodFixture(t, dir, recordPath, 0o644)
			before = snapshot(t, dir)
			got := installError(t, source, dir, "install")
			for _, name := range []string{setupPath, skillDir + "/SKILL.md", guidesDir + triageCard} {
				if !strings.Contains(got, name+" has mode "+mode+", expected 0644") {
					t.Errorf("mode conflicts omit %s: %s", name, got)
				}
			}
			assertUnchanged(t, dir, before)
		})
	}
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
	for _, want := range []string{skillDir + "/SKILL.md exists", setupPath + " exists", "docs/agent/installing.md"} {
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

// The record must not change with the machine that writes it.
func TestRecordIsPortable(t *testing.T) {
	source := fixtureSource(t)
	first, second := fixtureTarget(t), fixtureTarget(t)
	invoke(t, source, first, "install", "--detected")
	other := func(_, tool string) ([]byte, error) { return []byte("another platform " + tool), nil }
	if err := run([]string{"install", "--detected"}, source, second, other, io.Discard); err != nil {
		t.Fatal(err)
	}
	record := readFixture(t, first, recordPath)
	assertContents(t, second, recordPath, record)
	for _, private := range []string{binDir, first, source, recordPath} {
		if strings.Contains(record, private) {
			t.Errorf("record names %s", private)
		}
	}
	for _, name := range []string{setupPath, builderSkill, builderGuide, skillDir + recoveryCard} {
		if !strings.Contains(record, `"`+name+`": "`+digest([]byte(readFixture(t, first, name)))+`"`) {
			t.Errorf("record omits %s", name)
		}
	}
	assertLayoutVisibilityOf(t, first, recordPath)
}

func assertLayoutVisibilityOf(t *testing.T, dir, name string) {
	t.Helper()
	if err := os.Remove(filepath.Join(dir, ".git")); err != nil {
		t.Fatal(err)
	}
	initLayoutRepository(t, dir)
	assertLayoutVisibility(t, dir, name, false)
}

// TestHostileRecord forges the committed record of an untrusted repository.
func TestHostileRecord(t *testing.T) {
	const victim = "app.js"
	claim := func(name string) func(*sharedRecord) {
		return func(r *sharedRecord) { r.Files[name] = digest([]byte("application\n")) }
	}
	forged := map[string]func(*sharedRecord){
		"file outside":        claim(victim),
		"absolute path":       claim("/etc/hosts"),
		"parent path":         claim(skillDir + "/references/../../../../" + victim),
		"parent of target":    claim("../" + victim),
		"nested guide":        claim(guidesDir + "/references/other/card.md"),
		"unpaired notes":      claim(guidesDir + "/references/notes.md"),
		"project standard":    claim(".zazzles/standards/index.yaml"),
		"ignore rules":        claim(ignore),
		"executable":          claim(binDir + "/audit"),
		"ownership state":     claim(manifestPath),
		"itself":              claim(recordPath),
		"both setup guides":   claim(separateSetupPath),
		"unknown version":     func(r *sharedRecord) { r.Version++ },
		"malformed digest":    func(r *sharedRecord) { r.Files[setupPath] = "ABC" },
		"copies that differ":  func(r *sharedRecord) { r.Files[skillDir+"/SKILL.md"] = digest([]byte("x")) },
		"missing entry guide": func(r *sharedRecord) { delete(r.Files, skillDir+"/SKILL.md"); delete(r.Files, guidesDir+"/SKILL.md") },
		"no files":            func(r *sharedRecord) { r.Files = nil },
	}
	texts := map[string]func(string) string{
		"wrong list digest": func(s string) string { return strings.Replace(s, `"files_sha256": "`, `"files_sha256": "0`, 1) },
		"unknown field":     func(s string) string { return strings.Replace(s, "{", "{\n  \"owner\": \"me\",", 1) },
		"duplicate path": func(s string) string {
			return strings.Replace(s, `"files": {`, `"files": {`+"\n    \""+setupPath+`": "`+digest([]byte("application\n"))+`",`, 1)
		},
		"second document": func(s string) string { return s + s },
		"other form":      func(s string) string { return strings.ReplaceAll(s, "  ", "\t") },
		"not JSON":        func(string) string { return "<<<<<<< HEAD\n" },
		"empty":           func(string) string { return "" },
		"too large":       func(s string) string { return s + strings.Repeat("\n", maxMetadata) },
	}
	links := map[string]func(oldname, newname string) error{"symbolic link": os.Symlink, "hard link": os.Link}

	origin, source := committedInstall(t)
	check := func(name string, forge func(t *testing.T, dir string)) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := cloneFixture(t, origin, "022")
			forge(t, dir)
			before := snapshot(t, dir)
			for _, args := range [][]string{{"install"}, {"install", "--dry-run"}, {"remove"}, {"verify"}} {
				if got := installError(t, source, dir, args...); !strings.Contains(got, recordPath) {
					t.Errorf("%v does not name the record: %s", args, got)
				}
				assertUnchanged(t, dir, before)
			}
		})
	}
	for name, change := range forged {
		check(name, func(t *testing.T, dir string) {
			var record sharedRecord
			target, err := openTarget(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer target.root.Close()
			if err := target.loadJSON(recordPath, 0o644, &record); err != nil {
				t.Fatal(err)
			}
			change(&record)
			record.ID = record.filesID()
			body, err := encodeState(record)
			if err != nil {
				t.Fatal(err)
			}
			writeFixture(t, dir, recordPath, string(body), 0o644)
		})
	}
	for name, change := range texts {
		check(name, func(t *testing.T, dir string) {
			writeFixture(t, dir, recordPath, change(readFixture(t, dir, recordPath)), 0o644)
		})
	}
	for name, link := range links {
		check(name, func(t *testing.T, dir string) {
			full := filepath.Join(dir, recordPath)
			outside := filepath.Join(t.TempDir(), "bundle.json")
			if err := os.Rename(full, outside); err != nil {
				t.Fatal(err)
			}
			if err := link(outside, full); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// A pulled record is as untrusted as a cloned one, and an installed checkout
// has more to lose.
func TestHostileRecordAfterInstall(t *testing.T) {
	origin, source := committedInstall(t)
	body := strings.Replace(readFixture(t, origin, recordPath), setupPath, "app.js", 1)
	writeFixture(t, origin, recordPath, body, 0o644)
	before := snapshot(t, origin)
	for _, action := range []string{"install", "remove", "rollback", "verify"} {
		invokeFailure(t, source, origin, "", action, "--detected")
		assertUnchanged(t, origin, before)
	}
}

// A valid record gives no right to a linked file or to an executable.
func TestAdoptionRefusesLinksAndExecutables(t *testing.T) {
	origin, source := committedInstall(t)
	for _, name := range []string{"symbolic link", "hard link", "linked directory", "committed executable"} {
		t.Run(name, func(t *testing.T) {
			dir, outside := cloneFixture(t, origin, "022"), t.TempDir()
			conflict := skillDir + "/SKILL.md"
			full := filepath.Join(dir, conflict)
			kept := filepath.Join(outside, "SKILL.md")
			switch name {
			case "committed executable":
				conflict = binDir + "/audit"
				if err := os.Mkdir(filepath.Join(dir, binDir), 0o700); err != nil {
					t.Fatal(err)
				}
				writeFixture(t, dir, conflict, "#!/bin/sh\necho planted\n", 0o700)
				kept = filepath.Join(dir, conflict)
			case "linked directory":
				kept = filepath.Join(outside, "remediate", "SKILL.md")
				if err := os.Rename(filepath.Dir(full), filepath.Dir(kept)); err != nil {
					t.Fatal(err)
				}
				symlink(t, filepath.Dir(kept), filepath.Dir(full))
			default:
				if err := os.Rename(full, kept); err != nil {
					t.Fatal(err)
				}
				link := os.Symlink
				if name == "hard link" {
					link = os.Link
				}
				if err := link(kept, full); err != nil {
					t.Fatal(err)
				}
			}
			before := snapshot(t, dir)
			if got := installError(t, source, dir, "install"); !strings.Contains(got, conflict) {
				t.Errorf("refusal omits %s: %s", conflict, got)
			}
			assertUnchanged(t, dir, before)
			invoke(t, source, dir, "remove", "--detected")
			if _, err := os.Stat(kept); err != nil {
				t.Errorf("remove deleted a file that is not adopted: %v", err)
			}
		})
	}
}
