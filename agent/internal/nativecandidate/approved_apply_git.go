//go:build darwin || linux

package nativecandidate

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

func runApprovedTransaction(ctx context.Context, target, hash, tree string, item Item, replacements map[string][]byte) error {
	git, err := exec.LookPath("git")
	if err != nil {
		return err
	}
	exe, err := (AuditClient{Binary: git}).trusted(target)
	if err != nil {
		return err
	}
	runGit := func(args ...string) (string, error) {
		opts := []string{"-C", target, "-c", "core.fsmonitor=false", "-c", "core.hooksPath=/dev/null"}
		call, cancel := context.WithCancel(ctx)
		defer cancel()
		proc := exec.CommandContext(call, exe.Binary, append(opts, args...)...)
		proc.Env = []string{"PATH=/usr/bin:/bin", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_OPTIONAL_LOCKS=0"}
		stdout, err := proc.StdoutPipe()
		if err != nil {
			return "", err
		}
		if err := proc.Start(); err != nil {
			return "", err
		}
		out, readErr := io.ReadAll(io.LimitReader(stdout, documentLimit+1))
		if readErr != nil || len(out) > documentLimit {
			cancel()
		}
		if err := proc.Wait(); err != nil || readErr != nil || len(out) > documentLimit {
			return "", errors.New("could not verify target Git state")
		}
		return string(out), nil
	}
	repo, err := runGit("rev-parse", "--show-toplevel")
	if err != nil || strings.TrimSuffix(repo, "\n") != target {
		return errors.New("apply target must be the root of its worktree")
	}
	gitDir, err := runGit("rev-parse", "--absolute-git-dir")
	if err != nil {
		return err
	}
	gitPath, err := filepath.EvalSymlinks(strings.TrimSuffix(gitDir, "\n"))
	if err != nil || !filepath.IsAbs(gitPath) {
		return errors.New("Git metadata location is unavailable")
	}
	metadata, err := os.OpenRoot(gitPath)
	if err != nil {
		return err
	}
	defer metadata.Close()
	statePath := filepath.Join("zazzles-native", item.Parent)
	if err := metadata.MkdirAll(statePath, 0700); err != nil {
		return err
	}
	state, err := checkedHandle(gitPath, statePath)
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(target)
	if err != nil {
		return err
	}
	defer root.Close()
	return applyReplacementTransaction(ctx, root, state, hash, item, replacements, func(recovery bool) error {
		head, err := runGit("rev-parse", "--verify", "HEAD")
		if err != nil || strings.TrimSuffix(head, "\n") != item.Parent {
			return errors.New("working tree is on a different reviewed parent")
		}
		actualTree, err := runGit("rev-parse", "--verify", "HEAD^{tree}")
		if err != nil || strings.TrimSuffix(actualTree, "\n") != tree {
			return errors.New("reviewed Git tree differs")
		}
		config, err := runGit("config", "--includes", "--null", "--list")
		if err != nil || checkGitConversionConfig(config) != nil {
			return errors.New("Git conversion filters prevent exact worktree verification")
		}
		index, err := runGit("ls-files", "-v", "-z")
		if err != nil || checkVisibleIndex(index) != nil {
			return errors.New("Git index flags prevent exact worktree verification")
		}
		status, err := runGit("status", "--porcelain=v1", "-z", "--untracked-files=all", "--no-renames")
		if err != nil {
			return err
		}
		return checkReviewedStatus(status, state, hash, item, recovery)
	}, nil)
}

func checkReviewedStatus(status, state, hash string, item Item, recovery bool) error {
	if status == "" {
		return nil
	}
	if !recovery {
		return errors.New("working tree is dirty")
	}
	meta, err := os.OpenRoot(state)
	if err != nil {
		return err
	}
	defer meta.Close()
	journal, err := readJournal(meta, "active", hash, item.Changes)
	if err != nil {
		journal, err = readJournal(meta, "complete", hash, item.Changes)
	}
	if err != nil {
		return err
	}
	for _, line := range strings.Split(strings.TrimSuffix(status, "\x00"), "\x00") {
		if strings.HasPrefix(line, " M ") && slices.ContainsFunc(item.Changes, func(change Change) bool {
			return line[3:] == change.Path
		}) {
			continue
		}
		if strings.HasPrefix(line, "?? "+journal.Stage+"/") {
			continue
		}
		return errors.New("working tree contains unrelated changes")
	}
	return nil
}

func checkGitConversionConfig(list string) error {
	for _, field := range strings.Split(list, "\x00") {
		key, _, _ := strings.Cut(field, "\n")
		if strings.HasPrefix(strings.ToLower(key), "filter.") {
			return errors.New("Git configuration contains a conversion filter")
		}
	}
	return nil
}

func checkVisibleIndex(list string) error {
	for _, line := range strings.Split(strings.TrimSuffix(list, "\x00"), "\x00") {
		if line == "" && list == "" {
			continue
		}
		if len(line) < 3 || line[1] != ' ' || line[0] == 'S' || (line[0] >= 'a' && line[0] <= 'z') {
			return errors.New("Git index suppresses worktree inspection")
		}
	}
	return nil
}
