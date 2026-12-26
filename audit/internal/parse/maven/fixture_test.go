package maven

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"flag"
	"io/fs"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// record reads the registry documents of the cases from Maven Central again and saves them. It is
// the only way to make these tests use the network: go test ./... -run TestCases -record
var record = flag.Bool("record", false, "read the registry documents of the cases from Maven Central and save them")

// fixture is a project with the documents that a registry gave for it and what Maven made of it.
type fixture struct {
	dir      string
	files    map[string][]byte
	registry *countingRegistry
}

// countingRegistry remembers what was asked, in order, and what was answered.
type countingRegistry struct {
	Registry
	asked []string
	saved SavedRegistry
}

func (c *countingRegistry) Document(ctx context.Context, path string) ([]byte, bool, error) {
	c.asked = append(c.asked, path)
	data, found, err := c.Registry.Document(ctx, path)
	if err == nil {
		c.saved[path] = nil
		if found {
			text := string(data)
			c.saved[path] = &text
		}
	}
	return data, found, err
}

func loadFixture(t *testing.T, dir string) *fixture {
	t.Helper()
	f := &fixture{dir: dir, files: map[string][]byte{}, registry: &countingRegistry{saved: SavedRegistry{}}}
	root := filepath.Join(dir, "project")
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		f.files[filepath.ToSlash(relative)], err = os.ReadFile(path)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	f.registry.Registry = readDocuments(t, documentsOf(dir))
	return f
}

// documentsOf is the file with the documents of a project. The cases share one, because most of
// them read the same documents.
func documentsOf(dir string) string {
	if dir != probeDir {
		dir = filepath.Dir(dir)
	}
	return filepath.Join(dir, "documents.json.gz")
}

func readDocuments(t *testing.T, path string) SavedRegistry {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := ReadSavedRegistry(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	return saved
}

// recordCase makes the fixture read Maven Central, and adds what it read to the saved documents
// when the test ends.
func (f *fixture) recordCase(t *testing.T) {
	f.registry.Registry = NewHTTPRegistry("maven-fixture-recorder", nil)
	t.Cleanup(func() {
		saved := readDocuments(t, documentsOf(f.dir))
		maps.Copy(saved, f.registry.saved)
		writeDocuments(t, documentsOf(f.dir), saved)
	})
}

// writeDocuments writes the same bytes for the same documents: sorted keys and no time stamp.
func writeDocuments(t *testing.T, path string, saved SavedRegistry) {
	t.Helper()
	data, err := json.Marshal(saved)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	zipped, _ := gzip.NewWriterLevel(&out, gzip.BestCompression)
	if _, err := zipped.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := zipped.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, out.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

// resolve resolves one file. Every file of the project is a member, unless members says otherwise.
func (f *fixture) resolve(t *testing.T, file string, members ...string) (Graph, []Limit, error) {
	t.Helper()
	if members == nil {
		for name := range f.files {
			members = append(members, name)
		}
	}
	return Resolve(context.Background(), f.registry, file, Options{Files: f.files, Members: members})
}

func (f *fixture) mustResolve(t *testing.T, file string, members ...string) (Graph, []Limit) {
	t.Helper()
	graph, limits, err := f.resolve(t, file, members...)
	if err != nil {
		t.Fatalf("%s: %v", file, err)
	}
	return graph, limits
}

// expected is what Maven's own files say about one module.
type expected struct {
	name, version string
	packages      map[string]string // name@version to scope
	edges         []string          // "from > to", sorted, each once; the module itself is empty
}

type treeNode struct {
	GroupID    string     `json:"groupId"`
	ArtifactID string     `json:"artifactId"`
	Version    string     `json:"version"`
	Scope      string     `json:"scope"`
	Children   []treeNode `json:"children"`
}

// mavenResult reads the tree and, when there is one, the module inventory that Maven wrote.
func (f *fixture) mavenResult(t *testing.T, module string) expected {
	t.Helper()
	var tree treeNode
	readJSON(t, filepath.Join(f.dir, "maven", "tree-"+module+".json"), &tree)
	result := expected{name: tree.GroupID + ":" + tree.ArtifactID, version: tree.Version, packages: map[string]string{}}
	var walk func(nodes []treeNode)
	walk = func(nodes []treeNode) {
		for _, n := range nodes {
			// A package with two artifacts is two entries; the wider scope is the package's.
			key := n.GroupID + ":" + n.ArtifactID + "@" + n.Version
			if known, ok := result.packages[key]; !ok || width[n.Scope] > width[known] {
				result.packages[key] = n.Scope
			}
			walk(n.Children)
		}
	}
	walk(tree.Children)

	var bom struct {
		Metadata struct {
			Component struct {
				Ref string `json:"bom-ref"`
			} `json:"component"`
		} `json:"metadata"`
		Dependencies []struct {
			Ref       string   `json:"ref"`
			DependsOn []string `json:"dependsOn"`
		} `json:"dependencies"`
	}
	path := filepath.Join(f.dir, "maven", "bom-"+module+".json")
	if _, err := os.Stat(path); err != nil {
		if f.dir == probeDir && module == "root" {
			result.edges = []string{" > org.slf4j:slf4j-api@2.0.9"} // the tree has this one package
			return result
		}
		t.Fatal(err)
	}
	readJSON(t, path, &bom)
	for _, d := range bom.Dependencies {
		from := ""
		if d.Ref != bom.Metadata.Component.Ref {
			from = purlName(t, d.Ref)
		}
		for _, to := range d.DependsOn {
			result.edges = append(result.edges, from+" > "+purlName(t, to))
		}
	}
	slices.Sort(result.edges)
	result.edges = slices.Compact(result.edges)
	return result
}

func purlName(t *testing.T, purl string) string {
	t.Helper()
	name, _, _ := strings.Cut(strings.TrimPrefix(purl, "pkg:maven/"), "?")
	name, err := url.PathUnescape(name)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Replace(name, "/", ":", 1)
}

func readJSON(t *testing.T, path string, into any) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, into); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}

func packagesOf(g Graph) map[string]string {
	packages := map[string]string{}
	for _, n := range g.Nodes {
		packages[n.Name+"@"+n.Version] = n.Scope
	}
	return packages
}

func edgesOf(g Graph) []string {
	var edges []string
	for _, e := range g.Edges {
		edges = append(edges, e.From+" > "+e.To)
	}
	slices.Sort(edges)
	return slices.Compact(edges)
}

// equalsMaven compares coordinates, packages, versions, scopes and edges.
func equalsMaven(t *testing.T, g Graph, want expected) {
	t.Helper()
	if g.Name != want.name || g.Version != want.version {
		t.Errorf("coordinates %s %s, Maven has %s %s", g.Name, g.Version, want.name, want.version)
	}
	got := packagesOf(g)
	for key, scope := range want.packages {
		if got[key] != scope {
			t.Errorf("%s: scope %q, Maven has %q", key, got[key], scope)
		}
	}
	for key, scope := range got {
		if _, ok := want.packages[key]; !ok {
			t.Errorf("%s (%s) is not in Maven's tree", key, scope)
		}
	}
	if edges := edgesOf(g); !slices.Equal(edges, want.edges) {
		t.Errorf("edges\n%s\nMaven has\n%s", strings.Join(edges, "\n"), strings.Join(want.edges, "\n"))
	}
	for _, n := range g.Nodes {
		if n.Missing != "" {
			t.Errorf("%s: missing %s", n.Name, n.Missing)
		}
	}
}

func subjects(limits []Limit, kind string) []string {
	for _, l := range limits {
		if l.Kind == kind {
			return l.Subjects
		}
	}
	return nil
}

func findNode(g Graph, name string) (Node, bool) {
	i := slices.IndexFunc(g.Nodes, func(n Node) bool { return n.Name == name })
	if i < 0 {
		return Node{}, false
	}
	return g.Nodes[i], true
}
