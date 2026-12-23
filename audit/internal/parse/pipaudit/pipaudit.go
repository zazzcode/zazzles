// Package pipaudit reads pip-audit JSON reports for validated requirements inputs.
package pipaudit

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

type dependency struct {
	Name            string `json:"name"`
	Version         string `json:"version"`
	Skip            string `json:"skip_reason"`
	Vulnerabilities []struct {
		ID      string   `json:"id"`
		Aliases []string `json:"aliases"`
		Fixes   []string `json:"fix_versions"`
	} `json:"vulns"`
}

// Reported lists the releases that the report audited, by ReleaseKey, and the packages it skipped
// with a reason of its own, by name. ok is false when the report cannot be read.
func Reported(raw []byte) (audited, skipped map[string]bool, ok bool) {
	var report struct {
		Dependencies []dependency `json:"dependencies"`
	}
	if json.Unmarshal(raw, &report) != nil || report.Dependencies == nil {
		return nil, nil, false
	}
	audited, skipped = map[string]bool{}, map[string]bool{}
	for _, d := range report.Dependencies {
		// A skipped package has no version.
		if name := model.PythonPackage(d.Name); d.Skip == "" {
			audited[ReleaseKey(name, d.Version)] = true
		} else {
			skipped[name] = true
		}
	}
	return audited, skipped, true
}

// ReleaseKey is one release of a package, however its version is written.
func ReleaseKey(name, version string) string { return name + " " + model.PythonVersionKey(version) }

// Read returns valid records even when another dependency could not be audited.
func Read(raw []byte, scope string) ([]model.Library, error) {
	var report struct {
		Dependencies []dependency `json:"dependencies"`
	}
	if json.Unmarshal(raw, &report) != nil || report.Dependencies == nil {
		return nil, errors.New("invalid pip-audit JSON: expected a dependencies array")
	}
	libraries := []model.Library{}
	var skipped []string
	for _, d := range report.Dependencies {
		name := model.PythonPackage(d.Name)
		if d.Skip != "" {
			if name == "" {
				name = "unidentified package"
			}
			skipped = append(skipped, name)
			continue
		}
		if name == "" || !model.IsPythonVersion(d.Version) || d.Vulnerabilities == nil {
			return nil, errors.New("invalid pip-audit dependency record")
		}
		l := model.Library{Name: name, Version: d.Version, Scope: scope, Paths: []model.Path{}, PythonVersion: true, DirectnessUnknown: true}
		for _, v := range d.Vulnerabilities {
			if len(model.PythonAdvisoryIDs(v.ID)) != 1 {
				return nil, errors.New("invalid pip-audit advisory ID")
			}
			ids := model.PythonAdvisoryIDs(append([]string{v.ID}, v.Aliases...)...)
			fixes := []string{}
			var evidence *model.PythonFixEvidence
			for _, fix := range v.Fixes {
				if model.IsPythonVersion(fix) {
					fixes = append(fixes, fix)
				} else {
					evidence = &model.PythonFixEvidence{Incomplete: true}
				}
			}
			slices.SortFunc(fixes, func(a, b string) int { n, _ := model.ComparePythonVersions(a, b); return n })
			l.Advisories = append(l.Advisories, model.Advisory{IDs: ids, Severity: "unknown", Source: "pip-audit", FixVersions: slices.Compact(fixes), PythonFix: evidence})
		}
		if len(l.Advisories) > 0 {
			libraries = append(libraries, l)
		}
	}
	libraries = model.MergePythonLibraries(libraries, "all")
	if len(skipped) > 0 {
		slices.Sort(skipped)
		return libraries, errors.New("pip-audit skipped packages: " + model.CleanText(strings.Join(slices.Compact(skipped), ", ")))
	}
	return libraries, nil
}
