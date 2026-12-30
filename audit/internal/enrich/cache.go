package enrich

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/cachedir"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// offlineMiss marks a lookup the cache could not answer during an offline run.
const offlineMiss = "offline"

// CacheOptions controls how a run uses the shared advisory cache.
type CacheOptions struct {
	// Offline makes no request; lookups are answered from the shared cache or skipped.
	Offline bool
	// Workers bounds concurrent OSV and EPSS requests; zero means 4.
	Workers int
	// NVDNotice is told how many uncached NVD lookups an unkeyed run needs when there are
	// more than ten.
	NVDNotice func(lookups int)
	// OSVRecord returns the whole record of an OSV ID from a package's list that the run already
	// holds, and when the list was fetched. It sends no request; an ID that no list holds is looked
	// up by its number. nil holds none.
	OSVRecord func(id string) (body json.RawMessage, fetchedAt time.Time, held bool)
}

// Cache answers advisory lookups from the shared cache directory and stores what it fetches.
type Cache struct {
	shared  *cachedir.Store
	now     func() time.Time
	client  *Client
	options CacheOptions
	hits    int
	misses  int
}

// NewCache reads and writes entries in the shared store. A nil store caches nothing.
func NewCache(store *cachedir.Store, now func() time.Time, client *Client, options CacheOptions) *Cache {
	if now == nil {
		now = time.Now
	}
	if options.Workers <= 0 {
		options.Workers = 4
	}
	if client != nil {
		client.store = store
	}
	return &Cache{shared: store, now: now, client: client, options: options}
}

// entryKey names the cache file, the request identity and the origin of one lookup.
func entryKey(source Source, id string) (rel, request, origin string) {
	var ids []string
	if source == KEV && id == "" {
		return "advisories/kev.json", "catalog", cachedir.Origin(kevURL)
	}
	ids = []string{id}
	if source == OSV && osvID(id) || (source == NVD || source == EPSS) && cvePattern.MatchString(id) {
		return "advisories/" + string(source) + "/" + cachedir.Key(id) + ".json", id, cachedir.Origin(requestURL(source, ids))
	}
	return "", "", ""
}

func (c *Cache) entry(source Source, id string) (cachedir.Entry, bool) {
	rel, request, origin := entryKey(source, id)
	if rel == "" {
		return cachedir.Entry{}, false
	}
	var reject func([]byte) bool
	if c.client != nil {
		reject = c.client.containsKey
	}
	return c.shared.Get(string(source), rel, request, origin, reject)
}

func (c *Cache) lookup(source Source, id string) (response, bool) {
	e, ok := c.entry(source, id)
	if !ok {
		return response{}, false
	}
	c.shared.Hit(string(source), e.FetchedAt)
	var ids []string
	if id != "" {
		ids = []string{id}
	}
	return response{status: e.Status, url: requestURL(source, ids), body: e.Body, cached: true}, true
}

// covered reports, without counting a hit, whether the cache answers a lookup.
func (c *Cache) covered(source Source, id string) bool {
	_, ok := c.entry(source, id)
	return ok
}

func (c *Cache) store(source Source, id string, r response) {
	if r.cached || r.reason != "" || r.status != http.StatusOK && r.status != http.StatusNotFound {
		return
	}
	rel, request, origin := entryKey(source, id)
	if rel == "" || c.client != nil && c.client.containsKey(r.body) {
		return
	}
	fetchedAt := r.fetchedAt
	if fetchedAt.IsZero() {
		fetchedAt = c.now()
	}
	c.shared.Put(rel, cachedir.Entry{Source: string(source), Request: request, Origin: origin,
		FetchedAt: fetchedAt.UTC(), Status: r.status, Body: r.body})
}

// storeEPSS keeps only one CVE's values from a batched response.
func (c *Cache) storeEPSS(id string, r response) {
	if r.cached || r.reason != "" || r.status != http.StatusOK {
		return
	}
	var data struct {
		Data []json.RawMessage `json:"data"`
	}
	if json.Unmarshal(r.body, &data) != nil {
		return
	}
	rows := []json.RawMessage{}
	for _, row := range data.Data {
		var v struct {
			CVE string `json:"cve"`
		}
		if json.Unmarshal(row, &v) == nil && v.CVE == id {
			rows = append(rows, row)
		}
	}
	body, err := json.Marshal(map[string]any{"status": "OK", "status-code": 200, "data": rows})
	if err != nil {
		return
	}
	c.store(EPSS, id, response{status: http.StatusOK, url: requestURL(EPSS, []string{id}), body: body})
}

// network fetches a lookup the cache did not answer.
func (c *Cache) network(ctx context.Context, source Source, ids []string) response {
	if c.options.Offline || c.client == nil {
		return response{reason: offlineMiss}
	}
	return c.client.fetch(ctx, source, ids)
}

// listed answers a lookup from the record in a package's list. A record that does not read as the
// one asked for is no answer. The reader of the list counts its use of the cache.
func (c *Cache) listed(source Source, id string) (response, bool) {
	if source != OSV || c.options.OSVRecord == nil || c.options.Offline || c.client == nil {
		return response{}, false
	}
	body, fetchedAt, held := c.options.OSVRecord(id)
	if !held || c.client.containsKey(body) {
		return response{}, false
	}
	r := response{status: http.StatusOK, url: requestURL(source, []string{id}), body: body, fetchedAt: fetchedAt}
	if _, status := readOSV(r, id); status != success {
		return response{}, false
	}
	return r, true
}

func (c *Cache) fetch(ctx context.Context, source Source, id string) response {
	if r, ok := c.lookup(source, id); ok {
		return r
	}
	if r, ok := c.listed(source, id); ok {
		return r
	}
	var ids []string
	if id != "" {
		ids = []string{id}
	}
	return c.network(ctx, source, ids)
}

// offlineStatus turns the outcome of an offline lookup into cached or skipped.
func (c *Cache) offlineStatus(cached bool, status lookupStatus) (lookupStatus, bool) {
	if !c.options.Offline {
		return status, true
	}
	if cached && status.state != failed {
		c.hits++
		return lookupStatus{state: cachedState}, true
	}
	c.misses++
	return lookupStatus{state: skipped}, false
}

// OfflineCoverage reports whether an offline run can answer any lookup from the cache. It counts
// no hit, so a run it rejects keeps today's offline output.
func OfflineCoverage(f *model.Findings, cache *Cache, sources []Source) bool {
	if cache == nil || !cache.shared.Enabled() {
		return false
	}
	rows := targets(f)
	var cves []string
	for _, row := range rows {
		if row.osvID != "" && slices.Contains(sources, OSV) && cache.covered(OSV, row.osvID) {
			return true
		}
		for _, id := range row.advisory.IDs {
			if cvePattern.MatchString(id) {
				cves = append(cves, id)
			}
		}
	}
	cves = distinct(cves)
	for _, id := range cves {
		if slices.Contains(sources, NVD) && cache.covered(NVD, id) || slices.Contains(sources, EPSS) && cache.covered(EPSS, id) {
			return true
		}
	}
	return len(cves) > 0 && slices.Contains(sources, KEV) && cache.covered(KEV, "")
}
