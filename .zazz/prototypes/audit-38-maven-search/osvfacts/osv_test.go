package osvfacts

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"example.test/resolver/mavenplan"
)

var _ interface {
	mavenplan.AdvisoryFacts
	mavenplan.AdvisoryBatch
} = (*Client)(nil)

// osv is a stand-in for the host. ids and records are its content; answer, when set, comes first.
type osv struct {
	ids     map[string]string // name@version to the IDs
	records map[string]string // an ID to the rest of its record
	answer  func(n int, path string, body string) (status int, header, text string)
	sent    []string // path and body
	agents  []string
}

func (o *osv) RoundTrip(r *http.Request) (*http.Response, error) {
	data, _ := io.ReadAll(r.Body)
	o.sent, o.agents = append(o.sent, r.URL.Path+" "+string(data)), append(o.agents, r.Header.Get("User-Agent"))
	if r.Method != http.MethodPost || r.URL.Scheme+"://"+r.URL.Host != "https://api.osv.dev" || r.URL.RawQuery != "" {
		return nil, fmt.Errorf("%s %s", r.Method, r.URL)
	}
	status, header, text := 0, "", ""
	if o.answer != nil {
		status, header, text = o.answer(len(o.sent), r.URL.Path, string(data))
	}
	if status == 0 {
		status, text = http.StatusOK, o.reply(r.URL.Path, data)
	}
	response := &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(text)), Request: r}
	if name, value, ok := strings.Cut(header, ": "); ok {
		response.Header.Set(name, value)
	}
	return response, nil
}

func (o *osv) reply(path string, data []byte) string {
	vulns := func(q query, full bool) string {
		var list []string
		for id := range strings.FieldsSeq(o.ids[q.Package.Name+"@"+q.Version]) {
			rest := ""
			if full {
				rest = o.records[id]
			}
			list = append(list, fmt.Sprintf(`{"id":%q%s}`, id, rest))
		}
		if list == nil {
			return "{}"
		}
		return `{"vulns":[` + strings.Join(list, ",") + "]}"
	}
	if path == "/v1/query" {
		var q query
		_ = json.Unmarshal(data, &q)
		return vulns(q, true)
	}
	var batch struct{ Queries []query }
	_ = json.Unmarshal(data, &batch)
	var results []string
	for _, q := range batch.Queries {
		results = append(results, vulns(q, false))
	}
	return `{"results":[` + strings.Join(results, ",") + "]}"
}

func affecting(t *testing.T, c *Client, name, version, want string) {
	t.Helper()
	ids, known, err := c.Affecting(t.Context(), name, version)
	if err != nil || !known || strings.Join(ids, " ") != want {
		t.Errorf("%s@%s: %q known %v, error %v, want %q", name, version, ids, known, err, want)
	}
}

func TestAffecting(t *testing.T) {
	o := &osv{ids: map[string]string{"g:a@1.0": "GHSA-2 GHSA-1", "g:a@1.1": "GHSA-1", "g:b@1.0": "GHSA-3"}}
	c := New("agent", o)
	c.Prepare(t.Context(), map[string][]string{"g:b": {"1.0", "1.0"}, "g:a": {"1.1", "1.0", "1.2"}})
	want := `/v1/querybatch {"queries":[` +
		`{"package":{"name":"g:a","ecosystem":"Maven"},"version":"1.0"},{"package":{"name":"g:a","ecosystem":"Maven"},"version":"1.1"},` +
		`{"package":{"name":"g:a","ecosystem":"Maven"},"version":"1.2"},{"package":{"name":"g:b","ecosystem":"Maven"},"version":"1.0"}]}`
	if len(o.sent) != 1 || o.sent[0] != want || o.agents[0] != "agent" {
		t.Errorf("sent %q as %q", o.sent, o.agents)
	}
	affecting(t, c, "g:a", "1.0", "GHSA-1 GHSA-2")
	affecting(t, c, "g:a", "1.0", "GHSA-1 GHSA-2")
	affecting(t, c, "g:a", "1.1", "GHSA-1") // its record is known
	affecting(t, c, "g:a", "1.2", "")
	if len(o.sent) != 2 || o.sent[1] != `/v1/query {"package":{"name":"g:a","ecosystem":"Maven"},"version":"1.0"}` {
		t.Errorf("sent %q", o.sent)
	}
	affecting(t, c, "g:c", "1.0", "") // without Prepare
	if c.Requests() != 3 {
		t.Errorf("%d requests", c.Requests())
	}
}

func TestWithdrawnAndAliases(t *testing.T) {
	o := &osv{ids: map[string]string{
		"g:gone@1": "GHSA-w", "g:mixed@1": "GHSA-w GHSA-1", "g:twice@1": "GHSA-1 CVE-1 GHSA-2", "g:third@1": "GHSA-x GHSA-y", "g:quiet@1": "GHSA-q",
	}, records: map[string]string{
		"GHSA-w": `,"withdrawn":"2024-01-01T00:00:00Z"`, "GHSA-1": `,"aliases":["CVE-1"]`, "GHSA-2": `,"aliases":["CVE-2"]`,
		"GHSA-x": `,"aliases":["CVE-9"]`, "GHSA-y": `,"aliases":["CVE-9"]`,
	}}
	c := New("", o)
	affecting(t, c, "g:gone", "1", "")
	affecting(t, c, "g:mixed", "1", "GHSA-1")
	affecting(t, c, "g:twice", "1", "CVE-1 GHSA-2")
	affecting(t, c, "g:third", "1", "GHSA-x") // two records of one CVE that no record is named after

	// A record that the query does not give is one that holds.
	o.answer = func(_ int, path, _ string) (int, string, string) {
		if path == queryPath {
			return http.StatusOK, "", "{}"
		}
		return 0, "", ""
	}
	affecting(t, c, "g:quiet", "1", "GHSA-q")
}

func TestPages(t *testing.T) {
	o := &osv{}
	o.answer = func(_ int, path, body string) (int, string, string) {
		second := strings.Contains(body, `"page_token":"next"`)
		switch {
		case path == queryPath && !second:
			return 200, "", `{"vulns":[{"id":"A"}],"next_page_token":"next"}`
		case path == queryPath:
			return 200, "", `{"vulns":[{"id":"B","withdrawn":"2024-01-01T00:00:00Z"}]}`
		case !second:
			return 200, "", `{"results":[{"vulns":[{"id":"A"}],"next_page_token":"next"},{}]}`
		case strings.Contains(body, "g:b"):
			return 200, "", `{}` // only the open one is asked again
		}
		return 200, "", `{"results":[{"vulns":[{"id":"B"}]}]}`
	}
	c := New("", o)
	c.Prepare(t.Context(), map[string][]string{"g:a": {"1"}, "g:b": {"1"}})
	affecting(t, c, "g:a", "1", "A")
	affecting(t, c, "g:b", "1", "")

	o.answer = func(int, string, string) (int, string, string) {
		return 200, "", `{"results":[{"next_page_token":"next"}]}`
	}
	if _, known, err := c.Affecting(t.Context(), "g:c", "1"); known || err == nil {
		t.Errorf("endless pages: known %v, error %v", known, err)
	}
}

// What cannot be read is never "none".
func TestUnread(t *testing.T) {
	for title, c := range map[string]struct {
		status   int
		text     string
		requests int
	}{
		"not JSON":           {200, "<html>", 1},
		"fewer answers":      {200, `{"results":[]}`, 1},
		"another document":   {200, `{}`, 1},
		"no ID":              {200, `{"results":[{"vulns":[{}]}]}`, 1},
		"a redirect":         {302, "", 1},
		"refused":            {400, "", 1},
		"forbidden":          {403, "", 1},
		"too large":          {200, `{"results":[{}]}` + strings.Repeat(" ", maxAnswer), 1},
		"always unavailable": {503, "", attempts},
	} {
		t.Run(title, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				o := &osv{answer: func(int, string, string) (int, string, string) {
					return c.status, "Location: https://example.test/", c.text
				}}
				client := New("", o)
				for range 2 { // The second time from memory.
					if ids, known, err := client.Affecting(t.Context(), "g:a", "1"); known || err == nil || ids != nil {
						t.Errorf("%q known %v, error %v", ids, known, err)
					}
				}
				if len(o.sent) != c.requests {
					t.Errorf("%d requests", len(o.sent))
				}
			})
		})
	}
	t.Run("the records", func(t *testing.T) {
		o := &osv{ids: map[string]string{"g:a@1": "A"}, answer: func(_ int, path, _ string) (int, string, string) {
			if path == queryPath {
				return 403, "", ""
			}
			return 0, "", ""
		}}
		if _, known, err := New("", o).Affecting(t.Context(), "g:a", "1"); known || err == nil {
			t.Errorf("known %v, error %v", known, err)
		}
	})
}

func TestRetry(t *testing.T) {
	for header, want := range map[string]time.Duration{"": 2 * time.Second, "Retry-After: 7": 7 * time.Second, "Retry-After: 9000": maxWait,
		"Retry-After: Sat, 01 Jan 2000 00:00:11 GMT": 11 * time.Second, "Retry-After: Sun, 02 Jan 2000 00:00:00 GMT": maxWait} {
		for _, status := range []int{408, 429, 500, 503} {
			synctest.Test(t, func(t *testing.T) { // Its clock starts at 2000-01-01.
				o := &osv{ids: map[string]string{}, answer: func(n int, _, _ string) (int, string, string) {
					if n == 1 {
						return status, header, ""
					}
					return 0, "", ""
				}}
				start := time.Now()
				affecting(t, New("", o), "g:a", "1", "")
				if waited := time.Since(start); waited != want {
					t.Errorf("%d %q: waited %v", status, header, waited)
				}
			})
		}
	}
}

// One version that OSV does not take must not hide the others.
func TestOneRefusedVersion(t *testing.T) {
	o := &osv{ids: map[string]string{"g:a@3": "A"}, answer: func(_ int, _, body string) (int, string, string) {
		if strings.Contains(body, `"bad"`) {
			return 400, "", ""
		}
		return 0, "", ""
	}}
	c := New("", o)
	c.Prepare(t.Context(), map[string][]string{"g:a": {"1", "2", "3", "4", "bad"}})
	affecting(t, c, "g:a", "3", "A")
	affecting(t, c, "g:a", "4", "")
	if _, known, err := c.Affecting(t.Context(), "g:a", "bad"); known || err == nil {
		t.Errorf("known %v, error %v", known, err)
	}
}

func TestLargeBatchIsSplit(t *testing.T) {
	o := &osv{}
	var versions []string
	for i := range maxBatch + 1 {
		versions = append(versions, fmt.Sprint(i))
	}
	New("", o).Prepare(t.Context(), map[string][]string{"g:a": versions})
	if len(o.sent) != 2 || strings.Count(o.sent[0], `"version"`) != maxBatch {
		t.Errorf("%d requests", len(o.sent))
	}
}

// The end of the context is no answer: a later call asks again.
func TestCancelled(t *testing.T) {
	o := &osv{answer: func(n int, _, _ string) (int, string, string) {
		if n == 1 {
			return 503, "", ""
		}
		return 0, "", ""
	}}
	synctest.Test(t, func(t *testing.T) {
		c := New("", o)
		ctx, stop := context.WithTimeout(t.Context(), time.Second)
		defer stop()
		if _, known, err := c.Affecting(ctx, "g:a", "1"); known || !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("known %v, error %v", known, err)
		}
		affecting(t, c, "g:a", "1", "")
	})
}

// Nothing but names and versions leaves the machine.
func TestWhatIsSent(t *testing.T) {
	o := &osv{ids: map[string]string{"g:a@1": "A"}}
	affecting(t, New("", o), "g:a", "1", "A")
	for _, sent := range o.sent {
		_, body, _ := strings.Cut(sent, " ")
		var tree map[string]any
		if err := json.NewDecoder(bytes.NewReader([]byte(body))).Decode(&tree); err != nil {
			t.Fatal(err)
		}
		if queries, ok := tree["queries"].([]any); ok {
			tree = queries[0].(map[string]any)
		}
		if len(tree) != 2 || tree["version"] != "1" || !slices.Contains([]string{"g:a"}, tree["package"].(map[string]any)["name"].(string)) {
			t.Errorf("sent %s", sent)
		}
	}
}
