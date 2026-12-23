package digest

import "github.com/zazzcode/zazzles/audit/internal/model"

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
// does not move a copy that a peer-only declaration holds. pnpm 12 moves each dependent to the
// highest release its own range admits, so a range that admits a later major than the row's
// target would cross that major.
func (b *projectBuilder) refreshMember(cc commandContext, m *row) ([]string, string) {
	if cc.tool == "pnpm" {
		for location := range m.locations {
			if b.peerHeld(cc, location) || b.crossesMajor(m, location) {
				return nil, commandUnverified
			}
		}
	}
	return cc.refreshCommand([]string{m.name})
}

func (b *projectBuilder) peerHeld(cc commandContext, location string) bool {
	for _, e := range b.roots[location] {
		if cc.peers.only(memberDir(b.dir(), ManifestPath(b.dir(), e.manifest)), e.name) {
			return true
		}
	}
	return false
}

func (b *projectBuilder) crossesMajor(m *row, location string) bool {
	target := m.moves[location].to
	if target == "" || b.graph == nil || b.policy.Match == nil {
		return false
	}
	for _, e := range b.graph.Edges {
		if e.To != location || e.Range == "" {
			continue
		}
		for version := range b.in.Packages[m.name].Releases {
			if !model.IsStableVersion(version) || b.compare(version, target) <= 0 || b.policy.ChangeSize(target, version) != changeMajor {
				continue
			}
			if admitted, supported := b.policy.Match(version, e.Range); supported && admitted {
				return true
			}
		}
	}
	return false
}
