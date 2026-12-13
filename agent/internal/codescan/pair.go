package codescan

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
)

type fileSnapshot struct {
	data []byte
	info fs.FileInfo
}

type bundle struct {
	findings, manifest []byte
}

func readBundle(path string, b *budget) (bundle, error) {
	if b.captures >= maxCaptures {
		return bundle{}, errors.New("size_limit: too many captures")
	}
	b.captures++
	root, observed, err := openDirectory(path)
	if err != nil {
		return bundle{}, err
	}
	defer root.Close()
	m, err := readSibling(root, "scan-run.json", maxManifest, b)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return bundle{}, err
	}
	f, err := readSibling(root, "findings.json", maxFindings, b)
	if errors.Is(err, fs.ErrNotExist) {
		return bundle{}, errors.New("incomplete_pair: findings are missing")
	}
	if err != nil {
		return bundle{}, err
	}
	if err := checkSibling(root, "findings.json", f.info); err != nil {
		return bundle{}, err
	}
	if err := checkSibling(root, "scan-run.json", m.info); err != nil {
		return bundle{}, err
	}
	current, err := os.Lstat(filepath.Clean(path))
	if err != nil || !sameFileSnapshot(current, observed) {
		return bundle{}, errors.New("unsafe_file: bundle directory changed")
	}
	return bundle{f.data, m.data}, nil
}

func openDirectory(path string) (*os.Root, fs.FileInfo, error) {
	clean := filepath.Clean(path)
	info, err := os.Lstat(clean)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil, fs.ErrNotExist
		}
		return nil, nil, errors.New("unsafe_file: cannot access bundle directory")
	}
	if !info.IsDir() {
		return nil, nil, errors.New("unsafe_file: expected a real bundle directory")
	}
	root, err := os.OpenRoot(clean)
	if err != nil {
		return nil, nil, errors.New("unsafe_file: cannot open bundle directory")
	}
	opened, err := root.Stat(".")
	if err != nil || !sameFileSnapshot(info, opened) {
		root.Close()
		return nil, nil, errors.New("unsafe_file: bundle directory changed")
	}
	return root, info, nil
}

func exactSibling(root *os.Root, name string) (bool, error) {
	dir, err := root.Open(".")
	if err != nil {
		return false, errors.New("unsafe_file: cannot list artifact directory")
	}
	defer dir.Close()
	for {
		names, err := dir.Readdirnames(128)
		for _, n := range names {
			if n == name {
				return true, nil
			}
		}
		if errors.Is(err, io.EOF) {
			return false, nil
		}
		if err != nil {
			return false, errors.New("unsafe_file: cannot list artifact directory")
		}
	}
}

func readSibling(root *os.Root, name string, limit int, b *budget) (fileSnapshot, error) {
	exact, err := exactSibling(root, name)
	if err != nil {
		return fileSnapshot{}, err
	}
	if !exact {
		return fileSnapshot{}, fs.ErrNotExist
	}
	info, err := root.Lstat(name)
	if err != nil || !safeRegular(info) {
		return fileSnapshot{}, errors.New("unsafe_file: unsafe artifact")
	}
	if info.Size() < 0 || info.Size() > int64(limit) || b != nil && info.Size() > maxPairBytes-b.bytes {
		return fileSnapshot{}, errors.New("size_limit: artifact exceeds byte limit")
	}
	f, err := openArtifact(root, name)
	if err != nil {
		return fileSnapshot{}, errors.New("unsafe_file: cannot open artifact")
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !safeRegular(opened) || !sameFileSnapshot(info, opened) {
		return fileSnapshot{}, errors.New("unsafe_file: artifact changed")
	}
	data := make([]byte, int(opened.Size()))
	if _, err := io.ReadFull(f, data); err != nil {
		return fileSnapshot{}, errors.New("unsafe_file: artifact changed during read")
	}
	var extra [1]byte
	if n, err := f.Read(extra[:]); n != 0 || err != io.EOF {
		if n > 0 && opened.Size() == int64(limit) {
			return fileSnapshot{}, errors.New("size_limit: artifact grew beyond limit")
		}
		return fileSnapshot{}, errors.New("unsafe_file: artifact grew during read")
	}
	after, err := f.Stat()
	if err != nil || !sameFileSnapshot(opened, after) {
		return fileSnapshot{}, errors.New("unsafe_file: artifact changed during read")
	}
	if err := checkSibling(root, name, opened); err != nil {
		return fileSnapshot{}, err
	}
	if b != nil {
		b.bytes += int64(len(data))
	}
	return fileSnapshot{data, opened}, nil
}

func checkSibling(root *os.Root, name string, prior fs.FileInfo) error {
	exact, err := exactSibling(root, name)
	if err != nil {
		return err
	}
	if prior == nil && !exact {
		return nil
	}
	if !exact || prior == nil {
		return errors.New("unsafe_file: artifact name changed")
	}
	now, err := root.Lstat(name)
	if err != nil || !safeRegular(now) || !sameFileSnapshot(prior, now) {
		return errors.New("unsafe_file: artifact changed")
	}
	return nil
}

func safeRegular(info fs.FileInfo) bool {
	if info == nil || !info.Mode().IsRegular() {
		return false
	}
	stat := nativeStat(info)
	if !stat.IsValid() {
		return false
	}
	n := stat.FieldByName("Nlink")
	return n.IsValid() && n.CanUint() && n.Uint() == 1
}

func nativeStat(info fs.FileInfo) reflect.Value {
	value := reflect.ValueOf(info.Sys())
	if value.Kind() == reflect.Pointer && !value.IsNil() {
		value = value.Elem()
	}
	if value.Kind() != reflect.Struct {
		return reflect.Value{}
	}
	return value
}

func sameFileSnapshot(a, b fs.FileInfo) bool {
	if !os.SameFile(a, b) || a.Mode() != b.Mode() || a.Size() != b.Size() || !a.ModTime().Equal(b.ModTime()) {
		return false
	}
	x, y := nativeStat(a), nativeStat(b)
	if !x.IsValid() || !y.IsValid() {
		return false
	}
	for _, field := range []string{"Ctim", "Ctimespec", "Ctime"} {
		u, v := x.FieldByName(field), y.FieldByName(field)
		if u.IsValid() && v.IsValid() && u.CanInterface() && v.CanInterface() {
			return reflect.DeepEqual(u.Interface(), v.Interface())
		}
	}
	return false
}

func readRequest(path string) (Request, error) {
	dir, name := filepath.Split(filepath.Clean(path))
	if name == "" || name == "." || name == ".." {
		return Request{}, errors.New("invalid_schema: request filename required")
	}
	if dir == "" {
		dir = "."
	}
	root, _, err := openDirectory(dir)
	if err != nil {
		return Request{}, errors.New("unsafe_file: request directory is unavailable")
	}
	defer root.Close()
	f, err := readSibling(root, name, maxRequest, nil)
	if err != nil {
		return Request{}, err
	}
	var req Request
	b := budget{}
	if err := strictJSON(f.data, &req, &b); err != nil {
		return Request{}, err
	}
	if err := checkRequestKeys(f.data); err != nil {
		return Request{}, err
	}
	return req, nil
}

func safePath(path string) bool {
	if path == "" || strings.ContainsAny(path, "\\:\x00") {
		return false
	}
	for part := range strings.SplitSeq(path, "/") {
		if part == "" || part == "." || part == ".." || strings.ContainsFunc(part, func(r rune) bool { return r < ' ' || r == 127 }) {
			return false
		}
	}
	return true
}
