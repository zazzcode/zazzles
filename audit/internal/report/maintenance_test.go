package report

import (
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// TestValidMaintenanceEnding (19C AC 3): a maintenance runtime row may be ending; a status
// outside the closed set is rejected.
func TestValidMaintenanceEnding(t *testing.T) {
	for _, tc := range []struct {
		status string
		valid  bool
	}{
		{"supported", true}, {"ending", true}, {"eol", true}, {"unknown", true}, {"missing_minimum", true},
		{"retired", false}, {"", false},
	} {
		m := &model.Maintenance{AsOf: "2026-12-12", Packages: []model.PackageHealth{}, Runtime: []model.RuntimeHealth{{
			File: "pyproject.toml", Declaration: ">=3.11", Version: "3.11", Status: tc.status, EOL: "2027-10",
			Source: "https://github.com/python/peps/blob/8cc5cd3069e7ee7c709a993379d3b46e941f830a/release_management/python-releases.toml",
		}}}
		if got := validMaintenance(m); got != tc.valid {
			t.Errorf("status %q: valid %v, want %v", tc.status, got, tc.valid)
		}
	}
	if maintenanceLabel("ending") == maintenanceLabel("retired") {
		t.Error("ending has no label of its own")
	}
}
