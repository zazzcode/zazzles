package nativecandidate

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const maxFileBytes = 32 << 20

// openRegular descends using directory handles so a rename cannot redirect a
// subsequent lookup outside the established root. Compare each opened object
// to its lstat result, including the regular file.
func openRegular(root *os.Root, name string) (*os.File, error) {
	if !validPath(name) || name == "." {
		return nil, errors.New("unsafe input path")
	}
	parts := strings.Split(name, "/")
	dir := root
	for _, part := range parts[:len(parts)-1] {
		info, err := dir.Lstat(part)
		if err != nil || !info.IsDir() {
			return nil, errors.New("input parent is not a directory")
		}
		child, err := dir.OpenRoot(part)
		if err != nil {
			return nil, err
		}
		defer child.Close()
		actual, err := child.Stat(".")
		if err != nil || !os.SameFile(info, actual) {
			return nil, errors.New("input parent changed")
		}
		dir = child
	}
	base := parts[len(parts)-1]
	info, err := dir.Lstat(base)
	if err != nil || !info.Mode().IsRegular() {
		return nil, errors.New("input is not a regular file")
	}
	f, err := dir.Open(base)
	if err != nil {
		return nil, err
	}
	actual, err := f.Stat()
	if err != nil || !os.SameFile(info, actual) {
		f.Close()
		return nil, errors.New("input changed during open")
	}
	return f, nil
}

func readAt(root *os.Root, path string, limit int64) ([]byte, error) {
	f, err := openRegular(root, path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if limit < 0 {
		return nil, errors.New("input budget exhausted")
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || int64(len(data)) > limit {
		return nil, errors.New("input exceeds readable byte limit")
	}
	return data, nil
}

func inside(parent, child string) bool {
	rel, err := filepath.Rel(parent, child)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func sealSnapshot(source, dest string, inputs []Input, limit int64) (err error) {
	info, err := os.Lstat(source)
	if err != nil || !info.IsDir() {
		return errors.New("invalid snapshot source")
	}
	src, err := filepath.EvalSymlinks(source)
	if err != nil {
		return err
	}
	parent, err := filepath.EvalSymlinks(filepath.Dir(dest))
	if err != nil {
		return err
	}
	target := filepath.Join(parent, filepath.Base(dest))
	if inside(src, target) || inside(target, src) {
		return errors.New("overlapping snapshot paths")
	}
	root, err := os.OpenRoot(src)
	if err != nil {
		return err
	}
	defer root.Close()
	actual, err := root.Stat(".")
	if err != nil || !os.SameFile(info, actual) {
		return errors.New("snapshot root changed")
	}
	if err := os.Mkdir(target, 0700); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			os.RemoveAll(target)
		}
	}()
	out, err := os.OpenRoot(target)
	if err != nil {
		return err
	}
	defer out.Close()
	for _, in := range inputs {
		data, err := readAt(root, in.Path, min(limit, maxFileBytes))
		if err != nil {
			return err
		}
		if digest(data) != in.SHA256 {
			return errors.New("input differs from its reviewed preimage")
		}
		limit -= int64(len(data))
		if err := out.MkdirAll(filepath.Dir(in.Path), 0700); err != nil {
			return err
		}
		f, err := out.OpenFile(in.Path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			return err
		}
		_, err = f.Write(data)
		closeErr := f.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}
