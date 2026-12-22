package run

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/sysenv"
)

// TestMain keeps every test in this package off the installation files of the machine's own npm
// and pnpm: a test that exercises them names its locations with installConfig.
func TestMain(m *testing.M) {
	ResolveInstallConfig = func(sysenv.Vars, string, string, string) ([]string, bool) { return nil, true }
	os.Exit(m.Run())
}

// installConfig makes the configuration gate read the given files as the package manager's
// installation files, for the duration of the test.
func installConfig(t *testing.T, files ...string) {
	t.Helper()
	previous := ResolveInstallConfig
	ResolveInstallConfig = func(sysenv.Vars, string, string, string) ([]string, bool) { return files, true }
	t.Cleanup(func() { ResolveInstallConfig = previous })
}

func writeFile(t *testing.T, name, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestInstallConfigGate checks the files a package manager's own installation supplies (npm's
// builtin npmrc, pnpm's global etc/npmrc) are read by the gate as every other location is.
func TestInstallConfigGate(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	for _, tc := range []struct {
		name, manager, content, reason string
	}{
		{name: "npm builtin safe", manager: "npm", content: "registry=https://registry.npmjs.org/\n"},
		{name: "npm builtin absent content", manager: "npm", content: ""},
		{name: "npm builtin release age", manager: "npm", content: "min-release-age=1\n", reason: ReleaseAgeScopeUnsupported},
		{name: "npm builtin release age after CR", manager: "npm", content: "registry=https://registry.npmjs.org/\rmin-release-age=1\r", reason: ReleaseAgeScopeUnsupported},
		{name: "npm builtin unknown key", manager: "npm", content: "script-shell=/tmp/sh\n", reason: unsupportedConfig},
		{name: "npm builtin unknown key after CR", manager: "npm", content: "registry=https://registry.npmjs.org/\rscript-shell=/tmp/sh\r", reason: unsupportedConfig},
		{name: "pnpm global safe", manager: "pnpm", content: "strict-ssl=true\n"},
		{name: "pnpm global release age", manager: "pnpm", content: "minimum-release-age=60\n", reason: ReleaseAgeScopeUnsupported},
		{name: "pnpm global release age after CR", manager: "pnpm", content: "strict-ssl=true\rminimum-release-age=60\r", reason: ReleaseAgeScopeUnsupported},
		{name: "pnpm global unknown key", manager: "pnpm", content: "node-options=--require /tmp/x.js\n", reason: unsupportedConfig},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeFile(t, filepath.Join(dir, "package.json"), `{"name":"zz-app"}`)
			install := filepath.Join(t.TempDir(), "install", "npmrc")
			writeFile(t, install, tc.content)
			installConfig(t, install)
			_, _, reason := validatedConfig(sysenv.Vars{}, tc.manager, dir, dir, os.Getenv("PATH"), "")
			if tc.reason == "" && reason != "" || !strings.HasPrefix(reason, tc.reason) {
				t.Fatalf("reason %q, want prefix %q", reason, tc.reason)
			}
		})
	}
}

// TestInstallConfigUnresolved checks the gate fails closed when the installation's files
// cannot be located.
func TestInstallConfigUnresolved(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "package.json"), `{"name":"zz-app"}`)
	previous := ResolveInstallConfig
	ResolveInstallConfig = func(sysenv.Vars, string, string, string) ([]string, bool) { return nil, false }
	t.Cleanup(func() { ResolveInstallConfig = previous })
	for _, manager := range []string{"npm", "pnpm"} {
		if _, _, reason := validatedConfig(sysenv.Vars{}, manager, dir, dir, os.Getenv("PATH"), ""); reason == "" {
			t.Errorf("%s: unresolved installation accepted", manager)
		}
	}
}

// TestResolveInstallConfig checks the path arithmetic that locates the installation files.
func TestResolveInstallConfig(t *testing.T) {
	resolve := func(t *testing.T, path string) string {
		t.Helper()
		real, err := filepath.EvalSymlinks(path)
		if err != nil {
			t.Fatal(err)
		}
		return real
	}
	if runtime.GOOS == "windows" {
		t.Skip("symbolic links")
	}
	prefix := resolve(t, t.TempDir())
	for _, file := range []string{"lib/node_modules/npm/bin/npm-cli.js", "lib/node_modules/corepack/dist/npm.js", "bin/node"} {
		writeFile(t, filepath.Join(prefix, file), "")
	}
	if err := os.Chmod(filepath.Join(prefix, "bin", "node"), 0o755); err != nil {
		t.Fatal(err)
	}
	npmDir := filepath.Join(prefix, "lib", "node_modules", "npm")
	if err := os.Symlink("../lib/node_modules/npm/bin/npm-cli.js", filepath.Join(prefix, "bin", "npm")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../lib/node_modules/corepack/dist/npm.js", filepath.Join(prefix, "bin", "npm-shim")); err != nil {
		t.Fatal(err)
	}
	t.Run("npm symlink to its CLI", func(t *testing.T) {
		got, ok := resolveInstallConfig(sysenv.Vars{}, "npm", filepath.Join(prefix, "bin", "npm"), "")
		if !ok || len(got) != 1 || got[0] != filepath.Join(npmDir, "npmrc") {
			t.Fatalf("got %v %v", got, ok)
		}
	})
	t.Run("npm corepack shim finds the bundled npm", func(t *testing.T) {
		got, ok := resolveInstallConfig(sysenv.Vars{}, "npm", filepath.Join(prefix, "bin", "npm-shim"), "")
		if !ok || len(got) != 1 || got[0] != filepath.Join(npmDir, "npmrc") {
			t.Fatalf("got %v %v", got, ok)
		}
	})
	t.Run("npm that cannot be located", func(t *testing.T) {
		stray := filepath.Join(resolve(t, t.TempDir()), "bin", "npm")
		writeFile(t, stray, "#!/bin/sh\n")
		if got, ok := resolveInstallConfig(sysenv.Vars{}, "npm", stray, ""); ok {
			t.Fatalf("resolved %v", got)
		}
	})
	t.Run("pnpm uses the Node prefix", func(t *testing.T) {
		t.Setenv("PREFIX", "")
		t.Setenv("PATH", filepath.Join(prefix, "bin"))
		if err := os.Chmod(filepath.Join(prefix, "bin"), 0o755); err != nil {
			t.Fatal(err)
		}
		got, ok := resolveInstallConfig(sysenv.Vars{}, "pnpm", "", "")
		if !ok || len(got) != 1 || got[0] != filepath.Join(prefix, "etc", "npmrc") {
			t.Fatalf("got %v %v", got, ok)
		}
	})
	t.Run("pnpm honours PREFIX", func(t *testing.T) {
		t.Setenv("PREFIX", "/opt/zz-prefix")
		got, ok := resolveInstallConfig(sysenv.Vars{}, "pnpm", "", "")
		if !ok || len(got) != 1 || got[0] != filepath.Join("/opt/zz-prefix", "etc", "npmrc") {
			t.Fatalf("got %v %v", got, ok)
		}
	})
	t.Run("pnpm refuses a relative PREFIX", func(t *testing.T) {
		t.Setenv("PREFIX", "relative")
		if got, ok := resolveInstallConfig(sysenv.Vars{}, "pnpm", "", ""); ok {
			t.Fatalf("resolved %v", got)
		}
	})
	t.Run("pnpm without Node reads no prefix file", func(t *testing.T) {
		t.Setenv("PREFIX", "")
		t.Setenv("PATH", t.TempDir())
		got, ok := resolveInstallConfig(sysenv.Vars{}, "pnpm", "", "")
		if !ok || len(got) != 0 {
			t.Fatalf("got %v %v", got, ok)
		}
	})
}
