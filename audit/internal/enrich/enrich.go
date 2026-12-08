package enrich

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

const (
	DetailsFetched = "enabled"
	DetailsOffline = "offline"
	// DetailsCached marks an offline run whose every lookup the shared cache answered, and
	// DetailsPartial one where it answered some.
	DetailsCached  = "cached"
	DetailsPartial = "partial"
)

// cachedState is the per-advisory status of a lookup an offline run answered from the cache.
const cachedState = "cached"

// HasDetails reports whether advisory_details means enrichment evidence is present.
func HasDetails(details string) bool { return model.EnrichedDetails(details) }

type result[T any] struct {
	value  T
	status lookupStatus
}

// lookedUp is a result and whether it came from the shared cache.
type lookedUp[T any] struct {
	result[T]
	cached bool
}

type advisoryTarget struct {
	ecosystem string
	library   *model.Library
	advisory  *model.Advisory
	osvID     string
	cves      []string
	fix       string
	fixSource string
}

func targets(f *model.Findings) []*advisoryTarget {
	var targets []*advisoryTarget
	for i := range f.Projects {
		p := &f.Projects[i]
		ecosystem := p.Ecosystem
		if ecosystem == "pnpm" {
			ecosystem = "npm"
		} else if ecosystem == "python" {
			ecosystem = "PyPI"
		} else if ecosystem == "php" {
			ecosystem = "Packagist"
		}
		for j := range p.Libraries {
			l := &p.Libraries[j]
			for k := range l.Advisories {
				a := &l.Advisories[k]
				targets = append(targets, &advisoryTarget{ecosystem: ecosystem, library: l, advisory: a, osvID: preferredOSVID(ecosystem, a.IDs)})
			}
		}
	}
	return targets
}

func preferredOSVID(ecosystem string, ids []string) string {
	prefixes := []string{"GHSA-", "CVE-", ""}
	if ecosystem == "Packagist" {
		prefixes = []string{"GHSA-", "CVE-", "PKSA-"}
	}
	for _, prefix := range prefixes {
		for _, id := range ids {
			if strings.HasPrefix(id, prefix) && osvID(id) {
				return id
			}
		}
	}
	return ""
}

// Clear removes derived data before either refresh or an offline render.
func Clear(f *model.Findings) {
	f.Limits = slices.DeleteFunc(f.Limits, func(s string) bool { return strings.HasPrefix(s, "advisory enrichment: ") })
	for i := range f.Projects {
		libs := f.Projects[i].Libraries
		for j := range libs {
			l := &libs[j]
			l.PythonVersion = f.Projects[i].Ecosystem == "python"
			if l.ToolFix != nil {
				l.Fix = *l.ToolFix
				l.ToolFix = nil
			}
			l.Rank = 0
			for k := range l.Advisories {
				l.Advisories[k].Enrichment = nil
				l.Advisories[k].Ordering = nil
			}
		}
		model.SortLibraries(libs)
	}
}

// Apply refreshes advisory evidence without altering the audit tool's fields. An offline cache
// answers lookups from the shared cache only.
func Apply(ctx context.Context, f *model.Findings, cache *Cache, sources []Source) {
	Clear(f)
	f.AdvisoryDetails = DetailsFetched
	rows := targets(f)
	var osvIDs []string
	for _, row := range rows {
		if row.osvID != "" {
			osvIDs = append(osvIDs, row.osvID)
		}
	}
	osv := map[string]result[*osvRecord]{}
	if slices.Contains(sources, OSV) {
		osvIDs = distinct(osvIDs)
		found := parallelLookup(osvIDs, cache.options.Workers, func(id string) lookedUp[*osvRecord] {
			r := cache.fetch(ctx, OSV, id)
			value, status := readOSV(r, id)
			if status.state != failed {
				cache.store(OSV, id, r)
			}
			return lookedUp[*osvRecord]{result[*osvRecord]{value, status}, r.cached}
		})
		for _, id := range osvIDs {
			r := found[id]
			status, keep := cache.offlineStatus(r.cached, r.status)
			if !keep {
				r.value = nil
			}
			osv[id] = result[*osvRecord]{r.value, status}
		}
	}
	var cves []string
	for _, row := range rows {
		row.advisory.Enrichment = &model.Enrichment{Aliases: []string{}}
		e := row.advisory.Enrichment
		ids := slices.Clone(row.advisory.IDs)
		if r := osv[row.osvID]; r.value != nil {
			e.Aliases = osvAliasIDs(r.value)
			ids = append(ids, e.Aliases...)
			e.OSV, row.fix = r.value.detail(row.ecosystem, row.library.Name, row.library.Version)
			if row.fix != "" {
				row.fixSource = "osv"
			}
		}
		for _, id := range distinct(ids) {
			if cvePattern.MatchString(id) {
				row.cves = append(row.cves, id)
			}
		}
		cves = append(cves, row.cves...)
		e.Status.OSV = statusFor(OSV, row.osvID, sources, osv, e, f)
	}
	cves = distinct(cves)

	nvd := map[string]result[*nvdRecord]{}
	if slices.Contains(sources, NVD) {
		cached := map[string]response{}
		pending := 0
		for _, id := range cves {
			if r, ok := cache.lookup(NVD, id); ok {
				cached[id] = r
			} else {
				pending++
			}
		}
		if pending > 10 && !cache.options.Offline && cache.client != nil && !cache.client.Keyed() && cache.options.NVDNotice != nil {
			cache.options.NVDNotice(pending)
		}
		for _, id := range cves {
			r, ok := cached[id]
			if !ok {
				r = cache.network(ctx, NVD, []string{id})
			}
			value, status := readNVD(r, id)
			if status.state != failed {
				cache.store(NVD, id, r)
			}
			status, keep := cache.offlineStatus(r.cached, status)
			if !keep {
				value = nil
			}
			nvd[id] = result[*nvdRecord]{value: value, status: status}
		}
	}
	kevVersion, kevEntries, kevStatus := "", map[string]model.KEVEntry{}, lookupStatus{state: skipped}
	if len(cves) > 0 && slices.Contains(sources, KEV) {
		r := cache.fetch(ctx, KEV, "")
		kevVersion, kevEntries, kevStatus = readKEV(r)
		if kevStatus.state != failed {
			cache.store(KEV, "", r)
		}
		var keep bool
		if kevStatus, keep = cache.offlineStatus(r.cached, kevStatus); !keep {
			kevVersion, kevEntries = "", map[string]model.KEVEntry{}
		}
	}
	epss := map[string]result[model.EPSSScore]{}
	if slices.Contains(sources, EPSS) {
		epss = fetchEPSS(ctx, cache, cves)
	}
	for _, row := range rows {
		row.applyCVE(f, sources, nvd, kevVersion, kevEntries, kevStatus, epss)
	}
	fillFixes(rows)
	f.Limits = slices.Compact(f.Limits)
	model.RankFindings(f)
	if cache.options.Offline {
		f.AdvisoryDetails = DetailsCached
		if cache.misses > 0 {
			f.AdvisoryDetails = DetailsPartial
			// An advisory the cache answered nothing for keeps its tool band everywhere.
			for _, row := range rows {
				if !row.advisory.Enrichment.CachedAnswer() {
					row.advisory.Ordering = nil
				}
			}
		}
	}
}

func (row *advisoryTarget) applyCVE(f *model.Findings, sources []Source, nvd map[string]result[*nvdRecord],
	kevVersion string, kev map[string]model.KEVEntry, kevStatus lookupStatus, epss map[string]result[model.EPSSScore]) {
	e := row.advisory.Enrichment
	var nvdStates, epssStates []string
	var releases []string
	for _, id := range row.cves {
		if record := nvd[id].value; record != nil {
			d := record.detail(row.ecosystem, row.library.Name, row.library.Version)
			e.NVD = append(e.NVD, d)
			if d.FixedRelease != nil {
				releases = append(releases, d.FixedRelease.Version)
			}
		}
		if score := epss[id].value; score.CVE != "" {
			e.EPSS = append(e.EPSS, score)
		}
		if kevStatus.state == fetched || kevStatus.state == cachedState {
			entry, listed := kev[id]
			if !listed {
				entry = model.KEVEntry{CVE: id, CatalogVersion: kevVersion}
			}
			e.KEV = append(e.KEV, entry)
		}
		n := statusFor(NVD, id, sources, nvd, e, f)
		p := statusFor(EPSS, id, sources, epss, e, f)
		nvdStates, epssStates = append(nvdStates, n), append(epssStates, p)
		e.CVEStatus = append(e.CVEStatus, model.CVESources{CVE: id, NVD: n, KEV: kevStatus.state, EPSS: p})
	}
	e.Status.NVD = aggregateStatus(nvdStates)
	e.Status.EPSS = aggregateStatus(epssStates)
	e.Status.KEV = kevStatus.state
	if len(row.cves) == 0 {
		e.Status.KEV = notApplicable
	} else {
		recordFailure(KEV, "", kevStatus, e, f)
	}
	if releases = distinct(releases); row.advisory.Source != "composer" && row.fix == "" && len(releases) == 1 {
		row.fix, row.fixSource = releases[0], "nvd"
	}
}

func statusFor[T any](source Source, id string, sources []Source, values map[string]result[T],
	e *model.Enrichment, f *model.Findings) string {
	if id == "" {
		return notApplicable
	}
	if !slices.Contains(sources, source) {
		return skipped
	}
	r := values[id].status
	recordFailure(source, id, r, e, f)
	return r.state
}

func recordFailure(source Source, id string, r lookupStatus, e *model.Enrichment, f *model.Findings) {
	if r.state != failed {
		return
	}
	key := string(source)
	if id != "" {
		key += ":" + id
	}
	if e.Status.Reasons == nil {
		e.Status.Reasons = map[string]string{}
	}
	e.Status.Reasons[key] = r.reason
	line := fmt.Sprintf("advisory enrichment: %s %s", key, r.reason)
	if !slices.Contains(f.Limits, line) {
		f.Limits = append(f.Limits, line)
	}
}

func aggregateStatus(states []string) string {
	for _, s := range []string{failed, fetched, cachedState, notFound, skipped} {
		if slices.Contains(states, s) {
			return s
		}
	}
	return notApplicable
}

func distinct(values []string) []string {
	slices.Sort(values)
	return slices.Compact(values)
}

func parallelLookup[T any](ids []string, workers int, lookup func(string) T) map[string]T {
	values := make([]T, len(ids))
	var wg sync.WaitGroup
	workers = max(1, workers)
	for worker := range min(workers, len(ids)) {
		wg.Go(func() {
			for i := worker; i < len(ids); i += workers {
				values[i] = lookup(ids[i])
			}
		})
	}
	wg.Wait()
	result := make(map[string]T, len(ids))
	for i, id := range ids {
		result[id] = values[i]
	}
	return result
}

func fetchEPSS(ctx context.Context, cache *Cache, ids []string) map[string]result[model.EPSSScore] {
	found := map[string]result[model.EPSSScore]{}
	var missing []string
	for _, id := range ids {
		if r, ok := cache.lookup(EPSS, id); ok {
			records, status := readEPSS(r)
			found[id] = cache.offlineEPSS(epssResult(records, status, id), true)
		} else {
			missing = append(missing, id)
		}
	}
	var batches []string
	for group := range slices.Chunk(missing, 100) {
		batches = append(batches, strings.Join(group, ","))
	}
	groups := parallelLookup(batches, cache.options.Workers, func(key string) map[string]result[model.EPSSScore] {
		ids := strings.Split(key, ",")
		r := cache.network(ctx, EPSS, ids)
		records, status := readEPSS(r)
		for id := range records {
			if !slices.Contains(ids, id) {
				status = invalidResponse
			}
		}
		group := make(map[string]result[model.EPSSScore], len(ids))
		for _, id := range ids {
			if status.state != failed {
				cache.storeEPSS(id, r)
			}
			group[id] = epssResult(records, status, id)
		}
		return group
	})
	for _, g := range groups {
		for id, r := range g {
			found[id] = cache.offlineEPSS(r, false)
		}
	}
	return found
}

// offlineEPSS applies the offline status to one CVE's score.
func (c *Cache) offlineEPSS(r result[model.EPSSScore], cached bool) result[model.EPSSScore] {
	status, keep := c.offlineStatus(cached, r.status)
	if !keep {
		return result[model.EPSSScore]{status: status}
	}
	return result[model.EPSSScore]{value: r.value, status: status}
}

func epssResult(records map[string]model.EPSSScore, status lookupStatus, id string) result[model.EPSSScore] {
	if status.state != fetched {
		return result[model.EPSSScore]{status: status}
	}
	if score, ok := records[id]; ok {
		return result[model.EPSSScore]{value: score, status: status}
	}
	return result[model.EPSSScore]{status: lookupStatus{state: notFound}}
}
