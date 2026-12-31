// Package registrystub is the local package registry of the checks that run real package managers.
package registrystub

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha1"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// The stub and the npm environment are shared by the template checks: the npm and pnpm checks
// (build tag pmintegration) and the Yarn harness (ZAZZLES_YARN_HARNESS=1). Nothing here starts a
// process, and only tests import the package.

// Release is one published release: its version and what its manifest declares.
type Release struct {
	Version string
	Deps    map[string]string
	// Peers are its peerDependencies.
	Peers map[string]string
	// Scripts are its lifecycle scripts.
	Scripts map[string]string
	// Optional are its optionalDependencies.
	Optional map[string]string
	// OptionalPeers names the peers it marks as optional.
	OptionalPeers []string
	// Deprecated is its deprecation notice.
	Deprecated string
	// Hours, when set, is how long ago the release was published; otherwise it is years old.
	Hours int
}

// Registry serves packuments and tarballs of the published releases, and records any
// request for another host, which fails the check that made it. It answers a proxy-form
// request (an absolute URI) for its own origin as it answers the plain one, and tunnels a
// CONNECT to its own origin back to itself, because a client whose proxy is the stub sends its
// plain-HTTP requests for the stub one of those two ways.
type Registry struct {
	mu         sync.Mutex
	server     *httptest.Server
	published  map[string][]Release
	advisories map[string]string
	tarballs   map[string][]byte
	foreign    []string // "METHOD host" of each refused request
	agents     []string // the User-Agent of each refused request, for the log
	proxied    int      // own-origin requests that arrived in proxy form
	direct     int      // own-origin requests that arrived plain
	tunneled   int      // CONNECTs to the stub's own origin, tunneled back to it
	// tunnels are the open connections of the tunnels; a tunnel removes its pair when it ends,
	// and the cleanup closes those still open.
	tunnels map[net.Conn]struct{}
	// tunnelAgents are the distinct User-Agents of the tunneled CONNECTs, for the log.
	tunnelAgents []string
}

// New starts a stub that stops with the test.
func New(t *testing.T) *Registry {
	r := &Registry{published: map[string][]Release{}, tarballs: map[string][]byte{}, tunnels: map[net.Conn]struct{}{}}
	r.server = httptest.NewServer(http.HandlerFunc(r.serve))
	t.Cleanup(r.server.Close)
	t.Cleanup(func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		for conn := range r.tunnels {
			_ = conn.Close()
		}
		clear(r.tunnels)
	})
	return r
}

// tunnel answers a CONNECT to the stub's own origin by connecting the client back to the stub,
// which then serves the requests sent through the tunnel as plain ones, refusing any whose Host
// is not the stub. Only a CONNECT whose target is exactly the stub's host and port gets here, so
// no other host can be reached this way.
func (r *Registry) tunnel(w http.ResponseWriter, agent string) {
	hijacker, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "no tunnel", http.StatusInternalServerError)
		return
	}
	upstream, err := net.Dial("tcp", r.Host())
	if err != nil {
		http.Error(w, "no tunnel", http.StatusBadGateway)
		return
	}
	client, buffered, err := hijacker.Hijack()
	if err != nil {
		_ = upstream.Close()
		return
	}
	r.mu.Lock()
	r.tunneled++
	if !slices.Contains(r.tunnelAgents, agent) {
		r.tunnelAgents = append(r.tunnelAgents, agent)
	}
	r.tunnels[client], r.tunnels[upstream] = struct{}{}, struct{}{}
	r.mu.Unlock()
	_, _ = client.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n"))
	go func() {
		_, _ = io.Copy(upstream, buffered)
		_ = upstream.Close()
	}()
	go func() {
		// Either side closing ends both copies: this one closes the client, which ends the other.
		_, _ = io.Copy(client, upstream)
		_ = client.Close()
		r.mu.Lock()
		delete(r.tunnels, client)
		delete(r.tunnels, upstream)
		r.mu.Unlock()
	}()
}

// AgentsTunneled returns the distinct User-Agents of the tunneled CONNECTs so far.
func (r *Registry) AgentsTunneled() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.tunnelAgents)
}

// TakeAgents returns the User-Agent of each refused request since the last call.
func (r *Registry) TakeAgents() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := r.agents
	r.agents = nil
	return out
}

// URL is the stub's origin.
func (r *Registry) URL() string { return r.server.URL }

// Foreign is the number of refused requests not yet taken.
func (r *Registry) Foreign() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.foreign)
}

// Host is the stub's host and port.
func (r *Registry) Host() string {
	u, _ := url.Parse(r.server.URL)
	return u.Host
}

// Publish adds releases of a package.
func (r *Registry) Publish(name string, releases ...Release) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, release := range releases {
		r.published[name] = append(r.published[name], release)
		r.tarballs[tarballPath(name, release.Version)] = packTarball(name, release)
	}
}

// Advise makes the stub's bulk advisory endpoint, the one pnpm audit asks, report one advisory
// for the versions of a package in a range.
func (r *Registry) Advise(name, vulnerable string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.advisories == nil {
		r.advisories = map[string]string{}
	}
	r.advisories[name] = vulnerable
}

// advise answers a bulk advisory request: every asked package with an advisory gets it, and the
// client matches the versions.
func (r *Registry) advise(w http.ResponseWriter, req *http.Request) {
	if req.Header.Get("Content-Encoding") == "gzip" { // npm compresses its request, pnpm does not
		body, err := gzip.NewReader(req.Body)
		if err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		req.Body = io.NopCloser(body)
	}
	var asked map[string][]string
	if err := json.NewDecoder(io.LimitReader(req.Body, 1<<20)).Decode(&asked); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	out := map[string][]map[string]any{}
	for i, name := range slices.Sorted(maps.Keys(r.advisories)) {
		if _, ok := asked[name]; ok {
			out[name] = []map[string]any{{"id": 1000 + i, "url": "https://example.invalid/advisories/" + strconv.Itoa(1000+i),
				"title": "Stub advisory", "severity": "high", "vulnerable_versions": r.advisories[name]}}
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
}

// TakeForeign returns the refused requests recorded since the last call and forgets them.
func (r *Registry) TakeForeign() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := r.foreign
	r.foreign = nil
	return out
}

// Forms returns how many own-origin requests arrived in proxy form and plain, and how many
// CONNECTs to the stub's own origin were tunneled.
func (r *Registry) Forms() (proxied, direct, tunneled int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.proxied, r.direct, r.tunneled
}

func tarballPath(name, version string) string {
	base := name
	if i := strings.LastIndex(name, "/"); i >= 0 {
		base = name[i+1:]
	}
	return "/" + name + "/-/" + base + "-" + version + ".tgz"
}

// archiveTime is the fixed modification time of every archive entry, the one npm writes.
var archiveTime = time.Date(1985, time.October, 26, 8, 15, 0, 0, time.UTC)

// packTarball packs a reproducible archive: one entry with a fixed time, mode and owner, stored
// uncompressed inside a gzip stream whose header has no name, a zero time and a fixed
// operating-system byte. Stored blocks do not depend on the compressor's version, so the
// integrity hashes, and the checksums Yarn 4 records, are the same on every run.
func packTarball(name string, release Release) []byte {
	fields := map[string]any{"name": name, "version": release.Version}
	if len(release.Deps) > 0 {
		fields["dependencies"] = release.Deps
	}
	if len(release.Peers) > 0 {
		fields["peerDependencies"] = release.Peers
	}
	if len(release.Scripts) > 0 {
		fields["scripts"] = release.Scripts
	}
	if len(release.Optional) > 0 {
		fields["optionalDependencies"] = release.Optional
	}
	release.extra(fields)
	manifest, _ := json.Marshal(fields)
	var buf bytes.Buffer
	gz, _ := gzip.NewWriterLevel(&buf, gzip.NoCompression)
	gz.Header = gzip.Header{OS: 255}
	tw := tar.NewWriter(gz)
	_ = tw.WriteHeader(&tar.Header{Name: "package/package.json", Mode: 0o644, Size: int64(len(manifest)), Typeflag: tar.TypeReg,
		ModTime: archiveTime, Format: tar.FormatUSTAR})
	_, _ = tw.Write(manifest)
	_ = tw.Close()
	_ = gz.Close()
	return buf.Bytes()
}

// extra adds the fields of a release that few shapes use.
func (release Release) extra(fields map[string]any) {
	if len(release.OptionalPeers) > 0 {
		meta := map[string]any{}
		for _, name := range release.OptionalPeers {
			meta[name] = map[string]bool{"optional": true}
		}
		fields["peerDependenciesMeta"] = meta
	}
	if release.Deprecated != "" {
		fields["deprecated"] = release.Deprecated
	}
}

func (r *Registry) serve(w http.ResponseWriter, req *http.Request) {
	// A CONNECT's target is its request line's authority (RequestURI), never its Host header, and
	// it must name the stub's host and port exactly: localhost, [::1] or another port is refused.
	if req.Method == http.MethodConnect && req.RequestURI == r.Host() {
		r.tunnel(w, req.UserAgent())
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if req.Method == http.MethodConnect || req.URL.IsAbs() && req.URL.Host != r.Host() || req.Host != "" && req.Host != r.Host() {
		host := req.Host
		switch {
		case req.Method == http.MethodConnect:
			host = req.RequestURI
		case req.URL.IsAbs():
			host = req.URL.Host
		}
		r.foreign = append(r.foreign, req.Method+" "+host)
		r.agents = append(r.agents, req.UserAgent())
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if req.URL.IsAbs() {
		r.proxied++
	} else {
		r.direct++
	}
	if req.Method == http.MethodPost && req.URL.Path == "/-/npm/v1/security/advisories/bulk" {
		r.advise(w, req)
		return
	}
	path, _ := url.PathUnescape(req.URL.Path)
	if data, ok := r.tarballs[path]; ok {
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = w.Write(data)
		return
	}
	name := strings.TrimPrefix(path, "/")
	releases, ok := r.published[name]
	if !ok {
		http.NotFound(w, req)
		return
	}
	versions := map[string]any{}
	times := map[string]string{"created": "2020-01-01T00:00:00.000Z", "modified": "2020-02-01T00:00:00.000Z"}
	latest := ""
	for i, release := range releases {
		data := r.tarballs[tarballPath(name, release.Version)]
		sum512 := sha512.Sum512(data)
		sum1 := sha1.Sum(data)
		entry := map[string]any{"name": name, "version": release.Version,
			"dist": map[string]string{"tarball": r.server.URL + tarballPath(name, release.Version),
				"integrity": "sha512-" + base64.StdEncoding.EncodeToString(sum512[:]), "shasum": hex.EncodeToString(sum1[:])}}
		if len(release.Deps) > 0 {
			entry["dependencies"] = release.Deps
		}
		if len(release.Peers) > 0 {
			entry["peerDependencies"] = release.Peers
		}
		if len(release.Scripts) > 0 {
			entry["scripts"], entry["hasInstallScript"] = release.Scripts, true
		}
		if len(release.Optional) > 0 {
			entry["optionalDependencies"] = release.Optional
		}
		release.extra(entry)
		versions[release.Version] = entry
		times[release.Version] = fmt.Sprintf("2020-01-%02dT00:00:00.000Z", i+1)
		if release.Hours > 0 {
			times[release.Version] = time.Now().Add(-time.Duration(release.Hours) * time.Hour).UTC().Format("2006-01-02T15:04:05.000Z")
			times["modified"] = times[release.Version]
		}
		if latest == "" || model.CompareVersions(release.Version, latest) > 0 {
			latest = release.Version
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"name": name, "dist-tags": map[string]string{"latest": latest}, "versions": versions, "time": times})
}

// NPMSettings are the npm configuration settings of an isolated environment: empty user and
// global configuration files, a scratch cache, the given registry and the stub as the https
// proxy. It creates the files in home.
func NPMSettings(t *testing.T, home, registry, proxy string) []string {
	t.Helper()
	for _, file := range []string{"empty-userconfig", "empty-globalconfig"} {
		if err := os.WriteFile(filepath.Join(home, file), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(home, "cache"), 0o755); err != nil {
		t.Fatal(err)
	}
	return []string{
		"npm_config_userconfig=" + filepath.Join(home, "empty-userconfig"),
		"npm_config_globalconfig=" + filepath.Join(home, "empty-globalconfig"),
		"npm_config_cache=" + filepath.Join(home, "cache"),
		"npm_config_registry=" + registry,
		"npm_config_https_proxy=" + proxy,
		"npm_config_update_notifier=false",
		"npm_config_audit=false",
		"npm_config_fund=false",
		"npm_config_prefer_online=true",
		"npm_config_manage_package_manager_versions=false",
		"npm_config_minimum_release_age=0",
	}
}

// Isolated is the complete environment of an npm or pnpm command: nothing is inherited but the
// search path, and every configuration, cache and store path is in the temporary home.
func Isolated(t *testing.T, home string, r *Registry) []string {
	// corepack starts the cached pnpm release from its binary cache, never the network.
	realHome, _ := os.UserHomeDir()
	corepack := filepath.Join(realHome, ".cache", "node", "corepack")
	for _, dir := range []string{"cache", "store", "config", "data", "state", "pnpm-home", "pnpm-cache"} {
		if err := os.MkdirAll(filepath.Join(home, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// Any https request, the only scheme public registries serve, goes to the stub as a proxy,
	// which refuses and records it; the plain-http stub registry is reached directly.
	env := append([]string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + home,
		"XDG_CONFIG_HOME=" + filepath.Join(home, "config"),
		"XDG_CACHE_HOME=" + filepath.Join(home, "cache"),
		"XDG_DATA_HOME=" + filepath.Join(home, "data"),
		"XDG_STATE_HOME=" + filepath.Join(home, "state"),
		"PNPM_HOME=" + filepath.Join(home, "pnpm-home"),
	}, NPMSettings(t, home, r.server.URL+"/", r.server.URL)...)
	return append(env,
		"npm_config_store_dir="+filepath.Join(home, "store"),
		"npm_config_cache_dir="+filepath.Join(home, "pnpm-cache"),
		"pnpm_config_registry="+r.server.URL+"/",
		"pnpm_config_store_dir="+filepath.Join(home, "store"),
		"pnpm_config_cache_dir="+filepath.Join(home, "pnpm-cache"),
		"pnpm_config_update_notifier=false",
		"pnpm_config_minimum_release_age=0",
		"HTTPS_PROXY="+r.server.URL,
		"npm_config_noproxy=127.0.0.1,localhost",
		"NO_PROXY=127.0.0.1,localhost",
		"COREPACK_HOME="+corepack,
		"COREPACK_ENABLE_NETWORK=0",
		"COREPACK_ENABLE_STRICT=0",
		"CI=true",
	)
}

// Read returns a file's content or fails the test.
func Read(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
