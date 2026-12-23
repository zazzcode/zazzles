package review

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testLog(t *testing.T) *store {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "review")
	b := &by{Role: "engineer", Branch: "fix", Commit: strings.Repeat("a", 40)}
	first := line{Event: eventStarted, Reason: "first_log", LogID: strings.Repeat("1", 32), Dir: dir, By: b}
	if err := create(dir, first, time.Now); err != nil {
		t.Fatal(err)
	}
	s, err := open(dir, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.close)
	return s
}

func reported() line {
	n := 1
	return line{Event: eventReported, Selected: &n}
}

// TestFailedWriteIsCutBack: a write that fails after some bytes leaves the
// log and its head exactly as they were.
func TestFailedWriteIsCutBack(t *testing.T) {
	s := testLog(t)
	before, _ := os.ReadFile(filepath.Join(s.dir, logFile))
	head, _ := os.ReadFile(filepath.Join(s.dir, headFile))
	writeLine = func(f *os.File, b []byte) (int, error) {
		n, _ := f.Write(b[:len(b)/2])
		return n, errors.New("no space left on device")
	}
	t.Cleanup(func() { writeLine = func(f *os.File, b []byte) (int, error) { return f.Write(b) } })
	if err := s.append(reported()); err == nil || !strings.Contains(err.Error(), "nothing recorded") {
		t.Fatalf("append = %v", err)
	}
	after, _ := os.ReadFile(filepath.Join(s.dir, logFile))
	headAfter, _ := os.ReadFile(filepath.Join(s.dir, headFile))
	if string(after) != string(before) || string(headAfter) != string(head) {
		t.Fatalf("a failed write changed the log:\n%s", after)
	}
	if _, err := open(s.dir+"x", time.Now); err == nil {
		t.Fatal("a missing directory opened")
	}
}

// TestLogSizeLimit: a line that would pass 64 MiB is refused before any
// byte is written, with a message that says so.
func TestLogSizeLimit(t *testing.T) {
	s := testLog(t)
	before, _ := os.ReadFile(filepath.Join(s.dir, logFile))
	s.size = maxLog - 10
	if err := s.append(reported()); err == nil || !strings.Contains(err.Error(), "64 MiB, so nothing was recorded; stop the Code Scan work, finish the rest, and say in the pull request overview") {
		t.Fatalf("append = %v", err)
	}
	after, _ := os.ReadFile(filepath.Join(s.dir, logFile))
	if string(after) != string(before) {
		t.Fatal("a refused line was written")
	}
}
