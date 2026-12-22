package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"syscall"
)

type target struct {
	root *os.Root
}

type fingerprint struct {
	Digest string      `json:"sha256"`
	Mode   fs.FileMode `json:"mode"`
}

// errMissing marks a managed path without a file. There is nothing to lose
// there, so a write creates the file again.
var errMissing = errors.New("is missing")

const cloneAdvice = "in a clone, make a new clone under umask 022"

// sharedMode reads 0664 as 0644. Git keeps only the executable bit, so a
// checkout under umask 002 gives that mode to the same committed file.
func sharedMode(mode fs.FileMode) fs.FileMode {
	if mode == 0o664 {
		return 0o644
	}
	return mode
}

func digest(contents []byte) string {
	sum := sha256.Sum256(contents)
	return hex.EncodeToString(sum[:])
}

func (t target) checkDirectories(dir string) error {
	if dir == "." {
		return nil
	}
	if err := t.checkDirectories(path.Dir(dir)); err != nil {
		return err
	}
	info, err := t.root.Lstat(dir)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a real directory", dir)
	}
	if directoryMode(dir) == 0o700 {
		stat, ok := info.Sys().(*syscall.Stat_t)
		owned := ok && int(stat.Uid) == os.Geteuid()
		if dir == runsDir || dir == ephemeralDir {
			mode := info.Mode().Perm()
			if !owned || mode&0o700 != 0o700 || mode&0o022 != 0 {
				return fmt.Errorf("%s must be accessible to its owner and writable only by that owner", dir)
			}
		} else if !owned || info.Mode() != fs.ModeDir|0o700 {
			return fmt.Errorf("%s must be user-owned with mode 0700", dir)
		}
	}
	return nil
}

func (t target) makeDirectories(dir string) error {
	err := t.checkDirectories(dir)
	if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := t.makeDirectories(path.Dir(dir)); err != nil {
		return err
	}
	if err := t.root.Mkdir(dir, directoryMode(dir)); err != nil && !errors.Is(err, fs.ErrExist) {
		return err
	}
	if err := t.checkDirectories(dir); err != nil {
		return err
	}
	return t.syncDirectory(path.Dir(dir))
}

func directoryMode(dir string) fs.FileMode {
	switch dir {
	case binDir, stateDir, blobDir, runsDir, ephemeralDir:
		return 0o700
	default:
		return 0o755
	}
}

func regular(info fs.FileInfo) bool {
	stat, ok := info.Sys().(*syscall.Stat_t)
	return ok && info.Mode().IsRegular() && stat.Nlink == 1 && int(stat.Uid) == os.Geteuid()
}

func (t target) openRegular(name string) (*os.File, error) {
	if err := t.checkDirectories(path.Dir(name)); err != nil {
		return nil, err
	}
	listed, err := t.root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !regular(listed) {
		return nil, fmt.Errorf("%s must be a user-owned regular file with one link", name)
	}
	f, err := t.root.OpenFile(name, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	opened, err := f.Stat()
	if err != nil || !regular(opened) || !os.SameFile(listed, opened) {
		f.Close()
		return nil, fmt.Errorf("%s changed during inspection", name)
	}
	return f, nil
}

func (t target) fingerprint(name string) (*fingerprint, error) {
	f, err := t.openRegular(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	hash := sha256.New()
	if info.Size() > maxBundleFile {
		return nil, fmt.Errorf("%s exceeds the supported size", name)
	}
	size, err := io.Copy(hash, io.LimitReader(f, maxBundleFile+1))
	if err != nil {
		return nil, err
	}
	if size > maxBundleFile {
		return nil, fmt.Errorf("%s exceeds the supported size", name)
	}
	return &fingerprint{Digest: hex.EncodeToString(hash.Sum(nil)), Mode: sharedMode(info.Mode())}, nil
}

func (t target) read(name string, mode fs.FileMode, limit int64) ([]byte, error) {
	f, err := t.openRegular(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if sharedMode(info.Mode()) != mode {
		return nil, fmt.Errorf("%s must have mode %04o", name, mode)
	}
	body, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err == nil && int64(len(body)) > limit {
		err = fmt.Errorf("%s exceeds the supported size", name)
	}
	return body, err
}

func equalFile(a, b *fingerprint) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func (t target) require(name string, expected *fingerprint) error {
	found, err := t.fingerprint(name)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	switch {
	case equalFile(found, expected):
		return nil
	case expected == nil:
		return fmt.Errorf("%s exists, but the installer has no record of it", name)
	case found == nil:
		return fmt.Errorf("%s %w", name, errMissing)
	case found.Digest == expected.Digest:
		return modeConflict(name, found.Mode, expected.Mode)
	default:
		return fmt.Errorf("%s was edited after installation", name)
	}
}

func modeConflict(name string, found, expected fs.FileMode) error {
	mode := fmt.Sprintf("%04o", found.Perm())
	if found != found.Perm() {
		mode += " (" + found.String() + ")"
	}
	return fmt.Errorf("%s has mode %s, expected %04o", name, mode, expected)
}

// replace stages beside the destination so recovery observes either full version.
func (t target) replace(name string, expected *fingerprint, body []byte, mode fs.FileMode) error {
	dir := path.Dir(name)
	if err := t.makeDirectories(dir); err != nil {
		return err
	}
	tmp := path.Join(dir, ".install-"+rand.Text())
	f, err := t.root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer t.root.Remove(tmp)
	writeErr := stageFile(f, body, mode)
	if closeErr := f.Close(); writeErr != nil || closeErr != nil {
		return errors.Join(writeErr, closeErr)
	}
	if err := t.require(name, expected); err != nil {
		return err
	}
	if err := t.publish(tmp, name, expected); err != nil {
		return err
	}
	return t.syncDirectory(dir)
}

// A concurrent first creation must never be overwritten by installation.
func (t target) publish(tmp, name string, expected *fingerprint) error {
	if expected != nil {
		return t.root.Rename(tmp, name)
	}
	return t.publishNew(tmp, name)
}

func stageFile(f *os.File, body []byte, mode fs.FileMode) error {
	if _, err := f.Write(body); err != nil {
		return err
	}
	if err := f.Chmod(mode); err != nil {
		return err
	}
	return f.Sync()
}

func (t target) remove(name string, expected *fingerprint) error {
	if err := t.require(name, expected); err != nil {
		return err
	}
	if err := t.root.Remove(name); err != nil {
		return err
	}
	return t.syncDirectory(path.Dir(name))
}

func (t target) syncDirectory(dir string) error {
	f, err := t.root.Open(dir)
	if err != nil {
		return err
	}
	defer f.Close()
	return f.Sync()
}

func (t target) acquire() (func(), error) {
	if err := t.makeDirectories(stateDir); err != nil {
		return nil, err
	}
	const name = stateDir + "/lock"
	f, err := t.root.OpenFile(name, os.O_CREATE|os.O_RDWR|syscall.O_NONBLOCK|syscall.O_NOFOLLOW, 0o600)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err != nil || !regular(info) || info.Mode() != 0o600 {
		f.Close()
		return nil, fmt.Errorf("%s must be a private regular file", name)
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil, fmt.Errorf("acquire installation lock: %w", err)
	}
	return func() { f.Close() }, nil
}

func openTarget(dir string) (target, error) {
	dir = filepath.Clean(dir)
	info, err := os.Lstat(dir)
	if err != nil {
		return target{}, err
	}
	if !info.IsDir() {
		return target{}, fmt.Errorf("%s is not a real target directory", dir)
	}
	root, err := os.OpenRoot(dir)
	return target{root: root}, err
}
