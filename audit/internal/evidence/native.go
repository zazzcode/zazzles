package evidence

import (
	"encoding/json"
)

// nativeReport is the part of an npm or pnpm audit report that holds the tool's own total and,
// for npm, its entries.
type nativeReport struct {
	Vulnerabilities map[string]struct {
		Via []json.RawMessage `json:"via"`
	} `json:"vulnerabilities"`
	Metadata struct {
		Vulnerabilities map[string]json.Number `json:"vulnerabilities"`
	} `json:"metadata"`
}

// NativeTotal reads the total a package manager's own audit printed in its metadata.
func NativeTotal(data []byte) (int, bool) {
	var report nativeReport
	if json.Unmarshal(data, &report) != nil {
		return 0, false
	}
	return report.total()
}

func (r nativeReport) total() (int, bool) {
	n, err := r.Metadata.Vulnerabilities["total"].Int64()
	if err != nil {
		return 0, false
	}
	return int(n), true
}

// reconcile splits npm's entries into those whose via holds an advisory object and those whose
// via names packages only.
func (r nativeReport) reconcile() Reconciliation {
	var out Reconciliation
	for _, entry := range r.Vulnerabilities {
		advisory := false
		for _, via := range entry.Via {
			var object map[string]json.RawMessage
			advisory = advisory || json.Unmarshal(via, &object) == nil && object != nil
		}
		if advisory {
			out.AdvisoryEntries++
		} else {
			out.DerivedEntries++
		}
	}
	return out
}

// native reads one project's native total from its widest accepted pass.
func (s sourceBuilder) native(v projectView) Native {
	p := v.project
	n := Native{Project: p.Dir, Tool: p.Tool.Name, Reason: text("native_total_absent")}
	if version := p.Tool.Version; version != "" && version != "unknown" {
		n.ToolVersion = &version
	}
	unit := map[string]string{"npm": "vulnerable_packages", "pnpm": "advisories"}[p.Tool.Name]
	if unit == "" {
		return n
	}
	n.Unit = &unit
	scope := ""
	for _, candidate := range []string{"all", "prod"} {
		if pass, ok := s.pass(v.index, candidate); ok && pass.accepted() && scope == "" {
			scope = candidate
		}
	}
	if scope == "" || s.in.RawPass == nil {
		return n
	}
	data, err := s.in.RawPass(v.index, scope)
	var report nativeReport
	if err != nil || json.Unmarshal(data, &report) != nil {
		return n
	}
	n.PassScope = &scope
	if p.Tool.Name == "npm" {
		reconciliation := report.reconcile()
		n.Reconciliation = &reconciliation
	}
	total, ok := report.total()
	if !ok {
		return n
	}
	n.Value, n.Reason = &total, nil
	switch {
	case p.Tool.Name == "pnpm":
		n.Reason = text("native_unit_unreconciled")
	case n.Reconciliation.AdvisoryEntries+n.Reconciliation.DerivedEntries != total:
		n.Reason = text("native_total_mismatch")
	}
	return n
}
