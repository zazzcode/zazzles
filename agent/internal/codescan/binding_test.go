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
			if err := os.WriteFile(filepath.Join(root, "nested", "model.txt"), fixture, 0600); err != nil {
				t.Fatal(err)
			}
			command("add", "--", "nested/model.txt")
			command("commit", "-qm", "original fixture")
			rev := strings.TrimSpace(string(command("rev-parse", "HEAD")))
			tree := strings.TrimSpace(string(command("rev-parse", "HEAD^{tree}")))
			size := int64(len(fixture))
			sha := digest(fixture)
			expected := target{
				targetState:  targetState{ObjectFormat: &format},
				RootChildren: []directoryChild{{".git", "directory"}, {"nested", "directory"}},
				Inputs: []inputObservation{
					{Path: "nested", State: "read", Children: []directoryChild{{"model.txt", "file"}}},
					{Path: "nested/model.txt", State: "read", Digest: &sha, Size: &size},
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
