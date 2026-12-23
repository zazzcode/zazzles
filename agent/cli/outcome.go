package cli

import (
	"cmp"
	"errors"
	"maps"
	"slices"

	"github.com/zazzcode/zazzles/agent/internal/comparison"
	"github.com/zazzcode/zazzles/agent/internal/intake"
)

type packageOutcome struct {
	Project  string   `json:"project"`
	Name     string   `json:"name"`
	Before   []string `json:"before"`
	After    []string `json:"after"`
	Original int      `json:"original"`
	Cleared  int      `json:"cleared"`
	Current  int      `json:"current"`
}

type observation struct {
	BeforeCopies        copyCounts           `json:"before_copies"`
	AfterCopies         copyCounts           `json:"after_copies"`
	State               string               `json:"state"`
	Complete            bool                 `json:"complete"`
	Before              string               `json:"before_revision"`
	After               string               `json:"after_revision"`
	Original            int                  `json:"original"`
	Cleared             int                  `json:"cleared"`
	Current             int                  `json:"current"`
	CurrentAssociations []currentAssociation `json:"current_associations"`
	Packages            []packageOutcome     `json:"packages"`
	Comparison          comparison.Result    `json:"comparison"`
	// SeveralCopiesCleared explains the part of Cleared that the comparison itself leaves
	// inconclusive.
	SeveralCopiesCleared []comparison.CopiesClear `json:"several_copies_cleared,omitempty"`
}

type currentAssociation struct {
	Key          string                       `json:"key"`
	ProjectID    string                       `json:"project_id"`
	Name         string                       `json:"name"`
	Version      string                       `json:"version"`
	Location     string                       `json:"location"`
	PackageScope string                       `json:"package_scope"`
	CopyID       string                       `json:"copy_id"`
	AdvisoryID   string                       `json:"advisory_id"`
	Transition   comparison.CurrentTransition `json:"transition"`
}

type outcomeSide struct {
	request intake.Request
	result  intake.Result
	locked  intake.Locked
}

func inspectOutcomeSide(repo string, request intake.Request, baseline string) (outcomeSide, error) {
	side := outcomeSide{request: request}
	result, err := inspectBound(repo, request, baseline, &side.locked)
	side.result = result
	return side, err
}

// outcome is descriptive. Only the signed finish action can complete a run.
// An old key disappearing and a different key appearing need not be a fix.
func outcome(repo, left, right string) (observation, error) {
	var base, candidate intake.Request
	if err := read(left, &base); err != nil {
		return observation{}, err
	}
	if err := read(right, &candidate); err != nil {
		return observation{}, err
	}
	before, err := inspectOutcomeSide(repo, base, base.Revision)
	if err != nil {
		return observation{}, err
	}
	after, err := inspectOutcomeSide(repo, candidate, base.Revision)
	if err != nil {
		return observation{}, err
	}
	out, err := outcomeFromInspected(before, after)
	if err != nil {
		return out, err
	}
	out.clearSeveralCopies(before, after)
	return out, nil
}

// clearSeveralCopies counts an association as cleared when Audit could not pair several copies
// of its package and none that is installed now is affected. The comparison stays as it is.
func (out *observation) clearSeveralCopies(before, after outcomeSide) {
	clears, rows := out.Comparison.SeveralCopiesCleared(after.locked)
	if len(clears) == 0 {
		return
	}
	cleared := slices.Clone(out.Comparison.Cleared)
	for _, item := range clears {
		cleared = append(cleared, item.Key)
	}
	slices.Sort(cleared)
	out.SeveralCopiesCleared, out.Cleared = clears, len(cleared)
	out.Packages = packageOutcomes(before.result, after.result, before.locked.Versions, after.locked.Versions, cleared)
	out.State = outcomeState(*out, before, after, out.Comparison.WholeTransitions.Inconclusive-rows)
}

func outcomeFromInspected(before, after outcomeSide) (observation, error) {
	var out observation
	base, candidate := before.request, after.request
	b, a := before.result, after.result
	if len(b.Keys) == 0 {
		return out, errors.New("no original associations to verify")
	}
	first, last, err := comparison.Discover(base.Bundles[0].Directory, candidate.Bundles[0].Directory)
	if err != nil {
		return out, err
	}
	r, err := compareEvidence(base, evidence{Candidate: candidate, BeforeID: first, AfterID: last, IDs: b.Keys}, nil)
	if err != nil {
		return out, err
	}
	if r.BeforeManifestSHA256 != b.ManifestSHA256 || r.AfterManifestSHA256 != a.ManifestSHA256 || r.BeforeFindingsSHA256 != b.FindingsSHA256 || r.AfterFindingsSHA256 != a.FindingsSHA256 {
		return out, errors.New("captures changed after inspection")
	}
	out = observation{Before: b.Revision, After: a.Revision, Original: len(b.Keys), Current: len(a.Keys), Cleared: len(r.Cleared), Comparison: r}
	out.Packages = packageOutcomes(b, a, before.locked.Versions, after.locked.Versions, r.Cleared)
	out.BeforeCopies, out.AfterCopies = countCopies(b.Associations), countCopies(a.Associations)
	out.CurrentAssociations = currentAssociations(a.Associations, r)
	out.State = outcomeState(out, before, after, r.WholeTransitions.Inconclusive)
	return out, nil
}

func outcomeState(out observation, before, after outcomeSide, undecidedRows int) string {
	b, a := before.result, after.result
	switch {
	case b.Tree == a.Tree || maps.Equal(lockDigests(before.request), lockDigests(after.request)):
		return "unchanged_control"
	case out.Current > 0:
		return "findings_present"
	case !changedVersions(b.Associations, before.locked.Versions, after.locked.Versions) || out.Cleared != out.Original ||
		undecidedRows > 0 || out.Comparison.WholeTransitions.New > 0:
		return "inconclusive"
	default:
		return "observed_zero"
	}
}

func currentAssociations(items []intake.Association, result comparison.Result) []currentAssociation {
	rows := make([]currentAssociation, 0, len(items))
	for _, item := range items {
		rows = append(rows, currentAssociation{
			Key: item.Key, ProjectID: item.ProjectID, Name: item.Name, Version: item.Version, Location: item.Location,
			PackageScope: item.PackageScope, CopyID: item.CopyID, AdvisoryID: item.AdvisoryID, Transition: result.CurrentTransition(item),
		})
	}
	slices.SortFunc(rows, func(x, y currentAssociation) int { return cmp.Compare(x.Key, y.Key) })
	return rows
}

func packageOutcomes(b, a intake.Result, before, after intake.Versions, cleared []string) []packageOutcome {
	type key struct{ project, name string }
	groups := map[key]packageOutcome{}
	for side, items := range [][]intake.Association{b.Associations, a.Associations} {
		for _, item := range items {
			k := key{item.ProjectID, item.Name}
			row, ok := groups[k]
			if !ok {
				row = packageOutcome{Project: k.project, Name: k.name, Before: append([]string{}, before[k.project][k.name]...), After: append([]string{}, after[k.project][k.name]...)}
			}
			if side == 0 {
				row.Original++
				if _, ok := slices.BinarySearch(cleared, item.Key); ok {
					row.Cleared++
				}
			} else {
				row.Current++
			}
			groups[k] = row
		}
	}
	rows := slices.Collect(maps.Values(groups))
	slices.SortFunc(rows, func(x, y packageOutcome) int {
		return cmp.Or(cmp.Compare(x.Project, y.Project), cmp.Compare(x.Name, y.Name))
	})
	return rows
}

func lockDigests(req intake.Request) map[string]string {
	m := map[string]string{}
	for _, p := range req.Projects {
		m[p.ID] = p.ExpectedLockSHA256
	}
	return m
}

// A changed lock alone cannot explain an advisory disappearing on the same version.
func changedVersions(items []intake.Association, before, after intake.Versions) bool {
	for _, item := range items {
		next, ok := after[item.ProjectID]
		if !ok || !slices.Contains(before[item.ProjectID][item.Name], item.Version) || slices.Contains(next[item.Name], item.Version) {
			return false
		}
	}
	return true
}

type copyCounts struct {
	All        int `json:"all"`
	Production int `json:"production"`
	Unknown    int `json:"unknown_scope"`
}

func countCopies(items []intake.Association) copyCounts {
	type key struct{ project, id string }
	copies := map[key]string{}
	for _, item := range items {
		k := key{item.ProjectID, item.CopyID}
		if prior, seen := copies[k]; seen && prior != item.PackageScope {
			copies[k] = "unknown"
		} else {
			copies[k] = item.PackageScope
		}
	}
	c := copyCounts{All: len(copies)}
	for _, scope := range copies {
		switch scope {
		case "prod":
			c.Production++
		case "dev":
		default:
			c.Unknown++
		}
	}
	return c
}
