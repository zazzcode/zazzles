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

// copyExt is a fixed extension that no scanner reads as source.
const copyExt = ".review-copy"

// copyPath names a copy by its content digest; the original path is only in
// the log line, so a scan of a checkout that holds DIR never reads a copy as
// application code.
func copyPath(dir, sum string) string { return filepath.Join(dir, copiesDir, sum+copyExt) }

// secretFile reports names that hold credentials: environment files, keys
// and certificates. It matches whole names and extensions: .env.example and
// a source file such as id_rsa_helper.js are ordinary files.
func secretFile(rel string) bool {
	base := strings.ToLower(path.Base(rel))
	switch base {
	case ".env.example", ".env.sample", ".env.template", ".env.dist":
		return false
	case ".env", "id_rsa", "id_dsa", "id_ecdsa", "id_ed25519", ".netrc", ".pgpass", ".npmrc", ".pypirc":
		return true
	}
	if strings.HasPrefix(base, ".env.") {
		return true
	}
	switch path.Ext(base) {
	case ".pem", ".key", ".crt", ".cer", ".der", ".p12", ".pfx", ".p8", ".jks", ".keystore", ".gpg", ".kdbx":
		return true
	}
	return false
}

// copyFiles copies the named files into DIR/copies before the attempt line
// is written. A crash leaves at most a copy that no line names.
func copyFiles(a *application, dir string, files []string) ([]copyRef, error) {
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
	var refs []copyRef
	total := 0
	seen := map[string]bool{}
	for _, rel := range files {
		if seen[rel] {
			return nil, fmt.Errorf("%s is named twice", rel)
		}
		seen[rel] = true
		if secretFile(rel) {
			return nil, fmt.Errorf("%s may hold credentials and is never copied", rel)
		}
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
		sum := sha256.Sum256(data)
		ref := copyRef{Path: rel, SHA256: hex.EncodeToString(sum[:]), Bytes: int64(len(data))}
		if err := keepCopy(copyPath(dir, ref.SHA256), data, ref.SHA256); err != nil {
			return nil, err
		}
		refs = append(refs, ref)
	}
	return refs, nil
}

// keepCopy writes a copy unless one with the same content exists already.
func keepCopy(name string, data []byte, sum string) error {
	if f, err := openRegular(name, os.O_RDONLY); err == nil {
		have, rerr := io.ReadAll(io.LimitReader(f, maxAppFile+1))
		f.Close()
		if rerr == nil && digest(have) == sum {
			return nil
		}
		if err := os.Remove(name); err != nil {
			return err
		}
	}
	tmp := name + ".tmp"
	os.Remove(tmp)
	if err := writeNew(tmp, data); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, name)
}
