package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// refuseTrackedState stops when a repository commits files of .zazzles/bin or
// .zazzles/install-state. Those are private to one machine, and a clone could
// otherwise bring its own executables and a transaction that installs them.
func (t target) refuseTrackedState(dir string) error {
	dir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return err
	}
	for at := dir; ; at = filepath.Dir(at) {
		if _, err := os.Lstat(filepath.Join(at, ".git")); !errors.Is(err, fs.ErrNotExist) {
			break
		}
		if at == filepath.Dir(at) {
			return nil
		}
	}
	// The configuration of the repository must not run a command here. Git
	// needs HOME to expand ~ in it. The user's own configuration is not read.
	cmd := exec.Command("/usr/bin/git", "--no-pager", "-c", "core.fsmonitor=false", "-c", "core.hooksPath=/dev/null",
		"-c", "safe.bareRepository=explicit", "ls-files", "-z")
	cmd.Dir = dir
	cmd.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + os.Getenv("HOME"), "LC_ALL=C", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_OPTIONAL_LOCKS=0", "GIT_NO_LAZY_FETCH=1", "GIT_ALLOW_PROTOCOL=", "GIT_TERMINAL_PROMPT=0"}
	var detail strings.Builder
	cmd.Stderr = &detail
	out, err := cmd.Output()
	if err != nil {
		return listError(dir, err, detail.String())
	}
	known := map[string]bool{}
	is := func(name string, private ...string) bool {
		answer, seen := known[name]
		if !seen {
			answer = t.sameName(name, private)
			known[name] = answer
		}
		return answer
	}
	var tracked []string
	for name := range strings.SplitSeq(strings.TrimSuffix(string(out), "\x00"), "\x00") {
		// A submodule or a link has no third part.
		parts := strings.SplitN(name, "/", 3)
		if is(parts[0], ".zazzles") && (len(parts) == 1 || is(".zazzles/"+parts[1], binDir, stateDir)) {
			tracked = append(tracked, fmt.Sprintf("%q", name))
		}
	}
	if len(tracked) == 0 {
		return nil
	}
	return fmt.Errorf("Git tracks %d private installer paths, which only an installation on this machine may write. "+
		"Do not run them. Remove them with git rm, commit, then install again:\n%s", len(tracked), strings.Join(tracked, "\n"))
}

// sameName reports whether a tracked name means one of the private paths. The
// file system decides, because each one has its own rules for case and Unicode.
// Comparing the names covers paths that are not in the work tree.
func (t target) sameName(name string, private []string) bool {
	found, err := t.root.Lstat(name)
	for _, other := range private {
		if strings.EqualFold(name, other) {
			return true
		}
		if want, missing := t.root.Lstat(other); err == nil && missing == nil && os.SameFile(found, want) {
			return true
		}
	}
	return false
}

func listError(dir string, err error, detail string) error {
	if strings.Contains(detail, "dubious ownership") {
		detail = "The repository must belong to the user who runs the installer. Run it as that user or make your own clone. " +
			"safe.directory does not change this."
	}
	return fmt.Errorf("Git cannot list the tracked files of %s, so the private installer state cannot be trusted: %w\n%s", dir, err, detail)
}
