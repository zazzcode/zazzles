package maven

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Central is the only registry that the HTTP registry reads.
const Central = "https://repo.maven.apache.org/maven2/"

// maxDocumentSize bounds one document of a registry or of the target.
const maxDocumentSize = 8 << 20

// Registry answers for one document below the registry root, for example
// "org/yaml/snakeyaml/1.33/snakeyaml-1.33.pom" or "org/yaml/snakeyaml/maven-metadata.xml".
// found is false only when the registry says that it does not hold the document. Everything else
// that goes wrong is an error, so a timeout never looks like a private package.
type Registry interface {
	Document(ctx context.Context, path string) (data []byte, found bool, err error)
}

var errNotSaved = errors.New("the document was not saved")

// SavedRegistry answers from documents that were read before. A nil text is a saved "not found".
type SavedRegistry map[string]*string

// ReadSavedRegistry reads saved documents: one gzip of a JSON object from path to text.
func ReadSavedRegistry(r io.Reader) (SavedRegistry, error) {
	unzipped, err := gzip.NewReader(r)
	if err != nil {
		return nil, err
	}
	defer unzipped.Close()
	var saved SavedRegistry
	if err := json.NewDecoder(unzipped).Decode(&saved); err != nil {
		return nil, err
	}
	return saved, nil
}

// Document implements Registry. A path that was never saved is an error and not "not found".
func (s SavedRegistry) Document(_ context.Context, path string) ([]byte, bool, error) {
	text, saved := s[path]
	switch {
	case !saved:
		return nil, false, errNotSaved
	case text == nil:
		return nil, false, nil
	}
	return []byte(*text), true, nil
}

const (
	requestTimeout  = 30 * time.Second
	requestAttempts = 4
)

// HTTPRegistry reads Maven Central. It reads each document once and keeps it in memory, so the
// files of one project share it. It is safe for concurrent use.
type HTTPRegistry struct {
	client    *http.Client
	userAgent string
	now       func() time.Time
	sleep     func(context.Context, time.Duration) error

	mu       sync.Mutex
	read     map[string]*[]byte   // nil for a document that Central does not hold
	modified map[string]time.Time // the Last-Modified time of those that have one
}

// NewHTTPRegistry creates the registry client. A nil transport is a direct connection without a
// proxy.
func NewHTTPRegistry(userAgent string, transport http.RoundTripper) *HTTPRegistry {
	if transport == nil {
		direct := http.DefaultTransport.(*http.Transport).Clone()
		direct.Proxy = nil
		transport = direct
	}
	return &HTTPRegistry{
		client: &http.Client{
			Transport: transport, Timeout: requestTimeout,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		userAgent: userAgent, now: time.Now, sleep: pause, read: map[string]*[]byte{}, modified: map[string]time.Time{},
	}
}

// Document implements Registry.
func (h *HTTPRegistry) Document(ctx context.Context, path string) ([]byte, bool, error) {
	h.mu.Lock()
	known, ok := h.read[path]
	h.mu.Unlock()
	if !ok {
		reply := h.request(ctx, path)
		if reply.err != nil {
			return nil, false, reply.err
		}
		if reply.found {
			known = &reply.data
		}
		h.mu.Lock()
		h.read[path] = known
		if !reply.modified.IsZero() {
			h.modified[path] = reply.modified
		}
		h.mu.Unlock()
	}
	if known == nil {
		return nil, false, nil
	}
	return *known, true, nil
}

// request sends up to four requests for one document.
func (h *HTTPRegistry) request(ctx context.Context, path string) reply {
	for attempt := 0; ; attempt++ {
		result := h.send(ctx, path)
		if !result.retry || attempt == requestAttempts-1 {
			return result
		}
		if err := h.sleep(ctx, retryDelay(result.retryAfter, h.now(), attempt)); err != nil {
			return reply{err: err}
		}
	}
}

type reply struct {
	data       []byte
	found      bool
	modified   time.Time // zero when the server gives none
	err        error
	retry      bool
	retryAfter string
}

func (h *HTTPRegistry) send(ctx context.Context, path string) reply {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, Central+escapePath(path), nil)
	if err != nil {
		return reply{err: err}
	}
	request.Header.Set("User-Agent", h.userAgent)
	response, err := h.client.Do(request)
	if err != nil {
		return reply{err: cause(err), retry: ctx.Err() == nil && transient(err)}
	}
	defer response.Body.Close()
	switch status := response.StatusCode; {
	case status == http.StatusNotFound:
		return reply{}
	case status != http.StatusOK:
		return reply{err: fmt.Errorf("HTTP %d", status), retry: retryStatus(status), retryAfter: response.Header.Get("Retry-After")}
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, maxDocumentSize+1))
	switch {
	case err != nil:
		return reply{err: cause(err), retry: ctx.Err() == nil && transient(err)}
	case len(data) > maxDocumentSize:
		return reply{err: errTooLarge}
	}
	modified, _ := http.ParseTime(response.Header.Get("Last-Modified")) // zero on an error
	return reply{data: data, found: true, modified: modified}
}

// cause takes the URL and the addresses of this machine and its name server out of an error of the
// network, because the text goes into a report.
func cause(err error) error {
	var lookup *net.DNSError
	var operation *net.OpError
	var request *url.Error
	switch {
	case errors.As(err, &lookup):
		return errors.New("the name of the server was not found: " + lookup.Err)
	case errors.As(err, &operation):
		return operation.Err
	case errors.As(err, &request):
		return request.Err
	}
	return err
}

func escapePath(path string) string {
	segments := strings.Split(path, "/")
	for i, segment := range segments {
		segments[i] = url.PathEscape(segment)
	}
	return strings.Join(segments, "/")
}

func retryStatus(status int) bool {
	return status == http.StatusRequestTimeout || status == http.StatusTooManyRequests || status >= 500
}

func transient(err error) bool {
	var network net.Error
	return errors.As(err, &network) && network.Timeout() ||
		errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) ||
		errors.Is(err, syscall.ECONNRESET) || errors.Is(err, syscall.EPIPE)
}

// retryDelay is the wait that the server asks for in Retry-After, or 2, 4 and 8 seconds.
func retryDelay(value string, now time.Time, attempt int) time.Duration {
	if seconds, err := strconv.ParseInt(value, 10, 64); err == nil && seconds >= 0 && seconds <= int64((1<<63-1)/time.Second) {
		return time.Duration(seconds) * time.Second
	}
	if at, err := http.ParseTime(value); err == nil {
		return max(0, at.Sub(now))
	}
	return (2 * time.Second) << attempt
}

func pause(ctx context.Context, wait time.Duration) error {
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
