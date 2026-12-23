// Package osvscanner reads OSV-Scanner v2 JSON from a single lockfile: Python lockfiles here,
// Node lockfiles in npm.go. Both share the record decoding.
package osvscanner

import (
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

type pkg struct {
	Name      string `json:"name"`
	Version   string `json:"version"`
	Ecosystem string `json:"ecosystem"`
	Commit    string `json:"commit"`
}

type event struct {
	Introduced   string `json:"introduced"`
	Fixed        string `json:"fixed"`
	LastAffected string `json:"last_affected"`
	Limit        string `json:"limit"`
}

type vulnerability struct {
	ID       string   `json:"id"`
	Aliases  []string `json:"aliases"`
	Summary  string   `json:"summary"`
	Affected []struct {
		Package pkg `json:"package"`
		Ranges  []struct {
			Type   string  `json:"type"`
			Events []event `json:"events"`
		} `json:"ranges"`
		Versions []string `json:"versions"`
	} `json:"affected"`
}

type finding struct {
	Package         pkg             `json:"package"`
	Vulnerabilities []vulnerability `json:"vulnerabilities"`
	Groups          []struct {
		IDs     []string `json:"ids"`
		Aliases []string `json:"aliases"`
		Score   string   `json:"max_severity"`
	} `json:"groups"`
}

type result struct {
	Source struct {
		Type string `json:"type"`
	} `json:"source"`
	Packages []finding `json:"packages"`
}

// results decodes the envelope: at most one result, for one lockfile.
func results(raw []byte) ([]result, bool) {
	var out struct {
		Results []result `json:"results"`
	}
	if json.Unmarshal(raw, &out) != nil || out.Results == nil || len(out.Results) > 1 {
		return nil, false
	}
	return out.Results, true
}

// advisory decodes one vulnerability of a package: its IDs and aliases with those of its group,
// and the group's severity.
func advisory(f finding, v vulnerability) (model.Advisory, error) {
	if len(model.PythonAdvisoryIDs(v.ID)) != 1 {
		return model.Advisory{}, errors.New("invalid OSV-Scanner advisory ID")
	}
	a := model.Advisory{IDs: append([]string{v.ID}, v.Aliases...), Severity: "unknown", Source: "osv-scanner"}
	for _, group := range f.Groups {
		if slices.Contains(group.IDs, v.ID) {
			a.IDs = append(a.IDs, group.IDs...)
			a.IDs = append(a.IDs, group.Aliases...)
			a.Severity, a.CVSS = severity(group.Score)
		}
	}
	a.IDs = model.PythonAdvisoryIDs(a.IDs...)
	return a, nil
}

// Read labels Pipfile development-only packages from the saved lockfile.
func Read(raw, lock []byte, filename string) ([]model.Library, error) {
	found, ok := results(raw)
	if !ok {
		return nil, errors.New("invalid OSV-Scanner JSON: expected results for one Python lockfile")
	}
	dev := map[string]bool{}
	if filename == "Pipfile.lock" {
		var groups struct {
			Default map[string]json.RawMessage `json:"default"`
			Develop map[string]json.RawMessage `json:"develop"`
		}
		if json.Unmarshal(lock, &groups) != nil || groups.Default == nil && groups.Develop == nil {
			return nil, errors.New("invalid Pipfile.lock groups")
		}
		for name := range groups.Develop {
			dev[model.PythonPackage(name)] = true
		}
		for name := range groups.Default {
			delete(dev, model.PythonPackage(name))
		}
	}
	libraries := []model.Library{}
	for _, result := range found {
		if result.Source.Type != "lockfile" || result.Packages == nil {
			return nil, errors.New("invalid OSV-Scanner lockfile result")
		}
		for _, f := range result.Packages {
			name := model.PythonPackage(f.Package.Name)
			if f.Package.Ecosystem != "PyPI" || name == "" || !model.IsPythonVersion(f.Package.Version) || len(f.Vulnerabilities) == 0 {
				return nil, errors.New("invalid OSV-Scanner Python package record")
			}
			l := model.Library{Name: name, Version: f.Package.Version, Scope: "prod", Paths: []model.Path{}, PythonVersion: true, DirectnessUnknown: true}
			if dev[name] {
				l.Scope = "dev"
			}
			for _, v := range f.Vulnerabilities {
				a, err := advisory(f, v)
				if err != nil {
					return nil, err
				}
				evidence, ranged := fixEvidence(v, name)
				a.PythonFix = evidence
				if ranged {
					a.ToolRanges = []model.ToolRange{{Python: evidence}}
				}
				l.Advisories = append(l.Advisories, a)
			}
			libraries = append(libraries, l)
		}
	}
	return model.MergePythonLibraries(libraries, "all"), nil
}

func severity(value string) (string, *model.CVSS) {
	score, err := strconv.ParseFloat(value, 64)
	switch {
	case err != nil || !(score >= 0 && score <= 10):
		return "unknown", nil
	case score >= 9:
		return "critical", &model.CVSS{Score: score}
	case score >= 7:
		return "high", &model.CVSS{Score: score}
	case score >= 4:
		return "moderate", &model.CVSS{Score: score}
	default:
		return "low", &model.CVSS{Score: score}
	}
}

// fixEvidence reads the record's entries for the package. It also reports whether there is one,
// each gives a version range and every version range can be read. Commits beside one do not matter.
func fixEvidence(v vulnerability, name string) (*model.PythonFixEvidence, bool) {
	e := &model.PythonFixEvidence{}
	named, readable := false, true
	for _, a := range v.Affected {
		if !strings.EqualFold(a.Package.Ecosystem, "PyPI") || model.PythonPackage(a.Package.Name) != name {
			continue
		}
		named = true
		ranged := false
		for _, version := range a.Versions {
			if !model.IsPythonVersion(version) {
				e.Incomplete = true
				continue
			}
			e.Affected = append(e.Affected, version)
		}
		for _, r := range a.Ranges {
			if len(r.Events) == 0 || r.Type != "ECOSYSTEM" && r.Type != "SEMVER" {
				e.Incomplete = true
				readable = readable && r.Type == "GIT"
				continue
			}
			ranged = true
			var start string
			for _, v := range r.Events {
				close, end := "", ""
				switch {
				case v.Introduced != "" && start == "" && v.Fixed == "" && v.Limit == "" && v.LastAffected == "":
					start = v.Introduced
					continue
				case v.Fixed != "" && v.Introduced == "" && v.Limit == "" && v.LastAffected == "":
					close, end = "fixed", v.Fixed
				case v.LastAffected != "" && v.Introduced == "" && v.Fixed == "" && v.Limit == "":
					close, end = "last_affected", v.LastAffected
				case v.Limit != "" && v.Introduced == "" && v.Fixed == "" && v.LastAffected == "":
					close, end = "limit", v.Limit
				}
				order, known := model.ComparePythonVersions(start, end)
				if !known || order > 0 && start != "0" {
					e.Incomplete, readable = true, false
				} else {
					e.Intervals = append(e.Intervals, model.PythonInterval{Introduced: start, End: end, Close: close})
				}
				start = ""
			}
			if start != "" {
				e.Intervals = append(e.Intervals, model.PythonInterval{Introduced: start})
			}
		}
		readable = readable && ranged
	}
	return e, named && readable
}
