package report

import (
	"io"
	"os"
	"path/filepath"
)

type runFiles struct {
	root *os.Root
	info os.FileInfo
	path string
}

func openRunFiles(dir string) (runFiles, error) {
	dir = filepath.Clean(dir)
	info, err := os.Lstat(dir)
	if err != nil {
		return runFiles{}, runStatError(err)
	}
	if !info.IsDir() {
		return runFiles{}, runFormat("unsafe_file", "run directory is not a real directory")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return runFiles{}, runStatError(err)
	}
	files := runFiles{root: root, info: info, path: dir}
	opened, err := root.Stat(".")
	if err != nil || !os.SameFile(info, opened) {
		root.Close()
		return runFiles{}, runFormat("unsafe_file", "run directory identity changed during open")
	}
	return files, nil
}

func (f runFiles) checkDirectory() error {
	current, err := os.Lstat(f.path)
	if err != nil || !current.IsDir() || !os.SameFile(f.info, current) {
		return runFormat("unsafe_file", "run directory identity changed during read")
	}
	return nil
}

type runFile struct {
	name string
	info os.FileInfo
	data []byte
}

func (f runFiles) checkSnapshots(files ...runFile) error {
	if err := f.checkDirectory(); err != nil {
		return err
	}
	names := make([]string, len(files))
	for i, file := range files {
		names[i] = file.name
	}
	if !f.hasExactNames(names...) {
		return runFormat("unsafe_file", "required artifact name changed during pair validation")
	}
	for _, file := range files {
		current, err := f.root.Lstat(file.name)
		if err != nil || !sameRunFile(file.info, current) {
			return runFormat("unsafe_file", "required artifact changed during pair validation")
		}
	}
	return nil
}

func (f runFiles) read(name string, limit int64, afterOpen func()) (runFile, error) {
	before, err := f.root.Lstat(name)
	if err != nil {
		return runFile{}, runStatError(err)
	}
	if !runRegularFile(before) {
		return runFile{}, runFormat("unsafe_file", "required artifact must be a regular file with one link")
	}
	if !f.hasExactNames(name) {
		return runFile{}, runFormat("incomplete_pair", "required artifact name is absent")
	}
	if before.Size() > limit {
		return runFile{}, runFormat("size_limit", "artifact exceeds byte limit")
	}
	file, err := openRegularRunFile(f.root, name)
	if err != nil {
		return runFile{}, runFormat("unsafe_file", "required artifact changed or failed during open")
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !sameRunFile(before, opened) {
		return runFile{}, runFormat("unsafe_file", "required artifact changed during open")
	}
	if afterOpen != nil {
		afterOpen()
	}
	data := make([]byte, opened.Size())
	if _, err := io.ReadFull(file, data); err != nil {
		return runFile{}, runFormat("unsafe_file", "required artifact shrank or failed during read")
	}
	var excess [1]byte
	if _, err := io.ReadFull(file, excess[:]); err != io.EOF {
		if err != nil {
			return runFile{}, runFormat("unsafe_file", "required artifact read failed")
		}
		if int64(len(data)) == limit {
			return runFile{}, runFormat("size_limit", "artifact exceeds byte limit")
		}
		return runFile{}, runFormat("unsafe_file", "required artifact grew during read")
	}

	after, statErr := file.Stat()
	current, pathErr := f.root.Lstat(name)
	if statErr != nil || pathErr != nil || !sameRunFile(opened, after) || !sameRunFile(opened, current) || int64(len(data)) != opened.Size() {
		return runFile{}, runFormat("unsafe_file", "required artifact changed during read")
	}
	return runFile{name: name, info: after, data: data}, nil
}

// Literal lookup can resolve a differently cased name on some filesystems.
// Verify actual sibling names without reading any unexpected entry.
func (f runFiles) hasExactNames(names ...string) bool {
	dir, err := f.root.Open(".")
	if err != nil {
		return false
	}
	defer dir.Close()
	missing := make(map[string]bool, len(names))
	for _, name := range names {
		missing[name] = true
	}
	for len(missing) != 0 {
		entries, err := dir.Readdirnames(128)
		for _, name := range entries {
			delete(missing, name)
		}
		if err != nil {
			break
		}
	}
	return len(missing) == 0
}

func sameRunFile(a, b os.FileInfo) bool {
	// The content writer can restore mtime, but an in-place rewrite or
	// metadata change still changes inode ctime on supported hosts.
	return runRegularFile(b) && os.SameFile(a, b) && a.Size() == b.Size() &&
		a.ModTime().Equal(b.ModTime()) && a.Mode() == b.Mode() && sameRunChangeTime(a, b)
}
