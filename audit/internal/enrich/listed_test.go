package enrich

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// A record from a package's list gives the same findings and the same cache entry as the answer by
// number, without that request. What no list holds, or holds in a form that does not read as the
// advisory asked for, is looked up by its number. An offline run looks only for saved answers.
func TestOSVRecordFromList(t *testing.T) {
	const id, other = "GHSA-2222-2222-2222", "GHSA-3333-3333-3333"
	record := func(id string) string {
		return `{"id":"` + id + `","aliases":["CVE-2026-0001"],"summary":"s","severity":[{"type":"CVSS_V3","score":"CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H"}],
			"affected":[{"package":{"name":"pkg","ecosystem":"npm"},"ranges":[{"type":"SEMVER","events":[{"introduced":"0"},{"fixed":"1.0.1"}]}]}]}`
	}
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	run := func(lists map[string]string, offline bool) (f model.Findings, asked []string, saved time.Time) {
		client := NewClient("test", "", roundTripFunc(func(req *http.Request) (*http.Response, error) {
			id := req.URL.Path[strings.LastIndex(req.URL.Path, "/")+1:]
			asked = append(asked, id)
			return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(record(id)))}, nil
		}), clock, nil)
		store := openTestStore(t, t.TempDir(), clock, 24*time.Hour)
		f = model.Findings{Projects: []model.Project{{Dir: ".", Ecosystem: "npm", Libraries: []model.Library{{Name: "pkg", Version: "1.0.0",
			Advisories: []model.Advisory{{IDs: []string{id}}, {IDs: []string{other}}}}}}}}
		cache := NewCache(store, clock, client, CacheOptions{Offline: offline, Workers: 1, OSVRecord: func(id string) (json.RawMessage, time.Time, bool) {
			body, held := lists[id]
			return json.RawMessage(body), now.Add(-time.Hour), held
		}})
		Apply(context.Background(), &f, cache, []Source{OSV})
		if e, ok := cache.entry(OSV, id); ok {
			saved = e.FetchedAt
		}
		return f, asked, saved
	}
	byNumber, asked, saved := run(nil, false)
	if !reflect.DeepEqual(asked, []string{id, other}) || !saved.Equal(now) {
		t.Fatalf("by number: %v, saved %s", asked, saved)
	}
	for name, tc := range map[string]struct {
		lists map[string]string
		asked []string
		saved time.Time
	}{
		"one in a list":          {map[string]string{id: record(id)}, []string{other}, now.Add(-time.Hour)},
		"both in lists":          {map[string]string{id: record(id), other: record(other)}, nil, now.Add(-time.Hour)},
		"another record":         {map[string]string{id: record("GHSA-4444-4444-4444"), other: record(other)}, []string{id}, now},
		"a record without an ID": {map[string]string{id: `{}`, other: record(other)}, []string{id}, now},
	} {
		got, asked, saved := run(tc.lists, false)
		if !reflect.DeepEqual(asked, tc.asked) || !saved.Equal(tc.saved) {
			t.Errorf("%s: asked for %v, saved %s", name, asked, saved)
		}
		if !reflect.DeepEqual(got, byNumber) {
			t.Errorf("%s: other findings\n%+v\n%+v", name, got, byNumber)
		}
	}
	if _, asked, saved := run(map[string]string{id: record(id)}, true); len(asked) != 0 || !saved.IsZero() {
		t.Errorf("offline: asked for %v, saved %s", asked, saved)
	}
}
