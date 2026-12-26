package maven

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/base64"
	"encoding/json"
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
	"unicode/utf8"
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
	restate      = flag.Bool("restate", false, "write what the resolver states about every module of the saved sets anew, and log each change")
	onlyCases    = flag.String("cases", "", "with -oracle: a regular expression for the names of the cases to compare")
	skipCases    = flag.String("leave-out", "^$", "with -oracle: a regular expression for the names of the cases to leave out, such as the forms that the specification states as not read")
)

// oracleSet is a set of projects with the documents of their registry and Maven's answers.
type oracleSet struct {
	Registry SavedRegistry `json:"registry"`
	// RegistryBinary holds, in base64, the documents of the registry that are no UTF-8 text: a POM
	// in UTF-16 or Latin-1. After a set is read they stand in Registry with the others.
	RegistryBinary map[string]string      `json:"registry_binary,omitempty"`
	Cases          map[string]*oracleCase `json:"cases"`
}

// oracleCase is one project. Maven's answer for a module is its tree, or nothing when Maven
// failed for it.
type oracleCase struct {
	Files map[string]string `json:"files"`
	// Binary holds, in base64, the files that are no UTF-8 text: a POM in UTF-16 or Latin-1.
	Binary map[string]string `json:"binary,omitempty"`
	// Trees holds, by the path of a module's file, the tree that Maven printed: a node is its
	// label followed by its children.
	Trees map[string]mavenNode `json:"trees"`
	// Failed names the files of the modules for which Maven failed. A file that is in neither list
	// is none that Maven was asked about: a parent that is no module, or a module that Maven
	// skipped after another one failed.
	Failed []string `json:"failed,omitempty"`
	// Stated holds, by the path of a module's file, how the resolver's answer differs from Maven's
	// on purpose: the exact kinds of what it says about itself. The test asserts it, so no other
	// difference hides behind it.
	Stated map[string]string `json:"stated,omitempty"`
	// Members are the files of the modules that Maven built, failed for or skipped: the project as
	// Maven saw it. A parent that is no module is found by its path only. A set that was saved
	// without them takes every file for a member.
	Members []string `json:"members,omitempty"`
	// Invalid names the packages whose POM Maven called invalid in its run of the project, as
	// group:artifact:version. Maven installs such a package without its dependencies.
	Invalid []string `json:"invalid,omitempty"`
	// Reads holds, for each module of Stated, the tree that the resolver gave when the set was
	// saved. The test asserts it too, so a stated difference cannot become another one.
	Reads map[string]mavenNode `json:"reads,omitempty"`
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

// keeps reports whether the tree holds a package with dependencies below it.
func (n mavenNode) keeps(name, version string) bool {
	p := strings.Split(n.Label, ":")
	if len(p) >= 5 && p[0]+":"+p[1] == name && p[4] == version && len(n.Children) > 0 {
		return true
	}
	return slices.ContainsFunc(n.Children, func(child mavenNode) bool { return child.keeps(name, version) })
}

func (n mavenNode) count() int {
	total := 1
	for _, child := range n.Children {
		total += child.count()
	}
	return total
}

// bytes returns the files of the project as they were written.
func (c *oracleCase) bytes() map[string][]byte {
	files := map[string][]byte{}
	for name, text := range c.Files {
		files[name] = []byte(text)
	}
	for name, encoded := range c.Binary {
		files[name], _ = base64.StdEncoding.DecodeString(encoded)
	}
	return files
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
	stated string    // not equal, and the resolver says so: what it says
	reads  mavenNode // with stated: the resolver's tree
	detail string    // not equal, and nothing says so
}

// readsRefused is what is stated of a module that Maven refuses to build and the resolver reads.
// The resolver does not judge whether Maven builds a project: it reads every file that is one XML
// project.
const readsRefused = "reads_what_maven_refuses"

// keepsDropped is what is stated of a module in which Maven called the POM of a package invalid
// and the resolver did not: the resolver judges a small set of Maven's rules for such a POM, so
// the package keeps dependencies that Maven drops. The other direction is never stated: a package
// that Maven keeps must not lose its dependencies.
const keepsDropped = "keeps_what_maven_drops"

// compareModule resolves one file of a case and compares the result with Maven's tree. want is
// nil when Maven failed for the module. parsed holds the files of the case that were parsed for
// another module of it: a project of 120 modules would else parse each file 120 times.
func compareModule(registry Registry, c *oracleCase, parsed map[string]*pom, file string, want *mavenNode) outcome {
	files := c.bytes()
	r := newReader(newSource(registry, Options{Files: files}))
	r.source.fromFile = parsed
	members := c.Members
	if members == nil {
		members = slices.Collect(maps.Keys(files))
	}
	found, err := resolveWith(context.Background(), r, file, members)
	switch {
	case err != nil && want == nil:
		return outcome{equal: true}
	case err != nil:
		return outcome{detail: "Maven builds it, the resolver fails: " + r.typed(context.Background(), file, err).Error()}
	}
	stated := statedDifference(found)
	graph := found.graph()
	if want != nil {
		for _, n := range graph.Nodes {
			if n.Invalid != "" && want.keeps(n.Name, n.Version) {
				return outcome{detail: fmt.Sprintf("Maven keeps the dependencies of %s@%s, the resolver calls its POM invalid: %s", n.Name, n.Version, n.Invalid)}
			}
		}
	}
	for _, name := range c.Invalid {
		if !slices.ContainsFunc(graph.Nodes, func(n Node) bool { return n.Name+":"+n.Version == name && n.Invalid != "" }) {
			stated = strings.TrimSpace(stated + " " + keepsDropped)
			break
		}
	}
	switch got := treeOf(found); {
	case want == nil:
		return outcome{stated: strings.TrimSpace(readsRefused + " " + stated), reads: got}
	case slices.Equal(got.lines("", nil), want.lines("", nil)):
		if wrong := graphAgainst(found, *want); wrong != "" {
			return outcome{detail: "the tree is Maven's, the graph is not: " + wrong}
		}
		return outcome{equal: true}
	case stated != "":
		return outcome{stated: stated, reads: got}
	default:
		return outcome{detail: "Maven has\n" + strings.Join(want.lines("  ", nil), "\n") + "\nthe resolver has\n" + strings.Join(got.lines("  ", nil), "\n")}
	}
}

// graphAgainst checks the graph that callers get against Maven's tree: the same packages with the
// widest scope of their artifacts, every package on a path from the file, no edge to a package
// that is not there, and Direct for what stands below the file. It returns what is wrong, or "".
func graphAgainst(found *resolution, want mavenNode) string {
	g := found.graph()
	type id struct{ name, version string }
	scopes := map[id]string{}
	var walk func(n mavenNode)
	walk = func(n mavenNode) {
		for _, child := range n.Children {
			p := strings.Split(child.Label, ":")
			key, scope := id{p[0] + ":" + p[1], p[4]}, knownScope(p[5])
			if known, ok := scopes[key]; !ok || width[scope] > width[known] {
				scopes[key] = scope
			}
			walk(child)
		}
	}
	walk(want)
	delete(scopes, id{found.own.name(), found.own.version})
	for key := range scopes {
		if key.version == latestVersion || key.version == releaseVersion {
			return "" // Maven prints the word, the graph the version that is installed.
		}
	}
	have, reached := map[id]string{}, map[string]bool{"": true}
	for _, n := range g.Nodes {
		have[id{n.Name, n.Version}] = n.Scope
	}
	if !maps.Equal(scopes, have) {
		return fmt.Sprintf("Maven has %v, the graph %v", scopes, have)
	}
	for changed := true; changed; {
		changed = false
		for _, e := range g.Edges {
			if reached[e.From] && !reached[e.To] {
				reached[e.To], changed = true, true
			}
		}
	}
	for _, n := range g.Nodes {
		key := n.Name + "@" + n.Version
		below := slices.ContainsFunc(want.Children, func(c mavenNode) bool {
			p := strings.Split(c.Label, ":")
			return p[0]+":"+p[1] == n.Name && p[4] == n.Version
		})
		switch {
		case !reached[key]:
			return "no path from the file to " + key
		case below && !n.Direct:
			return key + " stands below the file and is not Direct"
		}
	}
	for _, e := range g.Edges {
		name, version, _ := strings.Cut(e.To, "@")
		if _, ok := have[id{name, version}]; e.To != "" && !ok {
			return "an edge to " + e.To + ", which is no package of the graph"
		}
	}
	return ""
}

// statedKinds are the limits and marks with which the resolver says that its graph can differ
// from Maven's.
var statedKinds = []string{
	LimitDeclarationsNotRead, LimitRegistryDeclarationsNotRead, LimitRegistryDocumentsNotRead, LimitRegistryProfilesNotJudged,
	LimitProfileConditionsNotRead, LimitJavaLevelUnknown, LimitJavaLevel, LimitProfilesNotActive, LimitRegistryNotAskedForOwnName,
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
		changed := false
		agreed := t.Run(strings.TrimSuffix(filepath.Base(path), ".json.gz"), func(t *testing.T) {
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
						stated, reads := c.Stated[file], c.Reads[file]
						switch {
						case got.detail != "":
							t.Error(got.detail)
						case *restate:
							if got.stated != stated || !slices.Equal(got.reads.lines("", nil), reads.lines("", nil)) {
								t.Logf("restated: %q was %q", got.stated, stated)
								changed = true
							}
							c.restate(file, got)
						case got.stated != stated:
							t.Errorf("the resolver says %q about itself, the set has %q", got.stated, stated)
						case stated != "" && !slices.Equal(got.reads.lines("", nil), reads.lines("", nil)):
							t.Errorf("the stated difference is another one: the resolver has\n%s\nthe set has\n%s",
								strings.Join(got.reads.lines("  ", nil), "\n"), strings.Join(reads.lines("  ", nil), "\n"))
						}
					})
				}
			}
		})
		if *restate && changed && agreed {
			writeOracleSet(t, path, set)
		}
	}
	if modules < 1000 {
		t.Errorf("the saved sets hold %d modules", modules)
	}
}

// restate writes what the resolver says about a module into the case.
func (c *oracleCase) restate(file string, got outcome) {
	delete(c.Stated, file)
	delete(c.Reads, file)
	if got.stated == "" {
		return
	}
	if c.Stated == nil {
		c.Stated = map[string]string{}
	}
	if c.Reads == nil {
		c.Reads = map[string]mavenNode{}
	}
	c.Stated[file], c.Reads[file] = got.stated, got.reads
}

// moduleFiles returns the files of a case that Maven gave an answer for: a tree or a failure.
func moduleFiles(c *oracleCase) []string {
	return slices.Sorted(slices.Values(slices.Concat(slices.Collect(maps.Keys(c.Trees)), c.Failed)))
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
	for name, encoded := range set.RegistryBinary {
		data, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			t.Fatalf("%s: %s: %v", path, name, err)
		}
		text := string(data)
		set.Registry[name] = &text
	}
	set.RegistryBinary = nil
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
	only, skip := regexp.MustCompile(*onlyCases), regexp.MustCompile(*skipCases)
	counts := map[string]int{}
	for _, entry := range names {
		if !only.MatchString(entry.Name()) || skip.MatchString(entry.Name()) {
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
				c.restate(file, got)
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
	c := &oracleCase{Files: map[string]string{}, Binary: map[string]string{}, Trees: map[string]mavenNode{}, Stated: map[string]string{}}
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
		if utf8.Valid(data) {
			c.Files[filepath.ToSlash(relative)] = string(data)
		} else {
			c.Binary[filepath.ToSlash(relative)] = base64.StdEncoding.EncodeToString(data)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	trees := printedTrees(t, filepath.Join(folder, "out", name, "tree.json"))
	log, _ := os.ReadFile(filepath.Join(folder, "out", name, "log")) // Without a log, no module failed.
	status := map[string]string{}
	for _, m := range moduleStatus.FindAllStringSubmatch(string(log), -1) {
		status[m[1]] = m[2]
	}
	for file, data := range c.bytes() {
		module := ownArtifact(string(data))
		tree, built := trees[module]
		switch {
		case built:
			c.Trees[file] = tree.node(true)
		// Maven runs on the pom.xml of the case. When it writes no tree and names no module, it
		// failed for that file before it knew the modules.
		case status[module] == "FAILURE", len(status) == 0 && len(trees) == 0 && file == "pom.xml":
			c.Failed = append(c.Failed, file)
		case status[module] == "":
			continue // Maven was not asked about it.
		}
		c.Members = append(c.Members, file)
	}
	slices.Sort(c.Members)
	slices.Sort(c.Failed)
	for _, m := range invalidPOM.FindAllStringSubmatch(string(log), -1) {
		c.Invalid = append(c.Invalid, m[1]+":"+m[2])
	}
	slices.Sort(c.Invalid)
	c.Invalid = slices.Compact(c.Invalid)
	if len(trees) != len(c.Trees) {
		t.Fatalf("%s: Maven wrote %d trees, %d belong to a file", name, len(trees), len(c.Trees))
	}
	return c
}

// invalidPOM finds the packages whose POM Maven calls invalid: "The POM for g:a:jar:1 is invalid".
var invalidPOM = regexp.MustCompile(`The POM for ([^:\s]+:[^:\s]+):[^:\s]+:(?:[^:\s]+:)?([^:\s]+) is invalid`)

// moduleStatus finds what Maven says of each module at the end of a run of several.
var moduleStatus = regexp.MustCompile(`(?m)^\[INFO\] (\S+) \.+ (SUCCESS|FAILURE|SKIPPED)`)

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
	decoder := newDecoder([]byte(text))
	decoder.Strict = false
	_ = decoder.Decode(&project) // What was read before an error counts.
	return strings.TrimSpace(project.ArtifactID)
}

// writeOracleSet writes the same bytes for the same set.
func writeOracleSet(t *testing.T, path string, set *oracleSet) {
	t.Helper()
	// JSON holds text. A document that is none is written apart, as its bytes.
	written := oracleSet{Registry: SavedRegistry{}, RegistryBinary: map[string]string{}, Cases: set.Cases}
	for name, text := range set.Registry {
		if text != nil && !utf8.ValidString(*text) {
			written.RegistryBinary[name] = base64.StdEncoding.EncodeToString([]byte(*text))
		} else {
			written.Registry[name] = text
		}
	}
	data, err := json.Marshal(written)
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
