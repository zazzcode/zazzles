package run

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/sysenv"
)

// TestSkippedToolIsExplained checks that the folder check stays as strict as it was and that a
// tool it leaves out is not reported as missing.
func TestSkippedToolIsExplained(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	folder := func(name string, mode os.FileMode) string {
		dir := filepath.Join(root, name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		// Chmod is not subject to the umask.
		if err := os.Chmod(dir, mode); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	tool := func(dir, name, body string, mode os.FileMode) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path, mode); err != nil {
			t.Fatal(err)
		}
		return path
	}
	link := func(from, to string) {
		if err := os.Symlink(from, to); err != nil {
			t.Fatal(err)
		}
	}
	shared, cellar := folder("shared", 0o775), folder("cellar/composer", 0o755)
	link(tool(cellar, Composer, "exit 9", 0o755), filepath.Join(shared, Composer))
	renamed := folder("renamed", 0o775)
	link(tool(cellar, "composer.phar", "exit 9", 0o755), filepath.Join(renamed, Composer))
	copied := folder("copied", 0o775)
	tool(copied, Composer, "exit 9", 0o755)
	loose := folder("loose", 0o755)
	tool(loose, Composer, "exit 9", 0o775)
	project := folder("project", 0o755)
	tool(project, Composer, "exit 9", 0o755)
	plain := folder("plain", 0o755)
	tool(plain, Composer, "", 0o644)
	for _, tc := range []struct{ name, path, why, stderr, own string }{
		{"shared folder with links", shared, "other accounts can write to its folder", "found in " + shared + ",", cellar},
		{"shared folder with the file", copied, "other accounts can write to its folder", "found in " + copied + ",", ""},
		{"shared folder with a link to another name", renamed, "other accounts can write to its folder", "found in " + renamed + ",", ""},
		{"file that others can change", loose, "other accounts can change its file", "found in " + loose + ",", ""},
		{"inside the project", project, "it is inside the audited project", "found in " + project + ",", ""},
		{"not installed", plain, "", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := CheckTool(t.Context(), sysenv.Of([]string{"PATH=" + tc.path}), Composer, project, root, "", time.Minute)
			if got.Path != "" || got.Supports() {
				t.Fatalf("the check accepted %s", got.Path)
			}
			if !strings.HasPrefix(got.Reason, "composer was not found on a trusted absolute PATH; ") || !strings.Contains(got.Reason, installGuide) {
				t.Errorf("reason %q", got.Reason)
			}
			if model.HasFilePath(got.Reason) {
				t.Errorf("the saved reason names a local folder: %q", got.Reason)
			}
			text := string(got.Diagnostic)
			if tc.why == "" {
				if text != "" || strings.Contains(got.Reason, "installed, but") {
					t.Errorf("a missing tool is called installed: %q %q", got.Reason, text)
				}
				return
			}
			if !strings.Contains(got.Reason, "not used because "+tc.why+";") || !strings.Contains(got.Reason, "#trusted-folders") || !strings.Contains(text, tc.stderr) {
				t.Errorf("reason %q, standard error %q", got.Reason, text)
			}
			if tc.own == "" && strings.Contains(text, "first on PATH") || tc.own != "" && !strings.HasSuffix(text, ": "+tc.own+"\n") {
				t.Errorf("standard error %q, want folder %q", text, tc.own)
			}
			if tc.own != "" {
				if path, _ := trustedTool(sysenv.Of([]string{"PATH=" + tc.own}), Composer, project); path == "" {
					t.Errorf("the check does not accept the named folder %q", tc.own)
				}
			}
		})
	}
	t.Run("interpreter", func(t *testing.T) {
		tool(shared, "php", "", 0o755)
		needsOther := folder("needs-other", 0o755)
		if err := os.WriteFile(filepath.Join(needsOther, Composer), []byte("#!/usr/bin/env php\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		got := CheckTool(t.Context(), sysenv.Of([]string{"PATH=" + needsOther + ":" + shared}), Composer, project, root, "", time.Minute)
		if !strings.HasPrefix(got.Reason, "php was not found on a trusted absolute PATH; it is installed") || !strings.Contains(string(got.Diagnostic), "env: ") || !strings.Contains(string(got.Diagnostic), "php: found in "+shared) {
			t.Errorf("reason %q, standard error %q", got.Reason, got.Diagnostic)
		}
		got = CheckTool(t.Context(), sysenv.Of([]string{"PATH=" + needsOther}), Composer, project, root, "", time.Minute)
		if !strings.HasPrefix(got.Reason, "composer version check failed; ") {
			t.Errorf("reason without php on PATH %q", got.Reason)
		}
		// Composer started and failed by itself: php is not the cause, and its message stays.
		broken := folder("broken", 0o755)
		tool(broken, Composer, "echo own message >&2; exit 9", 0o755)
		got = CheckTool(t.Context(), sysenv.Of([]string{"PATH=" + broken + ":" + shared}), Composer, project, root, "", time.Minute)
		if !strings.HasPrefix(got.Reason, "composer version check failed; ") || string(got.Diagnostic) != "own message\n" {
			t.Errorf("reason %q, standard error %q", got.Reason, got.Diagnostic)
		}
		tool(shared, "node", "", 0o755)
		for name, pin := range map[string]string{"npm": "", "pnpm": "pnpm@11.25.0"} {
			if err := os.WriteFile(filepath.Join(needsOther, name), []byte("#!/usr/bin/env node\n"), 0o755); err != nil {
				t.Fatal(err)
			}
			got = CheckTool(t.Context(), sysenv.Of([]string{"PATH=" + needsOther + ":" + shared, "HOME=" + root}), name, project, root, pin, time.Minute)
			if !strings.HasPrefix(got.Reason, "node was not found on a trusted absolute PATH; it is installed") || !strings.Contains(string(got.Diagnostic), "node: found in "+shared) {
				t.Errorf("%s: reason %q, standard error %q", name, got.Reason, got.Diagnostic)
			}
		}
	})
	t.Run("control characters", func(t *testing.T) {
		odd := folder("odd\nline\x1b[2J", 0o775)
		tool(odd, Composer, "exit 9", 0o755)
		got := CheckTool(t.Context(), sysenv.Of([]string{"PATH=" + odd}), Composer, project, root, "", time.Minute)
		if text := string(got.Diagnostic); strings.Count(text, "\n") != 1 || !strings.Contains(text, `odd\nline\x1b[2J", but not used`) {
			t.Errorf("standard error %q", text)
		}
	})
}
