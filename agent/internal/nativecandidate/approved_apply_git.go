//go:build darwin || linux

package nativecandidate

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func runApprovedTransaction(ctx context.Context, target, hash, tree string, item Item, replacements map[string][]byte) error {
	runGit, err := newGitCommand(ctx, target)
	if err != nil {
		return err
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
		names := make([]string, len(item.Changes))
		for i, change := range item.Changes {
			names[i] = change.Path
		}
		if _, err := trackedGitInputs(runGit, tree, names); err != nil {
			return err
		}
		status, err := safeGitStatus(runGit)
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
