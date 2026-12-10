package cli

import (
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// Enrichment sends the identifiers of the advisories the detection tool found, so a project
// that found none sent nothing. The record says that, not that lookups are missing.
func TestAdvisorySourcesOfACleanProjectSayNothingWasLookedUp(t *testing.T) {
	run := &model.RunRecord{Command: "run", Options: &model.RunOptions{AdvisoryOptions: model.AdvisoryOptions{Sources: []string{"osv", "nvd", "kev", "epss"}}}}
	for _, tc := range []struct {
		name    string
		project model.Project
		want    string
	}{
		{"clean", model.Project{Dir: ".", Ecosystem: "npm", Status: "audited", Tool: model.Tool{Name: "npm"}}, "none to look up: no advisories found"},
		{"not audited", model.Project{Dir: ".", Ecosystem: "npm", Status: "failed", Tool: model.Tool{Name: "npm"}}, "no captured advisory lookups"},
	} {
		var record facts.ProjectCandidates
		recordCandidateSources(&record, tc.project, run)
		if len(record.AdvisorySources) != 4 {
			t.Fatalf("%s: sources = %+v", tc.name, record.AdvisorySources)
		}
		for _, source := range record.AdvisorySources {
			if source.Status != tc.want {
				t.Errorf("%s: %s = %q, want %q", tc.name, source.Name, source.Status, tc.want)
			}
		}
	}
}
