package publisher

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/cachedir"
)

// A full document that the run holds gives the same result as npm's short document of the latest
// release, without a request for it, and leaves the same cache entry with the time of the document.
func TestNPMHeldDocument(t *testing.T) {
	for _, tc := range []struct{ name, field string }{
		{"object", `{"type":"git","url":"git+https://github.com/a/pkg.git"}`},
		{"short form", `"github:a/pkg"`},
		{"elsewhere", `"gitlab:a/pkg"`},
		{"another type", `7`},
		{"none", ``},
	} {
		check := func(held bool) (Saved, cachedir.Entry, int) {
			lookups := 0
			s := &stub{reply: func(req *http.Request) *http.Response {
				if req.URL.Host != "registry.npmjs.org" {
					return reply(200, "[]")
				}
				lookups++
				if tc.field == "" {
					return reply(200, `{"name":"pkg"}`)
				}
				return reply(200, `{"name":"pkg","repository":`+tc.field+`}`)
			}}
			store, err := cachedir.Open(t.TempDir(), func() time.Time { return started }, map[string]time.Duration{cachedir.Repository: 48 * time.Hour})
			if err != nil {
				t.Fatal(err)
			}
			o := options(s)
			o.Store = store
			o.NPM = func(name string) (json.RawMessage, time.Time, bool) {
				if name != "pkg" {
					t.Errorf("asked for %s", name)
				}
				return json.RawMessage(tc.field), started.Add(-time.Hour), held
			}
			installed := []Installed{{Ecosystem: "npm", Name: "pkg", Version: "1.0.0", Public: true}}
			saved := Fetch(context.Background(), o, installed, nil)
			e, _ := store.Get(cachedir.Repository, "repositories/"+cachedir.Key(npmRegistry, "pkg")+".json", "pkg", npmRegistry, nil)
			return saved, e, lookups
		}
		asked, askedEntry, one := check(false)
		held, heldEntry, none := check(true)
		if one != 1 || none != 0 {
			t.Errorf("%s: %d requests without the document, %d with it", tc.name, one, none)
		}
		if !reflect.DeepEqual(asked, held) || string(askedEntry.Body) != string(heldEntry.Body) || len(heldEntry.Body) == 0 {
			t.Errorf("%s: %+v and %+v, cached %s and %s", tc.name, asked, held, askedEntry.Body, heldEntry.Body)
		}
		if !heldEntry.FetchedAt.Equal(started.Add(-time.Hour)) {
			t.Errorf("%s: the entry is of %s", tc.name, heldEntry.FetchedAt)
		}
	}
}

// Documents that the run holds are read after npm's limit too, and an offline run reads saved
// addresses only.
func TestNPMHeldAfterLimit(t *testing.T) {
	s := &stub{reply: func(req *http.Request) *http.Response {
		if req.URL.Host == "registry.npmjs.org" {
			return reply(429, "", "Retry-After", "358")
		}
		return reply(200, "[]")
	}}
	o := options(s)
	o.NPM = func(name string) (json.RawMessage, time.Time, bool) {
		return json.RawMessage(`"a/` + name + `"`), started, strings.HasPrefix(name, "held")
	}
	var installed []Installed
	for _, name := range []string{"a", "b", "held-1", "held-2"} {
		installed = append(installed, Installed{Ecosystem: "npm", Name: name, Version: "1.0.0", Public: true})
	}
	states := func() (got []string) {
		for _, p := range Fetch(context.Background(), o, installed, nil).Packages {
			got = append(got, p.State)
		}
		return got
	}
	if got := states(); !reflect.DeepEqual(got, []string{RateLimited, RateLimited, Checked, Checked}) {
		t.Errorf("%v", got)
	}
	o.Offline = true
	if got := states(); !reflect.DeepEqual(got, []string{Offline, Offline, Offline, Offline}) {
		t.Errorf("offline: %v", got)
	}
}
