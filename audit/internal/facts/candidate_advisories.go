package facts

import (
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

func (s *candidateSearch) classifyOSV(name, version string) (affected, known bool) {
	known = true
	for _, entry := range s.osv[name] {
		if len(entry.Ranges) == 0 && len(entry.Versions) == 0 {
			known = false
		}
		for _, exact := range entry.Versions {
			if !s.validVersion(exact) {
				known = false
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
