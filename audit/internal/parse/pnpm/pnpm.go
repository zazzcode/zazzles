// Package pnpm reads the advisory report emitted by pnpm audit.
package pnpm

import (
	"encoding/json"
	"errors"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

type report struct {
	Advisories map[string]*advisory `json:"advisories"`
	Metadata   struct {
		Vulnerabilities map[string]*int `json:"vulnerabilities"`
	} `json:"metadata"`
	Error json.RawMessage `json:"error"`
	Code  string          `json:"code"`
}

type advisory struct {
	ID       int       `json:"id"`
	GHSA     string    `json:"github_advisory_id"`
	CVEs     []string  `json:"cves"`
	CWE      string    `json:"cwe"`
	Package  string    `json:"module_name"`
	Title    string    `json:"title"`
	URL      string    `json:"url"`
	Severity string    `json:"severity"`
	Affected string    `json:"vulnerable_versions"`
	Patched  string    `json:"patched_versions"`
	Findings []finding `json:"findings"`
}

type finding struct {
	Version string   `json:"version"`
	Paths   []string `json:"paths"`
	Dev     *bool    `json:"dev"`
}

// Read converts one complete pnpm report into package-version records.
func Read(data []byte) ([]model.Library, []string, error) {
	var src report
	if json.Unmarshal(data, &src) != nil || src.Advisories == nil || !validCounts(src.Metadata.Vulnerabilities, len(src.Advisories)) {
		return nil, nil, errors.New("unrecognized pnpm audit report or tool error")
	}
	if src.Code != "" || len(src.Error) != 0 && string(src.Error) != "null" {
		return nil, nil, errors.New("pnpm returned an audit error")
	}
	type key struct{ name, version string }
	grouped := make(map[key]*model.Library)
	for id, a := range src.Advisories {
		if a == nil || a.ID <= 0 || id != strconv.Itoa(a.ID) || model.CleanText(a.Package) == "" || a.Severity == "" || a.Affected == "" || a.Title == "" || len(a.Findings) == 0 || !safeAdvisory(a) {
			return nil, nil, errors.New("invalid pnpm advisory")
		}
		ad := normalize(a)
		for _, f := range a.Findings {
			if !model.IsVersion(f.Version) || len(f.Paths) == 0 {
				return nil, nil, errors.New("invalid pnpm finding")
			}
			k := key{a.Package, f.Version}
			library := grouped[k]
			if library == nil {
				library = &model.Library{Name: model.CleanText(k.name), Version: k.version, EvidenceName: k.name}
				grouped[k] = library
			}
			index := slices.IndexFunc(library.Advisories, func(existing model.Advisory) bool {
				return slices.Equal(existing.IDs, ad.IDs)
			})
			if index < 0 {
				index = len(library.Advisories)
				library.Advisories = append(library.Advisories, ad)
			}
			if f.Dev != nil {
				a := &library.Advisories[index]
				a.ObservedDev = append(a.ObservedDev, *f.Dev)
			}
			for _, raw := range f.Paths {
				p, err := readPath(raw)
				if err != nil {
					return nil, nil, err
				}
				library.Direct = library.Direct || len(p.Chain) == 1
				library.Paths = append(library.Paths, p)
			}
		}
	}
	libraries := make([]model.Library, 0, len(grouped))
	for _, l := range grouped {
		l.SetPaths(l.Paths)
		libraries = append(libraries, *l)
	}
	model.SortLibraries(libraries)
	var limits []string
	unknownChange := false
	for i := range libraries {
		libraries[i].Fix = fixFor(libraries[i])
		unknownChange = unknownChange || libraries[i].Fix.Target != "" && libraries[i].Fix.Change == "unknown"
	}
	if unknownChange {
		limits = append(limits, "pnpm fix change size could not be established")
	}
	if !matchesCounts(model.Count(libraries), src.Metadata.Vulnerabilities) {
		limits = append(limits, "pnpm advisory counts differ from the tool metadata")
	}
	return libraries, limits, nil
}

func validCounts(counts map[string]*int, size int) bool {
	if counts == nil {
		return false
	}
	for _, count := range counts {
		if count == nil || *count < 0 || *count > 0 && size == 0 {
			return false
		}
	}
	return true
}

func matchesCounts(c model.Counts, input map[string]*int) bool {
	count := func(key string) int {
		if n := input[key]; n != nil {
			return *n
		}
		return 0
	}
	return c.Critical == count("critical") && c.High == count("high") &&
		c.Moderate == count("moderate") && c.Low == count("low") &&
		c.Info == count("info") && c.Unknown == count("unknown")
}

func safeAdvisory(a *advisory) bool {
	return !model.HasFilePath(strings.Join([]string{a.GHSA, a.Severity, a.Affected, a.Patched, a.CWE}, " ")) &&
		!slices.ContainsFunc(a.CVEs, model.HasFilePath)
}

func normalize(a *advisory) model.Advisory {
	var ids, cwe []string
	if a.GHSA != "" {
		ids = append(ids, a.GHSA)
	}
	ids = append(ids, a.CVEs...)
	ids = append(ids, "npm-advisory:"+strconv.Itoa(a.ID))
	for field := range strings.SplitSeq(a.CWE, ",") {
		if field = strings.TrimSpace(field); field != "" {
			cwe = append(cwe, field)
		}
	}
	return model.Advisory{IDs: ids, CWE: cwe, Source: "pnpm", Title: model.CleanText(a.Title),
		URL: model.AdvisoryURL(a.URL), Severity: a.Severity, Affected: a.Affected, Patched: a.Patched}
}

func readPath(raw string) (model.Path, error) {
	parts := strings.Split(raw, ">")
	workspace := strings.ReplaceAll(parts[0], "__", "/")
	if len(parts) < 2 || workspace != "." && path.Clean(workspace) != workspace ||
		workspace == "" || strings.ContainsAny(workspace, "\\:\x00\n\r") || path.IsAbs(workspace) || workspace == ".." || strings.HasPrefix(workspace, "../") {
		return model.Path{}, errors.New("invalid pnpm dependency path")
	}
	for i := 1; i < len(parts); i++ {
		if model.HasFilePath(parts[i]) {
			return model.Path{}, errors.New("invalid pnpm dependency path")
		}
		parts[i] = model.CleanText(parts[i])
		if parts[i] == "" || strings.HasPrefix(parts[i], "/") {
			return model.Path{}, errors.New("invalid pnpm dependency path")
		}
	}
	return model.Path{Workspace: workspace, Chain: parts[1:]}, nil
}

func fixFor(l model.Library) model.Fix {
	fix := model.Fix{Source: "tool", Change: "unknown", Unresolved: []string{}}
	for _, advisory := range l.Advisories {
		candidate := model.ExactMinimum(advisory.Patched)
		switch {
		case candidate == "":
			fix.Unresolved = append(fix.Unresolved, advisory.IDs[0])
		case model.CompareVersions(candidate, fix.Target) > 0:
			fix.Target = candidate
		}
	}
	if fix.Target != "" {
		fix.Package = l.Name
		fix.Available = true
		fix.Change = model.VersionChange(l.Version, fix.Target)
	}
	return fix
}
