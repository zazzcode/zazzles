package maven

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The tests of this file compare the resolver with what real Maven wrote for the same projects:
// the whole tree of every module, with the place, the version, the file and the scope of every
// dependency. The projects and Maven's answers are saved in testdata/oracle, one file for each
// set. testdata/oracle/README.md says how a set is made.
//
// Two flags make a set from a folder in which Maven has run:
//
//	go test ./maven -run TestMavenFolder -oracle FOLDER -repository M2 [-save NAME]

var (
	oracleFolder = flag.String("oracle", "", "a folder with cases/ and out/, as testdata/oracle/run-maven.sh writes it; needs -repository")
	saveOracle   = flag.String("save", "", "with -oracle: save the folder as the set testdata/oracle/NAME.json.gz")
	onlyCases    = flag.String("cases", "", "with -oracle: a regular expression for the names of the cases to compare")
)

// oracleSet is a set of projects with the documents of their registry and Maven's answers.
type oracleSet struct {
	Registry SavedRegistry          `json:"registry"`
	Cases    map[string]*oracleCase `json:"cases"`
}

// oracleCase is one project. Maven's answer for a module is its tree, or nothing when Maven
// failed for it.
type oracleCase struct {
	Files map[string]string `json:"files"`
	// Trees holds, by the path of a module's file, the tree that Maven printed: a node is its
	// label followed by its children.
	Trees map[string]mavenNode `json:"trees"`
	// Stated holds, by the path of a module's file, how the resolver's answer differs from Maven's
	// on purpose. The test asserts it, so no other difference hides behind it.
	Stated map[string]string `json:"stated,omitempty"`
}

// mavenNode is a node of a tree: group:artifact:extension:classifier:version:scope, then its
// children.
type mavenNode struct {
	Label    string
	Children []mavenNode
}

func (n mavenNode) MarshalJSON() ([]byte, error) {
	parts := []any{n.Label}
	for _, child := range n.Children {
		parts = append(parts, child)
	}
	return json.Marshal(parts)
}

func (n *mavenNode) UnmarshalJSON(data []byte) error {
	var parts []json.RawMessage
	if err := json.Unmarshal(data, &parts); err != nil || len(parts) == 0 {
		return fmt.Errorf("a node is a list that starts with its label: %s", data)
	}
	if err := json.Unmarshal(parts[0], &n.Label); err != nil {
		return err
	}
	n.Children = make([]mavenNode, len(parts)-1)
	for i, part := range parts[1:] {
		if err := json.Unmarshal(part, &n.Children[i]); err != nil {
			return err
		}
	}
	return nil
}

func (n mavenNode) lines(indent string, into []string) []string {
	into = append(into, indent+n.Label)
	for _, child := range n.Children {
		into = child.lines(indent+"  ", into)
	}
	return into
}

func (n mavenNode) count() int {
	total := 1
	for _, child := range n.Children {
		total += child.count()
	}
	return total
}

// treeOf returns the settled tree of a resolution in the form of Maven's.
func treeOf(found *resolution) mavenNode {
	var walk func(n *node, seen map[*node]bool) mavenNode
	walk = func(n *node, seen map[*node]bool) mavenNode {
		result := mavenNode{Label: strings.Join([]string{n.artifact.name, n.artifact.extension, n.artifact.classifier, n.version, n.scope}, ":")}
		if seen[n] {
			return result
		}
		seen[n] = true
		for _, child := range *n.children {
			result.Children = append(result.Children, walk(child, seen))
		}
		delete(seen, n)
		return result
	}
	root := walk(found.root, map[*node]bool{})
	root.Label = found.own.String()
	return root
}

// printedTree is a node as maven-dependency-plugin writes it with -DoutputType=json.
type printedTree struct {
	GroupID    string        `json:"groupId"`
	ArtifactID string        `json:"artifactId"`
	Version    string        `json:"version"`
	Type       string        `json:"type"`
	Scope      string        `json:"scope"`
	Classifier string        `json:"classifier"`
	Children   []printedTree `json:"children"`
}

func (p printedTree) node(root bool) mavenNode {
	name := p.GroupID + ":" + p.ArtifactID
	n := mavenNode{Label: strings.Join([]string{name, fileTypeOf(p.Type).extension, p.Classifier, p.Version, p.Scope}, ":")}
	if root {
		n.Label = name + ":" + p.Version
	}
	for _, child := range p.Children {
		n.Children = append(n.Children, child.node(false))
	}
	return n
}

// outcome is how the resolver's answer for one module stands to Maven's.
type outcome struct {
	equal  bool
	stated string // not equal, and the resolver says so: what it says
	detail string // not equal, and nothing says so
}

// compareModule resolves one file of a case and compares the result with Maven's tree. want is
// nil when Maven failed for the module. parsed holds the files of the case that were parsed for
// another module of it: a project of 120 modules would else parse each file 120 times.
func compareModule(registry Registry, c *oracleCase, parsed map[string]*pom, file string, want *mavenNode) outcome {
	files := map[string][]byte{}
	for name, text := range c.Files {
		files[name] = []byte(text)
	}
	r := newReader(newSource(registry, files))
	r.source.fromFile = parsed
	found, err := resolveWith(context.Background(), r, file, slices.Collect(maps.Keys(files)))
	switch {
	case err != nil && want == nil:
		return outcome{equal: true}
	case err != nil:
		return outcome{detail: "Maven builds it, the resolver fails: " + r.typed(context.Background(), file, err).Error()}
	}
	stated := statedDifference(found)
	switch got := treeOf(found); {
	case want == nil && stated != "":
		return outcome{stated: stated}
	case want == nil:
		return outcome{detail: "Maven fails, the resolver gives\n" + strings.Join(got.lines("  ", nil), "\n")}
	case slices.Equal(got.lines("", nil), want.lines("", nil)):
		return outcome{equal: true}
	case stated != "":
		return outcome{stated: stated}
	default:
		return outcome{detail: "Maven has\n" + strings.Join(want.lines("  ", nil), "\n") + "\nthe resolver has\n" + strings.Join(got.lines("  ", nil), "\n")}
	}
}

// statedKinds are the limits and marks with which the resolver says that its graph can differ
// from Maven's.
var statedKinds = []string{
	LimitDeclarationsNotRead, LimitRegistryDeclarationsNotRead, LimitRegistryDocumentsNotRead, LimitRegistryProfilesNotJudged,
	LimitProfileConditionsNotRead, LimitJavaLevelUnknown, LimitJavaLevel, LimitProfilesNotActive,
}

// statedDifference returns the kinds of what a resolution says about itself, or "".
func statedDifference(found *resolution) string {
	var said []string
	limits := found.limits()
	for _, kind := range statedKinds {
		if subjects(limits, kind) != nil {
			said = append(said, kind)
		}
	}
	for _, n := range found.graph().Nodes {
		if n.Missing != "" {
			said = append(said, "missing")
			break
		}
	}
	return strings.Join(said, " ")
}

// TestMavenAgrees compares every saved set with the resolver, offline.
func TestMavenAgrees(t *testing.T) {
	sets, err := filepath.Glob(filepath.Join("testdata", "oracle", "*.json.gz"))
	if err != nil || len(sets) == 0 {
		t.Fatalf("no saved sets: %v", err)
	}
	modules := 0
	for _, path := range sets {
		set := readOracleSet(t, path)
		t.Run(strings.TrimSuffix(filepath.Base(path), ".json.gz"), func(t *testing.T) {
			for _, name := range slices.Sorted(maps.Keys(set.Cases)) {
				c, parsed := set.Cases[name], map[string]*pom{}
				for _, file := range moduleFiles(c) {
					modules++
					t.Run(name+"/"+file, func(t *testing.T) {
						var want *mavenNode
						if tree, ok := c.Trees[file]; ok {
							want = &tree
						}
						got := compareModule(set.Registry, c, parsed, file, want)
						switch stated := c.Stated[file]; {
						case got.detail != "":
							t.Error(got.detail)
						case got.stated != stated:
							t.Errorf("the resolver says %q about itself, the set has %q", got.stated, stated)
						}
					})
				}
			}
		})
	}
	if modules < 1000 {
		t.Errorf("the saved sets hold %d modules", modules)
	}
}

// moduleFiles returns the files of a case that Maven was asked about: those that are no parent
// only. A file without an answer and without a statement is one for which Maven failed.
func moduleFiles(c *oracleCase) []string {
	return slices.Sorted(maps.Keys(c.Files))
}

func readOracleSet(t *testing.T, path string) *oracleSet {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	unzipped, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	var set oracleSet
	if err := json.NewDecoder(unzipped).Decode(&set); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return &set
}

// TestMavenFolder compares a folder in which Maven has just run, and saves it as a set when asked.
func TestMavenFolder(t *testing.T) {
	if *oracleFolder == "" {
		t.Skip("no -oracle folder")
	}
	if *repository == "" {
		t.Fatal("-oracle needs -repository")
	}
	registry := &countingRegistry{Registry: localRepository(*repository), saved: SavedRegistry{}}
	set := &oracleSet{Registry: registry.saved, Cases: map[string]*oracleCase{}}
	names, err := os.ReadDir(filepath.Join(*oracleFolder, "cases"))
	if err != nil {
		t.Fatal(err)
	}
	only := regexp.MustCompile(*onlyCases)
	counts := map[string]int{}
	for _, entry := range names {
		if !only.MatchString(entry.Name()) {
			continue
		}
		c, parsed := readOracleCase(t, *oracleFolder, entry.Name()), map[string]*pom{}
		set.Cases[entry.Name()] = c
		for _, file := range moduleFiles(c) {
			var want *mavenNode
			if tree, ok := c.Trees[file]; ok {
				want = &tree
			}
			switch got := compareModule(registry, c, parsed, file, want); {
			case got.equal && want == nil:
				counts["both fail"]++
			case got.equal:
				counts["equal"]++
				counts["equal nodes"] += want.count() - 1
			case got.stated != "":
				counts["stated: "+got.stated]++
				c.Stated[file] = got.stated
				t.Logf("%s/%s: stated: %s", entry.Name(), file, got.stated)
			default:
				counts["DIFFERENT"]++
				t.Errorf("%s/%s: %s", entry.Name(), file, got.detail)
			}
		}
	}
	for _, kind := range slices.Sorted(maps.Keys(counts)) {
		t.Logf("%6d %s", counts[kind], kind)
	}
	if *saveOracle != "" && !t.Failed() {
		writeOracleSet(t, filepath.Join("testdata", "oracle", *saveOracle+".json.gz"), set)
	}
}

// readOracleCase reads the files of a project and the trees that Maven wrote for its modules.
func readOracleCase(t *testing.T, folder, name string) *oracleCase {
	t.Helper()
	c := &oracleCase{Files: map[string]string{}, Trees: map[string]mavenNode{}, Stated: map[string]string{}}
	root := filepath.Join(folder, "cases", name)
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		c.Files[filepath.ToSlash(relative)] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	trees := printedTrees(t, filepath.Join(folder, "out", name, "tree.json"))
	for file, text := range c.Files {
		if tree, ok := trees[ownArtifact(text)]; ok {
			c.Trees[file] = tree.node(true)
		}
	}
	if len(trees) != len(c.Trees) {
		t.Fatalf("%s: Maven wrote %d trees, %d belong to a file", name, len(trees), len(c.Trees))
	}
	return c
}

// printedTrees reads the trees of one run of Maven, which stand one after the other in one file,
// by the artifact id of their module. A missing file is a run in which Maven failed for all.
func printedTrees(t *testing.T, path string) map[string]printedTree {
	t.Helper()
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	trees := map[string]printedTree{}
	for decoder := json.NewDecoder(bytes.NewReader(data)); ; {
		var tree printedTree
		if err := decoder.Decode(&tree); errors.Is(err, io.EOF) {
			return trees
		} else if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		trees[tree.ArtifactID] = tree
	}
}

// ownArtifact reads the artifact id of a POM text, also of one that is not well formed.
func ownArtifact(text string) string {
	var project struct {
		ArtifactID string `xml:"artifactId"`
	}
	decoder := xml.NewDecoder(strings.NewReader(text))
	decoder.Strict = false
	_ = decoder.Decode(&project) // What was read before an error counts.
	return strings.TrimSpace(project.ArtifactID)
}

// writeOracleSet writes the same bytes for the same set.
func writeOracleSet(t *testing.T, path string, set *oracleSet) {
	t.Helper()
	data, err := json.Marshal(set)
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
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, out.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}
