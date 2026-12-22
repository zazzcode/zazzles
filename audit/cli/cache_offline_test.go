package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/cachedir"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

func TestOfflineReadsSharedCache(t *testing.T) {
	parallel(t)
	setenv(t, cachedir.EnvVar, t.TempDir())
	setenv(t, "NVD_API_KEY", "test-capture-key")
	fakeTools(t, "npm", "pnpm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "pnpm/vuln-nextjs")
	stubs := newAuditStubs(t)
	expect(t, 0, stubs.env(), "run", "--target", target, "--out", filepath.Join(dir, "online"))
	online := findings(t, filepath.Join(dir, "online"))
	offlineEnv := stubs.env()
	stubs.fail = func(req *http.Request) { t.Errorf("offline run requested %s", req.URL) }

	cached := filepath.Join(dir, "cached")
	expect(t, 0, offlineEnv, "run", "--target", target, "--out", cached, "--offline")
	f := findings(t, cached)
	m := runManifest(t, cached)
	if f.AdvisoryDetails != "cached" {
		t.Fatalf("warm offline run recorded %q", f.AdvisoryDetails)
	}
	for _, name := range []string{"osv", "nvd", "epss", "kev"} {
		if s := cacheSource(m, name); s.Hits == 0 || s.Requests != 0 {
			t.Errorf("%s: %+v", name, s)
		}
	}
	statuses := func(f model.Findings) map[string]bool {
		seen := map[string]bool{}
		for _, p := range f.Projects {
			for _, l := range p.Libraries {
				for _, a := range l.Advisories {
					if e := a.Enrichment; e != nil {
						seen["osv:"+e.Status.OSV] = true
						for _, c := range e.CVEStatus {
							seen["nvd:"+c.NVD], seen["epss:"+c.EPSS], seen["kev:"+c.KEV] = true, true, true
						}
					}
				}
			}
		}
		return seen
	}
	if got := statuses(f); !got["osv:cached"] || !got["nvd:cached"] || !got["epss:cached"] || !got["kev:cached"] || got["osv:fetched"] {
		t.Fatalf("warm offline statuses %v", got)
	}
	if online.Projects[0].Libraries[0].Rank != f.Projects[0].Libraries[0].Rank {
		t.Fatal("cached offline run ranked findings differently")
	}
	expect(t, 0, offlineEnv, "ingest", "--raw", filepath.Join(cached, "raw"), "--out", filepath.Join(dir, "cached-replay"))

	// Without NVD entries the cache covers some lookups: those are skipped.
	root := getenv(t, cachedir.EnvVar)
	if err := os.RemoveAll(filepath.Join(root, "v1", "advisories", "nvd")); err != nil {
		t.Fatal(err)
	}
	partial := filepath.Join(dir, "partial")
	expect(t, 0, offlineEnv, "run", "--target", target, "--out", partial, "--offline")
	f = findings(t, partial)
	if got := statuses(f); f.AdvisoryDetails != "partial" || !got["nvd:skipped"] || got["nvd:cached"] || !got["osv:cached"] {
		t.Fatalf("partial offline run: %q %v", f.AdvisoryDetails, got)
	}
	if s := cacheSource(runManifest(t, partial), "nvd"); s.Hits != 0 || s.Requests != 0 {
		t.Fatalf("nvd record %+v", s)
	}

	// The hermetic form reads nothing and matches the existing offline golden.
	hermetic := filepath.Join(dir, "hermetic")
	expect(t, 0, offlineEnv, "run", "--target", target, "--out", hermetic, "--offline", "--no-cache")
	checkGolden(t, "vuln-nextjs", "findings.json", hermetic)
	checkGolden(t, "vuln-nextjs", "raw/run.json", hermetic)
	if c := runManifest(t, hermetic).Cache; c == nil || c.Enabled || c.DisabledReason != "flag" {
		t.Fatalf("hermetic cache record %+v", c)
	}
}

func sameBand(a, b string) bool {
	normal := func(s string) string {
		if s == "medium" {
			return "moderate"
		}
		return s
	}
	return normal(a) == normal(b)
}

func TestOfflineCachedMatchesOnlineBands(t *testing.T) {
	parallel(t)
	setenv(t, cachedir.EnvVar, t.TempDir())
	setenv(t, "NVD_API_KEY", "test-capture-key")
	fakeTools(t, "npm", "pnpm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "pnpm/vuln-nextjs")
	stubs := newAuditStubs(t)
	onlineOut := filepath.Join(dir, "online")
	onlineRun := invoke(ownEnv(t, stubs.env()), "run", "--target", target, "--out", onlineOut, "--fail-on", "high")
	online := findings(t, onlineOut)
	offlineEnv := stubs.env()
	stubs.fail = func(req *http.Request) { t.Errorf("offline run requested %s", req.URL) }

	bands := func(f model.Findings) []string {
		var out []string
		for _, p := range f.Projects {
			for _, l := range p.Libraries {
				for _, a := range l.Advisories {
					out = append(out, fmt.Sprintf("%s %s %s %s %d", l.Name, l.Version, a.IDs[0], model.AdvisoryBand(a), l.Rank))
				}
			}
		}
		return out
	}
	cachedOut := filepath.Join(dir, "cached")
	cachedRun := invoke(ownEnv(t, offlineEnv), "run", "--target", target, "--out", cachedOut, "--offline", "--fail-on", "high")
	cached := findings(t, cachedOut)
	if cached.AdvisoryDetails != "cached" || cachedRun.code != onlineRun.code || cachedRun.code != 1 {
		t.Fatalf("cached offline run: %q, exit %d (online %d)", cached.AdvisoryDetails, cachedRun.code, onlineRun.code)
	}
	if !reflect.DeepEqual(cached.Totals, online.Totals) || cached.Totals.BandSource != "ordering" {
		t.Fatalf("totals differ:\n%+v\n%+v", cached.Totals, online.Totals)
	}
	if !slices.Equal(bands(cached), bands(online)) || !reflect.DeepEqual(cached.GateHits(), online.GateHits()) {
		t.Fatal("bands, ranks or gate hits differ from the online run")
	}
	onlineSummary, cachedSummary := string(get(t, filepath.Join(onlineOut, "summary.md"))), string(get(t, filepath.Join(cachedOut, "summary.md")))
	// 09: advisory detail stays in report.html, one block per advisory; descriptions and NVD
	// ordering scores come only from enrichment.
	for _, out := range []string{onlineOut, cachedOut} {
		page := string(get(t, filepath.Join(out, "report.html")))
		if !strings.Contains(page, `class="advisory-description"`) || !strings.Contains(page, "(nvd cvss ") {
			t.Errorf("%s report lacks enriched advisory detail", out)
		}
	}
	// 09: summary.md repeats the digest's run conditions, which state each source as fetched or
	// cached; everything else is equal.
	if !strings.Contains(cachedSummary, "Advisory sources: `osv` cached") || strings.Contains(cachedSummary, "` fetched") ||
		!strings.Contains(onlineSummary, "Advisory sources: `osv` fetched") {
		t.Error("the cached run does not state its sources as cached, or the online run as fetched")
	}
	if strings.ReplaceAll(cachedSummary, "` cached", "` fetched") != onlineSummary {
		t.Errorf("cached summary differs from the online summary:\n%s\n---\n%s", cachedSummary, onlineSummary)
	}

	// Remove the cached OSV answer of one advisory whose enriched band differs from its tool
	// label: it keeps the tool band, the rest keep their enriched bands.
	var picked string
	for _, p := range online.Projects {
		for _, l := range p.Libraries {
			for _, a := range l.Advisories {
				if picked != "" || sameBand(model.AdvisoryBand(a), a.Severity) {
					continue
				}
				for _, id := range a.IDs {
					if strings.HasPrefix(id, "GHSA-") {
						picked = id
						break
					}
				}
			}
		}
	}
	if picked == "" {
		t.Fatal("fixture has no advisory whose enriched band differs from its tool label")
	}
	root := getenv(t, cachedir.EnvVar)
	if err := os.Remove(filepath.Join(root, "v1", "advisories", "osv", cachedir.Key(picked)+".json")); err != nil {
		t.Fatal(err)
	}
	partialOut := filepath.Join(dir, "partial")
	invoke(ownEnv(t, offlineEnv), "run", "--target", target, "--out", partialOut, "--offline", "--fail-on", "high")
	partial := findings(t, partialOut)
	if partial.AdvisoryDetails != "partial" || partial.Totals.BandSource != "ordering" {
		t.Fatalf("partial run: %q %+v", partial.AdvisoryDetails, partial.Totals)
	}
	onlineBand := map[string]string{}
	for _, p := range online.Projects {
		for _, l := range p.Libraries {
			for _, a := range l.Advisories {
				onlineBand[l.Name+"@"+l.Version+" "+a.IDs[0]] = model.AdvisoryBand(a)
			}
		}
	}
	toolBands, enriched := 0, 0
	for _, p := range partial.Projects {
		for _, l := range p.Libraries {
			for _, a := range l.Advisories {
				want := onlineBand[l.Name+"@"+l.Version+" "+a.IDs[0]]
				if slices.Contains(a.IDs, picked) {
					want = a.Severity
					toolBands++
					if a.Enrichment.Status.OSV != "skipped" || a.Ordering != nil {
						t.Errorf("uncached advisory kept enrichment: %+v", a.Enrichment.Status)
					}
				} else if a.Enrichment.CachedAnswer() {
					enriched++
				}
				if model.AdvisoryBand(a) != want {
					t.Errorf("%s: band %s, want %s", a.IDs[0], model.AdvisoryBand(a), want)
				}
			}
		}
	}
	if toolBands == 0 || enriched == 0 || reflect.DeepEqual(partial.Totals, online.Totals) {
		t.Fatalf("partial run is not mixed: %d tool, %d enriched", toolBands, enriched)
	}
	// Ranks follow the displayed bands: ranking the published findings again changes nothing,
	// and across ranks and within each library the displayed band never rises.
	data, err := json.Marshal(partial)
	if err != nil {
		t.Fatal(err)
	}
	var again model.Findings
	if err := json.Unmarshal(data, &again); err != nil {
		t.Fatal(err)
	}
	model.RankFindings(&again)
	if !slices.Equal(bands(again), bands(partial)) {
		t.Fatal("library ranks or advisory order follow a band the partial run does not display")
	}
	severity := func(band string) int {
		if band == "medium" {
			band = "moderate"
		}
		if rank := model.SeverityRank(band); band != "unknown" && rank != 6 {
			return rank
		}
		return 0
	}
	type ranked struct {
		rank, band int
	}
	var order []ranked
	for _, p := range partial.Projects {
		for _, l := range p.Libraries {
			for k, a := range l.Advisories {
				if k > 0 && severity(model.AdvisoryBand(a)) > severity(model.AdvisoryBand(l.Advisories[k-1])) {
					t.Errorf("%s %s: advisory order does not follow the displayed bands", l.Name, l.Version)
				}
			}
			if len(l.Advisories) > 0 {
				order = append(order, ranked{l.Rank, severity(model.AdvisoryBand(l.Advisories[0]))})
			}
		}
	}
	slices.SortFunc(order, func(a, b ranked) int { return a.rank - b.rank })
	for i := 1; i < len(order); i++ {
		if order[i].band > order[i-1].band {
			t.Fatalf("rank %d shows a higher band than rank %d", order[i].rank, order[i-1].rank)
		}
	}
	if !strings.Contains(string(get(t, filepath.Join(partialOut, "report.html"))), `class="advisory-description"`) {
		t.Fatal("partial report lacks the advisory blocks")
	}
	expect(t, 1, offlineEnv, "ingest", "--raw", filepath.Join(partialOut, "raw"), "--out", filepath.Join(dir, "partial-replay"))
	if !bytes.Equal(get(t, filepath.Join(partialOut, "findings.json")), get(t, filepath.Join(dir, "partial-replay", "findings.json"))) {
		t.Fatal("partial replay changed findings")
	}

	// The hermetic form still equals the existing offline golden.
	hermetic := filepath.Join(dir, "hermetic")
	expect(t, 0, offlineEnv, "run", "--target", target, "--out", hermetic, "--offline", "--no-cache")
	checkGolden(t, "vuln-nextjs", "findings.json", hermetic)
	checkGolden(t, "vuln-nextjs", "summary.md", hermetic)
}
