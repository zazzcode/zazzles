// Package npm reads npm audit v2 reports and locates their affected lockfile entries.
package npm

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

type report struct {
	Version         int                       `json:"auditReportVersion"`
	Vulnerabilities map[string]*vulnerability `json:"vulnerabilities"`
	Metadata        struct {
		Vulnerabilities map[string]*int `json:"vulnerabilities"`
	} `json:"metadata"`
	Error json.RawMessage `json:"error"`
}

type vulnerability struct {
	Name     string            `json:"name"`
	Severity string            `json:"severity"`
	Direct   *bool             `json:"isDirect"`
	Range    string            `json:"range"`
	Nodes    []string          `json:"nodes"`
	Via      []json.RawMessage `json:"via"`
	Effects  []string          `json:"effects"`
	Fix      json.RawMessage   `json:"fixAvailable"`
}

type advisory struct {
	Source   int      `json:"source"`
	Name     string   `json:"name"`
	Title    string   `json:"title"`
	URL      string   `json:"url"`
	Severity string   `json:"severity"`
	CWE      []string `json:"cwe"`
	CVSS     *struct {
		Score  float64 `json:"score"`
		Vector string  `json:"vectorString"`
	} `json:"cvss"`
	Range string `json:"range"`
}

type fixTarget struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type packageAdvisory struct {
	name string
	model.Advisory
}

var githubAdvisory = regexp.MustCompile(`^https://github\.com/advisories/(GHSA-[a-zA-Z0-9]+-[a-zA-Z0-9]+-[a-zA-Z0-9]+)$`)

// Read normalizes one npm pass using the captured lockfile and discovered members.
func Read(data, lockBytes []byte, members []string, production bool) ([]model.Library, []string, error) {
	return read(data, lockBytes, members, production, false)
}

// ReadLegacyGraphLimits reproduces historical traversal counts to authenticate
// old enriched findings during explicit re-evaluation.
func ReadLegacyGraphLimits(data, lockBytes []byte, members []string, production bool) ([]model.Library, []string, error) {
	return read(data, lockBytes, members, production, true)
}

func read(data, lockBytes []byte, members []string, production, legacyLimits bool) ([]model.Library, []string, error) {
	src, err := readReport(data)
	if err != nil {
		return nil, nil, err
	}
	lock, err := readLockfile(lockBytes)
	if err != nil {
		return nil, nil, err
	}
	affected := map[string]bool{}
	advisories := map[string][]packageAdvisory{}
	for name, vuln := range src.Vulnerabilities {
		advisories[name], err = readEntry(name, vuln, affected)
		if err != nil {
			return nil, nil, err
		}
	}
	if len(members) == 0 {
		members = []string{"."}
	}
	paths, missing, visits := findPaths(lock, members, affected, production)
	if legacyLimits {
		missing = visits
	}
	limits := map[string]bool{}
	if missing > 0 && lock.Version > 1 {
		limits[fmt.Sprintf("npm dependency graph skipped %d missing or unsupported edges", missing)] = true
	}
	libraries := []model.Library{}
	for _, name := range slices.Sorted(maps.Keys(advisories)) {
		if len(advisories[name]) == 0 {
			continue
		}
		libraries = append(libraries, records(src.Vulnerabilities[name], advisories[name], lock, paths, src.Vulnerabilities, limits)...)
	}
	if len(libraries) == 0 && len(src.Vulnerabilities) != 0 {
		return nil, nil, errors.New("npm vulnerability entries did not establish an affected advisory")
	}
	model.SortLibraries(libraries)
	return libraries, slices.Sorted(maps.Keys(limits)), nil
}

func readReport(data []byte) (report, error) {
	var src report
	if json.Unmarshal(data, &src) != nil || src.Version != 2 || src.Vulnerabilities == nil ||
		src.Metadata.Vulnerabilities == nil || len(src.Error) > 0 && string(src.Error) != "null" {
		return report{}, errors.New("unrecognized npm audit report or tool error")
	}
	for _, count := range src.Metadata.Vulnerabilities {
		if count == nil || *count < 0 || *count > 0 && len(src.Vulnerabilities) == 0 {
			return report{}, errors.New("invalid npm vulnerability counts")
		}
	}
	return src, nil
}

func readEntry(name string, v *vulnerability, affected map[string]bool) ([]packageAdvisory, error) {
	if v == nil || model.CleanText(name) == "" || v.Name != name || v.Direct == nil || v.Severity == "" ||
		len(v.Nodes) == 0 || len(v.Via) == 0 || !validFix(v.Fix) || (v.Range == "" && !propagationOnly(v.Via)) {
		return nil, errors.New("invalid npm vulnerability entry")
	}
	for _, node := range v.Nodes {
		if node == "" || path.IsAbs(node) || strings.ContainsAny(node, "\\:") || path.Clean(node) != node || node == ".." || strings.HasPrefix(node, "../") {
			return nil, errors.New("invalid npm install location")
		}
		if affected != nil {
			affected[node] = true
		}
	}
	var normalized []packageAdvisory
	for _, raw := range v.Via {
		var parent string
		if json.Unmarshal(raw, &parent) == nil && parent != "" {
			continue
		}
		var a advisory
		if json.Unmarshal(raw, &a) != nil || a.Source <= 0 || a.Name == "" || a.Title == "" || a.Severity == "" || a.Range == "" || !safeAdvisory(a) {
			return nil, errors.New("invalid npm advisory")
		}
		ids := []string{}
		if match := githubAdvisory.FindStringSubmatch(a.URL); match != nil {
			ids = append(ids, match[1])
		}
		ids = append(ids, "npm-advisory:"+strconv.Itoa(a.Source))
		ad := model.Advisory{IDs: ids, Source: "npm", Title: model.CleanText(a.Title), URL: model.AdvisoryURL(a.URL),
			Severity: a.Severity, Affected: a.Range, CWE: a.CWE, ToolRanges: []model.ToolRange{{Expression: a.Range}}}
		if a.CVSS != nil && (a.CVSS.Score > 0 || a.CVSS.Vector != "") {
			ad.CVSS = &model.CVSS{Score: a.CVSS.Score, Vector: a.CVSS.Vector}
		}
		normalized = append(normalized, packageAdvisory{name: a.Name, Advisory: ad})
	}
	return normalized, nil
}

// propagationOnly reports whether every via entry names a dependency rather than an advisory.
// npm leaves the range empty on such an entry, which carries no advisory of its own.
func propagationOnly(via []json.RawMessage) bool {
	for _, raw := range via {
		var parent string
		if json.Unmarshal(raw, &parent) != nil || parent == "" {
			return false
		}
	}
	return true
}

func safeAdvisory(a advisory) bool {
	if model.HasFilePath(a.Severity+" "+a.Range) || slices.ContainsFunc(a.CWE, model.HasFilePath) {
		return false
	}
	return a.CVSS == nil || !model.HasFilePath(a.CVSS.Vector)
}

func validFix(raw json.RawMessage) bool {
	if string(raw) == "true" || string(raw) == "false" {
		return true
	}
	var target fixTarget
	return json.Unmarshal(raw, &target) == nil && target.Name != "" && target.Version != "" && !model.HasFilePath(target.Version)
}

func records(v *vulnerability, advisories []packageAdvisory, lock lockfile, paths map[string][]route,
	entries map[string]*vulnerability, limits map[string]bool) []model.Library {
	byVersion := map[string][]string{}
	for _, node := range v.Nodes {
		version := ""
		if entry := lock.Packages[node]; entry != nil {
			if !model.HasFilePath(entry.Version) {
				version = entry.Version
			}
		}
		byVersion[version] = append(byVersion[version], node)
	}
	var out []model.Library
	reported := make([]model.Advisory, 0, len(advisories))
	for _, ad := range advisories {
		reported = append(reported, ad.Advisory)
	}
	direct := false
	for version, nodes := range byVersion {
		l := model.Library{Name: model.CleanText(v.Name), Version: version, EvidenceName: v.Name}
		indeterminate := version == ""
		for _, ad := range advisories {
			match, known := matchRange(version, ad.Affected)
			indeterminate = indeterminate || !known
			if match || !known {
				l.Advisories = append(l.Advisories, ad.Advisory)
			}
		}
		if len(l.Advisories) == 0 {
			limits["npm reported an install location outside its advisory ranges"] = true
			continue
		}
		model.JoinToolRanges(l.Advisories, reported)
		if indeterminate {
			limits["npm advisory version matching or installed version is incomplete"] = true
		}
		var allRoutes []route
		var shown []model.Path
		for _, node := range nodes {
			entry := lock.Packages[node]
			if entry != nil {
				l.ObservedDev = append(l.ObservedDev, entry.Dev)
			} else {
				limits["npm path from the audit report, may skip safe intermediate packages"] = true
				shown = append(shown, fallbackPaths(v.Name, entries, nil)...)
				l.Direct = l.Direct || *v.Direct
			}
			if entry != nil && len(paths[node]) == 0 {
				limits["npm lockfile graph did not reach an affected install location"] = true
			}
			allRoutes = append(allRoutes, paths[node]...)
		}
		for _, route := range allRoutes {
			l.Direct = l.Direct || len(route.names) == 1
			shown = append(shown, route.display())
		}
		direct = direct || l.Direct
		l.SetPaths(shown)
		l.Fix = normalizeFix(v, l, allRoutes, lock, indeterminate)
		if l.Fix.Target != "" && l.Fix.Change == "unknown" {
			limits["npm fix change size could not be established"] = true
		}
		out = append(out, l)
	}
	if direct != *v.Direct {
		limits["npm isDirect disagrees with the lockfile graph"] = true
	}
	return out
}

func fallbackPaths(name string, entries map[string]*vulnerability, suffix []string) []model.Path {
	if slices.Contains(suffix, name) {
		return nil
	}
	chain := append([]string{name}, suffix...)
	var paths []model.Path
	if entry := entries[name]; entry != nil && len(entry.Effects) > 0 {
		for _, parent := range entry.Effects {
			paths = append(paths, fallbackPaths(parent, entries, chain)...)
		}
	}
	if len(paths) == 0 {
		path := route{workspace: ".", names: chain}.display()
		paths = append(paths, path)
	}
	return paths
}

func normalizeFix(v *vulnerability, library model.Library, routes []route, lock lockfile, uncertain bool) model.Fix {
	fix := model.Fix{Source: "tool", Change: "unknown", Unresolved: []string{}}
	switch string(v.Fix) {
	case "false":
		fix.Change = "none"
	case "true":
		fix.Available = true
	default:
		var target fixTarget
		_ = json.Unmarshal(v.Fix, &target) // validated with the entry
		fix.Available = true
		if !uncertain {
			fix.Package, fix.Target = model.CleanText(target.Name), target.Version
			installed := library.Version
			if target.Name != v.Name {
				installed = parentVersion(lock, routes, target.Name)
			}
			fix.Change = model.VersionChange(installed, fix.Target)
		}
	}
	if fix.Target == "" {
		for _, a := range library.Advisories {
			fix.Unresolved = append(fix.Unresolved, a.IDs[0])
		}
		slices.Sort(fix.Unresolved)
		fix.Unresolved = slices.Compact(fix.Unresolved)
	}
	return fix
}
