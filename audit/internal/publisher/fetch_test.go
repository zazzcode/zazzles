package publisher

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/cachedir"
)

var started = time.Date(2026, 12, 23, 9, 0, 0, 0, time.UTC)

type stub struct {
	mu       sync.Mutex
	requests []*http.Request
	reply    func(*http.Request) *http.Response
}

func (s *stub) RoundTrip(req *http.Request) (*http.Response, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.requests = append(s.requests, req)
	if res := s.reply(req); res != nil {
		return res, nil
	}
	return nil, timeout{}
}

type roundTripper func(*http.Request) (*http.Response, error)

func (f roundTripper) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

type timeout struct{}

func (timeout) Error() string { return "timeout" }
func (timeout) Timeout() bool { return true }

func reply(status int, body string, header ...string) *http.Response {
	res := &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body))}
	for i := 0; i+1 < len(header); i += 2 {
		res.Header.Set(header[i], header[i+1])
	}
	return res
}

func recordedAnswer(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile("../../testdata/publisher/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// python maps every package to python/<name> without a request.
func python(_ context.Context, name string) ([]string, string, string) {
	return []string{"https://github.com/python/" + name}, "", ""
}

func options(s *stub) Options {
	return Options{Version: "test", GitHub: s, Registry: s, FetchedAt: started, Now: func() time.Time { return started },
		Wait: func(context.Context, time.Duration) error { return nil }, PyPI: python}
}

func one(name string) []Installed {
	return []Installed{{Project: ".", Ecosystem: "python", Name: name, Version: "1.0.0", Public: true}}
}

func TestAddress(t *testing.T) {
	for _, tc := range []struct {
		raw, want string
		npm       bool
	}{
		{"https://github.com/urllib3/urllib3", "urllib3/urllib3", false},
		{"https://github.com/egulias/EmailValidator.git", "egulias/EmailValidator", false},
		{"https://github.com/pallets/werkzeug/", "pallets/werkzeug", false},
		{"git+https://github.com/nodejs/undici.git", "nodejs/undici", true},
		{"git://github.com/vercel/next.js.git", "vercel/next.js", true},
		{"git+ssh://git@github.com/a/b.git", "a/b", true},
		{"ssh://git@github.com/a/b", "a/b", true},
		{"git@github.com:a/b.git", "a/b", true},
		{"github:a/b", "a/b", true},
		{"a/b", "a/b", true},
		{"a/b", NoRepository, false},
		{"git://github.com/a/b", NoRepository, false},
		{"", NoRepository, true},
		{"https://github.com/a", NoRepository, true},
		{"https://github.com/a/b/tree/main/packages/c", NoRepository, true},
		{"https://github.com/a/..", NoRepository, true},
		{"https://github.com/../user", NoRepository, true},
		{"a/.git", NoRepository, true},
		{"https://github.com/a/b?x=1", NoRepository, true},
		{"https://github.com/a/b%2Fc", NoRepository, true},
		{"https://gitlab.com/a/b", NotOnGitHub, true},
		{"gitlab:a/b", NotOnGitHub, true},
		{"https://github.com.evil.example/a/b", NotOnGitHub, true},
		{"https://user:secret@example.com/a/b", NotOnGitHub, false},
	} {
		got, reason := Address(tc.raw, tc.npm)
		if got+reason != tc.want {
			t.Errorf("%q: %q %q, want %q", tc.raw, got, reason, tc.want)
		}
	}
}

// Each way in which a publisher can fail to answer gives its state, and none reads as clean.
func TestPublisherStates(t *testing.T) {
	advisories := recordedAnswer(t, "urllib3.json")
	first, rest, _ := strings.Cut(advisories, ",\n")
	first, second := first+"]", "["+rest
	const next = `<https://api.github.com/repositories/1/security-advisories?after=x>; rel="next"`
	later := func(req *http.Request) bool { return req.URL.Query().Has("after") }
	for _, tc := range []struct {
		name          string
		reply         func(*http.Request) *http.Response
		state, reason string
		cause         string
		requests      int
		advisories    int
	}{
		{"answered", func(*http.Request) *http.Response { return reply(200, advisories) }, "done", Checked, "", 1, 19},
		{"no advisories", func(*http.Request) *http.Response { return reply(200, "[]") }, "done", Checked, "", 2, 0},
		{"second page", func(req *http.Request) *http.Response {
			if later(req) {
				return reply(200, second)
			}
			return reply(200, first, "Link", next)
		}, "done", Checked, "", 2, 19},
		{"pages overlap", func(req *http.Request) *http.Response {
			if later(req) {
				return reply(200, advisories)
			}
			return reply(200, first, "Link", next)
		}, "done", Checked, "", 2, 19},
		{"draft", func(*http.Request) *http.Response {
			return reply(200, `[{"ghsa_id":"GHSA-2222-2222-2222","state":"draft","vulnerabilities":[]}]`)
		}, "done", Checked, "", 2, 0},
		{"too large", func(*http.Request) *http.Response { return reply(200, "[]"+strings.Repeat(" ", maxBody)) },
			Failed, Failed, "unrecognized response", 1, 0},
		{"second page fails", func(req *http.Request) *http.Response {
			if later(req) {
				return reply(500, "")
			}
			return reply(200, first, "Link", next)
		}, Failed, Failed, "HTTP 500", 4, 0},
		{"next page elsewhere", func(*http.Request) *http.Response {
			return reply(200, first, "Link", `<https://example.com/x>; rel="next"`)
		}, Failed, Failed, "unrecognized response", 1, 0},
		{"endless pages", func(*http.Request) *http.Response { return reply(200, "[]", "Link", next) },
			Failed, Failed, "too many pages", 10, 0},
		{"renamed", func(req *http.Request) *http.Response {
			if strings.HasPrefix(req.URL.Path, "/repos/") {
				return reply(301, "", "Location", "https://api.github.com/repositories/1/security-advisories?state=published")
			}
			return reply(200, advisories)
		}, "done", Checked, "", 2, 19},
		{"redirect elsewhere", func(*http.Request) *http.Response { return reply(301, "", "Location", "https://example.com/") },
			Failed, Failed, "unexpected redirect", 1, 0},
		{"redirect loop", func(*http.Request) *http.Response {
			return reply(301, "", "Location", "https://api.github.com/repositories/1/security-advisories")
		}, Failed, Failed, "unexpected redirect", 3, 0},
		{"missing", func(*http.Request) *http.Response { return reply(404, "") }, Failed, RepositoryNotFound, "", 1, 0},
		{"no access", func(*http.Request) *http.Response { return reply(403, "") }, Failed, NoAccess, "HTTP 403", 1, 0},
		{"bad token", func(*http.Request) *http.Response { return reply(401, "") }, Failed, NoAccess, "HTTP 401", 1, 0},
		{"limit used up", func(*http.Request) *http.Response { return reply(403, "", "X-RateLimit-Remaining", "0") },
			RateLimited, RateLimited, "", 1, 0},
		{"retry later", func(*http.Request) *http.Response { return reply(403, "", "Retry-After", "60") },
			RateLimited, RateLimited, "", 1, 0},
		{"broken", func(*http.Request) *http.Response { return reply(200, `{"message":"x"}`) },
			Failed, Failed, "unrecognized response", 1, 0},
		{"no list", func(*http.Request) *http.Response { return reply(200, `null`) }, Failed, Failed, "unrecognized response", 1, 0},
		{"timeouts", func(*http.Request) *http.Response { return nil }, Failed, Failed, "request failed", 3, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &stub{reply: tc.reply}
			saved := Fetch(context.Background(), options(s), one("urllib3"), nil)
			p := saved.Packages[0]
			if saved.State(false) != tc.state || p.State != tc.reason || p.Cause != tc.cause || len(s.requests) != tc.requests ||
				len(saved.Repositories[0].Advisories) != tc.advisories {
				t.Fatalf("state %s, package %+v, %d requests, %d advisories", saved.State(false), p, len(s.requests), len(saved.Repositories[0].Advisories))
			}
			roundTrip(t, saved)
		})
	}
}

func roundTrip(t *testing.T, saved Saved) {
	t.Helper()
	data, err := saved.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Load(data); err != nil {
		t.Fatalf("%v: %s", err, data)
	}
}

func TestRunState(t *testing.T) {
	packages := func(states ...string) Saved {
		var s Saved
		for _, state := range states {
			s.Packages = append(s.Packages, Package{State: state})
		}
		return s
	}
	gap, private := packages(Checked), packages(Checked)
	gap.Gaps, private.NotPublic = []Gap{{}}, []Private{{}}
	for _, tc := range []struct {
		saved     Saved
		undecided bool
		want      string
	}{
		{packages(), false, "done"}, {packages(Checked), false, "done"}, {packages(Checked), true, "partial"},
		{gap, false, "partial"}, {private, false, "partial"}, {packages(Checked, NoRepository), false, "partial"},
		{packages(Checked, Failed), false, "partial"}, {packages(NoRepository, Failed), false, Failed},
		{packages(NoAccess), false, Failed}, {Saved{NotPublic: []Private{{}}}, false, NothingToAsk}, {Saved{Gaps: []Gap{{}}}, false, Failed},
		{Saved{NotPublic: []Private{{}}, Gaps: []Gap{{Reason: InventoryPartial}}}, false, NothingToAsk},
		{Saved{NotPublic: []Private{{}}, Gaps: []Gap{{Reason: ProjectNotAudited}}}, false, Failed},
		{packages(Checked, Failed, RateLimited), false, RateLimited}, {packages(Failed, RateLimited, Offline), false, Offline},
	} {
		if got := tc.saved.State(tc.undecided); got != tc.want {
			t.Errorf("%+v: %s, want %s", tc.saved, got, tc.want)
		}
	}
}

// The first answer that reports a used-up limit ends the requests, direct packages come first, and a
// later run goes on from the cache.
func TestRateLimitAndCache(t *testing.T) {
	var installed []Installed
	for i := range 40 {
		installed = append(installed, Installed{Ecosystem: "python", Name: fmt.Sprintf("p%02d", i), Version: "1.0.0", Public: true, Direct: i >= 30})
	}
	allowed := 20
	// The other packages wait for the direct ones, so that the outcome does not hang on which worker
	// is quicker. With another order nothing would release them, and the direct ones come too late.
	var direct sync.WaitGroup
	direct.Add(10)
	ready := make(chan struct{})
	go func() { direct.Wait(); close(ready) }()
	s := &stub{}
	s.reply = func(req *http.Request) *http.Response {
		if len(s.requests) > allowed {
			return reply(403, "", "X-RateLimit-Remaining", "0")
		}
		// Each list names its package, so that GitHub's database is not asked.
		return reply(200, `[{"ghsa_id":"GHSA-2222-2222-2222","state":"published","vulnerabilities":[{"package":{"ecosystem":"pip","name":"`+
			strings.Split(req.URL.Path, "/")[3]+`"}}]}]`)
	}
	store, err := cachedir.Open(t.TempDir(), func() time.Time { return started }, map[string]time.Duration{cachedir.Publisher: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	o := options(s)
	o.Store = store
	o.GitHub = roundTripper(func(req *http.Request) (*http.Response, error) {
		if !strings.Contains(req.URL.Path, "/p3") {
			select {
			case <-ready:
			case <-time.After(2 * time.Second):
			}
			return s.RoundTrip(req)
		}
		defer direct.Done()
		return s.RoundTrip(req)
	})
	checked := func(saved Saved) (names []string) {
		for _, p := range saved.Packages {
			if p.State == Checked {
				names = append(names, p.Name)
			}
		}
		return names
	}

	saved := Fetch(context.Background(), o, installed, nil)
	done := checked(saved)
	if saved.State(false) != RateLimited || len(done) != 20 || len(s.requests) > 20+workers {
		t.Fatalf("%s, %d checked, %d requests", saved.State(false), len(done), len(s.requests))
	}
	for _, in := range installed[30:] {
		if !slices.Contains(done, in.Name) {
			t.Errorf("the direct package %s was not asked first", in.Name)
		}
	}

	s.requests, allowed, o.GitHub = nil, 100, s
	if saved = Fetch(context.Background(), o, installed, nil); saved.State(false) != "done" || len(s.requests) != 20 {
		t.Fatalf("second run: %s, %d requests", saved.State(false), len(s.requests))
	}
	s.requests, o.Offline = nil, true
	if saved = Fetch(context.Background(), o, append(installed, one("new")...), nil); saved.State(false) != Offline ||
		len(checked(saved)) != 40 || len(s.requests) != 0 {
		t.Fatalf("offline: %s, %d checked, %d requests", saved.State(false), len(checked(saved)), len(s.requests))
	}
}

func TestTimeLimit(t *testing.T) {
	now := started
	s := &stub{reply: func(*http.Request) *http.Response { now = now.Add(2 * time.Minute); return reply(500, "") }}
	o := options(s)
	o.Now = func() time.Time { return now }
	saved := Fetch(context.Background(), o, one("urllib3"), nil)
	if p := saved.Packages[0]; p.State != Failed || p.Cause != timeLimit || len(s.requests) != 2 {
		t.Fatalf("%+v after %d requests", p, len(s.requests))
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if p := Fetch(canceled, options(s), one("urllib3"), nil).Packages[0]; p.State != Failed || p.Cause != "canceled" {
		t.Fatalf("canceled: %+v", p)
	}
}

// Every answer of the npm registry gives a repository or the reason why there is none. Both are
// cached, a failure is not.
func TestNPMAddress(t *testing.T) {
	for _, tc := range []struct {
		name, body    string
		status        int
		state, cause  string
		cached        bool
		cachedOffline string
	}{
		{"object", `{"name":"@a/pkg","repository":{"url":"git+https://github.com/a/pkg.git"}}`, 200, Checked, "", true, Checked},
		{"short form", `{"name":"@a/pkg","repository":"github:a/pkg"}`, 200, Checked, "", true, Checked},
		{"no repository", `{"name":"@a/pkg"}`, 200, NoRepository, "", true, NoRepository},
		{"elsewhere", `{"name":"@a/pkg","repository":"gitlab:a/pkg"}`, 200, NotOnGitHub, "", true, NotOnGitHub},
		{"unknown package", "", 404, NoRepository, "", true, NoRepository},
		{"another package", `{"name":"other","repository":"a/pkg"}`, 200, Failed, "unrecognized response", false, Offline},
		{"refused", "", 403, Failed, "HTTP 403", false, Offline},
		{"limit used up", "", 429, RateLimited, "", false, Offline},
	} {
		lookups := 0
		s := &stub{reply: func(req *http.Request) *http.Response {
			if req.URL.Host != "registry.npmjs.org" {
				return reply(200, "[]")
			}
			lookups++
			if req.URL.EscapedPath() != "/@a%2Fpkg/latest" {
				t.Errorf("%s: asked for %s", tc.name, req.URL)
			}
			return reply(tc.status, tc.body)
		}}
		store, err := cachedir.Open(t.TempDir(), func() time.Time { return started }, map[string]time.Duration{cachedir.Publisher: time.Hour, cachedir.Repository: time.Hour})
		if err != nil {
			t.Fatal(err)
		}
		o := options(s)
		o.Store = store
		installed := []Installed{{Ecosystem: "npm", Name: "@a/pkg", Version: "1.0.0", Public: true}}
		if p := Fetch(context.Background(), o, installed, nil).Packages[0]; p.State != tc.state || p.Cause != tc.cause {
			t.Errorf("%s: %+v", tc.name, p)
		}
		Fetch(context.Background(), o, installed, nil)
		if (lookups == 1) != tc.cached {
			t.Errorf("%s: %d lookups in two runs", tc.name, lookups)
		}
		o.Offline = true
		if p := Fetch(context.Background(), o, installed, nil).Packages[0]; p.State != tc.cachedOffline {
			t.Errorf("%s offline: %+v", tc.name, p)
		}
	}
}

// The first address on GitHub counts, and packages of one repository share one lookup, however its
// name is written.
func TestSharedRepository(t *testing.T) {
	s := &stub{reply: func(*http.Request) *http.Response { return reply(200, "[]") }}
	php := func(name string, addresses ...string) Installed {
		return Installed{Ecosystem: "php", Name: name, Version: "1.0.0", Public: true, Addresses: addresses}
	}
	saved := Fetch(context.Background(), options(s), []Installed{php("a/one", "https://gitlab.com/a/one", "https://github.com/A/Repo"),
		php("a/two", "https://github.com/a/repo.git"), php("a/three", "https://gitlab.com/a/three")}, nil)
	var states []string
	for _, p := range saved.Packages {
		states = append(states, p.State)
	}
	if !slices.Equal(states, []string{Checked, NotOnGitHub, Checked}) || len(saved.Repositories) != 1 || len(s.requests) != 2 {
		t.Fatalf("%v, %d repositories, %d requests", states, len(saved.Repositories), len(s.requests))
	}
	roundTrip(t, saved)
}

// An empty list is no "none" for a package whose advisories are published in another place.
func TestOrigins(t *testing.T) {
	origins := recordedAnswer(t, "origins.json")
	store, err := cachedir.Open(t.TempDir(), func() time.Time { return started }, map[string]time.Duration{cachedir.Publisher: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	s := &stub{}
	answer := func(req *http.Request) *http.Response {
		switch req.URL.Path {
		case "/advisories":
			return reply(200, origins)
		case "/repos/sebastianbergmann/phpunit/security-advisories":
			return reply(200, recordedAnswer(t, "phpunit.json"))
		}
		return reply(200, "[]")
	}
	installed := []Installed{
		{Ecosystem: "php", Name: "phpunit/phpunit", Version: "9.6.32", Public: true, Addresses: []string{"https://github.com/mirror/phpunit"}},
		{Ecosystem: "python", Name: "django", Version: "5.0", Public: true, Direct: true}, {Ecosystem: "python", Name: "quiet", Version: "1.0", Public: true},
	}
	fetch := func(change func(*http.Request) *http.Response, keep bool, offline bool) (states []string, saved Saved) {
		s.requests, s.reply = nil, change
		o := options(s)
		o.Offline = offline
		if keep {
			o.Store = store
		}
		saved = Fetch(context.Background(), o, installed, nil)
		for _, p := range saved.Packages {
			states = append(states, p.State)
		}
		roundTrip(t, saved)
		return states, saved
	}

	states, saved := fetch(answer, true, false)
	want := []string{Checked, PublishedElsewhere, Checked}
	if !slices.Equal(states, want) || !slices.Equal(saved.Packages[0].Repositories, []string{"mirror/phpunit", "sebastianbergmann/phpunit"}) ||
		saved.State(false) != "partial" {
		t.Fatalf("%v %+v", states, saved.Packages)
	}
	if _, stated, _ := saved.Of("php", "phpunit/phpunit"); len(stated) != 3 {
		t.Errorf("%d advisories of the repository that was found", len(stated))
	}
	var asked []string
	for _, req := range s.requests {
		if q := req.URL.Query(); q.Has("affects") {
			asked = append(asked, q.Get("ecosystem")+" "+q.Get("affects"))
		}
	}
	if slices.Sort(asked); !slices.Equal(asked, []string{"composer phpunit/phpunit", "pip django", "pip quiet"}) {
		t.Errorf("questions: %v", asked)
	}
	if states, _ = fetch(answer, true, true); !slices.Equal(states, want) || len(s.requests) != 0 {
		t.Errorf("from the cache: %v after %d requests", states, len(s.requests))
	}

	for name, tc := range map[string]struct {
		answer *http.Response
		want   string
	}{
		"limit": {reply(403, "", "X-RateLimit-Remaining", "0"), RateLimited}, "broken": {reply(200, "{}"), Failed},
		"missing": {reply(404, ""), Failed}, "elsewhere": {reply(200, "[]", "Link", `<https://example.com/>; rel="next"`), Failed},
		"withdrawn": {reply(200, `[{"withdrawn_at":"2026-01-01T00:00:00Z","vulnerabilities":[{"package":{"ecosystem":"pip","name":"Django"}}]}]`), Checked},
		"other host": {reply(200, `[{"repository_advisory_url":"https://example.com/repos/a/b/security-advisories/GHSA-2222-2222-2222",`+
			`"vulnerabilities":[{"package":{"ecosystem":"pip","name":"Django"}}]}]`), PublishedElsewhere},
	} {
		installed = one("django")
		states, _ = fetch(func(req *http.Request) *http.Response {
			if req.URL.Path == "/advisories" {
				return tc.answer
			}
			return reply(200, "[]")
		}, false, false)
		if states[0] != tc.want {
			t.Errorf("%s: %s", name, states[0])
		}
	}
	if states, _ = fetch(answer, false, true); states[0] != Offline {
		t.Errorf("offline: %v", states)
	}
}

// A list that names other packages only says nothing about this one, and neither does a repository
// that the database names but that lists nothing for it.
func TestOriginsOfUnnamed(t *testing.T) {
	const known = `[{"repository_advisory_url":%s,"vulnerabilities":[{"package":{"ecosystem":"composer","name":"symfony/ux-live-component"}}]}]`
	const address = `"https://api.github.com/repos/symfony/ux/security-advisories/GHSA-5j3w-5pcr-f8hg"`
	const own = `[{"ghsa_id":"GHSA-5j3w-5pcr-f8hg","state":"published","vulnerabilities":[{"package":{"ecosystem":"composer","name":"symfony/ux-live-component"},` +
		`"vulnerable_version_range":"<2.25.1","patched_versions":"2.25.1"}]}]`
	const unnamed = `[{"ghsa_id":"GHSA-5j3w-5pcr-f8hg","state":"published","vulnerabilities":[{"package":{"ecosystem":"","name":""}}]}]`
	for _, tc := range []struct {
		name, database, main, found, want string
		repositories, stated              int
	}{
		{"found", fmt.Sprintf(known, address), recordedAnswer(t, "symfony.json"), own, Checked, 3, 1},
		{"found and silent", fmt.Sprintf(known, address), "[]", "[]", PublishedElsewhere, 3, 0},
		{"no place", fmt.Sprintf(known, "null"), recordedAnswer(t, "symfony.json"), "", PublishedElsewhere, 2, 0},
		{"an entry without a name", fmt.Sprintf(known, "null"), unnamed, "", PublishedElsewhere, 2, 1},
		{"nothing known", "[]", recordedAnswer(t, "symfony.json"), "", Checked, 2, 0},
	} {
		s := &stub{reply: func(req *http.Request) *http.Response {
			switch req.URL.Path {
			case "/advisories":
				return reply(200, tc.database)
			case "/repos/symfony/symfony/security-advisories":
				return reply(200, tc.main)
			case "/repos/symfony/ux/security-advisories":
				return reply(200, tc.found)
			}
			return reply(200, "[]")
		}}
		saved := Fetch(context.Background(), options(s), []Installed{{Ecosystem: "php", Name: "symfony/ux-live-component", Version: "2.20.0",
			Public: true, Addresses: []string{"https://github.com/symfony/ux-live-component"}}}, nil)
		roundTrip(t, saved)
		p, stated, _ := saved.Of("php", "symfony/ux-live-component")
		if p.State != tc.want || len(p.Repositories) != tc.repositories || len(stated) != tc.stated {
			t.Errorf("%s: %+v, %d advisories", tc.name, p, len(stated))
		}
	}
}

// GitHub finds a Python name only with the separators its database uses, and refuses a long address.
func TestOriginQuestions(t *testing.T) {
	s := &stub{reply: func(req *http.Request) *http.Response {
		if slices.Contains(strings.Split(req.URL.Query().Get("affects"), ","), "jaraco.context") {
			return reply(200, `[{"vulnerabilities":[{"package":{"ecosystem":"pip","name":"jaraco.context"}}]}]`)
		}
		return reply(200, "[]")
	}}
	if p := Fetch(context.Background(), options(s), one("jaraco-context"), nil).Packages[0]; p.State != PublishedElsewhere {
		t.Errorf("another separator: %+v", p)
	}

	var installed []Installed
	for i := range 250 {
		name := fmt.Sprintf("p%03d", i)
		if i < 50 {
			name += strings.Repeat("x", 200)
		}
		installed = append(installed, one(name)...)
	}
	s.requests = nil
	o := options(s)
	o.PyPI = func(context.Context, string) ([]string, string, string) {
		return []string{"https://github.com/python/all"}, "", ""
	}
	saved := Fetch(context.Background(), o, installed, nil)
	asked := map[string]bool{}
	for _, req := range s.requests {
		if req.URL.Path != "/advisories" {
			continue
		}
		names := strings.Split(req.URL.Query().Get("affects"), ",")
		if len(names) > batch || len(req.URL.String()) > 5000 {
			t.Errorf("%d names in an address of %d characters", len(names), len(req.URL.String()))
		}
		for _, name := range names {
			asked[name] = true
		}
	}
	if len(asked) != len(installed) || saved.State(false) != "done" {
		t.Errorf("asked for %d of %d packages: %s", len(asked), len(installed), saved.State(false))
	}
}

// An advisory that lists two packages in one field is kept and read for both.
func TestListedNames(t *testing.T) {
	s := &stub{reply: func(req *http.Request) *http.Response {
		if strings.Contains(req.URL.Path, "laravel") {
			return reply(200, recordedAnswer(t, "laravel.json"))
		}
		return reply(200, "[]")
	}}
	php := func(name string) Installed {
		return Installed{Ecosystem: "php", Name: name, Version: "8.22.0", Public: true, Addresses: []string{"https://github.com/" + name}}
	}
	saved := Fetch(context.Background(), options(s), []Installed{php("laravel/framework"), php("illuminate/database")}, nil)
	for _, name := range []string{"laravel/framework", "illuminate/database"} {
		_, stated, _ := saved.Of("php", name)
		if len(stated) != 3 || slices.ContainsFunc(stated, func(a Stated) bool { return a.State("8.22.0") != Affected }) {
			t.Errorf("%s: %d advisories", name, len(stated))
		}
	}
}

// A list of names is never cut or joined. One that is too long to read names no package.
func TestLongNameLists(t *testing.T) {
	names := "vendor/first" + strings.Repeat(", vendor/another-component", 12)
	for _, tc := range []struct {
		name, written string
		want          State
	}{
		{"long", names + ", vendor/last", Affected},
		{"lines", `vendor/first\r\nvendor/last`, Affected},
		{"too long", strings.Repeat(names+", ", 5) + "vendor/last", Undecided},
	} {
		s := &stub{reply: func(req *http.Request) *http.Response {
			if req.URL.Path == "/advisories" {
				return reply(200, "[]")
			}
			return reply(200, `[{"ghsa_id":"GHSA-2222-2222-2222","state":"published","vulnerabilities":[{"package":{"ecosystem":"composer","name":"`+
				tc.written+`"},"vulnerable_version_range":"<2.0.0","patched_versions":"2.0.0"}]}]`)
		}}
		saved := Fetch(context.Background(), options(s), []Installed{{Ecosystem: "php", Name: "vendor/last", Version: "1.0.0", Public: true,
			Addresses: []string{"https://github.com/vendor/all"}}}, nil)
		roundTrip(t, saved)
		if _, stated, _ := saved.Of("php", "vendor/last"); len(stated) != 1 || stated[0].State("1.0.0") != tc.want {
			t.Errorf("%s: %+v", tc.name, stated)
		}
	}
}

// A refused token is told apart from the other cases of no access, and GitHub is not asked again
// with it.
func TestTokenRefused(t *testing.T) {
	s := &stub{reply: func(req *http.Request) *http.Response {
		if req.URL.Host == "registry.npmjs.org" {
			return reply(200, `{"name":"`+strings.Split(req.URL.Path, "/")[1]+`","repository":{"url":"git+https://github.com/o/`+strings.Split(req.URL.Path, "/")[1]+`.git"}}`)
		}
		return reply(401, `{"message":"Bad credentials"}`)
	}}
	o := options(s)
	o.Token = "made_up_token"
	var installed []Installed
	for i := range 3 * workers {
		installed = append(installed, Installed{Ecosystem: "npm", Name: fmt.Sprintf("p%02d", i), Version: "1.0.0", Public: true})
	}
	saved := Fetch(context.Background(), o, installed, nil)
	for _, p := range saved.Packages {
		if p.State != NoAccess || p.Cause != TokenRefused {
			t.Fatalf("%+v", p)
		}
	}
	asked := 0
	for _, req := range s.requests {
		if req.URL.Host == "api.github.com" {
			asked++
		}
	}
	// The requests under way when the first answer arrives still go out.
	if asked == 0 || asked > workers {
		t.Errorf("%d requests to GitHub", asked)
	}
	if data, err := saved.Encode(); err != nil || strings.Contains(string(data), o.Token) {
		t.Errorf("the saved file holds the token: %v", err)
	}
	roundTrip(t, saved)
}

// The token goes to the GitHub API only, and an answer that holds it is not kept.
func TestToken(t *testing.T) {
	const token = "made_up_token"
	s := &stub{reply: func(req *http.Request) *http.Response {
		if req.URL.Host == "registry.npmjs.org" {
			return reply(200, `{"name":"undici","repository":{"url":"git+https://github.com/nodejs/undici.git"}}`)
		}
		return reply(200, `[{"ghsa_id":"GHSA-2222-2222-2222","state":"published","summary":"made\u005fup_token"}]`)
	}}
	dir := t.TempDir()
	store, err := cachedir.Open(dir, func() time.Time { return started }, map[string]time.Duration{cachedir.Publisher: time.Hour, cachedir.Repository: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	o := options(s)
	o.Token, o.Store = token, store
	saved := Fetch(context.Background(), o, []Installed{{Ecosystem: "yarn", Name: "undici", Version: "8.0.0", Public: true}}, nil)
	if p := saved.Packages[0]; p.State != Failed || p.Ecosystem != "npm" || !saved.Keyed {
		t.Fatalf("%+v", p)
	}
	unread := options(&stub{reply: func(*http.Request) *http.Response {
		return reply(200, `[{"ghsa_id":"GHSA-2222-2222-2222","state":"published","other":"made_up_token"}]`)
	}})
	unread.Token = token
	if p := Fetch(context.Background(), unread, one("urllib3"), nil).Packages[0]; p.State != Failed {
		t.Errorf("an answer with the token in another field: %+v", p)
	}
	escaped := &stub{reply: func(req *http.Request) *http.Response {
		if req.URL.Path != "/advisories" {
			return reply(200, "[]")
		}
		return reply(200, `[{"repository_advisory_url":"https://api.github.com/repos/a/made\u005fup_token/security-advisories/GHSA-2222-2222-2222",`+
			`"vulnerabilities":[{"package":{"ecosystem":"pip","name":"quiet"}}]}]`)
	}}
	origin := options(escaped)
	origin.Token, origin.Store = token, store
	if p := Fetch(context.Background(), origin, one("quiet"), nil).Packages[0]; p.State != Failed || len(p.Repositories) != 1 {
		t.Errorf("an address with the token: %+v", p)
	}
	for _, req := range append(s.requests, escaped.requests...) {
		if sent := req.Header.Get("Authorization") != ""; sent != (req.URL.Host == "api.github.com") {
			t.Errorf("%s: token sent %v", req.URL.Host, sent)
		}
		if strings.Contains(req.URL.String(), token) {
			t.Error("the token is in an address")
		}
	}
	entries := 0
	err = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		entries++
		data, err := os.ReadFile(path)
		if strings.Contains(string(data), "up_token") {
			return errors.New("the cache holds the token")
		}
		return err
	})
	// The address of undici and the empty list of python/quiet.
	if err != nil || entries != 2 {
		t.Fatalf("%v, %d cache entries", err, entries)
	}
}

func TestSavedText(t *testing.T) {
	s := &stub{reply: func(*http.Request) *http.Response {
		return reply(200, `[{"ghsa_id":"GHSA-2222-2222-2222","state":"published","cve_id":"no","severity":"HIGH","html_url":"https://example.com",
			"summary":"see /Users/someone/x\u202e","published_at":"2026-12-15T08:04:26+01:00","cwe_ids":["CWE-1","x"],
			"cvss_severities":{"cvss_v3":{"score":5,"vector_string":"CVSS:3.1/AV:N"},"cvss_v4":{"score":8.2,"vector_string":"CVSS:4.0/AV:N"}},
			"vulnerabilities":[{"package":{"ecosystem":"pip","name":"pkg"},"vulnerable_version_range":"<1.0.0\r\n>=2.0.0,\t<2.1.0","patched_versions":"`+strings.Repeat("1.0.0,", 200)+`"},
			{"package":{"ecosystem":"pip","name":"other"},"vulnerable_version_range":"*"}]},
			{"ghsa_id":"GHSA-3333-3333-3333","state":"published","vulnerabilities":[{"package":{"ecosystem":"pip","name":"other"},"vulnerable_version_range":"*"}]},
			{"ghsa_id":"GHSA-4444-4444-4444","state":"published","vulnerabilities":[]},
			{"ghsa_id":"GHSA-5555-5555-5555","state":"published","withdrawn_at":"2026-12-15T08:04:26Z","vulnerabilities":[]}]`)
	}}
	saved := Fetch(context.Background(), options(s), one("pkg"), nil)
	roundTrip(t, saved)
	got := saved.Repositories[0].Advisories
	if len(got) != 2 || got[0].ID != "GHSA-2222-2222-2222" || got[1].ID != "GHSA-4444-4444-4444" || len(got[0].Entries) != 1 {
		t.Fatalf("%+v", got)
	}
	a, e := got[0], got[0].Entries[0]
	if a.CVE != "" || a.Severity != "high" || a.URL != "https://github.com/python/pkg/security/advisories/"+a.ID || a.CVSS.Score != 8.2 ||
		len(a.CWE) != 1 || strings.Contains(a.Title, "/Users") || strings.Contains(a.Title, "\u202e") || a.Published != "2026-12-15T07:04:26Z" ||
		e.Range != "<1.0.0;>=2.0.0, <2.1.0" || e.Patched != tooLong {
		t.Fatalf("%+v", a)
	}
	line, _ := Match("python", "pkg", got[0].Entries)
	if line.State("0.9.0") != Affected || line.State("2.0.5") != Affected || line.Fix("0.9.0") != "" {
		t.Error("the cleaned text reads differently")
	}
	if line, named := Match("python", "pkg", got[1].Entries); !named || line.State("1.0.0") != Undecided {
		t.Error("an advisory without entries is not undecided")
	}

	data, _ := saved.Encode()
	for name, change := range map[string][2]string{
		"unknown field":   {`"keyed":false`, `"keyed":false,"x":1`},
		"other link":      {"https://github.com/python/pkg/security", "https://example.com/python/pkg/security"},
		"not asked":       {`"repositories":["python/pkg"]`, `"repositories":["python/other"]`},
		"state":           {`"state":"checked","fetched_at"`, `"state":"rate_limited","fetched_at"`},
		"path":            {`"name":"pkg","repositories"`, `"name":"/Users/someone","repositories"`},
		"repository name": {`"name":"python/pkg"`, `"name":"python/.."`},
		"space":           {`"keyed":false`, `"keyed": false`},
		"no repository":   {`"repositories":["python/pkg"],"state":"checked"`, `"state":"published_elsewhere"`},
	} {
		changed := strings.Replace(string(data), change[0], change[1], 1)
		if _, err := Load([]byte(changed)); changed == string(data) || err == nil {
			t.Errorf("%s: a changed file is accepted", name)
		}
	}
}

// Whatever a publisher writes and however a directory is named, the saved file can be read again.
func TestSavedFileLoads(t *testing.T) {
	const directory = "apps/\u2764\ufe0f"
	for written, want := range map[string]string{
		"\u200b <2.0.0 \u200b":          "<2.0.0",
		">=1.0.0\u00a0<2.0.0":           ">=1.0.0 <2.0.0",
		"\u200b\r\n<1.0.0\u2028>=2.0.0": ";<1.0.0;>=2.0.0",
	} {
		s := &stub{reply: func(*http.Request) *http.Response {
			return reply(200, `[{"ghsa_id":"GHSA-2222-2222-2222","state":"published","vulnerabilities":[{"package":{"ecosystem":"pip","name":"pkg"},"vulnerable_version_range":"`+
				strings.ReplaceAll(written, "\r\n", `\r\n`)+`"}]}]`)
		}}
		installed := append(one("pkg"), Installed{Project: directory, Ecosystem: "python", Name: "own", Version: "1.0.0"})
		saved := Fetch(context.Background(), options(s), installed, []Gap{{directory, "python", InventoryPartial}})
		roundTrip(t, saved)
		if got := saved.Repositories[0].Advisories[0].Entries[0].Range; got != want {
			t.Errorf("%q is saved as %q, want %q", written, got, want)
		}
	}
	for _, project := range []string{"/Users/someone/app", "../app", ""} {
		data, _ := Saved{Schema: Schema, Packages: []Package{}, Repositories: []Repository{}, NotPublic: []Private{}, Gaps: []Gap{{project, "npm", ProjectNotAudited}}}.Encode()
		if _, err := Load(data); err == nil {
			t.Errorf("project %q is accepted", project)
		}
	}
}
