package freshness

import (
	"context"
	"maps"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
)

const maintenanceAgeDays = 365

// Evaluate enriches the full local inventory. The returned compact registry
// evidence can be published with the bundle and reused on replacement runs.
func Evaluate(ctx context.Context, inventories [][]model.LockedPackage, reports []*model.Maintenance,
	out string, now time.Time, maxAge time.Duration, offline bool, transport http.RoundTripper) ([]byte, error) {
	allowed := map[string]bool{}
	for _, inventory := range inventories {
		for _, p := range inventory {
			allowed[p.Name] = allowed[p.Name] || p.Public
		}
	}
	results := map[string]lookup{}
	if !offline {
		results = resolveNames(ctx, allowed, out, now, maxAge, transport)
	}
	for i, inventory := range inventories {
		report := reports[i]
		if report == nil {
			continue
		}
		for _, item := range inventory {
			found := results[item.Name]
			switch {
			case !item.Public:
				found = lookup{state: "unverified"}
			case offline:
				found.state = "offline"
			}
			report.Packages = append(report.Packages, assess(item, found, now))
		}
	}
	if offline {
		return nil, nil
	}
	cache := map[string]metadata{}
	for key, result := range results {
		if result.state == "fetched" {
			cache[key] = result.record
		}
	}
	return encodeCache(cache)
}

func resolveNames(ctx context.Context, allowed map[string]bool, out string, now time.Time, maxAge time.Duration,
	transport http.RoundTripper) map[string]lookup {
	previous := loadCache(out)
	var names []string
	picked := map[string]lookup{}
	for _, name := range slices.Sorted(maps.Keys(allowed)) {
		if !allowed[name] {
			continue
		}
		if saved := previous[name]; maxAge > 0 && saved.Releases != nil && !saved.Fetched.After(now) &&
			now.Sub(saved.Fetched) < maxAge {
			picked[name] = lookup{record: saved, state: "fetched"}
		} else {
			names = append(names, name)
		}
	}
	client := registryClient(transport)
	result := make([]lookup, len(names))
	var workers sync.WaitGroup
	for worker := range min(4, len(names)) {
		workers.Go(func() {
			for i := worker; i < len(names); i += 4 {
				result[i] = fetch(ctx, client, names[i], now)
			}
		})
	}
	workers.Wait()
	for i, name := range names {
		picked[name] = result[i]
	}
	return picked
}

func assess(pkg model.LockedPackage, result lookup, now time.Time) model.PackageHealth {
	row := model.PackageHealth{Name: pkg.Name, Version: pkg.Version, Scope: pkg.Scope, Direct: pkg.Direct, Metadata: result.state}
	releases := result.record.Releases
	installed := releases[pkg.Version]
	published := safePublished(pkg.Published, now)
	if published != "" {
		row.PublicationSource = "pnpm_lockfile"
	} else if published = safePublished(installed.Published, now); published != "" {
		row.PublicationSource = "npm_registry"
	}
	row.Published = published
	if at, err := time.Parse(time.RFC3339Nano, published); err == nil {
		days := int(now.Sub(at) / (24 * time.Hour))
		row.ReleaseAgeDays = &days
		row.StaleLockedVersion = days >= maintenanceAgeDays
	}
	row.Deprecated = model.CleanDescription(installed.Deprecated)
	var oldest, lastPublished time.Time
	unknownRange := false
	for version, release := range releases {
		if !model.IsVersion(version) {
			continue
		}
		at, dateErr := time.Parse(time.RFC3339Nano, safePublished(release.Published, now))
		if dateErr == nil && (at.After(lastPublished) || at.Equal(lastPublished) && version > row.LastPublishedVersion) {
			lastPublished = at
			row.LastPublished = at.Format(time.RFC3339Nano)
			row.LastPublishedVersion = version
		}
		stable, _, _ := strings.Cut(version, "+")
		if strings.Contains(stable, "-") || release.Deprecated != "" ||
			model.CompareVersions(version, pkg.Version) <= 0 {
			continue
		}
		if dateErr == nil && (oldest.IsZero() || at.Before(oldest)) {
			oldest = at
		}
		row.Latest = newest(row.Latest, version)
		if pkg.Direct {
			matches, known := matchesRanges(version, pkg.Ranges)
			unknownRange = unknownRange || !known
			if known && matches {
				row.WithinRange = newest(row.WithinRange, version)
			}
		}
	}
	row.NoRecentRelease = !lastPublished.IsZero() && now.Sub(lastPublished) >= maintenanceAgeDays*24*time.Hour
	if !oldest.IsZero() {
		row.UpdateSince = oldest.Format(time.RFC3339Nano)
		row.Overdue = now.Sub(oldest) >= maintenanceAgeDays*24*time.Hour
	}
	if row.Latest != "" {
		switch {
		case !pkg.Direct:
			row.UpdateStatus = "parent_review"
		case row.WithinRange != "":
			row.UpdateStatus = "within_range"
		case unknownRange:
			row.UpdateStatus = "range_unknown"
		default:
			row.UpdateStatus = "requires_range_change"
		}
	}
	return row
}

func newest(current, version string) string {
	if model.CompareVersions(version, current) > 0 {
		return version
	}
	return current
}

func matchesRanges(version string, ranges []string) (bool, bool) {
	if len(ranges) == 0 {
		return false, false
	}
	for _, constraint := range ranges {
		if matches, known := npm.MatchRange(version, constraint); !known || !matches {
			return false, known
		}
	}
	return true, true
}
