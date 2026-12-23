package model

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
)

var pythonNameSeparators = regexp.MustCompile(`[-_.]+`)
var pythonPackagePattern = regexp.MustCompile(`(?i)^[a-z0-9](?:[a-z0-9._-]*[a-z0-9])?$`)
var pythonAdvisoryPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:-]{0,199}$`)

func PythonPackage(name string) string {
	if !pythonPackagePattern.MatchString(name) {
		return ""
	}
	return pythonNameSeparators.ReplaceAllString(strings.ToLower(name), "-")
}

func PythonAdvisoryIDs(ids ...string) []string {
	ids = slices.DeleteFunc(ids, func(id string) bool { return !pythonAdvisoryPattern.MatchString(id) })
	slices.Sort(ids)
	return slices.Compact(ids)
}

// PythonInterval records one affected OSV version interval with its closing event.
type PythonInterval struct {
	Introduced, End, Close string
}

type PythonFixEvidence struct {
	Intervals  []PythonInterval
	Affected   []string
	Incomplete bool
}

func (r PythonInterval) contains(version string) (bool, bool) {
	start, known := ComparePythonVersions(version, r.Introduced)
	if r.Introduced == "0" {
		start = 1 // OSV uses "0" as an unbounded start.
	}
	if !known {
		return false, false
	}
	if r.End == "" {
		return start >= 0, true
	}
	end, known := ComparePythonVersions(version, r.End)
	return start >= 0 && (end < 0 || end == 0 && r.Close == "last_affected"), known
}

// MergePythonLibraries combines advisory aliases and repeated evidence for the same package version.
func MergePythonLibraries(input []Library, scope string) []Library {
	type key struct{ name, version string }
	byVersion := map[key]int{}
	result := []Library{}
	for _, lib := range input {
		k := key{lib.Name, PythonVersionKey(lib.Version)}
		index, ok := byVersion[k]
		if !ok {
			index = len(result)
			byVersion[k] = index
			base := lib
			base.Advisories = nil
			result = append(result, base)
		}
		out := &result[index]
		if lib.Scope == "prod" {
			out.Scope = "prod"
		}
		for _, advisory := range lib.Advisories {
			// Walk again after a merge to handle an alias linking two prior groups.
			for i := 0; i < len(out.Advisories); {
				if sameAdvisory(out.Advisories[i], advisory) {
					advisory = mergePythonAdvisory(out.Advisories[i], advisory)
					out.Advisories = slices.Delete(out.Advisories, i, i+1)
					i = 0
				} else {
					i++
				}
			}
			out.Advisories = append(out.Advisories, advisory)
		}
	}
	records := map[string][]Advisory{}
	for _, l := range result {
		records[l.Name] = append(records[l.Name], l.Advisories...)
	}
	for _, l := range result {
		JoinToolRanges(l.Advisories, records[l.Name])
	}
	result = slices.DeleteFunc(result, func(l Library) bool { return scope != "all" && scope != l.Scope })
	for i := range result {
		result[i].Fix = pythonFix(result[i])
	}
	SortLibraries(result)
	return result
}

func mergePythonAdvisory(a, b Advisory) Advisory {
	a.IDs = PythonAdvisoryIDs(append(slices.Clone(a.IDs), b.IDs...)...)
	a.FixVersions = append(slices.Clone(a.FixVersions), b.FixVersions...)
	slices.Sort(a.FixVersions)
	a.FixVersions = slices.Compact(a.FixVersions)
	if a.PythonFix != nil && b.PythonFix != nil {
		a.PythonFix = &PythonFixEvidence{
			Intervals:  append(slices.Clone(a.PythonFix.Intervals), b.PythonFix.Intervals...),
			Affected:   append(slices.Clone(a.PythonFix.Affected), b.PythonFix.Affected...),
			Incomplete: a.PythonFix.Incomplete || b.PythonFix.Incomplete,
		}
	} else if a.PythonFix == nil {
		a.PythonFix = b.PythonFix
	}
	if len(a.ToolRanges) == 0 || len(b.ToolRanges) == 0 {
		a.ToolRanges = nil
	} else {
		a.ToolRanges = slices.Concat(a.ToolRanges, b.ToolRanges)
	}
	if b.Severity != "unknown" && (a.Severity == "unknown" || SeverityRank(b.Severity) > SeverityRank(a.Severity)) {
		a.Severity, a.CVSS = b.Severity, b.CVSS
	}
	return a
}

func pythonMinimum(a Advisory, installed string) string {
	if a.PythonFix != nil && a.PythonFix.Incomplete {
		return ""
	}
	var min string
	use := func(v string) {
		order, ok := ComparePythonVersions(v, installed)
		if cmpMin, _ := ComparePythonVersions(v, min); ok && order > 0 && (min == "" || cmpMin < 0) {
			min = v
		}
	}
	for _, version := range a.FixVersions {
		use(version)
	}
	if a.PythonFix != nil {
		for _, interval := range a.PythonFix.Intervals {
			if applies, known := interval.contains(installed); known && applies && interval.Close == "fixed" {
				use(interval.End)
			}
		}
	}
	return min
}

func pythonAffected(e *PythonFixEvidence, candidate string) bool {
	return e != nil && (e.Incomplete || e.Holds(candidate))
}

// Holds reports whether a captured interval or listed version holds the candidate. It orders a
// prerelease within an interval, while a specifier such as <2.0 leaves out 2.0rc1.
func (e *PythonFixEvidence) Holds(candidate string) bool {
	for _, interval := range e.Intervals {
		if affected, known := interval.contains(candidate); affected || !known {
			return true
		}
	}
	for _, v := range e.Affected {
		if order, known := ComparePythonVersions(v, candidate); known && order == 0 {
			return true
		}
	}
	return false
}

func pythonFix(l Library) Fix {
	fix := Fix{Package: l.Name, Change: "unknown", Source: "tool", Unresolved: []string{}}
	minimums := make([]string, len(l.Advisories))
	for i, a := range l.Advisories {
		minimums[i] = pythonMinimum(a, l.Version)
		if order, _ := ComparePythonVersions(minimums[i], fix.Target); minimums[i] != "" && (fix.Target == "" || order > 0) {
			fix.Target = minimums[i]
		}
	}
	supported := false
	for i, a := range l.Advisories {
		if minimums[i] == "" || pythonAffected(a.PythonFix, fix.Target) {
			fix.Unresolved = append(fix.Unresolved, a.IDs[0])
		} else {
			supported = true
		}
	}
	slices.Sort(fix.Unresolved)
	fix.Available = supported
	if supported {
		fix.Change = pythonVersionChange(l.Version, fix.Target)
	} else {
		fix.Target = ""
	}
	return fix
}

func comparePythonLibrary(a, b Library) int {
	if a.PythonVersion && b.PythonVersion {
		if order, ok := ComparePythonVersions(a.Version, b.Version); ok && order != 0 {
			return order
		}
		return cmp.Compare(a.Version, b.Version)
	}
	return CompareVersions(a.Version, b.Version)
}

// PythonAdvisorySpecifier translates captured affected intervals into a union.
// Discrete published fix targets are checked separately from affected ranges.
func PythonAdvisorySpecifier(a Advisory) string {
	var union []string
	if e := a.PythonFix; e != nil {
		if e.Incomplete {
			return ""
		}
		for _, interval := range e.Intervals {
			var parts []string
			if interval.Introduced != "0" {
				parts = append(parts, ">="+interval.Introduced)
			}
			if interval.End != "" {
				operator := "<"
				switch interval.Close {
				case "limit", "fixed":
				case "last_affected":
					operator = "<="
				default:
					return ""
				}
				parts = append(parts, operator+interval.End)
			}
			if len(parts) == 0 {
				return "*"
			}
			union = append(union, strings.Join(parts, ","))
		}
		for _, affected := range e.Affected {
			union = append(union, "=="+affected)
		}
	}
	if len(union) == 0 {
		return ""
	}
	slices.Sort(union)
	return strings.Join(slices.Compact(union), " || ")
}
