//go:build unix

package digest

import (
	"bufio"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/testprogram"
)

// The isolation of the Yarn harness (specification audit/22, D-2): the tools it starts, the
// environment and temporary home of every process, the sandbox profile and the preconditions.

// yarnTools are the programs the shims start and the Yarn releases they run.
type yarnTools struct {
	corepack, npm, node, sandbox string
	userCache                    string         // the user's Corepack cache, only read
	release                      map[int]string // line to the release folder in the user's cache
	version                      map[int]string // line to the release version
}

// userCorepackCache is COREPACK_HOME when set, else Corepack's default folder.
func userCorepackCache() string {
	if dir := os.Getenv("COREPACK_HOME"); dir != "" {
		return dir
	}
	if dir := os.Getenv("XDG_CACHE_HOME"); dir != "" {
		return filepath.Join(dir, "node", "corepack")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".cache", "node", "corepack")
}

// findYarnTools finds the newest cached release of each line, the programs on PATH and
// sandbox-exec. It runs nothing. A missing line fails the test with its name (AC1, halt
// condition 3); a missing sandbox-exec fails it too, because the harness runs only sandboxed.
func findYarnTools(t *testing.T) yarnTools {
	t.Helper()
	tools := yarnTools{userCache: userCorepackCache(), release: map[int]string{}, version: map[int]string{}}
	entries, _ := os.ReadDir(filepath.Join(tools.userCache, "v1", "yarn"))
	for _, entry := range entries {
		v := entry.Name()
		major, ok := toolMajor(v)
		dir := filepath.Join(tools.userCache, "v1", "yarn", v)
		if _, err := os.Stat(filepath.Join(dir, ".corepack")); err != nil || !ok || !model.IsVersion(v) || !slices.Contains(yarnLines, major) {
			continue
		}
		if tools.version[major] == "" || model.CompareVersions(v, tools.version[major]) > 0 {
			tools.version[major], tools.release[major] = v, dir
		}
	}
	var missing []string
	for _, line := range yarnLines {
		if tools.version[line] == "" {
			missing = append(missing, fmt.Sprintf("Yarn %d: no %d.x release in the Corepack cache", line, line))
		}
	}
	for name, dst := range map[string]*string{"corepack": &tools.corepack, "npm": &tools.npm, "node": &tools.node} {
		found, err := exec.LookPath(name)
		if err != nil {
			missing = append(missing, name+" is not on PATH")
		}
		*dst = found
	}
	if len(missing) > 0 {
		slices.Sort(missing)
		t.Fatalf("HALT (3): %s; nothing is downloaded", strings.Join(missing, "; "))
	}
	if runtime.GOOS != "darwin" {
		t.Fatalf("the Yarn harness runs only on macOS, under sandbox-exec; %s has no sandbox it uses, so nothing ran", runtime.GOOS)
	}
	if _, err := os.Stat("/usr/bin/sandbox-exec"); err != nil {
		t.Fatalf("the Yarn harness runs only under sandbox-exec: %v; nothing ran", err)
	}
	tools.sandbox = "/usr/bin/sandbox-exec"
	return tools
}

// cacheListing lists a folder's files and folders with their sizes, modes and modification
// times, so a change to the user's Corepack cache shows (AC2).
func cacheListing(dir string) string {
	var lines []string
	_ = filepath.WalkDir(dir, func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			lines = append(lines, file+" "+err.Error())
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(dir, file)
		lines = append(lines, fmt.Sprintf("%s\t%d\t%v\t%d", rel, info.Size(), info.Mode(), info.ModTime().UnixNano()))
		return nil
	})
	return strings.Join(lines, "\n")
}

// sandboxProfile denies network connections other than to the stub's port on the loopback
// address, and file writes outside root and to the home's shims and the profile itself. A later
// rule wins over an earlier one. yarnEnv refuses a root that would need quoting.
func sandboxProfile(root, home, port string) string {
	return `(version 1)
(allow default)
(deny network-outbound)
(allow network-outbound (remote ip "localhost:` + port + `"))
(deny file-write*)
(allow file-write* (subpath "` + root + `") (literal "/dev/null") (literal "/dev/tty") (literal "/dev/dtracehelper") (regex #"^/dev/fd/"))
(deny file-write* (subpath "` + filepath.Join(home, "bin") + `") (literal "` + filepath.Join(home, "sandbox.sb") + `"))
`
}

// shellSafe reports whether a path can be written inside the shims' single quotes and the
// profile's double quotes as it is.
func shellSafe(path string) bool {
	return path != "" && !strings.ContainsAny(path, "'\"\\\n")
}

// yarnEnv builds the whole environment and the temporary home of every Yarn, Corepack and npm
// process of a line (D-2): the canaries and every case. Nothing is inherited but PATH, and the
// shim directory comes first on it. registry is the line's registry, proxy the stub, which every
// line uses as its proxy.
func yarnEnv(t *testing.T, root string, line int, registry, proxy string, tools yarnTools) (env []string, home string) {
	t.Helper()
	proxyURL, err := url.Parse(proxy)
	if err != nil || proxyURL.Port() == "" {
		t.Fatalf("the proxy %q names no port", proxy)
	}
	for _, p := range []string{root, tools.corepack, tools.npm, tools.node, tools.sandbox} {
		if !shellSafe(p) {
			t.Fatalf("the path %q is empty or would need quoting; nothing ran", p)
		}
	}
	home, err = os.MkdirTemp(root, fmt.Sprintf("home-%d-", line))
	if err != nil {
		t.Fatal(err)
	}
	sub := func(parts ...string) string { return filepath.Join(append([]string{home}, parts...)...) }
	for _, dir := range []string{"tmp", "config", "cache", "data", "state", "yarn-cache", "yarn-global", "bin", "corepack/v1/yarn"} {
		if err := os.MkdirAll(sub(dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// Yarn runs from a private copy of the cached release; the user's cache is only read.
	if err := os.CopyFS(sub("corepack", "v1", "yarn", tools.version[line]), os.DirFS(tools.release[line])); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sub("sandbox.sb"), []byte(sandboxProfile(root, home, proxyURL.Port())), 0o644); err != nil {
		t.Fatal(err)
	}
	prefix := tools.sandbox + " -f '" + sub("sandbox.sb") + "' "
	shims := map[string]string{
		"yarn": "exec " + prefix + "'" + tools.corepack + "' yarn@" + tools.version[line] + ` "$@"`,
		"npm":  "exec " + prefix + "'" + tools.npm + `' "$@"`,
	}
	for name, body := range shims {
		testprogram.Write(t, sub("bin", name), []byte("#!/bin/sh\n"+body+"\n"))
	}
	if line == 1 {
		// Yarn 1 reads its registry and proxy from the home .yarnrc; Yarn 4 reads neither file.
		yarnrc := fmt.Sprintf("registry %q\nhttps-proxy %q\nproxy %q\ndisable-self-update-check true\nignore-scripts true\n",
			registry, proxy, proxy)
		if err := os.WriteFile(sub(".yarnrc"), []byte(yarnrc), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	env = []string{
		"PATH=" + sub("bin") + string(os.PathListSeparator) + os.Getenv("PATH"),
		"HOME=" + home,
		"XDG_CONFIG_HOME=" + sub("config"),
		"XDG_CACHE_HOME=" + sub("cache"),
		"XDG_DATA_HOME=" + sub("data"),
		"XDG_STATE_HOME=" + sub("state"),
		"TMPDIR=" + sub("tmp"),
		"TMP=" + sub("tmp"),
		"TEMP=" + sub("tmp"),
		"CI=true",
		"COREPACK_HOME=" + sub("corepack"),
		"COREPACK_ENABLE_NETWORK=0",
		"COREPACK_ENABLE_DOWNLOAD_PROMPT=0",
		"COREPACK_ENABLE_AUTO_PIN=0",
		"COREPACK_ENABLE_STRICT=0",
		"COREPACK_DEFAULT_TO_LATEST=0",
	}
	env = append(env, npmSettings(t, home, registry, proxy)...)
	env = append(env, "npm_config_proxy="+proxy, "HTTPS_PROXY="+proxy, "npm_config_ignore_scripts=true")
	switch line {
	case 1:
		env = append(env, "YARN_CACHE_FOLDER="+sub("yarn-cache"))
	default:
		env = append(env,
			"YARN_GLOBAL_FOLDER="+sub("yarn-global"),
			"YARN_CACHE_FOLDER="+sub("yarn-cache"),
			"YARN_ENABLE_GLOBAL_CACHE=0",
			"YARN_NPM_REGISTRY_SERVER="+strings.TrimSuffix(registry, "/"),
			"YARN_UNSAFE_HTTP_WHITELIST=127.0.0.1",
			"YARN_HTTPS_PROXY="+proxy,
			"YARN_HTTP_PROXY="+proxy,
			"YARN_ENABLE_SCRIPTS=0",
			"YARN_ENABLE_TELEMETRY=0",
		)
	}
	return env, home
}

// checkAncestors fails when an ancestor of the scratch directory holds a Yarn or npm settings
// file, a package.json or a yarn.lock, or Yarn 1's system files exist (halt condition 4).
func checkAncestors(dir string) error {
	dirs := []string{dir}
	if real, err := filepath.EvalSymlinks(dir); err == nil && real != dir {
		dirs = append(dirs, real)
	}
	for _, d := range dirs {
		for p := filepath.Dir(d); ; p = filepath.Dir(p) {
			for _, name := range []string{".yarnrc", ".yarnrc.yml", ".npmrc", "package.json", "yarn.lock"} {
				if _, err := os.Lstat(filepath.Join(p, name)); err == nil {
					return fmt.Errorf("HALT (4): %s holds %s", p, name)
				}
			}
			if p == filepath.Dir(p) {
				break
			}
		}
	}
	for _, file := range []string{"/etc/yarnrc", "/etc/yarn/config"} {
		if _, err := os.Lstat(file); err == nil {
			return fmt.Errorf("HALT (4): %s exists", file)
		}
	}
	return nil
}

// TestYarnEnv checks the environment of a harness process without starting one (AC2).
func TestYarnEnv(t *testing.T) {
	root := t.TempDir()
	release := filepath.Join(root, "release")
	if err := os.MkdirAll(release, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(release, ".corepack"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	tools := yarnTools{corepack: "/opt/corepack", npm: "/opt/npm", node: "/opt/node", sandbox: "/usr/bin/sandbox-exec",
		release: map[int]string{1: release, 4: release}, version: map[int]string{1: "1.22.22", 4: "4.19.0"}}
	const proxy = "http://127.0.0.1:9"
	for _, line := range yarnLines {
		env, home := yarnEnv(t, root, line, proxy+"/", proxy, tools)
		vars := map[string]string{}
		for _, kv := range env {
			k, v, _ := strings.Cut(kv, "=")
			if _, dup := vars[k]; dup {
				t.Errorf("Yarn %d: %s set twice", line, k)
			}
			vars[k] = v
		}
		for _, k := range []string{"HOME", "TMPDIR", "TMP", "TEMP", "COREPACK_HOME", "XDG_CONFIG_HOME", "XDG_CACHE_HOME", "npm_config_userconfig",
			"npm_config_globalconfig", "npm_config_cache"} {
			if v := vars[k]; v != home && !strings.HasPrefix(v, home+string(filepath.Separator)) {
				t.Errorf("Yarn %d: %s=%q is outside the temporary home", line, k, v)
			}
		}
		for _, k := range []string{"npm_config_https_proxy", "npm_config_proxy", "HTTPS_PROXY"} {
			if vars[k] != proxy {
				t.Errorf("Yarn %d: %s=%q", line, k, vars[k])
			}
		}
		if !strings.HasPrefix(vars["PATH"], filepath.Join(home, "bin")+string(os.PathListSeparator)) {
			t.Errorf("Yarn %d: the shims are not first on PATH", line)
		}
		// Every variable is one yarnEnv sets itself: nothing else is inherited.
		keys := []string{"PATH", "HOME", "XDG_CONFIG_HOME", "XDG_CACHE_HOME", "XDG_DATA_HOME", "XDG_STATE_HOME", "TMPDIR", "TMP", "TEMP", "CI",
			"COREPACK_HOME", "COREPACK_ENABLE_NETWORK", "COREPACK_ENABLE_DOWNLOAD_PROMPT", "COREPACK_ENABLE_AUTO_PIN", "COREPACK_ENABLE_STRICT",
			"COREPACK_DEFAULT_TO_LATEST", "npm_config_userconfig", "npm_config_globalconfig", "npm_config_cache", "npm_config_registry",
			"npm_config_https_proxy", "npm_config_update_notifier", "npm_config_audit", "npm_config_fund", "npm_config_prefer_online",
			"npm_config_manage_package_manager_versions", "npm_config_minimum_release_age", "npm_config_proxy", "HTTPS_PROXY",
			"npm_config_ignore_scripts", "YARN_CACHE_FOLDER"}
		if line == 4 {
			keys = append(keys, "YARN_GLOBAL_FOLDER", "YARN_ENABLE_GLOBAL_CACHE", "YARN_NPM_REGISTRY_SERVER", "YARN_UNSAFE_HTTP_WHITELIST",
				"YARN_HTTPS_PROXY", "YARN_HTTP_PROXY", "YARN_ENABLE_SCRIPTS", "YARN_ENABLE_TELEMETRY")
		}
		if got := slices.Sorted(maps.Keys(vars)); !slices.Equal(got, slices.Sorted(slices.Values(keys))) {
			t.Errorf("Yarn %d: environment variables %q, want %q", line, got, slices.Sorted(slices.Values(keys)))
		}
		want := map[string]string{"CI": "true", "COREPACK_ENABLE_NETWORK": "0", "COREPACK_ENABLE_DOWNLOAD_PROMPT": "0",
			"COREPACK_ENABLE_AUTO_PIN": "0", "COREPACK_ENABLE_STRICT": "0", "COREPACK_DEFAULT_TO_LATEST": "0"}
		if line == 4 {
			berry := map[string]string{"YARN_HTTPS_PROXY": proxy, "YARN_HTTP_PROXY": proxy, "YARN_NPM_REGISTRY_SERVER": proxy,
				"YARN_ENABLE_SCRIPTS": "0", "YARN_ENABLE_TELEMETRY": "0", "YARN_ENABLE_GLOBAL_CACHE": "0"}
			for k, v := range berry {
				want[k] = v
			}
		} else {
			yarnrc := string(read(t, filepath.Join(home, ".yarnrc")))
			for _, setting := range []string{`registry "` + proxy + `/"`, `https-proxy "` + proxy + `"`, `proxy "` + proxy + `"`, "ignore-scripts true"} {
				if !strings.Contains(yarnrc, setting) {
					t.Errorf("Yarn 1: .yarnrc lacks %s", setting)
				}
			}
		}
		for k, v := range want {
			if vars[k] != v {
				t.Errorf("Yarn %d: %s=%q, want %q", line, k, vars[k], v)
			}
		}
		shim := string(read(t, filepath.Join(home, "bin", "yarn")))
		if !strings.Contains(shim, "sandbox-exec -f") || !strings.Contains(shim, "yarn@"+tools.version[line]) {
			t.Errorf("Yarn %d: shim %q", line, shim)
		}
		if _, err := os.Stat(filepath.Join(home, "corepack", "v1", "yarn", tools.version[line], ".corepack")); err != nil {
			t.Errorf("Yarn %d: the release is not in the private Corepack home: %v", line, err)
		}
		profile := string(read(t, filepath.Join(home, "sandbox.sb")))
		for _, rule := range []string{`(allow network-outbound (remote ip "localhost:9"))`, `(allow file-write* (subpath "` + root + `")`,
			`(deny file-write* (subpath "` + filepath.Join(home, "bin") + `") (literal "` + filepath.Join(home, "sandbox.sb") + `"))`} {
			if !strings.Contains(profile, rule) {
				t.Errorf("Yarn %d: the sandbox profile lacks %s", line, rule)
			}
		}
		if strings.Contains(profile, "localhost:*") || strings.Index(profile, "(deny file-write* (subpath") < strings.Index(profile, "(allow file-write*") {
			t.Errorf("Yarn %d: the sandbox profile allows any loopback port or does not deny the shims last:\n%s", line, profile)
		}
	}
	for path, safe := range map[string]bool{"/tmp/a b/c": true, "/tmp/it's": false, `/tmp/a"b`: false, `/tmp/a\b`: false, "": false} {
		if shellSafe(path) != safe {
			t.Errorf("shellSafe(%q) = %v", path, !safe)
		}
	}
}

// TestYarnStubRefuses sends the stub CONNECTs and proxy-form requests for other hosts, and
// requests for its own origin: only its own are served, and a refused request outside a canary
// halts the line (AC2).
func TestYarnStubRefuses(t *testing.T) {
	stub := newStubRegistry(t)
	stub.Publish("zz-child", stubRelease{Version: "1.0.0"})
	host, port, _ := net.SplitHostPort(stub.Host())
	next, _ := strconv.Atoi(port)
	connect := func(target, hostHeader string) string {
		return "CONNECT " + target + " HTTP/1.1\r\nHost: " + hostHeader + "\r\n\r\n"
	}
	refused := []struct{ request, recorded string }{
		{connect("registry.example.invalid:443", "registry.example.invalid:443"), canaryRequest},
		{"GET http://registry.example.invalid/zz-child HTTP/1.1\r\nHost: registry.example.invalid\r\nConnection: close\r\n\r\n",
			"GET registry.example.invalid"},
		// The tunnel is for the stub's exact host and port: another name for the loopback address,
		// another port or a Host header that names the stub opens nothing.
		{connect("localhost:"+port, "localhost:"+port), "CONNECT localhost:" + port},
		{connect("[::1]:"+port, "[::1]:"+port), "CONNECT [::1]:" + port},
		{connect("0.0.0.0:"+port, "0.0.0.0:"+port), "CONNECT 0.0.0.0:" + port},
		{connect(net.JoinHostPort(host, strconv.Itoa(next+1)), stub.Host()), "CONNECT " + net.JoinHostPort(host, strconv.Itoa(next+1))},
		{connect("evil.invalid:443", stub.Host()), "CONNECT evil.invalid:443"},
	}
	var want []string
	for _, c := range refused {
		conn, reader := dialStub(t, stub)
		_, _ = conn.Write([]byte(c.request))
		if status, _ := reader.ReadString('\n'); !strings.Contains(status, "403") {
			t.Errorf("%q: %s", c.request, strings.TrimSpace(status))
		}
		want = append(want, c.recorded)
	}
	conn, reader := dialStub(t, stub)
	_, _ = conn.Write([]byte("GET " + stub.URL() + "/zz-child HTTP/1.1\r\nHost: " + stub.Host() + "\r\nConnection: close\r\n\r\n"))
	if status, _ := reader.ReadString('\n'); !strings.Contains(status, "200") {
		t.Errorf("proxy-form request for the stub: %s", status)
	}
	foreign := stub.TakeForeign()
	if !slices.Equal(foreign, want) {
		t.Errorf("refused %q, want %q", foreign, want)
	}
	if proxied, _, _ := stub.Forms(); proxied != 1 {
		t.Errorf("%d own-origin requests in proxy form, want 1", proxied)
	}
	// A CONNECT to the stub's own origin is tunneled back to it, which serves its own Host only.
	conn, reader = dialStub(t, stub)
	_, _ = conn.Write([]byte(connect(stub.Host(), stub.Host())))
	if status, _ := reader.ReadString('\n'); !strings.Contains(status, "200") {
		t.Fatalf("CONNECT to the stub: %s", status)
	}
	_, _ = reader.ReadString('\n')
	through := func(hostHeader string) int {
		_, _ = conn.Write([]byte("GET /zz-child HTTP/1.1\r\nHost: " + hostHeader + "\r\n\r\n"))
		resp, err := http.ReadResponse(reader, nil)
		if err != nil {
			t.Fatalf("a request through the tunnel: %v", err)
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
		return resp.StatusCode
	}
	if status := through(stub.Host()); status != http.StatusOK {
		t.Errorf("a request for the stub through the tunnel: %d", status)
	}
	if status := through("other.invalid"); status != http.StatusForbidden {
		t.Errorf("a request for another host through the tunnel: %d", status)
	}
	if _, _, tunneled := stub.Forms(); tunneled != 1 {
		t.Errorf("%d tunneled CONNECTs, want 1", tunneled)
	}
	if got := stub.TakeForeign(); !slices.Equal(got, []string{"GET other.invalid"}) {
		t.Errorf("refused through the tunnel %q, want GET other.invalid", got)
	}
	checkForeignHalt(t, foreign)
}

// dialStub opens a connection to the stub that the test's cleanup closes.
func dialStub(t *testing.T, stub *stubRegistry) (net.Conn, *bufio.Reader) {
	t.Helper()
	conn, err := net.Dial("tcp", stub.Host())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn, bufio.NewReader(conn)
}

// checkForeignHalt checks the halt conditions refused requests raise.
func checkForeignHalt(t *testing.T, foreign []string) {
	t.Helper()
	if halt := foreignHalt(foreign, false); !strings.HasPrefix(halt, "HALT (2)") {
		t.Errorf("a refused request in a case: %q", halt)
	}
	if halt := foreignHalt(foreign[:1], true); halt != "" {
		t.Errorf("a canary's CONNECT: %q", halt)
	}
	if halt := foreignHalt(nil, true); !strings.HasPrefix(halt, "HALT (1)") {
		t.Errorf("a canary that reached nothing: %q", halt)
	}
	if halt := foreignHalt(foreign, true); !strings.HasPrefix(halt, "HALT (2)") {
		t.Errorf("a canary with another request: %q", halt)
	}
}
