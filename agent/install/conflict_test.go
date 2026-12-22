package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func pullFixture(t *testing.T, dir string) {
	t.Helper()
	shellFixture(t, dir, "umask 022 && exec git pull --quiet --ff-only")
}

func deleteFixture(t *testing.T, dir string, names ...string) {
	t.Helper()
	for _, name := range names {
		if err := os.Remove(filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
}

// TestDeleteConflictThenInstall follows the advice of the refusal when the
// edit is committed, so that Git cannot restore the installed bytes.
func TestDeleteConflictThenInstall(t *testing.T) {
	const advice = "Move or delete each listed file, then run the same command again"
	edited := skillDir + recoveryCard
	for _, installed := range []bool{false, true} {
		name := "clone"
		if installed {
			name = "installed checkout"
		}
		t.Run(name, func(t *testing.T) {
			origin, source := committedInstall(t)
			dir := cloneFixture(t, origin, "022")
			if installed {
				invoke(t, source, dir, "install", "--detected")
			}
			writeFixture(t, origin, edited, "# Formatted\n", 0o644)
			commitFixture(t, origin)
			pullFixture(t, dir)
			for _, installer := range []string{source, nextSource(t)} {
				got := installError(t, installer, dir, "install")
				if !strings.Contains(got, advice) || !strings.Contains(got, edited+" was edited after installation") {
					t.Fatalf("refusal = %q", got)
				}
			}
			deleteFixture(t, dir, edited)
			preview := invoke(t, source, dir, "install", "--detected", "--dry-run")
			if !strings.Contains(preview, "would add "+edited) {
				t.Errorf("preview omits the missing file:\n%s", preview)
			}
			assertAbsent(t, dir, edited)
			invoke(t, source, dir, "install", "--detected")
			invoke(t, source, dir, "verify", "--detected")
			assertContents(t, dir, edited, "# Recover the run\n")
		})
	}
}

// The advice holds for every path that a refusal can list.
func TestInstallWritesMissingFiles(t *testing.T) {
	origin, source := committedInstall(t)
	missing := []string{recordPath, setupPath, skillDir + "/SKILL.md", binDir + "/audit", binDir + "/.audit"}
	deleteFixture(t, origin, missing...)
	got := installError(t, source, origin, "verify")
	for _, name := range missing {
		if !strings.Contains(got, name+" is missing") {
			t.Errorf("verify omits %s: %s", name, got)
		}
	}
	out := invoke(t, source, origin, "install", "--detected")
	for _, name := range missing {
		if !strings.Contains(out, "add "+name) {
			t.Errorf("install omits %s: %s", name, out)
		}
	}
	invoke(t, source, origin, "verify", "--detected")
	shellFixture(t, origin, `test -z "$(git status --porcelain)"`)

	// An update writes a missing file, and does not miss a removed one.
	deleteFixture(t, origin, skillDir+recoveryCard, skillDir+triageCard)
	invoke(t, nextSource(t), origin, "install", "--detected")
	invoke(t, nextSource(t), origin, "verify", "--detected")
	assertNextGuides(t, origin)
	deleteFixture(t, origin, skillDir+recoveryCard)
	if out := invoke(t, source, origin, "remove", "--detected"); strings.Contains(out, "preserve") {
		t.Errorf("remove preserves a missing file:\n%s", out)
	}
}

// A target can keep one guide directory out of Git, so a pull changes only
// the other one.
func TestPullKeepsInstalledFilesOwned(t *testing.T) {
	origin, source := committedInstall(t)
	writeFixture(t, origin, ".gitignore", ".agents/\n", 0o644)
	gitFixture(t, origin, "rm", "-r", "--quiet", "--cached", ".agents")
	commitFixture(t, origin)
	dir, next := cloneFixture(t, origin, "022"), nextSource(t)
	invoke(t, source, dir, "install", "--detected")
	invoke(t, next, origin, "install", "--detected")
	commitFixture(t, origin)
	pullFixture(t, dir)

	// An edit of a file that only this machine has is still an edit.
	writeFixture(t, dir, skillDir+triageCard, "local edit\n", 0o644)
	invokeFailure(t, next, dir, skillDir+triageCard+" was edited after installation", "install", "--detected")
	writeFixture(t, dir, skillDir+triageCard, "# Triage\n", 0o644)
	invoke(t, next, dir, "install", "--detected")
	invoke(t, next, dir, "verify", "--detected")
	assertNextGuides(t, dir)
}

// guideCommand is the shell block of the installing guide that has the text.
func guideCommand(t *testing.T, text string) string {
	t.Helper()
	for i, block := range strings.Split(readFixture(t, filepath.Join("..", ".."), "docs/agent/installing.md"), "```") {
		if command, ok := strings.CutPrefix(block, "sh\n"); i%2 == 1 && ok && strings.Contains(command, text) {
			return command
		}
	}
	t.Fatalf("the installing guide has no command with %q", text)
	return ""
}

// TestMergeOfTwoBundles runs the merge command of the guide. The branches
// conflict in a guide that both changed, one that both added, and one that
// "ours" changed and "theirs" removed.
func TestMergeOfTwoBundles(t *testing.T) {
	next, other := nextSource(t), fixtureSource(t)
	for name, body := range map[string]string{recoveryCard: "# Other recovery\n", triageCard: "# Other triage\n",
		freshCard: "# Other fresh\n", "/references/other.md": "# Other\n"} {
		writeFixture(t, other, "agent/assets/remediate"+name, body, 0o644)
	}
	command := guideCommand(t, "BRANCH")
	for _, action := range []string{"merge --quiet theirs", "rebase --quiet theirs"} {
		for branch, installer := range map[string]string{"ours": other, "theirs": next} {
			t.Run(action+"/"+branch, func(t *testing.T) {
				dir, _ := committedInstall(t)
				gitFixture(t, dir, "checkout", "--quiet", "-b", "theirs")
				invoke(t, next, dir, "install", "--detected")
				commitFixture(t, dir)
				gitFixture(t, dir, "checkout", "--quiet", "-b", "ours", "HEAD~1")
				invoke(t, other, dir, "install", "--detected")
				commitFixture(t, dir)
				shellFixture(t, dir, "umask 022; ! git "+action+" >/dev/null 2>&1")
				for _, name := range []string{recordPath, skillDir + recoveryCard, skillDir + triageCard, guidesDir + freshCard} {
					shellFixture(t, dir, `git ls-files --unmerged | grep -qF "$1"`, name)
				}
				invokeFailure(t, installer, dir, recordPath, "install", "--detected")

				shellFixture(t, dir, "umask 022\n"+strings.ReplaceAll(command, "BRANCH", branch))
				same := `test -z "$(git ls-files --unmerged)" && git diff --quiet "$1" -- .agents .zazzles && git diff --cached --quiet "$1" -- .agents .zazzles`
				shellFixture(t, dir, same, branch)
				invoke(t, installer, dir, "install", "--detected")
				invoke(t, installer, dir, "verify", "--detected")
				shellFixture(t, dir, same, branch)
			})
		}
	}
}

// A file that only the other bundle has can stay behind in the worktree.
func TestLeftoverOfThisMachineIsOwned(t *testing.T) {
	origin, source := committedInstall(t)
	dir, next := cloneFixture(t, origin, "022"), nextSource(t)
	invoke(t, source, dir, "install", "--detected")
	invoke(t, next, origin, "install", "--detected")
	commitFixture(t, origin)
	pullFixture(t, dir)
	writeFixture(t, dir, skillDir+triageCard, "# Triage\n", 0o644)
	invoke(t, next, dir, "install", "--detected")
	assertNextGuides(t, dir)
}

// TestReplaceDamagedState follows the recovery card.
func TestReplaceDamagedState(t *testing.T) {
	origin, source := committedInstall(t)
	deleteFixture(t, origin, blobDir+"/"+digest([]byte("# Triage\n")))
	for _, action := range []string{"install", "verify"} {
		invokeFailure(t, source, origin, "cannot verify archived", action, "--detected")
	}
	for _, dir := range []string{stateDir, binDir} {
		if err := os.RemoveAll(filepath.Join(origin, dir)); err != nil {
			t.Fatal(err)
		}
	}
	invoke(t, source, origin, "install", "--detected")
	invoke(t, source, origin, "verify", "--detected")
	shellFixture(t, origin, `test -z "$(git status --porcelain)"`)
}

func TestRemoveAfterPull(t *testing.T) {
	origin, source := committedInstall(t)
	dir, next := cloneFixture(t, origin, "022"), nextSource(t)
	invoke(t, source, dir, "install", "--detected")
	invoke(t, next, origin, "install", "--detected")
	commitFixture(t, origin)
	pullFixture(t, dir)
	out := invoke(t, next, dir, "remove", "--detected")
	if strings.Contains(out, "preserve") {
		t.Errorf("remove preserves an unedited file:\n%s", out)
	}
	for _, name := range append(executables(), recordPath, setupPath, skillDir+"/SKILL.md", skillDir+freshCard, guidesDir+freshCard) {
		assertAbsent(t, dir, name)
	}
}
