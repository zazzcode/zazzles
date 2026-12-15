package cli

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// Tracked documentation, binary assets and scripts that analysis never reads
// are read once for tree identity, so an unmodified checkout can be clean.
func TestTrackedTreeIdentity(t *testing.T) {
	root, git := targetTestRepository(t)
	asset := filepath.Join(root, "assets", "logo.bin")
	script := filepath.Join(root, "scripts", "run.sh")
	for _, dir := range []string{filepath.Dir(asset), filepath.Dir(script)} {
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	targetTestWrite(t, filepath.Join(root, "README.md"), "# Fixture\n")
	targetTestWrite(t, asset, "\x89PNG\r\n\x1a\n\x00\xff\x00")
	targetTestWrite(t, script, "#!/bin/sh\nexit 0\n")
	if err := os.Chmod(script, 0700); err != nil {
		t.Fatal(err)
	}
	targetTestGit(t, root, git, "add", "-A")
	targetTestGit(t, root, git, "commit", "--quiet", "-m", "Tracked non-source fixture")
	requireClean := func(t *testing.T) {
		t.Helper()
		manifest := targetTestScan(t, root)
		if manifest.Target.Worktree != "clean" {
			t.Fatalf("unmodified tracked files: worktree=%q limits=%v", manifest.Target.Worktree, manifest.Limits)
		}
		for _, name := range []string{"README.md", "assets/logo.bin", "scripts/run.sh"} {
			if !slices.ContainsFunc(manifest.Target.Inputs, func(o analysis.InputObservation) bool {
				return o.Path == name && o.State == "read" && o.SHA256 != nil && slices.Equal(o.Roles, []string{"tree_identity"})
			}) {
				t.Fatalf("%s lacks a tree identity read", name)
			}
		}
	}
	requireClean(t)
	for _, tc := range []struct {
		name            string
		change, restore func(t *testing.T)
	}{
		{"modified document", func(t *testing.T) { targetTestWrite(t, filepath.Join(root, "README.md"), "# Changed\n") },
			func(t *testing.T) { targetTestWrite(t, filepath.Join(root, "README.md"), "# Fixture\n") }},
		{"deleted asset", func(t *testing.T) { targetTestRemove(t, asset) },
			func(t *testing.T) { targetTestWrite(t, asset, "\x89PNG\r\n\x1a\n\x00\xff\x00") }},
		{"script mode", func(t *testing.T) { targetTestChmod(t, script, 0600) }, func(t *testing.T) { targetTestChmod(t, script, 0700) }},
		{"untracked document", func(t *testing.T) { targetTestWrite(t, filepath.Join(root, "notes.txt"), "draft\n") },
			func(t *testing.T) { targetTestRemove(t, filepath.Join(root, "notes.txt")) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.change(t)
			if got := targetTestScan(t, root); got.Target.Worktree != "dirty" || !slices.Contains(got.Limits, "uncommitted_worktree") {
				t.Fatalf("worktree=%q limits=%v, want dirty", got.Target.Worktree, got.Limits)
			}
			tc.restore(t)
			requireClean(t)
		})
	}
}

// Files that cannot be fully observed keep the worktree unrecorded, and their
// contents are never read for identity.
func TestTrackedTreeIdentityUnrecorded(t *testing.T) {
	for _, tc := range []struct {
		name, path, limit string
		setup             func(t *testing.T, root string)
	}{
		{"oversized file", "large.bin", "worktree_unrecorded", func(t *testing.T, root string) {
			data := bytes.Repeat([]byte{'x'}, analysis.RunManifestMaxBytes+1)
			if err := os.WriteFile(filepath.Join(root, "large.bin"), data, 0600); err != nil {
				t.Fatal(err)
			}
		}},
		{"skipped directory", "vendor/notes.txt", "directory_inventory_unrecorded", func(t *testing.T, root string) {
			if err := os.Mkdir(filepath.Join(root, "vendor"), 0700); err != nil {
				t.Fatal(err)
			}
			targetTestWrite(t, filepath.Join(root, "vendor", "notes.txt"), "unread canary\n")
		}},
		{"symbolic link", "link", "worktree_unrecorded", func(t *testing.T, root string) {
			if err := os.Symlink("fixture.js", filepath.Join(root, "link")); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, git := targetTestRepository(t)
			tc.setup(t, root)
			targetTestGit(t, root, git, "add", "-A")
			targetTestGit(t, root, git, "commit", "--quiet", "-m", "Unobservable tracked fixture")
			manifest := targetTestScan(t, root)
			if manifest.Target.Worktree != "unknown" || !slices.Contains(manifest.Limits, tc.limit) {
				t.Fatalf("worktree=%q limits=%v, want unknown with %s", manifest.Target.Worktree, manifest.Limits, tc.limit)
			}
			for _, o := range manifest.Target.Inputs {
				if (o.Path == tc.path || strings.HasPrefix(o.Path, tc.path+"/")) && o.SHA256 != nil {
					t.Fatalf("unobservable tracked path %s was read", o.Path)
				}
			}
		})
	}
}

// Excluded paths are never opened, and a checkout beyond the aggregate bound
// reads nothing rather than a partial set.
func TestRecordTrackedFilesBounds(t *testing.T) {
	setup := func(t *testing.T, count int) (string, *analysis.InputRecorder, targetObservation) {
		root, err := filepath.EvalSymlinks(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		recorder := analysis.NewInputRecorder(root)
		target := targetObservation{index: map[string]targetIndexEntry{}}
		for i := range count {
			name := fmt.Sprintf("doc-%05d.txt", i)
			targetTestWrite(t, filepath.Join(root, name), "x")
			recorder.RecordWalkPath(name, "file")
			target.index[name] = targetIndexEntry{mode: "100644"}
		}
		return root, recorder, target
	}
	reads := func(recorder *analysis.InputRecorder) []string {
		var paths []string
		for _, o := range recorder.Snapshot().Inputs {
			if o.State == "read" && slices.Contains(o.Roles, "tree_identity") {
				paths = append(paths, o.Path)
			}
		}
		return paths
	}
	t.Run("excluded path", func(t *testing.T) {
		root, recorder, target := setup(t, 2)
		recorder.RecordPathExclusion("doc-00001.txt", "runner", "runner_unsupported")
		recordTrackedFiles(root, target, recorder)
		if got := reads(recorder); !slices.Equal(got, []string{"doc-00000.txt"}) {
			t.Fatalf("identity reads = %v, want only the unexcluded file", got)
		}
	})
	t.Run("aggregate file bound", func(t *testing.T) {
		root, recorder, target := setup(t, targetIdentityMaxFiles+1)
		recordTrackedFiles(root, target, recorder)
		if got := reads(recorder); len(got) != 0 {
			t.Fatalf("read %d files beyond the aggregate bound", len(got))
		}
	})
}

func targetTestRemove(t *testing.T, path string) {
	t.Helper()
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
}

func targetTestChmod(t *testing.T, path string, mode os.FileMode) {
	t.Helper()
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
}

// An ordinary cloned application with documentation and a database import
// binds end to end: packed HEAD, complete store probe and tracked identity.
func TestClonedTargetBinds(t *testing.T) {
	source, git := targetTestRepository(t)
	for _, dir := range []string{"docs", "lib"} {
		if err := os.Mkdir(filepath.Join(source, dir), 0700); err != nil {
			t.Fatal(err)
		}
	}
	for name, text := range map[string]string{
		"README.md":     "# Fixture service\n",
		"docs/guide.md": "Run the service locally.\n",
		"lib/a.js":      "const { MongoClient } = require('mongodb');\nmodule.exports = new MongoClient('mongodb://localhost');\n",
		"lib/b.js":      "module.exports = (value) => String(value);\n",
		"lib/c.js":      "module.exports = { limit: 10 };\n",
	} {
		targetTestWrite(t, filepath.Join(source, filepath.FromSlash(name)), text)
	}
	targetTestGit(t, source, git, "add", "-A")
	targetTestGit(t, source, git, "commit", "--quiet", "-m", "Application fixture")
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	targetTestGit(t, source, git, "clone", "--quiet", "--no-local", "--template=", source, root)
	targetTestRequirePackedOnly(t, root, targetTestGit(t, root, git, "rev-parse", "HEAD"))
	manifest, bundle := targetTestScanBundle(t, root)
	// The remaining limits describe the test binary and the absent
	// repository declaration, not the target.
	unrelated := []string{"build_revision_unknown", "repository_id_unrecorded", "scanner_version_unknown"}
	if manifest.Target.Worktree != "clean" || slices.ContainsFunc(manifest.Limits, func(limit string) bool { return !slices.Contains(unrelated, limit) }) {
		t.Fatalf("cloned application: worktree=%q limits=%v, want clean without target limits", manifest.Target.Worktree, manifest.Limits)
	}
	for _, name := range []string{"lib/a.js", "lib/b.js", "lib/c.js"} {
		if !slices.ContainsFunc(manifest.Target.Inputs, func(o analysis.InputObservation) bool {
			return o.Path == name && o.State == "read" && o.SHA256 != nil
		}) {
			t.Fatalf("%s was not fully observed", name)
		}
	}
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"--validate-run", bundle}, &stdout, &stderr); code != 0 {
		t.Fatalf("validate-run exit %d: %s", code, stderr.String())
	}
}
