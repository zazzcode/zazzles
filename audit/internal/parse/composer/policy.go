package composer

import (
	"encoding/json"
	"slices"
	"strings"
)

func (e *Evidence) readPolicy(output map[string]json.RawMessage, versions map[string]string) {
	if cooldown, ok := output["cooldown"]; ok && !emptyCollection(cooldown) {
		e.incomplete("Composer audit returned unverified cooldown policy data; see the raw pass")
	}
	filter, ok := output["filter"]
	if !ok || emptyCollection(filter) {
		return
	}
	var packages map[string][]struct {
		Package    string `json:"packageName"`
		List       string `json:"listName"`
		Constraint string `json:"constraint"`
	}
	if json.Unmarshal(filter, &packages) != nil || len(packages) == 0 {
		e.incomplete("Composer audit contained malformed filter policy data; see the raw pass")
		return
	}
	e.Limits = append(e.Limits, "Composer audit reported filter policy data; see the raw pass")
	for _, pkg := range sortedKeys(packages) {
		rows, name := packages[pkg], canonicalName(pkg)
		if versions[name] == "" || len(rows) == 0 {
			e.incomplete("Composer audit contained unmatched filter policy data")
			continue
		}
		verified := false
		for _, row := range rows {
			if canonicalName(row.Package) != name || strings.TrimSpace(row.Constraint) == "" || row.List != "malware" {
				e.incomplete("Composer audit contained unverified filter policy data")
				continue
			}
			verified = true
		}
		if verified {
			e.PolicyPackages = append(e.PolicyPackages, name)
		}
	}
	slices.Sort(e.PolicyPackages)
	e.PolicyPackages = slices.Compact(e.PolicyPackages)
}
