package comparison

import (
	"encoding/json"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/agent/internal/intake"
	auditcli "github.com/zazzcode/zazzles/audit/cli"
)

// ReasonSeveralCopies is why outcome counts an association as cleared that Audit left
// inconclusive because it could not pair the old copies with the new ones.
const ReasonSeveralCopies = "several copies, none affected"

// CopiesClear is one such association, with the ranges and installed versions it rests on.
type CopiesClear struct {
	Key      string   `json:"key"`
	Reason   string   `json:"reason"`
	RowIDs   []string `json:"row_ids"`
	Affected []string `json:"affected_ranges"`
	After    []string `json:"after_versions"`
}

// predicate is what one saved advisory says is affected.
type predicate struct {
	IDs         []string `json:"ids"`
	Affected    string   `json:"affected"`
	FixVersions []string `json:"fix_versions"`
}

// undecided keeps the rows Audit left inconclusive and what is needed to judge their copies.
// Like the current transitions it stays out of the receipt, and no receipt or hold reads it.
type undecided struct {
	bound bool
	// rows holds every inconclusive advisory row with a target, its keys joined over all parts.
	rows map[string]detailRow
	// held marks projects whose capture could hide a copy; disputed marks advisories whose
	// identity or range differs between the captures. "" holds every project.
	held, disputed map[string]bool
	// predicates lists the baseline's advisories by project and package.
	predicates map[string][]predicate
}

func (c *rowCheck) undecidedRows() undecided {
	u := undecided{rows: map[string]detailRow{}, held: map[string]bool{}, disputed: map[string]bool{}}
	for id, row := range c.rows {
		project := ""
		if row.Project.Ecosystem != "" {
			project = projectKey(row.Project.Dir, row.Project.Ecosystem)
		}
		switch row.Kind {
		case "advisory":
			if row.Outcome == "inconclusive" && len(row.Keys) != 0 {
				u.rows[id] = row
			}
		case "source":
			if row.Advisory != nil {
				u.disputed[project+"|"+row.Advisory.Key] = true
			}
		case "coverage":
			// A gap in the baseline's graph alone hides no copy of the changed state.
			beforeOnly := row.Subject == "graph" && len(row.Reasons) != 0 && !slices.ContainsFunc(row.Reasons, func(reason string) bool {
				return !strings.HasPrefix(reason, "before_")
			})
			switch row.Subject {
			case "detection", "graph", "discovery":
				u.held[project] = u.held[project] || !beforeOnly
			}
		}
	}
	return u
}

// join adds the rows and keys of another part of the same objective.
func (u undecided) join(part undecided) {
	for id, row := range part.rows {
		if known, ok := u.rows[id]; ok {
			row.Keys = sortedUnique(slices.Concat(known.Keys, row.Keys))
		}
		u.rows[id] = row
	}
}

// bind adds what only the captures themselves show. Unreadable evidence leaves the rows
// undecided and is no error: a comparison without this conclusion is still valid.
func (u *undecided) bind(pair [2]snapshot, b binding) {
	if len(u.rows) == 0 {
		return
	}
	u.bound = b.Status == "bound" && b.BeforeProvenance == "manifest" && b.AfterProvenance == "manifest" && len(b.AfterDowngrades) == 0
	for _, row := range u.rows {
		p := project{Dir: row.Project.Dir, Ecosystem: row.Project.Ecosystem}
		if len(pair[1].scopeHolds("after", []project{p})) != 0 {
			u.held[projectKey(p.Dir, p.Ecosystem)] = true
		}
	}
	data, err := readFile(filepath.Join(pair[0].dir, pair[0].findings), findingsLimit)
	if err != nil {
		return
	}
	var findings struct {
		Projects []struct {
			Dir       string `json:"dir"`
			Ecosystem string `json:"ecosystem"`
			Libraries []struct {
				Name       string      `json:"name"`
				Advisories []predicate `json:"advisories"`
			} `json:"libraries"`
		} `json:"projects"`
	}
	if json.Unmarshal(data, &findings) != nil {
		return
	}
	u.predicates = map[string][]predicate{}
	for _, p := range findings.Projects {
		for _, library := range p.Libraries {
			key := projectKey(p.Dir, p.Ecosystem) + "|" + library.Name
			u.predicates[key] = append(u.predicates[key], library.Advisories...)
		}
	}
}

// SeveralCopiesCleared lists the associations that Audit left inconclusive only because a
// package was installed several times, and whose advisory affects no version of the package
// that the changed lock installs in that project. rows counts the inconclusive rows this
// settles. It needs a complete changed capture of the project and a readable range for every
// version; a missing advisory alone never settles a row. The conclusion is for outcome: the
// receipt, its holds and the signed checks keep Audit's own answer.
func (r Result) SeveralCopiesCleared(after intake.Locked) (clears []CopiesClear, rows int) {
	settled := map[string][]string{}
	rowsOf := map[string][]string{}
	for id, row := range r.undecided.rows {
		for _, key := range row.Keys {
			rowsOf[key] = append(rowsOf[key], id)
		}
		if ranges, ok := r.undecided.settles(row, after); ok {
			settled[id] = ranges
		}
	}
	for _, key := range slices.Sorted(maps.Keys(rowsOf)) {
		clear := CopiesClear{Key: key, Reason: ReasonSeveralCopies, RowIDs: sortedUnique(rowsOf[key])}
		open := false
		for _, id := range clear.RowIDs {
			ranges, ok := settled[id]
			open = open || !ok
			row := r.undecided.rows[id]
			clear.Affected = append(clear.Affected, ranges...)
			clear.After = append(clear.After, after.Versions[projectKey(row.Project.Dir, row.Project.Ecosystem)][row.Subject]...)
		}
		if open {
			continue
		}
		clear.Affected, clear.After = sortedUnique(clear.Affected), sortedUnique(clear.After)
		clears = append(clears, clear)
	}
	return clears, len(settled)
}

// settles reports whether no installed version of the row's package is affected by the row's
// advisory, and the ranges that show it.
func (u undecided) settles(row detailRow, after intake.Locked) ([]string, bool) {
	project := projectKey(row.Project.Dir, row.Project.Ecosystem)
	installed := after.Versions[project][row.Subject]
	if !u.bound || u.held[""] || u.held[project] || !unpairedCopies(row) || len(installed) == 0 || after.Unread[project][row.Subject] {
		return nil, false
	}
	// The changed capture must not report the advisory for the package under any of its names.
	if row.Advisory.Before == nil || row.Advisory.After != nil || u.disputed[project+"|"+row.Advisory.Key] ||
		slices.Contains(row.After.Affected, row.Advisory.Key) {
		return nil, false
	}
	for _, unit := range row.After.Units {
		if unit.Name != row.Subject || !slices.Contains(installed, unit.Version) {
			return nil, false
		}
	}
	predicates := sameAdvisory(u.predicates[project+"|"+row.Subject], row.Advisory.Before.IDs)
	from := row.targetVersions()
	if len(predicates) == 0 || len(from) == 0 {
		return nil, false
	}
	var ranges []string
	for _, p := range predicates {
		for _, version := range installed {
			for _, affected := range from {
				outside, readable := auditcli.OutsideAdvisoryRange(row.Project.Ecosystem, p.Affected, p.FixVersions, affected, version)
				if !readable || !outside {
					return nil, false
				}
			}
		}
		if p.Affected != "" {
			ranges = append(ranges, p.Affected)
		} else {
			ranges = append(ranges, "fixed in "+strings.Join(p.FixVersions, ", "))
		}
	}
	return ranges, true
}

// unpairedCopies reports whether Audit left the row open for one reason alone: the package was
// installed more than once, so its old and new copies could not be paired.
func unpairedCopies(row detailRow) bool {
	return row.MatchBasis == "ambiguous" && slices.Contains(row.Reasons, "ambiguous_lineage") &&
		!slices.ContainsFunc(row.Reasons, func(reason string) bool {
			return reason != "ambiguous_lineage" && reason != "ambiguous_replacement"
		}) && len(row.Before.Units) != 0 && len(row.After.Units) != 0 && len(row.Before.Units)+len(row.After.Units) > 2
}

// targetVersions lists the baseline versions of the copies the row's keys name.
func (r detailRow) targetVersions() []string {
	var versions []string
	for _, unit := range r.Before.Units {
		if slices.ContainsFunc(r.Keys, func(key string) bool {
			fields := strings.Split(key, "|")
			return len(fields) == 4 && fields[2] == unit.ID
		}) {
			versions = append(versions, unit.Version)
		}
	}
	return sortedUnique(versions)
}

// sameAdvisory selects every saved entry of one advisory. One advisory can be saved more than
// once for a package, with another range or with IDs that only join through a third entry.
func sameAdvisory(all []predicate, ids []string) []predicate {
	names := slices.Clone(ids)
	taken := make([]bool, len(all))
	var same []predicate
	for grown := true; grown; {
		grown = false
		for i, p := range all {
			if taken[i] || !slices.ContainsFunc(p.IDs, func(id string) bool { return slices.Contains(names, id) }) {
				continue
			}
			taken[i], grown = true, true
			names = append(names, p.IDs...)
			same = append(same, p)
		}
	}
	return same
}
