package digest

import (
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// PnpmDeclarations are what a pnpm project's manifests and settings declare beside its lockfile.
type PnpmDeclarations struct {
	// Members maps a member directory ("" is the project root) to its peers by name; the value
	// is true when no other section of that manifest declares the name.
	Members map[string]map[string]bool
	// Incomplete is set when a manifest could not be read: every declaration may be a peer.
	Incomplete bool
	// Overrides maps an overridden package to the range the override forces, "" for an override
	// Audit does not model.
	Overrides map[string]string
}

// only reports a declaration that is, or may be, a peer and nothing else. pnpm locks such a peer
// as a dependency, but pnpm add does not edit it.
func (p *PnpmDeclarations) only(member, name string) bool {
	return p != nil && (p.Incomplete || p.Members[member][name])
}

// declares reports a name that is, or may be, a peer of the manifest, alone or beside another
// section.
func (p *PnpmDeclarations) declares(member, name string) bool {
	if p == nil {
		return false
	}
	_, peer := p.Members[member][name]
	return p.Incomplete || peer
}

// override is the version range an override forces on a package, and whether the package has an
// override at all. An override Audit does not model has no known range.
func (p *PnpmDeclarations) override(name string) (string, bool) {
	if p == nil {
		return "", false
	}
	selector, ok := p.Overrides[name]
	return selector, ok
}

// refreshMember is the refresh command of one set member. pnpm update moves every locked copy of
// the name, each to a release its effective range admits. So pnpm gets a command only when every
// copy is known to stay on its locked major, and none is held by a peer-only declaration, which
// pnpm 11 does not move.
func (b *projectBuilder) refreshMember(cc commandContext, m *row) ([]string, string) {
	if cc.tool == "pnpm" && (b.peerHeld(cc, m) || !b.staysOnMajor(cc, m.name)) {
		return nil, commandUnverified
	}
	return cc.refreshCommand([]string{m.name})
}

func (b *projectBuilder) peerHeld(cc commandContext, m *row) bool {
	for location := range m.locations {
		for _, e := range b.roots[location] {
			if cc.pnpm.only(memberDir(b.dir(), ManifestPath(b.dir(), e.manifest)), e.name) {
				return true
			}
		}
	}
	return false
}

// staysOnMajor reports whether every range that can move a locked copy of the package is known
// and admits no known release of a later major than the locked version. An override replaces the
// dependents' ranges. A peer range moves a copy only when no dependency provides that copy.
func (b *projectBuilder) staysOnMajor(cc commandContext, name string) bool {
	if b.graph == nil || b.policy.Match == nil || len(b.in.Packages[name].Releases) == 0 {
		return false
	}
	provided := map[string]bool{}
	for _, e := range b.graph.Edges {
		if e.Kind != "peer" {
			provided[e.To] = true
		}
	}
	forced, overridden := cc.pnpm.override(name)
	for _, e := range b.graph.Edges {
		node, locked := b.graph.Nodes[e.To]
		if !locked || node.Name != name || e.Kind == "peer" && provided[e.To] {
			continue
		}
		selector := b.edgeRange(e)
		if overridden {
			selector = forced
		}
		if b.admitsLaterMajor(name, node.Version, selector) {
			return false
		}
	}
	return true
}

// admitsLaterMajor reports whether a range admits, or may admit, a known release of a later
// major than the version. A range that is not known, such as a catalog entry, may admit it.
func (b *projectBuilder) admitsLaterMajor(name, version, selector string) bool {
	for release := range b.in.Packages[name].Releases {
		if !model.IsStableVersion(release) || b.compare(release, version) <= 0 || b.policy.ChangeSize(version, release) != changeMajor {
			continue
		}
		if admitted, supported := b.policy.Match(release, selector); selector == "" || !supported || admitted {
			return true
		}
	}
	return false
}

// edgeRange is the range of a dependency edge, "" when it is not known. A pnpm lockfile records
// none for a package's own dependencies, so it comes from the package's release.
func (b *projectBuilder) edgeRange(e facts.Edge) string {
	if e.Range != "" || e.From == "" {
		return e.Range
	}
	from := b.graph.Nodes[e.From]
	return b.in.Packages[from.Name].Releases[from.Version].Dependencies[e.Name]
}
