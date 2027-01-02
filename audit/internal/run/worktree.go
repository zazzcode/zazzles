package run

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/sysenv"
)

// worktreeLimit is the time for all questions to Git together.
const worktreeLimit = 30 * time.Second

// gitlink is the mode of an index entry that names a commit of another repository.
const gitlink = "H 160000 "

// Worktree reports the state of the checkout at target, compared with the commit revision. A
// change in out, the output folder of the run, does not count, and none in the files ours, which Audit
// itself wrote into target. They are relative to it and with slashes. versionFiles are the files that fix
// the installed versions, relative to target and with slashes: one that Git does not track makes
// the checkout dirty, also when Git ignores it. What cannot be found out is model.WorktreeUnknown.
//
// Git never reads the configuration of the target, because that can name programs to start. It
// runs with a private folder that has a configuration of its own and copies of the index and of the
// exclude list. Only the objects are read from the target, and nothing in the target is written.
func Worktree(parent context.Context, vars sysenv.Vars, target, out, revision string, versionFiles []string, ours ...string) string {
	if _, err := os.Lstat(filepath.Join(target, ".git")); errors.Is(err, fs.ErrNotExist) {
		if gitAbove(target) {
			return model.WorktreeUnknown
		}
		return model.WorktreeNoGit
	}
	ctx, cancel := context.WithTimeout(parent, worktreeLimit)
	defer cancel()
	git, remove, err := privateGit(vars, target, revision)
	if err != nil {
		return model.WorktreeUnknown
	}
	defer remove()

	status := []string{"status", "--porcelain", "-z", "--untracked-files=normal", "--ignore-submodules=all", "--"}
	if relative, err := filepath.Rel(target, out); err == nil && relative != "." && within(target, out) {
		ours = append(slices.Clone(ours), filepath.ToSlash(relative))
	}
	for _, name := range ours {
		status = append(status, ":(top,exclude,literal)"+name)
	}
	changes := git(ctx, status...)
	switch {
	case changes.Exit != 0:
		return model.WorktreeUnknown
	case len(changes.Stdout) > 0:
		return model.WorktreeDirty
	case len(changes.Stderr) > 0:
		// Git ends with 0 and a warning when it could not read a folder.
		return model.WorktreeUnknown
	}
	index := git(ctx, "ls-files", "--stage", "-v", "-z")
	if index.Exit != 0 || len(index.Stderr) > 0 {
		return model.WorktreeUnknown
	}
	tracked, unseen := indexEntries(string(index.Stdout))
	for _, name := range versionFiles {
		if !tracked[name] {
			return model.WorktreeDirty
		}
	}
	// No change was found, but not every file was looked at.
	if _, err := os.Lstat(filepath.Join(target, ".gitmodules")); unseen || !errors.Is(err, fs.ErrNotExist) {
		return model.WorktreeUnknown
	}
	return model.WorktreeClean
}

// indexEntries reads the output of git ls-files --stage -v -z: the tracked paths, and whether git
// status passes over one of them. It does for a repository of its own, and for a file marked with
// --skip-worktree, as in a sparse checkout, or with --assume-unchanged. Only H marks no such file.
func indexEntries(output string) (tracked map[string]bool, unseen bool) {
	tracked = map[string]bool{}
	for entry := range strings.SplitSeq(output, "\x00") {
		if about, name, ok := strings.Cut(entry, "\t"); ok {
			tracked[name] = true
			unseen = unseen || !strings.HasPrefix(about, "H ") || strings.HasPrefix(about, gitlink)
		}
	}
	return tracked, unseen
}

// gitAbove reports whether a folder above target can hold a repository that target belongs to.
func gitAbove(target string) bool {
	for dir := filepath.Dir(target); ; dir = filepath.Dir(dir) {
		if _, err := os.Lstat(filepath.Join(dir, ".git")); !errors.Is(err, fs.ErrNotExist) {
			return true
		}
		if dir == filepath.Dir(dir) {
			return false
		}
	}
}

// privateGit returns a function that runs Git on target with a private Git folder, and one that
// removes the folder.
func privateGit(vars sysenv.Vars, target, revision string) (git func(context.Context, ...string) Result, remove func(), err error) {
	if revision == "" {
		return nil, nil, errors.New("no commit")
	}
	tool := CheckedTool{name: "git", dir: target, timeout: worktreeLimit}
	if tool.Path, tool.searchPath = trustedTool(vars, tool.name, target); tool.Path == "" {
		return nil, nil, errors.New("no Git program")
	}
	own, common := GitFolders(target)
	if own == "" {
		return nil, nil, errors.New("no Git folder")
	}
	parent, err := filepath.EvalSymlinks(os.TempDir())
	if err != nil || within(target, parent) {
		return nil, nil, errors.New("the scratch directory must be outside the target")
	}
	scratch, err := os.MkdirTemp(parent, "zazzles-git-audit-")
	if err != nil {
		return nil, nil, err
	}
	remove = func() { os.RemoveAll(scratch) }
	folder := filepath.Join(scratch, "git")
	if err := fillGitFolder(folder, own, common, revision); err != nil {
		remove()
		return nil, nil, err
	}
	tool.env = []string{
		"PATH=" + tool.searchPath, "HOME=" + scratch, "LC_ALL=C",
		"GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_ATTR_NOSYSTEM=1",
		"GIT_OPTIONAL_LOCKS=0", "GIT_NO_LAZY_FETCH=1", "GIT_TERMINAL_PROMPT=0",
	}
	return func(ctx context.Context, args ...string) Result {
		return tool.invoke(ctx, append([]string{"--git-dir=" + folder, "--work-tree=" + target}, args...))
	}, remove, nil
}

// GitFolders finds the Git folder of the checkout at target, and the one that it shares with its
// linked worktrees. They are the same without linked worktrees. Both are "" when there is none.
func GitFolders(target string) (own, common string) {
	own = filepath.Join(target, ".git")
	stat, err := os.Lstat(own)
	if err != nil {
		return "", ""
	}
	if !stat.IsDir() {
		folder, ok := strings.CutPrefix(ReadLine(own), "gitdir: ")
		if !ok || folder == "" {
			return "", ""
		}
		own = relativeTo(target, folder)
	}
	if folder := ReadLine(filepath.Join(own, "commondir")); folder != "" {
		return own, relativeTo(own, folder)
	}
	return own, own
}

// ReadLine returns the text of a small file of a Git folder, or nothing when it cannot be read.
func ReadLine(name string) string {
	data, err := ReadRegular(name)
	if err != nil || len(data) > 8192 {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func relativeTo(base, name string) string {
	if filepath.IsAbs(name) {
		return name
	}
	return filepath.Join(base, name)
}

// fillGitFolder writes a Git folder at the commit revision. The line ends and the executable bit of
// a checkout depend on the computer, so they are no change. The other settings are Git's defaults.
func fillGitFolder(folder, own, common, revision string) error {
	config := "[core]\n\tautocrlf = input\n\tfileMode = false\n"
	if len(revision) == 64 {
		config += "\trepositoryFormatVersion = 1\n[extensions]\n\tobjectFormat = sha256\n"
	}
	for _, dir := range []string{"refs", "info", "objects/info"} {
		if err := os.MkdirAll(filepath.Join(folder, dir), 0o700); err != nil {
			return err
		}
	}
	for name, text := range map[string]string{
		"HEAD": revision, "config": config, "objects/info/alternates": filepath.Join(common, "objects"),
	} {
		if err := os.WriteFile(filepath.Join(folder, name), []byte(text+"\n"), 0o600); err != nil {
			return err
		}
	}
	return errors.Join(copyGitFile(filepath.Join(own, "index"), filepath.Join(folder, "index")),
		copyGitFile(filepath.Join(common, "info", "exclude"), filepath.Join(folder, "info", "exclude")))
}

// copyGitFile copies a file with its time, and nothing when there is none. Git compares the time of
// the index with that of each file: a newer index would hide a change made in the second in which
// the index was written.
func copyGitFile(from, to string) error {
	stat, err := os.Lstat(from)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	data, err := ReadRegular(from)
	if err != nil {
		return err
	}
	if err := os.WriteFile(to, data, 0o600); err != nil {
		return err
	}
	return os.Chtimes(to, stat.ModTime(), stat.ModTime())
}
