//go:build pmintegration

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
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/run"
)

// The template integration check. Run by hand:
//
//	go test -tags pmintegration -run Integration -v ./audit/internal/digest/
//
// It builds a disposable project in a temporary directory, serves invented packages (one with
// a dot in its name, one scoped) from a local registry stub that is also the only proxy, runs
// each command template with the installed npm and pnpm, and asserts that the lockfile changes
// as the class promises, that the manifest changes exactly when manifest_edit is true, and
// that the tree the override template produces passes the configuration gate. It sets every
// configuration, cache and store path to the temporary directory, needs no credentials,
// contacts no public registry, and never prints configuration or environment values.

type stubRelease struct {
	version string
	deps    map[string]string
}

// stubRegistry serves packuments and tarballs of the published releases, and records any
// request for another host, which fails the test.
type stubRegistry struct {
	mu        sync.Mutex
	server    *httptest.Server
	published map[string][]stubRelease
	tarballs  map[string][]byte
	foreign   []string
}

func newStubRegistry(t *testing.T) *stubRegistry {
	r := &stubRegistry{published: map[string][]stubRelease{}, tarballs: map[string][]byte{}}
	r.server = httptest.NewServer(http.HandlerFunc(r.serve))
	t.Cleanup(r.server.Close)
	return r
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

func tarballPath(name, version string) string {
	base := name
	if i := strings.LastIndex(name, "/"); i >= 0 {
		base = name[i+1:]
	}
	return "/" + name + "/-/" + base + "-" + version + ".tgz"
}

func packTarball(name string, release stubRelease) []byte {
	manifest, _ := json.Marshal(map[string]any{"name": name, "version": release.version, "dependencies": release.deps})
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	_ = tw.WriteHeader(&tar.Header{Name: "package/package.json", Mode: 0o644, Size: int64(len(manifest)), Typeflag: tar.TypeReg})
	_, _ = tw.Write(manifest)
	_ = tw.Close()
	_ = gz.Close()
	return buf.Bytes()
}

func (r *stubRegistry) serve(w http.ResponseWriter, req *http.Request) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if req.Method == http.MethodConnect || req.URL.IsAbs() && req.URL.Host != r.host() || req.Host != "" && req.Host != r.host() {
		r.foreign = append(r.foreign, req.Method)
		http.Error(w, "forbidden", http.StatusForbidden)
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
		data := r.tarballs[tarballPath(name, release.version)]
		sum512 := sha512.Sum512(data)
		sum1 := sha1.Sum(data)
		versions[release.version] = map[string]any{"name": name, "version": release.version, "dependencies": release.deps,
			"dist": map[string]string{"tarball": r.server.URL + tarballPath(name, release.version),
				"integrity": "sha512-" + base64.StdEncoding.EncodeToString(sum512[:]), "shasum": hex.EncodeToString(sum1[:])}}
		times[release.version] = fmt.Sprintf("2020-01-%02dT00:00:00.000Z", i+1)
		latest = release.version
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"name": name, "dist-tags": map[string]string{"latest": latest}, "versions": versions, "time": times})
}

// isolated is the complete environment of a package-manager command: nothing is inherited
// but the search path, and every configuration, cache and store path is in the temporary home.
func isolated(t *testing.T, home string, r *stubRegistry) []string {
	// corepack starts the cached pnpm release from its binary cache, never the network.
	realHome, _ := os.UserHomeDir()
	corepack := filepath.Join(realHome, ".cache", "node", "corepack")
	for _, dir := range []string{"cache", "store", "config", "data", "state", "pnpm-home", "pnpm-cache"} {
		if err := os.MkdirAll(filepath.Join(home, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, file := range []string{"empty-userconfig", "empty-globalconfig"} {
		if err := os.WriteFile(filepath.Join(home, file), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + home,
		"XDG_CONFIG_HOME=" + filepath.Join(home, "config"),
		"XDG_CACHE_HOME=" + filepath.Join(home, "cache"),
		"XDG_DATA_HOME=" + filepath.Join(home, "data"),
		"XDG_STATE_HOME=" + filepath.Join(home, "state"),
		"PNPM_HOME=" + filepath.Join(home, "pnpm-home"),
		"npm_config_userconfig=" + filepath.Join(home, "empty-userconfig"),
		"npm_config_globalconfig=" + filepath.Join(home, "empty-globalconfig"),
		"npm_config_cache=" + filepath.Join(home, "cache"),
		"npm_config_store_dir=" + filepath.Join(home, "store"),
		"npm_config_cache_dir=" + filepath.Join(home, "pnpm-cache"),
		"npm_config_registry=" + r.server.URL + "/",
		"pnpm_config_registry=" + r.server.URL + "/",
		"pnpm_config_store_dir=" + filepath.Join(home, "store"),
		"pnpm_config_cache_dir=" + filepath.Join(home, "pnpm-cache"),
		"pnpm_config_update_notifier=false",
		"pnpm_config_minimum_release_age=0",
		// Any https request, the only scheme public registries serve, goes to the stub as a
		// proxy, which refuses and records it; the plain-http stub registry is reached directly.
		"npm_config_https_proxy=" + r.server.URL,
		"HTTPS_PROXY=" + r.server.URL,
		"npm_config_noproxy=127.0.0.1,localhost",
		"NO_PROXY=127.0.0.1,localhost",
		"npm_config_update_notifier=false",
		"npm_config_audit=false",
		"npm_config_fund=false",
		"npm_config_prefer_online=true",
		"npm_config_manage_package_manager_versions=false",
		"npm_config_minimum_release_age=0",
		"COREPACK_HOME=" + corepack,
		"COREPACK_ENABLE_NETWORK=0",
		"COREPACK_ENABLE_STRICT=0",
		"CI=true",
	}
}

var errorCode = regexp.MustCompile(`(?m)\b(E[A-Z0-9]{3,}|ERR_PNPM_[A-Z_]+)\b`)

// runIn runs one command line through the shell, as a planner would paste it. On failure it
// reports only the exit status and the error codes the tool printed.
func runIn(t *testing.T, dir string, env []string, line string) bool {
	t.Helper()
	cmd := exec.Command("sh", "-c", line)
	cmd.Dir, cmd.Env = dir, env
	output, err := cmd.CombinedOutput()
	if err != nil {
		codes := slices.Compact(errorCode.FindAllString(string(output), -1))
		t.Logf("%q failed (%v); error codes %v", strings.Fields(line)[:2], err, codes)
		return false
	}
	return true
}

func read(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func toolVersion(t *testing.T, tool string, env []string) string {
	cmd := exec.Command(tool, "--version")
	cmd.Env = env
	output, err := cmd.Output()
	if err != nil {
		t.Skipf("%s is not installed", tool)
	}
	return strings.TrimSpace(string(output))
}

// installedVersions lists the versions of a package a lockfile installs.
func installedVersions(t *testing.T, tool, lockfile, name string) []string {
	data := read(t, lockfile)
	var out []string
	if tool == "npm" {
		var lock struct {
			Packages map[string]struct{ Version string } `json:"packages"`
		}
		if err := json.Unmarshal(data, &lock); err != nil {
			t.Fatal(err)
		}
		for location, entry := range lock.Packages {
			if strings.HasSuffix(location, "node_modules/"+name) {
				out = append(out, entry.Version)
			}
		}
	} else {
		for _, match := range regexp.MustCompile(`(?m)^  `+regexp.QuoteMeta(name)+`@([0-9][^:(]*)`).FindAllStringSubmatch(string(data), -1) {
			out = append(out, match[1])
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// TestTemplatesIntegration runs each template with each installed package manager.
func TestTemplatesIntegration(t *testing.T) {
	majors := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}
	every := map[Template][]int{TemplateInstall: majors, TemplateRefresh: majors, TemplateOverride: majors, TemplateOverrideScoped: majors,
		TemplateRemove: majors}
	all := Confirmations{"npm": every, "pnpm": every}
	for _, tool := range []string{"npm", "pnpm"} {
		t.Run(tool, func(t *testing.T) {
			r := newStubRegistry(t)
			home := t.TempDir()
			env := isolated(t, home, r)
			version := toolVersion(t, tool, env)
			t.Logf("%s %s", tool, version)
			cc := commandContext{tool: tool, version: version, confirmations: all}
			lockName := "package-lock.json"
			install := "npm install --no-audit --no-fund"
			if tool == "pnpm" {
				lockName, install = "pnpm-lock.yaml", "pnpm install"
			}
			// Phase one: the old releases only, so the lockfile pins them. zz-parent installs a
			// child in range, a dotted and a scoped package pinned exactly, and a dotted one in range.
			parentDeps := map[string]string{"zz-child": "^1.0.0", "zz-dot.js": "1.0.0", "@zz-scope/pkg": "1.0.0", "zz-other.lib": "^1.0.0"}
			r.publish("zz-child", stubRelease{version: "1.0.0"})
			r.publish("zz-dot.js", stubRelease{version: "1.0.0"})
			r.publish("zz-other.lib", stubRelease{version: "1.0.0"})
			r.publish("@zz-scope/pkg", stubRelease{version: "1.0.0"})
			r.publish("@zz-scope/direct", stubRelease{version: "1.0.0"})
			r.publish("zz-parent", stubRelease{version: "1.0.0", deps: parentDeps})
			r.publish("zz-tool", stubRelease{version: "1.0.0"})
			// A second consumer pins another version of zz-child, so two versions are installed.
			r.publish("zz-child", stubRelease{version: "0.9.0"})
			r.publish("zz-second", stubRelease{version: "1.0.0", deps: map[string]string{"zz-child": "0.9.0"}})
			setup := func(t *testing.T) string {
				dir := filepath.Join(t.TempDir(), "zz-app")
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
				manifest := `{"name":"zz-app","version":"1.0.0","private":true,"dependencies":{"zz-parent":"^1.0.0","@zz-scope/direct":"1.0.0","zz-second":"1.0.0"},"devDependencies":{"zz-tool":"^1.0.0"}}`
				if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(manifest+"\n"), 0o644); err != nil {
					t.Fatal(err)
				}
				return dir
			}
			base := setup(t)
			if !runIn(t, base, env, install) {
				t.Fatal("initial install failed")
			}
			// Phase two: newer releases appear.
			r.publish("zz-child", stubRelease{version: "1.0.1"}, stubRelease{version: "2.0.0"})
			r.publish("zz-dot.js", stubRelease{version: "1.0.1"})
			r.publish("zz-other.lib", stubRelease{version: "1.0.1"})
			r.publish("@zz-scope/pkg", stubRelease{version: "1.0.1"})
			r.publish("@zz-scope/direct", stubRelease{version: "1.0.1"})
			r.publish("zz-parent", stubRelease{version: "1.1.0", deps: parentDeps})
			r.publish("zz-tool", stubRelease{version: "1.1.0"})
			fresh := func(t *testing.T) string {
				dir := setup(t)
				for _, name := range []string{"package.json", lockName} {
					if err := os.WriteFile(filepath.Join(dir, name), read(t, filepath.Join(base, name)), 0o644); err != nil {
						t.Fatal(err)
					}
				}
				return dir
			}
			// failures collects, per template, every way it did not do what the table promises.
			failures := map[Template][]string{TemplateInstall: nil, TemplateRefresh: nil, TemplateOverride: nil, TemplateOverrideScoped: nil,
				TemplateRemove: nil}
			fail := func(template Template, format string, args ...any) {
				failures[template] = append(failures[template], fmt.Sprintf(format, args...))
			}
			check := func(template Template, name string, commands []string, reason string, wantManifestEdit bool, lockWants []string,
				manifestWants [][]string) string {
				if reason != "" {
					fail(template, "%s produced no command: %s", name, reason)
					return ""
				}
				dir := fresh(t)
				beforeManifest, beforeLock := read(t, filepath.Join(dir, "package.json")), read(t, filepath.Join(dir, lockName))
				for _, line := range commands {
					if !runIn(t, dir, env, line) {
						fail(template, "%s: a command failed", name)
						return ""
					}
				}
				afterManifest, afterLock := read(t, filepath.Join(dir, "package.json")), read(t, filepath.Join(dir, lockName))
				changed := !bytes.Equal(beforeManifest, afterManifest)
				var decoded any
				if err := json.Unmarshal(afterManifest, &decoded); err == nil {
					afterManifest, _ = json.MarshalIndent(decoded, "", "  ")
				}
				t.Logf("%s %s: manifest rewritten %v (manifest_edit %v); lockfile changed %v", tool, name, changed, wantManifestEdit, !bytes.Equal(beforeLock, afterLock))
				if changed != wantManifestEdit {
					fail(template, "%s: manifest rewritten %v, the table says manifest_edit %v", name, changed, wantManifestEdit)
				}
				if bytes.Equal(beforeLock, afterLock) {
					fail(template, "%s: lockfile unchanged", name)
				}
				for _, want := range lockWants {
					if !bytes.Contains(afterLock, []byte(want)) {
						fail(template, "%s: lockfile lacks %s", name, want)
					}
				}
				for _, choices := range manifestWants {
					if !slices.ContainsFunc(choices, func(want string) bool { return bytes.Contains(afterManifest, []byte(want)) }) {
						fail(template, "%s: manifest lacks %v", name, choices)
					}
				}
				if len(r.foreign) > 0 {
					t.Fatalf("%d requests reached an address other than the stub", len(r.foreign))
				}
				return dir
			}
			refreshWant := []string{"zz-child@1.0.1", "zz-other.lib@1.0.1", "zz-tool@1.1.0"}
			if tool == "npm" {
				refreshWant = []string{`"version": "1.0.1"`, `"version": "1.1.0"`}
			}
			// The refresh set may name a declared dependency (zz-tool) beside transitive ones; a
			// rewritten declared range would make the template unconfirmed.
			commands, reason := cc.refreshCommand([]string{"zz-other.lib", "zz-child", "zz-tool"})
			check(TemplateRefresh, "refresh", commands, reason, false, refreshWant, nil)
			s := &subject{name: "zz-parent", section: "dependencies", declared: "^1.0.0", manifest: "package.json"}
			commands, reason = cc.installCommand(s, "1.1.0", ".")
			check(TemplateInstall, "install", commands, reason, true, []string{"1.1.0"}, [][]string{{`"zz-parent": "^1.1.0"`, `"zz-parent": "1.1.0"`}})
			s = &subject{name: "@zz-scope/direct", section: "dependencies", declared: "1.0.0", manifest: "package.json"}
			commands, reason = cc.installCommand(s, "1.0.1", ".")
			check(TemplateInstall, "install-exact-scoped", commands, reason, true, []string{"1.0.1"}, [][]string{{`"@zz-scope/direct": "1.0.1"`}})
			s = &subject{name: "zz-tool", section: "devDependencies", declared: "^1.0.0", manifest: "package.json"}
			commands, reason = cc.installCommand(s, "1.1.0", ".")
			check(TemplateInstall, "install-dev", commands, reason, true, []string{"1.1.0"}, [][]string{{`"zz-tool": "^1.1.0"`, `"zz-tool": "1.1.0"`}})
			commands, reason = cc.overrideCommands([][2]string{{"zz-child", "2.0.0"}, {"zz-dot.js", "1.0.1"}, {"@zz-scope/pkg", "1.0.1"}})
			if dir := check(TemplateOverride, "override", commands, reason, true, []string{"2.0.0"},
				[][]string{{`"zz-dot.js": "1.0.1"`}, {`"@zz-scope/pkg": "1.0.1"`}, {`"zz-child": "2.0.0"`}}); dir != "" {
				t.Setenv("HOME", home)
				t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
				if !run.ReadOnlyConfigAccepted(tool, dir) {
					fail(TemplateOverride, "override: the tree does not pass the configuration gate")
				}
			}
			// The version-scoped key must force only the copies at that version.
			commands, reason = cc.scopedOverrideCommands([]OverrideMove{{Name: "zz-child", From: "1.0.0", To: "2.0.0"}})
			if dir := check(TemplateOverrideScoped, "override-scoped", commands, reason, true, []string{"2.0.0"}, [][]string{{`"zz-child@1.0.0": "2.0.0"`}}); dir != "" {
				versions := installedVersions(t, tool, filepath.Join(dir, lockName), "zz-child")
				if !slices.Contains(versions, "2.0.0") || !slices.Contains(versions, "0.9.0") || slices.Contains(versions, "1.0.0") {
					fail(TemplateOverrideScoped, "override-scoped: installed zz-child versions %v, want 2.0.0 and 0.9.0 only", versions)
				}
				t.Logf("%s override-scoped: installed zz-child versions %v", tool, versions)
				if !run.ReadOnlyConfigAccepted(tool, dir) {
					fail(TemplateOverrideScoped, "override-scoped: the tree does not pass the configuration gate")
				}
			}
			// The remove template must drop the declaration and its locked copy, and nothing else.
			s = &subject{name: "zz-tool", section: "devDependencies", declared: "^1.0.0", manifest: "package.json"}
			commands, reason = cc.removeCommand(s, ".")
			if dir := check(TemplateRemove, "remove", commands, reason, true, nil, [][]string{{`"zz-parent"`}}); dir != "" {
				manifest, lockfile := read(t, filepath.Join(dir, "package.json")), read(t, filepath.Join(dir, lockName))
				if bytes.Contains(manifest, []byte(`"zz-tool"`)) || len(installedVersions(t, tool, filepath.Join(dir, lockName), "zz-tool")) > 0 {
					fail(TemplateRemove, "remove: zz-tool is still declared or locked")
				}
				if !bytes.Contains(lockfile, []byte("zz-parent")) {
					fail(TemplateRemove, "remove: another dependency left the lockfile")
				}
			}
			major, _ := toolMajor(version)
			for _, template := range []Template{TemplateInstall, TemplateRefresh, TemplateOverride, TemplateOverrideScoped, TemplateRemove} {
				problems := failures[template]
				switch {
				case len(problems) == 0:
					t.Logf("%s %s template: passed on major %d", tool, template, major)
				case confirmed.allows(tool, version, template):
					t.Errorf("%s %s template is confirmed for major %d but fails: %v", tool, template, major, problems)
				default:
					t.Logf("%s %s template: template_unverified: %v", tool, template, problems)
				}
			}
		})
	}
}
