package cli

import (
	"bytes"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/inventory"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/schema"
)

// sameRun compares every file of two runs. The clock of a run, its cache use and the name of the
// command that wrote it are no evidence and are left out.
func sameRun(t *testing.T, first, second string) {
	t.Helper()
	files := func(dir string) []string {
		var names []string
		err := filepath.WalkDir(dir, func(name string, entry fs.DirEntry, err error) error {
			if err == nil && !entry.IsDir() {
				name, err = filepath.Rel(dir, name)
				names = append(names, filepath.ToSlash(name))
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		return names
	}
	names := files(first)
	if got := files(second); !slices.Equal(got, names) {
		t.Fatalf("files %q, want %q", got, names)
	}
	for _, name := range names {
		a, b := get(t, filepath.Join(first, name)), get(t, filepath.Join(second, name))
		if name == "raw/run.json" {
			a, b = withoutRunRecord(t, a), withoutRunRecord(t, b)
		}
		if !bytes.Equal(withoutReplayMarker(a), withoutReplayMarker(b)) {
			t.Errorf("%s changed", name)
		}
	}
}

// replayed rebuilds a run in an empty directory, without its target and without the network.
func replayed(t *testing.T, code int, out string) string {
	t.Helper()
	replay := filepath.Join(t.TempDir(), "replay")
	env := testEnv()
	env.packageTransport, env.advisoryTransport = failingTransport(t), failingTransport(t)
	expect(t, code, env, "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay)
	return replay
}

func TestMavenReplayIsByteEqual(t *testing.T) {
	parallel(t)
	for _, scope := range []string{"all", "prod", "dev"} {
		target, out, _ := runProbe(t, "--scope", scope)
		if err := os.RemoveAll(target); err != nil {
			t.Fatal(err)
		}
		sameRun(t, out, replayed(t, 0, out))
	}
}

// Each row changes the files of the probe, the answers of Maven Central or the scanner. The saved
// run of each replays to the same bytes.
func TestMavenRunFailures(t *testing.T) {
	parallel(t)
	const fileupload = "      <version>1.4</version>\n"
	scan, unusable := probeScan(t), "<project><artifactId>"
	edit := func(file, old, new string) func(*testing.T, string) {
		return func(t *testing.T, target string) { editText(t, filepath.Join(target, file), old, new) }
	}
	// whole makes the project one file that starts with its coordinates.
	whole := func(rest string) func(*testing.T, string) {
		return func(t *testing.T, target string) {
			put(t, filepath.Join(target, "pom.xml"), []byte("<project><modelVersion>4.0.0</modelVersion><groupId>g</groupId><artifactId>a</artifactId><version>1</version>"+rest))
			for _, dir := range []string{"app", "lib"} {
				if err := os.RemoveAll(filepath.Join(target, dir)); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	const log4j = "<dependencies><dependency><groupId>log4j</groupId><artifactId>log4j</artifactId><version>1.2.17</version></dependency></dependencies>"
	// only is a file with one dependency.
	only := func(version string) func(*testing.T, string) {
		return whole(strings.Replace(log4j, "<version>1.2.17</version>", version, 1) + "</project>")
	}
	for _, c := range []struct {
		name      string
		edit      func(t *testing.T, target string)
		changed   map[string]*string
		status    int // of every answer of Maven Central, when it is not 0
		raw       []byte
		exit      int
		audited   bool
		libraries int
		reason    []string
	}{
		{name: "a declaration that was left out", edit: edit("app/pom.xml", fileupload, "      <version>${nowhere}</version>\n"),
			raw: osvWithout(t, scan, "commons-fileupload:commons-fileupload", "1.4"), exit: 1, libraries: 9,
			reason: []string{"Audit could not read 1 dependency: ", "app/pom.xml", "commons-fileupload:commons-fileupload", "${nowhere}"}},
		{name: "a parent that is nowhere", edit: edit("app/pom.xml", "    <version>1.0.0</version>\n", "    <version>9.9.9</version>\n"),
			changed: map[string]*string{"com/example/probe/probe-parent/9.9.9/probe-parent-9.9.9.pom": nil}, raw: scan, exit: 1,
			reason: []string{"Audit cannot resolve `app/pom.xml`: ", "was not found. Not on Maven Central, and Audit reads no other repository: com/example/probe/probe-parent/9.9.9/probe-parent-9.9.9.pom"}},
		{name: "the registry fails", status: 403, raw: scan, exit: 1, reason: []string{"Maven Central could not be read: ", "HTTP 403"}},
		{name: "the scanner fails", raw: scan, exit: 127, reason: []string{"osv-scanner exited with code 127"}},
		{name: "the scanner writes no JSON", raw: []byte("{bad"), exit: 1, reason: []string{"invalid OSV-Scanner JSON"}},
		{name: "the scanner finds no package", raw: []byte(""), exit: 128, reason: []string{"OSV-Scanner exited 128: no packages were extracted"}},
		{name: "the scanner leaves out one package", raw: osvWithout(t, scan, "org.slf4j:slf4j-api", "2.0.9"), exit: 1, libraries: 10,
			reason: []string{"OSV-Scanner did not examine 1 packages of the inventory"}},
		{name: "a project without packages", edit: whole("</project>"), raw: []byte(""), exit: 128, audited: true},
		{name: "nothing but a declaration that was left out", edit: only("<version>${log4j.version}</version>"), raw: []byte(""), exit: 128,
			reason: []string{"Audit could not read 1 dependency: ", "log4j:log4j", "${log4j.version}"}},
		{name: "nothing but a package that is not held", edit: only("<version>9</version>"), changed: map[string]*string{"log4j/log4j/9/log4j-9.pom": nil},
			raw:    []byte(`{"results":[{"source":{"type":"sbom"},"packages":[{"package":{"name":"log4j:log4j","version":"9","ecosystem":"Maven"}}]}]}`),
			reason: []string{"Audit could not read 1 dependency: pom.xml needs log4j:log4j@9, and Maven Central does not hold log4j:log4j:9."}},
		{name: "a release list that cannot be read", changed: map[string]*string{releaseList("org.yaml:snakeyaml"): new(string)}, raw: scan, exit: 1,
			reason: []string{"Maven Central could not be read: org/yaml/snakeyaml/maven-metadata.xml"}},
		{name: "a package whose document Maven cannot use", changed: map[string]*string{"org/yaml/snakeyaml/1.33/snakeyaml-1.33.pom": &unusable}, raw: scan, exit: 1,
			audited: true, libraries: 10},
		// Maven refuses both files. Read leniently, they would be clean without log4j.
		{name: "a project that ends too early", edit: whole("</project>" + log4j), raw: scan, exit: 1,
			reason: []string{"Audit cannot resolve `pom.xml`: pom.xml: the element <dependencies> stands after the end of the project."}},
		{name: "a closing tag too many", edit: whole("<dependencies></dependencies></dependencies>" + log4j + "</project>"), raw: scan, exit: 1,
			reason: []string{"Audit cannot resolve `pom.xml`: ", "element <project> closed by </dependencies>"}},
		{name: "a listed module without a file", edit: edit("pom.xml", "<module>lib</module>", "<module>lib</module><module>gone</module>"), raw: scan, exit: 1,
			reason: []string{"Module gone of pom.xml has no file."}},
		{name: "a module whose directory no saved path can name", edit: func(t *testing.T, target string) {
			editText(t, filepath.Join(target, "pom.xml"), "<module>lib</module>", "<module>l:b</module>")
			if err := os.Rename(filepath.Join(target, "lib"), filepath.Join(target, "l:b")); err != nil {
				t.Fatal(err)
			}
		}, raw: scan, exit: 1, reason: []string{"Module l:b of pom.xml has a path that a saved run cannot hold"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			target, out := mavenTarget(t), filepath.Join(t.TempDir(), "out")
			if c.edit != nil {
				c.edit(t, target)
			}
			mavenScanner(t, c.raw, c.exit)
			env := mavenCentral(t, c.changed)
			if c.status != 0 {
				env.packageTransport = adviceTransport(func(*http.Request) (*http.Response, error) {
					return &http.Response{StatusCode: c.status, Body: http.NoBody}, nil
				})
			}
			code, status := 3, "failed"
			if c.audited {
				code, status = 0, "audited"
			}
			expect(t, code, env, "run", "--target", target, "--out", out)
			p := mavenProjectOf(t, findings(t, out))
			if p.Status != status || (p.Reason == "") != c.audited || len(p.Libraries) != c.libraries {
				t.Fatalf("%s, %d libraries: %s", p.Status, len(p.Libraries), p.Reason)
			}
			for _, text := range c.reason {
				if !strings.Contains(p.Reason, text) {
					t.Errorf("reason %q has no %q", p.Reason, text)
				}
			}
			if _, err := schema.ValidateBundle(out, recommendationEvaluator); err != nil {
				t.Error(err)
			}
			sameRun(t, out, replayed(t, code, out))
		})
	}
}

// Maven Central does not hold one package. The others and their advisories are kept.
func TestMavenRunNotFound(t *testing.T) {
	parallel(t)
	target, out := mavenTarget(t), filepath.Join(t.TempDir(), "out")
	mavenScanner(t, probeScan(t), 1)
	env := mavenCentral(t, map[string]*string{"commons-fileupload/commons-fileupload/1.4/commons-fileupload-1.4.pom": nil})
	expect(t, 3, env, "run", "--target", target, "--out", out)
	p := mavenProjectOf(t, findings(t, out))
	const want = "Audit could not read 1 dependency: app/pom.xml needs commons-fileupload:commons-fileupload@1.4, and Maven Central does not hold commons-fileupload:commons-fileupload:1.4."
	if p.Status != "failed" || p.Reason != want || len(p.Libraries) != 10 {
		t.Fatalf("%s, %d libraries: %s", p.Status, len(p.Libraries), p.Reason)
	}
	for _, l := range p.Libraries {
		if len(l.Advisories) == 0 {
			t.Errorf("%s has no advisory", l.Name)
		}
	}
	sameRun(t, out, replayed(t, 3, out))
}

// A run that holds no release lists, such as one of an earlier build, is refused, and the message names
// the packages.
func TestMavenReplayWithoutReleases(t *testing.T) {
	parallel(t)
	_, out, _ := runProbe(t)
	file := filepath.Join(out, "raw", "projects", "1", inventoryName)
	editJSON(t, file, func(doc map[string]any) { delete(doc, "releases") })
	rewriteManifest(t, out, func(doc map[string]any) {
		doc["projects"].([]any)[0].(map[string]any)["inventory"].(map[string]any)["sha256"] = digest(get(t, file))
	})
	got := expect(t, 3, testEnv(), "ingest", "--raw", filepath.Join(out, "raw"), "--out", filepath.Join(t.TempDir(), "replay"))
	if !strings.Contains(got.stderr, "no list of releases for com.fasterxml.jackson.core:jackson-core, ") {
		t.Errorf("%s", got.stderr)
	}
}

// Maven accepts a pom.xml that starts with a UTF-8 byte order mark. On the root and on a module, it
// changes nothing but the digest of the file.
func TestMavenRunByteOrderMark(t *testing.T) {
	parallel(t)
	plain, _, _ := markedProbe(t, "")
	for _, file := range []string{"pom.xml", "app/pom.xml"} {
		marked, target, out := markedProbe(t, file)
		if marked.Status != "audited" || len(marked.Libraries) == 0 || !reflect.DeepEqual(marked.Libraries, plain.Libraries) {
			t.Errorf("%s: %s, %d libraries, and %d without the mark: %s", file, marked.Status, len(marked.Libraries), len(plain.Libraries), marked.Reason)
		}
		module := savedInventory(t, out).Modules[slices.Index([]string{"pom.xml", "app/pom.xml"}, file)]
		if module.Manifest != file || module.ManifestSHA256 != digest(get(t, filepath.Join(target, file))) {
			t.Errorf("%s: the inventory has %s %s", file, module.Manifest, module.ManifestSHA256)
		}
		sameRun(t, out, replayed(t, 0, out))
	}
}

// markedProbe runs the probe with a byte order mark before one file, or before none.
func markedProbe(t *testing.T, file string) (project model.Project, target, out string) {
	t.Helper()
	target, out = mavenTarget(t), filepath.Join(t.TempDir(), "out")
	if file != "" {
		file = filepath.Join(target, file)
		put(t, file, append([]byte("\ufeff"), get(t, file)...))
	}
	mavenScanner(t, probeScan(t), 1)
	expect(t, 0, mavenCentral(t, nil), "run", "--target", target, "--out", out)
	return mavenProjectOf(t, findings(t, out)), target, out
}

// A parent that is no module decides versions as a manifest does. The run saves its digest.
func TestMavenRunSavesOtherFiles(t *testing.T) {
	parallel(t)
	target, out := t.TempDir(), filepath.Join(t.TempDir(), "out")
	base := []byte("<project><modelVersion>4.0.0</modelVersion><groupId>g</groupId><artifactId>base</artifactId><version>1</version><packaging>pom</packaging>" +
		"<dependencyManagement><dependencies><dependency><groupId>org.yaml</groupId><artifactId>snakeyaml</artifactId><version>1.33</version></dependency></dependencies></dependencyManagement></project>")
	put(t, filepath.Join(target, "parent", "base.xml"), base)
	put(t, filepath.Join(target, "pom.xml"), []byte("<project><modelVersion>4.0.0</modelVersion><parent><groupId>g</groupId><artifactId>base</artifactId><version>1</version><relativePath>parent/base.xml</relativePath></parent>"+
		"<artifactId>a</artifactId><dependencies><dependency><groupId>org.yaml</groupId><artifactId>snakeyaml</artifactId></dependency></dependencies></project>"))
	mavenScanner(t, []byte(`{"results":[{"source":{"type":"sbom"},"packages":[{"package":{"name":"org.yaml:snakeyaml","version":"1.33","ecosystem":"Maven"}}]}]}`), 0)
	expect(t, 0, mavenCentral(t, nil), "run", "--target", target, "--out", out)
	if p := mavenProjectOf(t, findings(t, out)); p.Status != "audited" || !slices.Equal(p.Workspaces, []string{"."}) {
		t.Errorf("%s %q: %s", p.Status, p.Workspaces, p.Reason)
	}
	want := []inventory.File{{Path: "parent/base.xml", State: inventory.Read, SHA256: digest(base)}}
	replay := replayed(t, 0, out)
	for _, dir := range []string{out, replay} {
		if i := savedInventory(t, dir); !slices.Equal(i.Files, want) || len(i.Modules) != 1 || i.Modules[0].Packages[0].ID() != "org.yaml:snakeyaml@1.33" {
			t.Errorf("%+v", i)
		}
	}
	sameRun(t, out, replay)
}

// The parent comes from Maven Central when the place in the target holds none, a link, or
// another project. The run saves the place, because another file there would give another parent.
func TestMavenRunSavesParentsNotTaken(t *testing.T) {
	parallel(t)
	base := func(version string) string {
		return "<project><modelVersion>4.0.0</modelVersion><groupId>g</groupId><artifactId>base</artifactId><version>" + version + "</version><packaging>pom</packaging></project>"
	}
	central, other := base("1"), base("2")
	mavenScanner(t, []byte(`{"results":[{"source":{"type":"sbom"},"packages":[{"package":{"name":"org.yaml:snakeyaml","version":"1.33","ecosystem":"Maven"}}]}]}`), 0)
	for _, c := range []struct {
		name string
		edit func(target string)
		want inventory.File
	}{
		{"no file", func(string) {}, inventory.File{Path: "parent/pom.xml", State: inventory.Absent}},
		{"a link", func(target string) {
			put(t, filepath.Join(target, "real", "pom.xml"), []byte(central))
			if err := os.Symlink("real", filepath.Join(target, "parent")); err != nil {
				t.Fatal(err)
			}
		}, inventory.File{Path: "parent", State: inventory.Unreadable}},
		{"another project", func(target string) { put(t, filepath.Join(target, "parent", "pom.xml"), []byte(other)) },
			inventory.File{Path: "parent/pom.xml", State: inventory.Read, SHA256: digest([]byte(other))}},
	} {
		target, out := t.TempDir(), filepath.Join(t.TempDir(), "out")
		put(t, filepath.Join(target, "pom.xml"), []byte("<project><modelVersion>4.0.0</modelVersion><parent><groupId>g</groupId><artifactId>base</artifactId><version>1</version><relativePath>parent/pom.xml</relativePath></parent>"+
			"<artifactId>a</artifactId><dependencies><dependency><groupId>org.yaml</groupId><artifactId>snakeyaml</artifactId><version>1.33</version></dependency></dependencies></project>"))
		c.edit(target)
		expect(t, 0, mavenCentral(t, map[string]*string{"g/base/1/base-1.pom": &central}), "run", "--target", target, "--out", out)
		replay := replayed(t, 0, out)
		for _, dir := range []string{out, replay} {
			if i := savedInventory(t, dir); !slices.Equal(i.Files, []inventory.File{c.want}) {
				t.Errorf("%s: files %+v", c.name, i.Files)
			}
		}
		const limit = "1 parent or module that a `pom.xml` names could not be read, for example because of a link; a parent was then looked for among the project's modules and on Maven Central, and a module was left out"
		if f := findings(t, out); slices.Contains(projectLimits(f, mavenProjectOf(t, f)), limit) != (c.want.State == inventory.Unreadable) {
			t.Errorf("%s: limits %q", c.name, f.Limits)
		}
		sameRun(t, out, replay)
	}
}
