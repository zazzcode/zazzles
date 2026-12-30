package facts

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// namedLimit is how many advisories a reason names. The rest are counted.
const namedLimit = 3

// withoutClearing is the step for a copy that no listed release clears of every advisory. It names the best
// one: the release with the fewest advisories, those in doubt after those that are certain. "No release has
// a fix" is true only when the copy's own advisories name every newer release for certain. Otherwise the
// reason names what stands in the way:
//   - release_not_listed: an advisory names a release as its fix, and the list that was read lacks it.
//   - affected_release: an advisory names the release.
//   - advisory_range_unknown: none names it for certain, and one does not settle it.
func (s *coordinatedSearch) withoutClearing(copy RecommendationCopy, versions []string, snapshot ReleaseSnapshot) RecommendationStep {
	own := s.ownAdvisories(copy)
	step := RecommendationStep{Action: "upgrade-blocked", Package: copy.Name, Location: copy.Location}
	if fix := s.unlistedFix(copy, own, snapshot); fix != "" {
		step.Target, step.Reason = fix, strings.TrimSuffix("release_not_listed:"+snapshot.Fetched, ":")
		return step
	}
	var best rating
	for _, version := range slices.Backward(versions) {
		release := snapshot.Releases[version]
		if !s.newer(copy.Version, version) || !s.policy.Stable(version) || s.neverTarget(release) {
			continue
		}
		if r := s.rate(copy.Name, version, own); step.Release == nil || r.before(best) {
			best, step.Release = r, &StepRelease{Version: version, NamedBy: r.namedBy}
		}
	}
	if step.Release == nil || best.notFixed > 0 {
		step.Action, step.Reason = "replace", "no_clearing_release"
		if step.Release != nil && best.notFixed == len(own) {
			step.Release = nil // It fixes nothing.
		}
		return step
	}
	step.Target, step.Reason = step.Release.Version, "affected_release:"+firstNamed(best.namedBy, false)
	if best.certain == 0 {
		step.Reason = strings.TrimSuffix("advisory_range_unknown:"+firstNamed(best.namedBy, true), ":")
	}
	return step
}

// rating is what the advisories say of one release: how many name it for certain, and how many of those
// are the copy's own.
type rating struct {
	namedBy           []StepAdvisory
	certain, notFixed int
}

func (r rating) before(o rating) bool {
	return cmp.Or(cmp.Compare(min(r.notFixed, 1), min(o.notFixed, 1)), cmp.Compare(r.certain, o.certain), cmp.Compare(len(r.namedBy), len(o.namedBy))) < 0
}

// unlistedFix is the lowest release that an advisory names as its fix, that no advisory names as affected
// and that the list of releases lacks, or "".
func (s *coordinatedSearch) unlistedFix(copy RecommendationCopy, own map[string]bool, snapshot ReleaseSnapshot) string {
	lowest := ""
	for _, entry := range s.publishedEntries[copy.Name] {
		for _, r := range entry.entry.Ranges {
			for _, event := range r.Events {
				fix := event.Fixed
				if _, listed := snapshot.Releases[fix]; fix == "" || r.Type == "GIT" || listed || !s.newer(copy.Version, fix) || !s.policy.Stable(fix) ||
					lowest != "" && !s.newer(fix, lowest) {
					continue
				}
				if len(s.rate(copy.Name, fix, own).namedBy) == 0 {
					lowest = fix
				}
			}
		}
	}
	return lowest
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

// rate asks every advisory of a package about one of its releases.
func (s *candidateSearch) rate(name, version string, own map[string]bool) rating {
	var out rating
	note := func(id, severity, status string, mine bool) {
		if severity == "medium" { // The word of the ordering, where the tools and the publishers write "moderate".
			severity = "moderate"
		}
		switch status {
		case rejected:
			if out.certain++; mine {
				out.notFixed++
			}
		case unknown:
		default:
			return
		}
		out.namedBy = append(out.namedBy, StepAdvisory{ID: id, Severity: severity, Undecided: status == unknown})
	}
	published := map[string][]publishedEntry{}
	for _, entry := range s.publishedEntries[name] {
		published[entry.id] = append(published[entry.id], entry)
	}
	if pkg := s.packages[name]; pkg != nil {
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
			note(advisory.shown, advisory.severity, status, own[id])
		}
	}
	for id, entries := range published {
		note(id, entries[0].severity, s.statusOf(entries, version), false)
	}
	slices.SortFunc(out.namedBy, func(a, b StepAdvisory) int { return strings.Compare(a.ID, b.ID) })
	return out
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

// firstNamed lists the first advisories that are, or are not, in doubt.
func firstNamed(all []StepAdvisory, undecided bool) string {
	var ids []string
	for _, a := range all {
		if a.Undecided == undecided {
			ids = append(ids, a.ID)
		}
	}
	if more := len(ids) - namedLimit; more > 0 {
		return fmt.Sprintf("%s and %d more", strings.Join(ids[:namedLimit], ", "), more)
	}
	return strings.Join(ids, ", ")
}
