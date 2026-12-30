package cli

import (
	"cmp"

	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/plansteps"
)

// planPeers reads the saved releases of the bundle, nil when the run saved none.
func (q *queryBundle) planPeers() (*freshness.CandidateSnapshot, error) {
	ref := q.m.CandidateInputs
	if !q.hasRun || ref == nil {
		return nil, nil
	}
	if q.releases != nil {
		return q.releases, nil
	}
	data, err := q.load(ref.Path, ref.SHA256, candidateInputLimit)
	if err != nil {
		return nil, err
	}
	snapshot, err := decodeCandidateInputs(ref.Path, data)
	if err != nil {
		return nil, bundleFailure("invalid", entry{"file", ref.Path}, entry{"message", err.Error()})
	}
	q.releases = &snapshot
	return q.releases, nil
}

// asked answers what the saved releases say about their peers, and keeps each answer as evidence.
func (p *planProject) asked(saved *freshness.CandidateSnapshot) plansteps.PeersOf {
	if saved == nil {
		return nil
	}
	ecosystem := cmp.Or(model.EcosystemOf(p.Ecosystem).GraphName, p.Ecosystem)
	p.Peers = map[string]map[string]string{}
	return func(name, version string) (map[string]string, bool) {
		key := name + "@" + version
		if peers, asked := p.Peers[key]; asked {
			return peers, peers != nil
		}
		p.Peers[key] = releasePeers(saved, ecosystem, name, version)
		return p.Peers[key], p.Peers[key] != nil
	}
}

// releasePeers gives the peers that a saved release names, also the ones that it marks as optional: a step asks
// only about packages that are installed, and for those the range holds in the same way. It is nil when nobody
// knows them.
func releasePeers(saved *freshness.CandidateSnapshot, ecosystem, name, version string) map[string]string {
	pkg, _ := saved.Package(ecosystem, name)
	release, held := pkg.Releases[version]
	if !held {
		return nil
	}
	peers := knownSelectors(release, "peer_dependencies", release.PeerDependencies)
	if _, foreign := saved.Registries[freshness.CandidateKey(ecosystem, name)]; peers == nil && foreign {
		return map[string]string{} // These registries have no such field, and the reader refuses one there.
	}
	return peers
}
