package review

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/zazzcode/zazzles/agent/internal/codescan"
)

const (
	maxAppFile   = 16 << 20
	maxCopyFiles = 64
	maxCopyBytes = 64 << 20
)

// application is the checkout an item's paths are relative to. It is only
// read: os.Root refuses a path that leaves it.
type application struct {
	dir  string
	root *os.Root
}

func openApplication(dir string) (*application, error) {
	if !filepath.IsAbs(dir) || filepath.Clean(dir) != dir {
		return nil, errors.New("application must be a clean absolute path")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("application unavailable: %w", err)
	}
	return &application{dir: dir, root: root}, nil
}

func (a *application) close() {
	if a != nil {
		a.root.Close()
	}
}

// read returns a regular file of the application. No path component may be
// a link, so a read never leaves the application by a link.
func (a *application) read(rel string) ([]byte, error) {
	if err := relPath(rel); err != nil {
		return nil, err
	}
	parts := strings.Split(rel, "/")
	for n := range parts {
		info, err := a.root.Lstat(path.Join(parts[:n+1]...))
		if err != nil {
			return nil, err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("%s: links are refused", rel)
		}
		if n == len(parts)-1 && (!info.Mode().IsRegular() || info.Size() > maxAppFile) {
			return nil, fmt.Errorf("%s: a regular file of at most 16 MiB is required", rel)
		}
	}
	f, err := a.root.Open(rel)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxAppFile+1))
	if err != nil || len(data) > maxAppFile {
		return nil, fmt.Errorf("%s: unreadable or too large", rel)
	}
	return data, nil
}

// operationText reads the operation's lines while its file still has the
// digest the scanner recorded. Otherwise the text is unknown.
func (a *application) operationText(p codescan.SavedItem) *string {
	if a == nil || p.OperationPath == nil || p.OperationSHA == nil || p.OperationStart < 1 || p.OperationEnd < p.OperationStart {
		return nil
	}
	data, err := a.read(*p.OperationPath)
	if err != nil || digest(data) != *p.OperationSHA {
		return nil
	}
	lines := strings.SplitAfter(string(data), "\n")
	if p.OperationEnd > len(lines) {
		return nil
	}
	t := strings.TrimRight(strings.Join(lines[p.OperationStart-1:p.OperationEnd], ""), "\n")
	if text(t, 20000, true) != nil {
		return nil
	}
	return &t
}

// contains reports whether a file of the application still holds the text.
// An unreadable file does not.
func (a *application) contains(rel, want string) bool {
	data, err := a.read(rel)
	return err == nil && strings.Contains(string(data), want)
}

// copyFiles copies the named files into DIR/copies/SEQ before the attempt
// line is written. A crash leaves at most an unreferenced copy that the next
// start with this number replaces.
func copyFiles(a *application, dir string, seq int, files []string) ([]copyRef, error) {
	if len(files) == 0 || len(files) > maxCopyFiles {
		return nil, fmt.Errorf("start names 1 to %d application files to copy", maxCopyFiles)
	}
	realLog, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return nil, err
	}
	realApp, err := filepath.EvalSymlinks(a.dir)
	if err != nil {
		return nil, err
	}
	base := filepath.Join(dir, copiesDir)
	if err := os.Mkdir(base, 0o700); err != nil && !errors.Is(err, os.ErrExist) {
		return nil, err
	}
	if info, err := os.Lstat(base); err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("damaged log: copies is not a directory")
	}
	target := filepath.Join(base, strconv.Itoa(seq))
	if err := os.RemoveAll(target); err != nil {
		return nil, err
	}
	var refs []copyRef
	total := 0
	for _, rel := range files {
		inLog, _ := filepath.Rel(realLog, filepath.Join(realApp, filepath.FromSlash(rel)))
		if inLog != ".." && !strings.HasPrefix(inLog, ".."+string(filepath.Separator)) {
			return nil, fmt.Errorf("%s is inside the log directory", rel)
		}
		data, err := a.read(rel)
		if err != nil {
			return nil, err
		}
		if total += len(data); total > maxCopyBytes {
			return nil, errors.New("the copies exceed 64 MiB")
		}
		dest := filepath.Join(target, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dest), 0o700); err != nil {
			return nil, err
		}
		if err := writeNew(dest, data); err != nil {
			return nil, err
		}
		sum := sha256.Sum256(data)
		refs = append(refs, copyRef{Path: rel, SHA256: hex.EncodeToString(sum[:]), Bytes: int64(len(data))})
	}
	return refs, nil
}
