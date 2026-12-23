package digest

import (
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// PeerDeclarations are the peerDependencies of a pnpm project's manifests.
type PeerDeclarations struct {
	// Members maps a member directory ("" is the project root) to its peers by name; the value
	// is true when no other section of that manifest declares the name.
	Members map[string]map[string]bool
	// Incomplete is set when a manifest could not be read: every declaration may be a peer.
	Incomplete bool
}

// only reports a declaration that is, or may be, a peer and nothing else. pnpm locks such a peer
// as a dependency, but pnpm add does not edit it.
func (p *PeerDeclarations) only(member, name string) bool {
	return p != nil && (p.Incomplete || p.Members[member][name])
}

// declares reports a name that is, or may be, a peer of the manifest, alone or beside another
// section.
func (p *PeerDeclarations) declares(member, name string) bool {
	if p == nil {
		return false
	}
	_, peer := p.Members[member][name]
	return p.Incomplete || peer
}

// refreshMember is the refresh command of one set member. pnpm gives none in two cases. pnpm 11
// does not move a copy that a peer-only declaration holds. And pnpm update moves every locked
// copy of the name, each dependent to a release its own range admits, so a range that admits a
// later major would take that copy across it.
func (b *projectBuilder) refreshMember(cc commandContext, m *row) ([]string, string) {
	if cc.tool == "pnpm" && (b.peerHeld(cc, m) || b.crossesMajor(m)) {
		return nil, commandUnverified
	}
	return cc.refreshCommand([]string{m.name})
}

func (b *projectBuilder) peerHeld(cc commandContext, m *row) bool {
	for location := range m.locations {
		for _, e := range b.roots[location] {
			if cc.peers.only(memberDir(b.dir(), ManifestPath(b.dir(), e.manifest)), e.name) {
				return true
			}
		}
	}
	return false
}

// crossesMajor reports whether a range on any locked copy of the member's name admits, or may
// admit, a known release of a later major than that copy has after the row's move. A range that
// is not known, such as a catalog entry, may admit it.
func (b *projectBuilder) crossesMajor(m *row) bool {
	if b.graph == nil || b.policy.Match == nil {
		return false
	}
	for _, e := range b.graph.Edges {
		node, locked := b.graph.Nodes[e.To]
		if e.To == "" || !locked || node.Name != m.name {
			continue
		}
		after := node.Version
		if mv, moved := m.moves[e.To]; moved {
			after = mv.to
		}
		selector := b.edgeRange(e)
		for version := range b.in.Packages[m.name].Releases {
			if !model.IsStableVersion(version) || b.compare(version, after) <= 0 || b.policy.ChangeSize(after, version) != changeMajor {
				continue
			}
			if admitted, supported := b.policy.Match(version, selector); selector == "" || !supported || admitted {
				return true
			}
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
