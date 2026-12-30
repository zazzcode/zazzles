package publisher

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

// limitedRun checks count npm packages against a host that gives limited for its requests while
// refuse says so, and answers the others. The clock moves only while the check waits.
func limitedRun(t *testing.T, count int, host string, refuse func(sent, waits int) *http.Response) (saved Saved, requests int, waits []time.Duration) {
	t.Helper()
	var mu sync.Mutex
	now := started
	asked := 0
	s := &stub{reply: func(req *http.Request) *http.Response {
		if req.URL.Host == host {
			asked++
			mu.Lock()
			res := refuse(asked, len(waits))
			mu.Unlock()
			if res != nil {
				return res
			}
		}
		if req.URL.Host == "registry.npmjs.org" {
			name := strings.TrimSuffix(strings.TrimPrefix(req.URL.Path, "/"), "/latest")
			return reply(200, fmt.Sprintf(`{"name":%q,"repository":"github:own/%s"}`, name, name))
		}
		return reply(200, "[]")
	}}
	o := options(s)
	o.Now = func() time.Time { mu.Lock(); defer mu.Unlock(); return now }
	o.Wait = func(_ context.Context, d time.Duration) error {
		mu.Lock()
		defer mu.Unlock()
		waits, now = append(waits, d), now.Add(d)
		return nil
	}
	var installed []Installed
	for i := range count {
		installed = append(installed, Installed{Ecosystem: "npm", Name: fmt.Sprintf("p%02d", i), Version: "1.0.0", Public: true})
	}
	saved = Fetch(context.Background(), o, installed, nil)
	roundTrip(t, saved)
	return saved, asked, waits
}

func open(saved Saved) (count int, causes map[string]bool) {
	causes = map[string]bool{}
	for _, p := range saved.Packages {
		if p.State == RateLimited {
			count++
			causes[p.Cause] = true
		}
	}
	return count, causes
}

// A host that answers HTTP 429 and says when to come back is waited for once, when that fits in the
// time of the check. Else it is not asked again, and the check says when it takes requests again.
func TestRetryAfter(t *testing.T) {
	const npm, github = "registry.npmjs.org", "api.github.com"
	limit := func(value string) *http.Response {
		if value == "" {
			return reply(429, "")
		}
		return reply(429, "", "Retry-After", value)
	}
	date := func(d time.Duration) string { return started.Add(d).Format(http.TimeFormat) }
	for _, tc := range []struct {
		name, host, value string
		// always repeats the limit after the wait.
		always    bool
		wait      time.Duration
		cause     string
		retry     time.Duration
		cut, done bool
	}{
		{name: "seconds", host: npm, value: "30", wait: 30 * time.Second, done: true},
		{name: "date", host: npm, value: date(45 * time.Second), wait: 45 * time.Second, done: true},
		{name: "date that is over", host: npm, value: date(-time.Minute), done: true, cut: true},
		{name: "another host", host: github, value: "30", wait: 30 * time.Second, done: true},
		{name: "limit after the wait", host: npm, value: "30", always: true, wait: 30 * time.Second, cause: NPMRegistry, retry: 30 * time.Second},
		{name: "too long", host: npm, value: "358", cause: NPMRegistry, retry: 358 * time.Second},
		{name: "too long as a date", host: npm, value: date(10 * time.Minute), cause: NPMRegistry, retry: 10 * time.Minute},
		{name: "all the time that is left", host: npm, value: "180", cause: NPMRegistry, retry: budget},
		{name: "another host, too long", host: github, value: "3600", retry: time.Hour},
		{name: "no time", host: npm, cause: NPMRegistry},
		{name: "no time, another host", host: github},
		{name: "unreadable", host: npm, value: "soon", cause: NPMRegistry},
	} {
		t.Run(tc.name, func(t *testing.T) {
			saved, requests, waits := limitedRun(t, 40, tc.host, func(_, waits int) *http.Response {
				if waits == 0 || tc.always {
					return limit(tc.value)
				}
				return nil
			})
			left, causes := open(saved)
			if (len(waits) == 1) != (tc.wait > 0 || tc.cut) || len(waits) > 0 && waits[0] != tc.wait {
				t.Fatalf("waits: %v", waits)
			}
			if saved.RetryAfter != tc.retry {
				t.Errorf("retry after %s, want %s", saved.RetryAfter, tc.retry)
			}
			if tc.done {
				if left != 0 || saved.State(false) != "done" {
					t.Errorf("%s, %d packages are open", saved.State(false), left)
				}
				return
			}
			if saved.State(false) != RateLimited || left != 40 || len(causes) != 1 || !causes[tc.cause] || requests > 2*workers {
				t.Errorf("%s, %d packages are open, causes %v, %d requests", saved.State(false), left, causes, requests)
			}
		})
	}
}

// A check that is canceled while it waits ends without another request and keeps what it has. Before
// the wait, deps.dev and npm are asked once each.
func TestRetryAfterCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	s := &stub{reply: func(*http.Request) *http.Response { return reply(429, "", "Retry-After", "30") }}
	o := options(s)
	o.Wait = func(ctx context.Context, _ time.Duration) error { cancel(); return ctx.Err() }
	saved := Fetch(ctx, o, []Installed{{Ecosystem: "npm", Name: "a", Version: "1.0.0", Public: true}}, nil)
	if p := saved.Packages[0]; p.State != RateLimited || p.Cause != NPMRegistry || len(s.requests) != 2 {
		t.Fatalf("%+v after %d requests", p, len(s.requests))
	}
}

// Requests that were on their way when the limit was met lead to one wait, and none of them counts as
// a second limit.
func TestRetryAfterBurst(t *testing.T) {
	var sent sync.WaitGroup
	sent.Add(workers)
	waits := 0
	var installed []Installed
	for i := range workers {
		installed = append(installed, Installed{Ecosystem: "npm", Name: fmt.Sprint("p", i), Version: "1.0.0", Public: true})
	}
	s := &stub{reply: func(*http.Request) *http.Response { return reply(200, "[]") }}
	o := options(s)
	o.Wait = func(context.Context, time.Duration) error { waits++; return nil }
	var mu sync.Mutex
	asked := map[string]int{}
	o.Registry = roundTripper(func(req *http.Request) (*http.Response, error) {
		if req.URL.Host != "registry.npmjs.org" {
			return reply(404, ""), nil
		}
		name := strings.TrimSuffix(strings.TrimPrefix(req.URL.Path, "/"), "/latest")
		mu.Lock()
		asked[name]++
		first := asked[name] == 1
		mu.Unlock()
		if first {
			sent.Done()
			sent.Wait()
			return reply(429, "", "Retry-After", "30"), nil
		}
		return reply(200, fmt.Sprintf(`{"name":%q,"repository":"github:own/%s"}`, name, name)), nil
	})
	saved := Fetch(context.Background(), o, installed, nil)
	if saved.State(false) != "done" || waits != 1 || saved.RetryAfter != 0 {
		t.Fatalf("%s after %d waits, retry after %s", saved.State(false), waits, saved.RetryAfter)
	}
}
