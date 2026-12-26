package maven

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type answer struct {
	status     int
	body       io.Reader
	retryAfter string
}

// scripted returns a registry that gets these answers, one for each request, and records the
// waits instead of sleeping.
func scripted(t *testing.T, answers ...answer) (h *HTTPRegistry, sent *int, waits *[]time.Duration) {
	t.Helper()
	sent, waits = new(int), new([]time.Duration)
	h = NewHTTPRegistry("test", transport(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodGet || r.URL.String() != Central+"g/a/1%201/a.pom" || r.Header.Get("User-Agent") != "test" {
			t.Errorf("request %s %s %v", r.Method, r.URL, r.Header)
		}
		a := answers[min(*sent, len(answers)-1)]
		*sent++
		if a.status == 0 {
			return nil, io.ErrUnexpectedEOF
		}
		if a.body == nil {
			a.body = strings.NewReader("text")
		}
		return &http.Response{StatusCode: a.status, Body: io.NopCloser(a.body), Header: http.Header{"Retry-After": {a.retryAfter}, "Location": {"https://elsewhere.test/"}}}, nil
	}))
	h.sleep = func(_ context.Context, wait time.Duration) error { *waits = append(*waits, wait); return nil }
	h.now = func() time.Time { return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC) }
	return h, sent, waits
}

func TestHTTPRegistry(t *testing.T) {
	zeros := func(size int64) io.Reader { return io.LimitReader(zeroReader{}, size) }
	second := time.Second
	for _, c := range []struct {
		name    string
		answers []answer
		sent    int
		waits   []time.Duration
		found   bool
		err     string
	}{
		{"held", []answer{{status: 200}}, 1, nil, true, ""},
		{"not found", []answer{{status: 404}}, 1, nil, false, ""},
		{"503 and then the document", []answer{{status: 503}, {status: 200}}, 2, []time.Duration{2 * second}, true, ""},
		{"429 with a wait", []answer{{status: 429, retryAfter: "7"}, {status: 200}}, 2, []time.Duration{7 * second}, true, ""},
		{"429 with a date", []answer{{status: 429, retryAfter: "Thu, 01 Jan 2026 00:00:09 GMT"}, {status: 404}}, 2, []time.Duration{9 * second}, false, ""},
		{"a broken connection", []answer{{}, {status: 200}}, 2, []time.Duration{2 * second}, true, ""},
		{"four failures", []answer{{status: 500}}, 4, []time.Duration{2 * second, 4 * second, 8 * second}, false, "HTTP 500"},
		{"403", []answer{{status: 403}}, 1, nil, false, "HTTP 403"},
		{"a redirect is not followed", []answer{{status: 301}}, 1, nil, false, "HTTP 301"},
		{"at the size limit", []answer{{status: 200, body: zeros(maxDocumentSize)}}, 1, nil, true, ""},
		{"over the size limit", []answer{{status: 200, body: zeros(maxDocumentSize + 1)}}, 1, nil, false, "larger than 8 MiB"},
	} {
		t.Run(c.name, func(t *testing.T) {
			h, sent, waits := scripted(t, c.answers...)
			data, found, err := h.Document(context.Background(), "g/a/1 1/a.pom")
			if (err == nil) != (c.err == "") || err != nil && !strings.Contains(err.Error(), c.err) {
				t.Fatalf("error %v, want %q", err, c.err)
			}
			if found != c.found || found && len(data) == 0 || *sent != c.sent || !slices.Equal(*waits, c.waits) {
				t.Errorf("found %v, %d bytes, %d requests, waits %v", found, len(data), *sent, *waits)
			}
			if err != nil {
				return
			}
			if _, again, err := h.Document(context.Background(), "g/a/1 1/a.pom"); err != nil || again != found || *sent != c.sent {
				t.Errorf("the second question: %v, %v, %d requests", again, err, *sent)
			}
		})
	}
	t.Run("the context ends during a wait", func(t *testing.T) {
		h, sent, _ := scripted(t, answer{status: 503})
		h.sleep = pause
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if _, _, err := h.Document(ctx, "g/a/1 1/a.pom"); !errors.Is(err, context.Canceled) || *sent > 1 {
			t.Errorf("%v after %d requests", err, *sent)
		}
	})
}

type zeroReader struct{}

func (zeroReader) Read(p []byte) (int, error) { return len(p), nil }

func TestSavedRegistry(t *testing.T) {
	if _, err := ReadSavedRegistry(bytes.NewReader([]byte("{}"))); err == nil {
		t.Error("a file that is not a gzip was read")
	}
	text := "x"
	saved := SavedRegistry{"held": &text, "absent": nil}
	if data, found, err := saved.Document(context.Background(), "held"); string(data) != "x" || !found || err != nil {
		t.Error("the held document", found, err)
	}
	if _, found, err := saved.Document(context.Background(), "absent"); found || err != nil {
		t.Error("the absent document", found, err)
	}
	if _, _, err := saved.Document(context.Background(), "other"); err == nil {
		t.Error("a document that was never saved looks like an answer")
	}
}

// The text of a network error goes into a report. It names no address of the machine.
func TestNetworkErrorNamesNoAddress(t *testing.T) {
	address := &net.TCPAddr{IP: net.IPv4(192, 168, 7, 9), Port: 53}
	for want, err := range map[string]error{
		"the name of the server was not found: no such host": &net.OpError{Op: "dial", Net: "tcp", Err: &net.DNSError{Err: "no such host", Name: "x", Server: address.String()}},
		"connection reset by peer":                           &net.OpError{Op: "read", Net: "tcp", Source: address, Addr: address, Err: syscall.ECONNRESET},
		"unexpected EOF":                                     io.ErrUnexpectedEOF,
	} {
		if got := cause(&url.Error{Op: "Get", URL: Central, Err: err}); got.Error() != want {
			t.Errorf("%v, want %s", got, want)
		}
	}
}
