package maven

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/mavenorder"
)

// The first of Maven's two steps: collect every path. Each dependency of the file becomes a node,
// and so does each dependency of a node, as far as Maven follows it. The file's management, the
// exclusions on the way and the relocations are applied while a dependency is read, so the second
// step (settle.go) only has to choose between the nodes.

// maxNodes bounds the tree of one resolution. Exclusions make the dependencies of a package differ
// from path to path, so a small graph of packages can be a large tree.
const maxNodes = 250000

// node is one dependency at one place of the tree.
type node struct {
	requirement // after management; the name is the one after relocations; scope is the settled one

	text string // the version text that the declaration or the management gives
	// wanted is the version text before the file's management: that of the declaration or, for a
	// package that was relocated, the version that its relocation names. Maven's verbose tree
	// prints it as "version managed from".
	wanted    string
	asked     mavenorder.Constraint // what the version has to satisfy
	picked    mavenorder.Version    // the version that was taken for the constraint, which Maven compares
	edgeScope string                // the scope that the declaration or the management gives
	// scopeManaged and optionalManaged say that management set the value. It then does not change
	// with the path.
	scopeManaged, optionalManaged bool
	managedBy                     *entry     // the management entry that set the version, or nil
	group                         int        // the number of the artifacts that are settled together; set by the second step
	aliases                       []artifact // the old names of a relocated package, which Maven settles together with the new one
	hops                          []string   // every relocation that led here, as "old -> new"
	// children is shared by the nodes whose dependencies Maven reads once: the same package under
	// the same exclusions, and a package that is its own ancestor.
	children *[]*node

	read             *reading // the package's POM; nil when no dependencies were read from it
	missing, invalid string   // see described
	// installed is the version that was read when the version is one of Maven's words for "the
	// newest". Maven keeps the word in its tree.
	installed string
}

// installedVersion is the version of the package that Maven installs for the node.
func (n *node) installedVersion() string { return cmp.Or(n.installed, n.version) }

func (n *node) coordinates() coordinates {
	group, name, _ := strings.Cut(n.artifact.name, ":")
	return coordinates{group, name, n.version}
}

// relocation is what a relocated requirement carries to its new name.
type relocation struct {
	aliases   []artifact
	hops      []string
	text      string
	managedBy *entry
	// sameName says that only the version changed. Management would select the old version again.
	sameName bool
}

// poolKey names the dependencies of a package below one set of exclusions. Maven keeps them apart
// by the type that the dependency states, also where two types stand for the same file.
type poolKey struct {
	artifact artifact
	kind     string
	version  string
	excluded string
}

type collector struct {
	ctx     context.Context
	reader  *reader
	managed managedValues
	pool    map[poolKey]*[]*node
	path    []*node // from the file to the node whose dependencies are read
	nodes   int
	read    map[*reading]bool // the POM of every node, for the caller
	// invalid holds every package whose documents cannot be used, also one that loses later: with
	// its dependencies it could have won.
	invalid map[coordinates]string
}

// collect returns the tree of a file for these declarations: the root stands for the file itself.
func collect(ctx context.Context, r *reader, own coordinates, top *reading, declared []requirement, read map[*reading]bool, invalid map[coordinates]string) (*node, error) {
	root := &node{children: &[]*node{}}
	root.artifact = artifact{name: own.name(), extension: fileTypeOf(string(top.model.pom.project.Packaging)).extension}
	root.version = own.version
	c := &collector{ctx: ctx, reader: r, managed: newManagement(top.managed.entries), pool: map[poolKey]*[]*node{}, path: []*node{root}, read: read, invalid: invalid}
	return root, c.addAll(declared, noExclusions)
}

func (c *collector) addAll(requirements []requirement, under *exclusions) error {
	for _, r := range requirements {
		if err := c.add(r, under, relocation{}); err != nil {
			return err
		}
	}
	return nil
}

// add collects one requirement below the last node of the path. from is what a relocation brought.
func (c *collector) add(r requirement, under *exclusions, from relocation) error {
	if err := c.ctx.Err(); err != nil {
		return err
	}
	direct := len(c.path) == 1
	if under.exclude(r.artifact.name) || !direct && !followedBelow(r) {
		return nil
	}
	n := &node{requirement: r, wanted: cmp.Or(r.written, r.version)}
	c.managed.apply(n, direct, from.sameName)
	n.text, n.managedBy = cmp.Or(from.text, r.written, n.version), cmp.Or(n.managedBy, from.managedBy)
	n.edgeScope, n.aliases, n.hops = n.scope, from.aliases, from.hops
	var err error
	if n.asked, err = mavenorder.ParseConstraint(n.version); err != nil {
		return fmt.Errorf("%s: %w", n.artifact.name, err)
	}
	versions, err := c.reader.versionsFor(c.ctx, n.artifact.name, n.asked)
	if err != nil {
		return err
	}
	for _, text := range versions {
		moved, err := c.place(cloneNode(n, text), under)
		if err != nil || moved {
			return err
		}
	}
	return nil
}

// followedBelow reports whether Maven follows a dependency of a package that the file does not
// declare itself.
func followedBelow(r requirement) bool {
	return r.scope != "test" && r.scope != "provided" && !r.optional
}

func cloneNode(n *node, version string) *node {
	placed := *n
	placed.version, placed.picked, placed.children = version, mavenorder.Parse(version), &[]*node{}
	return &placed
}

// place reads the package of a node and hangs the node below the last node of the path. It
// reports true when the package was relocated: the requirement was then collected again under its
// new name, and Maven looks at no other version of a range.
func (c *collector) place(n *node, under *exclusions) (bool, error) {
	asked := n.artifact.name
	if c.nodes++; c.nodes > maxNodes {
		return false, &Unreadable{Bound: fmt.Sprintf("a resolution collects at most %d dependencies", maxNodes)}
	}
	found := described{at: n.coordinates()}
	if !n.fromFileSystem() {
		var err error
		if found, err = c.reader.describe(c.ctx, n.coordinates()); err != nil {
			return false, err
		}
	}
	n.artifact, n.version = n.artifact.renamed(found.at.name()), found.at.version
	n.read, n.missing, n.invalid, n.installed = found.read, found.missing, found.invalid, found.installed
	if n.read != nil {
		c.read[n.read] = true
	}
	if n.invalid != "" {
		c.invalid[n.coordinates()] = n.invalid
	}
	parent := c.path[len(c.path)-1]
	if at := c.onPath(n.artifact); at > 0 {
		// The package is its own ancestor. Maven gives the node the ancestor's dependencies and
		// does not read them again.
		n.children = c.path[at].children
		*parent.children = append(*parent.children, n)
		return false, nil
	}
	if len(found.moved) > 0 {
		to := relocation{text: n.text, managedBy: n.managedBy, sameName: asked == n.artifact.name, hops: slices.Clone(n.hops)}
		steps := append(slices.Clone(found.moved), found.at)
		for i, old := range found.moved {
			to.aliases = append(to.aliases, n.artifact.renamed(old.name()))
			to.hops = append(to.hops, old.String()+" -> "+steps[i+1].String())
		}
		return true, c.add(n.requirement, under, to)
	}
	*parent.children = append(*parent.children, n)
	if n.closed || n.read == nil || len(n.read.requirements) == 0 {
		return false, nil
	}
	return false, c.descend(n, under)
}

// onPath returns the place on the path of the first node with this artifact at any version, or -1.
// Place 0 is the file itself, which is no dependency: a package that needs the file's own
// coordinates is collected as any other.
func (c *collector) onPath(a artifact) int {
	for i, ancestor := range c.path {
		if ancestor.artifact == a {
			return i
		}
	}
	return -1
}

// descend collects the dependencies of a node. The same package below the same exclusions has the
// same dependencies, so they are collected once and shared.
func (c *collector) descend(n *node, under *exclusions) error {
	below := under.with(n.exclusions)
	key := poolKey{n.artifact, n.kind, n.version, below.key}
	if known, ok := c.pool[key]; ok {
		n.children = known
		return nil
	}
	c.pool[key] = n.children
	c.path = append(c.path, n)
	err := c.addAll(n.read.requirements, below)
	c.path = c.path[:len(c.path)-1]
	return err
}

// managedValues is what the file's management sets for the dependencies of the tree. For one
// artifact, the first entry that states a value sets it; the exclusions of all its entries add up.
type managedValues struct {
	versions   map[artifact]*entry
	scopes     map[artifact]string
	optionals  map[artifact]bool
	exclusions map[artifact][]excludedName
}

func newManagement(entries []*entry) managedValues {
	m := managedValues{map[artifact]*entry{}, map[artifact]string{}, map[artifact]bool{}, map[artifact][]excludedName{}}
	for _, e := range entries {
		d := e.dependency
		if holdsProperty(string(d.Version)) {
			continue // It was left out and is named in a limit.
		}
		key := artifactOf(d)
		if _, set := m.versions[key]; !set && d.Version != "" {
			m.versions[key] = e
		}
		if _, set := m.scopes[key]; !set && d.Scope != "" {
			m.scopes[key] = string(d.Scope)
		}
		if _, set := m.optionals[key]; !set && d.Optional != "" {
			m.optionals[key] = d.Optional.Boolean()
		}
		for _, x := range e.exclusions {
			m.exclusions[key] = append(m.exclusions[key], excludedName{string(x.dependency.GroupID), string(x.dependency.ArtifactID)})
		}
	}
	return m
}

// apply gives a node what management sets for its artifact. The version, the scope and the
// optional mark are set only for a dependency of a package: the file's own declarations took them
// when the file was read. Exclusions are added to both. keepVersion leaves the version as it is.
func (m managedValues) apply(n *node, direct, keepVersion bool) {
	if !direct {
		if e, ok := m.versions[n.artifact]; ok && !keepVersion {
			n.version, n.managedBy = string(e.dependency.Version), e
		}
		if scope, ok := m.scopes[n.artifact]; ok {
			n.scope, n.scopeManaged = scope, true
		}
		if optional, ok := m.optionals[n.artifact]; ok {
			n.optional, n.optionalManaged = optional, true
		}
	}
	if more := m.exclusions[n.artifact]; len(more) > 0 {
		n.exclusions = slices.Concat(n.exclusions, more)
	}
}

// file names the file of a node as Maven's project model does.
func (n *node) file() declaredFile { return n.requirement.file() }
