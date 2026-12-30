package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A run without --out gets a new folder below the root that the project names, in the folder with the name
// of the project. --out wins over it and names the exact folder.
func TestReportFolderOfTheProject(t *testing.T) {
	parallel(t)
	setenv(t, "PATH", t.TempDir())
	raw := []byte(`{"dependencies":[{"name":"example","version":"1.0.0","vulns":[]}],"fixes":[]}`)
	pythonTool(t, "pip-audit", "2.10.1", "", raw, 0)
	env := testEnv()
	now := time.Date(2026, 12, 30, 18, 55, 52, 0, time.UTC)
	env.Now = func() time.Time { return now }
	project := func(t *testing.T, settings string) string {
		target := filepath.Join(t.TempDir(), "shop")
		put(t, filepath.Join(target, "requirements.txt"), []byte("example==1.0.0\n"))
		if settings != "" {
			put(t, filepath.Join(target, ".zazzles/settings.yaml"), []byte(settings))
		}
		return target
	}
	const setting = "version: 1\nreports:\n  audit_folder: .zazzles/runs\n"
	args := func(target string, more ...string) []string {
		return append([]string{"run", "--target", target, "--sources", "osv", "--offline", "--no-input"}, more...)
	}
	written := func(t *testing.T, folder string, want ...string) {
		t.Helper()
		var names []string
		entries, _ := os.ReadDir(folder)
		for _, e := range entries {
			get(t, filepath.Join(folder, e.Name(), "report.html"))
			names = append(names, e.Name())
		}
		if strings.Join(names, " ") != strings.Join(want, " ") {
			t.Errorf("%s has %v, want %v", folder, names, want)
		}
	}

	t.Run("each run gets a new folder", func(t *testing.T) {
		target := project(t, setting)
		first := expect(t, 0, env, args(target)...)
		if !strings.Contains(first.stdout, filepath.Join(".zazzles", "runs", "shop", "audit-20261230-185552", "report.html")) {
			t.Errorf("the command does not say where the report is: %s", first.stdout)
		}
		if again := expect(t, exitUsage, env, args(target)...); !strings.Contains(again.stderr, "not empty") {
			t.Errorf("a run of the same second: %s", again.stderr)
		}
		later := env
		later.Now = func() time.Time { return now.Add(time.Minute) }
		expect(t, 0, later, args(target)...)
		written(t, filepath.Join(target, ".zazzles/runs/shop"), "audit-20261230-185552", "audit-20261230-185652")
	})
	t.Run("a root outside the project", func(t *testing.T) {
		beside, full, home := "../audits", filepath.Join(t.TempDir(), "all"), t.TempDir()
		setenv(t, "HOME", home)
		setenv(t, "USERPROFILE", home)
		for root, folder := range map[string]string{beside: "", full: full, "~/audits": filepath.Join(home, "audits")} {
			target := project(t, "version: 1\nreports:\n  audit_folder: '"+root+"'\n")
			if folder == "" {
				folder = filepath.Join(filepath.Dir(target), "audits")
			}
			expect(t, 0, env, args(target)...)
			written(t, filepath.Join(folder, "shop"), "audit-20261230-185552")
		}
	})
	t.Run("the command line wins", func(t *testing.T) {
		target, out := project(t, setting), filepath.Join(t.TempDir(), "out")
		expect(t, 0, env, args(target, "--out", out)...)
		get(t, filepath.Join(out, "report.html"))
		written(t, filepath.Join(target, ".zazzles/runs"))
	})
	for name, tc := range map[string]struct {
		settings, want string
		more           []string
	}{
		"root in the project":    {"version: 1\nreports:\n  audit_folder: audits\n", "below .zazzles", nil},
		"root is the project":    {"version: 1\nreports:\n  audit_folder: .\n", "below .zazzles", nil},
		"root holds the project": {"version: 1\nreports:\n  audit_folder: ..\n", "below .zazzles", nil},
		"root is a file":         {"version: 1\nreports:\n  audit_folder: ../shop/requirements.txt\n", "reports.audit_folder in .zazzles/settings.yaml: output path contains a non-directory", nil},
		"no setting":             {"", "reports.audit_folder", nil},
		"another setting":        {"version: 1\n", "reports.audit_folder", nil},
		"an empty --out":         {setting, "expected --out", []string{"--out", ""}},
		"replace, no --out":      {setting, "--replace needs --out", []string{"--replace"}},
	} {
		t.Run(name, func(t *testing.T) {
			target := project(t, tc.settings)
			if r := expect(t, exitUsage, env, args(target, tc.more...)...); !strings.Contains(r.stderr, tc.want) {
				t.Errorf("no %q in %s", tc.want, r.stderr)
			}
			written(t, filepath.Join(target, ".zazzles/runs"))
		})
	}
	t.Run("a link on the way", func(t *testing.T) {
		target, outside := project(t, setting), t.TempDir()
		if err := os.Symlink(outside, filepath.Join(target, ".zazzles/runs")); err != nil {
			t.Skip(err)
		}
		if r := expect(t, exitUsage, env, args(target)...); !strings.Contains(r.stderr, "reports.audit_folder in .zazzles/settings.yaml: output path contains a symlink") || !strings.Contains(r.stderr, "or use --out") {
			t.Errorf("stderr %s", r.stderr)
		}
		written(t, outside)
	})
}
