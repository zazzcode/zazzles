package cli

import (
	"cmp"
	"errors"
	"fmt"
	"slices"

	"github.com/zazzcode/zazzles/agent/internal/comparison"
	"github.com/zazzcode/zazzles/agent/internal/installed"
)

// useInstalled settles associations that Audit could not pair, and adds the installed copies that
// the changed lockfile does not show. The comparison itself stays as it is.
func (out *observation) useInstalled(repo string, before, after outcomeSide, files []string) error {
	judges, platforms, err := out.judges(repo, after, files)
	if err != nil {
		return err
	}
	keys := map[string][]string{}
	for _, part := range out.Comparison.Parts {
		for _, t := range part.Targets {
			keys[t.RowID] = append(keys[t.RowID], t.Key)
		}
	}
	cleared := slices.Clone(out.Comparison.Cleared)
	var open []comparison.UnpairedCopies
	for _, row := range out.UnpairedCopies {
		judge, listed := judges[row.Project]
		if !listed {
			open = append(open, row)
			continue
		}
		ranges, versions, reason := []string(nil), []string(nil), "The changed lockfile or capture does not rule this advisory out."
		if row.LockedAffected == "none" {
			ranges, versions, reason = judge.Settle(row.Name, row.AdvisoryIDs)
		}
		if row.InstalledReason = reason; reason != "" {
			open = append(open, row)
			continue
		}
		for _, key := range keys[row.RowID] {
			cleared = append(cleared, key)
			out.ClearedByInstalled = append(out.ClearedByInstalled, clearedByInstalled{key, row.RowID, row.Project, row.Name, row.AdvisoryIDs, ranges, versions, platforms[row.Project]})
		}
	}
	for _, p := range after.request.Projects {
		if judge, listed := judges[p.ID]; listed {
			affected, unknown := judge.Hidden()
			out.InstalledAffected = append(out.InstalledAffected, affected...)
			out.InstalledUnknown = append(out.InstalledUnknown, unknown...)
		}
	}
	slices.Sort(cleared)
	slices.SortFunc(out.ClearedByInstalled, func(x, y clearedByInstalled) int { return cmp.Compare(x.Key, y.Key) })
	settled := len(out.UnpairedCopies) - len(open)
	out.UnpairedCopies, out.Cleared = open, len(cleared)
	out.Packages = packageOutcomes(before.result, after.result, before.versions, after.versions, cleared)
	out.State = out.state(before, after, out.Comparison.WholeTransitions.Inconclusive-settled)
	return nil
}

// judges reads one list for each project at most. Each must be about the changed commit.
func (out *observation) judges(repo string, after outcomeSide, files []string) (map[string]installed.Judge, map[string]string, error) {
	saved, err := out.Comparison.SavedAdvisories()
	if err != nil {
		return nil, nil, err
	}
	judges, platforms := map[string]installed.Judge{}, map[string]string{}
	for _, file := range files {
		var list installed.List
		if err := read(file, &list); err != nil {
			return nil, nil, fmt.Errorf("%s: %w", file, err)
		}
		if _, twice := judges[list.Project]; twice {
			return nil, nil, fmt.Errorf("two lists for %s", list.Project)
		}
		if list.Revision != after.request.Revision || lockDigests(after.request)[list.Project] != list.LockSHA256 {
			return nil, nil, errors.New("the list of installed packages is not about the changed commit and its lockfile")
		}
		if judges[list.Project], err = installed.NewJudge(repo, list, saved); err != nil {
			return nil, nil, fmt.Errorf("%s: %w", file, err)
		}
		platforms[list.Project] = list.Declared.Platform
		if !list.Complete {
			if out.InstalledIncomplete == nil {
				out.InstalledIncomplete = map[string][]string{}
			}
			out.InstalledIncomplete[list.Project] = list.Reasons
		}
	}
	return judges, platforms, nil
}
