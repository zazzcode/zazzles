package run

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
)

// MemberTarget finds the lockfile root that owns a target without a Node lockfile of its own.
func MemberTarget(target string) (root, member string) {
	if _, err := ReadRegular(filepath.Join(target, "package.json")); err != nil {
		return "", ""
	}
	for _, lock := range nodeLockNames {
		if _, err := os.Lstat(filepath.Join(target, lock)); !errors.Is(err, os.ErrNotExist) {
			return "", ""
		}
	}
	repo := target
	for {
		if git, err := os.Lstat(filepath.Join(repo, ".git")); err == nil && (git.IsDir() || git.Mode().IsRegular()) {
			break
		}
		if parent := filepath.Dir(repo); parent != repo {
			repo = parent
		} else {
			return "", ""
		}
	}
	for dir := target; dir != repo; {
		dir = filepath.Dir(dir)
		rel, err := filepath.Rel(dir, target)
		if err != nil {
			return "", ""
		}
		rel = filepath.ToSlash(rel)
		if members, err := pnpmImporters(filepath.Join(dir, "pnpm-lock.yaml")); err == nil && slices.Contains(members, rel) {
			return dir, rel
		}
		if npmLockMember(dir, rel) {
			return dir, rel
		}
	}
	return "", ""
}

func npmLockMember(dir, member string) bool {
	data, err := ReadRegular(filepath.Join(dir, "package.json"))
	var pkg manifest
	if err != nil || json.Unmarshal(data, &pkg) != nil {
		return false
	}
	patterns, ok := npmPatterns(pkg.Workspaces)
	members, valid := matchMembers(".", patterns, []string{member})
	if !ok || !valid || !slices.Contains(members, member) {
		return false
	}
	data, err = ReadRegular(filepath.Join(dir, "package-lock.json"))
	var lock struct{ Packages map[string]json.RawMessage }
	if err != nil || json.Unmarshal(data, &lock) != nil {
		return false
	}
	return lock.Packages[member] != nil
}
