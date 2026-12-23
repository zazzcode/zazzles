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

// AliasIDs lists the IDs, other than the record's own, that name an OSV record. OSV publishes no
// Packagist (PKSA) records.
func AliasIDs(record string, ids []string) []string {
	return slices.DeleteFunc(distinct(slices.Clone(ids)), func(id string) bool {
		return id == record || !osvID(id) || strings.HasPrefix(id, "PKSA-")
	})
}

// readAliases reads the OSV record of every alias of an advisory whose own record names no
// fixed release. The record of a CVE often names no package, while an alias gives the range and
// its last affected version. An advisory takes the entries only when every alias was answered,
// because a missing one could affect more releases.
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
