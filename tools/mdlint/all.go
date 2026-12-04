package main

import (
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
		return false, err
	}
	if !info.IsDir() {
		return false, fmt.Errorf("expected a directory at %+q", root)
	}

	found := false
	err = filepath.WalkDir(root, func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !isMarkdown(filepath.ToSlash(file)) {
			return nil
		}
		name, err := filepath.Rel(dir, file)
		if err != nil {
			name = file
		}
		report := func(line int, message string) {
			fmt.Fprintf(out, "%+q:%d: %s\n", filepath.ToSlash(name), line, message)
			found = true
		}
		if !entry.Type().IsRegular() {
			report(1, "expected a regular Markdown or agent rules file")
			return nil
		}
		blob, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		lintLines(blob, nil, report)
		return nil
	})
	return found, err
}
