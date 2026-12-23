package digest

import (
	"path"
	"regexp"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// PNPMFacts is what a capture records about a pnpm project for its commands. A project without
// it, as one captured by an earlier build, gets no pnpm command.
type PNPMFacts struct {
	// Unproven lists the kinds of project configuration that the check with the real pnpm does
	// not cover. Empty means the configuration is plain.
	Unproven []string
	// Peers maps a member directory ("" is the project root) to the names its manifest lists as
	// peers.
	Peers map[string][]string
	// Overridden holds the package names an override names. OverridesUnknown is set when the
	// overrides were not read or not read completely.
	Overridden       []string
	OverridesUnknown bool
}

// A pnpm command is printed only for a form the rule below accepts (specification
// audit/25-first-run-gaps, slice 1). The rule lists what is proven and never what is dangerous,
// so a form it does not know has no command.
//
// A copy leaves a pnpm lockfile when nothing selects it any more. A row gets its commands when
// the capture shows that they rewrite every selector of the row's own copy and of every copy the
// row counts as cleared:
//
//  1. Plain project: the capture recorded the project's configuration and found nothing outside
//     what the check covers, and every edge of the lock graph is resolved.
//  2. Plain declarations: each declaration the row edits is one pnpm add or pnpm remove rewrites
//     and nothing else (plainDeclaration).
//  3. Only holder: without the edited declarations, the copies are unreachable (onlyHolder).
//  4. No later holder: no release another row installs can come to select them (noLaterHolder).
//
// TestPNPMCommandsIntegration (build tag pmintegration) runs the accepted forms, and the forms
// each condition turns away, with the real pnpm 11 and 12.

// pnpmPlainRange is a declared range pnpm add itself writes: an exact version, or one with a
// caret or tilde.
var pnpmPlainRange = regexp.MustCompile(`^[~^]?(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

// pnpmClosureLimit bounds the releases noLaterHolder follows before it gives up.
const pnpmClosureLimit = 2000

func (b *projectBuilder) pnpmFacts() *PNPMFacts {
	if b.index < len(b.in.Projects) {
		return b.in.Projects[b.index].PNPM
	}
	return nil
}

// pnpmProven reports whether the rule accepts a row's commands. edited are the declarations the
// commands rewrite, the row's own first; install is false for the removal of a declaration.
func (b *projectBuilder) pnpmProven(r *row, edited []*subject, install bool) bool {
	facts := b.pnpmFacts()
	if facts == nil || len(facts.Unproven) > 0 || b.graph == nil || install && facts.OverridesUnknown {
		return false
	}
	for _, e := range b.graph.Edges {
		if e.To == "" || e.Reason != "" || e.ExcludedBy != "" {
			return false
		}
	}
	manifests := map[string]bool{}
	for _, s := range edited {
		manifest, ok := b.plainDeclaration(facts, s)
		if !ok {
			return false
		}
		manifests[manifest] = true
	}
	own := r.subject
	held := map[string]bool{}
	if install {
		held[own.location] = true
	}
	for _, c := range r.claimed {
		held[c.c.Location] = true
	}
	for location := range r.clearSet {
		held[location] = true
	}
	names := map[string]bool{own.name: true}
	for location := range held {
		n, ok := b.graph.Nodes[location]
		if !ok || n.Name == "" {
			return false
		}
		names[n.Name] = true
	}
	if install && slices.ContainsFunc(facts.Overridden, func(name string) bool { return names[name] }) {
		return false
	}
	return b.onlyHolder(own, held, manifests, install) && b.noLaterHolder(r, names, manifests, install)
}

// plainDeclaration returns the lock graph's manifest of a declaration when it is one a command
// rewrites and nothing else: in a section pnpm add keeps, with a plain range, not also a peer of
// its manifest, and in a folder a command names as one word.
func (b *projectBuilder) plainDeclaration(facts *PNPMFacts, s *subject) (string, bool) {
	if s == nil || s.opaque != nil || !validName(s.name) || !pnpmPlainRange.MatchString(s.declared) {
		return "", false
	}
	switch s.section {
	case "dependencies", "devDependencies", "optionalDependencies":
	default:
		return "", false
	}
	member := memberDir(b.dir(), s.manifest)
	if member != "" && !commandDir.MatchString(member) || slices.Contains(facts.Peers[member], s.name) {
		return "", false
	}
	// The declaration is one root edge of the lock graph, in one section.
	manifest, found := "", 0
	for _, root := range b.roots[s.location] {
		if root.name == s.name && ManifestPath(b.dir(), root.manifest) == s.manifest {
			manifest, found = root.manifest, found+1
		}
	}
	return manifest, found == 1
}

// declares reports an edge that is one of the edited declarations of a name: the manifest's own
// edge, or the same declaration seen from a member that links the manifest's member.
func declares(e edgeView, name string, manifests map[string]bool) bool {
	return e.name == name && (e.from == "" && manifests[e.manifest] || e.member != "" && manifests[path.Join(e.member, "package.json")])
}

// edgeView is what the holder conditions read of a lock graph edge: member is the workspace
// member an edge leaves when it leaves a linked member.
type edgeView struct{ from, to, manifest, name, kind, member string }

func (b *projectBuilder) edgeViews() []edgeView {
	out := make([]edgeView, 0, len(b.graph.Edges))
	for _, e := range b.graph.Edges {
		out = append(out, edgeView{from: e.From, to: e.To, manifest: e.Manifest, name: e.Name, kind: e.Kind, member: b.graph.Nodes[e.From].Member})
	}
	return out
}

// reachedFrom lists, per location, the manifests whose declarations reach it.
func reachedFrom(edges []edgeView) map[string]map[string]bool {
	next := map[string][]string{}
	var manifests []string
	for _, e := range edges {
		if e.from == "" {
			manifests = appendUnique(manifests, e.manifest)
			continue
		}
		next[e.from] = append(next[e.from], e.to)
	}
	out := map[string]map[string]bool{}
	for _, manifest := range manifests {
		var pending []string
		for _, e := range edges {
			if e.from == "" && e.manifest == manifest {
				pending = append(pending, e.to)
			}
		}
		for len(pending) > 0 {
			at := pending[len(pending)-1]
			pending = pending[:len(pending)-1]
			if out[at] == nil {
				out[at] = map[string]bool{}
			}
			if out[at][manifest] {
				continue
			}
			out[at][manifest] = true
			pending = append(pending, next[at]...)
		}
	}
	return out
}

// within reports whether every manifest that reaches a location is an edited one.
func within(reached map[string]bool, manifests map[string]bool) bool {
	for manifest := range reached {
		if !manifests[manifest] {
			return false
		}
	}
	return len(reached) > 0
}

// onlyHolder is condition 3: with the edited declarations taken out of the lock graph, no held
// copy is reachable. For an install, a peer edge onto the own copy is taken out too when every
// manifest that reaches the peer's owner is edited: such a peer follows the declaration.
func (b *projectBuilder) onlyHolder(own *subject, held map[string]bool, manifests map[string]bool, install bool) bool {
	edges := b.edgeViews()
	reached := reachedFrom(edges)
	next := map[string][]string{}
	var pending []string
	for _, e := range edges {
		switch {
		case declares(e, own.name, manifests) && e.to == own.location:
		case install && e.kind == "peer" && e.to == own.location && within(reached[e.from], manifests):
		case e.from == "":
			pending = append(pending, e.to)
		default:
			next[e.from] = append(next[e.from], e.to)
		}
	}
	seen := map[string]bool{}
	for len(pending) > 0 {
		at := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		if held[at] {
			return false
		}
		if !seen[at] {
			seen[at] = true
			pending = append(pending, next[at]...)
		}
	}
	return true
}

// plannedRelease is a release another row installs and the locations it replaces.
type plannedRelease struct {
	name, version string
	locations     []string
}

// plannedReleases lists the releases the rows other than r install: a dependency's own target,
// a removal's fallback target and each move of a set member.
func (b *projectBuilder) plannedReleases(r *row) []plannedRelease {
	var out []plannedRelease
	for _, d := range b.deps {
		if d == r {
			continue
		}
		if d.own != nil {
			out = append(out, plannedRelease{d.subject.name, d.own.target, []string{d.subject.location}})
		}
		if d.fallback != nil && d.fallback.own != nil {
			out = append(out, plannedRelease{d.subject.name, d.fallback.own.target, []string{d.subject.location}})
		}
	}
	for _, p := range b.packages {
		for location, mv := range p.moves {
			out = append(out, plannedRelease{p.name, mv.to, []string{location}})
		}
	}
	return out
}

// noLaterHolder is condition 4: no release another row installs can come to select one of the
// named packages, directly or through a package it would install fresh. A peer on the row's own
// package is accepted for an install when every manifest that reaches the other row's copy is
// edited, as in onlyHolder. Release metadata that is not known fails the condition.
func (b *projectBuilder) noLaterHolder(r *row, names map[string]bool, manifests map[string]bool, install bool) bool {
	planned := b.plannedReleases(r)
	if len(planned) == 0 {
		return true
	}
	var reached map[string]map[string]bool
	for _, p := range planned {
		c := requirementClosure{b: b, depends: map[string]bool{}, peers: map[string]bool{}, seen: map[string]bool{}}
		if !c.follow(p.name, p.version) {
			return false
		}
		for name := range names {
			if c.depends[name] {
				return false
			}
			if !c.peers[name] {
				continue
			}
			if !install || name != r.subject.name {
				return false
			}
			if reached == nil {
				reached = reachedFrom(b.edgeViews())
			}
			for _, location := range p.locations {
				if !within(reached[location], manifests) {
					return false
				}
			}
		}
	}
	return true
}

// requirementClosure collects the package names a release requires: its own, and those of every
// release it would install fresh. A requirement a locked version satisfies is met by that copy,
// whose own requirements are already edges of the lock graph.
type requirementClosure struct {
	b              *projectBuilder
	depends, peers map[string]bool
	seen           map[string]bool
}

// follow adds a release's requirements. It returns false when the metadata of the release, or
// of a package it would install fresh, is not known.
func (c *requirementClosure) follow(name, version string) bool {
	key := name + "@" + version
	if c.seen[key] {
		return true
	}
	c.seen[key] = true
	release, ok := c.b.in.Packages[name].Releases[version]
	if !ok || !release.RequirementsKnown || len(c.seen) > pnpmClosureLimit || c.b.policy.Match == nil {
		return false
	}
	for _, group := range []struct {
		into     map[string]bool
		required map[string]string
	}{{c.depends, release.Dependencies}, {c.depends, release.OptionalDependencies}, {c.peers, release.PeerDependencies}} {
		for required, selector := range group.required {
			group.into[required] = true
			if c.locked(required, selector) {
				continue
			}
			// Which release would be installed fresh is known only from a complete release list.
			if !c.b.in.Packages[required].Complete {
				return false
			}
			fresh := false
			for candidate := range c.b.in.Packages[required].Releases {
				if matches, supported := c.b.policy.Match(candidate, selector); supported && matches {
					fresh = true
					if !c.follow(required, candidate) {
						return false
					}
				}
			}
			if !fresh {
				return false
			}
		}
	}
	return true
}

// locked reports whether a locked version of a package satisfies a selector.
func (c *requirementClosure) locked(name, selector string) bool {
	for _, n := range c.b.graph.Nodes {
		if n.Name != name || !model.IsVersion(n.Version) {
			continue
		}
		if matches, supported := c.b.policy.Match(n.Version, selector); supported && matches {
			return true
		}
	}
	return false
}
