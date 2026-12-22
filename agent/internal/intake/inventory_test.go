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

func TestInventoryPnpmLockDocuments(t *testing.T) {
	const lock = "---\nlockfileVersion: '9.0'\nimporters:\n  .: {}\n  sub/service: {}\n"
	const importerError = `project ".": pnpm lock workspace importers are missing or unsupported`
	for _, tc := range []struct {
		name string
		lock string
		want string
	}{
		{"single explicit document", lock, ""},
		{"second well-formed document", lock + "---\nprivate-example-key: sample\n",
			`project ".": multiple pnpm lock documents are unsupported by automatic inventory`},
		{"malformed first document", "---\nprivate-example-key: [\n", importerError},
		{"malformed second document", lock + "---\nprivate-example-key: [\n", importerError},
		{"missing importers", "---\nlockfileVersion: '9.0'\n", importerError},
		{"missing root importer with second document", "---\nimporters:\n  sub/service: {}\n---\nprivate-example-key: sample\n", importerError},
		{"missing member importer", "---\nimporters:\n  .: {}\n",
			`project ".": pnpm committed workspace members [. sub/service] differ from lock importers [.]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := t.TempDir()
			files := map[string]string{
				"package.json":             `{"packageManager":"pnpm@12.23.0"}`,
				"pnpm-lock.yaml":           tc.lock,
				"pnpm-workspace.yaml":      "packages:\n  - sub/*\n",
				"sub/service/package.json": `{"name":"service"}`,
			}
			for name, contents := range files {
				file := filepath.Join(repo, filepath.FromSlash(name))
				if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(file, []byte(contents), 0600); err != nil {
					t.Fatal(err)
				}
			}
			fixtureGit(t, repo, "init", "-q")
			fixtureGit(t, repo, "add", ".")
			fixtureGit(t, repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false", "commit", "-qm", "pnpm documents")
			revision := fixtureGit(t, repo, "rev-parse", "HEAD")
			tree, projects, err := Inventory(repo, revision)
			if tc.want != "" {
				if err == nil || err.Error() != tc.want || tree != "" || len(projects) != 0 {
					t.Fatalf("Inventory = %q, %v, %v, want a hold with %q", tree, projects, err, tc.want)
				}
				return
			}
			if err != nil || len(projects) != 1 || !slices.Equal(projects[0].Members, []string{".", "sub/service"}) ||
				projects[0].ExpectedLockSHA256 != digest([]byte(lock)) {
				t.Fatalf("Inventory = %v, %v, want both committed members and the exact lock digest", projects, err)
			}

			projects[0].ExpectedLockSHA256 = digest([]byte(lock + "# changed evidence\n"))
			request := Request{Revision: revision, Tree: tree, Projects: projects}
			if err := Bind(repo, request, revision); err == nil || !strings.Contains(err.Error(), "inventory for pnpm:. differs") {
				t.Fatalf("Bind = %v, want changed pnpm lock evidence rejected", err)
			}
		})
	}
}

func TestInventoryPnpmWorkspaceWithoutPackages(t *testing.T) {
	const singleLock = "lockfileVersion: '9.0'\nimporters:\n  .: {}\n"
	const memberLock = "lockfileVersion: '9.0'\nimporters:\n  .: {}\n  sub/service: {}\n"
	const overridesOnly = "overrides:\n  minimatch@9.0.3: 11.0.20\n"
	for _, tc := range []struct {
		name, lock, config, want string
	}{
		{"settings only in a single project", singleLock, overridesOnly, ""},
		{"settings only beside member importers", memberLock, overridesOnly,
			`project ".": pnpm lock contains workspace importers but pnpm-workspace.yaml lists no packages`},
		{"packages key without a value", singleLock, "packages:\n" + overridesOnly, ""},
		{"packages key without a value beside member importers", memberLock, "packages: ~\n",
			`project ".": pnpm lock contains workspace importers but pnpm-workspace.yaml lists no packages`},
		{"packages key without a list", singleLock, "packages: sub/*\n",
			`project ".": pnpm-workspace.yaml packages must be a list`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := t.TempDir()
			files := map[string]string{
				"package.json":             `{"packageManager":"pnpm@11.25.0"}`,
				"pnpm-lock.yaml":           tc.lock,
				"pnpm-workspace.yaml":      tc.config,
				"sub/service/package.json": `{"name":"service"}`,
			}
			for name, contents := range files {
				file := filepath.Join(repo, filepath.FromSlash(name))
				if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(file, []byte(contents), 0600); err != nil {
					t.Fatal(err)
				}
			}
			fixtureGit(t, repo, "init", "-q")
			fixtureGit(t, repo, "add", ".")
			fixtureGit(t, repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false", "commit", "-qm", "pnpm settings")
			revision := fixtureGit(t, repo, "rev-parse", "HEAD")
			_, projects, err := Inventory(repo, revision)
			if tc.want != "" {
				if err == nil || err.Error() != tc.want {
					t.Fatalf("Inventory = %v, %v, want a hold with %q", projects, err, tc.want)
				}
				return
			}
			if err != nil || len(projects) != 1 || !slices.Equal(projects[0].Members, []string{"."}) {
				t.Fatalf("Inventory = %v, %v, want the root as the only member", projects, err)
			}
		})
	}
}
