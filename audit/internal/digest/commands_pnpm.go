package digest

import (
	"path"
	"regexp"
	"slices"
	"strings"
	"time"
)

// PNPMFacts is what a capture records about a pnpm project for its commands. A project without
// it, as one captured by an earlier build, gets no pnpm command.
type PNPMFacts struct {
	// Unproven lists the kinds of project configuration that the check with the real pnpm does
	// not cover. Empty means the configuration is plain.
	Unproven []string
	// Repeated maps a member directory ("" is the project root) to the names its manifest
	// declares in more than one dependency section.
	Repeated map[string][]string
	// MissingPeers names the optional peers of locked packages that are not installed.
	MissingPeers []string
	// WorkspaceRoot is set when the workspace file lists member patterns, so that pnpm asks for
	// -w to add a dependency to the root.
	WorkspaceRoot bool
	// Overrides holds the plain overrides, a package name to the range that replaces every
	// range for it. OpaqueOverrides names the packages another kind of override names.
	// OverridesUnknown is set when the overrides were not read or not read completely.
	Overrides        map[string]string
	OpaqueOverrides  []string
	OverridesUnknown bool
}

// A pnpm command is printed only for a form the rule below accepts (specification
// audit/25-first-run-gaps, slice 1). The rule lists what is proven and never what is dangerous,
// so a form it does not know has no command.
//
// A copy leaves a pnpm lockfile when nothing selects it any more, and pnpm selects a locked copy
// again whenever a range admits it. A row gets its commands when the capture shows that they
// rewrite every selector of the row's own copy and of every copy the row counts as cleared, and
// that they select nothing else anew:
//
//  1. Plain and settled project: the capture recorded the project's configuration and found
//     nothing outside what the check covers; the manifests, members, overrides and peers are
//     the lockfile's, so that an install today would change nothing; and every edge of the
//     lock graph is resolved.
//  2. Plain declarations: each declaration the row edits is one pnpm add or pnpm remove rewrites
//     and nothing else (plainDeclaration).
//  3. Only holder: without the edited declarations, the copies are unreachable (onlyHolder), and
//     the lockfile has no other copy of an installed package's name, which pnpm add would move
//     where its range admits the target.
//  4. Nothing selects them again: no release that the plan installs, the row's own target
//     first, selects one of the copies, directly, through a locked copy it would reuse, or
//     through a package it would install fresh (pnpmSelection).
//  5. Nothing else moves: the row's own target installs fresh only packages of which no other
//     copy is locked, and only releases old enough for the project's minimum release age.
//
// TestPNPMCommandsIntegration (build tag pmintegration) runs the accepted forms, and the forms
// each condition turns away, with the real pnpm 11 and 12.

// pnpmPlainRange is a declared range pnpm add itself writes: an exact version, or one with a
// caret or tilde.
var pnpmPlainRange = regexp.MustCompile(`^[~^]?(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

// pnpmClosureLimit bounds the releases a pnpmSelection follows before it gives up.
const pnpmClosureLimit = 2000

func (b *projectBuilder) pnpmFacts() *PNPMFacts {
	if b.index < len(b.in.Projects) {
		return b.in.Projects[b.index].PNPM
	}
	return nil
}

// pnpmProven reports whether the rule accepts a row's commands. edited are the declarations the
// commands rewrite, the row's own first; target is the release an install selects, "" for the
// removal of a declaration.
func (b *projectBuilder) pnpmProven(r *row, edited []*subject, target string) bool {
	install := target != ""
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
	if install {
		for name := range names {
			if _, plain := facts.Overrides[name]; plain || slices.Contains(facts.OpaqueOverrides, name) {
				return false
			}
		}
		// pnpm add moves another locked copy of the name where its range admits the target.
		for location, n := range b.graph.Nodes {
			if n.Name == own.name && location != own.location {
				return false
			}
		}
	}
	if !b.onlyHolder(own, held, manifests, install) {
		return false
	}
	if install {
		selection := b.newSelection(facts)
		if !selection.release(own.name, target, "") || selection.reaches(held) || selection.links(facts.MissingPeers) {
			return false
		}
		for name := range selection.fresh {
			for location, n := range b.graph.Nodes {
				if n.Name == name && !held[location] {
					return false
				}
			}
		}
	}
	return b.noLaterHolder(facts, r, held, manifests, install)
}

// plainDeclaration returns the lock graph's manifest of a declaration when it is one a command
// rewrites and nothing else: in one section pnpm add keeps, with a plain range, and in a folder a
// command names as one word.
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
	// A folder is one word for the shell, and has no "..", which --filter reads as "and its
	// dependencies" or "and its dependents".
	if member != "" && (!commandDir.MatchString(member) || strings.Contains(member, "..")) ||
		slices.Contains(facts.Repeated[member], s.name) {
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

// noLaterHolder is condition 4 for the other rows: no release another row installs selects a
// held copy. A peer of that release on the row's own package is accepted for an install when
// every manifest that reaches the other row's copy is edited, as in onlyHolder. Release
// metadata that is not known fails the condition.
func (b *projectBuilder) noLaterHolder(facts *PNPMFacts, r *row, held map[string]bool, manifests map[string]bool, install bool) bool {
	var reached map[string]map[string]bool
	for _, p := range b.plannedReleases(r) {
		selection := b.newSelection(facts)
		peer := ""
		if install {
			peer = r.subject.name
		}
		if !selection.release(p.name, p.version, peer) || selection.reaches(held) {
			return false
		}
		// A missing optional peer that the other row's release installs gets linked by whichever
		// command runs after it.
		if selection.links(facts.MissingPeers) || slices.Contains(facts.MissingPeers, p.name) {
			return false
		}
		if !selection.peerSkipped {
			continue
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
	return true
}

// pnpmSelection collects what installing a release selects, as far as the capture shows it. A
// requirement that a locked copy satisfies selects that copy, and with it everything the lock
// graph reaches from it. Any other requirement installs a release fresh: every known release
// the range admits is followed, since which one pnpm takes is not known here.
type pnpmSelection struct {
	b     *projectBuilder
	facts *PNPMFacts
	// reached holds the locked locations selected, fresh the names installed fresh.
	reached, fresh map[string]bool
	seen           map[string]bool
	next           map[string][]string
	// peerSkipped is set when the release itself has the skipped package as a peer.
	peerSkipped bool
}

func (b *projectBuilder) newSelection(facts *PNPMFacts) *pnpmSelection {
	c := &pnpmSelection{b: b, facts: facts, reached: map[string]bool{}, fresh: map[string]bool{}, seen: map[string]bool{}, next: map[string][]string{}}
	for _, e := range b.graph.Edges {
		if e.From != "" {
			c.next[e.From] = append(c.next[e.From], e.To)
		}
	}
	return c
}

// reaches reports whether the selection includes a held location.
func (c *pnpmSelection) reaches(held map[string]bool) bool {
	for location := range held {
		if c.reached[location] {
			return true
		}
	}
	return false
}

// links reports whether the selection installs a package that a locked package has as a
// missing optional peer.
func (c *pnpmSelection) links(missing []string) bool {
	return slices.ContainsFunc(missing, func(name string) bool { return c.fresh[name] })
}

// release adds what a release requires. skipPeer names a package whose peer requirement of this
// release itself is noted and not followed. It returns false when something is not known: the
// metadata of the release or of a package it would install fresh, a range, or an override.
func (c *pnpmSelection) release(name, version, skipPeer string) bool {
	key := name + "@" + version
	if c.seen[key] {
		return true
	}
	c.seen[key] = true
	release, ok := c.b.in.Packages[name].Releases[version]
	if !ok || !release.RequirementsKnown || len(c.seen) > pnpmClosureLimit || c.b.policy.Match == nil {
		return false
	}
	for i, required := range []map[string]string{release.Dependencies, release.OptionalDependencies, release.PeerDependencies} {
		for requiredName, selector := range required {
			if i == 2 && requiredName == skipPeer {
				c.peerSkipped = true
				continue
			}
			if !c.require(requiredName, selector) {
				return false
			}
		}
	}
	return true
}

// require adds what one requirement selects.
func (c *pnpmSelection) require(name, selector string) bool {
	if slices.Contains(c.facts.OpaqueOverrides, name) || c.facts.OverridesUnknown {
		return false
	}
	if override, ok := c.facts.Overrides[name]; ok {
		selector = override
	}
	locked := false
	for location, n := range c.b.graph.Nodes {
		if n.Name != name {
			continue
		}
		matches, supported := c.b.policy.Match(n.Version, selector)
		if !supported {
			return false
		}
		if matches {
			locked = true
			c.reach(location)
		}
	}
	if locked {
		return true
	}
	// Which release would be installed fresh is known only from a complete release list.
	pkg := c.b.in.Packages[name]
	if !pkg.Complete {
		return false
	}
	c.fresh[name] = true
	found := false
	for candidate, release := range pkg.Releases {
		if matches, supported := c.b.policy.Match(candidate, selector); supported && matches {
			found = true
			if !c.b.oldEnough(release) || !c.release(name, candidate, "") {
				return false
			}
		}
	}
	return found
}

// reach adds a locked location and everything the lock graph reaches from it.
func (c *pnpmSelection) reach(location string) {
	pending := []string{location}
	for len(pending) > 0 {
		at := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		if !c.reached[at] {
			c.reached[at] = true
			pending = append(pending, c.next[at]...)
		}
	}
}

// oldEnough reports whether a release was published at least the project's declared minimum
// release age before the assessment. pnpm refuses a younger release, or writes an exception for
// it into pnpm-workspace.yaml. A policy or a publish time that is not known fails.
func (b *projectBuilder) oldEnough(release ReleaseFacts) bool {
	policy := b.project.ReleaseAgePolicy
	if policy == nil {
		return false
	}
	minutes := 0
	switch {
	case policy.Declared.Minutes != nil:
		minutes = *policy.Declared.Minutes
	case policy.Declared.State != "none" && policy.Declared.State != "disabled":
		return false
	}
	if minutes == 0 {
		return true
	}
	published, err := time.Parse(time.RFC3339, release.Published)
	assessed, assessedErr := time.Parse(time.RFC3339, b.in.Findings.GeneratedAt)
	return err == nil && assessedErr == nil && assessed.Sub(published) >= time.Duration(minutes)*time.Minute
}
