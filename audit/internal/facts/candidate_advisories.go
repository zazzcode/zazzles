package facts

import (
	"reflect"
	"regexp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func candidateOSV(project model.Project) map[string][]model.OSVAffected {
	result := make(map[string][]model.OSVAffected)
	ecosystem := "npm"
	switch project.Ecosystem {
	case "python":
		ecosystem = "PyPI"
	case "php":
		ecosystem = "Packagist"
	}
	for _, library := range project.Libraries {
		for _, advisory := range library.Advisories {
			if advisory.Enrichment == nil || advisory.Enrichment.OSV == nil {
				continue
			}
			for _, affected := range advisory.Enrichment.OSV.Affected {
				name := affected.Package
				if ecosystem == "PyPI" {
					name = model.PythonPackage(name)
				}
				if ecosystem == "Packagist" {
					name = strings.ToLower(name)
				}
				if strings.EqualFold(affected.Ecosystem, ecosystem) && name != "" {
					result[name] = append(result[name], affected)
				}
			}
		}
	}
	return result
}

// loadAdvisories makes a package's published advisories visible to classification, so every
// release Audit names is checked against every advisory for the package and not only those
// found on installed copies. It loads the release snapshot of one locked copy of the name.
func (s *candidateSearch) loadAdvisories(name string) {
	if s.policy == nil || s.source == nil || name == "" || s.advisoriesLoaded[name] {
		return
	}
	for _, location := range s.graph.byName[name] {
		node := s.graph.nodes[location]
		node.Location = location
		if node.Public {
			s.snapshot(node)
			break
		}
	}
	if s.advisoriesLoaded == nil {
		s.advisoriesLoaded = make(map[string]bool)
	}
	s.advisoriesLoaded[name] = true
}

// mergeAdvisories adds a package's published advisories to the entries classifyOSV consults.
// An entry the installed copies' advisories already carry is not added twice. GIT ranges
// describe commits, so they are dropped when the entry has a SEMVER or ECOSYSTEM range or
// explicit versions; an entry with neither stays unknown.
func (s *candidateSearch) mergeAdvisories(name string, snapshot ReleaseSnapshot) {
	if s.policy == nil || len(snapshot.Advisories) == 0 || s.advisoriesLoaded[name] {
		return
	}
	if s.advisoriesLoaded == nil {
		s.advisoriesLoaded = make(map[string]bool)
	}
	s.advisoriesLoaded[name] = true
	if s.osv == nil {
		s.osv = make(map[string][]model.OSVAffected)
	}
	for _, advisory := range snapshot.Advisories {
		for _, entry := range advisory.Affected {
			var ranges []model.OSVRange
			for _, scope := range entry.Ranges {
				if slices.Contains([]string{"SEMVER", "ECOSYSTEM"}, scope.Type) {
					ranges = append(ranges, scope)
				}
			}
			if len(ranges) > 0 || len(entry.Versions) > 0 {
				entry.Ranges = ranges
			}
			if !slices.ContainsFunc(s.osv[name], func(have model.OSVAffected) bool { return reflect.DeepEqual(have, entry) }) {
				s.osv[name] = append(s.osv[name], entry)
			}
		}
	}
}

func (s *candidateSearch) classifyOSV(name, version string) (affected, known bool) {
	known = true
	for _, entry := range s.osv[name] {
		if len(entry.Ranges) == 0 && len(entry.Versions) == 0 {
			known = false
		}
		for _, exact := range entry.Versions {
			if !s.validVersion(exact) {
				// A stable candidate never equals a listed pre-release.
				if _, pre := s.preRelease(exact); !pre || !s.policy.Stable(version) {
					known = false
				}
				continue
			}
			if s.policy.Compare(exact, version) == 0 {
				return true, true
			}
		}
		for _, scope := range entry.Ranges {
			if !slices.Contains([]string{"SEMVER", "ECOSYSTEM"}, scope.Type) {
				known = false
				continue
			}
			hit, complete := s.osvInterval(version, scope.Events)
			if hit {
				return true, true
			}
			known = known && complete
		}
	}
	return false, known
}

func (s *candidateSearch) osvInterval(version string, events []model.OSVRangeEvent) (bool, bool) {
	if len(events) == 0 {
		return false, false
	}
	start := ""
	for _, event := range events {
		event = s.osvEvent(event)
		if event.Introduced != "" {
			if start != "" || event.Fixed != "" || event.LastAffected != "" || event.Limit != "" ||
				event.Introduced != "0" && !s.validVersion(event.Introduced) {
				return false, false
			}
			start = event.Introduced
			continue
		}
		end, closed := "", 0
		for _, v := range []string{event.Fixed, event.LastAffected, event.Limit} {
			if v != "" {
				end = v
				closed++
			}
		}
		if start == "" || closed != 1 || !s.validVersion(end) ||
			start != "0" && s.policy.Compare(start, end) > 0 {
			return false, false
		}
		order := s.policy.Compare(version, end)
		if (start == "0" || s.policy.Compare(version, start) >= 0) && (order < 0 || order == 0 && event.LastAffected != "") {
			return true, true
		}
		start = ""
	}
	return start == "0" || start != "" && s.policy.Compare(version, start) >= 0, true
}

// osvEvent normalizes an advisory bound that the version policy cannot parse but whose order
// against the stable releases the evaluator proposes is exact. An npm bound written with fewer
// than three numeric parts, such as `introduced: "13.0"`, is ordered as `13.0.0`. A pre-release
// bound in an ecosystem whose policy admits only stable releases, such as Composer's
// `6.0.0-BETA1`, orders every stable release exactly as its base release does, so
// `introduced: "6.0.0-BETA1"` becomes `6.0.0` and `last_affected: "6.4.0-RC1"` becomes
// `fixed: "6.4.0"`. Any other unparseable bound keeps the interval incomplete.
func (s *candidateSearch) osvEvent(event model.OSVRangeEvent) model.OSVRangeEvent {
	bound := func(v string) (string, bool) {
		if v == "" || v == "0" || s.validVersion(v) {
			return v, false
		}
		if s.policy.NPM {
			return completeSemver(v), false
		}
		if base, ok := s.preRelease(v); ok {
			return base, true
		}
		return v, false
	}
	event.Introduced, _ = bound(event.Introduced)
	event.Fixed, _ = bound(event.Fixed)
	event.Limit, _ = bound(event.Limit)
	if last, pre := bound(event.LastAffected); pre {
		event.LastAffected, event.Fixed = "", last
	} else {
		event.LastAffected = last
	}
	return event
}

func completeSemver(v string) string {
	parts := strings.Split(v, ".")
	if len(parts) > 2 || slices.ContainsFunc(parts, func(part string) bool {
		return part == "" || strings.Trim(part, "0123456789") != "" || len(part) > 1 && part[0] == '0'
	}) {
		return v
	}
	for len(parts) < 3 {
		parts = append(parts, "0")
	}
	return strings.Join(parts, ".")
}

var preReleaseVersion = regexp.MustCompile(`^(?i)(v?[0-9]+(?:\.[0-9]+){0,3})[-_.]?(?:alpha|a|beta|b|rc|dev)(?:[-_.]?[0-9]+)*$`)

// preRelease returns the base release of a pre-release version in an ecosystem whose policy
// admits only stable releases. Every pre-release orders below its base release.
func (s *candidateSearch) preRelease(v string) (string, bool) {
	if s.policy == nil || s.policy.NPM {
		return "", false
	}
	match := preReleaseVersion.FindStringSubmatch(v)
	if match == nil || !s.validVersion(match[1]) {
		return "", false
	}
	return match[1], true
}

func candidateExactFixes(project model.Project) map[string]map[string][]string {
	if project.Ecosystem != "python" {
		return nil
	}
	result := make(map[string]map[string][]string)
	for _, library := range project.Libraries {
		for _, advisory := range library.Advisories {
			if advisory.PythonFix != nil && advisory.PythonFix.Incomplete || len(advisory.FixVersions) == 0 {
				continue
			}
			if result[library.Name] == nil {
				result[library.Name] = make(map[string][]string)
			}
			id := originalAdvisoryID(advisory.IDs)
			result[library.Name][id] = append(result[library.Name][id], advisory.FixVersions...)
		}
	}
	return result
}

// proposedAdvisories checks captured evidence for an exact release even when
// its installed controller or intermediate is outside the affected copy set.
func (s *candidateSearch) proposedAdvisories(node Node, version string) (string, string) {
	s.loadAdvisories(node.Name)
	if s.packages[node.Name] != nil {
		return s.classifyVersion(Copy{Name: node.Name}, version)
	}
	affected, known := s.classifyOSV(node.Name, version)
	switch {
	case affected:
		return rejected, "affected_release"
	case !known:
		return unknown, "advisory_range_unknown"
	default:
		return clears, ""
	}
}
