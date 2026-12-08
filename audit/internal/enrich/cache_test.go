package enrich

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/cachedir"
)

func openTestStore(t *testing.T, dir string, now func() time.Time, limit time.Duration) *cachedir.Store {
	t.Helper()
	limits := map[string]time.Duration{}
	for _, source := range cachedir.Sources {
		limits[source] = limit
	}
	store, err := cachedir.Open(dir, now, limits)
	if err != nil {
		t.Fatal(err)
	}
	return store
}

// cacheFiles lists every regular file under the cache directory, keyed by relative path.
func cacheFiles(t *testing.T, dir string) map[string][]byte {
	t.Helper()
	files := map[string][]byte{}
	err := filepath.WalkDir(dir, func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := os.ReadFile(name)
		rel, _ := filepath.Rel(dir, name)
		files[filepath.ToSlash(rel)] = data
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

const sharedOSVID = "GHSA-f82v-jwr5-mffw"

func osvStub(calls *int) roundTripFunc {
	return func(r *http.Request) (*http.Response, error) {
		*calls++
		body := `{"id":"` + sharedOSVID + `","aliases":["CVE-2025-29927"]}`
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	}
}

func TestSharedCacheRejectsForeignEntries(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	dir := t.TempDir()
	calls := 0
	client := newClient("dev", "", osvStub(&calls))
	warm := NewCache(openTestStore(t, dir, clock, time.Hour), clock, client, CacheOptions{})
	warm.store(OSV, sharedOSVID, warm.fetch(t.Context(), OSV, sharedOSVID))
	rel, _, _ := entryKey(OSV, sharedOSVID)
	file := filepath.Join(dir, "v1", filepath.FromSlash(rel))
	valid, err := os.ReadFile(file)
	if err != nil || calls != 1 {
		t.Fatalf("first lookup was not cached: %v, %d", err, calls)
	}
	var entry cachedir.Entry
	if err := json.Unmarshal(valid, &entry); err != nil {
		t.Fatal(err)
	}
	rewrite := func(change func(*cachedir.Entry)) []byte {
		e := entry
		change(&e)
		data, err := json.Marshal(e)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	for _, tc := range []struct {
		name string
		data []byte
	}{
		{"mismatched request", rewrite(func(e *cachedir.Entry) { e.Request = "GHSA-2222-3333-4444" })},
		{"mismatched origin", rewrite(func(e *cachedir.Entry) { e.Origin = "https://osv.example.test" })},
		{"mismatched source", rewrite(func(e *cachedir.Entry) { e.Source = "nvd" })},
		{"invalid json", []byte("{not json")},
		{"truncated body", valid[:len(valid)/2]},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(file, tc.data, 0o600); err != nil {
				t.Fatal(err)
			}
			before := calls
			cache := NewCache(openTestStore(t, dir, clock, time.Hour), clock, client, CacheOptions{})
			r := cache.fetch(t.Context(), OSV, sharedOSVID)
			if r.cached || calls != before+1 {
				t.Fatalf("foreign entry was used: cached=%v requests=%d", r.cached, calls-before)
			}
			cache.store(OSV, sharedOSVID, r)
			replaced, err := os.ReadFile(file)
			var got cachedir.Entry
			if err != nil || json.Unmarshal(replaced, &got) != nil || got.Request != sharedOSVID ||
				got.Origin != "https://api.osv.dev" || got.Source != "osv" {
				t.Fatalf("foreign entry was not replaced: %s", replaced)
			}
			again := NewCache(openTestStore(t, dir, clock, time.Hour), clock, client, CacheOptions{})
			if r := again.fetch(t.Context(), OSV, sharedOSVID); !r.cached || calls != before+1 {
				t.Fatal("replaced entry was not reused")
			}
		})
	}
}

func TestSharedCacheConcurrentWrite(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	dir := t.TempDir()
	var wg sync.WaitGroup
	for writer := range 8 {
		// Each writer is a separate audit with its own store on the same directory.
		cache := NewCache(openTestStore(t, dir, clock, time.Hour), clock, nil, CacheOptions{})
		wg.Go(func() {
			for i := range 25 {
				body := fmt.Sprintf(`{"id":%q,"summary":"writer %d pass %d %s"}`, sharedOSVID, writer, i, strings.Repeat("x", 4096))
				cache.store(OSV, sharedOSVID, response{status: 200, url: requestURL(OSV, []string{sharedOSVID}), body: []byte(body)})
			}
		})
	}
	wg.Wait()
	files := cacheFiles(t, dir)
	rel, _, _ := entryKey(OSV, sharedOSVID)
	if len(files) != 1 || files["v1/"+rel] == nil {
		t.Fatalf("concurrent writers left %d files: %v", len(files), keys(files))
	}
	cache := NewCache(openTestStore(t, dir, clock, time.Hour), clock, nil, CacheOptions{})
	r, ok := cache.lookup(OSV, sharedOSVID)
	if record, status := readOSV(r, sharedOSVID); !ok || record == nil || status.state != fetched {
		t.Fatal("concurrent writers left an unreadable entry")
	}
}

func keys(files map[string][]byte) []string {
	var names []string
	for name := range files {
		names = append(names, name)
	}
	return names
}

var userInfoURL = regexp.MustCompile(`[a-zA-Z][a-zA-Z0-9+.-]*://[^/"\s]*@`)

func TestSharedCacheStoresNoCredentials(t *testing.T) {
	const key = "fake-shared-cache-nvd-key"
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	dir := t.TempDir()
	client := newClient("dev", key, roundTripFunc(func(r *http.Request) (*http.Response, error) {
		var body string
		switch r.URL.Host {
		case "api.osv.dev":
			body = `{"id":"` + sharedOSVID + `","references":[{"type":"WEB","url":"https://example.test/advisory"}]}`
		case "services.nvd.nist.gov":
			if strings.Contains(r.URL.RawQuery, "CVE-2025-0002") {
				// A response that reflects the key is never stored.
				body = `{"format":"NVD_CVE","version":"2.0","totalResults":0,"vulnerabilities":[],"echo":"` + key + `"}`
			} else {
				body = `{"format":"NVD_CVE","version":"2.0","totalResults":0,"vulnerabilities":[]}`
			}
		case "www.cisa.gov":
			body = `{"catalogVersion":"2026.12.08","vulnerabilities":[]}`
		case "api.first.org":
			body = `{"status":"OK","status-code":200,"data":[{"cve":"CVE-2025-0001","epss":"0.1","percentile":"0.5","date":"2026-12-08"}]}`
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	}))
	cache := NewCache(openTestStore(t, dir, clock, time.Hour), clock, client, CacheOptions{})
	ctx := context.Background()
	cache.store(OSV, sharedOSVID, cache.fetch(ctx, OSV, sharedOSVID))
	for _, id := range []string{"CVE-2025-0001", "CVE-2025-0002"} {
		cache.store(NVD, id, cache.fetch(ctx, NVD, id))
	}
	cache.store(KEV, "", cache.fetch(ctx, KEV, ""))
	batch := cache.network(ctx, EPSS, []string{"CVE-2025-0001"})
	cache.storeEPSS("CVE-2025-0001", batch)
	files := cacheFiles(t, dir)
	if len(files) != 4 {
		t.Fatalf("expected OSV, one NVD, KEV and EPSS entries, got %v", keys(files))
	}
	for name, data := range files {
		lower := bytes.ToLower(data)
		if bytes.Contains(data, []byte(key)) || bytes.Contains(lower, []byte("authorization")) ||
			bytes.Contains(lower, []byte("apikey")) || userInfoURL.Match(data) {
			t.Errorf("%s holds a credential: %s", name, data)
		}
	}
	reused := NewCache(openTestStore(t, dir, clock, time.Hour), clock, client, CacheOptions{})
	if _, ok := reused.lookup(NVD, "CVE-2025-0002"); ok {
		t.Fatal("a response reflecting the key was cached")
	}
}
