package facts

import (
	"path"
	"strings"
	"time"
)

// ReleaseAgePolicy is a package manager's minimum release age: it refuses to install a release
// published less than Minutes before AssessedAt unless the package is excluded. AssessedAt is the
// saved assessment time, never the wall clock, so a replay gives the same answer.
type ReleaseAgePolicy struct {
	// Minutes is the effective minimum: the larger of the Zazzles floor and the manager's own.
	Minutes int
	// FloorMinutes is Audit's own floor. An exclusion relaxes the manager's part only, never this.
	FloorMinutes int
	Exclude      []string
	AssessedAt   time.Time
}

// excluded reports whether an exclusion entry (a name, a name glob, or name@version[||version])
// covers the release.
func (p ReleaseAgePolicy) excluded(name, version string) bool {
	for _, entry := range p.Exclude {
		pattern, versions, pinned := strings.Cut(entry, "@")
		if strings.HasPrefix(entry, "@") {
			rest := entry[1:]
			scoped, tail, found := strings.Cut(rest, "@")
			pattern, versions, pinned = "@"+scoped, tail, found
		}
		if ok, err := path.Match(pattern, name); err != nil || !ok {
			continue
		}
		if !pinned {
			return true
		}
		for _, candidate := range strings.Split(versions, "||") {
			if strings.TrimSpace(candidate) == version {
				return true
			}
		}
	}
	return false
}

// releaseAge applies the package manager's minimum release age to a candidate release. It
// returns "eligible" when no policy applies.
func (s *candidateSearch) releaseAge(node Node, version string, release Release) (string, string) {
	policy := node.ReleaseAge
	if policy == nil {
		return "eligible", ""
	}
	minutes := policy.Minutes
	if policy.excluded(node.Name, version) {
		minutes = min(minutes, policy.FloorMinutes)
	}
	if minutes <= 0 {
		return "eligible", ""
	}
	published, err := time.Parse(time.RFC3339Nano, release.Published)
	if release.Published == "" || err != nil || policy.AssessedAt.IsZero() {
		return unknown, "release_age_unknown"
	}
	if published.Add(time.Duration(minutes) * time.Minute).After(policy.AssessedAt) {
		return "ineligible", "release_too_new"
	}
	return "eligible", ""
}
