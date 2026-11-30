package report

import (
	"cmp"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"html/template"
	"io"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

//go:embed report.html
var htmlSource string

//go:embed report-sort.js
var script string

const rulesURL = "https://github.com/zazzcode/zazzles/blob/stage/docs/audit/rules.md"

var htmlReport = template.Must(template.New("report").Funcs(template.FuncMap{
	"join":              strings.Join,
	"namedFunctions":    namedFunctions,
	"table":             tableView,
	"scoreTerms":        scoreTerms,
	"cweURL":            cweURL,
	"toolURL":           toolAdvisoryURL,
	"knownCVE":          knownCVE,
	"nvdURL":            model.NVDURL,
	"percent":           percent,
	"statusLabel":       statusLabel,
	"url":               model.AdvisoryURL,
	"severity":          librarySeverity,
	"rank":              displaySeverityRank,
	"fixes":             fixCount,
	"clean":             model.CleanText,
	"groups":            scopeGroups,
	"abandoned":         abandonedPackages,
	"referenceView":     referenceView,
	"maintenanceTotals": countMaintenance,
	"maintenanceDate":   maintenanceDate,
	"maintenanceLabel":  maintenanceLabel,
	"projectCounts":     projectCounts,
}).Parse(htmlSource))

type overview struct {
	model.Findings
	ProdAdvisories, DevAdvisories int
	Counts                        model.Counts
	Prod, Dev, Fixable, Unfixable int
	ToolVersions                  []string
}

func summarize(f model.Findings) overview {
	v := overview{Findings: f}
	versions := map[string]bool{}
	for _, p := range f.Projects {
		if p.Tool.Version != "" {
			versions[p.Tool.Name+" "+p.Tool.Version] = true
		}
		counts := projectCounts(p)
		v.Counts.Critical += counts.Critical
		v.Counts.High += counts.High
		v.Counts.Moderate += counts.Moderate
		v.Counts.Low += counts.Low
		v.Counts.Info += counts.Info
		v.Counts.Unknown += counts.Unknown
		v.Counts.Libraries += counts.Libraries
		var production, development []model.Library
		for _, library := range p.Libraries {
			if len(library.Advisories) == 0 {
				continue
			}
			if library.Scope == "prod" {
				v.Prod++
				production = append(production, library)
			} else {
				v.Dev++
				development = append(development, library)
			}
			if library.Fix.Available {
				v.Fixable++
			} else {
				v.Unfixable++
			}
		}
		v.ProdAdvisories += model.Count(production).Advisories()
		v.DevAdvisories += model.Count(development).Advisories()
	}
	for version := range versions {
		v.ToolVersions = append(v.ToolVersions, version)
	}
	slices.Sort(v.ToolVersions)
	return v
}

func abandonedPackages(libraries []model.Library) []model.Library {
	var abandoned []model.Library
	for _, l := range libraries {
		if l.Abandoned != nil {
			abandoned = append(abandoned, l)
		}
	}
	slices.SortFunc(abandoned, func(a, b model.Library) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.Version, b.Version))
	})
	return abandoned
}

type scopeGroup struct {
	Scope, Title string
	Libraries    []model.Library
}

func (g scopeGroup) Counts() model.Counts {
	return model.CountByBand(g.Libraries)
}

func scopeGroups(libraries []model.Library, scope string) []scopeGroup {
	production := scopeGroup{Scope: "prod", Title: "Production dependencies"}
	development := scopeGroup{Scope: "dev", Title: "Development and test dependencies"}
	for _, library := range libraries {
		if len(library.Advisories) == 0 {
			continue
		}
		switch library.Scope {
		case "prod":
			production.Libraries = append(production.Libraries, library)
		case "dev":
			development.Libraries = append(development.Libraries, library)
		}
	}
	for _, group := range []scopeGroup{production, development} {
		slices.SortStableFunc(group.Libraries, func(a, b model.Library) int {
			if a.Rank > 0 && b.Rank > 0 {
				return cmp.Compare(a.Rank, b.Rank)
			}
			return cmp.Compare(displaySeverityRank(librarySeverity(b)), displaySeverityRank(librarySeverity(a)))
		})
	}
	switch scope {
	case "prod":
		return []scopeGroup{production}
	case "dev":
		return []scopeGroup{development}
	default:
		return []scopeGroup{production, development}
	}
}

type unfixedLibrary struct {
	Project, Name, Version, Severity string
}

type unfixedGroup struct {
	Title, Scope string
	Libraries    []unfixedLibrary
}

func unfixedGroups(f model.Findings) []unfixedGroup {
	scopes := scopeGroups(nil, f.Scope)
	groups := make([]unfixedGroup, 0, len(scopes))
	for _, scope := range scopes {
		group := unfixedGroup{Title: scope.Title, Scope: scope.Scope}
		for _, p := range f.Projects {
			for _, library := range p.Libraries {
				if library.Scope == scope.Scope && len(library.Advisories) > 0 && !library.Fix.Available {
					group.Libraries = append(group.Libraries, unfixedLibrary{
						Project: p.Dir, Name: library.Name, Version: library.Version,
						Severity: librarySeverity(library),
					})
				}
			}
		}
		slices.SortStableFunc(group.Libraries, func(a, b unfixedLibrary) int {
			return cmp.Compare(displaySeverityRank(b.Severity), displaySeverityRank(a.Severity))
		})
		groups = append(groups, group)
	}
	return groups
}

func projectCounts(p model.Project) model.Counts {
	if len(p.Libraries) > 0 && p.Libraries[0].Rank > 0 {
		return model.CountByBand(p.Libraries)
	}
	return p.Counts
}

func displaySeverityRank(severity string) int {
	if severity == "medium" {
		severity = "moderate"
	}
	rank := model.SeverityRank(severity)
	if rank > model.SeverityRank("critical") {
		return 0
	}
	return rank
}

func librarySeverity(l model.Library) string {
	result, rank := "unknown", 0
	for _, ad := range l.Advisories {
		severity := model.AdvisoryBand(ad)
		n := displaySeverityRank(severity)
		if n > rank {
			result, rank = severity, n
		}
	}
	return result
}

func fixCount(libraries []model.Library) int {
	count := 0
	for _, l := range libraries {
		if l.Fix.Available {
			count++
		}
	}
	return count
}

// WriteHTML renders the standalone report with a hash-pinned local script.
func WriteHTML(w io.Writer, f model.Findings) error {
	return WriteHTMLWithSource(w, f, "")
}

// WriteHTMLWithSource includes the publisher-supplied source repository link.
func WriteHTMLWithSource(w io.Writer, f model.Findings, sourceURL string) error {
	hash := sha256.Sum256([]byte(script))
	return htmlReport.Execute(w, struct {
		overview
		UnfixedGroups     []unfixedGroup
		Rules, ScriptHash string
		SourceURL         string
		Script            template.JS
	}{summarize(f), unfixedGroups(f), rulesURL, base64.StdEncoding.EncodeToString(hash[:]), sourceURL, template.JS(script)})
}
