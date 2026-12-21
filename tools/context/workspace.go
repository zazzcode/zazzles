package main

import (
	"crypto/sha256"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	modulePath    = "github.com/zazzcode/zazzles"
	pathsCommand  = "git rev-parse --path-format=absolute --show-toplevel --git-dir --git-common-dir --is-bare-repository HEAD"
	listCommand   = "git worktree list --porcelain -z"
	envCommand    = "go env -json GOMOD GOWORK"
	moduleCommand = "go mod edit -json"
	workCommand   = "go work edit -json"
)

type workspace struct {
	Version int    `json:"version"`
	Root    string `json:"root"`
	Key     string `json:"key"`
	Branch  string `json:"branch"`
	Head    string `json:"head"`
	Module  string `json:"module"`
}

type command func(dir, name string, args ...string) ([]byte, error)

func execute(dir, name string, args ...string) ([]byte, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	// Do not inherit Git directory overrides, credentials or download a toolchain.
	cmd.Env = []string{"GOTOOLCHAIN=local", "GOPROXY=off", "GIT_OPTIONAL_LOCKS=0"}
	for _, key := range []string{"PATH", "HOME", "GOWORK", "GOENV", "GOROOT", "GOPATH", "USERPROFILE", "SystemRoot"} {
		if value, ok := os.LookupEnv(key); ok {
			cmd.Env = append(cmd.Env, key+"="+value)
		}
	}
	return cmd.Output()
}

func inspect(root string, cmd command) (workspace, error) {
	var result workspace
	if !canonical(root) || !filepath.IsAbs(root) {
		return result, errors.New("start at the physical worktree root")
	}
	query := func(fixed string) ([]byte, error) {
		args := strings.Fields(fixed)
		return cmd(root, args[0], args[1:]...)
	}
	data, err := query(pathsCommand)
	paths := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if err != nil || len(paths) != 5 || paths[0] != root || paths[3] != "false" {
		return result, errors.New("expected a linked checkout at the assigned root")
	}
	private, common, head := paths[1], paths[2], paths[4]
	if !linked(root, private, common) {
		return result, errors.New("worktree metadata does not match the sibling layout")
	}
	data, err = query(listCommand)
	branch := registeredBranch(string(data), root, head)
	if err != nil || branch == "" {
		return result, errors.New("checkout is unregistered, detached or changed during inspection")
	}
	if !validModule(root, query) {
		return result, errors.New("expected the Zazzles root module in an isolated Go workspace")
	}
	// Paths cannot contain NUL. Branch and revision are intentionally mutable.
	key := fmt.Sprintf("%x", sha256.Sum256([]byte(root+"\x00"+private)))
	return workspace{Version: 1, Root: root, Key: key, Branch: branch, Head: head, Module: modulePath}, nil
}

func canonical(path string) bool {
	real, err := filepath.EvalSymlinks(path)
	return err == nil && path == real
}

func linked(root, private, common string) bool {
	if common != filepath.Join(filepath.Dir(root), ".bare") || root == common ||
		filepath.Dir(private) != filepath.Join(common, "worktrees") || !canonical(private) {
		return false
	}
	dotGit := filepath.Join(root, ".git")
	back := filepath.Join(private, "gitdir")
	return pointsTo(dotGit, "gitdir: ", private) && pointsTo(back, "", dotGit)
}

func pointsTo(file, prefix, target string) bool {
	info, err := os.Lstat(file)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 65536 {
		return false
	}
	data, err := os.ReadFile(file)
	value, ok := strings.CutPrefix(strings.TrimSuffix(string(data), "\n"), prefix)
	if err != nil || !ok {
		return false
	}
	if !filepath.IsAbs(value) {
		value = filepath.Join(filepath.Dir(file), value)
	}
	return value == target
}

func registeredBranch(list, root, head string) string {
	for record := range strings.SplitSeq(list, "\x00\x00") {
		fields := strings.Split(record, "\x00")
		if len(fields) >= 3 && fields[0] == "worktree "+root && fields[1] == "HEAD "+head {
			if branch, ok := strings.CutPrefix(fields[2], "branch refs/heads/"); ok {
				return branch
			}
		}
	}
	return ""
}

type replacement struct {
	New struct{ Path, Version string }
}

// A module can redirect dependencies even when go.work only lists this root.
// Both accepted Go files live at the root, so relative paths start there.
func localReplacements(root string, rules []replacement) bool {
	for _, rule := range rules {
		if rule.New.Version != "" {
			continue
		}
		path := rule.New.Path
		if path == "" {
			return false
		}
		// Match Go's loader, which joins relative replacements before
		// following symlinks. Also check the original absolute spelling
		// because a symlink followed by ".." can change its destination.
		joined := filepath.Clean(path)
		if !filepath.IsAbs(path) {
			joined = filepath.Join(root, path)
			path = root + string(filepath.Separator) + path
		}
		if !insideRoot(root, joined) || (joined != path && !insideRoot(root, path)) {
			return false
		}
	}
	return true
}

func insideRoot(root, path string) bool {
	physical, err := filepath.EvalSymlinks(path)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(root, physical)
	return err == nil && filepath.IsLocal(rel)
}

func validModule(root string, query func(string) ([]byte, error)) bool {
	var env struct{ GOMOD, GOWORK string }
	data, err := query(envCommand)
	if err != nil || json.Unmarshal(data, &env) != nil || env.GOMOD != filepath.Join(root, "go.mod") || !canonical(env.GOMOD) {
		return false
	}
	if env.GOWORK != "" && env.GOWORK != "off" {
		if env.GOWORK != filepath.Join(root, "go.work") || !canonical(env.GOWORK) {
			return false
		}
		var work struct {
			Use     []struct{ DiskPath string }
			Replace []replacement
		}
		data, err = query(workCommand)
		if err != nil || json.Unmarshal(data, &work) != nil || len(work.Use) != 1 || !localReplacements(root, work.Replace) {
			return false
		}
		path := work.Use[0].DiskPath
		if path != "." && path != root {
			return false
		}
	}
	var mod struct {
		Module  struct{ Path string }
		Replace []replacement
	}
	data, err = query(moduleCommand)
	return err == nil && json.Unmarshal(data, &mod) == nil && mod.Module.Path == modulePath && localReplacements(root, mod.Replace)
}
