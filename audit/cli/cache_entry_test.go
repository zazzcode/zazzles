package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/cachedir"
)

// TestCacheEntryNewerThanRunIsRefetched covers an entry another audit wrote after this run
// started, or one stamped by a skewed clock: replay inputs must never carry a time after the
// assessment instant, so the entry is a miss.
func TestCacheEntryNewerThanRunIsRefetched(t *testing.T) {
	parallel(t)
	setenv(t, "NVD_API_KEY", "test-capture-key")
	fakeTools(t, "pnpm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "pnpm/vuln-nextjs")
	cache := filepath.Join(dir, "cache")
	const origin, name = "https://registry.npmjs.org", "next"
	req, err := http.NewRequest(http.MethodGet, origin+"/"+name, nil)
	if err != nil {
		t.Fatal(err)
	}
	reply, err := genericPackument(req)
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(reply.Body)
	if err != nil {
		t.Fatal(err)
	}
	entry, err := json.Marshal(cachedir.Entry{Source: cachedir.Registry, Request: name, Origin: origin,
		FetchedAt: fixedTime.Add(time.Hour), Status: http.StatusOK, Body: body})
	if err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(cache, "v1", "packuments", cachedir.Key(origin, name)+".json"), entry)

	// The clock reads the assessment instant until the first advisory request, then two hours
	// later: the planted entry is newer than the run's fetch time but inside every age limit
	// when it is read.
	stubs := newAuditStubs(t)
	var later atomic.Bool
	stubs.advance = func(string) { later.Store(true) }
	env := stubs.env()
	env.Now = func() time.Time {
		if later.Load() {
			return fixedTime.Add(2 * time.Hour)
		}
		return fixedTime
	}
	out := filepath.Join(dir, "out")
	expect(t, 0, env, "run", "--target", target, "--out", out, "--cache-dir", cache, "--remediation-facts")
	refetched := false
	for _, u := range stubs.urls {
		refetched = refetched || u == "GET "+origin+"/"+name
	}
	if !refetched {
		t.Fatal("an entry stamped after the run's fetch time was used")
	}
	inputs, err := gunzipBytes(get(t, filepath.Join(out, filepath.FromSlash(candidateInputsPath))), candidateInputLimit)
	if err != nil || bytes.Contains(inputs, []byte(fixedTime.Add(time.Hour).Format(time.RFC3339))) {
		t.Fatal("replay inputs carry a time after the assessment")
	}
	replay := filepath.Join(dir, "replay")
	expect(t, 0, stubs.env(), "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay)
	for _, file := range []string{"findings.json", companionName} {
		if !bytes.Equal(get(t, filepath.Join(out, file)), get(t, filepath.Join(replay, file))) {
			t.Errorf("replay changed %s", file)
		}
	}
}
