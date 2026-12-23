package composer

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

type advisory struct {
	ID       string `json:"advisoryId"`
	Package  string `json:"packageName"`
	CVE      string `json:"cve"`
	Title    string `json:"title"`
	URL      string `json:"link"`
	Affected string `json:"affectedVersions"`
	Severity string `json:"severity"`
	Sources  []struct {
		ID string `json:"remoteId"`
	} `json:"sources"`
}

// Evidence keeps supported library rows even when a pass cannot establish full coverage.
type Evidence struct {
	Libraries      []model.Library
	Limits         []string
	Partial        bool
	PolicyPackages []string
}

func (e *Evidence) incomplete(reason string) {
	e.Partial = true
	e.Limits = append(e.Limits, reason)
}

// Read normalizes Composer's package maps against the independently validated lockfile.
func Read(data []byte, versions map[string]string, dev, direct map[string]bool) Evidence {
	e := Evidence{Libraries: []model.Library{}}
	var output map[string]json.RawMessage
	if json.Unmarshal(data, &output) != nil || output == nil {
		e.incomplete("Composer audit did not return a JSON object")
		return e
	}
	byName := map[string]model.Library{}
	library := func(raw string) (model.Library, bool) {
		name := canonicalName(raw)
		version, ok := versions[name]
		if !ok {
			e.incomplete("Composer audit reported a package absent from the lockfile")
			return model.Library{}, false
		}
		if l, ok := byName[name]; ok {
			return l, true
		}
		scope := "prod"
		if dev[name] {
			scope = "dev"
		}
		return model.Library{Name: name, Version: version, Scope: scope, Direct: direct[name],
			Paths: []model.Path{}, Advisories: []model.Advisory{}, Fix: model.Fix{
				Change: "unknown", Source: "tool", Unresolved: []string{},
			}}, true
	}
	// Every record counts for the ranges, also one whose ID is already listed.
	records := map[string][]model.Advisory{}
	unreadable := map[string]bool{}
	advisories, advisoryMap := readMap[[]advisory](output["advisories"])
	if !advisoryMap {
		e.incomplete("Composer audit advisory coverage is missing or malformed")
	}
	for _, name := range sortedKeys(advisories) {
		l, ok := library(name)
		if !ok {
			continue
		}
		rows := advisories[name]
		if len(rows) == 0 {
			e.incomplete("Composer audit contained an empty package advisory list")
		}
		for _, row := range rows {
			a, ok := row.normalize(l.Name)
			if !ok {
				e.incomplete("Composer audit contained an invalid advisory")
				unreadable[l.Name] = true
				continue
			}
			records[l.Name] = append(records[l.Name], a)
			if !slices.ContainsFunc(l.Advisories, func(prior model.Advisory) bool { return prior.IDs[0] == a.IDs[0] }) {
				l.Advisories = append(l.Advisories, a)
				l.Fix.Unresolved = append(l.Fix.Unresolved, a.IDs[0])
			}
		}
		if len(l.Advisories) > 0 {
			byName[l.Name] = l
		}
	}
	// A record that the project ignores can share an ID with a listed one.
	ignored, ignoredMap := readMap[[]advisory](output["ignored-advisories"])
	if _, exists := output["ignored-advisories"]; exists && !ignoredMap {
		for name := range byName {
			unreadable[name] = true
		}
	}
	for name, rows := range ignored {
		name = canonicalName(name)
		for _, row := range rows {
			if a, ok := row.normalize(name); ok {
				records[name] = append(records[name], a)
			} else {
				unreadable[name] = true
			}
		}
	}
	abandoned, abandonmentMap := readMap[*string](output["abandoned"])
	if !abandonmentMap {
		e.incomplete("Composer audit abandonment coverage is missing or malformed")
	}
	for _, name := range sortedKeys(abandoned) {
		l, ok := library(name)
		if !ok {
			continue
		}
		l.Abandoned = &model.Abandoned{}
		if replacement := abandoned[name]; replacement != nil {
			l.Abandoned.Replacement = model.CleanText(*replacement)
		}
		byName[l.Name] = l
	}
	for _, field := range []struct{ key, reason string }{
		{"ignored-advisories", "Composer audit suppressed advisories"},
		{"unreachable-repositories", "Composer audit reported an unreachable advisory source"},
	} {
		if value, exists := output[field.key]; exists && !emptyCollection(value) {
			e.incomplete(field.reason)
		}
	}
	if _, exists := output["error"]; exists {
		e.incomplete("Composer audit returned an error envelope")
	}
	e.readPolicy(output, versions)
	for _, l := range byName {
		slices.Sort(l.Fix.Unresolved)
		if unreadable[l.Name] {
			records[l.Name] = nil
		}
		model.JoinToolRanges(l.Advisories, records[l.Name])
		e.Libraries = append(e.Libraries, l)
	}
	model.SortLibraries(e.Libraries)
	return e
}

func readMap[T any](raw json.RawMessage) (map[string]T, bool) {
	var rows map[string]T
	if json.Unmarshal(raw, &rows) == nil && rows != nil {
		return rows, true
	}
	return nil, emptyCollection(raw)
}

func sortedKeys[T any](rows map[string]T) []string {
	keys := make([]string, 0, len(rows))
	for name := range rows {
		keys = append(keys, name)
	}
	slices.Sort(keys)
	return keys
}

func (row advisory) normalize(pkg string) (model.Advisory, bool) {
	id := model.CleanText(row.ID)
	if id == "" || id != row.ID || canonicalName(row.Package) != pkg {
		return model.Advisory{}, false
	}
	a := model.Advisory{IDs: []string{id}, Source: "composer",
		Title: model.CleanText(row.Title), URL: model.AdvisoryURL(row.URL),
		Affected: model.CleanDescription(row.Affected), Severity: strings.ToLower(row.Severity),
		ToolRanges: []model.ToolRange{{Expression: row.Affected}}}
	switch a.Severity {
	case "medium":
		a.Severity = "moderate"
	case "critical", "high", "moderate", "low", "info":
	default:
		a.Severity = "unknown"
	}
	aliases := []string{row.CVE}
	for _, source := range row.Sources {
		aliases = append(aliases, source.ID)
	}
	for _, alias := range aliases {
		if alias = model.CleanText(alias); alias != "" && !slices.Contains(a.IDs, alias) {
			a.IDs = append(a.IDs, alias)
		}
	}
	return a, true
}
