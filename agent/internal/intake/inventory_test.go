package intake

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestInventoryUsesCommittedWorkspacesAndLocks(t *testing.T) {
	repo := t.TempDir()
	fixtureGit(t, repo, "init", "-q")
	npm := `{"lockfileVersion":3,"packages":{}}`
	pnpm := "lockfileVersion: '9.0'\nimporters:\n  .: {}\n  sub/service: {}\n"
	files := map[string]string{
		"npm/package.json":                   `{"workspaces":{"packages":["packages/**","!packages/skip"]}}`,
		"npm/package-lock.json":              npm,
		"npm/packages/nested/a/package.json": `{"name":"a"}`,
		"npm/packages/skip/package.json":     `{"name":"skip"}`,
		"pnpm/package.json":                  `{"packageManager":"pnpm@11.25.0"}`,
		"pnpm/pnpm-lock.yaml":                pnpm,
		"pnpm/pnpm-workspace.yaml":           "packages:\n  - sub/*\n",
		"pnpm/sub/service/package.json":      `{"name":"service"}`,
	}
	for name, contents := range files {
		file := filepath.Join(repo, name)
		if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
	}
	fixtureGit(t, repo, "add", ".")
	fixtureGit(t, repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false", "commit", "-qm", "workspaces")
	revision := fixtureGit(t, repo, "rev-parse", "HEAD")
	wantTree := fixtureGit(t, repo, "rev-parse", "HEAD^{tree}")
	if err := os.WriteFile(filepath.Join(repo, "pnpm", "pnpm-lock.yaml"), []byte("uncommitted lock"), 0600); err != nil {
		t.Fatal(err)
	}
	tree, projects, err := Inventory(repo, revision)
	if err != nil || tree != wantTree || len(projects) != 2 {
		t.Fatalf("tree=%s, projects=%+v, error=%v", tree, projects, err)
	}
	if p := projects[0]; p.ID != "npm:npm" || p.ExpectedLockSHA256 != digest([]byte(npm)) || !slices.Equal(p.Members, []string{".", "packages/nested/a"}) {
		t.Fatalf("npm inventory %+v", p)
	}
	if p := projects[1]; p.ID != "pnpm:pnpm" || p.ExpectedLockSHA256 != digest([]byte(pnpm)) || !slices.Equal(p.Members, []string{".", "sub/service"}) {
		t.Fatalf("pnpm inventory %+v", p)
	}
	empty := "pnpm/sub/empty/package.json"
	if err := os.MkdirAll(filepath.Dir(filepath.Join(repo, empty)), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, empty), []byte(`{"name":"empty"}`), 0600); err != nil {
		t.Fatal(err)
	}
	fixtureGit(t, repo, "add", empty)
	fixtureGit(t, repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false", "commit", "-qm", "omitted empty workspace")
	revision = fixtureGit(t, repo, "rev-parse", "HEAD")
	if _, _, err := Inventory(repo, revision); err == nil || !strings.Contains(err.Error(), "sub/empty") {
		t.Errorf("omitted zero-dependency workspace should stay held: %v", err)
	}
	config := "pnpm/pnpm-workspace.yaml"
	if err := os.WriteFile(filepath.Join(repo, config), []byte("packages:\n  - '{sub,extra}/*'\n"), 0600); err != nil {
		t.Fatal(err)
	}
	fixtureGit(t, repo, "add", config)
	fixtureGit(t, repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false", "commit", "-qm", "unsupported workspace pattern")
	revision = fixtureGit(t, repo, "rev-parse", "HEAD")
	if _, _, err := Inventory(repo, revision); err == nil || !strings.Contains(err.Error(), "unsupported pnpm workspace pattern") {
		t.Errorf("unsupported workspace pattern should stay held: %v", err)
	}

}
