package freshness

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/cachedir"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// countingRegistry serves a small packument for every npm name and counts requests per name.
type countingRegistry struct {
	mu    sync.Mutex
	count map[string]int
}

func (c *countingRegistry) RoundTrip(req *http.Request) (*http.Response, error) {
	name := strings.TrimPrefix(req.URL.Path, "/")
	c.mu.Lock()
	if c.count == nil {
		c.count = map[string]int{}
	}
	c.count[name]++
	c.mu.Unlock()
	body := fmt.Sprintf(`{"name":%q,"versions":{"1.0.0":{"dependencies":{}},"1.1.0":{"dependencies":{}}},`+
		`"time":{"1.0.0":"2026-01-01T00:00:00Z","1.1.0":"2026-06-01T00:00:00Z"}}`, name)
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
}

func (c *countingRegistry) total() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := 0
	for _, v := range c.count {
		n += v
	}
	return n
}

func TestSingleRegistryClient(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	for _, cached := range []bool{false, true} {
		t.Run(fmt.Sprintf("cache=%v", cached), func(t *testing.T) {
			stub := &countingRegistry{}
			store := testStore(t, t.TempDir(), now, 24*time.Hour)
			if !cached {
				store = nil
			}
			reg := NewRegistry(stub, store, now, false, 0)
			inventory := [][]model.LockedPackage{{
				{Name: "alpha", Version: "1.0.0", Direct: true, Public: true},
				{Name: "beta", Version: "1.0.0", Direct: true, Public: true},
				{Name: "gamma", Version: "1.0.0", Direct: true, Public: true},
			}}
			reports := []*model.Maintenance{{}}
			Evaluate(t.Context(), inventory, reports, now, reg)
			client := NewCandidateClient(now, false, stub)
			client.UseRegistry(reg)
			client.Prefetch(t.Context(), []string{"beta", "delta"})
			for _, name := range []string{"alpha", "beta", "delta", "alpha", "epsilon"} {
				if pkg := client.Package(t.Context(), name, true); !pkg.Complete {
					t.Fatalf("%s: incomplete evidence %+v", name, pkg)
				}
			}
			for name, n := range stub.count {
				if n != 1 {
					t.Errorf("%s requested %d times", name, n)
				}
			}
			if len(stub.count) != 5 || stub.total() != 5 || reports[0].Packages[0].Metadata != "fetched" {
				t.Fatalf("expected one request for each of 5 packages, got %v", stub.count)
			}
			t.Logf("requests per package: %v (total %d)", stub.count, stub.total())
		})
	}
}

func TestPrefetchDoesNotChangeInputs(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	order := []string{"one", "two", "three", "four"}
	for _, lookups := range []int{2000, 2} {
		t.Run(fmt.Sprintf("lookups=%d", lookups), func(t *testing.T) {
			capture := func(prefetch bool) ([]byte, []string) {
				client := NewCandidateClient(now, false, &countingRegistry{})
				client.limits.lookups = lookups
				if prefetch {
					client.Prefetch(t.Context(), []string{"four", "three", "two", "one", "five"})
					if client.limits.lookups != lookups || len(client.used.Packages) != 0 {
						t.Fatal("prefetch charged the lookup limit or entered the evidence set")
					}
				}
				var reasons []string
				for _, name := range order {
					reasons = append(reasons, name+":"+client.Package(t.Context(), name, true).Reason)
				}
				data, err := EncodeCandidateSnapshot(client.Snapshot())
				if err != nil {
					t.Fatal(err)
				}
				return data, reasons
			}
			plain, plainReasons := capture(false)
			warmed, warmedReasons := capture(true)
			if !bytes.Equal(plain, warmed) || strings.Join(plainReasons, ",") != strings.Join(warmedReasons, ",") {
				t.Fatalf("prefetch changed inputs:\n%s\n%s\n%v\n%v", plain, warmed, plainReasons, warmedReasons)
			}
			limited := strings.Count(strings.Join(plainReasons, ","), "metadata_limit")
			if lookups == 2 && limited != 2 || lookups != 2 && limited != 0 {
				t.Fatalf("lookup limit outcomes: %v", plainReasons)
			}
		})
	}
}

func TestSharedCacheStoresNoCredentials(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	dir := t.TempDir()
	stub := &countingRegistry{}
	reg := NewRegistry(stub, testStore(t, dir, now, 24*time.Hour), now, false, 0)

	// A project whose registry configuration carries a credential is never sent to the registry,
	// so nothing of it can reach the cache.
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	project := t.TempDir()
	if err := os.WriteFile(filepath.Join(project, ".npmrc"), []byte("//registry.npmjs.org/:_authToken=test-token\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	public := PublicRegistryDefaults(project)
	reports := []*model.Maintenance{{}}
	Evaluate(t.Context(), [][]model.LockedPackage{{{Name: "private-one", Version: "1.0.0", Direct: true, Public: public}}}, reports, now, reg)
	client := NewCandidateClient(now, false, stub)
	client.UseRegistry(reg)
	if public || reports[0].Packages[0].Metadata != "unverified" ||
		client.Package(t.Context(), "private-one", public).Reason != "registry_ineligible" || stub.total() != 0 {
		t.Fatalf("credentialed configuration reached the registry: public=%v requests=%v", public, stub.count)
	}

	// Documents from an origin outside the public registries, or a URL with user information,
	// are fetched but never written to or read from the cache.
	for _, address := range []string{"https://registry.example.test/private-two", "https://user:secret@registry.npmjs.org/private-three"} {
		if result := reg.get(t.Context(), address); result.status != http.StatusOK || result.cached {
			t.Fatalf("%s: %+v", address, result)
		}
	}
	if result := reg.get(t.Context(), npmAddress("public")); result.status != http.StatusOK || result.cached {
		t.Fatalf("public request failed: %+v", result)
	}
	var files []string
	err := filepath.WalkDir(dir, func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := os.ReadFile(name)
		if bytes.Contains(data, []byte("private-")) || bytes.Contains(data, []byte("secret")) ||
			bytes.Contains(data, []byte("test-token")) || bytes.Contains(bytes.ToLower(data), []byte("authorization")) {
			t.Errorf("%s holds a credentialed or private response", name)
		}
		files = append(files, name)
		return err
	})
	if err != nil || len(files) != 1 {
		t.Fatalf("expected only the public packument to be cached: %v %v", files, err)
	}
	// A planted entry for the private origin is not read either.
	origin, request := registryIdentity("https://registry.example.test/private-two")
	planted, _ := json.Marshal(map[string]any{"source": "registry", "request": request, "origin": origin,
		"fetched_at": now, "status": 200, "body": map[string]string{"name": request}})
	if err := os.WriteFile(filepath.Join(dir, "v1", "packuments", cachedir.Key(origin, request)+".json"), planted, 0o600); err != nil {
		t.Fatal(err)
	}
	again := NewRegistry(stub, testStore(t, dir, now, 24*time.Hour), now, true, 0)
	if result := again.get(t.Context(), npmAddress("public")); !result.cached {
		t.Fatal("public packument was not reused")
	}
	if result := again.get(t.Context(), "https://registry.example.test/private-two"); !result.offline {
		t.Fatal("an entry for a private origin was read")
	}
}

// largeRegistry serves packuments padded with a large readme, as public packuments often are.
type largeRegistry struct{ countingRegistry }

func (l *largeRegistry) RoundTrip(req *http.Request) (*http.Response, error) {
	name := strings.TrimPrefix(req.URL.Path, "/")
	l.mu.Lock()
	if l.count == nil {
		l.count = map[string]int{}
	}
	l.count[name]++
	l.mu.Unlock()
	body := fmt.Sprintf(`{"name":%q,"readme":%q,"versions":{"1.0.0":{"dependencies":{}},"1.1.0":{"dependencies":{}}},`+
		`"time":{"1.0.0":"2026-01-01T00:00:00Z","1.1.0":"2026-06-01T00:00:00Z"}}`, name, strings.Repeat("r", 1<<20))
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
}

func TestRegistryMemoIsBounded(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	const packages = 40
	stub := &largeRegistry{}
	reg := NewRegistry(stub, nil, now, false, 0)
	var inventory []model.LockedPackage
	var names []string
	for i := range packages {
		name := fmt.Sprintf("large-%02d", i)
		names = append(names, name)
		inventory = append(inventory, model.LockedPackage{Name: name, Version: "1.0.0", Direct: true, Public: true})
	}
	reports := []*model.Maintenance{{}}
	Evaluate(t.Context(), [][]model.LockedPackage{inventory}, reports, now, reg)
	// Every response was about 1 MiB; none of it may stay in the memo once delivered.
	if retained := reg.retainedBytes(); retained > registryRetainedBodyBound {
		t.Fatalf("memo retains %d bytes of response bodies after %d large packuments (bound %d)", retained, packages, registryRetainedBodyBound)
	}
	client := NewCandidateClient(now, false, stub)
	client.UseRegistry(reg)
	client.Prefetch(t.Context(), names)
	for _, name := range names {
		if pkg := client.Package(t.Context(), name, true); !pkg.Complete || len(pkg.Releases) != 2 {
			t.Fatalf("%s: %+v", name, pkg)
		}
	}
	if retained := reg.retainedBytes(); retained > registryRetainedBodyBound {
		t.Fatalf("memo retains %d bytes after candidate capture", retained)
	}
	for _, name := range names {
		if stub.count[name] != 1 {
			t.Fatalf("%s requested %d times", name, stub.count[name])
		}
	}
	if reports[0].Packages[0].Metadata != "fetched" || reports[0].Packages[0].Latest != "1.1.0" {
		t.Fatalf("freshness lost its evidence: %+v", reports[0].Packages[0])
	}
}
