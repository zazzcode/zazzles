// Package freshness evaluates locked npm versions and local Node.js lifecycle evidence.
package freshness

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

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
// fetched from a public registry origin are kept in the shared cache.
//
// Memory bound: the memo never retains a response body after it is delivered. An npm
// packument, the only kind both consumers read, is kept as two trimmed views parsed at load
// time (the release dates and deprecations freshness reads, and the candidate release view),
// and its body is released at once. Any other document (PyPI, Packagist) has one consumer,
// which memoizes its own result, so it is handed over and dropped from the memo. At most one
// body per in-flight request, workers times responseLimit, is held transiently.
type Registry struct {
	client  *http.Client
	store   *cachedir.Store
	now     time.Time
	offline bool
	workers int
	mu      sync.Mutex
	calls   map[string]*registryCall
}

// registryRetainedBodyBound is the most response-body bytes the memo holds once deliveries finish.
const registryRetainedBodyBound = 0

// publicOrigins are the only origins whose documents are read from or written to the cache.
// The registry never sends a credential; a project whose registry configuration carries one
// is never sent to the registry at all (PublicRegistryDefaults).
var publicOrigins = []string{"https://registry.npmjs.org", "https://" + PyPI, "https://" + PyPIFiles, "https://" + Packagist}

type registryCall struct {
	done   chan struct{}
	result registryResult
}

type registryResult struct {
	status                    int
	size                      int64
	fetched                   time.Time
	timeout, failed, tooLarge bool
	offline, cached           bool
	// body is set only for a non-npm document, for its single consumer.
	body []byte
	// fresh and candidate are the trimmed views of an npm packument.
	fresh     *freshView
	candidate *CandidatePackage
}

// freshView is what freshness reads from a packument, before the run's clock is applied.
type freshView struct {
	valid    bool
	releases map[string]release
	// repository is the field as the latest release states it; hasLatest is false when the document
	// does not hold that release.
	repository json.RawMessage
	hasLatest  bool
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

func npmDocument(origin string) bool { return origin+"/" == registry }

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
	call.result = r.load(ctx, address)
	close(call.done)
	if call.result.body != nil {
		// A non-npm document goes to its one consumer; the memo keeps nothing of it.
		r.mu.Lock()
		delete(r.calls, key)
		r.mu.Unlock()
	}
	return call.result
}

func documentEntry(origin, request string) string {
	return "packuments/" + cachedir.Key(origin, request) + ".json"
}

// saved returns a document of a public registry from the shared cache. An entry stamped after this
// run's fetch instant, written by a later audit or under a skewed clock, is a miss: replay inputs
// never carry a time after the assessment.
func (r *Registry) saved(origin, request string) (cachedir.Entry, bool) {
	if !slices.Contains(publicOrigins, origin) {
		return cachedir.Entry{}, false
	}
	e, ok := r.store.Get(cachedir.Registry, documentEntry(origin, request), request, origin, nil)
	if ok && textDocument(origin) {
		var text string
		ok = json.Unmarshal(e.Body, &text) == nil
		e.Body = []byte(text)
	}
	return e, ok && e.Status == http.StatusOK && !e.FetchedAt.After(r.now)
}

// textDocument reports whether an origin serves text, which the cache holds as a JSON string.
func textDocument(origin string) bool { return origin == "https://"+PyPIFiles }

// save keeps a document of a public registry in the shared cache.
func (r *Registry) save(origin, request string, body []byte) {
	if textDocument(origin) && utf8.Valid(body) {
		body, _ = json.Marshal(string(body))
	}
	if slices.Contains(publicOrigins, origin) && json.Valid(body) {
		r.store.Put(documentEntry(origin, request), cachedir.Entry{Source: cachedir.Registry, Request: request, Origin: origin,
			FetchedAt: r.now, Status: http.StatusOK, Body: body})
	}
}

// load reads one document from the shared cache or the network and reduces an npm packument
// to its views.
func (r *Registry) load(ctx context.Context, address string) registryResult {
	origin, request := registryIdentity(address)
	if e, ok := r.saved(origin, request); ok {
		r.store.Hit(cachedir.Registry, e.FetchedAt)
		return r.reduce(registryResult{status: http.StatusOK, fetched: e.FetchedAt, cached: true}, origin, request, e.Body)
	}
	if r.offline {
		return registryResult{offline: true}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return registryResult{failed: true}
	}
	req.Header.Set("Accept", accepted(origin, request))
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
	result := registryResult{status: http.StatusOK, fetched: r.now, failed: err != nil, tooLarge: len(body) > responseLimit}
	if !result.failed && !result.tooLarge {
		r.save(origin, request, body)
	}
	return r.reduce(result, origin, request, body)
}

// accepted is the content type to ask for. PyPI's index answers with HTML unless its own type is named.
func accepted(origin, request string) string {
	switch {
	case textDocument(origin):
		return "*/*"
	case origin == "https://"+PyPI && strings.HasPrefix("/"+request, pypiSimple):
		return "application/vnd.pypi.simple.v1+json"
	}
	return "application/json"
}

// reduce records the body's size and keeps either the npm views or, for any other
// document, the body for its consumer.
func (r *Registry) reduce(result registryResult, origin, request string, body []byte) registryResult {
	result.size = int64(len(body))
	if !npmDocument(origin) {
		result.body = body
		if result.body == nil {
			result.body = []byte{}
		}
		return result
	}
	if result.failed || result.tooLarge {
		return result
	}
	view := readFreshView(body, request)
	candidate := readCandidatePackage(body, request, result.fetched)
	result.fresh, result.candidate = &view, &candidate
	return result
}

// retainedBytes is the size of the response bodies the memo still holds.
func (r *Registry) retainedBytes() int64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	var n int64
	for _, call := range r.calls {
		n += int64(len(call.result.body))
	}
	return n
}

// warm fetches documents concurrently so later demand-driven reads find them in memory.
func (r *Registry) warm(ctx context.Context, addresses []string) {
	r.each(ctx, addresses, func(int, registryResult) {})
}

// each reads documents concurrently and hands over each one with its index in addresses. A
// non-npm document is not kept in memory, so its consumer reads it here instead of after warm.
func (r *Registry) each(ctx context.Context, addresses []string, read func(int, registryResult)) {
	var workers sync.WaitGroup
	for worker := range min(r.workers, len(addresses)) {
		workers.Go(func() {
			for i := worker; i < len(addresses); i += r.workers {
				read(i, r.get(ctx, addresses[i]))
			}
		})
	}
	workers.Wait()
}

// ReadNPM reads the full documents of public npm packages that a later step of the run needs, so
// that every step before it finds them.
func (r *Registry) ReadNPM(ctx context.Context, names []string) {
	var addresses []string
	for _, name := range names {
		if model.IsNPMPackageName(name) {
			addresses = append(addresses, npmAddress(name))
		}
	}
	r.warm(ctx, addresses)
}

// NPMRepository returns the repository field that the latest release of an npm package states, as the
// registry's own short document of that release does, and when the document was fetched. It reads a
// full document that this run or the shared cache holds and sends no request.
func (r *Registry) NPMRepository(name string) (field json.RawMessage, fetched time.Time, held bool) {
	origin, request := registryIdentity(npmAddress(name))
	r.mu.Lock()
	call := r.calls[origin+"\n"+request]
	r.mu.Unlock()
	if call != nil {
		<-call.done
		if view := call.result.fresh; view != nil && view.hasLatest {
			return view.repository, call.result.fetched, true
		}
		return nil, time.Time{}, false
	}
	if e, ok := r.saved(origin, request); ok {
		if view := readFreshView(e.Body, request); view.hasLatest {
			r.store.Hit(cachedir.Registry, e.FetchedAt)
			return view.repository, e.FetchedAt, true
		}
	}
	return nil, time.Time{}, false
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
	case result.status != http.StatusOK || result.fresh == nil || !result.fresh.valid:
		return lookup{state: "unavailable"}
	}
	meta := metadata{Releases: make(map[string]release, len(result.fresh.releases))}
	for version, r := range result.fresh.releases {
		meta.Releases[version] = release{Published: safePublished(r.Published, now), Deprecated: r.Deprecated}
	}
	return lookup{record: meta, state: "fetched"}
}

// readFreshView keeps each release's raw publish time and its deprecation message. The run's
// clock is applied when freshness reads the view.
func readFreshView(body []byte, name string) freshView {
	var input struct {
		Name     string                     `json:"name"`
		Times    map[string]json.RawMessage `json:"time"`
		Versions map[string]struct {
			Deprecated json.RawMessage `json:"deprecated"`
			Repository json.RawMessage `json:"repository"`
		} `json:"versions"`
		Tags json.RawMessage `json:"dist-tags"`
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF || input.Name != name || input.Versions == nil {
		return freshView{}
	}
	view := freshView{valid: true, releases: make(map[string]release)}
	var tags struct {
		Latest string `json:"latest"`
	}
	_ = json.Unmarshal(input.Tags, &tags) // Without a readable tag no release is the latest.
	latest, held := input.Versions[tags.Latest]
	view.repository, view.hasLatest = latest.Repository, held
	for version, v := range input.Versions {
		if !model.IsVersion(version) {
			continue
		}
		var published string
		if data := input.Times[version]; json.Unmarshal(data, &published) != nil {
			published = ""
		}
		view.releases[version] = release{Published: published, Deprecated: deprecation(v.Deprecated)}
	}
	return view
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
