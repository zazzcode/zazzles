package maven

import (
	"cmp"
	"slices"
	"strings"

	"deps.dev/util/maven"
)

// artifact is what Maven settles one version and one scope for: a package with the extension and
// the classifier of its file. A library's normal JAR and its test JAR are two artifacts of one
// package.
type artifact struct{ name, extension, classifier string }

// fileType is what Maven knows about a dependency type: the file it stands for, and whether that
// file holds its own dependencies, so that Maven does not follow them.
type fileType struct {
	extension, classifier string
	holdsDependencies     bool
}

// fileTypes are the types that Maven itself defines (artifact-handlers.xml of maven-core). Any
// other type is its own extension.
var fileTypes = map[string]fileType{
	"pom": {extension: "pom"}, "jar": {extension: "jar"}, "maven-plugin": {extension: "jar"}, "ejb": {extension: "jar"},
	"ejb-client":  {extension: "jar", classifier: "client"},
	"test-jar":    {extension: "jar", classifier: "tests"},
	"java-source": {extension: "jar", classifier: "sources"},
	"javadoc":     {extension: "jar", classifier: "javadoc"},
	"war":         {extension: "war", holdsDependencies: true},
	"ear":         {extension: "ear", holdsDependencies: true},
	"rar":         {extension: "rar", holdsDependencies: true},
}

func fileTypeOf(kind string) fileType {
	kind = cmp.Or(kind, "jar")
	if known, ok := fileTypes[kind]; ok {
		return known
	}
	return fileType{extension: kind}
}

// artifactOf returns the artifact that a dependency names. Its own classifier comes before the one
// of its type.
func artifactOf(d maven.Dependency) artifact {
	kind := fileTypeOf(string(d.Type))
	return artifact{name: d.Name(), extension: kind.extension, classifier: cmp.Or(string(d.Classifier), kind.classifier)}
}

// renamed returns the artifact of the same file under another package name.
func (a artifact) renamed(name string) artifact {
	a.name = name
	return a
}

// excludedName is a name that a declaration excludes. A part can be "*".
type excludedName struct{ group, artifact string }

func (x excludedName) matches(name string) bool {
	group, artifact, _ := strings.Cut(name, ":")
	return (x.group == "*" || x.group == group) && (x.artifact == "*" || x.artifact == artifact)
}

func compareExclusions(a, b excludedName) int {
	return cmp.Or(cmp.Compare(a.group, b.group), cmp.Compare(a.artifact, b.artifact))
}

// exclusions are the names that are excluded on the way to one place of the graph. The list is
// sorted and the key is its text, so two ways with the same exclusions have the same key.
type exclusions struct {
	list []excludedName
	key  string
}

var noExclusions = &exclusions{}

// with returns the set with more names. It returns the set itself when nothing is new.
func (x *exclusions) with(more []excludedName) *exclusions {
	list := x.list
	for _, added := range more {
		if at, found := slices.BinarySearchFunc(list, added, compareExclusions); !found {
			list = slices.Insert(slices.Clone(list), at, added)
		}
	}
	if len(list) == len(x.list) {
		return x
	}
	var key strings.Builder
	for _, held := range list {
		key.WriteString(held.group + ":" + held.artifact + "\n")
	}
	return &exclusions{list: list, key: key.String()}
}

func (x *exclusions) exclude(name string) bool {
	return slices.ContainsFunc(x.list, func(held excludedName) bool { return held.matches(name) })
}

// requirement is one dependency as a POM states it, once the POM's own management has filled it.
type requirement struct {
	artifact   artifact
	version    string // the version text: a version or a range
	scope      string
	optional   bool
	exclusions []excludedName
	// closed says that the file holds its own dependencies, as a WAR does. Maven does not follow them.
	closed bool
	kind   string // the type that the declaration states, or jar
	// written is the version text of the declaration, when version is no longer that text.
	written string
	entry   *entry // the declaration behind it
}

func newRequirement(d maven.Dependency, e *entry) requirement {
	r := requirement{
		artifact: artifactOf(d), version: string(d.Version), scope: string(d.Scope), optional: d.Optional.Boolean(),
		closed: fileTypeOf(string(d.Type)).holdsDependencies, kind: cmp.Or(string(d.Type), "jar"), entry: e,
	}
	for _, x := range d.Exclusions {
		r.exclusions = append(r.exclusions, excludedName{string(x.GroupID), string(x.ArtifactID)})
	}
	return r
}

// fromFileSystem reports whether Maven takes the file that the declaration names, and reads no
// document for it.
func (r requirement) fromFileSystem() bool { return r.scope == "system" }
