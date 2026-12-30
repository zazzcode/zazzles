package publisher

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/cachedir"
)

const (
	depsPackage = "/v3/systems/npm/packages/@a%2Fpkg"
	npmLatest   = "/@a%2Fpkg/latest"
)

// depsReply answers as deps.dev for @a/pkg: 2.0.0 is the newest version and names a/pkg, and 1.0.0,
// the installed one, names the project that the package has left.
func depsReply(req *http.Request) *http.Response {
	version := func(v string, newest bool) string {
		return fmt.Sprintf(`{"versionKey":{"system":"NPM","name":"@a/pkg","version":%q},"isDefault":%t`, v, newest)
	}
	links := func(repository string) string {
		return `,"links":[{"label":"HOMEPAGE","url":"https://github.com/a/home"},{"label":"SOURCE_REPO","url":"git+https://github.com/` + repository + `.git"}]}`
	}
	switch req.URL.EscapedPath() {
	case depsPackage:
		return reply(200, `{"versions":[`+version("1.0.0", false)+`},`+version("2.0.0", true)+`},`+version("3.0.0-rc.1", false)+`}]}`)
	case depsPackage + "/versions/2.0.0":
		return reply(200, version("2.0.0", true)+links("a/pkg"))
	case depsPackage + "/versions/1.0.0":
		return reply(200, version("1.0.0", false)+links("a/old"))
	}
	return reply(404, "package not found")
}

func npmReply(req *http.Request) *http.Response {
	if req.URL.EscapedPath() == npmLatest {
		return reply(200, `{"name":"@a/pkg","repository":"github:a/pkg"}`)
	}
	return reply(404, "")
}

var scoped = []Installed{{Ecosystem: "npm", Name: "@a/pkg", Version: "1.0.0", Public: true}}

// The address of deps.dev is the one that npm gives, it is saved, and the installed version is
// neither sent nor used.
func TestDepsDev(t *testing.T) {
	results := map[bool]Saved{}
	for _, known := range []bool{true, false} {
		store, err := cachedir.Open(t.TempDir(), func() time.Time { return started }, map[string]time.Duration{cachedir.Repository: time.Hour})
		if err != nil {
			t.Fatal(err)
		}
		s := &stub{reply: func(req *http.Request) *http.Response {
			switch {
			case req.URL.Host == depsHost && req.Header.Get("Authorization") != "":
				t.Error("deps.dev got the token")
			case req.URL.Host == depsHost && known:
				return depsReply(req)
			case req.URL.Host == npmHost:
				return npmReply(req)
			case req.URL.Host == githubHost:
				return reply(200, "[]")
			}
			return reply(404, "")
		}}
		o := options(s)
		o.Store, o.Token = store, "secret-token"
		results[known] = Fetch(context.Background(), o, scoped, nil)
		var paths []string
		for _, req := range s.requests {
			if req.URL.Host != githubHost {
				paths = append(paths, req.URL.EscapedPath())
			}
		}
		want, from := []string{depsPackage, depsPackage + "/versions/2.0.0"}, depsDev
		if !known {
			want, from = []string{depsPackage, npmLatest}, ""
		}
		if !slices.Equal(paths, want) {
			t.Errorf("known %t: asked %v, want %v", known, paths, want)
		}
		e, _ := store.Get(cachedir.Repository, "repositories/"+cachedir.Key(npmRegistry, "@a/pkg")+".json", "@a/pkg", npmRegistry, nil)
		var saved npmStated
		if err := json.Unmarshal(e.Body, &saved); err != nil || saved != (npmStated{Repository: "a/pkg", From: from}) {
			t.Errorf("known %t: saved %s, %v", known, e.Body, err)
		}
		// The next run, live or offline, asks nobody for the address.
		for _, offline := range []bool{false, true} {
			s.requests, o.Offline = nil, offline
			again := Fetch(context.Background(), o, scoped, nil)
			if len(again.Packages[0].Repositories) != 1 || slices.ContainsFunc(s.requests, func(req *http.Request) bool { return offline || req.URL.Host != githubHost }) {
				t.Errorf("known %t, offline %t: %+v after %d requests", known, offline, again.Packages, len(s.requests))
			}
		}
	}
	a, _ := json.Marshal(results[true])
	b, _ := json.Marshal(results[false])
	if string(a) != string(b) || results[true].Packages[0].Repositories[0] != "a/pkg" {
		t.Errorf("deps.dev: %s\nnpm: %s", a, b)
	}
}

// Whatever deps.dev does not answer, npm is asked, once, and only npm says that there is no repository.
func TestDepsDevFallback(t *testing.T) {
	at := func(path string, status int, body string, header ...string) func(*http.Request) *http.Response {
		return func(req *http.Request) *http.Response {
			if req.URL.EscapedPath() == path {
				return reply(status, body, header...)
			}
			return depsReply(req)
		}
	}
	newest := depsPackage + "/versions/2.0.0"
	links := func(links string) func(*http.Request) *http.Response {
		return at(newest, 200, `{"versionKey":{"system":"NPM","name":"@a/pkg","version":"2.0.0"},"links":[`+links+`]}`)
	}
	for _, tc := range []struct {
		name  string
		deps  func(*http.Request) *http.Response
		asked int
	}{
		{"unknown package", at(depsPackage, 404, "package not found"), 1},
		{"unknown version", at(newest, 404, "version not found"), 2},
		{"no versions", at(depsPackage, 200, `{"versions":[]}`), 1},
		{"no default version", at(depsPackage, 200, `{"versions":[{"versionKey":{"system":"NPM","name":"@a/pkg","version":"1.0.0"}}]}`), 1},
		{"another package", at(depsPackage, 200, `{"versions":[{"versionKey":{"system":"NPM","name":"b","version":"2.0.0"},"isDefault":true}]}`), 1},
		{"another version", at(newest, 200, `{"versionKey":{"system":"NPM","name":"@a/pkg","version":"1.0.0"},"links":[{"label":"SOURCE_REPO","url":"https://github.com/a/old"}]}`), 2},
		{"no links", links(""), 2},
		{"no source link", links(`{"label":"HOMEPAGE","url":"https://github.com/a/home"}`), 2},
		{"not on GitHub", links(`{"label":"SOURCE_REPO","url":"https://gitlab.com/a/pkg"}`), 2},
		{"not an address", links(`{"label":"SOURCE_REPO","url":"a/../b"}`), 2},
		{"limit", at(depsPackage, 429, "", "Retry-After", "60"), 1},
		{"limit at the version", at(newest, 429, ""), 2},
		{"server error", at(depsPackage, 500, ""), 1},
		{"refused", at(depsPackage, 403, ""), 1},
		{"redirect", at(depsPackage, 302, "", "Location", "https://other.example.invalid/"), 1},
		{"not JSON", at(depsPackage, 200, "<html>"), 1},
		{"too large", at(depsPackage, 200, strings.Repeat(" ", maxBody+1)), 1},
	} {
		for _, stated := range []bool{true, false} {
			w := &world{deps: tc.deps, refuse: func(_ *world, req *http.Request) *http.Response {
				if req.URL.Host != npmHost {
					return nil
				} else if stated {
					return npmReply(req)
				}
				return reply(200, `{"name":"@a/pkg"}`)
			}}
			saved := w.check(t, scoped)
			state := Checked
			if !stated {
				state = NoRepository
			}
			if p := saved.Packages[0]; p.State != state || len(w.waits) != 0 || saved.RetryAfter != 0 || w.asked[depsHost] != tc.asked || w.asked[npmHost] != 1 {
				t.Errorf("%s, npm names one %t: %+v, waits %v, asked %v", tc.name, stated, p, w.waits, w.asked)
			}
		}
	}
}

// deps.dev is asked no more after its limit or its part of the time, and npm answers for the rest.
// The limit of npm does not stop deps.dev, and after a wait only npm is asked again.
func TestDepsDevLimits(t *testing.T) {
	known := func(req *http.Request) *http.Response {
		name, version, _ := strings.Cut(strings.TrimPrefix(req.URL.Path, "/v3/systems/npm/packages/"), "/versions/")
		key := fmt.Sprintf(`{"versionKey":{"system":"NPM","name":%q,"version":"2.0.0"},"isDefault":true`, name)
		if version == "" {
			return reply(200, `{"versions":[`+key+`}]}`)
		}
		return reply(200, key+`,"links":[{"label":"SOURCE_REPO","url":"https://github.com/own/`+name+`"}]}`)
	}
	t.Run("limit of deps.dev", func(t *testing.T) {
		w := &world{deps: known, refuse: limitAfter(depsHost, 100, time.Minute)}
		saved := w.check(t, npmPackages(200))
		if saved.State(false) != "done" || len(w.waits) != 0 || w.asked[depsHost] > 100+workers || w.asked[npmHost] < 150 || w.asked[npmHost] > 160 {
			t.Errorf("%s, waits %v, asked %v", saved.State(false), w.waits, w.asked)
		}
	})
	t.Run("slow deps.dev", func(t *testing.T) {
		w := &world{deps: known, refuse: func(w *world, req *http.Request) *http.Response {
			if req.URL.Host == depsHost {
				w.now = w.now.Add(time.Second)
			}
			return nil
		}}
		saved := w.check(t, npmPackages(200))
		if saved.State(false) != "done" || w.now.Sub(started) > depsBudget+workers*time.Second || w.asked[npmHost] < 150 {
			t.Errorf("%s after %s, asked %v", saved.State(false), w.now.Sub(started), w.asked)
		}
	})
	t.Run("limit of npm", func(t *testing.T) {
		w := &world{refuse: limitAfter(npmHost, 0, time.Minute), deps: func(req *http.Request) *http.Response {
			if strings.HasSuffix(req.URL.Path, "/p0000") || strings.HasSuffix(req.URL.Path, "/p0001") {
				return reply(404, "")
			}
			return known(req)
		}}
		saved := w.check(t, npmPackages(100))
		// 98 packages with two requests, two with one, and none after the wait.
		if saved.State(false) != "done" || len(w.waits) != 1 || w.asked[depsHost] != 198 || w.answered["https://"+npmHost+"/p0000/latest"] != 1 {
			t.Errorf("%s, waits %v, asked %v", saved.State(false), w.waits, w.asked)
		}
	})
}

// Names that are not proven public, packages of other ecosystems and offline runs send deps.dev
// nothing, and a document that the run holds takes the place of the question.
func TestDepsDevNotAsked(t *testing.T) {
	held := func(string) (json.RawMessage, time.Time, bool) {
		return json.RawMessage(`"github:a/pkg"`), started, true
	}
	for _, tc := range []struct {
		name      string
		installed Installed
		offline   bool
		held      func(string) (json.RawMessage, time.Time, bool)
	}{
		{"not public", Installed{Ecosystem: "npm", Name: "@a/pkg", Version: "1.0.0"}, false, nil},
		{"PHP", Installed{Ecosystem: "php", Name: "a/pkg", Version: "1.0.0", Public: true, Addresses: []string{"https://github.com/a/pkg"}}, false, nil},
		{"Python", Installed{Ecosystem: "python", Name: "pkg", Version: "1.0.0", Public: true}, false, nil},
		{"offline", scoped[0], true, nil},
		{"held document", scoped[0], false, held},
	} {
		s := &stub{reply: func(req *http.Request) *http.Response {
			if req.URL.Host != githubHost {
				t.Errorf("%s: asked %s", tc.name, req.URL)
			}
			return reply(200, "[]")
		}}
		o := options(s)
		o.Offline, o.NPM = tc.offline, tc.held
		o.PyPI = func(context.Context, string) ([]string, string, string) {
			return []string{"https://github.com/a/pkg"}, "", ""
		}
		Fetch(context.Background(), o, []Installed{tc.installed}, nil)
	}
}

// A document that the run holds is newer than a saved address, so a package that has moved is asked for
// at its new repository, now and in the next run.
func TestHeldDocumentBeforeSavedAddress(t *testing.T) {
	store, err := cachedir.Open(t.TempDir(), func() time.Time { return started }, map[string]time.Duration{cachedir.Repository: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	for i, run := range []struct{ document, want string }{{"", "a/pkg"}, {`"github:a/moved"`, "a/moved"}, {"", "a/moved"}} {
		s := &stub{reply: func(req *http.Request) *http.Response {
			switch req.URL.Host {
			case depsHost:
				return depsReply(req)
			case githubHost:
				return reply(200, "[]")
			}
			return reply(404, "")
		}}
		o := options(s)
		o.Store = store
		o.NPM = func(string) (json.RawMessage, time.Time, bool) {
			return json.RawMessage(run.document), started, run.document != ""
		}
		got := Fetch(context.Background(), o, scoped, nil).Packages
		if len(got) != 1 || got[0].State != Checked || !slices.Equal(got[0].Repositories, []string{run.want}) {
			t.Errorf("run %d: %+v, want %s", i+1, got, run.want)
		}
	}
}
