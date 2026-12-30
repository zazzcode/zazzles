// Package enrich looks up public advisory identifiers and keeps source evidence separate.
package enrich

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/cachedir"
)

// Source names one of the advisory services that audit can contact.
type Source string

const (
	OSV  Source = "osv"
	NVD  Source = "nvd"
	KEV  Source = "kev"
	EPSS Source = "epss"
)

var allSources = []Source{OSV, NVD, KEV, EPSS}

const (
	kevURL  = "https://www.cisa.gov/sites/default/files/feeds/known_exploited_vulnerabilities.json"
	window  = 30 * time.Second
	maxBody = 16 << 20
)

var (
	cvePattern   = regexp.MustCompile(`^CVE-[0-9]{4}-[0-9]{4,20}$`)
	osvPattern   = regexp.MustCompile(`^(GHSA-[23456789cfghjmpqrvwx]{4}(?:-[23456789cfghjmpqrvwx]{4}){2}|PKSA-[a-z0-9]{4}(?:-[a-z0-9]{4}){2}|PYSEC-[0-9]{4}-[0-9]{1,20}|GO-[0-9]{4}-[0-9]{4,20}|RUSTSEC-[0-9]{4}-[0-9]{4,20})$`)
	versionToken = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9.+_-]{0,79}$`)
)

// IsCVE reports whether an ID has the CVE form the lookups use. It is read-only, so other
// packages can tell a CVE query from a tool ID without a copy of the pattern.
func IsCVE(id string) bool { return cvePattern.MatchString(id) }

// ParseSources validates the CLI's comma-separated source list.
func ParseSources(value string) ([]Source, error) {
	var sources []Source
	seen := map[Source]bool{}
	for _, item := range strings.Split(value, ",") {
		s := Source(item)
		switch s {
		case OSV, NVD, KEV, EPSS:
			if !seen[s] {
				sources = append(sources, s)
			}
			seen[s] = true
		default:
			return nil, errors.New("--sources must list osv, nvd, kev or epss")
		}
	}
	return sources, nil
}

func osvID(id string) bool { return cvePattern.MatchString(id) || osvPattern.MatchString(id) }

func requestURL(source Source, ids []string) string {
	if source == KEV && len(ids) == 0 {
		return kevURL
	}
	if source == OSV && len(ids) == 1 && osvID(ids[0]) {
		return "https://api.osv.dev/v1/vulns/" + ids[0]
	}
	if len(ids) == 0 || len(ids) > 100 {
		return ""
	}
	for _, id := range ids {
		if !cvePattern.MatchString(id) {
			return ""
		}
	}
	switch {
	case source == NVD && len(ids) == 1:
		return "https://services.nvd.nist.gov/rest/json/cves/2.0?cveIds=" + ids[0]
	case source == EPSS:
		return "https://api.first.org/data/v1/epss?cve=" + strings.Join(ids, ",")
	default:
		return ""
	}
}

// Client sends bounded advisory requests. NVD lookups run serially.
type Client struct {
	http      *http.Client
	userAgent string
	key       string
	now       func() time.Time
	sleep     func(context.Context, time.Duration) error
	nvdStarts []time.Time
	nvdDenied bool
	// store counts every request sent; it never sees the key.
	store *cachedir.Store
}

// Keyed reports whether NVD requests carry an API key.
func (c *Client) Keyed() bool { return c != nil && c.key != "" }

type response struct {
	status int
	url    string
	body   json.RawMessage
	reason string
	cached bool
	// fetchedAt is set for an answer that was fetched before this lookup.
	fetchedAt time.Time
}

// NewClient creates the advisory client with nvdKey, the configured NVD key; an empty key
// makes unkeyed NVD requests.
func NewClient(version, nvdKey string, transport http.RoundTripper, now func() time.Time, wait func(context.Context, time.Duration) error) *Client {
	c := newClient(version, nvdKey, transport)
	if now != nil {
		c.now = now
	}
	if wait != nil {
		c.sleep = wait
	}
	return c
}

func newClient(version, key string, transport http.RoundTripper) *Client {
	if !versionToken.MatchString(version) || key != "" && strings.Contains(version, key) {
		version = "dev"
	}
	if transport == nil {
		dialer := &net.Dialer{Timeout: window}
		transport = &http.Transport{
			DialContext: dialer.DialContext, TLSHandshakeTimeout: window, DisableKeepAlives: true,
		}
	}
	return &Client{
		http: &http.Client{
			Transport: transport, Timeout: window,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		userAgent: "zazzles-audit/" + version, key: key, now: time.Now, sleep: pause,
	}
}

func (c *Client) fetch(ctx context.Context, source Source, ids []string) response {
	u := requestURL(source, ids)
	if u == "" || c.key != "" && strings.Contains(u, c.key) {
		return response{reason: "invalid advisory identifier"}
	}
	for attempt := range 4 {
		if ctx.Err() != nil {
			return response{reason: "lookup canceled"}
		}
		if source == NVD {
			if c.nvdDenied {
				return response{status: http.StatusForbidden, reason: "HTTP 403"}
			}
			if err := c.pace(ctx); err != nil {
				return response{reason: "lookup canceled"}
			}
		}
		result, retry, header := c.send(ctx, source, u)
		if source == NVD && result.status == http.StatusForbidden {
			c.nvdDenied = true
		}
		if !retry || attempt == 3 {
			return result
		}
		if c.sleep(ctx, retryDelay(header, c.now(), attempt)) != nil {
			return response{reason: "lookup canceled"}
		}
	}
	panic("unreachable")
}

func (c *Client) send(ctx context.Context, source Source, u string) (response, bool, string) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return response{reason: "invalid request"}, false, ""
	}
	req.Header.Set("User-Agent", c.userAgent)
	if source == NVD && c.key != "" {
		req.Header.Set("apiKey", c.key)
	}
	c.store.Request(string(source))
	res, err := c.http.Do(req)
	if err != nil {
		return response{reason: "request failed"}, transient(err), ""
	}
	defer res.Body.Close()
	r := response{status: res.StatusCode, url: u}
	switch r.status {
	case http.StatusNotFound:
		return r, false, ""
	case http.StatusOK:
		body, err := io.ReadAll(io.LimitReader(res.Body, maxBody+1))
		if err != nil {
			return response{reason: "response read failed"}, transient(err), ""
		}
		if len(body) > maxBody || !json.Valid(body) || c.containsKey(body) {
			return response{reason: "unrecognized response"}, false, ""
		}
		r.body = body
		return r, false, ""
	default:
		r.reason = fmt.Sprintf("HTTP %d", r.status)
		return r, retryStatus(r.status), res.Header.Get("Retry-After")
	}
}

func (c *Client) containsKey(body []byte) bool {
	if c.key == "" {
		return false
	}
	if bytes.Contains(body, []byte(c.key)) {
		return true
	}
	if bytes.ContainsRune(body, '\\') && json.Valid(body) {
		decoder := json.NewDecoder(bytes.NewReader(body))
		for {
			token, err := decoder.Token()
			if err != nil {
				break
			}
			if text, ok := token.(string); ok && strings.Contains(text, c.key) {
				return true
			}
		}
	}
	return false
}

func retryStatus(status int) bool {
	switch status {
	case 408, 429, 500, 502, 503, 504:
		return true
	default:
		return false
	}
}

func transient(err error) bool {
	var network net.Error
	return errors.As(err, &network) && network.Timeout() ||
		errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) ||
		errors.Is(err, syscall.ECONNRESET) || errors.Is(err, syscall.EPIPE)
}

func retryDelay(value string, now time.Time, attempt int) time.Duration {
	if delay, stated := RetryAfter(value, now); stated {
		return delay
	}
	return (2 * time.Second) << attempt
}

// RetryAfter reads a Retry-After header, in seconds or as a date. It is false without a readable one.
func RetryAfter(value string, now time.Time) (time.Duration, bool) {
	if seconds, err := strconv.ParseInt(value, 10, 64); err == nil && seconds >= 0 && seconds <= int64((1<<63-1)/time.Second) {
		return time.Duration(seconds) * time.Second, true
	}
	if at, err := http.ParseTime(value); err == nil {
		return max(0, at.Sub(now)), true
	}
	return 0, false
}

func (c *Client) pace(ctx context.Context) error {
	limit := 5
	if c.key != "" {
		limit = 50
	}
	for {
		now := c.now()
		for len(c.nvdStarts) > 0 && now.Sub(c.nvdStarts[0]) >= window {
			c.nvdStarts = c.nvdStarts[1:]
		}
		if len(c.nvdStarts) < limit {
			c.nvdStarts = append(c.nvdStarts, now)
			return nil
		}
		if err := c.sleep(ctx, c.nvdStarts[0].Add(window).Sub(now)); err != nil {
			return err
		}
	}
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
