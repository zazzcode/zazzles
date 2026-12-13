package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	audit "github.com/zazzcode/zazzles/audit/cli"
)

func TestReadOnlyComposerCoverage(t *testing.T) {
	root := t.TempDir()
	repo, bin := filepath.Join(root, "repo"), filepath.Join(root, "bin")
	nested := filepath.Join(repo, "services", "api")
	for _, dir := range []string{nested, bin} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("HOME", root)
	t.Setenv("PATH", bin+":/usr/bin:/bin")
	git := func(t *testing.T, args ...string) string {
		t.Helper()
		cmd := exec.Command("/usr/bin/git", args...)
		cmd.Dir = repo
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git(t, "init", "-q")
	git(t, "config", "user.name", "Coverage Fixture")
	git(t, "config", "user.email", "coverage@example.invalid")
	manifestData := []byte(`{"name":"fixture/app","require":{"prod/pkg":"^1.0","old/pkg":"^1.0"},"require-dev":{"dev/pkg":"^2.0"}}`)
	lockData := []byte(`{"packages":[{"name":"prod/pkg","version":"v1.0.0"},{"name":"old/pkg","version":"v1.0.0"}],"packages-dev":[{"name":"dev/pkg","version":"v2.0.0"}]}`)
	manifest := put(t, filepath.Join(repo, "composer.json"), manifestData)
	lock := put(t, filepath.Join(repo, "composer.lock"), lockData)
	recipe := put(t, filepath.Join(repo, "symfony.lock"), []byte(`{"symfony/framework-bundle":{"version":"7.0"}}`))
	put(t, filepath.Join(nested, "composer.json"), []byte(`{"name":"fixture/api","require":{"prod/pkg":"^1.0","old/pkg":"^1.0"}}`))
	nestedLock := put(t, filepath.Join(nested, "composer.lock"), lockData)
	put(t, filepath.Join(repo, "requirements.txt"), []byte("sample==1.0\n"))
	git(t, "add", ".")
	git(t, "commit", "-qm", "Mixed source inputs")
	revision := git(t, "rev-parse", "HEAD")
	manifestSHA256, lockSHA256, recipeSHA256 := pin(t, manifest), pin(t, lock), pin(t, recipe)

	composer := put(t, filepath.Join(bin, "composer"), []byte(`#!/bin/sh
case "$*" in
  '--version --no-interaction --no-plugins --no-scripts') printf '%s\n' 'Composer version 2.11.3 2026-11-24 10:14:18' ;;
  'audit --help --no-interaction --no-plugins --no-scripts') printf '%s\n' '--locked --format=FORMAT --no-dev --no-interaction --no-plugins --no-scripts' ;;
  'audit --locked --format=json --no-interaction --no-plugins --no-scripts')
    case "$(/bin/cat composer.json)" in *fixture/api*) printf 'feed failed\n' >&2; exit 100 ;; esac
    printf '%s\n' '{"advisories":{"prod/pkg":[{"advisoryId":"PKSA-x001-test-test","packageName":"prod/pkg"}],"dev/pkg":[{"advisoryId":"PKSA-x002-test-test","packageName":"dev/pkg"}]},"abandoned":{"old/pkg":"new/pkg"}}'
    exit 1 ;;
  'audit --locked --format=json --no-interaction --no-plugins --no-scripts --no-dev')
    printf '%s\n' '{"advisories":{"prod/pkg":[{"advisoryId":"PKSA-x001-test-test","packageName":"prod/pkg"}]},"abandoned":{"old/pkg":"new/pkg"}}'
    exit 1 ;;
  *) exit 79 ;;
esac
`))
	pip := put(t, filepath.Join(bin, "pip-audit"), []byte(`#!/bin/sh
case "$1" in
  --version) printf 'pip-audit 2.10.1\n' ;;
  --help) printf '%s\n' '--requirement --no-deps --disable-pip --format --progress-spinner' ;;
  --requirement) printf '%s\n' '{"dependencies":[],"fixes":[]}' ;;
  *) exit 79 ;;
esac
`))
	for _, tool := range []string{composer, pip} {
		if err := os.Chmod(tool, 0700); err != nil {
			t.Fatal(err)
		}
	}
	capture := func(t *testing.T, scope string, expectedCode int) string {
		t.Helper()
		bundle := t.TempDir()
		var out, diag bytes.Buffer
		args := []string{"run", "--target", repo, "--out", bundle, "--scope", scope, "--offline", "--no-input", "--no-cache"}
		if code := audit.Run(args, audit.Env{}, &out, &diag); code != expectedCode {
			t.Fatalf("Audit scope %s exited %d, want %d: %s%s", scope, code, expectedCode, out.String(), diag.String())
		}
		return bundle
	}
	type input struct {
		Path    string   `json:"path"`
		SHA256  string   `json:"sha256"`
		Status  string   `json:"status"`
		Reasons []string `json:"reasons"`
	}
	type project struct {
		ID       string `json:"id"`
		Outcome  string `json:"outcome"`
		Expected bool   `json:"expected"`
		Passes   []struct {
			Scope        string `json:"scope"`
			Exit         *int   `json:"exit"`
			Status       string `json:"status"`
			SourcesBound bool   `json:"sources_bound"`
		} `json:"passes"`
		Observations []struct {
			Scope string `json:"scope"`
		} `json:"observations"`
		Abandoned []struct {
			Name        string `json:"name"`
			Replacement string `json:"replacement"`
		} `json:"abandoned"`
	}
	type diagnostic struct {
		Scope     string    `json:"scope"`
		Qualified *bool     `json:"qualified"`
		Complete  *bool     `json:"complete"`
		Inputs    []input   `json:"inputs"`
		Projects  []project `json:"projects"`
	}
	check := func(t *testing.T, bundle string, wantCode int) (diagnostic, string) {
		t.Helper()
		var out, diag bytes.Buffer
		if code := journeyCommand([]string{"coverage", repo, revision, bundle}, "", &out, &diag); code != wantCode {
			t.Fatalf("coverage exited %d, want %d: %s%s", code, wantCode, out.String(), diag.String())
		}
		var doc diagnostic
		if wantCode == 0 {
			if err := json.Unmarshal(out.Bytes(), &doc); err != nil {
				t.Fatal(err)
			}
		}
		return doc, out.String() + diag.String()
	}
	all := capture(t, "all", 3)
	prod := capture(t, "prod", 0)
	for _, tc := range []struct {
		scope, bundle    string
		passes, findings int
	}{{"all", all, 2, 2}, {"prod", filepath.Join(prod, "raw"), 1, 1}} {
		t.Run(tc.scope, func(t *testing.T) {
			doc, output := check(t, tc.bundle, 0)
			if !strings.Contains(output, `"recommendation_evidence":{"status":"missing"`) || !strings.Contains(output, `"recommendations_available":false`) {
				t.Fatal("recommendation gap absent from installed coverage")
			}
			byID := map[string]project{}
			for _, p := range doc.Projects {
				byID[p.ID] = p
			}
			root, api := byID["php:."], byID["php:services/api"]
			if doc.Scope != tc.scope || doc.Qualified == nil || *doc.Qualified || doc.Complete == nil || *doc.Complete ||
				!root.Expected || root.Outcome != "audited" || len(root.Passes) != tc.passes || len(root.Observations) != tc.findings {
				t.Fatalf("missing independently reconciled root evidence or unqualified status: %s", output)
			}
			if len(root.Abandoned) != 1 || root.Abandoned[0].Name != "old/pkg" || root.Abandoned[0].Replacement != "new/pkg" {
				t.Fatalf("abandonment was lost or treated as an advisory: %s", output)
			}
			if !api.Expected || len(api.Passes) != tc.passes || len(api.Observations) != 1 || len(api.Abandoned) != 1 ||
				byID["python:."].Outcome != "audited" {
				t.Fatalf("partial or unrelated project evidence disappeared: %s", output)
			}
			if tc.scope == "all" && (api.Outcome != "failed" || api.Passes[0].Exit == nil || *api.Passes[0].Exit != 100 || api.Passes[0].Status != "failed" ||
				api.Passes[1].Scope != "prod" || !api.Passes[1].SourcesBound) {
				t.Fatalf("partial Composer pass was collapsed: %s", output)
			}
			if tc.scope == "prod" && (root.Passes[0].Scope != "prod" || !root.Passes[0].SourcesBound || root.Observations[0].Scope != "prod" || api.Outcome != "audited") {
				t.Fatalf("production bundle was interpreted as an all-scope bundle: %s", output)
			}
			inputs := map[string]input{}
			for _, entry := range doc.Inputs {
				inputs[entry.Path] = entry
			}
			for path, sha := range map[string]string{"composer.json": manifestSHA256, "composer.lock": lockSHA256} {
				if entry := inputs[path]; entry.SHA256 != sha || entry.Status != "bound" {
					t.Fatalf("root input not bound: %+v", entry)
				}
			}
			if entry := inputs["symfony.lock"]; entry.SHA256 != recipeSHA256 || entry.Status != "held" ||
				!strings.Contains(strings.Join(entry.Reasons, " "), "recipe") || !strings.Contains(output, "extensions") {
				t.Fatalf("missing Symfony recipe or PHP runtime hold: %s", output)
			}
		})
	}
	t.Run("expected nested project lacks any native pass", func(t *testing.T) {
		if err := os.Remove(nestedLock); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { put(t, nestedLock, lockData) })
		doc, output := check(t, capture(t, "prod", 3), 0)
		for _, p := range doc.Projects {
			if p.ID == "php:services/api" && p.Expected && p.Outcome == "no_lockfile" &&
				len(p.Passes) == 1 && p.Passes[0].Status == "missing" && !p.Passes[0].SourcesBound {
				return
			}
		}
		t.Fatalf("expected missing Composer pass was omitted: %s", output)
	})
	t.Run("changed checkout source bytes", func(t *testing.T) {
		put(t, manifest, append(bytes.Clone(manifestData), '\n'))
		put(t, lock, append(bytes.Clone(lockData), '\n'))
		doc, output := check(t, capture(t, "prod", 0), 0)
		inputs := map[string]input{}
		for _, entry := range doc.Inputs {
			inputs[entry.Path] = entry
		}
		for path, sha := range map[string]string{"composer.json": manifestSHA256, "composer.lock": lockSHA256} {
			entry := inputs[path]
			if entry.SHA256 != sha || entry.Status != "held" || !strings.Contains(strings.Join(entry.Reasons, " "), "SHA-256 differs") {
				t.Fatalf("changed checkout input falsely bound: %+v", entry)
			}
		}
		if !strings.Contains(output, "PKSA-x001-test-test") {
			t.Fatalf("unbound source suppressed positive observations: %s", output)
		}
	})
	t.Run("tampered detector output", func(t *testing.T) {
		files, err := filepath.Glob(filepath.Join(all, "raw", "projects", "*", "composer-all.json"))
		if err != nil || len(files) != 2 {
			t.Fatalf("locate captured Composer reports: %v %v", files, err)
		}
		put(t, files[0], []byte("{}"))
		if _, output := check(t, all, 1); !strings.Contains(output, "SHA-256") {
			t.Fatal(output)
		}
	})
}
