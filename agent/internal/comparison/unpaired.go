package comparison

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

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
	// LockedAffected is none, some or unknown. None speaks of VersionsAfter only.
	LockedAffected string `json:"locked_copies_affected"`
	Reason         string `json:"reason"`
}

// UnpairedCopies lists the explained rows. after holds the versions of the changed lockfiles. It
// leaves out some copies, such as an npm folder linked under another name, so "none" speaks of
// the listed versions only.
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
			"none":    "None of the versions listed here is in this advisory's affected range.",
			"some":    "At least one copy in the lock file is affected by this advisory.",
			"unknown": "The lock file does not show whether a copy is affected by this advisory.",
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

// lockedAffected compares the versions with the advisory's range. An advisory that the changed
// capture reports has an affected copy, in this row or beside it. Audit marks the key of an
// advisory that it could not match to one advisory of the changed capture with "#before"; that
// capture may still report it.
func (r detailRow) lockedAffected(versions []string) string {
	if r.Advisory.After != nil {
		return "some"
	}
	result := "none"
	if strings.HasSuffix(r.Advisory.Key, "#before") {
		result = "unknown"
	}
	for _, version := range versions {
		switch outside, readable := auditcli.OutsideAdvisoryRange(r.Project.Ecosystem, r.Advisory.Before.Affected, version); {
		case !readable:
			result = "unknown"
		case !outside:
			return "some"
		}
	}
	return result
}
