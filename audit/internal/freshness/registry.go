// Package freshness evaluates locked npm versions and local Node.js lifecycle evidence.
package freshness

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/cachedir"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

const (
	registry      = "https://registry.npmjs.org/"
	responseLimit = 48 << 20
)

type release struct {
	Published  string `json:"published,omitempty"`
	Deprecated string `json:"deprecated,omitempty"`
}

type metadata struct {
	Releases map[string]release
}

type lookup struct {
	record metadata
	state  string
}

func registryClient(transport http.RoundTripper) *http.Client {
	if transport == nil {
		defaults := http.DefaultTransport.(*http.Transport).Clone()
		defaults.Proxy = nil
		transport = defaults
	}
	return &http.Client{
		Transport: transport, Timeout: 20 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

// Registry is the one package-registry client of an audit step. Freshness and candidate
// capture share it, so each registry document is requested at most once per run; documents
// fetched from a public registry without a credential are kept in the shared cache.
type Registry struct {
	client  *http.Client
	store   *cachedir.Store
	now     time.Time
	offline bool
	workers int
	mu      sync.Mutex
	calls   map[string]*registryCall
}

type registryCall struct {
	done   chan struct{}
	result registryResult
}

type registryResult struct {
	status                    int
	body                      []byte
	fetched                   time.Time
	timeout, failed, tooLarge bool
	offline, cached           bool
}

// NewRegistry creates the step's registry client. now stamps network responses; a nil store
// caches nothing. workers bounds concurrent fetches; zero means 4.
func NewRegistry(transport http.RoundTripper, store *cachedir.Store, now time.Time, offline bool, workers int) *Registry {
	if workers <= 0 {
		workers = 4
	}
	return &Registry{client: registryClient(transport), store: store, now: now.UTC(), offline: offline, workers: workers,
		calls: map[string]*registryCall{}}
}

// registryIdentity returns the origin and request identity of a registry document: the
// package name for npm, the unescaped path elsewhere.
func registryIdentity(address string) (origin, request string) {
	u, err := url.Parse(address)
	if err != nil || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", ""
	}
	origin = cachedir.Origin(address)
	return origin, strings.TrimPrefix(u.Path, "/")
}

func (r *Registry) get(ctx context.Context, address string) registryResult {
	origin, request := registryIdentity(address)
	key := origin + "\n" + request
	if origin == "" {
		key = "\x00" + address
	}
	r.mu.Lock()
	call := r.calls[key]
	if call != nil {
		r.mu.Unlock()
		<-call.done
		return call.result
	}
	call = &registryCall{done: make(chan struct{})}
	r.calls[key] = call
	r.mu.Unlock()
	call.result = r.load(ctx, address, nil)
	close(call.done)
	return call.result
}

// load reads one document from the shared cache or the network. header carries any extra
// request header; a request with a credential is never cached.
func (r *Registry) load(ctx context.Context, address string, header http.Header) registryResult {
	origin, request := registryIdentity(address)
	rel := "packuments/" + cachedir.Key(origin, request) + ".json"
	credential := origin == "" || header.Get("Authorization") != "" || header.Get("Cookie") != ""
	if !credential {
		if e, ok := r.store.Get(cachedir.Registry, rel, request, origin, nil); ok && e.Status == http.StatusOK {
			r.store.Hit(cachedir.Registry, e.FetchedAt)
			return registryResult{status: http.StatusOK, body: e.Body, fetched: e.FetchedAt, cached: true}
		}
	}
	if r.offline {
		return registryResult{offline: true}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return registryResult{failed: true}
	}
	for name, values := range header {
		for _, value := range values {
			req.Header.Add(name, value)
		}
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "zazzles-audit")
	r.store.Request(cachedir.Registry)
	response, err := r.client.Do(req)
	if err != nil {
		return registryResult{failed: true, timeout: timeoutError(err)}
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return registryResult{status: response.StatusCode}
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, responseLimit+1))
	result := registryResult{status: http.StatusOK, body: body, fetched: r.now, failed: err != nil,
		tooLarge: len(body) > responseLimit}
	if !credential && !result.failed && !result.tooLarge && req.URL.User == nil && json.Valid(body) {
		r.store.Put(rel, cachedir.Entry{Source: cachedir.Registry, Request: request, Origin: origin,
			FetchedAt: r.now, Status: http.StatusOK, Body: body})
	}
	return result
}

// warm fetches documents concurrently so later demand-driven reads find them in memory.
func (r *Registry) warm(ctx context.Context, addresses []string) {
	var workers sync.WaitGroup
	for worker := range min(r.workers, len(addresses)) {
		workers.Go(func() {
			for i := worker; i < len(addresses); i += r.workers {
				r.get(ctx, addresses[i])
			}
		})
	}
	workers.Wait()
}

func npmAddress(name string) string { return registry + url.PathEscape(name) }

func fetch(ctx context.Context, reg *Registry, name string, now time.Time) lookup {
	if !model.IsNPMPackageName(name) {
		if reg.offline {
			return lookup{state: "offline"}
		}
		return lookup{state: "unverified"}
	}
	result := reg.get(ctx, npmAddress(name))
	switch {
	case result.offline:
		return lookup{state: "offline"}
	case result.failed:
		return lookup{state: "unavailable"}
	case result.status == http.StatusNotFound:
		return lookup{state: "not_found"}
	case result.status != http.StatusOK:
		return lookup{state: "unavailable"}
	}
	return readMetadata(bytes.NewReader(result.body), name, now)
}

func readMetadata(body io.Reader, name string, now time.Time) lookup {
	var input struct {
		Name     string                     `json:"name"`
		Times    map[string]json.RawMessage `json:"time"`
		Versions map[string]struct {
			Deprecated json.RawMessage `json:"deprecated"`
		} `json:"versions"`
	}
	decoder := json.NewDecoder(body)
	if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF || input.Name != name || input.Versions == nil {
		return lookup{state: "unavailable"}
	}
	meta := metadata{Releases: make(map[string]release)}
	for version, v := range input.Versions {
		if !model.IsVersion(version) {
			continue
		}
		var published string
		if data := input.Times[version]; json.Unmarshal(data, &published) != nil {
			published = ""
		}
		meta.Releases[version] = release{
			Published: safePublished(published, now), Deprecated: deprecation(v.Deprecated),
		}
	}
	return lookup{record: meta, state: "fetched"}
}

func deprecation(v json.RawMessage) string {
	var message string
	if json.Unmarshal(v, &message) == nil {
		return model.CleanDescription(message)
	}
	var marked bool
	if json.Unmarshal(v, &marked) == nil && marked {
		return "Publisher marked this release deprecated."
	}
	return ""
}

func safePublished(value string, now time.Time) string {
	at, err := time.Parse(time.RFC3339Nano, value)
	if err != nil || at.After(now) {
		if at, err = time.Parse(time.DateOnly, value); err != nil || at.After(now) {
			return ""
		}
	}
	return at.UTC().Format(time.RFC3339Nano)
}
