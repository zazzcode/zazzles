package maven

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strings"

	"deps.dev/util/maven"
	"deps.dev/util/resolve"
	"deps.dev/util/resolve/dep"
)

// artifact is what Maven settles a version and a scope for: a package with its classifier and its
// type. A library's normal JAR and its test JAR are two artifacts of one package.
type artifact struct{ name, classifier, kind string }

func artifactOf(d maven.Dependency) artifact {
	return artifact{d.Name(), string(d.Classifier), string(d.Key().Type)}
}

// artifactOn returns the artifact of a package that an edge of the library's graph names.
func artifactOn(name string, edge dep.Type) artifact {
	a := artifact{name: name, kind: "jar"}
	if classifier, ok := edge.GetAttr(dep.MavenClassifier); ok {
		a.classifier = classifier
	}
	if kind, ok := edge.GetAttr(dep.MavenArtifactType); ok {
		a.kind = kind
	}
	return a
}

// relocation is an artifact of the graph whose own document moves it to other coordinates.
type relocation struct {
	artifact artifact
	from, to coordinates
}

// client answers the library's questions about packages: from the files of the project and from
// the registry, through the one reader. Each round of relocations uses a client of its own.
type client struct {
	reader *reader
	root   resolve.VersionKey
	top    *reading
	// rounds are the relocations that earlier resolutions found, in their order.
	rounds [][]relocation
	// missing names, for a package, the document that the registry does not hold.
	missing map[resolve.VersionKey]coordinates
	// system and other say how the requirements that were read so far declare a package.
	system, other map[string]bool
}

func newClient(r *reader, c coordinates, top *reading, rounds [][]relocation) *client {
	return &client{reader: r, root: versionKey(c), top: top, rounds: rounds,
		missing: map[resolve.VersionKey]coordinates{}, system: map[string]bool{}, other: map[string]bool{}}
}

func versionKey(c coordinates) resolve.VersionKey {
	return resolve.VersionKey{PackageKey: resolve.PackageKey{System: resolve.Maven, Name: c.name()},
		VersionType: resolve.Concrete, Version: c.version}
}

func keyCoordinates(key resolve.VersionKey) coordinates {
	group, name, _ := strings.Cut(key.Name, ":")
	return coordinates{group, name, key.Version}
}

// Version implements resolve.Client. It accepts every version: Requirements finds out whether the
// package is held, and a package at a known version stays in the graph when it is not.
func (c *client) Version(_ context.Context, key resolve.VersionKey) (resolve.Version, error) {
	return resolve.Version{VersionKey: key}, nil
}

// Versions implements resolve.Client. The library asks it for a range only.
func (c *client) Versions(ctx context.Context, key resolve.PackageKey) ([]resolve.Version, error) {
	texts, err := c.reader.source.versions(ctx, key.Name)
	if err != nil {
		return nil, err
	}
	versions := make([]resolve.Version, len(texts))
	for i, text := range texts {
		versions[i].VersionKey = resolve.VersionKey{PackageKey: key, VersionType: resolve.Concrete, Version: text}
	}
	return versions, nil
}

// MatchingVersions implements resolve.Client.
func (c *client) MatchingVersions(ctx context.Context, key resolve.VersionKey) ([]resolve.Version, error) {
	versions, err := c.Versions(ctx, key.PackageKey)
	if err != nil {
		return nil, err
	}
	return resolve.MatchRequirement(key, versions), nil
}

// Requirements implements resolve.Client.
func (c *client) Requirements(ctx context.Context, key resolve.VersionKey) ([]resolve.RequirementVersion, error) {
	if key == c.root {
		return slices.Concat(c.requirements(c.top, true), c.managed()), nil
	}
	if c.fromFileSystem(key.Name) {
		return nil, nil
	}
	read, err := c.packageReading(ctx, key)
	if err != nil || read == nil {
		return nil, err
	}
	return c.requirements(read, false), nil
}

// fromFileSystem reports whether every requirement on a package has the scope system. Maven takes
// the file that such a declaration names, so the registry is not asked for it.
func (c *client) fromFileSystem(name string) bool { return c.system[name] && !c.other[name] }

// packageReading reads a package. It returns nil, and remembers the document, when the package's
// own POM, or a parent or an import of it, is not held.
func (c *client) packageReading(ctx context.Context, key resolve.VersionKey) (*reading, error) {
	p, err := c.reader.source.at(ctx, keyCoordinates(key))
	var read *reading
	if err == nil {
		read, err = c.reader.read(ctx, p)
	}
	var absent *notHeld
	if errors.As(err, &absent) {
		c.missing[key] = absent.coordinates
		return nil, nil
	}
	return read, err
}

func (c *client) requirements(read *reading, top bool) []resolve.RequirementVersion {
	var result []resolve.RequirementVersion
	for _, d := range read.requirements {
		d = c.moved(d)
		if top || followed(d) {
			if d.Scope == "system" {
				c.system[d.Name()] = true
			} else {
				c.other[d.Name()] = true
			}
		}
		result = append(result, requirement(d, ""))
	}
	return result
}

// managed returns the management of the resolved file. The library applies its versions to the
// packages that others bring in.
func (c *client) managed() []resolve.RequirementVersion {
	var result []resolve.RequirementVersion
	for _, e := range c.top.managed.entries {
		if unreadableVersion(string(e.dependency.Version)) == "" {
			result = append(result, requirement(c.movedVersion(e.dependency), "management"))
		}
	}
	return result
}

func requirement(d maven.Dependency, origin string) resolve.RequirementVersion {
	return resolve.RequirementVersion{
		VersionKey: resolve.VersionKey{PackageKey: resolve.PackageKey{System: resolve.Maven, Name: d.Name()},
			VersionType: resolve.Requirement, Version: string(d.Version)},
		Type: resolve.MavenDepType(d, origin),
	}
}

// moved puts the new coordinates of relocated packages into a requirement.
func (c *client) moved(d maven.Dependency) maven.Dependency {
	for _, round := range c.rounds {
		d.Exclusions = movedExclusions(d.Exclusions, round)
		for _, r := range round {
			if artifactOf(d) == r.artifact {
				d.GroupID, d.ArtifactID, d.Version = maven.String(r.to.group), maven.String(r.to.artifact), maven.String(r.to.version)
				break
			}
		}
	}
	return d
}

// movedVersion applies a relocation that changes the version only to management. Management would
// otherwise select the relocated version again.
func (c *client) movedVersion(d maven.Dependency) maven.Dependency {
	for _, round := range c.rounds {
		for _, r := range round {
			if artifactOf(d) == r.artifact && r.to.name() == r.from.name() {
				d.Version = maven.String(r.to.version)
			}
		}
	}
	return d
}

// movedExclusions lets an exclusion of the old coordinates hold for the new ones. Maven compares
// an exclusion with a dependency before it follows the relocation.
func movedExclusions(exclusions []maven.Exclusion, round []relocation) []maven.Exclusion {
	result := slices.Clip(exclusions)
	for _, r := range round {
		if excluded(exclusions, r.from) && !excluded(exclusions, r.to) {
			result = append(result, maven.Exclusion{GroupID: maven.String(r.to.group), ArtifactID: maven.String(r.to.artifact)})
		}
	}
	return result
}

func excluded(exclusions []maven.Exclusion, c coordinates) bool {
	return slices.ContainsFunc(exclusions, func(x maven.Exclusion) bool {
		return (x.GroupID == "*" || string(x.GroupID) == c.group) && (x.ArtifactID == "*" || string(x.ArtifactID) == c.artifact)
	})
}

// relocations looks up every package of a graph and returns those that their own document moves.
func (c *client) relocations(ctx context.Context, g *resolve.Graph) ([]relocation, error) {
	var found []relocation
	seen := map[artifact]bool{}
	for _, edge := range g.Edges {
		key := g.Nodes[edge.To].Version
		a := artifactOn(key.Name, edge.Type)
		if edge.To == 0 || seen[a] || c.fromFileSystem(key.Name) {
			continue
		}
		seen[a] = true
		to, moved, err := c.relocationOf(ctx, key)
		if err != nil {
			return nil, err
		}
		if moved {
			found = append(found, relocation{artifact: a, from: keyCoordinates(key), to: to})
		}
	}
	return found, nil
}

// relocationOf returns the new coordinates of a package. What a relocation does not name stays.
func (c *client) relocationOf(ctx context.Context, key resolve.VersionKey) (coordinates, bool, error) {
	from := keyCoordinates(key)
	read, err := c.packageReading(ctx, key)
	if err != nil || read == nil {
		return from, false, err
	}
	named := read.model.pom.project.DistributionManagement.Relocation
	to := coordinates{
		group:    cmp.Or(read.model.text(string(named.GroupID)), from.group),
		artifact: cmp.Or(read.model.text(string(named.ArtifactID)), from.artifact),
		version:  cmp.Or(read.model.text(string(named.Version)), from.version),
	}
	return to, to != from, nil
}
