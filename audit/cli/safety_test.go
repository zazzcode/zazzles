package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func TestPinnedPackageManager(t *testing.T) {
	parallel(t)
	log := fakeTools(t, "npm", "pnpm")
	setenv(t, "FAKE_COREPACK", "1")
	setenv(t, "FAKE_PNPM_VERSION", "12.23.0")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "layouts/monorepo")
	client := filepath.Join(target, "clients", "web", "package.json")
	api := filepath.Join(target, "services", "api", "package.json")
	put(t, client, []byte(`{"packageManager":"pnpm@11.25.0","dependencies":{"semver":"7.3.7"}}`))
	doc := strings.Replace(string(get(t, api)), "{", `{"packageManager":"npm@9.0.0",`, 1)
	put(t, api, []byte(doc))
	out := filepath.Join(dir, "out")
	expect(t, 0, testEnv(), "run", "--target", target, "--out", out, "--ecosystems", "npm,pnpm")
	f := findings(t, out)
	if f.Projects[0].Tool.Version != "11.25.0" || f.Projects[0].Tool.Pinned != "pnpm@11.25.0" ||
		!strings.Contains(strings.Join(f.Limits, " "), "different version from packageManager") {
		t.Fatal(f.Projects, f.Limits)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(get(t, log))), "\n") {
		if !strings.HasSuffix(line, "\t0\t0") {
			t.Fatalf("Corepack network not constrained: %s", line)
		}
	}
	for _, pin := range []string{"pnpm@99.0.0", "npm@12.2.0"} {
		if err := os.Remove(log); err != nil {
			t.Fatal(err)
		}
		put(t, client, []byte(`{"packageManager":"`+pin+`","dependencies":{"semver":"7.3.7"}}`))
		expect(t, 3, testEnv(), "run", "--target", target, "--out", out, "--ecosystems", "npm,pnpm", "--replace")
		p := findings(t, out).Projects[0]
		if p.Status != "failed" {
			t.Fatal(p)
		}
		if pin == "pnpm@99.0.0" && (!strings.Contains(p.Reason, "pins pnpm@99.0.0, which is not installed") ||
			!strings.Contains(p.Reason, "corepack install")) {
			t.Fatal(p.Reason)
		}
		if strings.HasPrefix(pin, "npm@") && !strings.Contains(p.Reason, "conflicts") {
			t.Fatal(p.Reason)
		}
		if strings.Contains(string(get(t, log)), "pnpm\t") && strings.Contains(string(get(t, log)), "clients/web\taudit") {
			t.Fatal("audit ran on project with an unavailable or conflicting pin")
		}
	}
}

func TestNoAbsolutePaths(t *testing.T) {
	parallel(t)
	log := fakeTools(t, "npm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "npm/mixed")
	real, err := filepath.EvalSymlinks(target)
	if err != nil {
		t.Fatal(err)
	}
	bad := []byte(`{"error":{"summary":"cannot open ` + real + `/package.json"}}`)
	put(t, filepath.Join(target, "prod.json"), bad)
	out := filepath.Join(dir, "out")
	expect(t, 3, testEnv(), "run", "--target", target, "--scope", "prod", "--out", out)
	tool := strings.Split(strings.TrimSpace(string(get(t, log))), "\n")[0]
	for _, name := range []string{"findings.json", "report.html", "summary.md", "raw/run.json"} {
		data := get(t, filepath.Join(out, name))
		for _, private := range []string{dir, target, real, getenv(t, "PATH"), tool} {
			if bytes.Contains(data, []byte(private)) {
				t.Fatalf("%s leaked a machine path", name)
			}
		}
	}
	for name, want := range map[string][]byte{"npm-prod.json": bad, "package-lock.json": get(t, filepath.Join(target, "package-lock.json"))} {
		if !bytes.Equal(get(t, filepath.Join(out, "raw", "projects", "1", name)), want) {
			t.Fatal("changed raw bytes", name)
		}
	}
	if f := findings(t, out); f.Target != "mixed" {
		t.Fatal(f.Target)
	}
}

func TestReplayRejectsMachinePaths(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "npm/mixed")
	out := filepath.Join(dir, "out")
	expect(t, 0, testEnv(), "run", "--target", target, "--out", out)
	name := filepath.Join(out, "raw", "run.json")
	saved := get(t, name)
	for label, breakMetadata := range map[string]func(*manifest){
		"uncaptured lockfile": func(m *manifest) {
			p := &m.Projects[0]
			p.Lock = nil
			p.Project.Lockfile = &model.File{Path: "/private/user/package-lock.json"}
		},
		"tool version": func(m *manifest) {
			m.Projects[0].Project.Tool.Version = "/private/user/npm"
		},
		"limits": func(m *manifest) {
			m.Limits = append(m.Limits, "cannot read C:\\Users\\example\\lockfile")
		},
		"project reason": func(m *manifest) {
			m.Projects[0].Project.Reason = "failed to read /private/user/repository"
		},
	} {
		t.Run(label, func(t *testing.T) {
			m, err := readManifest(saved)
			if err != nil {
				t.Fatal(err)
			}
			breakMetadata(&m)
			encoded, err := json.Marshal(m)
			if err != nil {
				t.Fatal(err)
			}
			put(t, name, encoded)
			dst := filepath.Join(dir, label)
			expect(t, 3, testEnv(), "ingest", "--raw", filepath.Join(out, "raw"), "--out", dst)
			if _, err := os.Stat(dst); !os.IsNotExist(err) {
				t.Fatal("unsafe replay was published")
			}
		})
	}
}

func TestTargetRevision(t *testing.T) {
	const sha = "b605a95c5e029bddab9101db29aea92eaa9621ab"
	for _, state := range []string{"none", "unreadable", "detached", "loose", "packed", "worktree"} {
		t.Run(state, func(t *testing.T) {
			dir := t.TempDir()
			root := filepath.Join(dir, "target")
			git := filepath.Join(root, ".git")
			ref := "refs/heads/test"
			want := sha
			switch state {
			case "none":
				want = ""
			case "unreadable":
				put(t, filepath.Join(git, "HEAD"), []byte("ref: "+ref+"\n"))
				want = ""
			case "detached":
				put(t, filepath.Join(git, "HEAD"), []byte(sha+"\n"))
			case "loose", "packed":
				put(t, filepath.Join(git, "HEAD"), []byte("ref: "+ref+"\n"))
				if state == "loose" {
					put(t, filepath.Join(git, ref), []byte(sha+"\n"))
				} else {
					put(t, filepath.Join(git, "packed-refs"), []byte(sha+" "+ref+"\n"))
				}
			case "worktree":
				put(t, git, []byte("gitdir: ../common/worktrees/target\n"))
				common := filepath.Join(dir, "common")
				linked := filepath.Join(common, "worktrees", "target")
				put(t, filepath.Join(linked, "HEAD"), []byte("ref: "+ref+"\n"))
				put(t, filepath.Join(linked, "commondir"), []byte("../..\n"))
				put(t, filepath.Join(common, ref), []byte(sha+"\n"))
			}
			if got := targetRevision(root); got != want {
				t.Errorf("revision=%q, want %q", got, want)
			}
		})
	}
}

func sleepingFixture(t *testing.T) (string, string, string) {
	t.Helper()
	fakeTools(t, "npm")
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	for _, name := range []string{"a-slow", "b-other"} {
		src := cloneFixture(t, target, "npm/mixed")
		if err := os.Rename(src, filepath.Join(target, name)); err != nil {
			t.Fatal(err)
		}
	}
	ready := filepath.Join(dir, "sleep-started")
	setenv(t, "FAKE_SLEEP_DIR", "a-slow")
	setenv(t, "FAKE_READY", ready)
	return target, filepath.Join(dir, "out"), ready
}

func TestTimeout(t *testing.T) {
	// Serial: its time limits assume an unloaded machine.
	serial(t)
	target, out, _ := sleepingFixture(t)
	expect(t, 3, testEnv(), "run", "--target", target, "--scope", "prod", "--timeout", "1s", "--out", out)
	f := findings(t, out)
	if f.Projects[0].Reason != "npm audit timed out after 1s" || f.Projects[1].Status != "audited" {
		t.Fatal(f.Projects)
	}
}

func TestCancel(t *testing.T) {
	// Serial: its time limits assume an unloaded machine.
	serial(t)
	target, out, ready := sleepingFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	env := testEnv()
	env.Context = ctx
	done := make(chan cliResult, 1)
	go func() { done <- invoke(ownEnv(t, env), "run", "--target", target, "--scope", "prod", "--out", out) }()
	deadline := time.After(5 * time.Second)
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
wait:
	for {
		select {
		case <-deadline:
			t.Fatal("tool never reached the audit command")
		case <-ticker.C:
			if _, err := os.Stat(ready); err == nil {
				break wait
			}
		case result := <-done:
			t.Fatalf("audit stopped before becoming ready: %+v", result)
		}
	}
	cancel()
	select {
	case result := <-done:
		if result.code != 3 {
			t.Fatal(result)
		}
	case <-time.After(4 * time.Second):
		t.Fatal("audit did not finish after cancel")
	}
	f := findings(t, out)
	for _, p := range f.Projects {
		if p.Status != "failed" || p.Reason != "canceled" {
			t.Fatal(p)
		}
	}
	for _, file := range []string{"report.html", "summary.md", "raw/run.json"} {
		if len(get(t, filepath.Join(out, file))) == 0 {
			t.Fatal(file)
		}
	}
}

func TestNoForbiddenImports(t *testing.T) {
	parallel(t)
	cmd := exec.Command("go", "list", "-deps", "./audit/...")
	cmd.Dir = "../.."
	data, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go list -deps: %s: %v", data, err)
	}
	for _, line := range strings.Fields(string(data)) {
		// Shared presentation, the bounded YAML decoder, and the yarn.lock reader, local package
		// rule and Maven layout rule the Agent also uses have no Scan dependency.
		switch line {
		case "github.com/zazzcode/zazzles/internal/mavenlayout",
			"github.com/zazzcode/zazzles/internal/nodelocal",
			"github.com/zazzcode/zazzles/internal/planpage",
			"github.com/zazzcode/zazzles/internal/projectsettings",
			"github.com/zazzcode/zazzles/internal/remediationplan",
			"github.com/zazzcode/zazzles/internal/reportview",
			"github.com/zazzcode/zazzles/internal/sensitivefields",
			"github.com/zazzcode/zazzles/internal/yarnlock":
			continue
		}
		if strings.Contains(line, "tree-sitter") || strings.HasPrefix(line, "github.com/zazzcode/zazzles/") &&
			!strings.HasPrefix(line, "github.com/zazzcode/zazzles/audit/") {
			t.Errorf("unexpected dependency %s", line)
		}
	}
}
