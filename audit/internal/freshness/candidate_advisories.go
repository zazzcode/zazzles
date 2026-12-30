package freshness

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/cachedir"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

const (
	osvQuery           = "https://api.osv.dev/v1/query"
	advisoryPageBytes  = 8 << 20
	advisoryTotalBytes = 64 << 20
	advisoryMaxPages   = 20
)

// CandidateAdvisory is one published advisory for a package, reduced to the affected entries
// of that package. Withdrawn advisories are never kept.
type CandidateAdvisory struct {
	ID       string              `json:"id"`
	Affected []model.OSVAffected `json:"affected"`
}

var advisoryReasons = []string{"", "advisories_offline", "advisories_unavailable", "advisories_limit"}

// CheckAdvisories makes every package the client fetches carry its full OSV advisory list,
// queried through the advisory transport. Without it the client contacts only package registries.
func (c *CandidateClient) CheckAdvisories(transport http.RoundTripper) {
	c.withAdvisories, c.osvClient = true, registryClient(transport)
}

// osvEcosystem names the OSV ecosystem of a candidate registry ecosystem, or "" when unknown.
func osvEcosystem(ecosystem string) string {
	return model.OSVEcosystem(model.ProjectEcosystem(ecosystem))
}

// attachAdvisories attaches every advisory published for the package, so a proposed release is
// checked against more than the advisories found on installed copies. A cached package whose
// advisories were already evidenced is reused. Offline or failed lookups record a reason and
// never fail the candidate search. An ecosystem that OSV does not name stays not checked.
func (c *CandidateClient) attachAdvisories(ctx context.Context, pkg CandidatePackage, ecosystem, name string) CandidatePackage {
	feed := osvEcosystem(ecosystem)
	if !c.withAdvisories || pkg.Releases == nil || pkg.AdvisoriesChecked || feed == "" {
		return pkg
	}
	pkg.Advisories, pkg.AdvisoryReason = nil, ""
	if c.offline {
		pkg.AdvisoryReason = "advisories_offline"
		return pkg
	}
	advisories, reason := c.fetchAdvisories(ctx, feed, name)
	if reason != "" {
		pkg.AdvisoryReason = reason
		return pkg
	}
	pkg.Advisories, pkg.AdvisoriesChecked = advisories, true
	return pkg
}

type osvAffected struct {
	Package  struct{ Name, Ecosystem string } `json:"package"`
	Versions []string                         `json:"versions"`
	Ranges   []struct {
		Type   string                `json:"type"`
		Events []model.OSVRangeEvent `json:"events"`
	} `json:"ranges"`
}

func (a osvAffected) hasEvidence() bool {
	if strings.TrimSpace(a.Package.Name) != "" && strings.TrimSpace(a.Package.Ecosystem) != "" {
		return true
	}
	for _, scope := range a.Ranges {
		if strings.TrimSpace(scope.Type) != "" {
			return true
		}
	}
	return false
}

type osvPage struct {
	Vulns []struct {
		ID        string        `json:"id"`
		Withdrawn string        `json:"withdrawn"`
		Affected  []osvAffected `json:"affected"`
	}
	NextPageToken string
}

// decodeAdvisoryPage requires evidence of a query result before accepting an empty page.
func decodeAdvisoryPage(body []byte) (osvPage, bool) {
	var fields map[string]json.RawMessage
	if json.Unmarshal(body, &fields) != nil || fields == nil || fields["error"] != nil || fields["code"] != nil {
		return osvPage{}, false
	}
	vulns, next := fields["vulns"], fields["next_page_token"]
	if len(fields) > 0 && vulns == nil && next == nil {
		return osvPage{}, false
	}
	var page osvPage
	if vulns != nil && (json.Unmarshal(vulns, &page.Vulns) != nil || page.Vulns == nil) {
		return osvPage{}, false
	}
	for _, vuln := range page.Vulns {
		if strings.TrimSpace(vuln.ID) == "" {
			return osvPage{}, false
		}
		if vuln.Withdrawn != "" {
			continue
		}
		if len(vuln.Affected) == 0 {
			return osvPage{}, false
		}
		for _, entry := range vuln.Affected {
			if !entry.hasEvidence() {
				return osvPage{}, false
			}
		}
	}
	if next != nil {
		var token *string
		if json.Unmarshal(next, &token) != nil || token == nil {
			return osvPage{}, false
		}
		page.NextPageToken = *token
	}
	return page, true
}

func (c *CandidateClient) fetchAdvisories(ctx context.Context, ecosystem, name string) ([]CandidateAdvisory, string) {
	var found []CandidateAdvisory
	token := ""
	for range advisoryMaxPages {
		page, reason := c.readAdvisoryPage(ctx, advisoryPayload(ecosystem, name, token))
		if reason != "" {
			return nil, reason
		}
		for _, vuln := range page.Vulns {
			if vuln.Withdrawn != "" {
				continue
			}
			if advisory, ok := reduceAdvisory(vuln.ID, ecosystem, name, vuln.Affected); ok {
				found = append(found, advisory)
			}
		}
		if token = page.NextPageToken; token == "" {
			slices.SortFunc(found, func(a, b CandidateAdvisory) int { return strings.Compare(a.ID, b.ID) })
			return slices.CompactFunc(found, func(a, b CandidateAdvisory) bool { return a.ID == b.ID }), ""
		}
	}
	return nil, "advisories_limit"
}

// reduceAdvisory keeps the affected entries that name the package in the ecosystem.
func reduceAdvisory(id, ecosystem, name string, affected []osvAffected) (CandidateAdvisory, bool) {
	result := CandidateAdvisory{ID: id, Affected: []model.OSVAffected{}}
	for _, entry := range affected {
		if !strings.EqualFold(entry.Package.Ecosystem, ecosystem) || advisoryName(ecosystem, entry.Package.Name) != name {
			continue
		}
		kept := model.OSVAffected{Ecosystem: ecosystem, Package: name, Versions: entry.Versions}
		for _, scope := range entry.Ranges {
			kept.Ranges = append(kept.Ranges, model.OSVRange{Type: scope.Type, Events: scope.Events})
		}
		result.Affected = append(result.Affected, kept)
	}
	return result, id != "" && len(result.Affected) > 0
}

// advisoryName normalizes a published package name the way an installed advisory's is.
func advisoryName(ecosystem, name string) string {
	switch ecosystem {
	case "PyPI":
		return model.PythonPackage(name)
	case "Packagist":
		return strings.ToLower(name)
	default:
		return name
	}
}

// readAdvisoryPage reads one valid OSV page within the shared byte budget, charging both
// shared-cache reads and responses.
func (c *CandidateClient) readAdvisoryPage(ctx context.Context, payload []byte) (osvPage, string) {
	limit := min(advisoryPageBytes, c.limits.advisories)
	if limit < 1 {
		return osvPage{}, "advisories_limit"
	}
	start := c.clock()
	defer func() { c.capture += c.clock().Sub(start) }()
	store := c.registry.store
	origin, request := cachedir.Origin(osvQuery), string(payload)
	rel := "advisories/osv/" + cachedir.Key("query", request) + ".json"
	if e, ok := store.Get(cachedir.OSV, rel, request, origin, nil); ok && e.Status == http.StatusOK && !e.FetchedAt.After(c.registry.now) {
		read := min(int64(len(e.Body)), limit+1)
		c.limits.advisories -= read
		if read > limit {
			return osvPage{}, "advisories_limit"
		}
		if page, valid := decodeAdvisoryPage(e.Body); valid {
			// A page that this run fetched itself saved no request.
			if e.FetchedAt.Before(c.registry.now) {
				store.Hit(cachedir.OSV, e.FetchedAt)
			}
			return page, ""
		}
		limit = min(advisoryPageBytes, c.limits.advisories)
		if limit < 1 {
			return osvPage{}, "advisories_limit"
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, osvQuery, bytes.NewReader(payload))
	if err != nil {
		return osvPage{}, "advisories_unavailable"
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "zazzles-audit")
	store.Request(cachedir.OSV)
	response, err := c.osvClient.Do(req)
	if err != nil {
		return osvPage{}, "advisories_unavailable"
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return osvPage{}, "advisories_unavailable"
	}
	if response.ContentLength > limit {
		return osvPage{}, "advisories_limit"
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	c.limits.advisories -= int64(len(body))
	if int64(len(body)) > limit {
		return osvPage{}, "advisories_limit"
	}
	if err != nil {
		return osvPage{}, "advisories_unavailable"
	}
	page, valid := decodeAdvisoryPage(body)
	if !valid {
		return osvPage{}, "advisories_unavailable"
	}
	store.Put(rel, cachedir.Entry{Source: cachedir.OSV, Request: request, Origin: origin,
		FetchedAt: c.registry.now, Status: http.StatusOK, Body: body})
	return page, ""
}

// validCandidateAdvisories checks the advisory fields of a decoded package record.
func validCandidateAdvisories(pkg CandidatePackage) bool {
	if !slices.Contains(advisoryReasons, pkg.AdvisoryReason) {
		return false
	}
	if pkg.Releases == nil {
		return len(pkg.Advisories) == 0 && !pkg.AdvisoriesChecked && pkg.AdvisoryReason == ""
	}
	if pkg.AdvisoriesChecked && pkg.AdvisoryReason != "" || len(pkg.Advisories) > 0 && !pkg.AdvisoriesChecked {
		return false
	}
	for i, advisory := range pkg.Advisories {
		if advisory.ID == "" || i > 0 && pkg.Advisories[i-1].ID >= advisory.ID || len(advisory.Affected) == 0 {
			return false
		}
	}
	return true
}

// advisoryPayload is the OSV package query for one page of a package's advisories.
func advisoryPayload(ecosystem, name, token string) []byte {
	query := map[string]any{"package": map[string]string{"name": name, "ecosystem": ecosystem}}
	if token != "" {
		query["page_token"] = token
	}
	payload, _ := json.Marshal(query)
	return payload
}

// WarmAdvisories fetches the first page of a package's OSV advisories into the shared cache, so
// the later demand-driven read finds it there. It only warms: nothing is added to the evidence
// set, and neither the advisory byte budget nor the capture time is charged here; the later read
// charges the stored size exactly as a fetch would. It does nothing offline, without advisory
// lookups or when the cache would not give the page back, and is safe for concurrent use while no
// other method of the client runs.
func (c *CandidateClient) WarmAdvisories(ctx context.Context, ecosystem, name string) {
	if feed := osvEcosystem(ecosystem); feed != "" {
		c.warmAdvisoryPage(ctx, advisoryPayload(feed, name, ""))
	}
}

// PackageName names a package of a project's ecosystem.
type PackageName struct{ Ecosystem, Name string }

// AdvisoryRecord is a whole OSV record as a package's list holds it.
type AdvisoryRecord struct {
	Body    json.RawMessage
	Fetched time.Time
}

// AdvisoryRecords warms the OSV lists of the packages as WarmAdvisories does, every page of them, and
// returns the records they hold by OSV's own ID. A list that cannot be read adds nothing.
func (c *CandidateClient) AdvisoryRecords(ctx context.Context, packages []PackageName) map[string]AdvisoryRecord {
	lists := make([][]cachedir.Entry, len(packages))
	var workers sync.WaitGroup
	for worker := range min(c.registry.workers, len(packages)) {
		workers.Go(func() {
			for i := worker; i < len(packages); i += c.registry.workers {
				lists[i] = c.warmAdvisoryList(ctx, packages[i])
			}
		})
	}
	workers.Wait()
	records := map[string]AdvisoryRecord{}
	for _, e := range slices.Concat(lists...) {
		var page struct {
			Vulns []json.RawMessage `json:"vulns"`
		}
		_ = json.Unmarshal(e.Body, &page) // decodeAdvisoryPage read it before.
		for _, body := range page.Vulns {
			var record struct {
				ID string `json:"id"`
			}
			if json.Unmarshal(body, &record) == nil && !records[record.ID].Fetched.After(e.FetchedAt) {
				records[record.ID] = AdvisoryRecord{Body: body, Fetched: e.FetchedAt}
			}
		}
	}
	return records
}

func (c *CandidateClient) warmAdvisoryList(ctx context.Context, pkg PackageName) (pages []cachedir.Entry) {
	feed := osvEcosystem(pkg.Ecosystem)
	if feed == "" {
		return nil
	}
	token := ""
	for range advisoryMaxPages {
		e, page, ok := c.warmAdvisoryPage(ctx, advisoryPayload(feed, pkg.Name, token))
		if !ok {
			break
		}
		pages = append(pages, e)
		if token = page.NextPageToken; token == "" {
			break
		}
	}
	return pages
}

// warmAdvisoryPage returns one valid page from the shared cache, fetching it first when it is not there.
func (c *CandidateClient) warmAdvisoryPage(ctx context.Context, payload []byte) (cachedir.Entry, osvPage, bool) {
	store := c.registry.store
	none := func() (cachedir.Entry, osvPage, bool) { return cachedir.Entry{}, osvPage{}, false }
	if !c.withAdvisories || c.offline || !store.Enabled() || store.Limit(cachedir.OSV) <= 0 {
		return none()
	}
	origin, request := cachedir.Origin(osvQuery), string(payload)
	rel := "advisories/osv/" + cachedir.Key("query", request) + ".json"
	if e, ok := store.Get(cachedir.OSV, rel, request, origin, nil); ok && e.Status == http.StatusOK &&
		!e.FetchedAt.After(c.registry.now) && len(e.Body) <= advisoryPageBytes {
		if page, valid := decodeAdvisoryPage(e.Body); valid {
			return e, page, true
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, osvQuery, bytes.NewReader(payload))
	if err != nil {
		return none()
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "zazzles-audit")
	store.Request(cachedir.OSV)
	response, err := c.osvClient.Do(req)
	if err != nil {
		return none()
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK || response.ContentLength > advisoryPageBytes {
		return none()
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, advisoryPageBytes+1))
	if err != nil || int64(len(body)) > advisoryPageBytes {
		return none()
	}
	page, valid := decodeAdvisoryPage(body)
	if !valid {
		return none()
	}
	e := cachedir.Entry{Source: cachedir.OSV, Request: request, Origin: origin,
		FetchedAt: c.registry.now, Status: http.StatusOK, Body: body}
	store.Put(rel, e)
	return e, page, true
}
