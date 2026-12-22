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
func refuseTrackedState(dir string) error {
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
	// The configuration of the repository must not run a command here.
	cmd := exec.Command("/usr/bin/git", "--no-pager", "-c", "core.fsmonitor=false", "-c", "core.hooksPath=/dev/null",
		"-c", "safe.bareRepository=explicit", "ls-files", "-z")
	cmd.Dir = dir
	cmd.Env = []string{"PATH=/usr/bin:/bin", "LC_ALL=C", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_OPTIONAL_LOCKS=0", "GIT_NO_LAZY_FETCH=1", "GIT_ALLOW_PROTOCOL=", "GIT_TERMINAL_PROMPT=0"}
	var detail strings.Builder
	cmd.Stderr = &detail
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("Git cannot list the tracked files of %s, so the private installer state cannot be trusted: %w\n%s", dir, err, detail.String())
	}
	var tracked []string
	for name := range strings.SplitSeq(string(out), "\x00") {
		// Compare without case, as the file system may, and name a submodule.
		parts := strings.SplitN(name, "/", 3)
		if strings.EqualFold(parts[0], ".zazzles") &&
			(len(parts) == 1 || strings.EqualFold(parts[1], "bin") || strings.EqualFold(parts[1], "install-state")) {
			tracked = append(tracked, fmt.Sprintf("%q", name))
		}
	}
	if len(tracked) == 0 {
		return nil
	}
	return fmt.Errorf("Git tracks %d private installer paths, which only an installation on this machine may write. "+
		"Do not run them. Remove them with git rm, commit, then install again:\n%s", len(tracked), strings.Join(tracked, "\n"))
}
