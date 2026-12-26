package enrich

import (
	"context"
	"reflect"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// lookupOSV adds the OSV record of each ID to found.
func lookupOSV(ctx context.Context, cache *Cache, ids []string, found map[string]result[*osvRecord]) {
	results := parallelLookup(ids, cache.options.Workers, func(id string) lookedUp[*osvRecord] {
		r := cache.fetch(ctx, OSV, id)
		value, status := readOSV(r, id)
		if status.state != failed {
			cache.store(OSV, id, r)
		}
		return lookedUp[*osvRecord]{result[*osvRecord]{value, status}, r.cached}
	})
	for _, id := range ids {
		r := results[id]
		status, keep := cache.offlineStatus(r.cached, r.status)
		if !keep {
			r.value = nil
		}
		found[id] = result[*osvRecord]{r.value, status}
	}
}

// AliasIDs lists the IDs, other than the record's own, that name an OSV record. It returns false
// when the record or the audit tool names an alias that Audit cannot look up. OSV publishes no
// Packagist (PKSA) records, and a Bitnami (BIT) record names only Bitnami packages.
func AliasIDs(record string, toolIDs, aliases []string) ([]string, bool) {
	if slices.ContainsFunc(aliases, func(id string) bool { return !osvID(id) && !strings.HasPrefix(id, "BIT-") }) ||
		slices.ContainsFunc(toolIDs, func(id string) bool { return strings.HasPrefix(id, "MAL-") }) {
		return nil, false
	}
	return slices.DeleteFunc(distinct(slices.Concat(toolIDs, aliases)), func(id string) bool {
		return id == record || !osvID(id) || strings.HasPrefix(id, "PKSA-")
	}), true
}

// namesFixedRelease reports whether a range that holds the installed version ends in a fixed
// release, under the version rules of the ecosystem.
func namesFixedRelease(ecosystem, version string, entries []model.OSVAffected) bool {
	below := func(a, b string) bool {
		switch ecosystem {
		case "PyPI":
			order, known := model.ComparePythonVersions(a, b)
			return known && order < 0
		case "Packagist":
			return model.IsComposerStable(a) && model.IsComposerStable(b) && model.CompareComposerVersions(a, b) < 0
		}
		versions := model.VersionsOf(ecosystem)
		if versions == nil {
			return false
		}
		// npm records also write a bound such as "13.0".
		if model.NPMPackages(ecosystem) && strings.Trim(b, "0123456789.") == "" {
			b += strings.Repeat(".0", max(0, 2-strings.Count(b, ".")))
		}
		return versions.Valid(a) && versions.Valid(b) && versions.Compare(a, b) < 0
	}
	for _, entry := range entries {
		for _, scope := range entry.Ranges {
			if scope.Type != "SEMVER" && scope.Type != "ECOSYSTEM" {
				continue
			}
			open := false
			for _, event := range scope.Events {
				if event.Introduced != "" {
					open = event.Introduced == "0" || !below(version, event.Introduced)
				} else if open && event.Fixed != "" && below(version, event.Fixed) {
					return true
				} else {
					open = false
				}
			}
		}
	}
	return false
}

// readAliases reads the OSV record of every alias of an advisory whose own record names no
// fixed release. The record of a CVE often names no package, while an alias gives the range and
// its last affected version. An advisory takes the entries only when every alias was answered
// and none is withdrawn, because a missing one could affect more releases.
func readAliases(ctx context.Context, f *model.Findings, rows []*advisoryTarget, cache *Cache, found map[string]result[*osvRecord]) {
	var missing []string
	for _, row := range rows {
		for _, id := range row.aliases {
			if _, ok := found[id]; !ok {
				missing = append(missing, id)
			}
		}
	}
	lookupOSV(ctx, cache, distinct(missing), found)
	for _, row := range rows {
		answered := true
		var entries []model.OSVAffected
		for _, id := range row.aliases {
			r := found[id]
			recordFailure(OSV, id, r.status, row.advisory.Enrichment, f)
			answered = answered && r.status.state != failed && r.status.state != skipped
			if r.value == nil {
				continue
			}
			answered = answered && r.value.Withdrawn == ""
			detail, _ := r.value.detail(row.ecosystem, row.library.Name, row.library.Version)
			entries = append(entries, detail.Affected...)
			for i := len(entries) - len(detail.Affected); i < len(entries); i++ {
				entries[i].Record = r.value.ID
			}
		}
		if !answered || len(row.aliases) == 0 {
			continue
		}
		own := row.advisory.Enrichment.OSV
		own.AliasRecords = row.aliases
		for _, entry := range entries {
			same := func(have model.OSVAffected) bool {
				have.Record = entry.Record
				return reflect.DeepEqual(have, entry)
			}
			if !slices.ContainsFunc(own.Affected, same) {
				own.Affected = append(own.Affected, entry)
			}
		}
	}
}
