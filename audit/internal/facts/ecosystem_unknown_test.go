package facts

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// An ecosystem without its own rules gets no npm answer from the graph reasoning.
func TestUnknownEcosystemIsRefused(t *testing.T) {
	entry := model.OSVAffected{Ecosystem: "npm", Package: "left", Ranges: []model.OSVRange{{Type: "SEMVER",
		Events: []model.OSVRangeEvent{{Introduced: "0"}, {Fixed: "2.0.0"}}}}}
	advisory := model.Advisory{IDs: []string{"GHSA-1"}, Enrichment: &model.Enrichment{OSV: &model.OSVDetail{Affected: []model.OSVAffected{entry, {Package: "left"}}}}}

	t.Run("OSV entries", func(t *testing.T) {
		if got := OSVAffectedFor("zz-unknown", "left", advisory); got != nil {
			t.Errorf("entries of another ecosystem were taken: %+v", got)
		}
		for _, ecosystem := range []string{"npm", "pnpm", "yarn", ""} {
			if got := OSVAffectedFor(ecosystem, "left", advisory); len(got) != 1 {
				t.Errorf("%q: entries %+v", ecosystem, got)
			}
		}
	})
	t.Run("empty policy", func(t *testing.T) {
		var none VersionPolicy
		if got := ClassifyOSVRanges(none, entry, "1.0.0"); len(got) != 1 || got[0].State != RangeUnsupportedSyntax || got[0].Affected {
			t.Errorf("a range was read: %+v", got)
		}
		if OSVRangesHold(none, []model.OSVAffected{entry}, "1.0.0") || AboveLastAffected(none, []model.OSVAffected{entry}, "3.0.0") != "" {
			t.Error("a version was ordered")
		}
		if affected, known := PublishedAffected(none, []PackageAdvisory{{ID: "GHSA-1", Affected: []model.OSVAffected{entry}}}, "1.0.0"); affected || known {
			t.Error("a published advisory was decided")
		}
		got := EvaluateRecommendations(Graph{}, model.Project{Dir: ".", Ecosystem: "zz-unknown"}, ProjectCopies{}, "all", nil, none)
		if got.Status != "unsupported" || !slices.Equal(got.Reasons, []string{"ecosystem"}) {
			t.Errorf("candidates %s %v", got.Status, got.Reasons)
		}
	})
	t.Run("pins and aliases", func(t *testing.T) {
		pinned := func(ecosystem, declared string) bool {
			pin := describeEcosystemEdges([]Edge{{Range: declared}}, "1.0.0", ecosystem, nil)[0].Pin
			return pin != nil && *pin
		}
		if pinned("zz-unknown", "1.0.0") || pinned("zz-unknown", "npm:right@1.0.0") {
			t.Error("an unknown ecosystem got npm's pins")
		}
		for _, ecosystem := range []string{"", "npm", "pnpm", "yarn", "python", "composer"} {
			if !pinned(ecosystem, "1.0.0") {
				t.Errorf("%q lost its pin", ecosystem)
			}
		}
		if !pinned("npm", "npm:right@1.0.0") {
			t.Error("npm lost its alias")
		}
	})
}
