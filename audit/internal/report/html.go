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

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/evidence"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/projectsettings"
	"github.com/zazzcode/zazzles/internal/reportview"
)

//go:embed report.html
var htmlSource string

//go:embed report-sort.js
var auditScript string

//go:embed results.html
var resultsSource string

//go:embed report.css
var auditStyles string

var script = reportview.Script + "\n" + auditScript

const rulesURL = "https://github.com/zazzcode/zazzles/blob/stage/docs/audit/rules.md"

var htmlReport = template.Must(template.New("report").Funcs(template.FuncMap{
	"styles":                     reportview.Styles,
	"auditStyles":                func() template.CSS { return template.CSS(auditStyles) },
	"setting":                    setting,
	"planAnchor":                 func(eco, dir string) string { return shortAnchor("plan-", eco+"\x00"+dir) },
	"shortLine":                  func(c *installation) string { return shortAnchor("l-", c.Dir+"\x00"+c.Line) },
	"runtimeStatus":              runtimeStatus,
	"join":                       strings.Join,
	"table":                      tableView,
	"classes":                    func() []string { return digest.ClassOrder },
	"libraryAnchor":              libraryAnchor,
	"libraryAdvisories":          libraryAdvisories,
	"paths":                      libraryPaths,
	"add":                        func(a, b int) int { return a + b },
	"listCap":                    func() int { return listCap },
	"sub":                        func(a, b int) int { return a - b },
	"capProjects":                capList[model.Project],
	"capUnfixed":                 capList[unfixedLibrary],
	"capStrings":                 capList[string],
	"overview":                   func(i int, p model.Project) overviewRow { return overviewRow{I: i, P: p} },
	"maintained":                 maintained,
	"packagesChecked":            packagesChecked,
	"unaudited":                  unaudited,
	"counted":                    counted,
	"cweURL":                     cweURL,
	"statusLabel":                statusLabel,
	"candidateReasonLabel":       candidateReasonLabel,
	"candidateGapCounts":         candidateGapCounts,
	"candidateRemainingVersions": candidateRemainingVersions,
	"orderedRecommendations":     orderedRecommendations,
	"planningBlocks":             planningBlocks,
	"runtimeLines":               runtimeLines,
	"planSummaryLine":            planSummaryLine,
	"planActionLine":             planActionLine,
	"planExclusionLine":          planExclusionLine,
	"actionLabel":                actionLabel,
	"resolvesNote":               resolvesNote,
	"becomesNote":                becomesNote,
	"deprecatedLine":             deprecatedLine,
	"heldByLine":                 heldByLine,
	"planConflictLine":           planConflictLine,
	"runtimeOptionLine":          runtimeOptionLine,
	"minimumLine":                minimumLine,
	"severity":                   librarySeverity,
	"rank":                       displaySeverityRank,
	"fixes":                      fixes,
	"coverageNotBuilt":           coverageNotBuilt,
	"fixAge":                     model.FixAgeText,
	"unfixedNote":                unfixedNote,
	"readerReason":               readerReason,
	"limitText":                  limitText,
	"publishersNotAsked":         publishersNotAsked,
	"inline":                     inline,
	"clean":                      model.CleanText,
	"groups":                     scopeGroups,
	"yarnScope":                  yarnScope,
	"abandoned":                  abandonedPackages,
	"maintenanceTotals":          countMaintenance,
	"maintenanceDate":            maintenanceDate,
	"maintenanceLabel":           maintenanceLabel,
	"projectCounts":              projectCounts,
	"platformLink":               isPlatformSourceLink,
	"quantity":                   quantity,
	"pluralize":                  pluralize,
	"recommendationLabels":       recommendationLabels,
	"recommendationActions":      recommendationActions,
	"planActionTitle":            planActionTitle,
	"shortLocation":              shortLocation,
	"releaseAgeLines":            releaseAgeLines,
	"supportProjects":            supportProjects,
	"supportIntro":               func() string { return pageSupportIntro },
	"supportNotRecorded":         func() string { return model.SupportNotRecorded },
	"needsIntro":                 func() string { return model.NeedsIntro },
	"publisherCheck":             newPublisherCheck,
	"publisherNote":              publisherNote,
	"shortList":                  func(edges []string) []string { return shortEdges(edges, nil) },
}).Funcs(evidenceFuncs).Parse(htmlSource + resultsSource + reportview.Header))

type overview struct {
	model.Findings
	RepositoryTotals model.Totals
	RunOptionsNotice string
	ToolVersions     []string
	NotBuilt         notBuilt
}

func repositoryTotals(f model.Findings) model.Totals {
	if f.Totals != nil {
		return *f.Totals
	}
	return model.ComputeTotals(f)
}

func runOptionsNotice(f model.Findings) string {
	if f.Run == nil || f.Run.Command == "" {
		return "Original run options were unrecorded."
	}
	return ""
}

func summarize(f model.Findings) overview {
	v := overview{Findings: f, RepositoryTotals: repositoryTotals(f), RunOptionsNotice: runOptionsNotice(f), NotBuilt: newNotBuilt(f.Projects)}
	versions := map[string]bool{}
	for _, p := range f.Projects {
		if p.Tool.Version != "" {
			versions[p.Tool.Name+" "+p.Tool.Version] = true
		}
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
	// Why says why there is no fix, where the evidence tells.
	Why string
	// Named says how many of its advisories name a fixed release, where there is no Why.
	Named string
	// Age says what is known about the age of a release that clears it.
	Age string
}

type unfixedGroup struct {
	Title, Scope string
	Libraries    []unfixedLibrary
}

func unfixedGroups(f model.Findings, scope string, s screen) []unfixedGroup {
	scopes := scopeGroups(nil, scope)
	groups := make([]unfixedGroup, 0, len(scopes))
	for _, scope := range scopes {
		group := unfixedGroup{Title: scope.Title, Scope: scope.Scope}
		for _, p := range f.Projects {
			for _, library := range p.Libraries {
				if library.Scope == scope.Scope && len(library.Advisories) > 0 && !library.Fix.Available {
					row := unfixedLibrary{Project: p.Dir, Name: library.Name, Version: library.Version,
						Severity: librarySeverity(library), Why: s.FixReason(p, library), Age: model.FixAgeText(library)}
					if row.Why == "" {
						row.Named = fixedReleases(p.Ecosystem, library)
					}
					group.Libraries = append(group.Libraries, row)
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
		severity := reportBand(ad)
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

type overviewRow struct {
	I int
	P model.Project
}

// unaudited lists the projects that were not audited.
func unaudited(projects []model.Project) []model.Project {
	var out []model.Project
	for _, p := range projects {
		if p.Status != "audited" {
			out = append(out, p)
		}
	}
	return out
}

// counted lists the projects with a tool count: audited, or holding findings.
func counted(projects []model.Project) []model.Project {
	var out []model.Project
	for _, p := range projects {
		if p.Status == "audited" || len(p.Libraries) > 0 {
			out = append(out, p)
		}
	}
	return out
}

// maintained reports whether any maintenance or runtime evidence was collected.
func maintained(projects []model.Project, candidates *model.CandidateOverview) bool {
	return packagesChecked(projects) || candidates != nil && len(candidates.Runtimes) > 0
}

// packagesChecked reports whether the optional check of package maintenance ran for a project.
func packagesChecked(projects []model.Project) bool {
	return slices.ContainsFunc(projects, func(p model.Project) bool { return p.Maintenance != nil })
}

// WriteHTML renders the standalone report of a bundle without a digest, with a hash-pinned
// local script.
func WriteHTML(w io.Writer, f model.Findings) error {
	return WriteHTMLEvidence(w, f, "", nil, nil)
}

// WriteHTMLEvidence renders the report: the first screen from the digest's sections and the
// evidence block, then the section index and the detail below it. e is the evidence written
// beside the report, nil when none was built, or a stand-in naming why evidence.json was not
// written.
func WriteHTMLEvidence(w io.Writer, f model.Findings, sourceURL string, d *Digest, e *evidence.Evidence, opening ...projectsettings.View) error {
	view := projectsettings.Rows
	if len(opening) > 0 && opening[0] != "" {
		view = opening[0]
	}
	unwritten := ""
	if e != nil && e.Unwritten != "" {
		unwritten, e = e.Unwritten, nil
	}
	hash := sha256.Sum256([]byte(script))
	s := newScreen(f, d)
	// Rule: a zero is a count only when every requested project was audited.
	unchecked := f.ExitCode() == 3 && model.ComputeTotals(f).Records == 0
	f = selectedFindings(f, d)
	selectedProjects := make(map[int]bool)
	if d != nil && d.Header.Selection != nil {
		for i, project := range f.Projects {
			if d.Header.Selection.For(project.Dir, project.Ecosystem) != nil {
				selectedProjects[i] = true
			}
		}
	}
	scope := f.Scope
	if len(selectedProjects) != 0 {
		scope = "all"
	}
	blocks := advisoryBlocks(f)
	// The deprecation notices come from the saved recommendations, which then leave.
	results := newResults(f, d, blocks)
	f = findingsOnly(f)
	head := summarize(f)
	return htmlReport.Execute(w, struct {
		overview
		UnfixedGroups     []unfixedGroup
		Rules, ScriptHash string
		SourceURL         string
		Script            template.JS
		Screen            screen
		ReleaseAge        []releaseAgeLine
		Advisories        []advisoryBlock
		SelectedProjects  map[int]bool
		Evidence          *evidence.Evidence
		EvidenceUnwritten string
		RuntimeBlock      [][]segment
		Runtime           runtimeSection
		Results           resultsPage
		View              projectsettings.View
		Unchecked         bool
		PlanLink          planLink
	}{head, unfixedGroups(f, scope, s), rulesURL, base64.StdEncoding.EncodeToString(hash[:]), sourceURL, template.JS(script),
		s, releaseAgeLines(f.Projects, f.CandidateReport), blocks, selectedProjects, e, unwritten,
		runtimeBlock(f), newRuntimeSection(f), results, view, unchecked, newPlanLink(f, d, head.NotBuilt)})
}
