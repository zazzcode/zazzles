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
	// projectsFixture is a run of two projects.
	projectsFixture = "testdata/maven-projects-run"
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
	got := mavenAnswer(t, repository, revision, bundle)
	if len(got.Projects) != 1 || got.Projects[0].ID != "maven:." {
		t.Fatalf("projects %+v", got.Projects)
	}
	return got, got.Projects[0]
}

func mavenAnswer(t *testing.T, repository, revision, bundle string) CoverageDiagnostic {
	t.Helper()
	got, err := ReadCoverage(repository, revision, bundle)
	if err != nil {
		t.Fatal(err)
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
	return got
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
		{name: "a file that the run did not read", expected: true, held: map[string]string{"new/pom.xml": "no Maven project of the run names"}, orphan: "new/pom.xml",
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

func withoutInventory(entry, project map[string]any, reason string) {
	delete(entry, "inventory")
	delete(entry, "sources")
	entry["passes"], project["inputs"] = []any{}, []any{}
	entry["outcome"], entry["outcome_reason"] = "failed", reason
	project["status"], project["reason"] = "failed", reason
}

func TestMavenCoverageWithoutInventory(t *testing.T) {
	const reason = "Maven Central could not be read"
	repository, revision := mavenprobe.Repository(t)
	bundle := editedMavenRun(t, mavenBundle(t, revision), 3, func(run, entry, project map[string]any) {
		withoutInventory(entry, project, reason)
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
				inventory["files"] = []any{map[string]any{"path": name, "state": "read", "sha256": digest([]byte(parent))}}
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
// every place where a parent or a module was looked for in vain, is compared with the commit.
func TestMavenParents(t *testing.T) {
	const absent, differs = "absent from the committed tree", "raw Audit source SHA-256 differs from the committed blob"
	all := map[string]string{"pom.xml": "manifest", "app/pom.xml": "manifest", "lib/pom.xml": "manifest",
		"parent/base.xml": "included_source", "other/base.xml": "included_source", "osv-scanner.toml": "scanner_config"}
	for _, tc := range []struct {
		name  string
		files map[string]string // the change to the commit
		held  string            // the one held input, or "" when all are bound
		want  string
	}{
		{name: "the commit of the run"},
		{name: "a directory where the run found no parent", files: map[string]string{"gone/README.md": "none\n"}},
		{name: "a file where the run found no parent", files: map[string]string{"gone/pom.xml": mavenprobe.RemoteParent}, held: "gone/pom.xml", want: "the run found nothing here, and the commit holds something at gone/pom.xml"},
		{name: "a module that the run did not find, in a skipped directory", files: map[string]string{"dist/pom.xml": mavenprobe.DistModule}, held: "dist/pom.xml", want: "the run found nothing here, and the commit holds something at dist/pom.xml"},
		{name: "a file at the directory of that module", files: map[string]string{"dist": mavenprobe.DistModule}, held: "dist/pom.xml", want: "the commit holds something at dist"},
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
			// The list of the run names the file, so nothing says that no project has it.
			if slices.ContainsFunc(got.Reasons, func(r string) bool { return strings.Contains(r, "pom.xml") }) {
				t.Errorf("reasons %q", got.Reasons)
			}
			if _, known := all[tc.held]; len(got.Inputs) != len(all)+map[bool]int{true: 1}[!bound && !known] {
				t.Errorf("inputs %+v", got.Inputs)
			}
		})
	}
}

// What the run found at a path decides, and not what the file was for. A path that Audit did not read
// cannot be compared, whatever the commit holds there.
func TestMavenStates(t *testing.T) {
	const (
		nothing = "the run found nothing here, and the commit holds something at "
		disks   = ", which some disks can take for the same path or for a directory of it"
		unread  = "the run could not read this place, for example because of a link, so nothing can be compared with the commit"
	)
	file := func(name, state string) any { return map[string]any{"path": name, "state": state} }
	link := func(t *testing.T, repository, name, to string) string {
		t.Helper()
		if err := os.Symlink(to, filepath.Join(repository, name)); err != nil {
			t.Fatal(err)
		}
		return mavenprobe.Commit(t, repository)
	}
	for _, tc := range []struct {
		name     string
		files    []any // the list of the run
		notNamed int
		commit   func(t *testing.T, repository string) (revision string)
		held     string // the held input
		want     string
		bound    bool
	}{
		{name: "absent in both", files: []any{file("it/pom.xml", "absent")}, bound: true},
		{name: "a module below target", files: []any{file("target/gen/pom.xml", "absent")}, held: "target/gen/pom.xml", want: nothing + "target/gen/pom.xml",
			commit: func(t *testing.T, r string) string {
				return edited(t, r, map[string]string{"target/gen/pom.xml": "<project/>"})
			}},
		{name: "a module with a file name of its own", files: []any{file("x/build.xml", "absent")}, held: "x/build.xml", want: nothing + "x/build.xml",
			commit: func(t *testing.T, r string) string {
				return edited(t, r, map[string]string{"x/build.xml": "<project/>"})
			}},
		{name: "a link to a directory", files: []any{file("it/pom.xml", "absent")}, held: "it/pom.xml", want: nothing + "it",
			commit: func(t *testing.T, r string) string { return link(t, r, "it", "lib") }},
		{name: "a directory with the name of the file", files: []any{file("up.xml", "absent")}, held: "up.xml", want: nothing + "up.xml",
			commit: func(t *testing.T, r string) string {
				return edited(t, r, map[string]string{"up.xml/base.xml": "<project/>"})
			}},
		{name: "a link that the run met", files: []any{file("it", "unreadable")}, held: "it", want: unread, commit: func(t *testing.T, r string) string { return link(t, r, "it", "lib") }},
		{name: "a link that the commit does not have", files: []any{file("it", "unreadable")}, held: "it", want: unread},
		{name: "a path that no saved run can hold", notNamed: 1},
		{name: "a path with a line break", files: []any{file("it\n/pom.xml", "absent")}, held: "it\n/pom.xml", want: "the path cannot be compared with the commit"},
		{name: "a file in place of a directory two levels up", files: []any{file("dist/p/pom.xml", "absent")}, held: "dist/p/pom.xml", want: nothing + "dist",
			commit: func(t *testing.T, r string) string { return edited(t, r, map[string]string{"dist": "text"}) }},
		{name: "a submodule", files: []any{file("sub/pom.xml", "absent")}, held: "sub/pom.xml", want: nothing + "sub",
			commit: func(t *testing.T, r string) string { return withSubmodule(t, r, "sub") }},
		{name: "a directory in another case", files: []any{file("Dist/it/pom.xml", "absent")}, held: "Dist/it/pom.xml", want: "the run found nothing here, and the commit holds dist/it/pom.xml" + disks,
			commit: func(t *testing.T, r string) string {
				return edited(t, r, map[string]string{"dist/it/pom.xml": "<project/>"})
			}},
		{name: "a link in another case", files: []any{file("It/pom.xml", "absent")}, held: "It/pom.xml", want: "the run found nothing here, and the commit holds it" + disks,
			commit: func(t *testing.T, r string) string { return link(t, r, "it", "lib") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repository, revision := mavenprobe.Repository(t)
			if tc.commit != nil {
				revision = tc.commit(t, repository)
			}
			copied := mavenBundle(t, revision)
			sum := editedInventory(t, copied, func(inventory map[string]any) {
				if tc.files != nil {
					inventory["files"] = tc.files
				}
				if tc.notNamed != 0 {
					inventory["files_not_named"] = tc.notNamed
				}
			})
			bundle := editedMavenRun(t, copied, 0, func(_, entry, _ map[string]any) {
				entry["inventory"].(map[string]any)["sha256"] = sum
			})
			got, p := mavenCoverage(t, repository, revision, bundle)
			if pass := p.Passes[0]; pass.SourcesBound != tc.bound || (pass.Status == "audited") != tc.bound {
				t.Errorf("pass %+v", pass)
			}
			if tc.held != "" {
				if in := inputOf(t, got, tc.held); in.Status != "held" || in.ProjectID != "maven:." || in.Reasons[len(in.Reasons)-1] != tc.want {
					t.Errorf("input %+v", in)
				}
			}
			if want := len(mavenprobe.Files) + map[bool]int{true: 1}[tc.held != ""]; len(got.Inputs) != want {
				t.Errorf("inputs %+v", got.Inputs)
			}
			if named := slices.ContainsFunc(got.Reasons, func(r string) bool {
				return strings.HasPrefix(r, "maven:.: 1 of the paths that the run read or looked for cannot be saved")
			}); named != (tc.notNamed != 0) {
				t.Errorf("reasons %q", got.Reasons)
			}
		})
	}
}

func withSubmodule(t *testing.T, repository, name string) (revision string) {
	t.Helper()
	inner := filepath.Join(repository, name)
	if err := os.Mkdir(inner, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(inner, "README.md"), []byte("a repository of its own\n"), 0600); err != nil {
		t.Fatal(err)
	}
	mavenprobe.Commit(t, inner)
	return mavenprobe.Commit(t, repository)
}

// A disk can ignore letter case and the Unicode form of a name, and a commit does not. The names are read
// from the committed tree, so the test needs no such disk.
func TestCommittedPathOnOtherDisks(t *testing.T) {
	const composed, apart = "caf\u00e9", "cafe\u0301"
	for _, tc := range []struct{ committed, name, want string }{
		{"dist/it/pom.xml", "Dist/it/pom.xml", "dist/it/pom.xml"},
		{"par/base.xml", "Par/base.xml", "par/base.xml"},
		{composed + "/base.xml", apart + "/base.xml", composed + "/base.xml"},
		{apart + "/base.xml", composed + "/base.xml", apart + "/base.xml"},
		{"CAF\u00c9/base.xml", apart + "/base.xml", "CAF\u00c9/base.xml"},
		{composed, apart + "/x/base.xml", composed}, // a file in place of a directory
		{"\ud55c/pom.xml", "\u1112\u1161\u11ab/pom.xml", "\ud55c/pom.xml"},
		{"dist/it/README.md", "Dist/it/pom.xml", ""},
		{"cafe/base.xml", composed + "/base.xml", ""},
		{"caf\u00e8/base.xml", composed + "/base.xml", ""},
		{"distit/pom.xml", "dist/it/pom.xml", ""},
	} {
		snapshot := &committedSnapshot{objects: map[string]gitTreeObject{}}
		for dir := path.Dir(tc.committed); dir != "."; dir = path.Dir(dir) {
			snapshot.objects[dir] = gitTreeObject{kind: "tree", id: "1"}
		}
		snapshot.objects[tc.committed] = gitTreeObject{kind: "blob", id: "2"}
		if got := snapshot.at(tc.name); got != tc.want {
			t.Errorf("%+q beside %+q: %+q, want %+q", tc.name, tc.committed, got, tc.want)
		}
	}
}

// Every pom.xml of a commit can make another one a module. So the two projects of the run are bound only
// when all of its files are, and each says what holds it.
func TestMavenProjectsAreBoundTogether(t *testing.T) {
	const listsBoth = "shop/pom.xml"
	const together = "every pom.xml of the repository can decide which files form a project, so its Maven projects are bound together or not at all"
	for _, tc := range []struct {
		name   string
		files  map[string]string              // the change to the commit
		edit   func(inventory map[string]any) // the change to the inventory of shop
		held   string                         // the held input, or ""
		causes string                         // the files that are not matched
		reason string                         // what the reason of the passes says after its first sentence
		failed bool                           // shop has no inventory
		parent bool                           // and shop/b reads its pom.xml
	}{
		{name: "the commit of the run"},
		{name: "the project lists the other one", files: map[string]string{listsBoth: mavenprobe.Lister("a", "b")}, held: listsBoth, causes: listsBoth},
		{name: "a file above both", files: map[string]string{"pom.xml": mavenprobe.Lister("shop", "shop/b")}, held: "pom.xml", causes: "pom.xml"},
		{name: "a module that the run did not find lists it", files: map[string]string{"shop/dist/agg.xml": mavenprobe.Lister("../a", "../b")}, held: "shop/dist/agg.xml", causes: "shop/dist/agg.xml"},
		{name: "another scanner configuration", files: map[string]string{"shop/b/osv-scanner.toml": "# other\n"}, held: "shop/b/osv-scanner.toml", causes: "shop/b/osv-scanner.toml"},
		{name: "a path that cannot be saved", reason: ". With a path that the run could not save: maven:shop", edit: func(inventory map[string]any) { inventory["files_not_named"] = 1 }},
		{name: "the projects do not agree on a file", held: "shop/b/pom.xml", causes: "shop/b/pom.xml", edit: func(inventory map[string]any) {
			inventory["files"] = []any{map[string]any{"path": "shop/b/pom.xml", "state": "read", "sha256": digest(nil)}}
		}},
		{name: "a project without an inventory", failed: true, reason: ". Without an inventory in the run: maven:shop"},
		{name: "a project without an inventory that is the parent of the other", failed: true, parent: true, reason: ". Without an inventory in the run: maven:shop"},
		{name: "a supplied inventory", reason: ". With an inventory that was supplied to the run: maven:shop", edit: func(inventory map[string]any) { inventory["level"] = "built" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repository, recorded := mavenprobe.ProjectsRepository(t)
			revision := recorded
			if tc.files != nil {
				revision = edited(t, repository, tc.files)
			}
			bundle := runOfAnotherRevision(t, projectsFixture, recorded, revision)
			if tc.edit != nil {
				sum := editedInventory(t, bundle, tc.edit)
				bundle = editedMavenRun(t, bundle, 0, func(_, entry, _ map[string]any) {
					entry["inventory"].(map[string]any)["sha256"] = sum
				})
			}
			if tc.failed {
				sum := editedInventoryOf(t, bundle, "2", func(inventory map[string]any) {
					if tc.parent {
						inventory["files"] = []any{map[string]any{"path": "shop/pom.xml", "state": "read", "sha256": digest([]byte(mavenprobe.Projects["shop/pom.xml"]))}}
					}
				})
				bundle = editedMavenRun(t, bundle, 3, func(run, entry, project map[string]any) {
					run["projects"].([]any)[1].(map[string]any)["inventory"].(map[string]any)["sha256"] = sum
					withoutInventory(entry, project, "a module has no file")
				})
			}
			got := mavenAnswer(t, repository, revision, bundle)
			if len(got.Projects) != 2 {
				t.Fatalf("projects %+v", got.Projects)
			}
			if tc.causes != "" {
				tc.reason = ". Not matched between the run and the committed revision: " + tc.causes
			}
			bound := tc.reason == ""
			for _, p := range got.Projects {
				if tc.failed && p.ID == "maven:shop" {
					if p.Outcome != "failed" || len(p.Passes) != 0 {
						t.Errorf("project %+v", p)
					}
					continue
				}
				pass := p.Passes[0]
				if pass.SourcesBound != bound || (pass.Status == "audited") != bound {
					t.Errorf("project %+v", p)
				}
				if tc.name == "a supplied inventory" && p.ID == "maven:shop" {
					if pass.Reason != suppliedInventory {
						t.Errorf("reason %q", pass.Reason)
					}
				} else if !bound && pass.Reason != together+tc.reason {
					t.Errorf("%s: reason %q", p.ID, pass.Reason)
				}
			}
			if tc.failed {
				if in := inputOf(t, got, "shop/pom.xml"); (in.Status == "bound") != tc.parent {
					t.Errorf("input %+v", in)
				}
			}
			if tc.held != "" {
				for _, in := range got.Inputs {
					if (in.Status == "held") != (in.Path == tc.held) {
						t.Errorf("input %+v", in)
					}
				}
			}
		})
	}
}

// The reason of a pass names what holds it, also when no input is held, and its own files first.
func TestMavenReasonNamesTheCause(t *testing.T) {
	file := func(names ...string) (files []mavenFile) {
		for _, name := range names {
			files = append(files, mavenFile{Path: name})
		}
		return files
	}
	row := func(status string) *diagnosticInput { return &diagnosticInput{Status: status} }
	many := []mavenSources{{id: "maven:a", modules: file("a/pom.xml"), others: file("zz/base.xml")}}
	inputs := map[string]*diagnosticInput{"zz/base.xml": row("held")}
	for _, name := range []string{"p0", "p1", "p2", "p3", "p4", "p5"} {
		many = append(many, mavenSources{id: "maven:" + name, modules: file(name + "/pom.xml")})
		inputs[name+"/pom.xml"] = row("held")
	}
	child := func(id, dir string) mavenSources {
		return mavenSources{id: id, modules: file(dir + "/pom.xml"), others: file("pom.xml")}
	}
	parent := mavenSources{id: "maven:.", held: noInventory, modules: file("pom.xml")}
	for _, tc := range []struct {
		name    string
		project mavenSources
		others  []mavenSources
		inputs  map[string]*diagnosticInput
		want    string
	}{
		{"nothing", child("maven:a", "a"), nil, map[string]*diagnosticInput{"a/pom.xml": row("bound"), "pom.xml": row("bound")}, ""},
		{"a parent that is bound, of a project without an inventory", child("maven:a", "a"), []mavenSources{parent, child("maven:b", "b")},
			map[string]*diagnosticInput{"pom.xml": row("bound"), "a/pom.xml": row("bound"), "b/pom.xml": row("bound")}, ". Without an inventory in the run: maven:."},
		{"that parent is another file in the commit", child("maven:a", "a"), []mavenSources{parent},
			map[string]*diagnosticInput{"pom.xml": row("held")}, ". Not matched between the run and the committed revision: pom.xml. Without an inventory in the run: maven:."},
		{"a file that another project named first", mavenSources{id: "maven:q", modules: file("q/pom.xml"), others: file("zz/base.xml")}, many, inputs,
			". Not matched between the run and the committed revision: zz/base.xml, p0/pom.xml, p1/pom.xml, p2/pom.xml, p3/pom.xml and 2 more"},
		{"a configuration whose row is bound", mavenSources{id: "maven:a", config: "a/osv-scanner.toml", otherConfig: true}, nil,
			map[string]*diagnosticInput{"a/osv-scanner.toml": row("bound")}, ". Not matched between the run and the committed revision: a/osv-scanner.toml"},
	} {
		want := tc.want
		if want != "" {
			want = "every pom.xml of the repository can decide which files form a project, so its Maven projects are bound together or not at all" + want
		}
		if got := unboundMaven(tc.project, append([]mavenSources{tc.project}, tc.others...), tc.inputs); got != want {
			t.Errorf("%s: %q, want %q", tc.name, got, want)
		}
	}
}

// Nothing signs a run on this way. An inventory without one of its entries is refused as long as its
// digest is the old one, and is believed when the digest was written again too. A state of another name
// is refused always.
func TestMavenEditedInventory(t *testing.T) {
	repository, recorded := mavenprobe.ParentsRepository(t)
	revision := edited(t, repository, map[string]string{"dist/pom.xml": mavenprobe.DistModule})
	without := func(inventory map[string]any) { inventory["files"] = inventory["files"].([]any)[1:] }
	copied := runOfAnotherRevision(t, parentsFixture, recorded, revision)
	sum := editedInventory(t, copied, without)
	if _, err := ReadCoverage(repository, revision, copied); err == nil || !strings.Contains(err.Error(), "inventory.json: SHA-256") {
		t.Errorf("the old digest: %v", err)
	}
	digestOf := func(sum string) func(run, entry, project map[string]any) {
		return func(_, entry, _ map[string]any) { entry["inventory"].(map[string]any)["sha256"] = sum }
	}
	if _, p := mavenCoverage(t, repository, revision, editedMavenRun(t, copied, 0, digestOf(sum))); !p.Passes[0].SourcesBound {
		t.Errorf("a new digest: %+v", p.Passes)
	}
	for _, state := range []any{"", "used", nil} {
		copied := runOfAnotherRevision(t, parentsFixture, recorded, revision)
		sum := editedInventory(t, copied, func(inventory map[string]any) { inventory["files"].([]any)[0].(map[string]any)["state"] = state })
		name := filepath.Join(copied, manifestPath)
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		old, err := os.ReadFile(filepath.Join(parentsFixture, "raw", "projects", "1", "inventory.json"))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(strings.ReplaceAll(string(data), digest(old), sum)), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := ReadCoverage(repository, revision, copied); err == nil {
			t.Errorf("the state %v is accepted", state)
		}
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
	// A directory with that name is one row too, and Audit does not use it.
	repository, _ = mavenprobe.Repository(t)
	revision = edited(t, repository, map[string]string{"osv-scanner.toml/README.md": "text\n"})
	got, p = mavenCoverage(t, repository, revision, mavenBundle(t, revision))
	if in := inputOf(t, got, "osv-scanner.toml"); p.Passes[0].SourcesBound || in.Status != "held" || in.ProjectID != "maven:." || in.Kind != "scanner_config" {
		t.Errorf("pass %+v, input %+v", p.Passes[0], in)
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
	return editedInventoryOf(t, bundle, "1", edit)
}

func editedInventoryOf(t *testing.T, bundle, project string, edit func(inventory map[string]any)) string {
	t.Helper()
	name := filepath.Join(bundle, "raw", "projects", project, "inventory.json")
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
