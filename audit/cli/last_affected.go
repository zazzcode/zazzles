package cli

import (
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/enrich"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/run"
)

// everyAliasRead returns the advisory's OSV entries for the package when the record of every
// alias was looked up and their ranges hold the installed version, and nil otherwise.
func everyAliasRead(ecosystem string, l model.Library, a model.Advisory) []model.OSVAffected {
	if a.Enrichment == nil || a.Enrichment.OSV == nil {
		return nil
	}
	aliases, readable := enrich.AliasIDs(a.Enrichment.OSV.ID, a.IDs, a.Enrichment.Aliases)
	if !readable || slices.ContainsFunc(aliases, func(id string) bool { return !slices.Contains(a.Enrichment.OSV.AliasRecords, id) }) {
		return nil
	}
	entries := facts.OSVAffectedFor(ecosystem, l.Name, a)
	if !facts.OSVRangesHold(versionPolicy(ecosystem), entries, l.Version) {
		return nil // The ranges do not describe what the audit tool reports.
	}
	return entries
}

// toolRangeAdmits reports whether the audit tool's own ranges leave version out. Only pip-audit
// gives no range. Any other tool must give ranges that can be read, or they could still hold
// version.
func toolRangeAdmits(policy facts.VersionPolicy, a model.Advisory, version string) bool {
	if a.Source == run.PipAudit {
		return true
	}
	return len(a.ToolRanges) > 0 && !slices.ContainsFunc(a.ToolRanges, func(r model.ToolRange) bool {
		if r.Python != nil {
			return r.Python.Holds(version)
		}
		return !rangeLeavesOut(policy, r.Expression, version)
	})
}

func rangeLeavesOut(policy facts.VersionPolicy, affected, version string) bool {
	if policy.NPM && !policy.Stable(version) {
		// npm audit orders a prerelease within a range, while a plain match leaves it out unless
		// the range names a prerelease of the same version.
		base, _, _ := strings.Cut(version, "-")
		alternatives := strings.Split(affected, "||")
		for i := range alternatives {
			alternatives[i] += " >=" + base + "-0"
		}
		affected = strings.Join(alternatives, "||")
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
		if !policy.Known() {
			continue
		}
		for j := range p.Libraries {
			l := &p.Libraries[j]
			if l.Fix.Target == "" || l.Fix.Package != "" && l.Fix.Package != l.Name {
				continue
			}
			original := l.Fix
			// Build metadata and a Python local label do not put a release above its own version.
			target, _, _ := strings.Cut(l.Fix.Target, "+")
			open := []string{}
			var above []model.LastAffected
			for _, id := range l.Fix.Unresolved {
				last := ""
				for _, a := range l.Advisories {
					if a.IDs[0] != id {
						continue
					}
					// npm gives each range of an advisory its own record with the same ID.
					last = ""
					if toolRangeAdmits(policy, a, target) {
						last = facts.AboveLastAffected(policy, everyAliasRead(p.Ecosystem, *l, a), target)
					}
					if last == "" {
						break
					}
				}
				if settled := (model.LastAffected{ID: id, Version: last}); last == "" {
					open = append(open, id)
				} else if !slices.Contains(above, settled) {
					above = append(above, settled)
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
