// Package freshness evaluates locked npm versions and local Node.js lifecycle evidence.
package freshness

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

const (
	registry      = "https://registry.npmjs.org/"
	cacheLimit    = 32 << 20
	responseLimit = 48 << 20
)

// CacheFile contains compact, credential-free package metadata for an audit run.
const CacheFile = "package-metadata.json"

type release struct {
	Published  string `json:"published,omitempty"`
	Deprecated string `json:"deprecated,omitempty"`
}

type metadata struct {
	Fetched  time.Time          `json:"fetched"`
	Releases map[string]release `json:"releases"`
}

type cacheFile struct {
	Packages map[string]metadata `json:"packages"`
}

type lookup struct {
	record metadata
	state  string
}

func registryClient(transport http.RoundTripper) *http.Client {
	if transport == nil {
		defaults := http.DefaultTransport.(*http.Transport).Clone()
		defaults.Proxy = nil
		transport = defaults
	}
	return &http.Client{
		Transport: transport, Timeout: 20 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

func loadCache(out string) map[string]metadata {
	file := filepath.Join(out, CacheFile)
	stat, err := os.Lstat(file)
	if err != nil || !stat.Mode().IsRegular() || stat.Size() > cacheLimit {
		return nil
	}
	f, err := os.Open(file)
	if err != nil {
		return nil
	}
	defer f.Close()
	var saved cacheFile
	decoder := json.NewDecoder(io.LimitReader(f, cacheLimit+1))
	if decoder.Decode(&saved) != nil || decoder.Decode(new(any)) != io.EOF {
		return nil
	}
	return saved.Packages
}

func fetch(ctx context.Context, client *http.Client, name string, now time.Time) lookup {
	if !model.IsNPMPackageName(name) {
		return lookup{state: "unverified"}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, registry+url.PathEscape(name), nil)
	if err != nil {
		return lookup{state: "unavailable"}
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "zazzles-audit")
	response, err := client.Do(req)
	if err != nil {
		return lookup{state: "unavailable"}
	}
	defer response.Body.Close()
	switch response.StatusCode {
	case http.StatusNotFound:
		return lookup{state: "not_found"}
	case http.StatusOK:
	default:
		return lookup{state: "unavailable"}
	}
	return readMetadata(io.LimitReader(response.Body, responseLimit+1), name, now)
}

func readMetadata(body io.Reader, name string, now time.Time) lookup {
	var input struct {
		Name     string                     `json:"name"`
		Times    map[string]json.RawMessage `json:"time"`
		Versions map[string]struct {
			Deprecated json.RawMessage `json:"deprecated"`
		} `json:"versions"`
	}
	decoder := json.NewDecoder(body)
	if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF || input.Name != name || input.Versions == nil {
		return lookup{state: "unavailable"}
	}
	meta := metadata{Fetched: now.UTC(), Releases: make(map[string]release)}
	for version, v := range input.Versions {
		if !model.IsVersion(version) {
			continue
		}
		var published string
		if data := input.Times[version]; json.Unmarshal(data, &published) != nil {
			published = ""
		}
		meta.Releases[version] = release{
			Published: safePublished(published, now), Deprecated: deprecation(v.Deprecated),
		}
	}
	return lookup{record: meta, state: "fetched"}
}

func deprecation(v json.RawMessage) string {
	var message string
	if json.Unmarshal(v, &message) == nil {
		return model.CleanDescription(message)
	}
	var marked bool
	if json.Unmarshal(v, &marked) == nil && marked {
		return "Publisher marked this release deprecated."
	}
	return ""
}

func safePublished(value string, now time.Time) string {
	at, err := time.Parse(time.RFC3339Nano, value)
	if err != nil || at.After(now) {
		if at, err = time.Parse(time.DateOnly, value); err != nil || at.After(now) {
			return ""
		}
	}
	return at.UTC().Format(time.RFC3339Nano)
}

func encodeCache(saved map[string]metadata) ([]byte, error) {
	var buf bytes.Buffer
	err := json.NewEncoder(&buf).Encode(cacheFile{Packages: saved})
	return buf.Bytes(), err
}
