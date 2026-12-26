package maven

import (
	"fmt"

	"deps.dev/util/maven"
)

// kind is what an entry of a POM is.
type kind string

const (
	declaration kind = "declaration"
	management  kind = "management entry"
	bomImport   kind = "import"
	exclusion   kind = "exclusion"
)

// end is what became of an entry. Every entry of a POM that is read gets exactly one.
type end string

const (
	applied end = "applied" // a requirement, or an exclusion of one
	merged  end = "merged"  // another entry with the same key takes its place
	inUse   end = "in use"  // management that later declarations and the resolver read
	leftOut end = "left out"
)

// entry is one declaration, management entry, import or exclusion.
type entry struct {
	kind       kind
	dependency maven.Dependency // an exclusion uses the group and the artifact only
	exclusions []*entry
	of         *entry // the declaration of an exclusion
	origin     *pom
	profile    string     // the profile of the origin that holds it, or ""
	facts      entryFacts // what the document writes beside that
	systemPath string     // the file that it names, with its properties replaced
	// settled is the dependency after management filled it, as Maven's model holds it.
	settled maven.Dependency
	inModel bool // it is an entry of the model after the merges: no other one took its place
	// key names the artifact as the POM writes it, before properties are replaced. Maven merges the
	// entries of a POM, of its profiles and of its parents by this key.
	key maven.DependencyKey
	// writtenName and writtenVersion are the texts of the POM before its properties are replaced.
	writtenName, writtenVersion string

	ends   []end // a test checks that this is exactly one
	reason string
	// followed is set for what is left out when it would have changed the graph of a project that
	// needs this POM: Maven does not follow test, provided and optional dependencies of others.
	followed bool
}

func newEntry(k kind, d maven.Dependency, origin *pom, profile string) *entry {
	e := &entry{kind: k, dependency: d, origin: origin, profile: profile, key: d.Key(),
		writtenName: d.Name(), writtenVersion: string(d.Version)}
	for _, x := range d.Exclusions {
		e.exclusions = append(e.exclusions, &entry{kind: exclusion, origin: origin, of: e,
			dependency: maven.Dependency{GroupID: x.GroupID, ArtifactID: x.ArtifactID}})
	}
	e.dependency.Exclusions = nil
	return e
}

// settle gives the entry and its exclusions their end.
func (e *entry) settle(as end) {
	e.ends = append(e.ends, as)
	for _, x := range e.exclusions {
		x.settle(as)
	}
}

func (e *entry) String() string {
	text := fmt.Sprintf("%s %s", e.kind, e.dependency.Name())
	if e.of != nil {
		text += " of " + e.of.dependency.Name()
	}
	return text
}

// effective reports whether the entry stands in the model that Maven validates.
func (e *entry) effective() bool { return e.inModel }
