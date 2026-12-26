package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/inventory"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/maven"
	"github.com/zazzcode/zazzles/audit/internal/parse/mavenproject"
	"github.com/zazzcode/zazzles/audit/internal/schema"
)

const mavenProbe = "../internal/parse/maven/testdata/probe"

// mavenTarget copies the probe project: a root and the modules app and lib.
func mavenTarget(t *testing.T) string {
	t.Helper()
	target := filepath.Join(t.TempDir(), "probe")
	copyTree(t, filepath.Join(mavenProbe, "project"), target)
	return target
}

// mavenCentral answers with the saved documents of the probe. A document of changed takes the place
// of the saved one: nil is "not found".
func mavenCentral(t *testing.T, changed map[string]*string) Env {
	t.Helper()
	file, err := os.Open(filepath.Join(mavenProbe, "documents.json.gz"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	saved, err := maven.ReadSavedRegistry(file)
	if err != nil {
		t.Fatal(err)
	}
	var releases map[string][]string
	if err := json.Unmarshal(fixture(t, "maven/probe", "releases.json"), &releases); err != nil {
		t.Fatal(err)
	}
	for name, versions := range releases {
		saved[releaseList(name)] = releaseListText(versions...)
	}
	for path, text := range changed {
		saved[path] = text
	}
	env := testEnv()
	env.packageTransport = adviceTransport(func(r *http.Request) (*http.Response, error) {
		path, ok := strings.CutPrefix(r.URL.String(), maven.Central)
		text, known := saved[path]
		if !ok || !known {
			t.Errorf("unexpected request: %s", r.URL)
			return &http.Response{StatusCode: http.StatusForbidden, Body: http.NoBody}, nil
		}
		if text == nil {
			return &http.Response{StatusCode: http.StatusNotFound, Body: http.NoBody}, nil
		}
		return listReply(*text), nil
	})
	return env
}

// releaseList is the document in which Maven Central lists the releases of a package.
func releaseList(name string) string {
	group, artifact, _ := strings.Cut(name, ":")
	return strings.ReplaceAll(group, ".", "/") + "/" + artifact + "/maven-metadata.xml"
}

// listReply is a document of Maven Central that did not change for a long time, so no release that it lists is young.
func listReply(text string) *http.Response {
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Last-Modified": {"Sun, 01 Nov 2026 08:00:00 GMT"}}, Body: io.NopCloser(strings.NewReader(text))}
}

func releaseListText(versions ...string) *string {
	text := "<metadata><versioning><versions><version>" + strings.Join(versions, "</version><version>") + "</version></versions></versioning></metadata>"
	return &text
}

// mavenScanner installs a fake OSV-Scanner that only scans Audit's CycloneDX document.
func mavenScanner(t *testing.T, raw []byte, exit int) string {
	t.Helper()
	setenv(t, "PATH", t.TempDir())
	return fakeAuditTool(t, fakeTool{tool: "osv-scanner", version: "2.7.1", help: osvYarnHelp, raw: raw, exit: exit, lock: "bom.cdx.json"})
}

func probeScan(t *testing.T) []byte { return fixture(t, "maven/probe", "all.json") }

// runProbe audits the probe with the saved documents and the saved scanner output.
func runProbe(t *testing.T, args ...string) (target, out, log string) {
	t.Helper()
	target, out = mavenTarget(t), filepath.Join(t.TempDir(), "out")
	log = mavenScanner(t, probeScan(t), 1)
	expect(t, 0, mavenCentral(t, nil), append([]string{"run", "--target", target, "--out", out}, args...)...)
	return target, out, log
}

func mavenProjectOf(t *testing.T, f model.Findings) model.Project {
	t.Helper()
	i := slices.IndexFunc(f.Projects, func(p model.Project) bool { return p.Ecosystem == model.EcosystemMaven })
	if i < 0 {
		t.Fatalf("no Maven project: %+v", f.Projects)
	}
	return f.Projects[i]
}

func savedInventory(t *testing.T, out string) inventory.Inventory {
	t.Helper()
	i, err := inventory.Decode(get(t, filepath.Join(out, "raw", "projects", "1", inventoryName)))
	if err != nil {
		t.Fatal(err)
	}
	return i
}

func TestMavenRun(t *testing.T) {
	parallel(t)
	target, out, log := runProbe(t)
	f := findings(t, out)
	p := mavenProjectOf(t, f)
	if len(f.Projects) != 1 || p.Status != "audited" || p.Reason != "" || p.Tool.Name != "osv-scanner" || p.Tool.Version != "2.7.1" ||
		p.Lockfile != nil || p.Language != "Java" || !slices.Equal(p.Workspaces, []string{".", "app", "lib"}) {
		t.Fatalf("projects %+v", f.Projects)
	}
	i := savedInventory(t, out)
	for n, want := range []struct {
		manifest string
		packages int
	}{{"pom.xml", 1}, {"app/pom.xml", 30}, {"lib/pom.xml", 17}} {
		m := i.Modules[n]
		if m.Manifest != want.manifest || len(m.Packages) != want.packages || m.ManifestSHA256 != digest(get(t, filepath.Join(target, want.manifest))) {
			t.Errorf("module %s: %s %s, %d packages", m.Path, m.Manifest, m.ManifestSHA256, len(m.Packages))
		}
		for id, scope := range mavenTree(t, []string{"root", "app", "lib"}[n]) {
			if !slices.ContainsFunc(m.Packages, func(p inventory.Package) bool { return p.ID() == id && p.Scope == scope }) {
				t.Errorf("module %s has no %s with the scope %s", m.Path, id, scope)
			}
		}
	}
	m := runManifest(t, out).Projects[0]
	if m.Lock != nil || len(m.Passes) != 1 || m.Passes[0].Scope != "all" || !slices.Equal(p.Inputs, []model.Input{m.Passes[0].Input}) {
		t.Errorf("saved evidence %+v", m)
	}
	rows := strings.Split(strings.TrimSpace(string(get(t, log))), "\n")
	if len(rows) != 3 || !strings.Contains(rows[2], "\tscan source --lockfile ") || !strings.HasSuffix(rows[2], "/input/bom.cdx.json --format json --no-resolve --all-packages") {
		t.Errorf("invocations %q", rows)
	}
	if !bytes.Equal(get(t, filepath.Join(filepath.Dir(log), "snapshot")), mavenproject.ScannerInput(i)) {
		t.Error("OSV-Scanner did not read the document of the inventory")
	}
	if mode, err := schema.ValidateBundle(out, recommendationEvaluator); err != nil || mode != schema.Current {
		t.Errorf("the saved run: %s %v", mode, err)
	}
	for _, name := range []string{"report.html", "summary.md", "digest.md", "dependencies.jsonl", "sbom.cdx.json"} {
		if _, err := os.Stat(filepath.Join(out, name)); err != nil {
			t.Error(err)
		}
	}
	// Nothing was written into the target.
	copied := mavenTarget(t)
	for _, name := range []string{"pom.xml", "app/pom.xml", "lib/pom.xml"} {
		if !bytes.Equal(get(t, filepath.Join(target, name)), get(t, filepath.Join(copied, name))) {
			t.Errorf("%s changed", name)
		}
	}
	if entries, err := os.ReadDir(target); err != nil || len(entries) != 3 {
		t.Errorf("target %v %v", entries, err)
	}
}

// mavenTree reads the packages and scopes of the tree that Maven wrote.
func mavenTree(t *testing.T, module string) map[string]string {
	t.Helper()
	type node struct {
		GroupID, ArtifactID, Version, Scope string
		Children                            []node
	}
	var tree node
	if err := json.Unmarshal(get(t, filepath.Join(mavenProbe, "maven", "tree-"+module+".json")), &tree); err != nil {
		t.Fatal(err)
	}
	scopes := map[string]string{}
	for level := tree.Children; len(level) > 0; {
		var below []node
		for _, n := range level {
			scopes[n.GroupID+":"+n.ArtifactID+"@"+n.Version] = n.Scope
			below = append(below, n.Children...)
		}
		level = below
	}
	return scopes
}

func TestMavenRunFindings(t *testing.T) {
	parallel(t)
	_, out, _ := runProbe(t)
	p := mavenProjectOf(t, findings(t, out))
	i := savedInventory(t, out)
	holds := map[string]map[string]inventory.Package{}
	for _, m := range i.Modules {
		holds[m.Path] = map[string]inventory.Package{}
		for _, q := range m.Packages {
			holds[m.Path][q.ID()] = q
		}
	}
	if len(p.Libraries) != 10 {
		t.Fatalf("%d vulnerable packages", len(p.Libraries))
	}
	in := map[string]int{}
	for _, l := range p.Libraries {
		id := l.Name + "@" + l.Version
		dev, direct := true, false
		for _, packages := range holds {
			if q, ok := packages[id]; ok {
				dev, direct = dev && q.Dev, direct || q.Direct
			}
		}
		if l.Direct != direct || l.Scope != map[bool]string{true: "dev", false: "prod"}[dev] || l.DirectnessUnknown {
			t.Errorf("%s: scope %s, direct %v", id, l.Scope, l.Direct)
		}
		if len(l.Paths) == 0 || l.PathCount < len(l.Paths) {
			t.Errorf("%s has no path: %+v", id, l)
		}
		for _, path := range l.Paths {
			first := slices.ContainsFunc(slices.Collect(maps.Values(holds[path.Workspace])), func(q inventory.Package) bool { return q.Direct && q.Name == path.Chain[0] })
			if _, held := holds[path.Workspace][id]; !held || !first || path.Chain[len(path.Chain)-1] != l.Name {
				t.Errorf("%s: path %+v", id, path)
			}
		}
		for _, module := range []string{".", "app", "lib"} {
			if _, ok := holds[module][id]; ok {
				in[module]++
			}
		}
	}
	if in["app"] != 9 || in["lib"] != 5 {
		t.Errorf("vulnerable packages by module %v", in)
	}
	yaml := p.Libraries[slices.IndexFunc(p.Libraries, func(l model.Library) bool { return l.Name == "org.yaml:snakeyaml" })]
	if yaml.Fix.Target != "2.0" || !yaml.Fix.Available || yaml.Fix.Change != "major" || len(yaml.Fix.Unresolved) != 0 {
		t.Errorf("fix %+v", yaml.Fix)
	}
}

func TestMavenRunLimits(t *testing.T) {
	parallel(t)
	_, out, _ := runProbe(t)
	f := findings(t, out)
	want := []string{
		"1 package has the scope `provided` or `system`: the build expects the server to supply it. It is reported as production",
		"1 package was moved by its publisher; the inventory names the new coordinates",
		"1 profile of the project's `pom.xml` files was not active; a build that activates it can install other packages",
		"10 fix targets were checked only against the advisories of the installed versions; a target can have advisories of its own",
		"3 profiles in the POMs of dependencies depend on the build: its computer, its Java version or a property; a build can install other packages",
		"profiles that a JDK activates were evaluated for Java 17",
	}
	if got := projectLimits(f, mavenProjectOf(t, f)); !slices.Equal(got, want) {
		t.Errorf("limits %q", got)
	}
	if n := targetCounts(want); n != len(mavenProjectOf(t, f).Libraries) {
		t.Errorf("the limits count %d packages", n)
	}
	subjects := map[string][]string{}
	for _, l := range savedInventory(t, out).Limits {
		subjects[l.Kind] = l.Subjects
	}
	if len(subjects) != 5 || len(subjects["registry_profiles_not_judged"]) != 3 || !slices.Equal(subjects["profiles_not_active"], []string{"pom.xml: by-property"}) || len(subjects["relocated"]) != 1 ||
		len(subjects["provided"]) != 1 || !slices.Contains(subjects["java_level"], "pom.xml: 17 from maven.compiler.release") {
		t.Errorf("subjects %q", subjects)
	}
}
