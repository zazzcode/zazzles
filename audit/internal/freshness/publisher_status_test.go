package freshness

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// TestReadPublisherStatus: an answer that cannot be read is unknown, a document that the
// evaluation read is not requested again, and saved text is safe and survives a replay.
func TestReadPublisherStatus(t *testing.T) {
	bodies := map[string]string{
		"a/plain":   `{"packages":{"a/plain":[{"name":"a/plain","version":"1.0.0"}]}}`,
		"a/marked":  `{"packages":{"a/marked":[{"name":"a/marked","version":"1.0.0","abandoned":true}]}}`,
		"a/hostile": `{"packages":{"a/hostile":[{"abandoned":"<script>\u202e\n /Users/example/x ` + strings.Repeat("y", 300) + `"}]}}`,
		"a/odd":     `{"packages":{"a/odd":[{"abandoned":{"x":1}}]}}`,
		"a/empty":   `{"packages":{"a/empty":[]}}`,
		"a/broken":  `{"packages":`,
	}
	var requests atomic.Int64
	client := NewCandidateClient(time.Now(), false, stubTransport(func(r *http.Request) (*http.Response, error) {
		requests.Add(1)
		body, ok := bodies[strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/p2/"), ".json")]
		if !ok {
			return nil, errors.New("connection lost")
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
	}))
	client.RegistryPackage(context.Background(), "composer", "a/marked", true)
	names := []string{"a/broken", "a/empty", "a/hostile", "a/lost", "a/marked", "a/odd", "a/plain", "not a package"}
	client.ReadPublisherStatus(context.Background(), names)
	client.ReadPublisherStatus(context.Background(), names)
	if got := requests.Load(); got != 7 {
		t.Errorf("%d requests, want one for each of 7 packages", got)
	}
	got := client.Snapshot().PublisherStatus
	if len(got) != 7 || got["a/plain"] != (PublisherStatus{}) || got["a/marked"] != (PublisherStatus{Abandoned: true}) {
		t.Errorf("statuses: %+v", got)
	}
	for _, name := range []string{"a/broken", "a/empty", "a/lost", "a/odd"} {
		if got[name] != (PublisherStatus{Reason: "metadata_unavailable"}) {
			t.Errorf("%s: %+v, want unknown", name, got[name])
		}
	}
	if r := got["a/hostile"].Replacement; !strings.HasPrefix(r, "<script> [local path]") || len(r) > 200 {
		t.Errorf("replacement %q", r)
	}
	data, err := EncodeCandidateSnapshot(client.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := DecodeCandidateSnapshot(data); err != nil {
		t.Errorf("the saved answers cannot be replayed: %v", err)
	}
	limited := NewCandidateClient(time.Now(), false, stubTransport(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(bodies["a/plain"]))}, nil
	}))
	limited.limits.lookups = 1
	limited.ReadPublisherStatus(context.Background(), []string{"a/plain", "b/next"})
	if got := limited.Snapshot().PublisherStatus; got["a/plain"].Reason != "" || got["b/next"].Reason != "metadata_limit" {
		t.Errorf("with one lookup left: %+v", got)
	}
}

// A registry that does not answer holds the run only for the time bound; what is left is unknown.
func TestReadPublisherStatusTimeBound(t *testing.T) {
	saved := publisherStatusTime
	publisherStatusTime = 20 * time.Millisecond
	t.Cleanup(func() { publisherStatusTime = saved })
	c := NewCandidateClient(time.Now(), false, stubTransport(func(r *http.Request) (*http.Response, error) {
		<-r.Context().Done()
		return nil, r.Context().Err()
	}))
	var names []string
	for i := range 12 {
		names = append(names, fmt.Sprintf("vendor/package-%d", i))
	}
	start := time.Now()
	c.ReadPublisherStatus(context.Background(), names)
	if spent := time.Since(start); spent > 5*time.Second {
		t.Errorf("the requests took %s", spent)
	}
	for _, name := range names {
		if got := c.Snapshot().PublisherStatus[name]; got.Reason != "metadata_timeout" {
			t.Errorf("%s: %+v", name, got)
		}
	}
}
