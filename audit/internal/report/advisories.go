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
}

func tableView(project int, ecosystem, id string, libraries []model.Library) dependencyTable {
	return dependencyTable{project, ecosystem, id, libraries}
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
