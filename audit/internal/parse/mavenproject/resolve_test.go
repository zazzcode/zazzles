package mavenproject

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/inventory"
	"github.com/zazzcode/zazzles/audit/internal/parse/maven"
)

var probeDir = filepath.Join("..", "maven", "testdata", "probe")

func probe(t *testing.T) (map[string][]byte, maven.Registry) {
	t.Helper()
	files := map[string][]byte{}
	project := os.DirFS(filepath.Join(probeDir, "project"))
	err := fs.WalkDir(project, ".", func(path string, entry fs.DirEntry, err error) error {
		if err == nil && entry.Name() == "pom.xml" {
			files[path], err = fs.ReadFile(project, path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	saved, err := os.Open(filepath.Join(probeDir, "documents.json.gz"))
	if err != nil {
		t.Fatal(err)
	}
	defer saved.Close()
	registry, err := maven.ReadSavedRegistry(saved)
	if err != nil {
		t.Fatal(err)
	}
	return files, registry
}

func resolveProbe(t *testing.T) (map[string][]byte, inventory.Inventory) {
	t.Helper()
	files, registry := probe(t)
	projects, _ := Discover(files, nil)
	if len(projects) != 1 {
		t.Fatalf("projects %+v", projects)
	}
	i, outcome := Resolve(context.Background(), registry, files, projects[0])
	if outcome != (Outcome{}) {
		t.Fatalf("outcome %+v", outcome)
	}
	return files, i
}

func TestProbeInventory(t *testing.T) {
	files, i := resolveProbe(t)
	want := []struct {
		path, manifest, name string
		packages             int
	}{
		{".", "pom.xml", "com.example.probe:probe-parent", 1},
		{"app", "app/pom.xml", "com.example.probe:probe-app", 30},
		{"lib", "lib/pom.xml", "com.example.probe:probe-lib", 17},
	}
	if len(i.Modules) != len(want) {
		t.Fatalf("%d modules", len(i.Modules))
	}
	for n, w := range want {
		m := i.Modules[n]
		digest := sha256.Sum256(files[w.manifest])
		if m.Path != w.path || m.Manifest != w.manifest || m.Name != w.name || m.Version != "1.0.0" ||
			len(m.Packages) != w.packages || m.ManifestSHA256 != hex.EncodeToString(digest[:]) {
			t.Errorf("module %s: %s %s %s %s, %d packages", m.Path, m.Manifest, m.ManifestSHA256, m.Name, m.Version, len(m.Packages))
		}
		if got, want := scopesOf(m), mavenScopes(t, map[string]string{".": "root", "app": "app", "lib": "lib"}[m.Path]); !maps.Equal(got, want) {
			t.Errorf("module %s: scopes %v, Maven has %v", m.Path, got, want)
		}
		for _, p := range m.Packages {
			if p.Dev != (p.Scope == "test") {
				t.Errorf("%s: scope %s, dev %v", p.ID(), p.Scope, p.Dev)
			}
		}
	}
	kinds := map[string][]string{}
	for _, l := range i.Limits {
		kinds[l.Kind] = l.Subjects
	}
	wantLimits := map[string][]string{
		"java_level":          {"app/pom.xml: 17 from maven.compiler.release", "lib/pom.xml: 17 from maven.compiler.release", "pom.xml: 17 from maven.compiler.release"},
		"relocated":           {"mysql:mysql-connector-java:8.0.33 -> com.mysql:mysql-connector-j:8.0.33"},
		"profiles_not_active": {"pom.xml: by-property"},
		"provided":            {"javax.servlet:javax.servlet-api@4.0.1"},
		// The parent of Netty sets the classifier of a native library by the operating system.
		"registry_profiles_not_judged": {
			"io.netty:netty-parent:4.1.100.Final: boringssl-linux-aarch64: its condition is about the computer that builds",
			"io.netty:netty-parent:4.1.100.Final: boringssl-mac-aarch64: its condition is about the computer that builds",
			"io.netty:netty-parent:4.1.100.Final: boringssl: its condition is about the computer that builds",
		},
	}
	if !maps.EqualFunc(kinds, wantLimits, slices.Equal) {
		t.Errorf("limits %q", kinds)
	}
	if _, err := inventory.Encode(i); err != nil {
		t.Error(err)
	}
}

func TestResolveIsDeterministic(t *testing.T) {
	var texts [2][]byte
	for n := range texts {
		_, i := resolveProbe(t)
		data, err := inventory.Encode(i)
		if err != nil {
			t.Fatal(err)
		}
		texts[n] = append(data, ScannerInput(i)...)
	}
	if !bytes.Equal(texts[0], texts[1]) {
		t.Error("two runs differ")
	}
}

func scopesOf(m inventory.Module) map[string]string {
	scopes := map[string]string{}
	for _, p := range m.Packages {
		scopes[p.ID()] = p.Scope
	}
	return scopes
}

type treeNode struct {
	GroupID, ArtifactID, Version, Scope string
	Children                            []treeNode
}

// mavenScopes reads the packages and scopes of the tree that Maven wrote.
func mavenScopes(t *testing.T, module string) map[string]string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(probeDir, "maven", "tree-"+module+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var tree treeNode
	if err := json.Unmarshal(data, &tree); err != nil {
		t.Fatal(err)
	}
	scopes := map[string]string{}
	var walk func([]treeNode)
	walk = func(nodes []treeNode) {
		for _, n := range nodes {
			scopes[n.GroupID+":"+n.ArtifactID+"@"+n.Version] = n.Scope
			walk(n.Children)
		}
	}
	walk(tree.Children)
	return scopes
}

func TestScannerInput(t *testing.T) {
	_, i := resolveProbe(t)
	var bom struct {
		BOMFormat, SpecVersion string
		Version                int
		Components             []struct {
			Type, Group, Name, Version, PURL string
			Ref                              string `json:"bom-ref"`
		}
	}
	if err := json.Unmarshal(ScannerInput(i), &bom); err != nil {
		t.Fatal(err)
	}
	if bom.BOMFormat != "CycloneDX" || bom.SpecVersion != "1.7" || bom.Version != 1 {
		t.Errorf("header %+v", bom)
	}
	want := map[string]string{}
	for _, module := range []string{"root", "app", "lib"} {
		maps.Copy(want, mavenScopes(t, module))
	}
	if len(bom.Components) != 32 || len(want) != 32 {
		t.Errorf("%d components, Maven has %d", len(bom.Components), len(want))
	}
	for _, c := range bom.Components {
		if _, ok := want[c.Group+":"+c.Name+"@"+c.Version]; !ok || c.Type != "library" ||
			c.PURL != "pkg:maven/"+c.Group+"/"+c.Name+"@"+c.Version || c.Ref != c.PURL {
			t.Errorf("component %+v", c)
		}
	}
}

func TestScannerInputText(t *testing.T) {
	const want = `{
  "bomFormat": "CycloneDX",
  "specVersion": "1.7",
  "version": 1,
  "components": [
    {
      "type": "library",
      "bom-ref": "pkg:maven/g/a@1%2Bb%40c",
      "group": "g",
      "name": "a",
      "version": "1+b@c",
      "purl": "pkg:maven/g/a@1%2Bb%40c"
    }
  ]
}
`
	p := []inventory.Package{{Name: "g:a", Version: "1+b@c"}}
	if got := ScannerInput(inventory.Inventory{Modules: []inventory.Module{{Packages: p}, {Packages: p}}}); string(got) != want {
		t.Errorf("text\n%s", got)
	}
	if got := ScannerInput(inventory.Inventory{}); !strings.Contains(string(got), `"components": []`) {
		t.Errorf("no package\n%s", got)
	}
}

type registryFunc func(path string) ([]byte, bool, error)

func (f registryFunc) Document(_ context.Context, path string) ([]byte, bool, error) { return f(path) }

func pom(artifact, body string) string {
	packaging := ""
	if strings.Contains(body, "<modules>") {
		packaging = `<packaging>pom</packaging>` // Maven refuses a project that lists modules with another one.
	}
	return `<project><modelVersion>4.0.0</modelVersion><groupId>g</groupId><artifactId>` + artifact + `</artifactId><version>1</version>` + packaging + body + `</project>`
}

func needing(dependencies ...string) string {
	text := `<dependencies>`
	for _, d := range dependencies {
		artifact, rest, _ := strings.Cut(d, " ")
		text += `<dependency><groupId>g</groupId><artifactId>` + artifact + `</artifactId>` + rest + `</dependency>`
	}
	return text + `</dependencies>`
}

const v1 = ` <version>1</version>`

func parent(artifact string) string {
	return `<parent><groupId>g</groupId><artifactId>` + artifact + `</artifactId><version>1</version><relativePath/></parent>`
}

func TestOutcomes(t *testing.T) {
	down := errors.New("status 503")
	registry := registryFunc(func(path string) ([]byte, bool, error) {
		switch path {
		case "g/a/1/a-1.pom":
			return []byte(pom("a", "")), true, nil
		case "g/down/1/down-1.pom":
			return nil, false, down
		case "g/bad/1/bad-1.pom":
			return []byte(`<project><artifactId>`), true, nil
		}
		return nil, false, nil
	})
	modules := func(names ...string) string {
		return strings.TrimSuffix(strings.TrimPrefix(listing(names...), `<project>`), `</project>`)
	}
	const unset = "its version is ${u}, and a property is not set"
	for _, c := range []struct {
		name     string
		files    map[string]string
		class    Class
		reason   string
		packages int // over all modules
	}{
		{"everything resolved", map[string]string{"pom.xml": pom("r", needing("a"+v1))}, Resolved, "", 1},
		{"no package", map[string]string{"pom.xml": pom("r", "")}, Resolved, "", 0},
		{"a package that is not held", map[string]string{"pom.xml": pom("r", needing("a"+v1, "gone"+v1))}, Incomplete,
			"Audit could not read 1 dependency: pom.xml needs g:gone@1, and Maven Central does not hold g:gone:1.", 2},
		// Maven warns about such a document and installs the package without dependencies: no gap.
		{"a package whose document is no POM", map[string]string{"pom.xml": pom("r", needing("a"+v1, "bad"+v1))}, Resolved, "", 2},
		{"a declaration that was left out", map[string]string{"pom.xml": pom("r", needing("a"+v1, "x <version>${u}</version>"))}, Incomplete,
			"Audit could not read 1 dependency: pom.xml: declaration g:x: " + unset + ".", 1},
		{"more than five, each once, in the order of the members", map[string]string{
			"pom.xml":   pom("r", modules("b", "a")),
			"a/pom.xml": pom("ma", needing("n1"+v1, "n2"+v1, "n3"+v1, "x <version>${u}</version>")),
			"b/pom.xml": pom("mb", needing("n1"+v1, "n4"+v1, "n5"+v1)),
		}, Incomplete, "Audit could not read 6 dependencies: a/pom.xml: declaration g:x: " + unset +
			"; a/pom.xml needs g:n1@1, and Maven Central does not hold g:n1:1; a/pom.xml needs g:n2@1, and Maven Central does not hold g:n2:1" +
			"; a/pom.xml needs g:n3@1, and Maven Central does not hold g:n3:1; b/pom.xml needs g:n4@1, and Maven Central does not hold g:n4:1; and 1 more.", 6},
		{"a parent that is nowhere", map[string]string{"pom.xml": pom("r", parent("nowhere"))}, Unresolvable,
			"Audit cannot resolve `pom.xml`: g:nowhere:1 was not found. Not on Maven Central, and Audit reads no other repository: g/nowhere/1/nowhere-1.pom", 0},
		{"no document to name", map[string]string{"pom.xml": `<project><modules>`}, Unresolvable,
			"Audit cannot resolve `pom.xml`: pom.xml: XML syntax error on line 1: unexpected EOF.", 0},
		{"two members of this class", map[string]string{"pom.xml": pom("r", modules("a", "b")), "a/pom.xml": pom("ma", parent("one")), "b/pom.xml": pom("mb", parent("two"))}, Unresolvable,
			"Audit cannot resolve `a/pom.xml`: g:one:1 was not found. Audit cannot resolve `b/pom.xml`: g:two:1 was not found. " +
				"Not on Maven Central, and Audit reads no other repository: g/one/1/one-1.pom, g/two/1/two-1.pom", 0},
		{"Maven Central fails", map[string]string{"pom.xml": pom("r", needing("down"+v1))}, Unreadable,
			"Maven Central could not be read: g/down/1/down-1.pom: status 503.", 0},
		{"a file of the target is too large", map[string]string{"pom.xml": pom("r", strings.Repeat(" ", 8<<20))}, Unreadable,
			"`pom.xml` could not be read: the document is larger than 8 MiB.", 0},
		{"unresolvable before kept", map[string]string{"pom.xml": pom("r", modules("a")+needing("gone"+v1)), "a/pom.xml": pom("ma", parent("one"))}, Unresolvable,
			"Audit cannot resolve `a/pom.xml`: g:one:1 was not found. Not on Maven Central, and Audit reads no other repository: g/one/1/one-1.pom", 0},
		{"unreadable before unresolvable", map[string]string{"pom.xml": pom("r", modules("a", "b")), "a/pom.xml": pom("ma", parent("one")), "b/pom.xml": pom("mb", needing("down"+v1))}, Unreadable,
			"Maven Central could not be read: g/down/1/down-1.pom: status 503.", 0},
		{"a layout that failed", map[string]string{"pom.xml": pom("r", modules("gone"))}, Unresolvable, "Module gone of pom.xml has no file.", 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			files := filesOf(c.files)
			projects, _ := Discover(files, nil)
			i, outcome := Resolve(context.Background(), registry, files, projects[0])
			if outcome.Class != c.class || outcome.Reason != c.reason {
				t.Errorf("outcome %d %s", outcome.Class, outcome.Reason)
			}
			packages := 0
			for _, m := range i.Modules {
				packages += len(m.Packages)
			}
			if packages != c.packages {
				t.Errorf("%d packages", packages)
			}
			if _, err := inventory.Encode(i); (err == nil) != outcome.KeepsLibraries() {
				t.Errorf("the inventory: %v", err)
			}
		})
	}
}

// A parent that is no module and is not named pom.xml decides versions as a manifest does. The
// inventory names it with its digest, so that a reader can tell when it changed.
func TestOtherFilesOfTheTarget(t *testing.T) {
	registry := registryFunc(func(path string) ([]byte, bool, error) {
		return []byte(pom(strings.Split(path, "/")[1], "")), true, nil
	})
	base := pom("base", `<packaging>pom</packaging><dependencyManagement>`+needing("x"+v1)+`</dependencyManagement>`)
	inherits := `<parent><groupId>g</groupId><artifactId>base</artifactId><version>1</version><relativePath>../build/base.xml</relativePath></parent>`
	files := filesOf(map[string]string{
		"pom.xml":        pom("r", strings.TrimSuffix(strings.TrimPrefix(listing("a", "b"), `<project>`), `</project>`)),
		"a/pom.xml":      `<project><modelVersion>4.0.0</modelVersion>` + inherits + `<artifactId>ma</artifactId>` + needing("x") + `</project>`,
		"b/pom.xml":      pom("mb", needing("ma"+v1)),
		"build/base.xml": base,
	})
	projects, _ := Discover(files, nil)
	i, outcome := Resolve(context.Background(), registry, files, projects[0])
	if outcome.Class != Resolved {
		t.Fatal(outcome)
	}
	digest := sha256.Sum256([]byte(base))
	if want := []inventory.File{{Path: "build/base.xml", State: inventory.Read, SHA256: hex.EncodeToString(digest[:])}}; !slices.Equal(i.Files, want) {
		t.Errorf("files %+v", i.Files)
	}
	if _, err := inventory.Encode(i); err != nil {
		t.Error(err)
	}

	delete(files, "build/base.xml")
	files["a/pom.xml"] = []byte(pom("ma", needing("x"+v1)))
	projects, _ = Discover(files, nil)
	if i, outcome := Resolve(context.Background(), registry, files, projects[0]); outcome.Class != Resolved || i.Files != nil {
		t.Errorf("without the parent: %+v %+v", outcome, i.Files)
	}
}

// The parent of each module comes from the registry, because its place in the target holds no file or
// another project. The inventory names each place once and says what was there, and it counts the places
// whose path it cannot hold.
func TestParentsNotTaken(t *testing.T) {
	registry := registryFunc(func(path string) ([]byte, bool, error) {
		artifact := strings.Split(path, "/")[1]
		if artifact == "par" {
			return []byte(pom(artifact, `<packaging>pom</packaging>`)), true, nil
		}
		return []byte(pom(artifact, "")), true, nil
	})
	child := func(artifact, place string) string {
		return `<project><modelVersion>4.0.0</modelVersion><parent><groupId>g</groupId><artifactId>par</artifactId><version>1</version>` + place + `</parent><artifactId>` + artifact + `</artifactId></project>`
	}
	at := func(place string) string { return `<relativePath>` + place + `</relativePath>` }
	other := pom("other", `<packaging>pom</packaging>`)
	digest := sha256.Sum256([]byte(other))
	files := filesOf(map[string]string{
		"x/pom.xml":     pom("r", strings.TrimSuffix(strings.TrimPrefix(listing("a", "b", "c", "d", "e", "f", "g", "h", "i"), `<project>`), `</project>`)),
		"x/a/pom.xml":   child("ma", ""), // ../pom.xml is the root of the project, and it is another parent
		"x/b/pom.xml":   child("mb", at("../up/pom.xml")),
		"x/c/pom.xml":   child("mc", at("../up")),
		"x/d/pom.xml":   child("md", at("../../other/pom.xml")),
		"x/e/pom.xml":   child("me", at("../..")),
		"x/f/pom.xml":   child("mf", at("../../../outside/pom.xml")),
		"x/g/pom.xml":   child("mg", at("C:/build/pom.xml")),
		"x/h/pom.xml":   child("mh", at(`..\win\pom.xml`)),
		"x/i/pom.xml":   child("mi", at(`..\..\..\outside\pom.xml`)),
		"other/pom.xml": other,
	})
	projects, _ := Discover(files, nil)
	at0 := slices.IndexFunc(projects, func(p Project) bool { return p.Dir == "x" })
	i, outcome := Resolve(context.Background(), registry, files, projects[at0])
	if outcome.Class != Resolved {
		t.Fatal(outcome)
	}
	want := []inventory.File{
		{Path: "other/pom.xml", State: inventory.Read, SHA256: hex.EncodeToString(digest[:])},
		{Path: "pom.xml", State: inventory.Absent},
		{Path: "x/up/pom.xml", State: inventory.Absent},
		{Path: "x/win/pom.xml", State: inventory.Absent}, // a backslash is a slash, as for Maven
	}
	// The colon. No path of a run can hold it. The second path with backslashes leaves the target.
	if !slices.Equal(i.Files, want) || i.FilesNotNamed != 1 {
		t.Errorf("files %+v, %d not named", i.Files, i.FilesNotNamed)
	}
	if _, err := inventory.Encode(i); err != nil {
		t.Error(err)
	}
}

// A link in the place of a parent is a limit, and part of the reason when the parent is nowhere else.
func TestRefusedParent(t *testing.T) {
	for held, class := range map[bool]Class{true: Resolved, false: Unresolvable} {
		registry := registryFunc(func(string) ([]byte, bool, error) {
			return []byte(pom("base", `<packaging>pom</packaging>`)), held, nil
		})
		files := filesOf(map[string]string{"pom.xml": strings.Replace(pom("r", parent("base")), `<relativePath/>`, `<relativePath>up</relativePath>`, 1)})
		projects, _ := Discover(files, map[string]string{"up": "up"})
		i, outcome := Resolve(context.Background(), registry, files, projects[0])
		if outcome.Class != class || held != slices.ContainsFunc(i.Limits, func(l inventory.Limit) bool {
			return l.Kind == LimitFilesNotRead && slices.Equal(l.Subjects, []string{"pom.xml: up"})
		}) {
			t.Errorf("%+v, limits %+v", outcome, i.Limits)
		}
		if named := strings.HasSuffix(outcome.Reason, "g/base/1/base-1.pom. Audit does not read a link, or what is no regular file: pom.xml: up"); named == held {
			t.Errorf("reason %s", outcome.Reason)
		}
	}
}

// A package whose document cannot be used is in the inventory, and a limit names it.
func TestUnusableDocumentIsALimit(t *testing.T) {
	registry := registryFunc(func(path string) ([]byte, bool, error) {
		if path == "g/bad/1/bad-1.pom" {
			return []byte(`<project><artifactId>`), true, nil
		}
		return []byte(pom(strings.Split(path, "/")[1], "")), true, nil
	})
	files := filesOf(map[string]string{"pom.xml": pom("r", needing("bad"+v1, "a"+v1))})
	projects, _ := Discover(files, nil)
	i, outcome := Resolve(context.Background(), registry, files, projects[0])
	if outcome.Class != Resolved || len(i.Modules) != 1 || len(i.Modules[0].Packages) != 2 || len(i.Modules[0].Edges) != 2 {
		t.Fatalf("%+v %+v", outcome, i.Modules)
	}
	kinds := map[string][]string{}
	for _, l := range i.Limits {
		kinds[l.Kind] = l.Subjects
	}
	if got := kinds[maven.LimitRegistryDocumentsNotRead]; len(got) != 1 || !strings.HasPrefix(got[0], "g:bad:1: g/bad/1/bad-1.pom: ") {
		t.Errorf("limits %q", kinds)
	}
}

// The limits of the members are joined by kind, and a subject of two members counts once.
func TestLimitsAreJoined(t *testing.T) {
	registry := registryFunc(func(path string) ([]byte, bool, error) {
		return []byte(pom(strings.Split(path, "/")[1], "")), true, nil
	})
	const repository = `<repositories><repository><url>https://repo.example.test/</url></repository></repositories>`
	files := filesOf(map[string]string{
		"pom.xml":   pom("r", repository+strings.TrimSuffix(strings.TrimPrefix(listing("a", "b"), `<project>`), `</project>`)),
		"a/pom.xml": `<project><modelVersion>4.0.0</modelVersion><parent><groupId>g</groupId><artifactId>r</artifactId><version>1</version></parent><artifactId>ma</artifactId>` + needing("x"+v1+`<scope>provided</scope>`) + `</project>`,
		"b/pom.xml": pom("mb", needing("x"+v1+`<scope>provided</scope>`, "y"+v1+`<scope>system</scope><systemPath>${basedir}/lib/y.jar</systemPath>`, "z"+v1+`<scope>test</scope>`)),
	})
	projects, _ := Discover(files, nil)
	i, outcome := Resolve(context.Background(), registry, files, projects[0])
	if outcome.Class != Resolved {
		t.Fatal(outcome)
	}
	want := []inventory.Limit{{Kind: "provided", Subjects: []string{"g:x@1", "g:y@1"}},
		{Kind: "repositories_not_contacted", Subjects: []string{"pom.xml: https://repo.example.test/"}}}
	if !slices.EqualFunc(i.Limits, want, func(a, b inventory.Limit) bool { return a.Kind == b.Kind && slices.Equal(a.Subjects, b.Subjects) }) {
		t.Errorf("limits %+v", i.Limits)
	}
}

// An odd list of a registry does not make an inventory that Encode refuses.
func TestReleasesFitAnInventory(t *testing.T) {
	many := make([]string, inventory.MaxReleases+2)
	for n := range many {
		many[n] = fmt.Sprintf("1.%d", n)
	}
	lists := map[string][]string{"g/odd/": {"1.0", "1 .1", "two words", "1.2"}, "g/many/": many}
	registry := registryFunc(func(path string) ([]byte, bool, error) {
		for prefix, versions := range lists {
			if strings.HasPrefix(path, prefix) {
				return []byte("<metadata><versioning><versions><version>" + strings.Join(versions, "</version><version>") + "</version></versions></versioning></metadata>"), true, nil
			}
		}
		return nil, false, nil
	})
	releases, err := Releases(context.Background(), registry, []string{"g:many", "g:none", "g:odd"})
	if err != nil || len(releases) != 3 {
		t.Fatalf("%d lists, %v", len(releases), err)
	}
	if v := releases[0].Versions; len(v) != inventory.MaxReleases || v[0] != "1.2" || v[len(v)-1] != many[len(many)-1] {
		t.Errorf("the long list has %d versions from %s", len(v), v[0])
	}
	if releases[1].Versions == nil || len(releases[1].Versions) != 0 || !slices.Equal(releases[2].Versions, []string{"1.0", "1.2"}) {
		t.Errorf("%+v", releases[1:])
	}
	i := inventory.Inventory{Schema: inventory.Schema, Level: inventory.Resolved, Modules: []inventory.Module{{Path: ".", Name: "g:a", Version: "1"}}, Releases: releases}
	if _, err := inventory.Encode(i); err != nil {
		t.Error(err)
	}
	failing := registryFunc(func(string) ([]byte, bool, error) { return nil, false, errors.New("HTTP 403") })
	if _, err := Releases(context.Background(), failing, []string{"g:a"}); err == nil || err.Error() != "Maven Central could not be read: g/a/maven-metadata.xml: HTTP 403." {
		t.Error(err)
	}
}

// Another address than one of the web can name a folder of the machine.
func TestRepositorySubjects(t *testing.T) {
	for address, want := range map[string]string{
		"https://repo.example.test/maven": "https://repo.example.test/maven",
		"HTTP://repo.example.test":        "HTTP://repo.example.test",
		"file:///Users/me/repo":           "file: (a local address)",
		"file:/Users/me/repo":             "file: (a local address)",
		"s3://bucket/Users/me":            "s3: (not an address of the web)",
		"/Users/me/repo":                  "an address without http",
		"${basedir}/repo":                 "an address without http",
	} {
		if got := repositorySubject("app/pom.xml: " + address); got != "app/pom.xml: "+want {
			t.Errorf("%s: %s", address, got)
		}
	}
	files := filesOf(map[string]string{"pom.xml": pom("r", "<repositories><repository><id>x</id><url>file:///Users/me/repo</url></repository></repositories>")})
	projects, _ := Discover(files, nil)
	i, _ := Resolve(context.Background(), registryFunc(func(string) ([]byte, bool, error) { return nil, false, nil }), files, projects[0])
	if len(i.Limits) != 1 || !slices.Equal(i.Limits[0].Subjects, []string{"pom.xml: file: (a local address)"}) {
		t.Errorf("limits %+v", i.Limits)
	}
	if _, err := inventory.Encode(i); err != nil {
		t.Error(err)
	}
}

// What a module says about itself and about a missing document fits an inventory.
func TestModuleFitsAnInventory(t *testing.T) {
	graph := maven.Graph{Name: "g:a", Version: "1", Nodes: []maven.Node{{Name: "g:x", Version: "1", Scope: "compile", Direct: true, Missing: "/Users/me/x"}},
		Edges: []maven.Edge{{From: "", To: ""}, {From: "", To: "g:x@1"}, {From: "g:x@1", To: ""}}}
	m := moduleOf(Member{".", "pom.xml"}, nil, graph)
	if len(m.Edges) != 2 || m.Packages[0].Missing == "" {
		t.Errorf("%+v", m)
	}
	if _, err := inventory.Encode(inventory.Inventory{Schema: inventory.Schema, Level: inventory.Resolved, Modules: []inventory.Module{m}}); err != nil {
		t.Error(err)
	}
}
