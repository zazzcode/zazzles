package report

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

type severityGroup struct {
	Band, Title string
	Open        bool
	Libraries   []model.Library
}

func severityGroups(libraries []model.Library) []severityGroup {
	index := map[string]int{}
	groups := []severityGroup{
		{Band: "critical", Title: "Critical", Open: true},
		{Band: "high", Title: "High", Open: true},
		{Band: "medium", Title: "Medium"},
		{Band: "low", Title: "Low"},
		{Band: "info", Title: "Informational"},
		{Band: "unknown", Title: "Unknown"},
	}
	for i, group := range groups {
		index[group.Band] = i
	}
	for _, l := range libraries {
		i, ok := index[librarySeverity(l)]
		if !ok {
			i = index["unknown"]
		}
		groups[i].Libraries = append(groups[i].Libraries, l)
	}
	return groups
}

type dependencyTable struct {
	ID        string
	Libraries []model.Library
}

func tableView(id, band string, libraries []model.Library) dependencyTable {
	return dependencyTable{fmt.Sprintf("%s%s", id, band), libraries}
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

type metricLabel struct{ Label, Value string }

func scoreTerms(vector string) []metricLabel {
	fields := map[string]string{}
	for field := range strings.SplitSeq(vector, "/") {
		k, v, ok := strings.Cut(field, ":")
		if ok {
			fields[k] = v
		}
	}
	impact := map[string]string{"N": "None", "L": "Low", "H": "High", "P": "Partial", "C": "Complete"}
	var terms []metricLabel
	for _, m := range []struct {
		key, name string
		values    map[string]string
	}{
		{"AV", "Attack vector", map[string]string{"N": "Network", "A": "Adjacent", "L": "Local", "P": "Physical"}},
		{"AC", "Attack complexity", map[string]string{"L": "Low", "M": "Medium", "H": "High"}},
		{"AT", "Attack requirements", map[string]string{"N": "None", "P": "Present"}},
		{"PR", "Privileges required", map[string]string{"N": "None", "L": "Low", "H": "High"}},
		{"Au", "Authentication", map[string]string{"N": "None", "S": "Single", "M": "Multiple"}},
		{"UI", "User interaction", map[string]string{"N": "None", "R": "Required", "P": "Passive", "A": "Active"}},
		{"S", "Scope", map[string]string{"U": "Unchanged", "C": "Changed"}},
		{"C", "Confidentiality impact", impact}, {"I", "Integrity impact", impact}, {"A", "Availability impact", impact},
		{"VC", "Vulnerable-system confidentiality impact", impact}, {"VI", "Vulnerable-system integrity impact", impact}, {"VA", "Vulnerable-system availability impact", impact},
		{"SC", "Subsequent-system confidentiality impact", impact}, {"SI", "Subsequent-system integrity impact", impact}, {"SA", "Subsequent-system availability impact", impact},
	} {
		if label := m.values[fields[m.key]]; label != "" {
			terms = append(terms, metricLabel{m.name, label})
		}
	}
	return terms
}

func hasNamedFunctions(e *model.Enrichment) bool {
	if e.OSV != nil && len(e.OSV.AffectedSymbols) > 0 {
		return true
	}
	for _, n := range e.NVD {
		if len(n.AffectedSymbols) > 0 {
			return true
		}
	}
	return false
}

type referenceLink struct {
	model.Reference
	InCVELinks bool
}

func referenceView(references []model.Reference, cves []model.CVESources) []referenceLink {
	var view []referenceLink
	for _, ref := range references {
		if model.AdvisoryURL(ref.URL) == "" {
			continue
		}
		link := referenceLink{Reference: ref}
		for _, cve := range cves {
			if model.NVDURL(cve.CVE) == ref.URL {
				link.InCVELinks = true
				break
			}
		}
		view = append(view, link)
	}
	return view
}

func knownCVE(ids []string) []string {
	var cves []string
	for _, id := range ids {
		if model.NVDURL(id) != "" && !slices.Contains(cves, id) {
			cves = append(cves, id)
		}
	}
	return cves
}

func toolAdvisoryURL(a model.Advisory) string {
	url := model.AdvisoryURL(a.URL)
	if url == "" {
		return ""
	}
	if a.Enrichment != nil {
		for _, cve := range a.Enrichment.CVEStatus {
			if url == model.NVDURL(cve.CVE) {
				return ""
			}
		}
		return url
	}
	for _, id := range a.IDs {
		if url == model.NVDURL(id) {
			return ""
		}
	}
	return url
}
