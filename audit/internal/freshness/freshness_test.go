package freshness

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/cachedir"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

type stubTransport func(*http.Request) (*http.Response, error)

func (f stubTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestRegistryFreshness(t *testing.T) {
	t.Setenv("NVD_API_KEY", "test-key-unrelated-to-registry")
	const fixture = `{
		"name":"example",
		"time":{"created":"2019-01-01T00:00:00Z","1.0.0":"2020-01-01T00:00:00Z",
			"1.2.0":"2025-11-29T00:00:00Z","2.0.0":"2026-11-20T00:00:00Z",
			"3.0.0-next.1":"2026-11-26T00:00:00Z","2.1.0":"2020-01-01T00:00:00Z"},
		"versions":{"1.0.0":{"deprecated":"Use a supported release"},"1.2.0":{"deprecated":false},"2.0.0":{},"3.0.0-next.1":{},"2.1.0":{"deprecated":true}}
	}`
	var calls atomic.Int32
	transport := stubTransport(func(req *http.Request) (*http.Response, error) {
		calls.Add(1)
		if req.URL.String() != registry+"example" || req.Method != http.MethodGet ||
			req.Body != nil || req.URL.RawQuery != "" || req.Header.Get("Authorization") != "" ||
			req.Header.Get("apiKey") != "" || req.Header.Get("Cookie") != "" {
			t.Error("unexpected registry request")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(fixture))}, nil
	})
	inventory := [][]model.LockedPackage{
		{
			{Name: "example", Version: "1.0.0", Direct: true, Ranges: []string{"^1.0.0"}, Public: true},
			{Name: "@private/package", Version: "1.0.0"},
			{Name: "example", Version: "2.0.0"},
		},
		{{Name: "example", Version: "1.2.0", Public: true}},
	}
	cacheDir := t.TempDir()
	now := time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC)
	store := testStore(t, cacheDir, now, time.Hour)
	reports := []*model.Maintenance{{}, {}}
	Evaluate(t.Context(), inventory, reports, now, NewRegistry(transport, store, now, false, 0))
	if calls.Load() != 1 {
		t.Fatalf("expected one public lookup: %d", calls.Load())
	}
	row := reports[0].Packages[0]
	if !row.Overdue || !row.StaleLockedVersion || row.NoRecentRelease || row.Deprecated == "" || row.Latest != "2.0.0" || row.WithinRange != "1.2.0" ||
		row.LastPublishedVersion != "3.0.0-next.1" || row.LastPublished != "2026-11-26T00:00:00Z" ||
		row.Published != "2020-01-01T00:00:00Z" || row.UpdateStatus != "within_range" || row.ReleaseAgeDays == nil || row.PublicationSource != "npm_registry" {
		t.Fatalf("unexpected package evidence: %+v", row)
	}
	if reports[0].Packages[1].Metadata != "unverified" || reports[0].Packages[2].Metadata != "unverified" ||
		reports[0].Packages[2].ReleaseAgeDays != nil || reports[0].Packages[2].LastPublished != "" || reports[1].Packages[0].Overdue || !reports[1].Packages[0].StaleLockedVersion ||
		reports[1].Packages[0].UpdateStatus != "parent_review" {
		t.Fatalf("incorrect private or transitive evidence: %+v, %+v", reports[0].Packages[1], reports[1].Packages[0])
	}
	inventory[0][0].Published = "2022-01-01"
	for _, offline := range []bool{false, true} {
		reports = []*model.Maintenance{{}, {}}
		Evaluate(context.Background(), inventory, reports, now, NewRegistry(transport, testStore(t, cacheDir, now, time.Hour), now, offline, 0))
		if calls.Load() != 1 || reports[0].Packages[0].PublicationSource != "pnpm_lockfile" || reports[0].Packages[0].Latest != "2.0.0" {
			t.Fatal("shared cache or offline mode made a request or lost the lockfile publication date")
		}
	}
	reports = []*model.Maintenance{{}, {}}
	Evaluate(context.Background(), inventory, reports, now, NewRegistry(transport, nil, now, true, 0))
	if calls.Load() != 1 || reports[0].Packages[0].Metadata != "offline" || reports[0].Packages[0].Latest != "" ||
		reports[0].Packages[0].LastPublished != "" {
		t.Fatal("offline output without a cache used remote release metadata")
	}
}

func testStore(t *testing.T, dir string, now time.Time, limit time.Duration) *cachedir.Store {
	t.Helper()
	limits := map[string]time.Duration{}
	for _, source := range cachedir.Sources {
		limits[source] = limit
	}
	store, err := cachedir.Open(dir, func() time.Time { return now }, limits)
	if err != nil {
		t.Fatal(err)
	}
	return store
}

func TestMaintenanceAgeWithoutStableUpgrade(t *testing.T) {
	now := time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC)
	pkg := model.LockedPackage{Name: "example", Version: "1.0.0"}
	evidence := lookup{state: "fetched", record: metadata{Releases: map[string]release{
		"1.0.0": {Published: "2025-11-29T00:00:00Z"},
	}}}
	row := assess(pkg, evidence, now)
	if !row.StaleLockedVersion || !row.NoRecentRelease || row.Overdue || row.Latest != "" {
		t.Fatalf("expected age and cadence flags without an upgrade: %+v", row)
	}
	row = assess(pkg, evidence, now.Add(-time.Second))
	if row.StaleLockedVersion || row.NoRecentRelease {
		t.Fatalf("flagged just before the 365-day threshold: %+v", row)
	}
	row = assess(pkg, lookup{state: "unverified"}, now)
	if row.StaleLockedVersion || row.NoRecentRelease || row.LastPublished != "" {
		t.Fatalf("flagged without publication evidence: %+v", row)
	}
}

func TestRegistryDoesNotFollowRedirects(t *testing.T) {
	calls := 0
	reg := NewRegistry(stubTransport(func(*http.Request) (*http.Response, error) {
		calls++
		return &http.Response{StatusCode: 302, Header: http.Header{"Location": {"https://example.test"}},
			Body: http.NoBody}, nil
	}), nil, time.Now(), false, 0)
	if found := fetch(t.Context(), reg, "example", time.Now()); found.state != "unavailable" || calls != 1 {
		t.Fatalf("unexpected redirect outcome: %s, %d", found.state, calls)
	}
}

func TestNodeLifecycle(t *testing.T) {
	root := t.TempDir()
	put := func(name, content string) {
		t.Helper()
		file := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	put("package.json", `{"engines":{"node":"^14.2 || >=22.1.0"}}`)
	put("Dockerfile", "FROM node:12-alpine\nFROM node:22-alpine\n")
	put(".github/workflows/test.yml", "jobs:\n  test:\n    strategy:\n      matrix:\n        node-version: [14, '22.x']\n    steps:\n      - uses: actions/setup-node@v4\n        with:\n          node-version: ${{ matrix.node-version }}\n")
	now := time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC)
	results := NodeEvidence(root, now, Legacy())
	if len(results) != 5 || results[0].Status != "eol" || results[0].Version != "14.2.0" ||
		results[1].Status != "eol" || results[2].Status != "supported" ||
		results[3].Status != "eol" || results[3].Declaration != "14" || results[4].Status != "supported" {
		t.Fatalf("runtime findings: %+v", results)
	}
	put("package.json", `{"engines":{"node":"*"}}`)
	if next := NodeEvidence(root, now, Legacy()); next[0].Status != "missing_minimum" {
		t.Fatalf("missing minimum was not flagged: %+v", next)
	}
	t.Setenv("npm_config_registry", "https://private.example.test")
	if PublicRegistryDefaults(root) {
		t.Fatal("private default resolved as public")
	}
}
