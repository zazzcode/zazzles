package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// reviewCommands are the commands that read a log, with a request each.
func reviewCommands(packet, app string) map[string]map[string]any {
	return map[string]map[string]any{
		"check":  {"packet": packet, "work_ids": []any{"sc-one"}, "application": app},
		"start":  startRequest(packet, app, "sc-one"),
		"finish": finishRequest(packet, "failed", "sc-one"),
		"record": {"packet": packet, "work_ids": []any{"sc-one"}, "application": app, "by": engineer,
			"note": map[string]any{"kind": "strategy_gap", "text": "No card fits"}},
		"answer": {"packet": packet, "work_ids": []any{"sc-one"}, "decision": "change", "words": "Repair it.", "entered_by": "lead", "by": owner},
		"report": {"packets": []any{map[string]any{"packet": packet}}},
	}
}

// copyLog copies a log directory's files into a new private directory.
func copyLog(t *testing.T, dir string) string {
	t.Helper()
	dst := filepath.Join(t.TempDir(), "review")
	if err := os.Mkdir(dst, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"log.jsonl", "head", "lock"} {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dst, name), raw, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dst
}

func editFile(t *testing.T, name string, change func([]byte) []byte) {
	t.Helper()
	raw, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, change(raw), 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestReviewLogDamaged is AC-4: an absent directory, a missing file, an
// empty file, a cut line, a removed last line and a changed line are each an
// error in every command that reads the log. A linked or shared directory,
// and a copy of the log used from another directory, are refused too.
func TestReviewLogDamaged(t *testing.T) {
	t.Parallel()
	app := synthApp(t, map[string]string{"src/app.js": appSource})
	packet := writeSynthPacket(t, app,
		synthItem{"sc-one", "finding-one", "command_execution_candidate", "confirmed_vulnerability", "GET", "/run", "src/app.js", 3})
	good := func(t *testing.T) string {
		dir := newReviewLog(t, "first_log")
		runReview(t, 0, "start", dir, startRequest(packet, app, "sc-one"))
		runReview(t, 0, "finish", dir, finishRequest(packet, "failed", "sc-one"))
		runReview(t, 0, "start", dir, startRequest(packet, app, "sc-one"))
		return dir
	}

	damages := map[string]func(t *testing.T, dir string) string{
		"absent directory": func(t *testing.T, dir string) string { return filepath.Join(dir, "missing") },
		"copied log":       func(t *testing.T, dir string) string { return copyLog(t, dir) },
		"linked directory": func(t *testing.T, dir string) string {
			link := filepath.Join(t.TempDir(), "link")
			if err := os.Symlink(dir, link); err != nil {
				t.Fatal(err)
			}
			return link
		},
		"shared directory": func(t *testing.T, dir string) string { os.Chmod(dir, 0o755); return dir },
		"empty file": func(t *testing.T, dir string) string {
			editFile(t, filepath.Join(dir, "log.jsonl"), func([]byte) []byte { return nil })
			return dir
		},
		"cut line": func(t *testing.T, dir string) string {
			editFile(t, filepath.Join(dir, "log.jsonl"), func(b []byte) []byte { return b[:len(b)-9] })
			return dir
		},
		"removed last line": func(t *testing.T, dir string) string {
			editFile(t, filepath.Join(dir, "log.jsonl"), func(b []byte) []byte {
				lines := bytes.SplitAfter(b, []byte("\n"))
				return bytes.Join(lines[:len(lines)-2], nil)
			})
			return dir
		},
		"changed line": func(t *testing.T, dir string) string {
			editFile(t, filepath.Join(dir, "log.jsonl"), func(b []byte) []byte {
				return bytes.Replace(b, []byte(`"result":"failed"`), []byte(`"result":"passed"`), 1)
			})
			return dir
		},
		"changed last line": func(t *testing.T, dir string) string {
			editFile(t, filepath.Join(dir, "log.jsonl"), func(b []byte) []byte {
				i := bytes.LastIndex(b, []byte("Pass the arguments"))
				return append(append(append([]byte{}, b[:i]...), "Pass the argument!"...), b[i+18:]...)
			})
			return dir
		},
		"unknown member": func(t *testing.T, dir string) string {
			editFile(t, filepath.Join(dir, "head"), func(b []byte) []byte { return bytes.Replace(b, []byte("{"), []byte(`{"x":1,`), 1) })
			return dir
		},
	}
	for _, name := range []string{"log.jsonl", "head", "lock"} {
		damages["missing "+name] = func(t *testing.T, dir string) string { os.Remove(filepath.Join(dir, name)); return dir }
	}
	for damage, apply := range damages {
		for cmd, request := range reviewCommands(packet, app) {
			t.Run(damage+"/"+cmd, func(t *testing.T) {
				dir := apply(t, good(t))
				_, msg := runReview(t, 1, cmd, dir, request)
				if !strings.Contains(msg, "damaged log") && !strings.Contains(msg, "log directory") {
					t.Fatalf("error does not name the log: %s", msg)
				}
			})
		}
	}
}
