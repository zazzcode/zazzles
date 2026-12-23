package review

import (
	"bufio"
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
	// notice tells the caller that load removed the bytes of an unfinished write.
	notice    string
	resolved  string // dir with every link resolved
	elsewhere bool   // a move command may open a log outside its recorded place
}

// place is the directory the log was last recorded in: its first line, or
// its last move line.
func (s *store) place() string {
	where := s.lines[0].Dir
	for _, l := range s.lines {
		if l.Event == eventMoved {
			where = l.Dir
		}
	}
	return where
}

// writeLine writes one encoded line; tests replace it to make a write fail.
var writeLine = func(f *os.File, b []byte) (int, error) { return f.Write(b) }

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
	if first.Dir, err = filepath.EvalSymlinks(dir); err != nil {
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
// open checks, locks and verifies the log of dir. Unless elsewhere, the
// log must be in the directory its first or last move line names.
func open(dir string, now func() time.Time, elsewhere ...bool) (*store, error) {
	if err := checkDir(dir); err != nil {
		return nil, err
	}
	resolved, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return nil, err
	}
	s := &store{dir: dir, resolved: resolved, now: now, elsewhere: len(elsewhere) > 0 && elsewhere[0]}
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
	var unfinished []byte
	if data[len(data)-1] != '\n' {
		end := bytes.LastIndexByte(data, '\n') + 1
		if end == 0 {
			return errors.New("damaged log: the last line is cut")
		}
		data, unfinished = data[:end], data[end:]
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
	if where := s.place(); where != s.resolved && !s.elsewhere {
		if sameLogAt(where, s.lines[0].LogID) {
			return fmt.Errorf("the log directory %s is a copy of log %s; the original is at %s. Use the original", s.resolved, s.lines[0].LogID, where)
		}
		return fmt.Errorf("the log directory %s holds log %s, which is recorded at %s, where it no longer is. If it was moved or restored in another place, record that with `review move`", s.resolved, s.lines[0].LogID, where)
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
		if unfinished != nil {
			return errors.New("damaged log: the last line is cut")
		}
		return errors.New("damaged log: the head does not match the last line")
	}
	if unfinished != nil {
		return s.dropUnfinished(len(unfinished))
	}
	return nil
}

// dropUnfinished removes the bytes after the last complete line. They have
// no line end, so their write never completed, its head was never written and
// no command reported it as done: removing them gives back nothing that was
// counted. A complete line one past the head stays and counts, as always.
func (s *store) dropUnfinished(n int) error {
	f, err := openRegular(filepath.Join(s.dir, logFile), os.O_WRONLY)
	if err != nil {
		return fmt.Errorf("damaged log: %s: %w", logFile, err)
	}
	defer f.Close()
	if err := f.Truncate(s.size); err != nil {
		return fmt.Errorf("damaged log: cannot remove an unfinished write: %w", err)
	}
	if err := f.Sync(); err != nil {
		return err
	}
	f.Close()
	s.notice = fmt.Sprintf("removed %d bytes of an unfinished write after line %d; no command had reported it as done", n, len(s.lines))
	// The removal is recorded at once, which also writes the head.
	return s.append(line{Event: eventUnfinished, Bytes: n})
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
	if s.size+int64(len(raw))+1 > maxLog {
		return errors.New("the log would grow past 64 MiB, so nothing was recorded; stop the Code Scan work, finish the rest, and say in the pull request overview that the review log is full and which items are open")
	}
	f, err := openRegular(filepath.Join(s.dir, logFile), os.O_WRONLY|os.O_APPEND)
	if err != nil {
		return fmt.Errorf("damaged log: %s: %w", logFile, err)
	}
	_, werr := writeLine(f, append(raw, '\n'))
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

// sameLogAt reports whether dir still holds a log whose first line has id.
// A place whose log cannot be read counts as holding it, so a copy is never
// promoted by mistake; only a missing log or another log's ID frees it.
func sameLogAt(dir, id string) bool {
	f, err := os.Open(filepath.Join(dir, logFile))
	if errors.Is(err, os.ErrNotExist) {
		return false
	}
	if err != nil {
		return true
	}
	defer f.Close()
	first, _ := bufio.NewReader(io.LimitReader(f, 1<<16)).ReadBytes('\n')
	var l line
	if json.Unmarshal(bytes.TrimSuffix(first, []byte("\n")), &l) != nil {
		return true
	}
	return l.LogID == id
}
