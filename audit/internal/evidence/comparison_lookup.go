package evidence

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/enrich"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// Lookup kinds, match labels and alias coverage values.
const (
	kindTracking       = "tracking"
	matchedByID        = "id"
	matchedByAlias     = "alias"
	matchedByLibrary   = "library"
	coverageComplete   = "complete"
	coverageIncomplete = "incomplete"
)

// Lookup failures; the command exits 2 on each and prints nothing.
var (
	ErrUnknownAdvisory    = errors.New("unknown_advisory")
	ErrUnknownLibrary     = errors.New("unknown_library")
	ErrAliasesNotEnriched = errors.New("aliases_not_enriched")
)

// LookupLimit is the largest lookup document; it is separate from ComparisonLimit because a
// lookup reads the uncut tracking and units.
var LookupLimit = 4 << 20

// lookupEcosystem reports whether a --library query may name the ecosystem after its last @: one that
// Audit audits, or "composer", which names PHP packages.
func lookupEcosystem(name string) bool {
	return len(model.EcosystemOf(model.ProjectEcosystem(name)).Tools) > 0
}

// parseLibraryQuery splits NAME[@ECOSYSTEM] at the last @ when the rest is a known ecosystem,
// so a scoped npm name such as @scope/pkg keeps its leading @.
func parseLibraryQuery(query string) (name, ecosystem string) {
	if i := strings.LastIndex(query, "@"); i > 0 && i < len(query)-1 && lookupEcosystem(query[i+1:]) {
		return query[:i], query[i+1:]
	}
	return query, ""
}

// libraryMatches compares a library entry with a parsed query: names exactly, except Python
// names in their normalized form; npm, pnpm and yarn are distinct ecosystems.
func libraryMatches(l LibraryTrack, name, ecosystem string) bool {
	if ecosystem != "" && l.Ecosystem != ecosystem {
		return false
	}
	if l.Ecosystem == "python" {
		normalized := model.PythonPackage(name)
		return normalized != "" && normalized == model.PythonPackage(l.Package)
	}
	return l.Package == name
}

// advisoryMatch reports how an advisory entry matches an ID: by one of its tool IDs, by one of
// its enrichment aliases, or not at all. Both compare case-insensitively.
func advisoryMatch(a AdvisoryTrack, id string) string {
	equal := func(x string) bool { return strings.EqualFold(x, id) }
	switch {
	case slices.ContainsFunc(a.IDs, equal):
		return matchedByID
	case slices.ContainsFunc(a.Aliases, equal):
		return matchedByAlias
	}
	return ""
}

// Lookup selects tracking entries by advisory ID or alias, or by library, from each comparison
// of an uncut evidence document. It never joins entries by alias: one CVE can match several
// keys, and each is listed. Exactly one of advisory and library is set.
func Lookup(e ComparisonEvidence, advisory, library string) (TrackingLookup, error) {
	l := TrackingLookup{Schema: ComparisonSchema, Kind: kindTracking, Algorithm: ComparisonAlgorithm, AliasCoverage: coverageComplete,
		Comparisons: []TrackingComparison{}}
	name, ecosystem := parseLibraryQuery(library)
	if advisory != "" {
		l.Query.Advisory = optional(advisory)
	} else {
		l.Query.Library = optional(name)
		if ecosystem != "" {
			l.Query.Ecosystem = optional(ecosystem)
		}
	}
	cve := advisory != "" && enrich.IsCVE(strings.ToUpper(advisory))
	matched := false
	for _, v := range e.Comparisons {
		if cve && (!v.Tracking.AliasesEnriched.Before || !v.Tracking.AliasesEnriched.After) {
			l.AliasCoverage = coverageIncomplete
		}
		c := TrackingComparison{Role: v.Role, ComparisonID: v.ComparisonID, Status: v.Status, Binding: v.Binding, Claim: v.Claim,
			Advisories: []AdvisoryMatch{}, Libraries: []LibraryTrack{}, Units: []UnitResult{}, Rows: []TrackedRows{}}
		keys := map[string]bool{}
		packages := map[string]bool{}
		if advisory != "" {
			for _, a := range v.Tracking.Advisories {
				if by := advisoryMatch(a, advisory); by != "" {
					c.Advisories = append(c.Advisories, AdvisoryMatch{AdvisoryTrack: a, MatchedBy: by})
					packages[a.Project+"\x00"+a.Ecosystem+"\x00"+a.Package] = true
				}
			}
			for _, lib := range v.Tracking.Libraries {
				if packages[lib.Project+"\x00"+lib.Ecosystem+"\x00"+lib.Package] {
					c.Libraries = append(c.Libraries, lib)
				}
			}
		} else {
			for _, lib := range v.Tracking.Libraries {
				if libraryMatches(lib, name, ecosystem) {
					c.Libraries = append(c.Libraries, lib)
					packages[lib.Project+"\x00"+lib.Ecosystem+"\x00"+lib.Package] = true
				}
			}
			for _, a := range v.Tracking.Advisories {
				if packages[a.Project+"\x00"+a.Ecosystem+"\x00"+a.Package] {
					c.Advisories = append(c.Advisories, AdvisoryMatch{AdvisoryTrack: a, MatchedBy: matchedByLibrary})
				}
			}
		}
		for _, a := range c.Advisories {
			keys[a.Project+"\x00"+a.Key] = true
			if a.Status == trackNew {
				c.Rows = append(c.Rows, TrackedRows{Project: a.Project, Key: a.Key, RowIDs: a.RowIDs, RowIDsOmitted: a.RowIDsOmitted})
			}
		}
		for _, u := range v.Units {
			if slices.ContainsFunc(u.Advisories, func(a UnitAdvisory) bool { return keys[u.Project+"\x00"+a.Key] }) {
				c.Units = append(c.Units, u)
			}
		}
		matched = matched || len(c.Advisories) > 0
		l.Comparisons = append(l.Comparisons, c)
	}
	switch {
	case matched:
		return l, nil
	case advisory == "":
		return l, ErrUnknownLibrary
	case l.AliasCoverage == coverageIncomplete:
		return l, ErrAliasesNotEnriched
	default:
		return l, ErrUnknownAdvisory
	}
}

// MarshalLookup encodes a lookup as compact JSON with one trailing LF within LookupLimit. A
// lookup over its cap fails with ErrComparisonLimit and nothing is printed.
func MarshalLookup(l TrackingLookup) ([]byte, error) {
	data, err := encodeAny(l)
	if err == nil && len(data) > LookupLimit {
		return nil, fmt.Errorf("%w: the lookup is %d bytes, over its %d-byte cap", ErrComparisonLimit, len(data), LookupLimit)
	}
	return data, err
}
