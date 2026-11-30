package enrich

import (
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func fillFixes(rows []*advisoryTarget) {
	for _, row := range rows {
		if row.ecosystem == "PyPI" || row.fix == "" || model.VersionChange(row.library.Version, row.fix) == "unknown" {
			continue
		}
		l := row.library
		if l.Fix.Package != "" && l.Fix.Package != l.Name {
			continue
		}
		var unresolved []string
		removed := false
		for _, id := range l.Fix.Unresolved {
			if slices.Contains(row.advisory.IDs, id) {
				removed = true
			} else {
				unresolved = append(unresolved, id)
			}
		}
		if !removed {
			continue
		}
		if l.ToolFix == nil {
			original := l.Fix
			l.ToolFix = &original
		}
		if unresolved == nil {
			unresolved = []string{}
		}
		l.Fix.Unresolved = unresolved
		l.Fix.Available, l.Fix.Package = true, l.Name
		switch cmp := model.CompareVersions(row.fix, l.Fix.Target); {
		case l.Fix.Target == "" || cmp > 0,
			cmp == 0 && l.Fix.Source == "nvd" && row.fixSource == "osv":
			l.Fix.Target, l.Fix.Source = row.fix, row.fixSource
			l.Fix.Change = model.VersionChange(l.Version, l.Fix.Target)
		}
	}
}
