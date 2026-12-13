package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

func lintAll(dir, root string, out io.Writer) (bool, error) {
	if !filepath.IsAbs(root) {
		root = filepath.Join(dir, root)
	}
	info, err := os.Lstat(root)
	if err != nil {
		return false, pathError("inspect directory", root, err)
	}
	if !info.IsDir() {
		return false, fmt.Errorf("expected a directory at %+q", root)
	}
	// Canonical absolute paths keep artifact policy consistent for relative
	// arguments, absolute arguments, and aliases of parent directories.
	repoRoot, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return false, pathError("resolve working directory", dir, err)
	}
	repoRoot, err = filepath.Abs(repoRoot)
	if err != nil {
		return false, pathError("locate working directory", dir, err)
	}
	resolvedRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return false, pathError("resolve directory", root, err)
	}
	root, err = filepath.Abs(resolvedRoot)
	if err != nil {
		return false, pathError("locate directory", resolvedRoot, err)
	}
	tree, err := os.OpenRoot(root)
	if err != nil {
		return false, pathError("open directory", root, err)
	}
	defer tree.Close()

	findings := diagnostics{out: out}
	err = filepath.WalkDir(root, func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return pathError("walk directory", file, err)
		}
		kind := kindForPath(filepath.ToSlash(file))
		if entry.IsDir() || kind == unsupported {
			return nil
		}
		name, err := filepath.Rel(repoRoot, file)
		if err != nil {
			name = file
		}
		report := findings.file(filepath.ToSlash(name))
		if !entry.Type().IsRegular() {
			report(1, "expected a regular text file", false)
			return nil
		}
		relative, err := filepath.Rel(root, file)
		if err != nil {
			return pathError("locate file", file, err)
		}
		return lintWorkingFile(tree, relative, filepath.ToSlash(name), kind, report)
	})
	return findings.errors != 0, err
}

func lintWorkingFile(tree *os.Root, name, reportName string, kind inputKind, report fileReport) error {
	file, err := tree.Open(name)
	if err != nil {
		return pathError("open file", name, err)
	}
	defer file.Close()
	stat, err := file.Stat()
	if err != nil {
		return pathError("inspect file", name, err)
	}
	if !stat.Mode().IsRegular() {
		report(1, "expected a regular text file", false)
		return nil
	}
	limit := kind.byteLimit()
	if stat.Size() > limit {
		report(1, sizeFinding(limit), false)
		return nil
	}
	blob, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil {
		return pathError("read file", name, err)
	}
	if int64(len(blob)) > limit {
		report(1, sizeFinding(limit), false)
		return nil
	}
	lintContent(reportName, kind, blob, nil, report)
	return nil
}

func pathError(action, name string, err error) error {
	var failure *fs.PathError
	if errors.As(err, &failure) {
		err = failure.Err
	}
	return fmt.Errorf("%s %+q: %w", action, name, err)
}
