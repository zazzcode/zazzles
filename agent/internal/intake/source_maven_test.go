package intake

import (
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	audit "github.com/zazzcode/zazzles/audit/cli"
	"github.com/zazzcode/zazzles/internal/mavenprobe"
)

const (
	mavenFixture = "testdata/maven-probe-run"
	// parentsFixture is a run of a project whose parents are no modules, with an osv-scanner.toml.
	parentsFixture = "testdata/maven-parents-run"
)

// mavenBundle copies the saved run of the probe and records another revision in the copy.
func mavenBundle(t *testing.T, revision string) string {
	t.Helper()
	_, recorded := mavenprobe.Repository(t)
	return runOfAnotherRevision(t, mavenFixture, recorded, revision)
}

func runOfAnotherRevision(t *testing.T, fixture, recorded, revision string) string {
	t.Helper()
	bundle := filepath.Join(t.TempDir(), "bundle")
	if err := os.CopyFS(bundle, os.DirFS(fixture)); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{manifestPath, findingsPath} {
		data, err := os.ReadFile(filepath.Join(bundle, name))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), recorded) {
			t.Fatalf("%s does not record the revision %s", name, recorded)
		}
		if err := os.WriteFile(filepath.Join(bundle, name), []byte(strings.ReplaceAll(string(data), recorded, revision)), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return bundle
}

func mavenCoverage(t *testing.T, repository, revision, bundle string) (CoverageDiagnostic, diagnosticProject) {
	t.Helper()
	got, err := ReadCoverage(repository, revision, bundle)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Projects) != 1 || got.Projects[0].ID != "maven:." {
		t.Fatalf("projects %+v", got.Projects)
	}
	if got.RecommendationsAvailable || got.Qualified || got.Complete {
		t.Errorf("available %v, qualified %v, complete %v", got.RecommendationsAvailable, got.Qualified, got.Complete)
	}
	paths := map[string]bool{}
	for _, in := range got.Inputs {
		if in.Path == "" || paths[in.Path] || in.Status != "bound" && len(in.Reasons) == 0 {
			t.Errorf("an input without a path, listed twice or held without a reason: %+v", in)
		}
		paths[in.Path] = true
	}
	return got, got.Projects[0]
}

// edited writes files into a repository, removes those without a text, and commits the result.
func edited(t *testing.T, repository string, files map[string]string) (revision string) {
	t.Helper()
	for name, text := range files {
		name = filepath.Join(repository, name)
		if text == "" {
			if err := os.Remove(name); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(name), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return mavenprobe.Commit(t, repository)
}

func inputOf(t *testing.T, d CoverageDiagnostic, name string) diagnosticInput {
	t.Helper()
	i := slices.IndexFunc(d.Inputs, func(in diagnosticInput) bool { return in.Path == name })
	if i < 0 {
		t.Fatalf("%s is no input: %+v", name, d.Inputs)
	}
	return d.Inputs[i]
}

func TestMavenCoverage(t *testing.T) {
	repository, revision := mavenprobe.Repository(t)
	got, p := mavenCoverage(t, repository, revision, mavenFixture)
	if !p.Expected || p.Outcome != "audited" || p.Reason != "" || p.Tool != "osv-scanner" || p.ToolVersion != "2.7.1" {
		t.Errorf("project %+v", p)
	}
	if len(p.Passes) != 1 {
		t.Fatalf("passes %+v", p.Passes)
	}
	if pass := p.Passes[0]; pass.Source != "pom.xml" || pass.Scope != "all" || pass.Status != "audited" || pass.Reason != "" ||
		pass.Exit == nil || *pass.Exit != 1 || !pass.SourcesBound || pass.ResponseSHA256 == "" {
		t.Errorf("pass %+v", pass)
	}
	if len(got.Inputs) != len(mavenprobe.Files) {
		t.Errorf("inputs %+v", got.Inputs)
	}
	for _, name := range mavenprobe.Files {
		data, err := os.ReadFile(filepath.Join(repository, name))
		if err != nil {
			t.Fatal(err)
		}
		if in := inputOf(t, got, name); in.Status != "bound" || in.SHA256 != digest(data) || in.ProjectID != "maven:." || in.Kind != "manifest" || len(in.Reasons) != 0 {
			t.Errorf("input %+v", in)
		}
	}
	data, err := os.ReadFile(filepath.Join(mavenFixture, findingsPath))
	if err != nil {
		t.Fatal(err)
	}
	var report struct {
		Projects []struct{ Libraries []diagnosticLibrary }
	}
	if err := json.Unmarshal(data, &report); err != nil {
		t.Fatal(err)
	}
	if len(p.Observations) != 10 || !reflect.DeepEqual(p.Observations, report.Projects[0].Libraries) {
		t.Errorf("observations %+v", p.Observations)
	}
	for _, l := range p.Observations {
		if len(l.Advisories) == 0 || slices.ContainsFunc(l.Advisories, func(a diagnosticAssociation) bool { return len(a.IDs) == 0 }) {
			t.Errorf("%s has an advisory without an ID: %+v", l.Name, l.Advisories)
		}
	}
}

func TestMavenCoverageHoldsPlanning(t *testing.T) {
	repository, revision := mavenprobe.Repository(t)
	got, p := mavenCoverage(t, repository, revision, mavenFixture)
	if r := p.RecommendationEvidence; r.Status != "unsupported" || r.Recovery != "review_capability" || !slices.Equal(r.Reasons, []string{"unsupported_assessment"}) {
		t.Errorf("evidence %+v", r)
	}
	if slices.ContainsFunc(got.Reasons, func(r string) bool { return strings.HasPrefix(r, "no recognized") }) {
		t.Errorf("reasons say that no input was recognized: %q", got.Reasons)
	}
	// What the run itself could not establish reaches the reader of this answer.
	if !slices.ContainsFunc(got.Limits, func(l string) bool { return strings.Contains(l, "checked only against the advisories") }) {
		t.Errorf("limits %q", got.Limits)
	}
}

func TestMavenBinding(t *testing.T) {
	const differs = "raw Audit source SHA-256 differs from the committed blob"
	remove := func(names ...string) func(*testing.T, string) {
		return func(t *testing.T, dir string) {
			for _, name := range names {
				if err := os.Remove(filepath.Join(dir, name)); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	write := func(t *testing.T, name string, data []byte) {
		if err := os.MkdirAll(filepath.Dir(name), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		name                string
		edit                func(t *testing.T, dir string)
		held                map[string]string // the reason of each held input
		expected, passBound bool
		orphan              string
	}{
		{name: "a changed file", expected: true, held: map[string]string{"app/pom.xml": differs}, edit: func(t *testing.T, dir string) {
			name := filepath.Join(dir, "app/pom.xml")
			data, err := os.ReadFile(name)
			if err != nil {
				t.Fatal(err)
			}
			write(t, name, append(data, '\n'))
		}},
		{name: "a removed file", expected: true, held: map[string]string{"lib/pom.xml": "absent from the committed tree"}, edit: remove("lib/pom.xml")},
		{name: "a file that the run did not read", expected: true, passBound: true, held: map[string]string{"new/pom.xml": "no Maven project of the run names"}, orphan: "new/pom.xml",
			edit: func(t *testing.T, dir string) { write(t, filepath.Join(dir, "new/pom.xml"), []byte("<project/>")) }},
		{name: "a skipped directory", expected: true, passBound: true,
			edit: func(t *testing.T, dir string) { write(t, filepath.Join(dir, "build/pom.xml"), []byte("<project/>")) }},
		{name: "a copy that a build wrote", expected: true, passBound: true,
			edit: func(t *testing.T, dir string) {
				write(t, filepath.Join(dir, "app/target/classes/pom.xml"), []byte("<project/>"))
			}},
		{name: "every file removed", held: map[string]string{"pom.xml": "absent", "app/pom.xml": "absent", "lib/pom.xml": "absent"}, edit: func(t *testing.T, dir string) {
			remove(mavenprobe.Files...)(t, dir)
			write(t, filepath.Join(dir, "README.md"), []byte("empty\n"))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repository, _ := mavenprobe.Repository(t)
			tc.edit(t, repository)
			revision := mavenprobe.Commit(t, repository)
			got, p := mavenCoverage(t, repository, revision, mavenBundle(t, revision))
			if p.Expected != tc.expected || len(p.Observations) != 10 || len(p.Passes) != 1 {
				t.Fatalf("project %+v", p)
			}
			pass, incomplete := p.Passes[0], slices.Contains(p.RecommendationEvidence.Reasons, "capture_or_inputs_incomplete")
			if want := map[bool]string{true: "audited", false: "held"}[tc.passBound]; pass.SourcesBound != tc.passBound || pass.Status != want || incomplete == tc.passBound {
				t.Errorf("pass %+v, evidence %q", pass, p.RecommendationEvidence.Reasons)
			}
			held := 0
			for _, in := range got.Inputs {
				if in.Status == "bound" {
					continue
				}
				held++
				if want, ok := tc.held[in.Path]; !ok || !strings.Contains(strings.Join(in.Reasons, " "), want) {
					t.Errorf("input %+v", in)
				}
			}
			if held != len(tc.held) {
				t.Errorf("%d held inputs, want %d: %+v", held, len(tc.held), got.Inputs)
			}
			named := slices.ContainsFunc(got.Reasons, func(r string) bool {
				return strings.Contains(r, "in no Maven project of the run") && strings.Contains(r, "new/pom.xml")
			})
			if copied := slices.ContainsFunc(got.Reasons, func(r string) bool { return strings.HasSuffix(r, "starts no project: app/target/classes/pom.xml") }); copied != (tc.name == "a copy that a build wrote") {
				t.Errorf("reasons %q", got.Reasons)
			}
			if named != (tc.orphan != "") || tc.orphan != "" && inputOf(t, got, tc.orphan).ProjectID != "" {
				t.Errorf("reasons %q, inputs %+v", got.Reasons, got.Inputs)
			}
		})
	}
}

// editedMavenRun changes the run document of a saved run and lets Audit write the findings that belong
// to it. code is Audit's exit code.
func editedMavenRun(t *testing.T, bundle string, code int, edit func(run, entry, project map[string]any)) string {
	t.Helper()
	name := filepath.Join(bundle, manifestPath)
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	var run map[string]any
	if err := json.Unmarshal(data, &run); err != nil {
		t.Fatal(err)
	}
	entry := run["projects"].([]any)[0].(map[string]any)
	edit(run, entry, entry["project"].(map[string]any))
	if data, err = json.Marshal(run); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, data, 0600); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "edited")
	var log strings.Builder
	got := audit.Run([]string{"ingest", "--raw", filepath.Join(bundle, "raw"), "--out", out}, audit.Env{}, &log, &log)
	if _, err := os.Stat(filepath.Join(out, findingsPath)); err != nil || got != code {
		t.Fatalf("Audit exited %d, want %d: %s", got, code, log.String())
	}
	return out
}

func TestMavenCoverageWithoutInventory(t *testing.T) {
	const reason = "Maven Central could not be read"
	repository, revision := mavenprobe.Repository(t)
	bundle := editedMavenRun(t, mavenBundle(t, revision), 3, func(run, entry, project map[string]any) {
		delete(entry, "inventory")
		entry["passes"], project["inputs"] = []any{}, []any{}
		entry["outcome"], entry["outcome_reason"] = "failed", reason
		project["status"], project["reason"] = "failed", reason
		// A run without a pass did not see the scanner work.
		run["run"].(map[string]any)["tools"] = []any{}
	})
	got, p := mavenCoverage(t, repository, revision, bundle)
	if !p.Expected || p.Outcome != "failed" || p.Reason != reason || len(p.Passes) != 0 || len(p.Observations) != 0 {
		t.Errorf("project %+v", p)
	}
	if r := p.RecommendationEvidence; r.Status != "unsupported" || !slices.Contains(r.Reasons, "capture_or_inputs_incomplete") {
		t.Errorf("evidence %+v", r)
	}
	// The run names the project's modules, so none of their files is outside every project.
	for _, name := range mavenprobe.Files {
		if in := inputOf(t, got, name); in.Status != "held" || in.ProjectID != "maven:." || !slices.Equal(in.Reasons, []string{"the run holds no inventory for the project"}) {
			t.Errorf("input %+v", in)
		}
	}
	if slices.ContainsFunc(got.Reasons, func(r string) bool { return strings.Contains(r, "in no Maven project") }) {
		t.Errorf("reasons %q", got.Reasons)
	}
}

// A run names the files of the target that decided the versions and are no module. They are bound as
// the modules are: here a parent with another name than pom.xml.
func TestMavenBindsTheOtherFiles(t *testing.T) {
	const name, parent = "parent/base.xml", "<project><!-- the file that the run read --></project>"
	for _, tc := range []struct {
		name, committed, reason string
	}{
		{"the file of the run", parent, ""},
		{"another version", parent + "\n", "raw Audit source SHA-256 differs from the committed blob"},
		{"no file", "", "absent from the committed tree"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repository, revision := mavenprobe.Repository(t)
			if tc.committed != "" {
				if err := os.Mkdir(filepath.Join(repository, "parent"), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(repository, name), []byte(tc.committed), 0600); err != nil {
					t.Fatal(err)
				}
				revision = mavenprobe.Commit(t, repository)
			}
			copied := mavenBundle(t, revision)
			sum := editedInventory(t, copied, func(inventory map[string]any) {
				inventory["files"] = []any{map[string]any{"path": name, "sha256": digest([]byte(parent))}}
			})
			bundle := editedMavenRun(t, copied, 0, func(_, entry, _ map[string]any) {
				entry["inventory"].(map[string]any)["sha256"] = sum
			})
			got, p := mavenCoverage(t, repository, revision, bundle)
			bound := tc.reason == ""
			if in := inputOf(t, got, name); (in.Status == "bound") != bound || in.ProjectID != "maven:." || in.Kind != "included_source" ||
				!strings.Contains(strings.Join(in.Reasons, " "), tc.reason) {
				t.Errorf("input %+v", in)
			}
			if pass := p.Passes[0]; pass.SourcesBound != bound || (pass.Status == "audited") != bound {
				t.Errorf("pass %+v", pass)
			}
			if in := inputOf(t, got, "app/pom.xml"); in.Status != "bound" {
				t.Errorf("a module is not bound: %+v", in)
			}
		})
	}
}

// The real run of a project whose parents are no modules: every file that decided the packages, and
// every place where a parent was looked for in vain, is compared with the commit.
func TestMavenParents(t *testing.T) {
	const absent, differs = "absent from the committed tree", "raw Audit source SHA-256 differs from the committed blob"
	all := map[string]string{"pom.xml": "manifest", "app/pom.xml": "manifest", "lib/pom.xml": "manifest",
		"parent/base.xml": "included_source", "other/base.xml": "passed_parent", "osv-scanner.toml": "scanner_config"}
	for _, tc := range []struct {
		name  string
		files map[string]string // the change to the commit
		held  string            // the one held input, or "" when all are bound
		want  string
	}{
		{name: "the commit of the run"},
		{name: "a directory where the run found no parent", files: map[string]string{"gone/README.md": "none\n"}},
		{name: "a file where the run found no parent", files: map[string]string{"gone/pom.xml": mavenprobe.RemoteParent}, held: "gone/pom.xml", want: "the run found no file here when it looked for a parent, and the commit holds one"},
		{name: "another file where the run passed one", files: map[string]string{"other/base.xml": mavenprobe.RemoteParent}, held: "other/base.xml", want: differs},
		{name: "no file where the run passed one", files: map[string]string{"other/base.xml": ""}, held: "other/base.xml", want: absent},
		{name: "another local parent", files: map[string]string{"parent/base.xml": mavenprobe.RemoteParent}, held: "parent/base.xml", want: differs},
		{name: "no local parent", files: map[string]string{"parent/base.xml": ""}, held: "parent/base.xml", want: absent},
		{name: "a scanner configuration that is not committed", files: map[string]string{"osv-scanner.toml": ""}, held: "osv-scanner.toml", want: absent},
		{name: "another scanner configuration", files: map[string]string{"osv-scanner.toml": "# other\n"}, held: "osv-scanner.toml", want: differs},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repository, recorded := mavenprobe.ParentsRepository(t)
			revision := recorded
			if tc.files != nil {
				revision = edited(t, repository, tc.files)
			}
			got, p := mavenCoverage(t, repository, revision, runOfAnotherRevision(t, parentsFixture, recorded, revision))
			pass, bound := p.Passes[0], tc.held == ""
			if pass.SourcesBound != bound || (pass.Status == "audited") != bound || !p.Expected {
				t.Errorf("project %+v", p)
			}
			if want := []diagnosticRawSource{{"osv-scanner.toml", digest([]byte(mavenprobe.Parents["osv-scanner.toml"]))}}; !slices.Equal(pass.RawSources, want) {
				t.Errorf("raw sources %+v", pass.RawSources)
			}
			for name, kind := range all {
				if in := inputOf(t, got, name); in.ProjectID != "maven:." || in.Kind != kind || (in.Status == "bound") != (name != tc.held) {
					t.Errorf("input %+v", in)
				}
			}
			if !bound {
				if in := inputOf(t, got, tc.held); in.Status != "held" || !strings.Contains(strings.Join(in.Reasons, "; "), tc.want) {
					t.Errorf("input %+v", in)
				}
			}
			if _, known := all[tc.held]; len(got.Inputs) != len(all)+map[bool]int{true: 1}[!bound && !known] {
				t.Errorf("inputs %+v", got.Inputs)
			}
		})
	}
}

// The commit has a scanner configuration that the run did not use: it was missing when Audit ran.
func TestMavenScannerConfigThatTheRunMissed(t *testing.T) {
	repository, _ := mavenprobe.Repository(t)
	revision := edited(t, repository, map[string]string{"osv-scanner.toml": "# settings\n", "app/osv-scanner.toml": "# not read\n"})
	got, p := mavenCoverage(t, repository, revision, mavenBundle(t, revision))
	if pass := p.Passes[0]; pass.SourcesBound || pass.Status != "held" || len(pass.RawSources) != 0 {
		t.Errorf("pass %+v", pass)
	}
	if in := inputOf(t, got, "osv-scanner.toml"); in.Status != "held" || in.ProjectID != "maven:." ||
		!slices.Equal(in.Reasons, []string{"committed OSV-Scanner configuration was omitted from the raw Audit pass"}) {
		t.Errorf("input %+v", in)
	}
	// OSV-Scanner reads only the one beside the root.
	if in := inputOf(t, got, "app/osv-scanner.toml"); in.ProjectID != "" {
		t.Errorf("input %+v", in)
	}
}

// A Python project in the same directory owns the configuration too. The file has one row, and the Maven
// pass holds it.
func TestMavenScannerConfigBesidePython(t *testing.T) {
	repository, _ := mavenprobe.Repository(t)
	revision := edited(t, repository, map[string]string{"osv-scanner.toml": "# settings\n", "requirements.txt": "flask==3.0.0\n"})
	got, err := ReadCoverage(repository, revision, mavenBundle(t, revision))
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Projects) != 2 || got.Projects[0].ID != "maven:." || got.Projects[0].Passes[0].SourcesBound {
		t.Errorf("projects %+v", got.Projects)
	}
	rows := slices.DeleteFunc(slices.Clone(got.Inputs), func(in diagnosticInput) bool { return in.Path != "osv-scanner.toml" })
	if len(rows) != 1 || rows[0].ProjectID != "python:." || rows[0].Status != "held" ||
		!slices.Contains(rows[0].Reasons, "committed OSV-Scanner configuration was omitted from the raw Audit pass") {
		t.Errorf("rows %+v", rows)
	}
}

// An inventory that Audit did not resolve itself says nothing about the commit, also when it names the
// files of the project.
func TestMavenSuppliedInventory(t *testing.T) {
	const reason = "the inventory was supplied to the run, so nothing binds it to the commit"
	for _, manifests := range []bool{false, true} {
		repository, revision := mavenprobe.Repository(t)
		copied := mavenBundle(t, revision)
		sum := editedInventory(t, copied, func(inventory map[string]any) {
			inventory["level"] = "built"
			for _, m := range inventory["modules"].([]any) {
				if m := m.(map[string]any); !manifests {
					delete(m, "manifest")
					delete(m, "manifest_sha256")
				}
			}
		})
		bundle := editedMavenRun(t, copied, 0, func(_, entry, _ map[string]any) {
			entry["inventory"].(map[string]any)["sha256"] = sum
		})
		got, p := mavenCoverage(t, repository, revision, bundle)
		if pass := p.Passes[0]; !p.Expected || len(p.Observations) != 10 || pass.SourcesBound || pass.Status != "held" || pass.Reason != reason {
			t.Errorf("manifests %v: project %+v", manifests, p)
		}
		if len(got.Inputs) != len(mavenprobe.Files) {
			t.Errorf("manifests %v: inputs %+v", manifests, got.Inputs)
		}
		for _, name := range mavenprobe.Files {
			if in := inputOf(t, got, name); in.Status != "held" || in.ProjectID != "maven:." || !slices.Equal(in.Reasons, []string{reason}) {
				t.Errorf("manifests %v: input %+v", manifests, in)
			}
		}
		if slices.ContainsFunc(got.Reasons, func(r string) bool { return strings.Contains(r, "in no Maven project") }) {
			t.Errorf("manifests %v: reasons %q", manifests, got.Reasons)
		}
	}
}

// editedInventory changes the inventory of a saved run and returns its new digest.
func editedInventory(t *testing.T, bundle string, edit func(inventory map[string]any)) string {
	t.Helper()
	name := filepath.Join(bundle, "raw", "projects", "1", "inventory.json")
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	var inventory map[string]any
	if err := json.Unmarshal(data, &inventory); err != nil {
		t.Fatal(err)
	}
	edit(inventory)
	if data, err = json.Marshal(inventory); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, data, 0600); err != nil {
		t.Fatal(err)
	}
	return digest(data)
}

// OSV-Scanner exits 128 when it is given no package. That is no failed scan of a project that has
// none, such as a parent project, and it is one of every other project.
func TestMavenCoverageWithoutPackages(t *testing.T) {
	for _, empty := range []bool{true, false} {
		repository, revision := mavenprobe.Repository(t)
		copied := mavenBundle(t, revision)
		if err := os.WriteFile(filepath.Join(copied, "raw", "projects", "1", "osv-scanner-all.json"), nil, 0600); err != nil {
			t.Fatal(err)
		}
		sum := editedInventory(t, copied, func(inventory map[string]any) {
			if !empty {
				return
			}
			delete(inventory, "releases")
			inventory["limits"] = []any{}
			for _, m := range inventory["modules"].([]any) {
				m.(map[string]any)["packages"], m.(map[string]any)["edges"] = []any{}, []any{}
			}
		})
		bundle := editedMavenRun(t, copied, map[bool]int{true: 0, false: 3}[empty], func(_, entry, project map[string]any) {
			entry["inventory"].(map[string]any)["sha256"] = sum
			pass := entry["passes"].([]any)[0].(map[string]any)
			pass["exit"] = 128
			pass["input"].(map[string]any)["sha256"] = digest(nil)
			project["inputs"] = []any{pass["input"]}
			if !empty {
				entry["outcome"], entry["outcome_reason"] = "failed", "OSV-Scanner exited 128: no packages were extracted"
			}
		})
		_, p := mavenCoverage(t, repository, revision, bundle)
		want, incomplete := "failed", slices.Contains(p.RecommendationEvidence.Reasons, "capture_or_inputs_incomplete")
		if empty {
			want = "audited"
		}
		if p.Outcome != want || p.Passes[0].Status != want || incomplete == empty {
			t.Errorf("empty %v: project %+v", empty, p)
		}
	}
}

// A project without a finding is not a planned one either: nothing says that Audit looked for a plan.
func TestMavenCoverageWithoutFindings(t *testing.T) {
	repository, revision := mavenprobe.Repository(t)
	copied := mavenBundle(t, revision)
	name := filepath.Join(copied, "raw", "projects", "1", "osv-scanner-all.json")
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	var scan map[string]any
	if err := json.Unmarshal(data, &scan); err != nil {
		t.Fatal(err)
	}
	for _, result := range scan["results"].([]any) {
		for _, p := range result.(map[string]any)["packages"].([]any) {
			delete(p.(map[string]any), "vulnerabilities")
			delete(p.(map[string]any), "groups")
		}
	}
	if data, err = json.Marshal(scan); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, data, 0600); err != nil {
		t.Fatal(err)
	}
	bundle := editedMavenRun(t, copied, 0, func(_, entry, project map[string]any) {
		pass := entry["passes"].([]any)[0].(map[string]any)
		pass["exit"] = 0
		pass["input"].(map[string]any)["sha256"] = digest(data)
		project["inputs"] = []any{pass["input"]}
	})
	_, p := mavenCoverage(t, repository, revision, bundle)
	if p.Outcome != "audited" || len(p.Observations) != 0 || len(p.Passes) != 1 || p.Passes[0].Status != "audited" || !p.Passes[0].SourcesBound {
		t.Errorf("project %+v", p)
	}
	if r := p.RecommendationEvidence; r.Status != "unsupported" || !slices.Equal(r.Reasons, []string{"unsupported_assessment"}) {
		t.Errorf("evidence %+v", r)
	}
}

func TestMavenCoverageRefusesAnotherInventory(t *testing.T) {
	repository, revision := mavenprobe.Repository(t)
	bundle := mavenBundle(t, revision)
	name := path.Join("raw", "projects", "1", "inventory.json")
	data, err := os.ReadFile(filepath.Join(bundle, name))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bundle, name), append(data, '\n'), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadCoverage(repository, revision, bundle); err == nil || !strings.Contains(err.Error(), name+": SHA-256") {
		t.Fatalf("another inventory gave the error %v", err)
	}
}
