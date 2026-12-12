package intake

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBindChecksExactCommittedInputs(t *testing.T) {
	repository := t.TempDir()
	files := map[string]string{
		"package.json":             `{"name":"baseline","workspaces":["workspace/*"],"dependencies":{"root-lib":"^1"},"devDependencies":{"runner":"2"}}`,
		"workspace/a/package.json": `{"name":"a","optionalDependencies":{"member-lib":"~3"}}`,
		"package-lock.json":        `{"lockfileVersion":3,"packages":{"":{"dependencies":{"root-lib":"^1"},"devDependencies":{"runner":"2"}},"workspace/a":{"optionalDependencies":{"member-lib":"~3"}}}}`,
		".npmrc":                   "save-exact=true\n",
		".node-version":            "24.12.0\n",
	}
	for name, body := range files {
		file := filepath.Join(repository, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	fixtureGit(t, repository, "init", "-q")
	fixtureGit(t, repository, "add", ".")
	fixtureGit(t, repository, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false", "commit", "-qm", "binding inputs")
	revision := fixtureGit(t, repository, "rev-parse", "HEAD")
	tree, projects, err := Inventory(repository, revision)
	if err != nil {
		t.Fatal(err)
	}
	// The live checkout can be at a different state when replaying an immutable capture.
	if err := os.WriteFile(filepath.Join(repository, "package.json"), []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Run("one committed snapshot per binding", func(t *testing.T) {
		checkCommittedSnapshot(t, repository, revision, tree, projects, files)
	})
	for _, tc := range []struct {
		name  string
		edit  func(*bindingFixture)
		match string
	}{
		{"matching committed inputs", func(f *bindingFixture) {}, ""},
		{"no capture", func(f *bindingFixture) { f.noCapture = true }, "comparison capture is missing"},
		{"wrong baseline", func(f *bindingFixture) { f.declared["baseline_revision"] = strings.Repeat("0", 40) }, "baseline revision"},
		{"unstable inputs", func(f *bindingFixture) { f.observed["inputs_stable"] = false }, "inputs were not stable"},
		{"wrong root inventory", func(f *bindingFixture) { f.declared["project_roots"] = []string{"elsewhere"} }, "project roots"},
		{"dirty root manifest", func(f *bindingFixture) { f.inputs[0]["sha256"] = digest([]byte("{}")) }, "package.json"},
		{"dirty member manifest", func(f *bindingFixture) { f.inputs[1]["sha256"] = digest([]byte("{}")) }, "workspace/a/package.json"},
		{"wrong registry state", func(f *bindingFixture) {
			f.inputs[3]["state"], f.inputs[3]["size"], f.inputs[3]["sha256"] = "absent", 0, ""
		}, ".npmrc"},
		{"wrong runtime size", func(f *bindingFixture) { f.inputs[4]["size"] = 1 }, ".node-version"},
		{"missing lock input", func(f *bindingFixture) { f.inputs = append(f.inputs[:2], f.inputs[3:]...) }, "package-lock.json"},
		{"duplicate input", func(f *bindingFixture) { f.inputs = append(f.inputs, f.inputs[0]) }, "duplicate"},
		{"unexpected capture role", func(f *bindingFixture) { f.inputs[6]["role"] = "wrong" }, "unexpected"},
		{"tampered context", func(f *bindingFixture) { f.tamper = true }, "SHA-256 pin mismatch"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := bindingFixtureFor(revision, projects[0], files)
			tc.edit(&f)
			request := Request{Tree: tree, Revision: revision, Projects: projects, Bundles: f.save(t, t.TempDir())}
			err := Bind(repository, request, revision)
			if tc.match == "" && err != nil || tc.match != "" && (err == nil || !strings.Contains(err.Error(), tc.match)) {
				t.Fatalf("Bind = %v, want %q", err, tc.match)
			}
		})
	}
	if err := os.WriteFile(filepath.Join(repository, "package.json"), []byte(files["package.json"]), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, old, replacement, match string }{
		{"omitted root dependency", `"dependencies":{"root-lib":"^1"},`, "", "root-lib"},
		{"stale optional member selector", `"member-lib":"~3"`, `"member-lib":"~2"`, "member-lib"},
		{"extra lock-only dev dependency", `"runner":"2"`, `"runner":"2","lock-only":"1"`, "lock-only"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stale := make(map[string]string, len(files))
			for name, body := range files {
				stale[name] = body
			}
			stale["package-lock.json"] = strings.Replace(files["package-lock.json"], tc.old, tc.replacement, 1)
			if err := os.WriteFile(filepath.Join(repository, "package-lock.json"), []byte(stale["package-lock.json"]), 0600); err != nil {
				t.Fatal(err)
			}
			fixtureGit(t, repository, "add", "package-lock.json")
			fixtureGit(t, repository, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false", "commit", "-qm", tc.name)
			revision := fixtureGit(t, repository, "rev-parse", "HEAD")
			tree, projects, err := Inventory(repository, revision)
			if err != nil {
				t.Fatal(err)
			}
			f := bindingFixtureFor(revision, projects[0], stale)
			req := Request{Tree: tree, Revision: revision, Projects: projects, Bundles: f.save(t, t.TempDir())}
			if err := Bind(repository, req, revision); err == nil || !strings.Contains(err.Error(), tc.match) {
				t.Fatalf("Bind accepted or did not identify mismatched %s: %v", tc.match, err)
			}
		})
	}

}

func checkCommittedSnapshot(t *testing.T, repository, revision, tree string, projects []Project, files map[string]string) {
	t.Helper()
	f := bindingFixtureFor(revision, projects[0], files)
	req := Request{Tree: tree, Revision: revision, Projects: projects, Bundles: f.save(t, t.TempDir())}
	listings := 0
	blobs := map[string]int{}
	snapshot := newSnapshot(repository)
	snapshot.read = func(limit int, args ...string) ([]byte, error) {
		switch args[0] {
		case "ls-tree":
			listings++
		case "cat-file":
			blobs[args[2]]++
		}
		return gitRead(repository, limit, args...)
	}
	if err := snapshot.bind(req, revision); err != nil {
		t.Fatal(err)
	}
	if listings != 1 || len(blobs) != len(files) {
		t.Errorf("got %d tree listings and %d distinct blobs, want one listing and %d blobs", listings, len(blobs), len(files))
	}
	for id, reads := range blobs {
		if reads != 1 {
			t.Errorf("read blob %s %d times, want once", id, reads)
		}
	}
	if _, err := snapshot.blob(snapshot.objects["package.json"].id, 1); err == nil {
		t.Error("cached manifest bypassed a stricter size limit")
	}
}

type bindingFixture struct {
	manifest  map[string]any
	declared  map[string]any
	observed  map[string]any
	project   map[string]any
	inputs    []map[string]any
	noCapture bool
	tamper    bool
}

func bindingFixtureFor(revision string, project Project, files map[string]string) bindingFixture {
	native, observed := []map[string]any{}, []map[string]any{}
	for _, scope := range []string{"all", "prod"} {
		sum := digest([]byte(scope))
		native = append(native, map[string]any{"scope": scope, "exit": 0, "input": map[string]any{"sha256": sum}})
		observed = append(observed, map[string]any{"scope": scope, "exit": 0, "reason": "", "response_sha256": sum})
	}
	f := bindingFixture{
		manifest: map[string]any{"schema": "zazzles.audit.run/v1", "scope": "all", "mode": "run", "target_revision": revision,
			"projects": []any{map[string]any{"outcome": "audited", "passes": native,
				"lock_evidence": map[string]any{"sha256": project.ExpectedLockSHA256},
				"project": map[string]any{"dir": project.Dir, "ecosystem": project.Ecosystem, "workspaces": project.Members,
					"tool": map[string]any{"name": "npm", "version": "12.2.0"}}}}},
		declared: map[string]any{"schema": "zazzles.audit.comparison-context/v1", "kind": "declaration",
			"baseline_revision": revision, "lineage": "test", "project_roots": []string{"."}},
		observed: map[string]any{"scope": "all", "inputs_stable": true, "discovery": "complete"},
		project:  map[string]any{"dir": ".", "ecosystem": "npm", "tool": "npm", "tool_version": "12.2.0", "passes": observed},
	}
	for _, role := range [][2]string{
		{"package.json", "root_manifest"}, {"workspace/a/package.json", "member_manifest"},
		{"package-lock.json", "lock"}, {".npmrc", "registry_policy"}, {".node-version", "runtime_pin"},
		{".nvmrc", "runtime_pin"}, {"npm-shrinkwrap.json", "lock"},
	} {
		state, size, sum := "absent", 0, ""
		if body, exists := files[role[0]]; exists {
			state, size, sum = "present", len(body), digest([]byte(body))
		}
		f.inputs = append(f.inputs, map[string]any{"path": role[0], "role": role[1], "state": state, "size": size, "sha256": sum})
	}
	return f
}

func (f bindingFixture) save(t *testing.T, dir string) []Bundle {
	t.Helper()
	write := func(name string, v any) string {
		raw, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		if err := writeSnapshot(dir, name, raw); err != nil {
			t.Fatal(err)
		}
		return digest(raw)
	}
	if !f.noCapture {
		f.project["inputs"] = f.inputs
		f.observed["projects"] = []any{f.project}
		name := "raw/comparison-context.json"
		sum := write(name, map[string]any{"schema": "zazzles.audit.comparison-context/v1", "kind": "capture", "declared": f.declared, "observed": f.observed})
		if f.tamper {
			write(name, true)
		}
		f.manifest["comparison_context"] = map[string]any{"path": name, "sha256": sum}
	}
	a := Bundle{Scope: "all", Directory: dir, ManifestSHA256: write("raw/run.json", f.manifest)}
	p := a
	p.Scope = "production"
	return []Bundle{a, p}
}
