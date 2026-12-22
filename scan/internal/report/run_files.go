package report

import (
	"bufio"
	"crypto/sha256"
	"errors"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

type runFiles struct {
	root *os.Root
	info os.FileInfo
	path string
}

// Compare explicit names before normalization. A parent traversal could
// resolve to a different directory through a symlink.
func openExplicitRunFiles(findingsPath, manifestPath string) (runFiles, error) {
	findingsDir, findingsName := filepath.Split(findingsPath)
	manifestDir, manifestName := filepath.Split(manifestPath)
	if findingsName != analysis.RunFindingsName || manifestName != analysis.RunManifestName {
		return runFiles{}, runFormat("incomplete_pair", "explicit paths must name findings.json and scan-run.json")
	}
	for _, dir := range []string{findingsDir, manifestDir} {
		for part := range strings.SplitSeq(filepath.ToSlash(dir), "/") {
			if part == ".." {
				return runFiles{}, runFormat("unsafe_file", "explicit paths cannot contain parent traversal")
			}
		}
	}
	findingsDir, findingsErr := filepath.Abs(findingsDir)
	manifestDir, manifestErr := filepath.Abs(manifestDir)
	if findingsErr != nil || manifestErr != nil {
		return runFiles{}, runFormat("unsafe_file", "cannot resolve explicit run directory")
	}
	if findingsDir != manifestDir {
		return runFiles{}, runFormat("incomplete_pair", "explicit paths must be fixed siblings in the same directory")
	}
	return openRunFiles(findingsDir)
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
	file, opened, err := f.open(name, limit)
	if err != nil {
		return runFile{}, err
	}
	defer file.Close()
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
	read, err := f.unchanged(name, file, opened, int64(len(data)))
	if err != nil {
		return runFile{}, err
	}
	read.data = data
	return read, nil
}

// stream is read for a caller that checks the bytes in passes instead of
// holding them. Every pass reads the one open file from its start and must
// read exactly size bytes with the SHA-256 digest; the file is then checked
// as read checks it. Any failure is an error without a code of its own: the
// caller reads the file with read for the code.
func (f runFiles) stream(name string, limit, size int64, digest string, passes ...func(io.Reader) error) (runFile, error) {
	file, opened, err := f.open(name, limit)
	if err != nil {
		return runFile{}, err
	}
	defer file.Close()
	if opened.Size() != size {
		return runFile{}, errNotAccepted
	}
	for _, pass := range passes {
		h := &countedHash{hash: sha256.New()}
		r := io.TeeReader(bufio.NewReaderSize(io.NewSectionReader(file, 0, size), 1<<20), h)
		err := pass(r)
		if err == nil {
			_, err = io.Copy(io.Discard, r)
		}
		if err != nil {
			return runFile{}, err
		}
		if h.count != size || fmt.Sprintf("%x", h.hash.Sum(nil)) != digest {
			return runFile{}, errNotAccepted
		}
	}
	var excess [1]byte
	if n, err := file.ReadAt(excess[:], size); n != 0 || err != io.EOF {
		return runFile{}, errNotAccepted
	}
	return f.unchanged(name, file, opened, size)
}

var errNotAccepted = errors.New("the passes did not accept the file")

type countedHash struct {
	hash  hash.Hash
	count int64
}

func (h *countedHash) Write(p []byte) (int, error) {
	h.count += int64(len(p))
	return h.hash.Write(p)
}

// open opens a required artifact as read does, before its content.
func (f runFiles) open(name string, limit int64) (*os.File, os.FileInfo, error) {
	before, err := f.root.Lstat(name)
	if err != nil {
		return nil, nil, runStatError(err)
	}
	if !runRegularFile(before) {
		return nil, nil, runFormat("unsafe_file", "required artifact must be a regular file with one link")
	}
	if !f.hasExactNames(name) {
		return nil, nil, runFormat("incomplete_pair", "required artifact name is absent")
	}
	if before.Size() > limit {
		return nil, nil, runFormat("size_limit", "artifact exceeds byte limit")
	}
	file, err := openRegularRunFile(f.root, name)
	if err != nil {
		return nil, nil, runFormat("unsafe_file", "required artifact changed or failed during open")
	}
	opened, err := file.Stat()
	if err != nil || !sameRunFile(before, opened) {
		file.Close()
		return nil, nil, runFormat("unsafe_file", "required artifact changed during open")
	}
	return file, opened, nil
}

// unchanged checks, after the content, that the open file and the name
// still hold the file opened, with n bytes.
func (f runFiles) unchanged(name string, file *os.File, opened os.FileInfo, n int64) (runFile, error) {
	after, statErr := file.Stat()
	current, pathErr := f.root.Lstat(name)
	if statErr != nil || pathErr != nil || !sameRunFile(opened, after) || !sameRunFile(opened, current) || n != opened.Size() {
		return runFile{}, runFormat("unsafe_file", "required artifact changed during read")
	}
	return runFile{name: name, info: after}, nil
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
