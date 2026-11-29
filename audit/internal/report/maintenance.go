package report

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

type maintenanceTotals struct{ Overdue, Deprecated, Unknown, Unverified, Stale, Inactive, RuntimeIssues int }

func countMaintenance(m *model.Maintenance) maintenanceTotals {
	var totals maintenanceTotals
	for _, p := range m.Packages {
		if p.Overdue {
			totals.Overdue++
		}
		if p.Deprecated != "" {
			totals.Deprecated++
		}
		if p.StaleLockedVersion {
			totals.Stale++
		}
		if p.NoRecentRelease {
			totals.Inactive++
		}
		if p.Metadata == "unverified" {
			totals.Unverified++
		}
		if p.ReleaseAgeDays == nil {
			totals.Unknown++
		}
	}
	for _, finding := range m.Runtime {
		if finding.Status == "eol" || finding.Status == "missing_minimum" {
			totals.RuntimeIssues++
		}
	}
	return totals
}

func maintenanceDate(timestamp string) string {
	if at, err := time.Parse(time.RFC3339Nano, timestamp); err == nil {
		return at.UTC().Format(time.DateOnly)
	}
	return timestamp
}

func maintenanceLabel(status string) string {
	switch status {
	case "eol":
		return "End of life"
	case "missing_minimum":
		return "Node.js minimum missing"
	case "supported":
		return "Supported release line"
	case "within_range":
		return "Update within declared range"
	case "requires_range_change":
		return "Change declared range"
	case "parent_review":
		return "Review parent constraint"
	case "range_unknown":
		return "Declared range unclear"
	case "unverified":
		return "Registry provenance unverified"
	case "offline":
		return "Offline"
	case "not_found":
		return "Package not found at public registry"
	case "unavailable":
		return "Registry metadata unavailable"
	default:
		return "Unknown"
	}
}

func summarizeMaintenance(b *strings.Builder, f model.Findings) {
	started := false
	for _, p := range f.Projects {
		if p.Maintenance == nil {
			continue
		}
		if !started {
			b.WriteString("\n## Dependency maintenance\n")
			started = true
		}
		m := p.Maintenance
		totals := countMaintenance(m)
		fmt.Fprintf(b, "\n- %s · %d package versions, %d locked releases at least 365 days old, %d with no npm release in 365 days, %d overdue, %d deprecated, %d unknown release ages, %d Node.js lifecycle findings · as of %s\n",
			markdown(p.Dir), len(m.Packages), totals.Stale, totals.Inactive, totals.Overdue, totals.Deprecated, totals.Unknown,
			totals.RuntimeIssues, markdown(m.AsOf))
		for _, item := range m.Runtime {
			if item.Status == "missing_minimum" || item.Status == "eol" {
				fmt.Fprintf(b, "  - %s · %s %s\n", markdown(item.File), maintenanceLabel(item.Status), markdown(item.Version))
			}
		}
	}
}

func validMaintenance(m *model.Maintenance) bool {
	if m == nil {
		return true
	}
	if _, err := time.Parse(time.DateOnly, m.AsOf); err != nil || m.Packages == nil || m.Runtime == nil ||
		model.HasFilePath(m.Notice) {
		return false
	}
	for _, row := range m.Packages {
		if row.StaleLockedVersion && row.ReleaseAgeDays == nil || row.NoRecentRelease && row.LastPublished == "" {
			return false
		}
		if row.LastPublished != "" || row.LastPublishedVersion != "" {
			if _, err := time.Parse(time.RFC3339Nano, row.LastPublished); err != nil ||
				row.Metadata != "fetched" || !model.IsVersion(row.LastPublishedVersion) {
				return false
			}
		}
		if !model.IsNPMPackageName(row.Name) || !model.IsVersion(row.Version) ||
			row.Scope != "prod" && row.Scope != "dev" || row.ReleaseAgeDays != nil && *row.ReleaseAgeDays < 0 ||
			model.HasFilePath(row.Deprecated) ||
			!slices.Contains([]string{"fetched", "offline", "unverified", "unavailable", "not_found"}, row.Metadata) {
			return false
		}
	}
	for _, row := range m.Runtime {
		if !relative(row.File) || model.AdvisoryURL(row.Source) != row.Source || row.Source == "" ||
			model.HasFilePath(row.Declaration) ||
			!slices.Contains([]string{"missing_minimum", "eol", "supported", "unknown"}, row.Status) {
			return false
		}
	}
	return true
}
