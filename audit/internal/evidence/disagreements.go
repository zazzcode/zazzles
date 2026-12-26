package evidence

import (
	"cmp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/compare"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// Disagreement reasons, a closed list, and the step that recovers each.
const (
	reasonRangeExcludes   = "range_excludes_reported_version"
	reasonInvalidInterval = "range_invalid_interval"
	reasonUnsupported     = "range_unsupported_syntax"
	reasonAbsent          = "advisory_absent_from_source"
	reasonAliasUnlinked   = "alias_unlinked"
	reasonFixDisagrees    = "fix_version_disagrees"
)

var disagreementSteps = map[string]string{
	reasonRangeExcludes: "source_reconciliation", reasonInvalidInterval: "supported_advisory_range",
	reasonUnsupported: "supported_advisory_range", reasonAbsent: "source_reconciliation",
	reasonAliasUnlinked: "alias_evidence", reasonFixDisagrees: "source_reconciliation",
}

// Claims and range states.
const (
	claimAffected    = "affected"
	claimNotAffected = "not_affected"
	claimUnknown     = "unknown"
	rangeAbsent      = "absent"
	// tagDisagreement domain-tags a disagreement ID.
	tagDisagreement = Schema + " disagreement"
)

// How a row's claims name one advisory.
const (
	basisSameAdvisory  = "same_advisory"
	basisSameID        = "same_id"
	basisCapturedAlias = "captured_alias"
	basisLookupOnly    = "lookup_only"
	basisNone          = "none"
)

// DisagreeingFixes returns, in order, each NVD fixed release equal to no fixed version the
// advisory database states, with the database's fixed versions sorted and unique. Without a
// database fixed version nothing disagrees, and without the versions of the ecosystem nothing is compared.
func DisagreeingFixes(versions *model.VersionScheme, database, nvd []string) (disagreeing, stated []string) {
	if versions == nil {
		return nil, nil
	}
	for _, fixed := range nvd {
		if len(database) > 0 && !slices.ContainsFunc(database, func(d string) bool { return versions.Compare(d, fixed) == 0 }) {
			disagreeing = append(disagreeing, fixed)
		}
	}
	if len(disagreeing) == 0 {
		return nil, nil
	}
	stated = slices.Clone(database)
	slices.SortFunc(stated, versions.Compare)
	return disagreeing, slices.Compact(stated)
}

// tuple is one installed tuple of a project with its version policy.
type tuple struct {
	project, ecosystem, name, version, copy string
	policy                                  facts.VersionPolicy
}

func (t tuple) row(reason, key, basis string, claims []Claim) Disagreement {
	slices.SortFunc(claims, func(a, b Claim) int {
		return cmp.Or(cmp.Compare(a.Source, b.Source), cmp.Compare(a.Advisory, b.Advisory), compareOptional(a.Range, b.Range),
			cmp.Compare(a.RangeState, b.RangeState))
	})
	return Disagreement{ID: compare.Hash(tagDisagreement, []byte(t.project), []byte(t.name), []byte(t.version), []byte(t.copy),
		[]byte(reason), []byte(key)), Project: t.project, Package: t.name, Version: optional(t.version), Copy: optional(t.copy),
		Claims: claims, AliasBasis: basis, Reason: reason, State: "open", NextStep: disagreementSteps[reason]}
}

// disagreements lists the tuples of each project the detector supplied where saved sources do
// not support one claim. Equal totals across sources are never read as agreement: each tuple
// stands on its own claims.
func disagreements(policy func(string) facts.VersionPolicy, views []projectView) []Disagreement {
	var rows []Disagreement
	for _, v := range views {
		if !v.records {
			continue
		}
		p := v.project
		base := tuple{project: p.Dir, ecosystem: p.Ecosystem, policy: policy(p.Ecosystem)}
		for _, l := range p.Libraries {
			t := base
			t.name, t.version = l.Name, l.Version
			for _, a := range l.Advisories {
				rows = append(rows, t.recordRows(a)...)
			}
			rows = append(rows, t.unlinked(l.Advisories)...)
		}
		if v.copies == nil {
			continue
		}
		for _, c := range v.copies.Copies {
			if c.Status == statusUnknown && c.Reason == "advisory_conflict" {
				t := base
				t.name, t.version, t.copy = c.Name, c.Version, c.ID
				rows = append(rows, t.conflict(p.Libraries)...)
			}
		}
	}
	slices.SortFunc(rows, func(a, b Disagreement) int { return cmp.Compare(a.ID, b.ID) })
	return slices.CompactFunc(rows, func(a, b Disagreement) bool { return a.ID == b.ID })
}

// recordRows compares one advisory's detector claim with what OSV and NVD saved for the record.
func (t tuple) recordRows(a model.Advisory) []Disagreement {
	id, detector := a.ID(), t.detectorClaim(a)
	osv, excluded := t.osvClaims(a)
	var rows []Disagreement
	for _, check := range []struct{ reason, state string }{
		{reasonInvalidInterval, facts.RangeInvalidInterval}, {reasonUnsupported, facts.RangeUnsupportedSyntax},
	} {
		if slices.ContainsFunc(osv, func(c Claim) bool { return c.RangeState == check.state }) {
			rows = append(rows, t.row(check.reason, id, basis(a, osv), append([]Claim{detector}, osv...)))
		}
	}
	if excluded {
		rows = append(rows, t.row(reasonRangeExcludes, id, basis(a, osv), append([]Claim{detector}, osv...)))
	}
	if e := a.Enrichment; e != nil {
		absent := []Claim{detector}
		for source, state := range map[string]string{"osv": e.Status.OSV, "nvd": e.Status.NVD} {
			if state == "not_found" {
				asked := id
				if own := a.PublisherID(); source == "osv" && own != "" {
					asked = own
				}
				absent = append(absent, Claim{Source: source, Advisory: asked, Aliases: aliasesOf(a, asked), RangeState: rangeAbsent, Claim: claimUnknown})
			}
		}
		if len(absent) > 1 {
			rows = append(rows, t.row(reasonAbsent, id, basis(a, absent[1:]), absent))
		}
		if fixes := t.nvdFixClaims(a); len(fixes) > 0 {
			claims := append(slices.Clone(osv), fixes...)
			rows = append(rows, t.row(reasonFixDisagrees, id, basis(a, claims), claims))
		}
	}
	return rows
}

// claimant names who claims a record's advisory: the detector, or the package's publisher.
func claimant(a model.Advisory) string {
	if a.Source == model.SourcePublisher {
		return model.SourcePublisher
	}
	return sourceDetector
}

func (t tuple) detectorClaim(a model.Advisory) Claim {
	c := Claim{Source: claimant(a), Advisory: a.ID(), Aliases: aliasesOf(a, a.ID()), RangeState: rangeAbsent, Claim: claimAffected}
	if a.Affected != "" {
		c.Range, c.RangeState = text(model.CleanText(a.Affected)), facts.RangeUnsupportedSyntax
		if t.policy.Known() {
			if _, supported := t.policy.Match(t.version, a.Affected); supported {
				c.RangeState = facts.RangeValid
			}
		}
	}
	return c
}

// osvClaims classifies every OSV range for the record's package. excluded reports that OSV
// decidably excludes the version: every range is valid, none holds it and no listed version
// equals it.
func (t tuple) osvClaims(a model.Advisory) (claims []Claim, excluded bool) {
	entries := facts.OSVAffectedFor(t.ecosystem, t.name, a)
	excluded = len(entries) > 0 && t.policy.Reads(t.version)
	for _, entry := range entries {
		excluded = excluded && !slices.ContainsFunc(entry.Versions, func(v string) bool {
			return !t.policy.Reads(v) || t.policy.Compare(v, t.version) == 0
		})
		record := cmp.Or(entry.Record, a.Enrichment.OSV.ID)
		for _, class := range facts.ClassifyOSVRanges(t.policy, entry, t.version) {
			c := Claim{Source: "osv", Advisory: record, Aliases: aliasesOf(a, record),
				Range: text(eventText(class.Range.Events)), RangeState: class.State, Claim: claimUnknown}
			if class.State == facts.RangeValid {
				c.Claim = claimNotAffected
				if class.Affected {
					c.Claim = claimAffected
				}
			}
			excluded = excluded && c.Claim == claimNotAffected
			claims = append(claims, c)
		}
	}
	return claims, excluded && len(claims) > 0
}

// nvdFixClaims states each NVD fixed release that the advisory database's fixed versions
// disagree with, as the report's "Sources disagree" warning does.
func (t tuple) nvdFixClaims(a model.Advisory) []Claim {
	e := a.Enrichment
	var database, nvd []string
	if e.OSV != nil {
		for _, affected := range e.OSV.Affected {
			for _, r := range affected.Ranges {
				for _, event := range r.Events {
					if event.Fixed != "" && !slices.Contains(database, event.Fixed) {
						database = append(database, event.Fixed)
					}
				}
			}
		}
	}
	for _, n := range e.NVD {
		if n.FixedRelease != nil && n.FixedRelease.Version != "" && !slices.Contains(nvd, n.FixedRelease.Version) {
			nvd = append(nvd, n.FixedRelease.Version)
		}
	}
	disagreeing, _ := DisagreeingFixes(model.VersionsOf(t.ecosystem), database, nvd)
	var claims []Claim
	for _, n := range e.NVD {
		if n.FixedRelease == nil || !slices.Contains(disagreeing, n.FixedRelease.Version) {
			continue
		}
		fixed := n.FixedRelease.Version
		c := Claim{Source: "nvd", Advisory: n.CVE, Aliases: aliasesOf(a, n.CVE), Range: text("<" + model.CleanText(fixed)),
			RangeState: facts.RangeUnsupportedSyntax, Claim: claimUnknown}
		if t.policy.Reads(fixed) && t.policy.Reads(t.version) {
			c.RangeState, c.Claim = facts.RangeValid, claimNotAffected
			if t.policy.Compare(t.version, fixed) < 0 {
				c.Claim = claimAffected
			}
		}
		claims = append(claims, c)
	}
	return claims
}

// unlinked pairs a record's advisories whose IDs come from different namespaces and share no
// captured ID or alias. Two IDs of one namespace name distinct advisories by construction.
func (t tuple) unlinked(advisories []model.Advisory) []Disagreement {
	var rows []Disagreement
	for i, a := range advisories {
		for _, b := range advisories[i+1:] {
			if namespace(a.ID()) == namespace(b.ID()) || slices.ContainsFunc(knownIDs(a), func(id string) bool { return slices.Contains(knownIDs(b), id) }) {
				continue
			}
			pair := []string{a.ID(), b.ID()}
			slices.Sort(pair)
			rows = append(rows, t.row(reasonAliasUnlinked, strings.Join(pair, " "), basisNone, []Claim{t.detectorClaim(a), t.detectorClaim(b)}))
		}
	}
	return rows
}

// conflict states each advisory of a copy the native report names whose detector range
// excludes the copy's version: the evidence behind the copy's advisory_conflict.
func (t tuple) conflict(libraries []model.Library) []Disagreement {
	if !t.policy.Known() {
		return nil
	}
	var rows []Disagreement
	for _, l := range libraries {
		if l.Name != t.name {
			continue
		}
		for _, a := range l.Advisories {
			if a.Source == model.SourcePublisher {
				continue
			}
			if matches, supported := t.policy.Match(t.version, a.Affected); a.Affected == "" || !supported || matches {
				continue
			}
			reported := t.detectorClaim(a)
			reported.Range, reported.RangeState = nil, rangeAbsent
			stated := t.detectorClaim(a)
			stated.Claim = claimNotAffected
			rows = append(rows, t.row(reasonRangeExcludes, a.ID(), basisSameAdvisory, []Claim{reported, stated}))
		}
	}
	return rows
}

// basis names how the other sources' claims relate to the detector's advisory.
func basis(a model.Advisory, claims []Claim) string {
	out := basisSameID
	for _, c := range claims {
		switch {
		case slices.Contains(a.IDs, c.Advisory):
		case a.Enrichment != nil && slices.Contains(a.Enrichment.Aliases, c.Advisory):
			out = basisCapturedAlias
		default:
			return basisLookupOnly
		}
	}
	return out
}

// knownIDs are an advisory's IDs and captured aliases.
func knownIDs(a model.Advisory) []string {
	ids := slices.Clone(a.IDs)
	if a.Enrichment != nil {
		ids = append(ids, a.Enrichment.Aliases...)
	}
	return ids
}

// aliasesOf lists an advisory's known IDs other than the claimed one, sanitized, sorted and
// unique.
func aliasesOf(a model.Advisory, claimed string) []string {
	out := []string{}
	for _, id := range knownIDs(a) {
		if id != claimed {
			out = append(out, model.CleanText(id))
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// namespace is an ID's prefix before its first '-' or ':'.
func namespace(id string) string {
	if i := strings.IndexAny(id, "-:"); i >= 0 {
		return id[:i]
	}
	return id
}

// eventText writes OSV events as saved, kind:version in order, so an unordered interval reads
// as one.
func eventText(events []model.OSVRangeEvent) string {
	var parts []string
	for _, e := range events {
		for _, field := range [][2]string{{"introduced", e.Introduced}, {"fixed", e.Fixed}, {"last_affected", e.LastAffected}, {"limit", e.Limit}} {
			if field[1] != "" {
				// Each version is sanitized on its own: a path after "fixed:" starts no token.
				parts = append(parts, field[0]+":"+model.CleanText(field[1]))
			}
		}
	}
	return model.CleanText(strings.Join(parts, " "))
}
