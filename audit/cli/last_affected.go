package cli

import (
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/enrich"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// everyAliasRead returns the advisory's OSV entries for the package when the record of every
// alias was looked up and the entries hold the installed version, and nil otherwise.
func everyAliasRead(ecosystem string, l model.Library, a model.Advisory) []model.OSVAffected {
	if a.Enrichment == nil || a.Enrichment.OSV == nil {
		return nil
	}
	aliases, readable := enrich.AliasIDs(a.Enrichment.OSV.ID, a.IDs, a.Enrichment.Aliases)
	if !readable || slices.ContainsFunc(aliases, func(id string) bool { return !slices.Contains(a.Enrichment.OSV.AliasRecords, id) }) {
		return nil
	}
	entries := facts.OSVAffectedFor(ecosystem, l.Name, a)
	if !facts.OSVAffects(versionPolicy(ecosystem), entries, l.Version) {
		return nil // The ranges do not describe what the audit tool reports.
	}
	return entries
}

// toolRangeAdmits reports whether the audit tool's own range, when it gave one, leaves version out.
func toolRangeAdmits(policy facts.VersionPolicy, a model.Advisory, version string) bool {
	affected := a.Affected
	if affected == "" {
		affected = model.PythonAdvisorySpecifier(a)
	}
	if affected == "" {
		return true
	}
	hit, known := policy.Match(version, affected)
	return known && !hit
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
				if k := slices.IndexFunc(l.Advisories, func(a model.Advisory) bool { return a.IDs[0] == id }); k >= 0 &&
					toolRangeAdmits(policy, l.Advisories[k], l.Fix.Target) {
					last = facts.AboveLastAffected(policy, everyAliasRead(p.Ecosystem, *l, l.Advisories[k]), l.Fix.Target)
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
