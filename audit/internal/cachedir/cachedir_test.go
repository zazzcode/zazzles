package cachedir

import (
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestResolveOrder(t *testing.T) {
	env := func(value string) func(string) string { return func(string) string { return value } }
	user := func() (string, error) { return "/home/cache", nil }
	for _, tc := range []struct {
		flag, env, dir, kind string
	}{
		{"/flag", "/env", "/flag", KindFlag},
		{"", "/env", "/env", KindEnv},
		{"", "", filepath.Join("/home/cache", "zazzles", "audit"), KindUser},
	} {
		dir, kind, err := Resolve(tc.flag, env(tc.env), user)
		if err != nil || dir != tc.dir || kind != tc.kind || Kind(tc.flag, env(tc.env)) != tc.kind {
			t.Errorf("Resolve(%q, %q) = %q %q %v", tc.flag, tc.env, dir, kind, err)
		}
	}
	if _, kind, err := Resolve("", env(""), func() (string, error) { return "", errors.New("no home") }); err == nil || kind != KindUser {
		t.Fatal("missing user cache directory was not reported")
	}
}

func TestOriginRejectsUserInformation(t *testing.T) {
	if got := Origin("https://registry.npmjs.org/a%2Fb"); got != "https://registry.npmjs.org" {
		t.Fatal(got)
	}
	if got := Origin("https://user:secret@registry.npmjs.org/x"); got != "" {
		t.Fatal(got)
	}
}

func TestDisabledStoreWritesNothing(t *testing.T) {
	s := Disabled(time.Now, map[string]time.Duration{OSV: time.Hour})
	s.Put("advisories/osv/x.json", Entry{Source: OSV, Request: "x", Origin: "https://api.osv.dev", FetchedAt: time.Now(), Status: 404})
	if _, ok := s.Get(OSV, "advisories/osv/x.json", "x", "https://api.osv.dev", nil); ok || s.Enabled() {
		t.Fatal("disabled store kept an entry")
	}
	s.Request(OSV)
	if stats := s.Stats([]string{OSV}); len(stats) != 1 || stats[0].Requests != 1 || stats[0].Limit != time.Hour {
		t.Fatalf("stats %+v", stats)
	}
}
