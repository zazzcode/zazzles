package facts

import (
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// AboveLastAffected returns the last affected version an advisory's OSV entries give for the
// release line at or below version, when version is outside every entry. It returns "" when an
// entry is missing or undecided, or when no range below version ends in last_affected.
func AboveLastAffected(policy VersionPolicy, entries []model.OSVAffected, version string) string {
	s := &candidateSearch{policy: &policy}
	if len(entries) == 0 || !policy.Reads(version) {
		return ""
	}
	last := ""
	for _, entry := range entries {
		entry.Ranges = besideVersionRange(entry)
		if len(entry.Ranges) == 0 {
			// A list of versions has no end: a later release can be missing from it.
			return ""
		}
		if affected, known := s.classifyEntries([]model.OSVAffected{entry}, version); affected || !known {
			return ""
		}
		for _, scope := range entry.Ranges {
			for _, event := range scope.Events {
				end := event.LastAffected
				if policy.Valid(end) && policy.Compare(end, version) < 0 && (last == "" || policy.Compare(end, last) > 0) {
					last = end
				}
			}
		}
	}
	return last
}

// OSVRangesHold reports whether every OSV entry has a version range and one of them holds the
// version. A version that only a list names shows that the ranges miss affected releases.
func OSVRangesHold(policy VersionPolicy, entries []model.OSVAffected, version string) bool {
	held := false
	for _, entry := range entries {
		ranged := false
		for _, class := range ClassifyOSVRanges(policy, entry, version) {
			ranged = ranged || versionRange(class.Range.Type)
			held = held || class.Affected
		}
		if !ranged {
			return false
		}
	}
	return held
}

// PythonAdvisoryRange writes an advisory's OSV entries as a version specifier. It returns "" when
// an entry is missing or undecided, or when no range has an end.
func PythonAdvisoryRange(policy VersionPolicy, entries []model.OSVAffected) string {
	evidence := &model.PythonFixEvidence{}
	ended := false
	var versions []string
	for _, entry := range entries {
		entry.Ranges = besideVersionRange(entry)
		if len(entry.Ranges) == 0 {
			return ""
		}
		for _, class := range ClassifyOSVRanges(policy, entry, "") {
			if class.State != RangeValid {
				return ""
			}
			interval := model.PythonInterval{}
			for _, event := range class.Range.Events {
				if event.Introduced != "" {
					interval = model.PythonInterval{Introduced: event.Introduced}
					continue
				}
				ended = true
				switch {
				case event.Fixed != "":
					interval.End, interval.Close = event.Fixed, "fixed"
				case event.LastAffected != "":
					interval.End, interval.Close = event.LastAffected, "last_affected"
				default:
					interval.End, interval.Close = event.Limit, "limit"
				}
				evidence.Intervals = append(evidence.Intervals, interval)
				interval = model.PythonInterval{}
			}
			if interval.Introduced != "" {
				evidence.Intervals = append(evidence.Intervals, interval)
			}
		}
		versions = append(versions, entry.Versions...)
	}
	if !ended {
		return ""
	}
	ranges := model.PythonAdvisorySpecifier(model.Advisory{PythonFix: evidence})
	for _, version := range versions {
		if !policy.Valid(version) {
			return ""
		}
		// Only a listed version outside the ranges adds to them.
		if affected, known := policy.Match(version, ranges); !known {
			return ""
		} else if !affected && !slices.Contains(evidence.Affected, version) {
			evidence.Affected = append(evidence.Affected, version)
		}
	}
	return model.PythonAdvisorySpecifier(model.Advisory{PythonFix: evidence})
}
