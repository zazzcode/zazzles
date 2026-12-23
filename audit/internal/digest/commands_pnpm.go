package digest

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
