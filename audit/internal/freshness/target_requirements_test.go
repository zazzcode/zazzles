package freshness

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func TestReadTargetRequirements(t *testing.T) {
	when := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	// A wheel and an sdist, as most releases have.
	const urls = `"urls":[{"filename":"a-1.0-py3-none-any.whl"},{"filename":"a-1.0.tar.gz"}]`
	answer := func(body string) http.RoundTripper {
		return stubTransport(func(req *http.Request) (*http.Response, error) {
			if req.URL.String() != "https://pypi.org/pypi/a/1.0/json" {
				t.Errorf("request %s", req.URL)
			}
			status := 200
			if body == "" {
				status = 503
			}
			return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
		})
	}
	info := func(rest string) string { return `{"info":{"name":"A","version":"1.0"` + rest + `},` + urls + `}` }
	for name, tc := range map[string]struct{ body, reason string }{
		"stated":           {info(`,"requires_dist":["b>=2 ; extra == 'x'","b>=2 ; extra == 'x'","a.b"]`), ""},
		"stated as empty":  {info(`,"requires_dist":[]`), ""},
		"null":             {info(`,"requires_dist":null`), model.NeedsNotStated},
		"no list":          {info(``), model.NeedsNotStated},
		"unreadable entry": {info(`,"requires_dist":["b>=2","c @ https://example.com/c.whl"]`), model.NeedsUnreadable},
		"unreadable list":  {info(`,"requires_dist":"b"`), model.NeedsUnreadable},
		"another release":  {`{"info":{"name":"a","version":"1.1","requires_dist":[]}}`, "release_identity_unverified"},
		"no JSON":          {`<html>`, "metadata_unavailable"},
		"failed on PyPI":   {"", "metadata_unavailable"},
	} {
		c := NewCandidateClient(when, false, answer(tc.body))
		c.ReadTargetRequirements(t.Context(), "a", "1.0")
		got := c.Snapshot().TargetRequirements["a@1.0"]
		if got.Reason != tc.reason || (got.Requirements != nil) != (tc.reason == "") {
			t.Errorf("%s: %+v", name, got)
		}
		if name == "stated" && !slices.Equal(*got.Requirements, []string{"a.b", "b>=2 ; extra == 'x'"}) {
			t.Errorf("%s: %q", name, *got.Requirements)
		}
		data, err := EncodeCandidateSnapshot(c.Snapshot())
		if err != nil {
			t.Fatal(err)
		}
		saved, err := DecodeCandidateSnapshot(data)
		if err != nil || saved.TargetRequirements["a@1.0"].Reason != tc.reason {
			t.Errorf("%s: saved %+v, %v", name, saved.TargetRequirements, err)
		}
	}
	offline := NewCandidateClient(when, true, answer(""))
	offline.ReadTargetRequirements(t.Context(), "a", "1.0")
	if got := offline.Snapshot().TargetRequirements["a@1.0"]; got.Reason != "metadata_missing" {
		t.Errorf("offline: %+v", got)
	}
}

// The two limits hold for the whole run, and a target beyond one is unknown.
func TestTargetRequirementLimits(t *testing.T) {
	requests := 0
	c := NewCandidateClient(time.Now(), false, stubTransport(func(req *http.Request) (*http.Response, error) {
		requests++
		parts := strings.Split(req.URL.Path, "/")
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(fmt.Sprintf(`{"info":{"name":%q,"version":%q,"requires_dist":[]}}`, parts[2], parts[3])))}, nil
	}))
	lookups := c.limits.lookups
	for range 2 {
		for i := range TargetLookups + 1 {
			c.ReadTargetRequirements(t.Context(), "a", fmt.Sprintf("1.%d", i))
		}
	}
	got := c.Snapshot().TargetRequirements
	if requests != TargetLookups || c.limits.lookups != lookups || got["a@1.99"].Requirements == nil || got["a@1.100"].Reason != model.NeedsTargetLimit {
		t.Errorf("%d requests, last %+v", requests, got["a@1.100"])
	}

	defer func(d time.Duration) { targetTime = d }(targetTime)
	targetTime = 20 * time.Millisecond
	requests = 0
	slow := NewCandidateClient(time.Now(), false, stubTransport(func(req *http.Request) (*http.Response, error) {
		requests++
		<-req.Context().Done()
		return nil, context.Cause(req.Context())
	}))
	slow.ReadTargetRequirements(t.Context(), "a", "1.0")
	slow.ReadTargetRequirements(t.Context(), "a", "1.1")
	got = slow.Snapshot().TargetRequirements
	if requests != 1 || got["a@1.0"].Reason != model.NeedsTargetTime || got["a@1.1"].Reason != model.NeedsTargetTime {
		t.Errorf("%d requests, %+v", requests, got)
	}
}

func TestInvalidTargetRequirements(t *testing.T) {
	list := func(texts ...string) *[]string { return &texts }
	at := time.Now()
	for key, target := range map[string]TargetRequirements{
		"A@1.0": {Fetched: at, Requirements: list()}, "a": {Fetched: at, Requirements: list()}, "a@x": {Fetched: at, Requirements: list()},
		"a@1.0": {}, "a@1.1": {Reason: "other"}, "a@1.2": {Requirements: list()}, "a@1.3": {Fetched: at, Requirements: list("c", "b")},
		"a@1.4": {Fetched: at, Requirements: list("b @ https://example.com")}, "a@1.5": {Fetched: at, Requirements: list(), Reason: model.NeedsNotStated},
	} {
		if validTargetRequirements(key, target) {
			t.Errorf("%s: %+v is valid", key, target)
		}
	}
}
