//go:build darwin || linux

package codescan

import (
	"bytes"
	"compress/zlib"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestGitObjectIdentity(t *testing.T) {
	for _, format := range []string{"sha1", "sha256"} {
		t.Run(format, func(t *testing.T) {
			root := t.TempDir()
			command := func(args ...string) []byte {
				cmd := exec.Command("/usr/bin/git", append([]string{"-C", root, "-c", "core.hooksPath=/dev/null", "-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid"}, args...)...)
				cmd.Env = []string{"PATH=/usr/bin:/bin", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null"}
				var diag bytes.Buffer
				cmd.Stderr = &diag
				out, err := cmd.Output()
				if err != nil {
					if format == "sha256" && args[0] == "init" && bytes.Contains(diag.Bytes(), []byte("unknown option")) {
						t.Skip("local Git lacks SHA-256 repositories")
					}
					t.Fatalf("fixture local Git %s: %v: %s", args[0], err, &diag)
				}
				return out
			}
			command("init", "-q", "--object-format="+format)
			if err := os.Mkdir(filepath.Join(root, "nested"), 0700); err != nil {
				t.Fatal(err)
			}
			fixture := []byte("only fixture data\n")
			entry, sibling := "nested/app.py", "nested/model.js"
			for _, name := range []string{entry, sibling} {
				if err := os.WriteFile(filepath.Join(root, name), fixture, 0600); err != nil {
					t.Fatal(err)
				}
			}
			command("add", "--", entry, sibling)
			command("commit", "-qm", "original fixture")
			rev := strings.TrimSpace(string(command("rev-parse", "HEAD")))
			tree := strings.TrimSpace(string(command("rev-parse", "HEAD^{tree}")))
			size := int64(len(fixture))
			sha := digest(fixture)
			expected := target{
				targetState:  targetState{ObjectFormat: &format},
				RootChildren: []directoryChild{{".git", "directory"}, {"nested", "directory"}},
				Inputs: []inputObservation{
					{Path: "nested", State: "read", Children: []directoryChild{{"app.py", "file"}, {"model.js", "file"}}},
					{Path: entry, State: "read", Digest: &sha, Size: &size},
					{Path: sibling, State: "read", Digest: &sha, Size: &size},
				},
			}
			req := Request{Repository: root, Revision: rev, Tree: tree}
			raw := command("ls-tree", "-r", "-t", "-z", tree)
			records, ok := parseGitRecords(raw, false, len(rev))
			if !ok {
				t.Fatalf("fixture tree records %q", raw)
			}
			roots := map[string]bool{tree: true}
			for _, record := range records {
				if record.mode == "040000" {
					roots[record.id] = true
				}
			}
			if !verifyGitObjects(context.Background(), root, req, roots, format) {
				t.Fatal("fixture tree object bytes did not match")
			}
			if hold := verifyGit(req, expected); hold != "" {
				t.Fatalf("verified Git %s returned %q", format, hold)
			}
			t.Run("runner exclusion requires read and checked bytes", func(t *testing.T) {
				scoped := expected
				scoped.Inputs = append(slices.Clone(expected.Inputs[:2]),
					inputObservation{Path: sibling, State: "excluded", Reason: nonempty("runner_not_selected"), Roles: []string{"runner"}},
					expected.Inputs[2])
				scopedReq := req
				scopedReq.ExpectedScope = &AppliedScope{
					ScopePolicy: ScopePolicy{Entry: &entry},
					Runners:     []string{"python"},
					Exclusions:  []Exclusion{{Path: &sibling, Stage: "runner", Reason: "runner_not_selected"}},
				}
				if hold := verifyGit(scopedReq, scoped); hold != "" {
					t.Fatalf("fully read excluded path returned %q", hold)
				}
				if hold := verifyGit(req, scoped); hold != "inputs_changed" {
					t.Fatalf("exclusion without an explicit entry returned %q", hold)
				}
				unread := scoped
				unread.Inputs = unread.Inputs[:3]
				if hold := verifyGit(scopedReq, unread); hold != "inputs_changed" {
					t.Fatalf("excluded path without recorded bytes returned %q", hold)
				}
				filename := filepath.Join(root, sibling)
				changed := bytes.Replace(fixture, []byte("only"), []byte("edit"), 1)
				if err := os.WriteFile(filename, changed, 0600); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() {
					if err := os.WriteFile(filename, fixture, 0600); err != nil {
						t.Error(err)
					}
				})
				if hold := verifyGit(scopedReq, scoped); hold != "inputs_changed" {
					t.Fatalf("edited excluded path returned %q", hold)
				}
			})
			body := command("cat-file", "commit", rev)
			changed := bytes.Replace(body, []byte("original fixture"), []byte("tampered fixture"), 1)
			if bytes.Equal(changed, body) {
				t.Fatal("fixture mutation unavailable")
			}
			loose := filepath.Join(root, ".git", "objects", rev[:2], rev[2:])
			var object bytes.Buffer
			w := zlib.NewWriter(&object)
			if _, err := fmt.Fprintf(w, "commit %d\x00", len(changed)); err != nil {
				t.Fatal(err)
			}
			if _, err := w.Write(changed); err != nil {
				t.Fatal(err)
			}
			if err := w.Close(); err != nil {
				t.Fatal(err)
			}
			if err := os.Remove(loose); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(loose, object.Bytes(), 0600); err != nil {
				t.Fatal(err)
			}
			if hold := verifyGit(req, expected); hold != "unbound_tree" {
				t.Fatalf("changed object with same loose object name returned %q", hold)
			}
		})
	}
}
