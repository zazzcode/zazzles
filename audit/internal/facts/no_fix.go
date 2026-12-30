package facts

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// namedLimit is how many advisories a reason names. The rest are counted.
const namedLimit = 3

// withoutClearing is the step for a copy that no newer release clears of every advisory. "No release has
// a fix" is true only when the copy's own advisories name every one of them. Otherwise the step names the
// highest release that is best for the copy, and the advisories that stand in the way:
//   - affected_release: the release fixes the copy, and another advisory names it.
//   - advisory_range_unknown: no advisory names the release for certain, and one does not settle it.
func (s *coordinatedSearch) withoutClearing(copy RecommendationCopy, versions []string, snapshot ReleaseSnapshot) RecommendationStep {
	own := s.ownAdvisories(copy)
	target, reason, rank := "", "", 0
	for _, version := range slices.Backward(versions) {
		release := snapshot.Releases[version]
		if !s.newer(copy.Version, version) || !s.policy.Stable(version) || release.Deprecated != nil && *release.Deprecated {
			continue
		}
		certain, doubtful, fixes := s.namedBy(copy.Name, version, own)
		found, code, by := 0, "", certain
		switch {
		case len(certain)+len(doubtful) == 0:
		case len(certain) == 0:
			found, code, by = 2, "advisory_range_unknown", doubtful
		case fixes:
			found, code = 1, "affected_release"
		}
		if found > rank {
			target, reason, rank = version, code+":"+firstNamed(by), found
		}
	}
	if rank > 0 {
		return RecommendationStep{Action: "upgrade-blocked", Package: copy.Name, Location: copy.Location, Target: target, Reason: reason}
	}
	return RecommendationStep{Action: "replace", Package: copy.Name, Location: copy.Location, Reason: "no_clearing_release"}
}

// ownAdvisories are the IDs of the advisories that name the installed copy, as the audit tool keyed them.
func (s *candidateSearch) ownAdvisories(copy RecommendationCopy) map[string]bool {
	own := map[string]bool{}
	if pkg := s.packages[copy.Name]; pkg != nil && copy.Record != nil {
		for _, record := range pkg.versions[copy.Record.Version] {
			maps.Copy(own, record.advisory)
		}
	}
	return own
}

// namedBy lists the advisories that name a release of a package for certain, and those that do not settle
// it. fixes says that none of own is among either of them.
func (s *candidateSearch) namedBy(name, version string, own map[string]bool) (certain, doubtful []string, fixes bool) {
	fixes = true
	note := func(id string, status string, mine bool) {
		switch status {
		case rejected:
			certain = append(certain, id)
		case unknown:
			doubtful = append(doubtful, id)
		default:
			return
		}
		fixes = fixes && !mine
	}
	published := map[string][]publishedEntry{}
	for _, entry := range s.publishedEntries[name] {
		published[entry.id] = append(published[entry.id], entry)
	}
	pkg := s.packages[name]
	if pkg != nil {
		for id, advisory := range pkg.advisory {
			// The rule for all advisories, asked for one.
			one := &candidateSearch{policy: s.policy, match: s.match, exactFixes: s.exactFixes, advisoryOSV: s.advisoryOSV,
				packages: map[string]*packageEvidence{name: {advisory: map[string]advisoryEvidence{id: advisory}}}}
			status, _ := one.classifyVersion(Copy{Name: name}, version)
			for other := range advisory.ids {
				if status != rejected {
					status = worseStatus(status, s.statusOf(published[other], version))
				}
				delete(published, other)
			}
			note(id, status, own[id])
		}
	}
	for id, entries := range published {
		note(id, s.statusOf(entries, version), false)
	}
	slices.Sort(certain)
	slices.Sort(doubtful)
	return certain, doubtful, fixes
}

// statusOf is what the published entries of one advisory say about a version.
func (s *candidateSearch) statusOf(entries []publishedEntry, version string) string {
	status := clears
	for _, e := range entries {
		switch named, known := s.classifyEntries([]model.OSVAffected{e.entry}, version); {
		case named && !e.undecided:
			return rejected
		case named || !known:
			status = unknown
		}
	}
	return status
}

func worseStatus(a, b string) string {
	for _, status := range []string{rejected, unknown} {
		if a == status || b == status {
			return status
		}
	}
	return clears
}

func firstNamed(ids []string) string {
	if more := len(ids) - namedLimit; more > 0 {
		return fmt.Sprintf("%s and %d more", strings.Join(ids[:namedLimit], ", "), more)
	}
	return strings.Join(ids, ", ")
}
