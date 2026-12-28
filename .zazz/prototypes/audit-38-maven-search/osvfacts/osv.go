// Package osvfacts asks OSV which advisories hold for a version of a Maven package. It sends
// package names and versions and nothing else.
package osvfacts

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"slices"
	"strconv"
	"sync"
	"syscall"
	"time"
)

const (
	host           = "https://api.osv.dev"
	batchPath      = "/v1/querybatch"
	queryPath      = "/v1/query"
	ecosystem      = "Maven"
	maxBatch       = 1000 // the most queries that OSV takes in one request
	maxPages       = 20   // of the answer for one version
	maxAnswer      = 32 << 20
	requestTimeout = 60 * time.Second
	attempts       = 4
	maxWait        = 30 * time.Second
)

// Client asks OSV and keeps every answer in memory, failures too: a host that does not answer is
// not asked again for the same version. It is safe for concurrent use; requests go one by one.
type Client struct {
	http      *http.Client
	userAgent string

	mu       sync.Mutex
	versions map[version]answer
	records  map[string]record // the advisories by ID
	requests int
}

type version struct{ name, version string }

// answer is what OSV says about a version: the IDs of its records, before they are read.
type answer struct {
	ids []string
	err error
}

// record is what counts of an advisory. The zero record is one whose content was not read.
type record struct {
	ID        string   `json:"id"`
	Aliases   []string `json:"aliases"`
	Withdrawn string   `json:"withdrawn"` // a time, or absent
}

// New creates a client. A nil transport is a direct connection without a proxy.
func New(userAgent string, transport http.RoundTripper) *Client {
	if transport == nil {
		direct := http.DefaultTransport.(*http.Transport).Clone()
		direct.Proxy = nil
		transport = direct
	}
	return &Client{
		http: &http.Client{Transport: transport, Timeout: requestTimeout,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
		userAgent: userAgent, versions: map[version]answer{}, records: map[string]record{},
	}
}

// Requests returns how many requests were sent, with those that were sent again.
func (c *Client) Requests() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.requests
}

// Prepare asks for many versions at once, by package name. It returns nothing: what could not be
// read is an error of Affecting.
func (c *Client) Prepare(ctx context.Context, versions map[string][]string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.prepare(ctx, versions)
}

func (c *Client) prepare(ctx context.Context, versions map[string][]string) {
	var asked []version
	for _, name := range slices.Sorted(maps.Keys(versions)) {
		for _, v := range slices.Compact(slices.Sorted(slices.Values(versions[name]))) {
			if _, ok := c.versions[version{name, v}]; !ok {
				asked = append(asked, version{name, v})
			}
		}
	}
	for chunk := range slices.Chunk(asked, maxBatch) {
		c.batch(ctx, chunk)
	}
}

// Affecting returns the IDs of the advisories that hold for a version, sorted. A withdrawn
// advisory does not hold. Of records that are aliases of each other, the first ID stands for all.
// known is false, with an error, when OSV could not be read.
func (c *Client) Affecting(ctx context.Context, name, v string) (ids []string, known bool, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.prepare(ctx, map[string][]string{name: {v}})
	found, ok := c.versions[version{name, v}]
	switch {
	case !ok:
		return nil, false, ctx.Err() // A request that was cut short leaves no answer.
	case found.err != nil:
		return nil, false, found.err
	}
	if err := c.readRecords(ctx, version{name, v}, found.ids); err != nil {
		return nil, false, err
	}
	return c.distinct(found.ids), true, nil
}

// distinct leaves out withdrawn records and names each group of aliases once.
func (c *Client) distinct(ids []string) []string {
	groups := map[string]string{} // an ID or an alias to the ID that stands for it
	var kept []string
	for _, id := range slices.Compact(slices.Sorted(slices.Values(ids))) {
		r := c.records[id]
		if r.Withdrawn != "" {
			continue
		}
		names := append([]string{id}, r.Aliases...)
		first := id
		for _, name := range names {
			if other, ok := groups[name]; ok {
				first = other
				break
			}
		}
		for _, name := range names {
			if _, ok := groups[name]; !ok {
				groups[name] = first
			}
		}
		if first == id {
			kept = append(kept, id)
		}
	}
	return kept
}

type query struct {
	Package   packageName `json:"package"`
	Version   string      `json:"version"`
	PageToken string      `json:"page_token,omitempty"`
}

type packageName struct {
	Name      string `json:"name"`
	Ecosystem string `json:"ecosystem"`
}

// result is the answer for one version: of a batch with the IDs only, of a query with the records.
type result struct {
	Vulns     []record `json:"vulns"`
	NextToken string   `json:"next_page_token"`
}

func queryOf(v version, token string) query {
	return query{packageName{v.name, ecosystem}, v.version, token}
}

// batch asks for some versions and keeps an answer for each, unless ctx ended.
func (c *Client) batch(ctx context.Context, asked []version) {
	ids, tokens := map[version][]string{}, map[version]string{}
	open := asked
	for page := 0; len(open) > 0; page++ {
		var err error
		if page == maxPages {
			err = fmt.Errorf("the answer of OSV has more than %d pages", maxPages)
		}
		var results []result
		if err == nil {
			results, err = c.sendBatch(ctx, open, tokens)
		}
		if ctx.Err() != nil {
			return
		}
		if refused(err) && len(open) > 1 && page == 0 {
			// One version that OSV does not take refuses all. Halving finds it.
			c.batch(ctx, open[:len(open)/2])
			c.batch(ctx, open[len(open)/2:])
			return
		}
		if err != nil {
			for _, v := range open {
				c.versions[v] = answer{err: err}
			}
			return
		}
		var more []version
		for i, v := range open {
			for _, r := range results[i].Vulns {
				ids[v] = append(ids[v], r.ID)
			}
			if tokens[v] = results[i].NextToken; tokens[v] != "" {
				more = append(more, v)
			} else {
				c.versions[v] = answer{ids: ids[v]}
			}
		}
		open = more
	}
}

func (c *Client) sendBatch(ctx context.Context, asked []version, tokens map[version]string) ([]result, error) {
	var body struct {
		Queries []query `json:"queries"`
	}
	for _, v := range asked {
		body.Queries = append(body.Queries, queryOf(v, tokens[v]))
	}
	var reply struct {
		Results []result `json:"results"`
	}
	if err := c.post(ctx, batchPath, body, &reply); err != nil {
		return nil, err
	}
	if len(reply.Results) != len(asked) {
		return nil, fmt.Errorf("OSV answered %d of %d queries", len(reply.Results), len(asked))
	}
	for _, r := range reply.Results {
		if slices.ContainsFunc(r.Vulns, func(r record) bool { return r.ID == "" }) {
			return nil, errors.New("OSV named an advisory without an ID")
		}
	}
	return reply.Results, nil
}

// readRecords reads the content of the records that were not read yet, with one query for the
// version. Most versions of a package share their records, so few queries are needed. A record
// that the query does not give is kept as one that holds.
func (c *Client) readRecords(ctx context.Context, v version, ids []string) error {
	unread := func(id string) bool { _, ok := c.records[id]; return !ok }
	token := ""
	for page := 0; slices.ContainsFunc(ids, unread); page++ {
		if page == maxPages {
			return fmt.Errorf("the answer of OSV has more than %d pages", maxPages)
		}
		var reply result
		if err := c.post(ctx, queryPath, queryOf(v, token), &reply); err != nil {
			if ctx.Err() == nil {
				c.versions[v] = answer{err: err}
			}
			return err
		}
		for _, r := range reply.Vulns {
			c.records[r.ID] = r
		}
		if token = reply.NextToken; token == "" {
			for _, id := range ids {
				if unread(id) {
					c.records[id] = record{ID: id}
				}
			}
		}
	}
	return nil
}

// statusError is an answer that is not 200.
type statusError int

func (e statusError) Error() string { return "OSV answered HTTP " + strconv.Itoa(int(e)) }

// refused reports whether OSV did not take what was asked, so that asking again does not help.
func refused(err error) bool {
	var status statusError
	return errors.As(err, &status) && status == http.StatusBadRequest
}

func (c *Client) post(ctx context.Context, path string, body, into any) error {
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}
	for attempt := 0; ; attempt++ {
		c.requests++
		answer, wait, retry, err := c.send(ctx, path, data)
		if err == nil {
			if err := json.Unmarshal(answer, into); err != nil {
				return fmt.Errorf("the answer of OSV cannot be read: %w", err)
			}
			return nil
		}
		if !retry || attempt == attempts-1 {
			return err
		}
		if wait == 0 {
			wait = (2 * time.Second) << attempt
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(min(wait, maxWait)):
		}
	}
}

// send sends one request. wait is what the server asks for in Retry-After, or zero.
func (c *Client) send(ctx context.Context, path string, body []byte) (answer []byte, wait time.Duration, retry bool, err error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, host+path, bytes.NewReader(body))
	if err != nil {
		return nil, 0, false, err
	}
	request.Header.Set("User-Agent", c.userAgent)
	request.Header.Set("Content-Type", "application/json")
	response, err := c.http.Do(request)
	if err != nil {
		return nil, 0, ctx.Err() == nil && transient(err), err
	}
	defer response.Body.Close()
	if status := response.StatusCode; status != http.StatusOK {
		retry := status == http.StatusRequestTimeout || status == http.StatusTooManyRequests || status >= 500
		return nil, retryAfter(response.Header.Get("Retry-After")), retry, statusError(status)
	}
	answer, err = io.ReadAll(io.LimitReader(response.Body, maxAnswer+1))
	switch {
	case err != nil:
		return nil, 0, ctx.Err() == nil && transient(err), err
	case len(answer) > maxAnswer:
		return nil, 0, false, fmt.Errorf("the answer of OSV is larger than %d MiB", maxAnswer>>20)
	}
	return answer, 0, false, nil
}

func retryAfter(value string) time.Duration {
	if seconds, err := strconv.Atoi(value); err == nil {
		return time.Duration(min(max(seconds, 0), int(maxWait/time.Second))) * time.Second
	}
	if at, err := http.ParseTime(value); err == nil {
		return max(0, time.Until(at))
	}
	return 0
}

func transient(err error) bool {
	var network net.Error
	return errors.As(err, &network) && network.Timeout() || errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) ||
		errors.Is(err, syscall.ECONNRESET) || errors.Is(err, syscall.EPIPE)
}
