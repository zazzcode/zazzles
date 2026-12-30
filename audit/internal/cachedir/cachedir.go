// Package cachedir keeps advisory and registry responses in a shared directory outside any
// audit bundle. Every entry is one file written to a temporary name and renamed, so concurrent
// audits never read a partial entry and need no lock or index.
package cachedir

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

// EnvVar names the environment variable that selects the cache root.
const EnvVar = "ZAZZLES_AUDIT_CACHE"

// How the cache root was chosen. The path itself is never recorded.
const (
	KindUser = "user-cache"
	KindEnv  = "env"
	KindFlag = "flag"
)

// Reasons the cache was not used.
const (
	DisabledFlag       = "flag"
	DisabledUnwritable = "unwritable"
)

// Source names form a closed list.
const (
	OSV       = "osv"
	NVD       = "nvd"
	EPSS      = "epss"
	KEV       = "kev"
	Registry  = "registry"
	Schedules = "schedules"
	// Publisher holds the advisories of a repository, Repository a package's repository address.
	Publisher  = "publisher"
	Repository = "repository"
	// DepsDev counts the requests to deps.dev. The addresses it gives are kept as Repository.
	DepsDev = "deps_dev"
	// ReleaseFiles holds what a released file states, by its SHA-256. A run counts its requests and hits as
	// Registry.
	ReleaseFiles = "release_files"
)

// Unlimited is the age limit of an entry that cannot change.
const Unlimited = time.Duration(math.MaxInt64)

// Sources lists every source name in report order.
var Sources = []string{OSV, NVD, EPSS, KEV, Registry, Schedules, Publisher, Repository, DepsDev, ReleaseFiles}

const (
	layout   = "v1"
	maxEntry = 64 << 20
)

// Resolve chooses the cache root: the flag value, then the environment variable, then the
// user cache directory. It touches no file.
func Resolve(flagValue string, getenv func(string) string, userCacheDir func() (string, error)) (string, string, error) {
	if flagValue != "" {
		return flagValue, KindFlag, nil
	}
	if value := getenv(EnvVar); value != "" {
		return value, KindEnv, nil
	}
	base, err := userCacheDir()
	if err != nil || base == "" {
		return "", KindUser, errors.New("user cache directory is unavailable")
	}
	return filepath.Join(base, "zazzles", "audit"), KindUser, nil
}

// Kind reports how the cache root would be chosen without resolving it.
func Kind(flagValue string, getenv func(string) string) string {
	switch {
	case flagValue != "":
		return KindFlag
	case getenv(EnvVar) != "":
		return KindEnv
	default:
		return KindUser
	}
}

// Entry is one cached response. Request is the identity the reader checks: an advisory ID,
// a package name or a request payload.
type Entry struct {
	Source    string          `json:"source"`
	Request   string          `json:"request"`
	Origin    string          `json:"origin"`
	FetchedAt time.Time       `json:"fetched_at"`
	Status    int             `json:"status"`
	Body      json.RawMessage `json:"body"`
}

// SourceStats counts the network requests and cache hits of one source in one run.
type SourceStats struct {
	Name         string
	Requests     int
	Hits         int
	OldestHitAge time.Duration
	Limit        time.Duration
}

// Store reads and writes entries under <root>/v1. A store without a root reads and writes
// nothing but still counts requests. A nil store does nothing.
type Store struct {
	root   string
	now    func() time.Time
	limits map[string]time.Duration
	mu     sync.Mutex
	stats  map[string]*SourceStats
}

// Open creates the cache layout and proves it writable. On error the caller records the
// cache as unwritable and uses Disabled instead.
func Open(root string, now func() time.Time, limits map[string]time.Duration) (*Store, error) {
	if root == "" {
		return nil, errors.New("cache directory is empty")
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(abs, layout)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	stat, err := os.Lstat(dir)
	if err != nil || !stat.IsDir() {
		return nil, errors.New("cache directory is not a directory")
	}
	probe, err := os.CreateTemp(dir, ".probe-")
	if err != nil {
		return nil, err
	}
	name := probe.Name()
	closeErr := probe.Close()
	if err := errors.Join(closeErr, os.Remove(name)); err != nil {
		return nil, err
	}
	s := Disabled(now, limits)
	s.root = dir
	return s, nil
}

// Disabled returns a store that only counts requests.
func Disabled(now func() time.Time, limits map[string]time.Duration) *Store {
	if now == nil {
		now = time.Now
	}
	return &Store{now: now, limits: limits, stats: map[string]*SourceStats{}}
}

// Enabled reports whether entries are read and written.
func (s *Store) Enabled() bool { return s != nil && s.root != "" }

// Limit returns the age limit applied to a source.
func (s *Store) Limit(source string) time.Duration {
	if s == nil {
		return 0
	}
	return s.limits[source]
}

// Key hashes request identity parts into a file name.
func Key(parts ...string) string {
	sum := sha256.Sum256([]byte(strings.Join(parts, "\n")))
	return hex.EncodeToString(sum[:])
}

// Origin returns the scheme and host of a request URL, or "" for a URL with user information.
func Origin(raw string) string {
	scheme, rest, ok := strings.Cut(raw, "://")
	if !ok || scheme == "" {
		return ""
	}
	host, _, _ := strings.Cut(rest, "/")
	if host == "" || strings.ContainsAny(host, "@?#") {
		return ""
	}
	return scheme + "://" + host
}

func validRel(rel string) bool {
	return rel != "" && !path.IsAbs(rel) && path.Clean(rel) == rel && !strings.HasPrefix(rel, "../") && rel != ".." &&
		strings.HasSuffix(rel, ".json") && !strings.ContainsAny(rel, "\\:\x00")
}

// Get returns a matching entry inside its source's age limit. reject, when set, sees the
// raw file and can refuse it, for example when it contains a credential. Get does not count
// a hit; the caller records one with Hit when it uses the entry.
func (s *Store) Get(source, rel, request, origin string, reject func([]byte) bool) (Entry, bool) {
	if !s.Enabled() || !validRel(rel) || origin == "" {
		return Entry{}, false
	}
	limit := s.Limit(source)
	if limit <= 0 {
		return Entry{}, false
	}
	data, err := s.read(rel)
	if err != nil || reject != nil && reject(data) {
		return Entry{}, false
	}
	var e Entry
	decoder := json.NewDecoder(bytes.NewReader(data))
	if decoder.Decode(&e) != nil || decoder.Decode(new(any)) != io.EOF {
		return Entry{}, false
	}
	now := s.now()
	if e.Source != source || e.Request != request || e.Origin != origin || e.FetchedAt.IsZero() ||
		e.FetchedAt.After(now) || now.Sub(e.FetchedAt) >= limit {
		return Entry{}, false
	}
	switch e.Status {
	case http.StatusOK:
		if len(e.Body) == 0 || !json.Valid(e.Body) || string(e.Body) == "null" {
			return Entry{}, false
		}
	case http.StatusNotFound:
		if len(e.Body) != 0 && string(e.Body) != "null" {
			return Entry{}, false
		}
		e.Body = nil
	default:
		return Entry{}, false
	}
	return e, true
}

func (s *Store) read(rel string) ([]byte, error) {
	root, err := os.OpenRoot(s.root)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	stat, err := root.Lstat(rel)
	if err != nil || !stat.Mode().IsRegular() || stat.Size() > maxEntry {
		return nil, errors.New("invalid cache entry")
	}
	f, err := root.Open(rel)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxEntry+1))
	if err != nil || len(data) > maxEntry {
		return nil, errors.New("invalid cache entry")
	}
	return data, nil
}

// Put writes an entry atomically. Entries carrying user information in their origin, or an
// unexpected status, are not written. Write failures are ignored: the cache is an optimization.
func (s *Store) Put(rel string, e Entry) {
	if !s.Enabled() || !validRel(rel) || e.Origin == "" || Origin(e.Origin) != e.Origin ||
		!slices.Contains(Sources, e.Source) || e.FetchedAt.IsZero() {
		return
	}
	switch e.Status {
	case http.StatusOK:
		if len(e.Body) == 0 || !json.Valid(e.Body) {
			return
		}
	case http.StatusNotFound:
		e.Body = nil
	default:
		return
	}
	e.FetchedAt = e.FetchedAt.UTC()
	data, err := json.Marshal(e)
	if err != nil || len(data) > maxEntry {
		return
	}
	_ = s.write(rel, append(data, '\n'))
}

func (s *Store) write(rel string, data []byte) error {
	root, err := os.OpenRoot(s.root)
	if err != nil {
		return err
	}
	defer root.Close()
	if dir := path.Dir(rel); dir != "." {
		if err := root.MkdirAll(dir, 0o700); err != nil {
			return err
		}
	}
	var suffix [8]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		return err
	}
	temp := rel + ".tmp-" + hex.EncodeToString(suffix[:])
	f, err := root.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, writeErr := f.Write(data)
	if err := errors.Join(writeErr, f.Close()); err != nil {
		_ = root.Remove(temp)
		return err
	}
	if err := root.Rename(temp, rel); err != nil {
		_ = root.Remove(temp)
		return err
	}
	return nil
}

func (s *Store) source(name string) *SourceStats {
	stats := s.stats[name]
	if stats == nil {
		stats = &SourceStats{Name: name}
		s.stats[name] = stats
	}
	return stats
}

// Request counts one network request of a source.
func (s *Store) Request(source string) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.source(source).Requests++
}

// Hit counts one use of a cached entry.
func (s *Store) Hit(source string, fetchedAt time.Time) {
	if s == nil {
		return
	}
	age := max(0, s.now().Sub(fetchedAt))
	s.mu.Lock()
	defer s.mu.Unlock()
	stats := s.source(source)
	stats.Hits++
	stats.OldestHitAge = max(stats.OldestHitAge, age)
}

// Stats reports the named sources in closed-list order.
func (s *Store) Stats(names []string) []SourceStats {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var result []SourceStats
	for _, name := range Sources {
		if !slices.Contains(names, name) {
			continue
		}
		stats := SourceStats{Name: name}
		if found := s.stats[name]; found != nil {
			stats = *found
		}
		stats.Limit = s.limits[name]
		result = append(result, stats)
	}
	return result
}
