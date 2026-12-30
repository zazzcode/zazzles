package publisher

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"
)

// world is npm and GitHub with a clock that moves with each request, as with all workers busy, and
// with each wait. refuse gives the answer of a used-up limit, or nil.
type world struct {
	perRequest time.Duration
	refuse     func(w *world, req *http.Request) *http.Response
	// deps answers for deps.dev, which knows no package when it is nil.
	deps  func(*http.Request) *http.Response
	now   time.Time
	waits []time.Duration
	// answered counts the answers for each address, and order holds the addresses after the first wait.
	answered map[string]int
	order    []string
	// asked counts the requests to each host.
	asked map[string]int
}

const npmHost, githubHost, depsHost = "registry.npmjs.org", "api.github.com", "api.deps.dev"

func (w *world) check(t *testing.T, installed []Installed) Saved {
	t.Helper()
	w.now, w.answered, w.asked = started, map[string]int{}, map[string]int{}
	s := &stub{}
	o := options(s) // The stub answers one request at a time, so its lock guards the world too.
	s.reply = func(req *http.Request) *http.Response {
		w.now = w.now.Add(w.perRequest / workers)
		w.asked[req.URL.Host]++
		if len(w.waits) > 0 {
			w.order = append(w.order, req.URL.Path)
		}
		if res := w.refuse(w, req); res != nil {
			return res
		}
		w.answered[req.URL.String()]++
		if req.URL.Host == depsHost && w.deps == nil {
			return reply(404, "")
		} else if req.URL.Host == depsHost {
			return w.deps(req)
		}
		if req.URL.Host == npmHost {
			name := strings.TrimSuffix(strings.TrimPrefix(req.URL.Path, "/"), "/latest")
			return reply(200, fmt.Sprintf(`{"name":%q,"repository":"github:own/%s"}`, name, name))
		}
		return reply(200, "[]")
	}
	o.Now = func() time.Time { s.mu.Lock(); defer s.mu.Unlock(); return w.now }
	o.Wait = func(_ context.Context, d time.Duration) error {
		s.mu.Lock()
		defer s.mu.Unlock()
		w.waits, w.now = append(w.waits, d), w.now.Add(d)
		return nil
	}
	saved := Fetch(context.Background(), o, installed, nil)
	roundTrip(t, saved)
	for address, n := range w.answered {
		if n != 1 {
			t.Errorf("%s was answered %d times", address, n)
		}
	}
	return saved
}

func npmPackages(count int) (installed []Installed) {
	for i := range count {
		installed = append(installed, Installed{Ecosystem: "npm", Name: fmt.Sprintf("p%04d", i), Version: "1.0.0", Public: true})
	}
	return installed
}

func inState(saved Saved, state, cause string) (count int) {
	for _, p := range saved.Packages {
		if p.State == state && p.Cause == cause {
			count++
		}
	}
	return count
}

// limitAfter refuses the requests to a host after the first ones until the time that it states is
// over. Without a stated time it takes no more requests.
func limitAfter(host string, first int, wait time.Duration) func(*world, *http.Request) *http.Response {
	var end time.Time
	return func(w *world, req *http.Request) *http.Response {
		if req.URL.Host != host || w.asked[host] <= first || !end.IsZero() && !w.now.Before(end) {
			return nil
		}
		if wait == 0 {
			return reply(429, "")
		}
		if end.IsZero() {
			end = w.now.Add(wait)
		}
		return reply(429, "", "Retry-After", fmt.Sprint(int(wait/time.Second)))
	}
}

// Whatever a limited host states, no wait leaves fewer packages checked than no wait does.
func TestWaitNeverCostsPackages(t *testing.T) {
	const count, first = 1000, 500
	for _, host := range []string{npmHost, githubHost} {
		for _, perRequest := range []time.Duration{100 * time.Millisecond, 300 * time.Millisecond, 700 * time.Millisecond} {
			without := inState((&world{perRequest: perRequest, refuse: limitAfter(host, first, 0)}).check(t, npmPackages(count)), Checked, "")
			for _, wait := range []time.Duration{60, 90, 110, 120, 130, 150, 170, 179, 358} {
				w := &world{perRequest: perRequest, refuse: limitAfter(host, first, wait*time.Second)}
				saved := w.check(t, npmPackages(count))
				checked, state := inState(saved, Checked, ""), saved.State(false)
				t.Logf("%s, %s a request, Retry-After %d: %d checked without the wait, %d with it, %s after %s",
					host, perRequest, wait, without, checked, state, w.now.Sub(started).Round(time.Second))
				if checked < without || len(w.waits) > 1 || w.now.Sub(started) > budget+time.Second {
					t.Errorf("%s, %s a request, Retry-After %d: %d checked, %d without a wait; waits %v", host, perRequest, wait, checked, without, w.waits)
				}
				// The host is still named when the time ends before all packages are checked.
				cause := map[string]string{npmHost: NPMRegistry}[host]
				if open := inState(saved, RateLimited, cause); checked+open != count || (state == RateLimited) != (open > 0) {
					t.Errorf("%s, %s a request, Retry-After %d: %s, %d checked, %d open because of the limit", host, perRequest, wait, state, checked, open)
				}
			}
		}
	}
}

// The second round asks only for what the limits left open, the direct packages first, and nothing
// that was answered is asked again, also without a cache.
func TestSecondRound(t *testing.T) {
	installed := npmPackages(60)
	for i := 40; i < 60; i++ {
		installed[i].Direct = i >= 50
	}
	first := func(req *http.Request, names ...string) bool {
		return slices.ContainsFunc(names, func(name string) bool { return strings.Contains(req.URL.String(), name) })
	}
	w := &world{refuse: func(w *world, req *http.Request) *http.Response {
		switch {
		case len(w.waits) > 0:
			return nil
		case req.URL.Host == npmHost && first(req, "p0035", "p0036"):
			return reply(429, "", "Retry-After", "20")
		case req.URL.Host == githubHost && w.asked[githubHost] > 5:
			return reply(429, "", "Retry-After", "40")
		}
		return nil
	}}
	saved := w.check(t, installed)
	if saved.State(false) != "done" || !slices.Equal(w.waits, []time.Duration{40 * time.Second}) || saved.RetryAfter != 0 {
		t.Fatalf("%s after waits %v, retry after %s", saved.State(false), w.waits, saved.RetryAfter)
	}
	last, other := 0, len(w.order)
	for i, path := range w.order {
		if name, ok := strings.CutPrefix(path, "/repos/own/p00"); ok && strings.HasPrefix(name, "5") {
			last = i
		} else if ok {
			other = min(other, i)
		}
	}
	if last == 0 || last > other {
		t.Errorf("a direct package was asked after another one: %v", w.order)
	}
}

// What is open after the second round has the cause of that round, and the cause of the first when
// the time ended before it was reached.
func TestSecondRoundCauses(t *testing.T) {
	npmFirst := func(then func(*world, *http.Request) *http.Response) func(*world, *http.Request) *http.Response {
		return func(w *world, req *http.Request) *http.Response {
			if len(w.waits) == 0 && req.URL.Host == npmHost {
				return reply(429, "", "Retry-After", "30")
			}
			return then(w, req)
		}
	}
	for _, tc := range []struct {
		name         string
		refuse       func(*world, *http.Request) *http.Response
		waits        int
		state, cause string
		retry        time.Duration
	}{
		{"another limit", npmFirst(func(_ *world, req *http.Request) *http.Response {
			if req.URL.Host == githubHost {
				return reply(403, "", "X-RateLimit-Remaining", "0")
			}
			return nil
		}), 1, RateLimited, "", 0},
		{"another problem", npmFirst(func(_ *world, req *http.Request) *http.Response {
			if req.URL.Host == githubHost {
				return reply(451, "")
			}
			return nil
		}), 1, NoAccess, "HTTP 451", 0},
		{"no address after all", npmFirst(func(*world, *http.Request) *http.Response { return reply(404, "") }), 1, NoRepository, "", 0},
		{"out of time at npm", npmFirst(func(w *world, req *http.Request) *http.Response {
			if req.URL.Host == npmHost {
				w.now = w.now.Add(budget)
				return reply(500, "")
			}
			return nil
		}), 1, RateLimited, NPMRegistry, 0},
		{"out of time at GitHub", npmFirst(func(w *world, req *http.Request) *http.Response {
			if req.URL.Host == githubHost {
				w.now = w.now.Add(budget)
				return reply(500, "")
			}
			return nil
		}), 1, RateLimited, NPMRegistry, 0},
		{"the same limit", func(*world, *http.Request) *http.Response { return reply(429, "", "Retry-After", "50") }, 1, RateLimited, NPMRegistry, 50 * time.Second},
	} {
		w := &world{refuse: tc.refuse}
		saved := w.check(t, npmPackages(1))
		if p := saved.Packages[0]; p.State != tc.state || p.Cause != tc.cause || len(w.waits) != tc.waits || saved.RetryAfter != tc.retry {
			t.Errorf("%s: %+v after %d waits, retry after %s", tc.name, p, len(w.waits), saved.RetryAfter)
		}
	}
}

// A wait for one host is of no use while another one does not say when its limit ends.
func TestNoWaitForUnknownEnd(t *testing.T) {
	w := &world{refuse: func(w *world, req *http.Request) *http.Response {
		if req.URL.Host == githubHost {
			return reply(403, "", "X-RateLimit-Remaining", "0")
		}
		if w.asked[npmHost] > 20 {
			return reply(429, "", "Retry-After", "60")
		}
		return nil
	}}
	saved := w.check(t, npmPackages(40))
	if len(w.waits) != 0 || inState(saved, RateLimited, "") != 20 || inState(saved, RateLimited, NPMRegistry) != 20 || saved.RetryAfter != time.Minute {
		t.Errorf("waits %v, retry after %s, %+v", w.waits, saved.RetryAfter, saved.Packages)
	}
}
