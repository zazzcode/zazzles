package nativecandidate

import (
	"context"
	"errors"
	"io"
	"os/exec"
	"strings"
)

type gitCommand func(...string) (string, error)

func newGitCommand(ctx context.Context, target string) (gitCommand, error) {
	git, err := exec.LookPath("git")
	if err != nil {
		return nil, err
	}
	exe, err := (AuditClient{Binary: git}).trusted(target)
	if err != nil {
		return nil, err
	}
	return func(args ...string) (string, error) {
		opts := []string{"-C", target, "--literal-pathspecs", "-c", "core.fsmonitor=false", "-c", "core.hooksPath=/dev/null"}
		call, cancel := context.WithCancel(ctx)
		defer cancel()
		proc := exec.CommandContext(call, exe.Binary, append(opts, args...)...)
		proc.Env = []string{"PATH=/usr/bin:/bin", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_OPTIONAL_LOCKS=0", "GIT_NO_REPLACE_OBJECTS=1"}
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
	}, nil
}

func safeGitStatus(runGit gitCommand) (string, error) {
	config, err := runGit("config", "--includes", "--null", "--list")
	if err != nil || checkGitConversionConfig(config) != nil {
		return "", errors.New("Git conversion filters prevent exact worktree verification")
	}
	index, err := runGit("ls-files", "-v", "-z")
	if err != nil || checkVisibleIndex(index) != nil {
		return "", errors.New("Git index flags prevent exact worktree verification")
	}
	return runGit("status", "--porcelain=v1", "-z", "--untracked-files=all", "--ignore-submodules=none", "--no-renames")
}

func trackedGitInputs(runGit gitCommand, tree string, names []string) (map[string]string, error) {
	listing, err := runGit(append([]string{"ls-tree", "-rz", tree, "--"}, names...)...)
	if err != nil {
		return nil, err
	}
	blobs := make(map[string]string, len(names))
	for _, record := range strings.Split(strings.TrimSuffix(listing, "\x00"), "\x00") {
		header, name, ok := strings.Cut(record, "\t")
		fields := strings.Fields(header)
		if !ok || len(fields) != 3 || (fields[0] != "100644" && fields[0] != "100755") ||
			fields[1] != "blob" || !parentID.MatchString(fields[2]) {
			return nil, errors.New("candidate input is not a regular tracked file")
		}
		blobs[name] = fields[2]
	}
	for _, name := range names {
		if blobs[name] == "" {
			return nil, errors.New("candidate input is not present in the reviewed tree")
		}
	}
	return blobs, nil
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
