package freshness

import (
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/cachedir"
)

// The repository comes from the latest release of a document that the run or the cache holds, never
// from a request, and not from a document that is too old or does not hold that release.
func TestNPMRepository(t *testing.T) {
	documents := map[string]string{
		"whole":         `{"name":"whole","dist-tags":{"latest":"1.0.0"},"repository":"github:top/level","versions":{"1.0.0":{"repository":{"url":"git+https://github.com/a/whole.git"}},"2.0.0-rc.1":{"repository":"github:a/next"}}}`,
		"silent":        `{"name":"silent","dist-tags":{"latest":"1.0.0"},"repository":"github:top/level","versions":{"1.0.0":{}}}`,
		"no-tag":        `{"name":"no-tag","repository":"github:a/no-tag","versions":{"1.0.0":{"repository":"github:a/no-tag"}}}`,
		"odd-tag":       `{"name":"odd-tag","dist-tags":{"latest":1},"versions":{"1.0.0":{"repository":"github:a/odd-tag"}}}`,
		"other-tag":     `{"name":"other-tag","dist-tags":{"latest":"3.0.0"},"versions":{"1.0.0":{"repository":"github:a/other-tag"}}}`,
		"another":       `{"name":"wrong","dist-tags":{"latest":"1.0.0"},"versions":{"1.0.0":{"repository":"github:a/wrong"}}}`,
		"not-published": "",
	}
	want := map[string]string{"whole": `{"url":"git+https://github.com/a/whole.git"}`, "silent": ""}
	names := []string{"whole", "silent", "no-tag", "odd-tag", "other-tag", "another", "not-published", "../escape"}
	var requests atomic.Int64
	serve := stubTransport(func(req *http.Request) (*http.Response, error) {
		requests.Add(1)
		status, body := 200, documents[strings.TrimPrefix(req.URL.Path, "/")]
		if body == "" {
			status = 404
		}
		return &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	fail := stubTransport(func(req *http.Request) (*http.Response, error) {
		t.Errorf("request for %s", req.URL)
		return nil, io.EOF
	})
	check := func(when string, r *Registry, fetched time.Time, held bool) {
		t.Helper()
		for _, name := range names {
			field, at, ok := r.NPMRepository(name)
			expected, known := want[name]
			if ok != (known && held) || ok && (string(field) != expected || !at.Equal(fetched)) {
				t.Errorf("%s, %s: %q of %s, held %t", when, name, field, at, ok)
			}
		}
	}
	dir := t.TempDir()
	run := NewRegistry(serve, testStore(t, dir, candidateNow, time.Hour), candidateNow, false, 0)
	check("before", run, candidateNow, false)
	if requests.Load() != 0 {
		t.Fatalf("%d requests for addresses", requests.Load())
	}
	run.ReadNPM(t.Context(), names)
	run.ReadNPM(t.Context(), names)
	if n := int(requests.Load()); n != len(names)-1 {
		t.Fatalf("%d requests for %d documents", n, len(names)-1)
	}
	check("this run", run, candidateNow, true)

	uncached := NewRegistry(serve, nil, candidateNow, false, 0)
	uncached.ReadNPM(t.Context(), names)
	check("without a cache", uncached, candidateNow, true)

	later := candidateNow.Add(30 * time.Minute)
	store := testStore(t, dir, later, time.Hour)
	check("a later run", NewRegistry(fail, store, later, false, 0), candidateNow, true)
	if stat := store.Stats([]string{cachedir.Registry})[0]; stat.Hits != len(want) || stat.Requests != 0 {
		t.Errorf("a later run: %+v", stat)
	}
	old := candidateNow.Add(2 * time.Hour)
	check("too old", NewRegistry(fail, testStore(t, dir, old, time.Hour), old, false, 0), candidateNow, false)
	early := candidateNow.Add(-time.Minute)
	check("written after the run", NewRegistry(fail, testStore(t, dir, later, time.Hour), early, false, 0), candidateNow, false)
}

// The lists give each advisory whole, over all pages, and the later reads of the evaluation send
// nothing more. A list that fails, and one of an ecosystem without a feed, give nothing.
func TestAdvisoryRecords(t *testing.T) {
	const first = `{"id":"GHSA-1","aliases":["CVE-2026-0001"],"extra":{"kept":true},"affected":[{"package":{"name":"minimatch","ecosystem":"npm"},"versions":["11.0.8"]}]}`
	const second = `{"id":"GHSA-2","affected":[{"package":{"name":"minimatch","ecosystem":"npm"},"versions":["11.0.8"]}]}`
	var seen []string
	pages := advisoryTransport(t, func(token string) (int, string) {
		if token == "" {
			return 200, advisoryPage(first, "next")
		}
		return 200, advisoryPage(second, "")
	}, &seen)
	store := testStore(t, t.TempDir(), candidateNow, time.Hour)
	client := sharedCandidateClient(candidateNow, false, stubTransport(registryTransport), store)
	client.CheckAdvisories(pages)
	records := client.AdvisoryRecords(t.Context(), []PackageName{{"npm", "minimatch"}, {"zz-unknown", "minimatch"}})
	if len(records) != 2 || string(records["GHSA-1"].Body) != first || !records["GHSA-1"].Fetched.Equal(candidateNow) || len(seen) != 2 {
		t.Fatalf("%d records after %d requests: %s", len(records), len(seen), records["GHSA-1"].Body)
	}
	if client.limits.advisories != advisoryTotalBytes || len(client.Snapshot().Packages) != 0 {
		t.Error("reading ahead changed the advisory budget or the snapshot")
	}
	if pkg := client.Package(t.Context(), "minimatch", true); !pkg.AdvisoriesChecked || len(pkg.Advisories) != 2 || len(seen) != 2 {
		t.Errorf("the evaluation: %+v after %d requests", pkg.AdvisoryReason, len(seen))
	}
	// Audit does not read ahead what it would have to fetch again.
	fresh := sharedCandidateClient(candidateNow, false, stubTransport(registryTransport), testStore(t, t.TempDir(), candidateNow, 0))
	fresh.CheckAdvisories(pages)
	if got := fresh.AdvisoryRecords(t.Context(), []PackageName{{"npm", "minimatch"}}); len(got) != 0 || len(seen) != 2 {
		t.Errorf("without a usable cache: %d records after %d requests", len(got), len(seen))
	}
	for name, change := range map[string]func(*CandidateClient){
		"failed": func(c *CandidateClient) {
			c.CheckAdvisories(advisoryTransport(t, func(string) (int, string) { return 500, "" }, &seen))
		},
		"no lists": func(*CandidateClient) {},
	} {
		c := sharedCandidateClient(candidateNow, false, stubTransport(registryTransport), testStore(t, t.TempDir(), candidateNow, time.Hour))
		change(c)
		if got := c.AdvisoryRecords(t.Context(), []PackageName{{"npm", "minimatch"}}); len(got) != 0 {
			t.Errorf("%s: %d records", name, len(got))
		}
	}
}
