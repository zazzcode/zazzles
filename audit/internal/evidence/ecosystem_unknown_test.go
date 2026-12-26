package evidence

import (
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

func TestUnknownEcosystemIsRefused(t *testing.T) {
	database, nvd := []string{"1.4.0"}, []string{"1.5.0"}
	if disagreeing, stated := DisagreeingFixes(model.VersionsOf("zz-unknown"), database, nvd); disagreeing != nil || stated != nil {
		t.Errorf("fixes were compared: %v %v", disagreeing, stated)
	}
	if disagreeing, _ := DisagreeingFixes(model.VersionsOf("npm"), database, nvd); len(disagreeing) != 1 {
		t.Error("npm's fixes were not compared")
	}

	// A tuple without a policy claims nothing from a range and does not stop the report.
	advisory := model.Advisory{IDs: []string{"GHSA-1"}, Affected: "<2.0.0", Enrichment: &model.Enrichment{OSV: &model.OSVDetail{ID: "GHSA-1",
		Affected: []model.OSVAffected{{Ecosystem: "npm", Package: "left", Ranges: []model.OSVRange{{Type: "SEMVER", Events: []model.OSVRangeEvent{{Introduced: "0"}}}}}}}}}
	unknown := tuple{project: ".", ecosystem: "zz-unknown", name: "left", version: "1.0.0", policy: facts.VersionPolicy{}}
	if c := unknown.detectorClaim(advisory); c.RangeState != facts.RangeUnsupportedSyntax {
		t.Errorf("range state %q", c.RangeState)
	}
	if rows := unknown.recordRows(advisory); len(rows) != 0 {
		t.Errorf("rows %+v", rows)
	}
	if rows := unknown.conflict([]model.Library{{Name: "left", Version: "1.0.0", Advisories: []model.Advisory{advisory}}}); len(rows) != 0 {
		t.Errorf("conflict %+v", rows)
	}

	open := func(asked, project string) bool {
		check := model.PublisherAdvisories{State: "partial", NotChecked: []model.PublisherNotChecked{{Ecosystem: asked, Package: "left"}}}
		return sourceBuilder{}.publisherRow(model.Project{Dir: ".", Ecosystem: project, Status: "audited"}, "all", check).State == statePartial
	}
	if open("zz-unknown", "zz-other") || !open("npm", "yarn") {
		t.Error("the registries were compared by an empty type")
	}
}
