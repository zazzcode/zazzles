package installed

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/agent/internal/comparison"
	"github.com/zazzcode/zazzles/agent/internal/intake"
	auditcli "github.com/zazzcode/zazzles/audit/cli"
)

// Affected is an installed copy in a saved range that the changed lockfile does not show.
type Affected struct {
	Project     string   `json:"project"`
	Name        string   `json:"name"`
	Version     string   `json:"version"`
	Path        string   `json:"path"`
	Range       string   `json:"affected_range"`
	Captures    []string `json:"captures"`
	AdvisoryIDs []string `json:"advisory_ids"`
}

// Unknown is an installed copy that nothing here can judge.
type Unknown struct {
	Project string `json:"project"`
	Name    string `json:"name"`
	Version string `json:"version"`
	Path    string `json:"path"`
	Reason  string `json:"reason"`
}

// Judge holds a list against the advisories that both captures saved for its project.
type Judge struct {
	list       List
	ecosystem  string
	advisories []comparison.SavedAdvisory
	// asked holds the registry versions of the changed lockfile. Audit asked about these, and the
	// registry returns only the ranges that cover a version it is asked about.
	asked map[string]bool
}

// NewJudge reads the lockfile of the list's own commit and requires the list to be about it. saved
// may hold the advisories of other projects too.
func NewJudge(repository string, list List, saved []comparison.SavedAdvisory) (Judge, error) {
	if list.Schema != schema || list.Complete != (len(list.Reasons) == 0) {
		return Judge{}, errors.New("not a list of remediate installed")
	}
	committed, err := intake.ReadCommitted(repository, list.Revision, list.Project)
	if err != nil {
		return Judge{}, err
	}
	if committed.Project.ExpectedLockSHA256 != list.LockSHA256 {
		return Judge{}, errors.New("the list is about another lockfile")
	}
	entries, err := readLock(committed.Project.Ecosystem, committed.Lock)
	if err != nil {
		return Judge{}, err
	}
	j := Judge{list: list, ecosystem: committed.Project.Ecosystem, asked: map[string]bool{}}
	for _, a := range saved {
		if a.Project == list.Project {
			j.advisories = append(j.advisories, a)
		}
	}
	for _, e := range entries {
		if e.registry && e.version != "" {
			j.asked[e.name+"@"+release(e.version)] = true
		}
	}
	return j, nil
}

// release is a version without build metadata, which no range looks at.
func release(version string) string {
	version, _, _ = strings.Cut(version, "+")
	return version
}

func (j Judge) in(affected, version string) (inside, readable bool) {
	outside, readable := auditcli.OutsideAdvisoryRange(j.ecosystem, affected, release(version))
	return !outside, readable
}

// Settle reports whether no copy of the package can be affected by the advisory. It returns the
// ranges and versions that this rests on, or the first condition that failed.
func (j Judge) Settle(name string, ids []string) (ranges, versions []string, reason string) {
	if !j.list.Complete {
		return nil, nil, "The list is not complete: " + j.list.Reasons[0] + "."
	}
	for _, a := range j.linked(name, ids) {
		if _, readable := j.in(a.Range, "1.0.0"); !readable {
			return nil, nil, fmt.Sprintf("The saved range %q of this advisory cannot be read.", a.Range)
		}
		ranges = append(ranges, a.Range)
	}
	if len(ranges) == 0 {
		return nil, nil, "No range of this advisory is saved."
	}
	for _, p := range j.list.Packages {
		if p.Name != "" && p.Name != name {
			continue
		}
		if why := j.unasked(p); why != "" {
			return nil, nil, p.Path + ": " + why
		}
		for _, r := range ranges {
			if inside, readable := j.in(r, p.Version); inside || !readable {
				return nil, nil, fmt.Sprintf("%s holds version %s, which is in the affected range %s or cannot be compared with it.", p.Path, p.Version, r)
			}
		}
		versions = append(versions, p.Version)
	}
	for _, m := range j.list.NotInstalled {
		if slices.Contains(m.Bundles, name) || slices.Contains(m.Bundles, "*") {
			return nil, nil, fmt.Sprintf("%s@%s is not installed and can bring a copy of this package.", m.Name, m.Version)
		}
		for _, r := range ranges {
			if m.Name != name {
				break
			}
			if inside, readable := j.in(r, m.Version); inside || !readable {
				return nil, nil, fmt.Sprintf("%s@%s is not installed, and it is in the affected range %s or cannot be compared with it.", m.Name, m.Version, r)
			}
		}
	}
	return unique(ranges), unique(versions), ""
}

// linked returns the package's advisories that share an ID with ids, directly or through another.
func (j Judge) linked(name string, ids []string) []comparison.SavedAdvisory {
	known := slices.Clone(ids)
	var out []comparison.SavedAdvisory
	taken := map[int]bool{}
	for again := true; again; {
		again = false
		for i, a := range j.advisories {
			if a.Name == name && !taken[i] && slices.ContainsFunc(a.IDs, func(id string) bool { return slices.Contains(known, id) }) {
				taken[i], again = true, true
				known, out = append(known, a.IDs...), append(out, a)
			}
		}
	}
	return out
}

// unasked says why Audit has no answer for a copy, or nothing when it has one.
func (j Judge) unasked(p Package) string {
	switch {
	case p.Name == "":
		return "This copy has no readable name, so it can be any package."
	case p.Version == "":
		return "This copy has no readable version."
	case !j.asked[p.Name+"@"+release(p.Version)]:
		return "The changed lockfile does not have version " + p.Version + " from a registry, so Audit has no answer for this copy."
	}
	return ""
}

// Hidden lists the copies that the changed lockfile does not show, of every package with a saved
// advisory: those in a saved range, and those that cannot be judged.
func (j Judge) Hidden() (affected []Affected, unknown []Unknown) {
	for _, p := range j.list.Packages {
		why := j.unasked(p)
		if why == "" {
			continue
		}
		known, found := p.Name == "", len(affected)
		for _, a := range j.advisories {
			if a.Name != p.Name || p.Name == "" {
				continue
			}
			known = true
			if p.Version == "" {
				continue
			}
			if inside, readable := j.in(a.Range, p.Version); !inside || !readable {
				continue
			}
			same := func(x Affected) bool { return x.Range == a.Range && slices.Equal(x.AdvisoryIDs, a.IDs) }
			if i := slices.IndexFunc(affected[found:], same); i >= 0 {
				x := &affected[found+i]
				x.Captures = unique(append(x.Captures, a.Capture))
				continue
			}
			affected = append(affected, Affected{j.list.Project, p.Name, p.Version, p.Path, a.Range, []string{a.Capture}, a.IDs})
		}
		if known && len(affected) == found {
			unknown = append(unknown, Unknown{j.list.Project, p.Name, p.Version, p.Path, why})
		}
	}
	return affected, unknown
}

func unique(all []string) []string {
	all = slices.Clone(all)
	slices.SortFunc(all, cmp.Compare[string])
	return slices.Compact(all)
}
