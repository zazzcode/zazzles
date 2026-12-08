package enrich

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestRequestsCarryOnlyIdentifiers(t *testing.T) {
	t.Setenv("NVD_API_KEY", "")
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.ContentLength != 0 || r.UserAgent() != "zazzles-audit/dev" {
			t.Error("unexpected request metadata")
		}
		w.Write([]byte("{}"))
	}))
	defer s.Close()
	stub, err := url.Parse(s.URL)
	if err != nil {
		t.Fatal(err)
	}
	var seen []string
	c := NewClient("dev", roundTripFunc(func(r *http.Request) (*http.Response, error) {
		seen = append(seen, r.URL.String())
		local := r.Clone(r.Context())
		local.URL.Scheme, local.URL.Host = stub.Scheme, stub.Host
		local.Host = stub.Host
		return s.Client().Transport.RoundTrip(local)
	}), nil, nil)
	for _, request := range []struct {
		source Source
		ids    []string
		want   string
	}{
		{OSV, []string{"GHSA-f82v-jwr5-mffw"}, "https://api.osv.dev/v1/vulns/GHSA-f82v-jwr5-mffw"},
		{NVD, []string{"CVE-2025-29927"}, "https://services.nvd.nist.gov/rest/json/cves/2.0?cveIds=CVE-2025-29927"},
		{KEV, nil, "https://www.cisa.gov/sites/default/files/feeds/known_exploited_vulnerabilities.json"},
		{EPSS, []string{"CVE-2025-29927", "CVE-2025-29928"}, "https://api.first.org/data/v1/epss?cve=CVE-2025-29927,CVE-2025-29928"},
	} {
		if r := c.fetch(context.Background(), request.source, request.ids); r.status != http.StatusOK {
			t.Fatalf("request failed: %+v", r)
		}
		if got := seen[len(seen)-1]; got != request.want {
			t.Fatalf("request %s, want %s", got, request.want)
		}
	}
	for _, id := range []string{"npm-advisory:123", "GHSA-f82v-jwr5-mffw/private", "CVE-2025-29927&project=secret"} {
		if result := c.fetch(context.Background(), OSV, []string{id}); result.reason == "" {
			t.Error("accepted an invalid identifier")
		}
	}
	if len(seen) != 4 || strings.Contains(strings.Join(seen, " "), "private") {
		t.Fatal("unexpected outgoing requests")
	}
}

func fakeClient(key string, status func(*http.Request) int) (*Client, *[]time.Duration) {
	c := newClient("dev", key, roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: status(r), Body: io.NopCloser(strings.NewReader("{}")),
			Header: http.Header{"Retry-After": []string{"7"}}}, nil
	}))
	var waits []time.Duration
	now := time.Unix(0, 0)
	c.now = func() time.Time { return now }
	c.sleep = func(_ context.Context, d time.Duration) error {
		waits = append(waits, d)
		now = now.Add(d)
		return nil
	}
	return c, &waits
}

func TestNVDPacing(t *testing.T) {
	for _, key := range []string{"", "fake-test-nvd-key"} {
		c, waits := fakeClient(key, func(r *http.Request) int {
			if r.Header.Get("apiKey") != key {
				t.Error("wrong header")
			}
			return 200
		})
		for range 12 {
			c.fetch(context.Background(), NVD, []string{"CVE-2025-29927"})
		}
		var want []time.Duration
		if key == "" {
			want = []time.Duration{30 * time.Second, 30 * time.Second}
		}
		if !slices.Equal(*waits, want) {
			t.Fatalf("pacing waited %v, want %v", *waits, want)
		}
	}
}

func TestRetryRule(t *testing.T) {
	for _, tc := range []struct {
		status, calls int
	}{
		{400, 1}, {403, 1}, {404, 1}, {408, 4}, {429, 4}, {500, 4}, {502, 4}, {503, 4},
		{504, 4}, {501, 1}, {529, 1},
	} {
		count := 0
		c, waits := fakeClient("", func(_ *http.Request) int {
			count++
			return tc.status
		})
		r := c.fetch(context.Background(), OSV, []string{"GHSA-f82v-jwr5-mffw"})
		if count != tc.calls || len(*waits) != tc.calls-1 || r.status != tc.status {
			t.Fatalf("status %d: got %d requests, delays %v, response %d", tc.status, count, *waits, r.status)
		}
		for _, d := range *waits {
			if d != 7*time.Second {
				t.Fatalf("ignored Retry-After: %v", d)
			}
		}
	}
}

func TestNVDKeyNeverWritten(t *testing.T) {
	const key = "fake-test-nvd-key"
	t.Setenv("NVD_API_KEY", key)
	c := NewClient("dev", roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("apiKey") != key || strings.Contains(r.URL.String(), key) || len(r.Header) != 2 {
			t.Error("API key leaked or missing")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"reflected":"fake-test-nvd-\u006bey"}`))}, nil
	}), nil, nil)
	dir := t.TempDir()
	store := openTestStore(t, dir, time.Now, time.Hour)
	cache := NewCache(store, time.Now, c, CacheOptions{})
	const id = "CVE-2025-29927"
	r := cache.fetch(context.Background(), NVD, id)
	cache.store(NVD, id, r)
	if r.reason != "unrecognized response" || len(r.body) != 0 || len(cacheFiles(t, dir)) != 0 {
		t.Fatal("secret made it past the response boundary")
	}
}

func TestEnrichCache(t *testing.T) {
	const id = "CVE-2025-29927"
	calls := 0
	c, _ := fakeClient("fake-test-nvd-key", func(_ *http.Request) int {
		calls++
		return 200
	})
	now := time.Unix(12345, 0)
	dir := t.TempDir()
	cache := NewCache(openTestStore(t, dir, func() time.Time { return now }, time.Hour), func() time.Time { return now }, c, CacheOptions{})
	cache.store(NVD, id, cache.fetch(context.Background(), NVD, id))
	for _, age := range []time.Duration{time.Hour, 0} {
		later := func() time.Time { return now.Add(time.Minute) }
		cache = NewCache(openTestStore(t, dir, later, age), later, c, CacheOptions{})
		if r := cache.fetch(context.Background(), NVD, id); r.status != 200 {
			t.Fatal("failed lookup")
		}
	}
	if calls != 2 {
		t.Fatalf("wanted initial fetch and forced refetch, got %d requests", calls)
	}
}
