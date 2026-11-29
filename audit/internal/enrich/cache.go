package enrich

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

type entry struct {
	FetchedAt time.Time       `json:"fetched_at"`
	URL       string          `json:"url"`
	Status    int             `json:"http_status"`
	Response  json.RawMessage `json:"response,omitempty"`
}

// Cache stages selected responses until the audit output is published.
type Cache struct {
	previous string
	now      func() time.Time
	maxAge   time.Duration
	client   *Client
	mu       sync.Mutex
	entries  map[string]entry
}

// NewCache reads fresh responses from a prior bundle and stages them for publication.
func NewCache(previous string, now func() time.Time, maxAge time.Duration, client *Client) *Cache {
	return &Cache{previous: previous, now: now, maxAge: maxAge, client: client, entries: map[string]entry{}}
}

func cacheName(source Source, id string) string {
	if source == KEV && id == "" {
		return "kev.json"
	}
	if source == OSV && osvID(id) || (source == NVD || source == EPSS) && cvePattern.MatchString(id) {
		return string(source) + "/" + id + ".json"
	}
	return ""
}

func (c *Cache) lookup(source Source, id string) (response, bool) {
	key := cacheName(source, id)
	if c.maxAge <= 0 || key == "" || c.previous == "" {
		return response{}, false
	}
	content, err := readCache(c.previous, key)
	if err != nil || c.client != nil && c.client.containsKey(content) {
		return response{}, false
	}
	now := c.now()
	var e entry
	if json.Unmarshal(content, &e) != nil || e.FetchedAt.IsZero() || e.FetchedAt.After(now) ||
		now.Sub(e.FetchedAt) >= c.maxAge || !cacheURLMatches(e.URL, source, id) ||
		e.Status != http.StatusOK && e.Status != http.StatusNotFound ||
		e.Status == http.StatusOK && !json.Valid(e.Response) ||
		e.Status == http.StatusNotFound && e.Response != nil {
		return response{}, false
	}
	c.put(key, e)
	return response{status: e.Status, url: e.URL, body: e.Response, cached: true}, true
}

func cacheURLMatches(cached string, source Source, id string) bool {
	if source != EPSS {
		var ids []string
		if source != KEV {
			ids = []string{id}
		}
		return cached == requestURL(source, ids)
	}
	query, ok := strings.CutPrefix(cached, "https://api.first.org/data/v1/epss?cve=")
	ids := strings.Split(query, ",")
	return ok && slices.Contains(ids, id) && requestURL(EPSS, ids) == cached
}

func readCache(dir, key string) ([]byte, error) {
	s, err := os.Lstat(dir)
	if err != nil {
		return nil, err
	}
	if !s.IsDir() {
		return nil, errors.New("advisory cache is not a directory")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	if parent := filepath.Dir(key); parent != "." {
		s, err := root.Lstat(parent)
		if err != nil || !s.IsDir() {
			return nil, errors.New("invalid advisory cache directory")
		}
	}
	s, err = root.Lstat(key)
	if err != nil || !s.Mode().IsRegular() || s.Size() > 2*maxBody {
		return nil, errors.New("invalid advisory cache file")
	}
	f, err := root.Open(key)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, 2*maxBody+1))
}

func (c *Cache) store(source Source, id string, r response) {
	key := cacheName(source, id)
	if key != "" && !r.cached && r.reason == "" && (r.status == http.StatusOK || r.status == http.StatusNotFound) {
		c.put(key, entry{c.now().UTC(), r.url, r.status, r.body})
	}
}

func (c *Cache) put(key string, e entry) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[key] = e
}

// Write publishes the cache into a fresh staging directory.
func (c *Cache) Write(dest string) error {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for key, e := range c.entries {
		file := filepath.Join(dest, "advisories", key)
		if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
			return err
		}
		data, err := json.Marshal(e)
		if err != nil {
			return err
		}
		if err := os.WriteFile(file, append(data, '\n'), 0644); err != nil {
			return err
		}
	}
	return nil
}

func (c *Cache) fetch(ctx context.Context, source Source, id string) response {
	if r, ok := c.lookup(source, id); ok {
		return r
	}
	var ids []string
	if id != "" {
		ids = []string{id}
	}
	return c.client.fetch(ctx, source, ids)
}
