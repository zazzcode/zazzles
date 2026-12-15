package review

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/zazzcode/zazzles/agent/internal/input"
)

// Files of a log directory. Every command except init and schema needs all
// three; only init creates them.
const (
	logFile    = "log.jsonl"
	headFile   = "head"
	lockFile   = "lock"
	reportFile = "REPORT.md"
	copiesDir  = "copies"
	maxLog     = 64 << 20
	zeroDigest = "0000000000000000000000000000000000000000000000000000000000000000"
)

// store is an open, locked and verified log. Lines are in sequence order.
type store struct {
	dir   string
	lock  *os.File
	lines []line
	raw   [][]byte
	size  int64
	now   func() time.Time
}

type head struct {
	Seq    int    `json:"seq"`
	SHA256 string `json:"sha256"`
}

// checkDir requires an absolute path to a private directory that is not a link.
func checkDir(dir string) error {
	if !filepath.IsAbs(dir) || filepath.Clean(dir) != dir {
		return errors.New("log directory must be a clean absolute path")
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return fmt.Errorf("log directory unavailable: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return errors.New("log directory must be a directory, not a link")
	}
	if info.Mode().Perm()&0o077 != 0 {
		return errors.New("log directory must be private (mode 0700)")
	}
	return nil
}

// create makes a new log whose first line is first. It refuses an existing
// path and removes what it made when a step fails.
func create(dir string, first line, now func() time.Time) (err error) {
	if !filepath.IsAbs(dir) || filepath.Clean(dir) != dir {
		return errors.New("log directory must be a clean absolute path")
	}
	if err := os.Mkdir(dir, 0o700); err != nil {
		if errors.Is(err, os.ErrExist) {
			return errors.New("a log or another file already exists at the log directory; init never replaces one")
		}
		return err
	}
	defer func() {
		if err != nil {
			os.RemoveAll(dir)
		}
	}()
	if err := os.Chmod(dir, 0o700); err != nil {
		return err
	}
	lock, err := os.OpenFile(filepath.Join(dir, lockFile), os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if err := lock.Close(); err != nil {
		return err
	}
	if err := writeNew(filepath.Join(dir, logFile), nil); err != nil {
		return err
	}
	s := &store{dir: dir, now: now}
	if err := s.lockDir(); err != nil {
		return err
	}
	defer s.close()
	return s.append(first)
}

// open checks, locks and verifies the log of dir.
func open(dir string, now func() time.Time) (*store, error) {
	if err := checkDir(dir); err != nil {
		return nil, err
	}
	s := &store{dir: dir, now: now}
	if err := s.lockDir(); err != nil {
		return nil, err
	}
	if err := s.load(); err != nil {
		s.close()
		return nil, err
	}
	return s, nil
}

func (s *store) lockDir() error {
	f, err := openRegular(filepath.Join(s.dir, lockFile), os.O_RDWR)
	if err != nil {
		return fmt.Errorf("damaged log: lock file: %w", err)
	}
	if err := lockFileExclusive(f); err != nil {
		f.Close()
		return err
	}
	s.lock = f
	return nil
}

func (s *store) close() {
	if s.lock != nil {
		s.lock.Close()
		s.lock = nil
	}
}

// openRegular opens an existing regular file without following a link.
func openRegular(name string, flag int) (*os.File, error) {
	info, err := os.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("not a regular file")
	}
	f, err := os.OpenFile(name, flag|noFollow, 0)
	if err != nil {
		return nil, err
	}
	if opened, err := f.Stat(); err != nil || !os.SameFile(info, opened) {
		f.Close()
		return nil, errors.New("file changed while opening")
	}
	return f, nil
}

// load reads every line, checks numbers and the chain of digests, and compares
// the head. A head one complete line behind is the trace of a write that ended
// before its head was replaced; that line counts, so a crash never loses an
// attempt.
func (s *store) load() error {
	f, err := openRegular(filepath.Join(s.dir, logFile), os.O_RDONLY)
	if err != nil {
		return fmt.Errorf("damaged log: %s: %w", logFile, err)
	}
	data, err := io.ReadAll(io.LimitReader(f, maxLog+1))
	f.Close()
	if err != nil || len(data) > maxLog {
		return errors.New("damaged log: unreadable or larger than 64 MiB")
	}
	if len(data) == 0 {
		return errors.New("damaged log: the log is empty")
	}
	if data[len(data)-1] != '\n' {
		return errors.New("damaged log: the last line is cut")
	}
	s.size = int64(len(data))
	prev := zeroDigest
	for n, raw := range bytes.Split(data[:len(data)-1], []byte("\n")) {
		var l line
		if err := strictDecode(raw, &l); err != nil {
			return fmt.Errorf("damaged log: line %d does not parse", n+1)
		}
		if l.Seq != n+1 || l.Prev != prev {
			return fmt.Errorf("damaged log: line %d breaks the chain", n+1)
		}
		if (n == 0) != (l.Event == eventStarted) {
			return fmt.Errorf("damaged log: line %d has the wrong first event", n+1)
		}
		if err := l.valid(); err != nil {
			return fmt.Errorf("damaged log: line %d: %v", n+1, err)
		}
		s.lines, s.raw = append(s.lines, l), append(s.raw, raw)
		prev = digest(raw)
	}
	h, err := s.readHead()
	if err != nil {
		return err
	}
	last := len(s.lines)
	switch {
	case h.Seq == last && h.SHA256 == prev:
	case h.Seq == last-1 && h.Seq > 0 && h.SHA256 == s.lines[last-1].Prev:
	default:
		return errors.New("damaged log: the head does not match the last line")
	}
	return nil
}

func (s *store) readHead() (head, error) {
	var h head
	f, err := openRegular(filepath.Join(s.dir, headFile), os.O_RDONLY)
	if err != nil {
		return h, fmt.Errorf("damaged log: head: %w", err)
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, 256))
	if err != nil || strictDecode(bytes.TrimSuffix(raw, []byte("\n")), &h) != nil || h.Seq < 1 {
		return h, errors.New("damaged log: the head does not parse")
	}
	return h, nil
}

// append writes one line and then the head. A failed write is cut back, so a
// full disk leaves the log as it was.
func (s *store) append(l line) error {
	l.Seq, l.Prev, l.Time = len(s.lines)+1, zeroDigest, s.now().UTC().Format(time.RFC3339)
	if len(s.raw) > 0 {
		l.Prev = digest(s.raw[len(s.raw)-1])
	}
	if err := l.valid(); err != nil {
		return err
	}
	raw, err := encodeLine(l)
	if err != nil {
		return err
	}
	f, err := openRegular(filepath.Join(s.dir, logFile), os.O_WRONLY|os.O_APPEND)
	if err != nil {
		return fmt.Errorf("damaged log: %s: %w", logFile, err)
	}
	_, werr := f.Write(append(raw, '\n'))
	if werr == nil {
		werr = f.Sync()
	}
	if werr != nil {
		f.Truncate(s.size)
		f.Close()
		return fmt.Errorf("cannot write the log, nothing recorded: %w", werr)
	}
	if err := f.Close(); err != nil {
		return err
	}
	s.lines, s.raw, s.size = append(s.lines, l), append(s.raw, raw), s.size+int64(len(raw))+1
	body, _ := json.Marshal(head{l.Seq, digest(raw)})
	if err := s.replace(headFile, append(body, '\n')); err != nil {
		return fmt.Errorf("line %d is written but the head is not; the next command completes it: %w", l.Seq, err)
	}
	return nil
}

// replace writes a file of the log directory through a temporary file.
func (s *store) replace(name string, body []byte) error {
	tmp := filepath.Join(s.dir, name+".tmp")
	os.Remove(tmp)
	if err := writeNew(tmp, body); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, filepath.Join(s.dir, name)); err != nil {
		os.Remove(tmp)
		return err
	}
	if d, err := os.Open(s.dir); err == nil {
		d.Sync()
		d.Close()
	}
	return nil
}

// writeNew creates a private file that must not exist and syncs it.
func writeNew(name string, body []byte) error {
	f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL|noFollow, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(body); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func digest(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func encodeLine(l line) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(l); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}

// strictDecode refuses duplicate keys, unknown members and trailing data.
func strictDecode(raw []byte, v any) error {
	if err := input.Unique(json.NewDecoder(bytes.NewReader(raw)), 0); err != nil {
		return err
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		return err
	}
	if _, err := d.Token(); err != io.EOF {
		return errors.New("trailing data")
	}
	return nil
}
