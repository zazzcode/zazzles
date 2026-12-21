package digest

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
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// The local registry stub and the npm environment shared by the template checks: the npm and
// pnpm check (commands_integration_test.go, build tag pmintegration) and the Yarn harness
// (yarn_harness_test.go, ZAZZLES_YARN_HARNESS=1). Nothing here starts a process.

type stubRelease struct {
	version string
	deps    map[string]string
}

// stubRegistry serves packuments and tarballs of the published releases, and records any
// request for another host, which fails the check that made it. It answers a proxy-form
// request (an absolute URI) for its own origin as it answers the plain one, and tunnels a
// CONNECT to its own origin back to itself, because a client whose proxy is the stub sends its
// plain-HTTP requests for the stub one of those two ways.
type stubRegistry struct {
	mu        sync.Mutex
	server    *httptest.Server
	published map[string][]stubRelease
	tarballs  map[string][]byte
	foreign   []string // "METHOD host" of each refused request
	agents    []string // the User-Agent of each refused request, for the log
	proxied   int      // own-origin requests that arrived in proxy form
	direct    int      // own-origin requests that arrived plain
	tunneled  int      // CONNECTs to the stub's own origin, tunneled back to it
	// tunnels are the open connections of the tunnels; a tunnel removes its pair when it ends,
	// and the cleanup closes those still open.
	tunnels map[net.Conn]struct{}
	// tunnelAgents are the distinct User-Agents of the tunneled CONNECTs, for the log.
	tunnelAgents []string
}

func newStubRegistry(t *testing.T) *stubRegistry {
	r := &stubRegistry{published: map[string][]stubRelease{}, tarballs: map[string][]byte{}, tunnels: map[net.Conn]struct{}{}}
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
func (r *stubRegistry) tunnel(w http.ResponseWriter, agent string) {
	hijacker, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "no tunnel", http.StatusInternalServerError)
		return
	}
	upstream, err := net.Dial("tcp", r.host())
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

// agentsTunneled returns the distinct User-Agents of the tunneled CONNECTs so far.
func (r *stubRegistry) agentsTunneled() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.tunnelAgents)
}

// takeAgents returns the User-Agent of each refused request since the last call.
func (r *stubRegistry) takeAgents() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := r.agents
	r.agents = nil
	return out
}

func (r *stubRegistry) host() string {
	u, _ := url.Parse(r.server.URL)
	return u.Host
}

func (r *stubRegistry) publish(name string, releases ...stubRelease) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, release := range releases {
		r.published[name] = append(r.published[name], release)
		r.tarballs[tarballPath(name, release.version)] = packTarball(name, release)
	}
}

// takeForeign returns the refused requests recorded since the last call and forgets them.
func (r *stubRegistry) takeForeign() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := r.foreign
	r.foreign = nil
	return out
}

// forms returns how many own-origin requests arrived in proxy form and plain, and how many
// CONNECTs to the stub's own origin were tunneled.
func (r *stubRegistry) forms() (proxied, direct, tunneled int) {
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
func packTarball(name string, release stubRelease) []byte {
	fields := map[string]any{"name": name, "version": release.version}
	if len(release.deps) > 0 {
		fields["dependencies"] = release.deps
	}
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

func (r *stubRegistry) serve(w http.ResponseWriter, req *http.Request) {
	// A CONNECT's target is its request line's authority (RequestURI), never its Host header, and
	// it must name the stub's host and port exactly: localhost, [::1] or another port is refused.
	if req.Method == http.MethodConnect && req.RequestURI == r.host() {
		r.tunnel(w, req.UserAgent())
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if req.Method == http.MethodConnect || req.URL.IsAbs() && req.URL.Host != r.host() || req.Host != "" && req.Host != r.host() {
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
		data := r.tarballs[tarballPath(name, release.version)]
		sum512 := sha512.Sum512(data)
		sum1 := sha1.Sum(data)
		entry := map[string]any{"name": name, "version": release.version,
			"dist": map[string]string{"tarball": r.server.URL + tarballPath(name, release.version),
				"integrity": "sha512-" + base64.StdEncoding.EncodeToString(sum512[:]), "shasum": hex.EncodeToString(sum1[:])}}
		if len(release.deps) > 0 {
			entry["dependencies"] = release.deps
		}
		versions[release.version] = entry
		times[release.version] = fmt.Sprintf("2020-01-%02dT00:00:00.000Z", i+1)
		if latest == "" || model.CompareVersions(release.version, latest) > 0 {
			latest = release.version
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"name": name, "dist-tags": map[string]string{"latest": latest}, "versions": versions, "time": times})
}

// npmSettings are the npm configuration settings of an isolated environment: empty user and
// global configuration files, a scratch cache, the given registry and the stub as the https
// proxy. It creates the files in home.
func npmSettings(t *testing.T, home, registry, proxy string) []string {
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

// isolated is the complete environment of an npm or pnpm command: nothing is inherited but the
// search path, and every configuration, cache and store path is in the temporary home.
func isolated(t *testing.T, home string, r *stubRegistry) []string {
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
	}, npmSettings(t, home, r.server.URL+"/", r.server.URL)...)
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

func read(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
