//go:build !windows

package run

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/internal/testprogram"
)

// A tool that gives no exit code says why: it did not start, a signal ended it, or its output stayed open. The words before
// the cause are those that earlier runs saved, and no cause has a path of this computer.
func TestToolSaysWhyItDidNotExit(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		program string
		mode    os.FileMode
		want    string
	}{
		"not executable": {"#!/bin/sh\n", 0o644, "scanner scan did not exit normally: it could not be started (permission denied)"},
		"no program":     {"", 0, "scanner scan did not exit normally: it could not be started (no such file or directory)"},
		"a signal":       {"#!/bin/sh\nkill -KILL $$\n", 0o755, "scanner scan did not exit normally: it was ended by a signal (killed)"},
		"open output":    {"#!/bin/sh\nsleep 20 &\nexit 0\n", 0o755, "scanner scan did not exit normally: its output stayed open after it ended"},
		"an exit code":   {"#!/bin/sh\nexit 3\n", 0o755, ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			path := filepath.Join(dir, "scanner")
			if c.mode != 0 {
				testprogram.Write(t, path, []byte(c.program))
				if err := os.Chmod(path, c.mode); err != nil {
					t.Fatal(err)
				}
			}
			tool := CheckedTool{Path: path, name: "scanner", dir: dir, env: []string{"PATH=/usr/bin:/bin"}, timeout: time.Minute}
			got := tool.invoke(context.Background(), []string{"scan"})
			if got.Reason != c.want || (got.Exit == -1) != (c.want != "") {
				t.Errorf("exit %d, reason %q, want %q", got.Exit, got.Reason, c.want)
			}
			if strings.Contains(got.Reason, dir) {
				t.Errorf("the reason names a path of this computer: %s", got.Reason)
			}
		})
	}
}

// An error after the start is no failed start. Its cause is not known, so the reason keeps the old words.
func TestErrorAfterTheStartIsNoFailedStart(t *testing.T) {
	t.Parallel()
	err := os.NewSyscallError("wait", syscall.ECHILD)
	if got := cause(err, true); got != "" {
		t.Errorf("after the start: %q", got)
	}
	if got := cause(err, false); got != ": it could not be started (no child processes)" {
		t.Errorf("before the start: %q", got)
	}
}
