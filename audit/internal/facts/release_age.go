package facts

import (
	"regexp"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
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
	// NewUnchecked turns the check of new packages off: the project sets overrides, which decide
	// what is installed.
	NewUnchecked bool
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
		if !namePattern(pattern, name) {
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

// namePattern matches a package name against an exclusion pattern the way pnpm does: `*`
// matches any run of characters, including a scope's `/`.
func namePattern(pattern, name string) bool {
	if !strings.Contains(pattern, "*") {
		return pattern == name
	}
	expression := "^" + strings.ReplaceAll(regexp.QuoteMeta(pattern), `\*`, ".*") + "$"
	matched, err := regexp.MatchString(expression, name)
	return err == nil && matched
}

// releaseAge applies the package manager's minimum release age to a candidate release. It
// returns "eligible" when no policy applies.
func (s *candidateSearch) releaseAge(node Node, version string, release Release) (string, string) {
	policy := node.ReleaseAge
	if policy == nil {
		return "eligible", ""
	}
	return policy.Check(node.Name, version, release.Published)
}

// PublishedAffected reports whether a package's published advisories name a version, and whether
// every one of them could be decided for it.
func PublishedAffected(policy VersionPolicy, advisories []PackageAdvisory, version string) (affected, known bool) {
	if !policy.Known() {
		return false, false
	}
	s := &candidateSearch{policy: &policy, match: rangeMatcher(policy.Match)}
	var entries []model.OSVAffected
	for _, a := range advisories {
		entries = append(entries, a.Affected...)
	}
	return s.classifyEntries(entries, version)
}

// minutesFor is the minimum that applies to one release: an exclusion leaves Audit's floor.
func (p ReleaseAgePolicy) minutesFor(name, version string) int {
	if p.excluded(name, version) {
		return min(p.Minutes, p.FloorMinutes)
	}
	return p.Minutes
}

// InstallableAt is when a release published at the given time reaches a minimum release age, "" when
// that cannot be told.
func InstallableAt(published string, minutes int) string {
	at, err := time.Parse(time.RFC3339, published)
	if err != nil || minutes <= 0 {
		return ""
	}
	return at.Add(time.Duration(minutes) * time.Minute).UTC().Format(time.RFC3339Nano)
}

// Check applies the policy to one release by its publish time: "eligible", "ineligible" or
// "unknown", with the reason of the last two.
func (p ReleaseAgePolicy) Check(name, version, publishTime string) (string, string) {
	minutes := p.minutesFor(name, version)
	if minutes <= 0 {
		return "eligible", ""
	}
	published, err := time.Parse(time.RFC3339Nano, publishTime)
	if publishTime == "" || err != nil || p.AssessedAt.IsZero() {
		return unknown, "release_age_unknown"
	}
	if published.Add(time.Duration(minutes) * time.Minute).After(p.AssessedAt) {
		return "ineligible", "release_too_new"
	}
	return "eligible", ""
}
