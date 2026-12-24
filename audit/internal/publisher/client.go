package publisher

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync/atomic"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/cachedir"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

const (
	api          = "https://api.github.com"
	npmRegistry  = "https://registry.npmjs.org"
	maxBody      = 16 << 20
	maxPages     = 10
	maxRedirects = 2
	attempts     = 3
	window       = 30 * time.Second
	// budget bounds the whole check; what is left then is failed with the cause time_limit.
	budget    = 3 * time.Minute
	workers   = 8
	timeLimit = "time_limit"
)

// TokenVar names the environment variable with the optional GitHub token.
const TokenVar = "ZAZZLES_AUDIT_GITHUB_TOKEN"

// TokenRefused is the cause, with the reason no_access, of a request that carried the token and got
// HTTP 401, and of each GitHub request that is then not sent. Without a token, HTTP 401 has the
// cause "HTTP 401".
const TokenRefused = "HTTP 401, token refused"

// Causes, with the reason failed, that every run repeats. The PyPI lookup writes
// UnrecognizedResponse too.
const (
	TooManyPages         = "too many pages"
	UnexpectedRedirect   = "unexpected redirect"
	UnrecognizedResponse = "unrecognized response"
)

// Options configures one check. A nil transport uses the network.
type Options struct {
	Version  string
	Token    string
	GitHub   http.RoundTripper
	Registry http.RoundTripper
	Store    *cachedir.Store
	// FetchedAt stamps the answers; Now measures the time budget.
	FetchedAt time.Time
	Now       func() time.Time
	Wait      func(context.Context, time.Duration) error
	Offline   bool
	// PyPI returns the addresses a Python package states, best first, or why they are not known:
	// offline, no_repository, or failed with a cause.
	PyPI func(ctx context.Context, name string) (addresses []string, reason, cause string)
}

type client struct {
	Options
	github, registry *http.Client
	deadline         time.Time
	// A host that reports a used-up limit is not asked again.
	githubLimited, registryLimited atomic.Bool
	// GitHub that refused the token is not asked again: it can block a user who goes on.
	tokenRefused atomic.Bool
}

func newClient(o Options) *client {
	if !regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9.+_-]{0,79}$`).MatchString(o.Version) {
		o.Version = "dev"
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Wait == nil {
		o.Wait = pause
	}
	return &client{Options: o, github: httpClient(o.GitHub), registry: httpClient(o.Registry), deadline: o.Now().Add(budget)}
}

func httpClient(transport http.RoundTripper) *http.Client {
	if transport == nil {
		defaults := http.DefaultTransport.(*http.Transport).Clone()
		defaults.Proxy = nil
		transport = defaults
	}
	return &http.Client{Transport: transport,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

func pause(ctx context.Context, wait time.Duration) error {
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// problem is why a request gave no answer.
type problem struct{ reason, cause string }

type answer struct {
	status int
	header http.Header
	body   []byte
}

// get sends one request and repeats it after a server error or a timeout.
func (c *client) get(ctx context.Context, address, source string) (answer, *problem) {
	host, limited := c.github, &c.githubLimited
	if source == cachedir.Repository {
		host, limited = c.registry, &c.registryLimited
	}
	for attempt := range attempts {
		if attempt > 0 {
			if delay := time.Second << (attempt - 1); c.deadline.Sub(c.Now()) <= delay {
				return answer{}, &problem{Failed, timeLimit}
			} else if c.Wait(ctx, delay) != nil {
				return answer{}, &problem{Failed, "canceled"}
			}
		}
		left := c.deadline.Sub(c.Now())
		switch {
		case limited.Load():
			return answer{}, &problem{reason: RateLimited}
		case source == cachedir.Publisher && c.tokenRefused.Load():
			return answer{}, &problem{NoAccess, TokenRefused}
		case ctx.Err() != nil:
			return answer{}, &problem{Failed, "canceled"}
		case left <= 0:
			return answer{}, &problem{Failed, timeLimit}
		}
		got, again, failed := c.send(ctx, host, address, source, min(window, left))
		if failed != nil && failed.reason == RateLimited {
			limited.Store(true)
		}
		if failed != nil && failed.cause == TokenRefused {
			c.tokenRefused.Store(true)
		}
		if !again || attempt == attempts-1 {
			return got, failed
		}
	}
	panic("unreachable")
}

func (c *client) send(ctx context.Context, host *http.Client, address, source string, limit time.Duration) (answer, bool, *problem) {
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return answer{}, false, &problem{Failed, "invalid request"}
	}
	req.Header.Set("User-Agent", "zazzles-audit/"+c.Version)
	req.Header.Set("Accept", "application/json")
	if source == cachedir.Publisher {
		req.Header.Set("Accept", "application/vnd.github+json")
		req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
		if c.Token != "" && strings.HasPrefix(address, api+"/") {
			req.Header.Set("Authorization", "Bearer "+c.Token)
		}
	}
	c.Store.Request(source)
	res, err := host.Do(req)
	if err != nil {
		return answer{}, transient(err), &problem{Failed, "request failed"}
	}
	defer res.Body.Close()
	got := answer{status: res.StatusCode, header: res.Header}
	switch {
	case got.status == http.StatusOK:
		got.body, err = io.ReadAll(io.LimitReader(res.Body, maxBody+1))
		if err != nil {
			return answer{}, transient(err), &problem{Failed, "request failed"}
		}
		if len(got.body) > maxBody || c.holdsToken(got.body) {
			return answer{}, false, &problem{Failed, UnrecognizedResponse}
		}
		return got, false, nil
	case got.status == http.StatusNotFound, got.status >= 300 && got.status < 400:
		return got, false, nil
	case got.status == http.StatusTooManyRequests, got.status == http.StatusForbidden &&
		(res.Header.Get("X-RateLimit-Remaining") == "0" || res.Header.Get("Retry-After") != ""):
		return answer{}, false, &problem{reason: RateLimited}
	case got.status == http.StatusUnauthorized && req.Header.Get("Authorization") != "":
		return answer{}, false, &problem{NoAccess, TokenRefused}
	case got.status == http.StatusUnauthorized, got.status == http.StatusForbidden, got.status == http.StatusUnavailableForLegalReasons:
		return answer{}, false, &problem{NoAccess, fmt.Sprintf("HTTP %d", got.status)}
	}
	return answer{}, got.status >= 500 || got.status == http.StatusRequestTimeout, &problem{Failed, fmt.Sprintf("HTTP %d", got.status)}
}

func (c *client) holdsToken(data []byte) bool {
	return c.Token != "" && bytes.Contains(data, []byte(c.Token))
}

func transient(err error) bool {
	var timeout interface{ Timeout() bool }
	return errors.As(err, &timeout) && timeout.Timeout() || errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF)
}

// npmAddress asks the npm registry for the repository a package names. Only the result is cached.
func (c *client) npmAddress(ctx context.Context, name string) (string, *problem) {
	type address struct {
		Repository string `json:"repository,omitempty"`
		Reason     string `json:"reason,omitempty"`
	}
	result := func(a address) (string, *problem) {
		if a.Reason != "" {
			return "", &problem{reason: a.Reason}
		}
		return a.Repository, nil
	}
	rel := "repositories/" + cachedir.Key(npmRegistry, name) + ".json"
	if e, ok := c.cached(cachedir.Repository, rel, name, npmRegistry); ok {
		var a address
		if e.Status == http.StatusNotFound {
			a.Reason = NoRepository
		}
		if e.Status == http.StatusNotFound || json.Unmarshal(e.Body, &a) == nil &&
			(validRepository(a.Repository) && a.Reason == "" || a.Repository == "" && (a.Reason == NoRepository || a.Reason == NotOnGitHub)) {
			c.Store.Hit(cachedir.Repository, e.FetchedAt)
			return result(a)
		}
	}
	if c.Offline {
		return "", &problem{reason: Offline}
	}
	got, failed := c.get(ctx, npmRegistry+"/"+url.PathEscape(name)+"/latest", cachedir.Repository)
	if failed != nil {
		if failed.reason == NoAccess {
			failed.reason = Failed
		}
		return "", failed
	}
	entry := cachedir.Entry{Source: cachedir.Repository, Request: name, Origin: npmRegistry, FetchedAt: c.FetchedAt, Status: got.status}
	var a address
	switch got.status {
	case http.StatusOK:
		var document struct {
			Name       string          `json:"name"`
			Repository json.RawMessage `json:"repository"`
		}
		if json.Unmarshal(got.body, &document) != nil || document.Name != name {
			return "", &problem{Failed, UnrecognizedResponse}
		}
		var raw string
		if json.Unmarshal(document.Repository, &raw) != nil {
			var object struct {
				URL string `json:"url"`
			}
			_ = json.Unmarshal(document.Repository, &object)
			raw = object.URL
		}
		a.Repository, a.Reason = Address(raw, true)
		entry.Body, _ = json.Marshal(a)
	case http.StatusNotFound:
		a.Reason = NoRepository
	default:
		return "", &problem{Failed, fmt.Sprintf("HTTP %d", got.status)}
	}
	c.Store.Put(rel, entry)
	return result(a)
}

func (c *client) cached(source, rel, request, origin string) (cachedir.Entry, bool) {
	e, ok := c.Store.Get(source, rel, request, origin, c.holdsToken)
	// An entry from after this run's own time is a miss, as in the registry client.
	return e, ok && !e.FetchedAt.After(c.FetchedAt)
}

// repository returns every published advisory of one repository.
func (c *client) repository(ctx context.Context, name string) Repository {
	request := strings.ToLower(name)
	rel := "publisher/" + cachedir.Key(api, request) + ".json"
	if e, ok := c.cached(cachedir.Publisher, rel, request, api); ok {
		if r, valid := readCached(name, e); valid {
			c.Store.Hit(cachedir.Publisher, e.FetchedAt)
			return r
		}
	}
	if c.Offline {
		return Repository{Name: name, State: Offline}
	}
	entry := cachedir.Entry{Source: cachedir.Publisher, Request: request, Origin: api, FetchedAt: c.FetchedAt, Status: http.StatusOK}
	r := Repository{Name: name, State: Checked, FetchedAt: c.FetchedAt.UTC().Format(time.RFC3339Nano)}
	advisories, failed := c.advisories(ctx, name)
	if failed != nil {
		r.State, r.Cause = failed.reason, failed.cause
		if r.State != RepositoryNotFound {
			r.FetchedAt = ""
			return r
		}
		entry.Status = http.StatusNotFound
	} else {
		r.Advisories = advisories
		entry.Body, _ = json.Marshal(advisories)
		// The token may have been written with escapes in the answer.
		if c.holdsToken(entry.Body) {
			return Repository{Name: name, State: Failed, Cause: UnrecognizedResponse}
		}
	}
	c.Store.Put(rel, entry)
	return r
}

func readCached(name string, e cachedir.Entry) (Repository, bool) {
	r := Repository{Name: name, State: Checked, FetchedAt: e.FetchedAt.UTC().Format(time.RFC3339Nano)}
	if e.Status == http.StatusNotFound {
		r.State = RepositoryNotFound
		return r, true
	}
	decoder := json.NewDecoder(bytes.NewReader(e.Body))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&r.Advisories) != nil || r.Advisories == nil {
		return Repository{}, false
	}
	for i, a := range r.Advisories {
		if !ghsaID.MatchString(a.ID) {
			return Repository{}, false
		}
		r.Advisories[i] = a.clean(name)
	}
	return r, true
}

// advisories reads every page. A page that fails makes the whole repository unread.
func (c *client) advisories(ctx context.Context, name string) ([]Advisory, *problem) {
	all := []Advisory{}
	seen := map[string]bool{}
	next := api + "/repos/" + name + "/security-advisories?state=published&per_page=100"
	redirects := 0
	for page := 0; next != ""; {
		if page == maxPages {
			return nil, &problem{Failed, TooManyPages}
		}
		got, failed := c.get(ctx, next, cachedir.Publisher)
		switch {
		case failed != nil:
			return nil, failed
		case got.status == http.StatusNotFound:
			return nil, &problem{reason: RepositoryNotFound}
		case got.status != http.StatusOK:
			target, ok := onAPI(got.header.Get("Location"))
			if redirects++; !ok || redirects > maxRedirects {
				return nil, &problem{Failed, UnexpectedRedirect}
			}
			next = target
			continue
		}
		page++
		advisories, ok := readPage(got.body, name)
		if !ok {
			return nil, &problem{Failed, UnrecognizedResponse}
		}
		for _, a := range advisories {
			if !seen[a.ID] {
				seen[a.ID] = true
				all = append(all, a)
			}
		}
		var linked bool
		if next, linked = nextPage(got.header); !linked {
			return nil, &problem{Failed, UnrecognizedResponse}
		}
	}
	return all, nil
}

// onAPI accepts an address on the GitHub API only.
func onAPI(raw string) (string, bool) {
	u, err := url.Parse(raw)
	return raw, err == nil && u.Scheme == "https" && u.Host == "api.github.com" && u.User == nil
}

var nextLink = regexp.MustCompile(`<([^<>]*)>\s*;\s*rel="next"`)

// nextPage returns the next page of an answer, or false when it names one elsewhere.
func nextPage(header http.Header) (string, bool) {
	m := nextLink.FindStringSubmatch(strings.Join(header.Values("Link"), ", "))
	if m == nil {
		return "", true
	}
	return onAPI(m[1])
}

type score struct {
	Vector string  `json:"vector_string"`
	Score  float64 `json:"score"`
}

// readPage reads one page of the API's answer. An advisory that is withdrawn is left out.
func readPage(body []byte, repository string) ([]Advisory, bool) {
	var page []struct {
		ID         string   `json:"ghsa_id"`
		CVE        string   `json:"cve_id"`
		Summary    string   `json:"summary"`
		Severity   string   `json:"severity"`
		State      string   `json:"state"`
		Published  string   `json:"published_at"`
		Withdrawn  string   `json:"withdrawn_at"`
		CWE        []string `json:"cwe_ids"`
		CVSS       *score   `json:"cvss"`
		Severities struct {
			V3 *score `json:"cvss_v3"`
			V4 *score `json:"cvss_v4"`
		} `json:"cvss_severities"`
		Vulnerabilities []struct {
			Package struct {
				Ecosystem string `json:"ecosystem"`
				Name      string `json:"name"`
			} `json:"package"`
			Range   string `json:"vulnerable_version_range"`
			Patched string `json:"patched_versions"`
		} `json:"vulnerabilities"`
	}
	if json.Unmarshal(body, &page) != nil || page == nil {
		return nil, false
	}
	var out []Advisory
	for _, p := range page {
		if !ghsaID.MatchString(p.ID) {
			return nil, false
		}
		if p.State != "published" || p.Withdrawn != "" {
			continue
		}
		a := Advisory{ID: p.ID, CVE: p.CVE, Title: p.Summary, Severity: strings.ToLower(p.Severity), Published: p.Published, CWE: p.CWE}
		for _, s := range []*score{p.Severities.V4, p.Severities.V3, p.CVSS} {
			if s != nil && s.Score > 0 {
				a.CVSS = &model.CVSS{Score: s.Score, Vector: s.Vector}
				break
			}
		}
		for _, v := range p.Vulnerabilities {
			a.Entries = append(a.Entries, Entry{Ecosystem: v.Package.Ecosystem, Package: v.Package.Name, Range: v.Range, Patched: v.Patched})
		}
		out = append(out, a.clean(repository))
	}
	return out, true
}
