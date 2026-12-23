package comparison

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/zazzcode/zazzles/agent/internal/intake"
	auditcli "github.com/zazzcode/zazzles/audit/cli"
)

// UnpairedCopies explains one advisory row that Audit left inconclusive because a package was
// installed several times and its old copies could not be paired with the new ones. It clears
// nothing: a lockfile need not show every copy that an install puts on disk.
type UnpairedCopies struct {
	RowID         string   `json:"row_id"`
	Project       string   `json:"project"`
	Name          string   `json:"name"`
	AdvisoryIDs   []string `json:"advisory_ids"`
	AffectedRange string   `json:"affected_range"`
	CopiesBefore  int      `json:"copies_before"`
	CopiesAfter   int      `json:"copies_after"`
	VersionsAfter []string `json:"versions_after"`
	// LockedAffected is none, some or unknown. It speaks of the changed lockfile only.
	LockedAffected string `json:"locked_copies_affected"`
	Reason         string `json:"reason"`
}

// UnpairedCopies lists the explained rows. after holds the versions of the changed lockfiles.
func (r Result) UnpairedCopies(after intake.Versions) []UnpairedCopies {
	var out []UnpairedCopies
	for _, row := range r.unpaired {
		item := UnpairedCopies{
			RowID: row.ID, Project: projectKey(row.Project.Dir, row.Project.Ecosystem), Name: row.Subject,
			AdvisoryIDs: row.Advisory.Before.IDs, AffectedRange: row.Advisory.Before.Affected,
			CopiesBefore: len(row.Before.Units), CopiesAfter: len(row.After.Units),
		}
		versions := slices.Clone(after[item.Project][row.Subject])
		for _, unit := range row.After.Units {
			versions = append(versions, unit.Version)
		}
		item.VersionsAfter = sortedUnique(versions)
		item.LockedAffected = row.lockedAffected(item.VersionsAfter)
		item.Reason = fmt.Sprintf("Several copies. %s", map[string]string{
			"none":    "None of the copies in the lock file is affected.",
			"some":    "At least one copy in the lock file is affected.",
			"unknown": "The lock file does not show whether a copy is affected.",
		}[item.LockedAffected])
		out = append(out, item)
	}
	slices.SortFunc(out, func(x, y UnpairedCopies) int {
		return cmp.Or(cmp.Compare(x.Project, y.Project), cmp.Compare(x.Name, y.Name), cmp.Compare(x.RowID, y.RowID))
	})
	return out
}

// unpairedCopies reports whether Audit could not pair several copies of the row's package.
func (r detailRow) unpairedCopies() bool {
	return r.Kind == "advisory" && r.Outcome == "inconclusive" && r.Advisory.Before != nil &&
		slices.Contains(r.Reasons, "ambiguous_lineage") &&
		len(r.Before.Units) != 0 && len(r.After.Units) != 0 && len(r.Before.Units)+len(r.After.Units) > 2
}

// lockedAffected compares the versions with the advisory's range in both captures.
func (r detailRow) lockedAffected(versions []string) string {
	if slices.Contains(r.After.Affected, r.Advisory.Key) {
		return "some"
	}
	ranges := []string{r.Advisory.Before.Affected}
	if r.Advisory.After != nil {
		ranges = append(ranges, r.Advisory.After.Affected)
	}
	result := "none"
	for _, affected := range ranges {
		for _, version := range versions {
			switch outside, readable := auditcli.OutsideAdvisoryRange(r.Project.Ecosystem, affected, version); {
			case !readable:
				result = "unknown"
			case !outside:
				return "some"
			}
		}
	}
	return result
}
