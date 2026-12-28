// Package checkout reads the Maven projects of a directory for the check commands of this module.
package checkout

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"example.test/resolver/mavenproject"
)

// Read returns every POM file below a directory, by its path there, and the projects that they
// make. It refuses an output directory that is inside the directory.
func Read(dir, out string) (map[string][]byte, []mavenproject.Project, error) {
	if err := outsideOf(dir, out); err != nil {
		return nil, nil, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, nil, err
	}
	defer root.Close()
	files, err := findFiles(root)
	if err != nil {
		return nil, nil, err
	}
	return files, discover(root, files), nil
}

// outsideOf refuses an output directory inside the project.
func outsideOf(dir, out string) error {
	from, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	to, err := filepath.Abs(out)
	if err != nil {
		return err
	}
	if relative, err := filepath.Rel(from, to); err == nil && filepath.IsLocal(relative) {
		return errors.New("the output directory is inside the project")
	}
	return nil
}

// skipped are the directories that Audit's discovery passes over.
var skipped = []string{".zazzles", "node_modules", "vendor", ".git", ".venv", "venv", "site-packages", ".next", ".nuxt",
	".svelte-kit", ".turbo", ".cache", "dist", "build", "out", "coverage"}

func findFiles(root *os.Root) (map[string][]byte, error) {
	files := map[string][]byte{}
	err := fs.WalkDir(root.FS(), ".", func(path string, entry fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case entry.IsDir() && path != "." && slices.Contains(skipped, entry.Name()):
			return fs.SkipDir
		case entry.Name() == "pom.xml":
			if data, ok := readFile(root, path); ok {
				files[path] = data
			}
		}
		return nil
	})
	return files, err
}

// readFile reads a regular file below the root. It stops after the size that the resolver takes,
// which then refuses the file.
func readFile(root *os.Root, path string) ([]byte, bool) {
	info, err := root.Stat(filepath.FromSlash(path))
	if err != nil || !info.Mode().IsRegular() {
		return nil, false
	}
	file, err := root.Open(filepath.FromSlash(path))
	if err != nil {
		return nil, false
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, 8<<20+1))
	return data, err == nil
}

// discover reads the files that a listing or a parent's path names until there is none to add.
func discover(root *os.Root, files map[string][]byte) []mavenproject.Project {
	for {
		projects, unread := mavenproject.Discover(files)
		added := false
		for _, path := range unread {
			if data, ok := readFile(root, path); ok {
				files[path], added = data, true
			}
		}
		if !added {
			return projects
		}
	}
}
