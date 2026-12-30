package cli

import (
	"maps"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// TestPeersComeFromTheSavedReleases: a release that the run saved answers, with what it needs and without the peers that it
// marks as optional. Any other one is not known, and never read as a release without peers.
func TestPeersComeFromTheSavedReleases(t *testing.T) {
	releases := func(r freshness.CandidateRelease) freshness.CandidatePackage {
		return freshness.CandidatePackage{Releases: map[string]freshness.CandidateRelease{"2.0.0": r}}
	}
	saved := &freshness.CandidateSnapshot{
		Packages: map[string]freshness.CandidatePackage{
			"mast": releases(freshness.CandidateRelease{PeerDependencies: map[string]string{"keel": "^3", "flag": "*"}, OptionalPeers: []string{"flag"}}),
			"rope": releases(freshness.CandidateRelease{PeerDependencies: map[string]string{}}),
			"sail": releases(freshness.CandidateRelease{}),
			"hook": releases(freshness.CandidateRelease{OmittedFields: []string{"peer_dependencies"}}),
		},
		Registries: map[string]freshness.CandidatePackage{
			freshness.CandidateKey("composer", "dock/tar"): releases(freshness.CandidateRelease{}),
		},
	}
	npm, php := model.EcosystemNPM, "php" // a project names this one otherwise than its packages do
	for _, c := range []struct {
		why, ecosystem, name, version string
		want                          map[string]string
		known                         bool
	}{
		{"one needed and one optional peer", npm, "mast", "2.0.0", map[string]string{"keel": "^3"}, true},
		{"a release that needs none", npm, "rope", "2.0.0", map[string]string{}, true},
		{"a manifest that omits the field", npm, "hook", "2.0.0", map[string]string{}, true},
		{"a release whose peers were not read", npm, "sail", "2.0.0", nil, false},
		{"a version that was not saved", npm, "mast", "1.0.0", nil, false},
		{"a package that was not saved", npm, "oar", "2.0.0", nil, false},
		{"a registry without peers", php, "dock/tar", "2.0.0", map[string]string{}, true},
	} {
		p := &planProject{Ecosystem: c.ecosystem}
		ask := p.asked(saved)
		for range 2 { // the second answer is the kept one
			if got, known := ask(c.name, c.version); known != c.known || !maps.Equal(got, c.want) {
				t.Errorf("%s: %v, known %v", c.why, got, known)
			}
		}
		if kept, asked := p.Peers[c.name+"@"+c.version]; !asked || (kept != nil) != c.known {
			t.Errorf("%s: the evidence has %v", c.why, p.Peers)
		}
	}
	if len(saved.Packages["mast"].Releases["2.0.0"].PeerDependencies) != 2 {
		t.Error("a question changed the saved release")
	}
	if (&planProject{}).asked(nil) != nil {
		t.Error("a run without saved releases has answers")
	}
}

// TestTheEvidenceHasThePeers: the digest of the facts covers each answer, so a plan cannot rest on one that nobody can check.
func TestTheEvidenceHasThePeers(t *testing.T) {
	p := planProject{Peers: map[string]map[string]string{"mast@2.0.0": {"keel": "^3"}, "oar@2.0.0": nil}}
	encoded, err := compactJSON(p)
	if err != nil {
		t.Fatal(err)
	}
	if want := `"peers":{"mast@2.0.0":{"keel":"^3"},"oar@2.0.0":null}`; !strings.Contains(string(encoded), want) {
		t.Errorf("the evidence lacks %s: %s", want, encoded)
	}
}
