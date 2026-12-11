//go:build darwin || linux

package nativecandidate

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sync"
	"testing"
)

func TestCandidateExactApplyTransaction(t *testing.T) {
	for _, name := range []string{"successful retry", "rollback", "rollback with conflict", "interrupted", "conflicting edit", "sibling patch", "sibling after rollback", "concurrent callers"} {
		t.Run(name, func(t *testing.T) {
			target := t.TempDir()
			journal := t.TempDir()
			const before = "original"
			const after = "replacement"
			paths := []string{"first/package-lock.json", "second/package-lock.json"}
			contents := func(path string) string {
				t.Helper()
				data, err := os.ReadFile(filepath.Join(target, path))
				if err != nil {
					t.Fatal(err)
				}
				return string(data)
			}
			write := func(path, value string) {
				t.Helper()
				abs := filepath.Join(target, path)
				if err := os.MkdirAll(filepath.Dir(abs), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(abs, []byte(value), 0640); err != nil {
					t.Fatal(err)
				}
			}
			request := fixtureItem()
			request.Inputs, request.Changes = nil, nil
			replacements := make(map[string][]byte)
			for _, path := range paths {
				write(path, before)
				request.Inputs = append(request.Inputs, Input{Path: path, Kind: "lock", SHA256: digest([]byte(before))})
				request.Changes = append(request.Changes, Change{Path: path, Kind: "lock", Before: digest([]byte(before)), After: digest([]byte(after))})
				replacements[path] = []byte(after)
			}
			root, err := os.OpenRoot(target)
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			first := digest([]byte("reviewed-item"))
			run := func(itemHash string, fault func(int) error) error {
				return applyReplacementTransaction(t.Context(), root, journal, itemHash, request, replacements, nil, fault)
			}
			injected := errors.New("injected interruption")
			switch name {
			case "rollback with conflict":
				err := run(first, func(written int) error {
					if written == 1 {
						write(paths[1], "external edit")
					}
					return nil
				})
				if err == nil || contents(paths[1]) != "external edit" {
					t.Fatal("apply did not preserve the conflicting edit")
				}
				if contents(paths[0]) != before {
					t.Fatal("apply failed to restore the uncontested input")
				}
				if _, err := os.Stat(filepath.Join(journal, "active")); err != nil {
					t.Fatalf("apply lost the unresolved recovery journal: %v", err)
				}
				return
			case "rollback", "sibling after rollback":
				if err := run(first, func(written int) error {
					if written == 1 {
						return injected
					}
					return nil
				}); !errors.Is(err, injected) {
					t.Fatalf("expected injected failure, got %v", err)
				}
				for _, path := range paths {
					if got := contents(path); got != before {
						t.Fatalf("rollback left %q in %s", got, path)
					}
				}
				if name == "sibling after rollback" {
					first = digest([]byte("reviewed sibling after rollback"))
				}
			case "interrupted", "conflicting edit":
				crash := interruptedReplacement{target, journal, first, request, replacements}
				data, err := json.Marshal(crash)
				if err != nil {
					t.Fatal(err)
				}
				fixture := filepath.Join(journal, "test-process.json")
				if err := os.WriteFile(fixture, data, 0600); err != nil {
					t.Fatal(err)
				}
				proc := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestInterruptedReplacementProcess$")
				proc.Env = append(os.Environ(), "ZAZZLES_TEST_INTERRUPTED_PATCH="+fixture)
				output, err := proc.CombinedOutput()
				var exit *exec.ExitError
				if !errors.As(err, &exit) || exit.ExitCode() != 71 {
					t.Fatalf("child did not exit after its first write: %v: %s", err, output)
				}
				if contents(paths[0]) != after || contents(paths[1]) != before {
					t.Fatal("interruption did not leave a recoverable partial write")
				}
				if name == "conflicting edit" {
					write(paths[1], "external edit")
					if err := run(first, nil); err == nil || contents(paths[1]) != "external edit" {
						t.Fatal("recovery overwrote a conflicting edit")
					}
					return
				}
			case "concurrent callers":
				errs := make(chan error, 6)
				var workers sync.WaitGroup
				for range cap(errs) {
					workers.Go(func() { errs <- run(first, nil) })
				}
				workers.Wait()
				close(errs)
				for err := range errs {
					if err != nil {
						t.Fatalf("concurrent exact retry failed: %v", err)
					}
				}
			}
			if err := run(first, nil); err != nil {
				t.Fatal(err)
			}
			mustNotRun := func(int) error { return errors.New("idempotent retry wrote a file") }
			if err := run(first, mustNotRun); err != nil {
				t.Fatal(err)
			}
			for _, path := range paths {
				if contents(path) != after {
					t.Fatalf("written bytes do not match %s", path)
				}
				info, err := os.Stat(filepath.Join(target, path))
				if err != nil || info.Mode().Perm() != 0640 {
					t.Fatalf("did not preserve mode of %s", path)
				}
			}
			if name == "sibling patch" {
				sibling := digest([]byte("different-reviewed-item"))
				request.Changes = slices.Clone(request.Changes)
				request.Changes[0].After = digest([]byte("alternative"))
				replacements[paths[0]] = []byte("alternative")
				if err := run(sibling, nil); err == nil || contents(paths[0]) != after {
					t.Fatal("accepted sibling after its parent bytes changed")
				}
			}
		})
	}
}

type interruptedReplacement struct {
	Target, Journal, Hash string
	Item                  Item
	Replacements          map[string][]byte
}

func TestInterruptedReplacementProcess(t *testing.T) {
	fixture := os.Getenv("ZAZZLES_TEST_INTERRUPTED_PATCH")
	if fixture == "" {
		return
	}
	data, err := os.ReadFile(fixture)
	var crash interruptedReplacement
	if err != nil || json.Unmarshal(data, &crash) != nil {
		t.Fatal("invalid process-exit fixture")
	}
	root, err := os.OpenRoot(crash.Target)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	err = applyReplacementTransaction(t.Context(), root, crash.Journal, crash.Hash, crash.Item, crash.Replacements, nil, func(written int) error {
		if written == 1 {
			os.Exit(71)
		}
		return nil
	})
	t.Fatalf("fixture did not stop the process: %v", err)
}
