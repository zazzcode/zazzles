// Package maven resolves a pom.xml to the packages that Maven would install for it. Google's
// deps.dev libraries choose the versions; this package reads the POMs, says what it left out, and
// follows Maven where the libraries differ from it.
package maven

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"deps.dev/util/resolve"
	mavenresolve "deps.dev/util/resolve/maven"
)

// maxRelocationRounds is how often a resolution is repeated because a package was relocated.
const maxRelocationRounds = 10

// Options are the files around the one that is resolved.
type Options struct {
	Files   map[string][]byte // the POM files of the target, by target-relative path
	Members []string          // the files of this project: its root and the files it lists
}

// Unreadable ends a resolution because a document could not be read or a bound was passed. The
// same resolution can succeed later.
type Unreadable struct {
	Path  string // the document, or empty
	Bound string // the bound that was passed, or empty
	Err   error  // the cause, for a document
}

func (e *Unreadable) Error() string {
	if e.Bound != "" {
		return e.Bound
	}
	return e.Path + ": " + e.Err.Error()
}

// Unwrap returns the cause.
func (e *Unreadable) Unwrap() error { return e.Err }

// Unresolvable ends a resolution because the project cannot be resolved as it is.
type Unresolvable struct {
	File   string
	Reason string
	// NotFound lists the paths of every document that the registry answered "not found" for.
	NotFound []string
}

func (e *Unresolvable) Error() string {
	text := e.File + ": " + e.Reason
	if len(e.NotFound) > 0 {
		text += " (not found: " + strings.Join(e.NotFound, ", ") + ")"
	}
	return text
}

// Resolve returns the packages that Maven would install for one POM file of the target, and what
// it did not read or apply. The error is an *Unreadable or an *Unresolvable, and then there is no
// graph. A package that the registry does not hold is no error: see Node.Missing.
func Resolve(ctx context.Context, registry Registry, file string, opts Options) (Graph, []Limit, error) {
	return resolveFile(ctx, newReader(newSource(registry, opts.Files)), file, opts.Members)
}

func resolveFile(ctx context.Context, r *reader, file string, members []string) (Graph, []Limit, error) {
	graph, limits, err := resolveWith(ctx, r, file, members)
	if err == nil {
		return graph, limits, nil
	}
	var unreadable *Unreadable
	if errors.As(err, &unreadable) {
		return Graph{}, nil, unreadable
	}
	if err := ctx.Err(); err != nil {
		return Graph{}, nil, &Unreadable{Path: file, Err: err}
	}
	return Graph{}, nil, &Unresolvable{File: file, Reason: err.Error(), NotFound: slices.Sorted(maps.Keys(r.source.notFound))}
}

func resolveWith(ctx context.Context, r *reader, file string, members []string) (Graph, []Limit, error) {
	if err := r.findMembers(ctx, members); err != nil {
		return Graph{}, nil, err
	}
	p, err := r.source.file(file)
	if err != nil {
		return Graph{}, nil, err
	}
	before, err := r.merge(ctx, p, "")
	if err != nil {
		return Graph{}, nil, err
	}
	level, property := javaLevelOf(before)
	r.javaLevel = level
	top, err := r.read(ctx, p)
	if err != nil {
		return Graph{}, nil, err
	}
	own := top.model.coordinates()
	if err := own.check(p); err != nil {
		return Graph{}, nil, err
	}
	g, c, err := resolveRounds(ctx, r, own, top)
	if err != nil {
		return Graph{}, nil, err
	}
	found := limits{}
	found.addFiles(top.model, level, property)
	found.addLeftOut(c, g)
	found.addManaged(c, g)
	for _, round := range c.rounds {
		for _, moved := range round {
			found.add(LimitRelocated, moved.from.String()+" -> "+moved.to.String())
		}
	}
	return newGraph(own, g, c.missing), found.sorted(), nil
}

// findMembers records the coordinates of the project's files, so that a dependency on one is
// found before the registry is asked.
func (r *reader) findMembers(ctx context.Context, members []string) error {
	found := map[coordinates]string{}
	for _, member := range slices.Sorted(slices.Values(members)) {
		p, err := r.source.file(member)
		if err != nil {
			return err
		}
		c, err := r.coordinates(ctx, p)
		if err != nil {
			return fmt.Errorf("%s: %w", member, err)
		}
		if other, taken := found[c]; taken && other != member {
			return fmt.Errorf("%s and %s have the same coordinates %s", other, member, c)
		}
		found[c] = member
	}
	r.source.members = found
	return nil
}

// resolveRounds repeats the resolution until no package of the graph is relocated.
func resolveRounds(ctx context.Context, r *reader, own coordinates, top *reading) (*resolve.Graph, *client, error) {
	var rounds [][]relocation
	for {
		c := newClient(r, own, top, rounds)
		g, err := mavenresolve.NewResolver(c).Resolve(ctx, c.root)
		if err != nil {
			return nil, nil, err
		}
		moved, err := c.relocations(ctx, g)
		if err != nil {
			return nil, nil, err
		}
		if len(moved) == 0 {
			return g, c, recordedErrors(g)
		}
		if len(rounds) == maxRelocationRounds {
			return nil, nil, fmt.Errorf("the relocation of %s does not end after %d rounds", moved[0].from, maxRelocationRounds)
		}
		rounds = append(rounds, moved)
	}
}

// recordedErrors returns what the library recorded on the graph instead of returning it.
func recordedErrors(g *resolve.Graph) error {
	var texts []string
	if g.Error != "" {
		texts = append(texts, g.Error)
	}
	for _, node := range g.Nodes {
		for _, e := range node.Errors {
			texts = append(texts, node.Version.Name+"@"+node.Version.Version+": "+e.Error)
		}
	}
	if len(texts) == 0 {
		return nil
	}
	slices.Sort(texts)
	return errors.New(strings.Join(slices.Compact(texts), "; "))
}

// addFiles adds the limits of the resolved file and of the files of the target that it inherits
// from.
func (l limits) addFiles(m *model, level, property string) {
	for _, current := range m.layers {
		if !current.pom.inTarget() {
			continue
		}
		prefix := current.pom.path + ": "
		repositories := slices.Clone(current.pom.project.Repositories)
		for _, j := range current.profiles {
			subject := prefix + profileName(j.profile)
			switch {
			case j.verdict == notRead:
				l.add(LimitProfileConditionsNotRead, subject)
				continue
			case j.verdict == noJavaLevel:
				l.add(LimitJavaLevelUnknown, subject)
				continue
			case j.active:
				repositories = append(repositories, j.profile.Repositories...)
			case changesModel(j.profile):
				l.add(LimitProfilesNotActive, subject)
			}
			if j.profile.Activation.JDK != "" {
				l.add(LimitJavaLevel, m.pom.path+": "+level+" from "+property)
			}
		}
		for _, repository := range repositories {
			if address := publicAddress(m.text(string(repository.URL))); strings.TrimSuffix(address, "/")+"/" != Central {
				l.add(LimitRepositoriesNotContacted, prefix+address)
			}
		}
	}
}

// publicAddress removes what can hold a credential from a repository's address: the part before
// the host and the query.
func publicAddress(address string) string {
	address, _, _ = strings.Cut(address, "?")
	address, _, _ = strings.Cut(address, "#")
	scheme, rest, ok := strings.Cut(address, "://")
	if !ok {
		return address
	}
	host, path, hasPath := strings.Cut(rest, "/")
	host = host[strings.LastIndex(host, "@")+1:]
	if hasPath {
		host += "/" + path
	}
	return scheme + "://" + host
}

// addLeftOut names what was left out of the resolved file, of the BOMs that it imports, and of the
// packages in the graph where it would have been followed.
func (l limits) addLeftOut(c *client, g *resolve.Graph) {
	for _, e := range c.top.model.left {
		l.addEntry(e)
	}
	l.addImported(c.top, map[*reading]bool{})
	for _, node := range g.Nodes[1:] {
		read := c.reader.readings[c.reader.source.known(keyCoordinates(node.Version))]
		if read == nil || read == c.top || c.fromFileSystem(node.Version.Name) {
			continue
		}
		for _, e := range read.model.left {
			if e.followed {
				l.addEntry(e)
			}
		}
	}
}

// addImported names what was left out of the management of every BOM below a reading. A BOM's own
// declarations do not count: an import takes the management only.
func (l limits) addImported(from *reading, seen map[*reading]bool) {
	for _, bom := range from.imports {
		if seen[bom] {
			continue
		}
		seen[bom] = true
		for _, e := range bom.model.left {
			if e.kind == management || e.kind == bomImport {
				l.addEntry(e)
			}
		}
		l.addImported(bom, seen)
	}
}

// addEntry names an entry that was left out by the POM that holds it. Only what a file of the
// target holds is the project's own fault. An unset property in a public parent or BOM is not.
func (l limits) addEntry(e *entry) {
	kind := LimitRegistryDeclarationsNotRead
	if e.origin.inTarget() {
		kind = LimitDeclarationsNotRead
	}
	l.add(kind, fmt.Sprintf("%s: %s: %s", e.origin, e, e.reason))
}

// addManaged names the managed scopes and exclusions that Maven applies to packages that others
// bring in, and the library does not.
func (l limits) addManaged(c *client, g *resolve.Graph) {
	declared, reached := map[artifact]bool{}, map[artifact]bool{}
	for _, edge := range g.Edges {
		a := artifactOn(g.Nodes[edge.To].Version.Name, edge.Type)
		if edge.From == 0 {
			declared[a] = true
		} else {
			reached[a] = true
		}
	}
	for _, e := range c.top.managed.entries {
		a := artifactOf(e.dependency)
		if !reached[a] || declared[a] {
			continue
		}
		subject := c.top.model.pom.path + ": " + a.name + ": "
		if e.dependency.Scope != "" {
			l.add(LimitManagedNotApplied, subject+"scope")
		}
		if len(e.exclusions) > 0 {
			l.add(LimitManagedNotApplied, subject+"exclusions")
		}
	}
}
