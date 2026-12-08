package freshness

import (
	"bytes"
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
			client := NewCandidateClient(now, 24*time.Hour, false, stub, CandidateSnapshot{})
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
				client := NewCandidateClient(now, 24*time.Hour, false, &countingRegistry{}, CandidateSnapshot{})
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
	if result := reg.load(t.Context(), npmAddress("private-one"), http.Header{"Authorization": {"Bearer test-token"}}); result.status != http.StatusOK {
		t.Fatalf("credentialed request failed: %+v", result)
	}
	if result := reg.load(t.Context(), "https://user:secret@registry.npmjs.org/private-two", nil); result.status != http.StatusOK {
		t.Fatalf("user-information request failed: %+v", result)
	}
	if result := reg.load(t.Context(), npmAddress("public"), nil); result.status != http.StatusOK || result.cached {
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
			t.Errorf("%s holds a credentialed response", name)
		}
		files = append(files, name)
		return err
	})
	if err != nil || len(files) != 1 {
		t.Fatalf("expected only the public packument to be cached: %v %v", files, err)
	}
	again := NewRegistry(stub, testStore(t, dir, now, 24*time.Hour), now, true, 0)
	if result := again.load(t.Context(), npmAddress("public"), nil); !result.cached {
		t.Fatal("public packument was not reused")
	}
	if result := again.load(t.Context(), npmAddress("private-one"), nil); !result.offline {
		t.Fatal("credentialed packument was cached")
	}
}
