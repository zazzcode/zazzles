package cli

import (
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/publisher"
	"github.com/zazzcode/zazzles/audit/internal/sbom"
)

const unknownEcosystem = "zz-unknown"

// An ecosystem without its own rule must not get another one's answer.
func TestUnknownEcosystemIsRefused(t *testing.T) {
	t.Run("version policy", func(t *testing.T) {
		if policy := versionPolicy(unknownEcosystem); policy.NPM || policy.Match != nil || policy.Compare != nil || policy.Valid != nil {
			t.Error("an unknown ecosystem got a version policy")
		}
		for _, ecosystem := range []string{"npm", "pnpm", "yarn", ""} {
			if policy := versionPolicy(ecosystem); !policy.NPM || !policy.Valid("1.2.3") {
				t.Errorf("%q lost npm's policy", ecosystem)
			}
		}
		for _, ecosystem := range []string{"python", "php"} {
			if policy := versionPolicy(ecosystem); policy.NPM || !policy.Valid("1.2.3") {
				t.Errorf("%q lost its policy", ecosystem)
			}
		}
	})
	t.Run("callers of the policy", func(t *testing.T) {
		library := model.Library{Name: "left", Version: "1.0.0", Fix: model.Fix{Package: "left", Target: "2.0.0", Available: true, Unresolved: []string{"GHSA-1"}},
			Advisories: []model.Advisory{{IDs: []string{"GHSA-1"}, Affected: "<2.0.0"}}}
		f := model.Findings{Projects: []model.Project{{Dir: ".", Ecosystem: unknownEcosystem, Libraries: []model.Library{library}}}}
		settleLastAffected(&f)
		if fix := f.Projects[0].Libraries[0].Fix; len(fix.Unresolved) != 1 || fix.AboveLastAffected != nil {
			t.Errorf("a fix was settled: %+v", fix)
		}
		line, _ := publisher.Match("npm", "left", []publisher.Entry{{Ecosystem: "npm", Package: "left", Range: "<2.0.0", Patched: "2.0.0"}})
		if _, changed := foldFix(library, []publisher.Stated{{Line: line}}, nil, versionPolicy(unknownEcosystem)); changed {
			t.Error("a publisher's fix was folded in")
		}
		if got := line.Decide("1.0.0", versionPolicy(unknownEcosystem).Match); got != publisher.Undecided {
			t.Errorf("a version was decided: %v", got)
		}
		candidates := bundle{Manifest: manifest{Projects: []projectRun{{}}}}.otherCandidateGraphsOnRuntime(0, f.Projects[0], "all")
		if candidates.Status != "unsupported" || len(candidates.Reasons) != 1 || candidates.Reasons[0] != "ecosystem" {
			t.Errorf("candidates %s %v", candidates.Status, candidates.Reasons)
		}
		list := &supportList{project: f.Projects[0], rows: []supportRow{{PackageSupport: model.PackageSupport{Name: "left", Version: "1.0.0"}}}}
		list.fixes()
		if len(list.rows[0].Proposed) != 1 || list.rows[0].Proposed[0].Version != "2.0.0" {
			t.Errorf("the record's own fix is not listed: %+v", list.rows[0].Proposed)
		}
	})
	t.Run("candidate registry", func(t *testing.T) {
		source := &candidateEvidence{inspect: true, snapshot: freshness.CandidateSnapshot{
			Packages:  map[string]freshness.CandidatePackage{"left": {Complete: true, Releases: map[string]freshness.CandidateRelease{"2.0.0": {}}}},
			Artifacts: map[string]freshness.CandidateArchive{"left@2.0.0": {Complete: true}},
		}}
		node := facts.Node{Name: "left", Version: "1.0.0", Public: true, Ecosystem: unknownEcosystem}
		for name, got := range map[string]facts.ReleaseSnapshot{"releases": source.Releases(node), "projection": source.ProjectionReleases(node)} {
			if got.Reason != "registry_ineligible" || got.Releases != nil {
				t.Errorf("%s: npm's registry answered: %+v", name, got)
			}
		}
		if got := source.Inspect(node, "2.0.0"); got.Complete || got.Reason != "bundle_unverified" {
			t.Errorf("npm's archive answered: %+v", got)
		}
		node.Ecosystem = "npm"
		if got := source.Releases(node); len(got.Releases) != 1 || !source.Inspect(node, "2.0.0").Complete {
			t.Errorf("npm lost its releases: %+v", got)
		}
	})
	t.Run("release", func(t *testing.T) {
		for ecosystem, want := range map[string]string{unknownEcosystem: "", "composer": "repo.packagist.org", "python": "pypi.org"} {
			if got := foreignRelease(facts.Node{Ecosystem: ecosystem}, freshness.CandidateRelease{Artifact: "a"}); got.Source != want {
				t.Errorf("%s: source %q, want %q", ecosystem, got.Source, want)
			}
		}
	})
	t.Run("lockfile coverage", func(t *testing.T) {
		b := bundle{Manifest: manifest{Projects: []projectRun{{}}}}
		for ecosystem, want := range map[string]bool{unknownEcosystem: false, "": false, "php": true} {
			if _, covered := b.coversLock(0, sbom.Input{Ecosystem: ecosystem, Data: []byte("{}")}, nil, nil, false); covered != want {
				t.Errorf("%q: covered %v", ecosystem, covered)
			}
		}
	})
	t.Run("publisher statements", func(t *testing.T) {
		stated := &model.PublisherStatement{Entries: []model.PublisherEntry{{Ecosystem: "npm", Package: "left", Range: "<2.0.0", Patched: "2.0.0"}}}
		findings := func(ecosystem string) model.Findings {
			return model.Findings{Projects: []model.Project{{Dir: ".", Ecosystem: ecosystem, Libraries: []model.Library{{Name: "left", Version: "1.0.0",
				Advisories: []model.Advisory{{IDs: []string{"GHSA-1", "CVE-1"}, Publisher: stated}}}}}}}
		}
		for _, tc := range []struct {
			recorded, asked string
			same            bool
		}{{unknownEcosystem, "zz-other", false}, {unknownEcosystem, unknownEcosystem, false}, {unknownEcosystem, "npm", false}, {"npm", unknownEcosystem, false}, {"npm", "yarn", true}, {"npm", "php", false}} {
			f := findings(tc.recorded)
			if ids := toolIDs(f)(tc.asked, "left", []string{"CVE-1"}); len(ids) == 2 != tc.same {
				t.Errorf("%s asked for %s: IDs %v", tc.recorded, tc.asked, ids)
			}
			if got := recordStatements(f, tc.asked, "left"); len(got) == 1 != tc.same {
				t.Errorf("%s asked for %s: statements %+v", tc.recorded, tc.asked, got)
			}
		}
	})
}
