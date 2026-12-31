package report

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

type dependencyTable struct {
	Project   int
	Ecosystem string
	ID        string
	Libraries []model.Library
	project   model.Project
	screen    screen
}

func tableView(n int, p model.Project, id string, libraries []model.Library, s screen) dependencyTable {
	return dependencyTable{n, p.Ecosystem, id, libraries, p, s}
}

// Provided is the scope of a package that the server is expected to supply, as the build tool writes it.
func (t dependencyTable) Provided(l model.Library) string { return t.screen.Provided(t.project, l) }

// FixReason is why a package has no fix target, or why its target leaves advisories open.
func (t dependencyTable) FixReason(l model.Library) string { return t.screen.FixReason(t.project, l) }

// RequiredBy is what other packages of the project require of a package version.
func (t dependencyTable) RequiredBy(l model.Library) []requiredRange {
	return t.screen.RequiredBy(t.project, l)
}

var cweID = regexp.MustCompile(`^CWE-([0-9]+)$`)

func cweURL(id string) string {
	if m := cweID.FindStringSubmatch(id); m != nil {
		return "https://cwe.mitre.org/data/definitions/" + m[1] + ".html"
	}
	return ""
}

func percent(p float64) string { return fmt.Sprintf("%.2f%%", 100*p) }

func statusLabel(value string) string { return strings.ReplaceAll(value, "_", " ") }

// NamedFunctions is the sorted, deduplicated union of the OSV and NVD affected-symbol names.
func NamedFunctions(e *model.Enrichment) []string { return namedFunctions(e) }

func namedFunctions(e *model.Enrichment) []string {
	var names []string
	if e.OSV != nil {
		for _, symbol := range e.OSV.AffectedSymbols {
			names = append(names, symbol.Name)
		}
	}
	for _, record := range e.NVD {
		for _, symbol := range record.AffectedSymbols {
			names = append(names, symbol.Name)
		}
	}
	slices.Sort(names)
	return slices.Compact(names)
}
