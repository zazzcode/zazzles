package cli

import (
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/enrich"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// everyAliasRead returns the advisory's OSV entries for the package when the record of every
// alias was looked up, and nil otherwise.
func everyAliasRead(ecosystem, name string, a model.Advisory) []model.OSVAffected {
	if a.Enrichment == nil || a.Enrichment.OSV == nil {
		return nil
	}
	for _, id := range enrich.AliasIDs(a.Enrichment.OSV.ID, append(slices.Clone(a.IDs), a.Enrichment.Aliases...)) {
		if !slices.Contains(a.Enrichment.OSV.AliasRecords, id) {
			return nil
		}
	}
	return facts.OSVAffectedFor(ecosystem, name, a)
}

// settleLastAffected removes an advisory without a fixed release from a fix's unresolved list
// when the target is above the last version its OSV ranges affect, and records that version.
func settleLastAffected(f *model.Findings) {
	for i := range f.Projects {
		p := &f.Projects[i]
		policy := versionPolicy(p.Ecosystem)
		for j := range p.Libraries {
			l := &p.Libraries[j]
			if l.Fix.Target == "" || l.Fix.Package != "" && l.Fix.Package != l.Name {
				continue
			}
			original := l.Fix
			open := []string{}
			var above []model.LastAffected
			for _, id := range l.Fix.Unresolved {
				last := ""
				if k := slices.IndexFunc(l.Advisories, func(a model.Advisory) bool { return slices.Contains(a.IDs, id) }); k >= 0 {
					last = facts.AboveLastAffected(policy, everyAliasRead(p.Ecosystem, l.Name, l.Advisories[k]), l.Fix.Target)
				}
				if last == "" {
					open = append(open, id)
				} else {
					above = append(above, model.LastAffected{ID: id, Version: last})
				}
			}
			if above == nil {
				continue
			}
			if l.ToolFix == nil {
				l.ToolFix = &original
			}
			l.Fix.Unresolved, l.Fix.AboveLastAffected = open, above
		}
	}
}
