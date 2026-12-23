package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/cachedir"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/publisher"
	"github.com/zazzcode/zazzles/audit/internal/run"
	"github.com/zazzcode/zazzles/audit/internal/sysenv"
)

// TestMain isolates every test in this package from the developer's environment: no test
// reads an API key, a token or ZAZZLES_AUDIT_CACHE from it, and the default shared cache is a fresh
// empty directory for every command, so no test reads or writes os.UserCacheDir(). A test
// that needs a shared cache sets ZAZZLES_AUDIT_CACHE or passes --cache-dir.
func TestMain(m *testing.M) {
	os.Exit(runIsolated(m))
}

func runIsolated(m *testing.M) int {
	for _, name := range []string{"NVD_API_KEY", publisher.TokenVar, cachedir.EnvVar} {
		if err := os.Unsetenv(name); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
	}
	base, err := os.MkdirTemp("", "zazzles-audit-test-cache-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer os.RemoveAll(base)
	defer func() {
		for _, dir := range []string{largeGraph.dir, builtAudit.dir} {
			if dir != "" {
				os.RemoveAll(dir)
			}
		}
	}()
	// Fake npm and pnpm tools have no installation files; no test reads the machine's own.
	run.ResolveInstallConfig = func(sysenv.Vars, string, string, string) ([]string, bool) { return nil, true }
	userCacheDir = func() (string, error) { return os.MkdirTemp(base, "user-") }
	return m.Run()
}

// withoutRunRecord removes the run's timings and cache use, and the lifecycle replay marker,
// from raw/run.json. They describe the run, not its evidence, so goldens and replays compare
// the rest byte for byte.
func withoutRunRecord(t *testing.T, data []byte) []byte {
	t.Helper()
	m, err := readManifest(data)
	if err != nil {
		t.Fatal(err)
	}
	m.Timings, m.Cache, m.LifecycleReplayedBy = nil, nil, ""
	var out bytes.Buffer
	e := json.NewEncoder(&out)
	e.SetIndent("", "  ")
	if err := e.Encode(m); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// auditStubs serves advisory captures and a generic npm registry, counting requests by source
// and the most requests in flight at once. advance, when set, moves an injected clock by the
// time each request "takes".
type auditStubs struct {
	services *capturedServices
	mu       sync.Mutex
	counts   map[string]int
	urls     []string
	inFlight int
	peak     int
	advance  func(source string)
	fail     func(*http.Request)
}

func newAuditStubs(t *testing.T) *auditStubs {
	return &auditStubs{services: fixtureServices(t), counts: map[string]int{}}
}

func stubSource(req *http.Request) string {
	switch req.URL.Host {
	case "api.osv.dev":
		return "osv"
	case "services.nvd.nist.gov":
		return "nvd"
	case "www.cisa.gov":
		return "kev"
	case "api.first.org":
		return "epss"
	default:
		return "registry"
	}
}

func (s *auditStubs) roundTrip(req *http.Request) (*http.Response, error) {
	if s.fail != nil {
		s.fail(req)
	}
	source := stubSource(req)
	s.mu.Lock()
	s.counts[source]++
	s.urls = append(s.urls, req.Method+" "+req.URL.String())
	s.inFlight++
	s.peak = max(s.peak, s.inFlight)
	if s.advance != nil {
		s.advance(source)
	}
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.inFlight--
		s.mu.Unlock()
	}()
	// Give concurrent requests a chance to overlap; nothing measures this pause.
	time.Sleep(200 * time.Microsecond)
	switch {
	case source == "registry":
		return genericPackument(req)
	case req.Method == http.MethodPost && req.URL.Path == "/v1/query":
		return releaseReply([]byte(`{"vulns":[]}`))
	default:
		return s.services.RoundTrip(req)
	}
}

func (s *auditStubs) env() Env {
	env := testEnv()
	useServices(&env, s.services)
	env.advisoryTransport = adviceTransport(s.roundTrip)
	env.packageTransport = adviceTransport(s.roundTrip)
	return env
}

func (s *auditStubs) snapshot() map[string]int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return maps.Clone(s.counts)
}

func (s *auditStubs) total() int {
	n := 0
	for _, v := range s.snapshot() {
		n += v
	}
	return n
}

func (s *auditStubs) reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.counts, s.urls = map[string]int{}, nil
}

// genericPackument answers every npm name with two releases and canonical tarballs.
func genericPackument(req *http.Request) (*http.Response, error) {
	name, err := url.PathUnescape(strings.TrimPrefix(req.URL.EscapedPath(), "/"))
	if err != nil {
		return nil, err
	}
	base := name[strings.LastIndex(name, "/")+1:]
	releases := map[string]any{}
	times := map[string]string{}
	for i, version := range []string{"1.0.0", "99.0.0"} {
		releases[version] = map[string]any{"name": name, "version": version, "dependencies": map[string]string{},
			"dist": map[string]string{"tarball": "https://registry.npmjs.org/" + name + "/-/" + base + "-" + version + ".tgz"}}
		times[version] = fixedTime.AddDate(-1+i, 0, 0).Format(time.RFC3339)
	}
	data, _ := json.Marshal(map[string]any{"name": name, "versions": releases, "time": times})
	return releaseReply(data)
}

func runManifest(t *testing.T, out string) manifest {
	t.Helper()
	m, err := readManifest(get(t, filepath.Join(out, "raw", "run.json")))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// withoutVolatile drops generated_at and fetched_at values, the only fields a warm run may change.
func withoutVolatile(t *testing.T, data []byte) []byte {
	t.Helper()
	var value any
	if err := json.Unmarshal(data, &value); err != nil {
		t.Fatal(err)
	}
	var walk func(any)
	walk = func(item any) {
		switch v := item.(type) {
		case map[string]any:
			delete(v, "generated_at")
			delete(v, "fetched_at")
			for _, child := range v {
				walk(child)
			}
		case []any:
			for _, child := range v {
				walk(child)
			}
		}
	}
	walk(value)
	out, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func cacheSource(m manifest, name string) model.RunCacheSource {
	if m.Cache != nil {
		for _, source := range m.Cache.Sources {
			if source.Name == name {
				return source
			}
		}
	}
	return model.RunCacheSource{Name: "missing"}
}

func TestSharedCacheSecondRunMakesNoRequests(t *testing.T) {
	parallel(t)
	setenv(t, "NVD_API_KEY", "test-capture-key")
	fakeTools(t, "pnpm")
	stubs := newAuditStubs(t)
	env := stubs.env()
	dir := t.TempDir()
	target := cloneFixture(t, dir, "pnpm/vuln-nextjs")
	cache := filepath.Join(dir, "cache")
	first, second := filepath.Join(dir, "first"), filepath.Join(dir, "second")
	args := []string{"run", "--target", target, "--cache-dir", cache, "--remediation-facts", "--package-freshness"}
	expect(t, 0, env, append(args, "--out", first)...)
	warm := stubs.snapshot()
	if warm["osv"] == 0 || warm["nvd"] == 0 || warm["epss"] == 0 || warm["kev"] != 1 || warm["registry"] == 0 {
		t.Fatalf("first run did not use every source: %v", warm)
	}
	stubs.reset()
	expect(t, 0, env, append(args, "--out", second)...)
	if n := stubs.total(); n != 0 {
		t.Fatalf("second run made %d requests: %v", n, stubs.urls)
	}
	t.Logf("first run requests %v; second run requests %d", warm, stubs.total())
	for _, name := range []string{"findings.json", companionName} {
		a, b := get(t, filepath.Join(first, name)), get(t, filepath.Join(second, name))
		if !bytes.Equal(withoutVolatile(t, a), withoutVolatile(t, b)) {
			t.Errorf("%s differs beyond generated_at and fetched_at", name)
		}
	}
	m := runManifest(t, second)
	for _, name := range []string{"osv", "nvd", "epss", "kev", "registry"} {
		if s := cacheSource(m, name); s.Requests != 0 || s.Hits == 0 || s.OldestHitAgeS == nil {
			t.Errorf("%s: unexpected cache record %+v", name, s)
		}
	}
	if s := cacheSource(m, "nvd"); s.Keyed == nil || !*s.Keyed {
		t.Error("keyed NVD run not recorded")
	}
}

func TestSharedCacheAgeLimits(t *testing.T) {
	parallel(t)
	setenv(t, "NVD_API_KEY", "test-capture-key")
	fakeTools(t, "pnpm")
	sources := []string{"osv", "nvd", "epss", "kev", "registry"}
	all := map[string]bool{"osv": true, "nvd": true, "epss": true, "kev": true, "registry": true}
	for _, tc := range []struct {
		name  string
		age   time.Duration
		flags []string
		// refetched lists the sources expected to make their full request count again.
		refetched map[string]bool
	}{
		{"inside every limit", time.Hour, nil, map[string]bool{}},
		{"past 24 hours, NVD still fresh", 25 * time.Hour, nil, map[string]bool{"osv": true, "epss": true, "kev": true, "registry": true}},
		{"past the NVD limit", 169 * time.Hour, nil, all},
		{"explicit max age applies to NVD", 3 * time.Hour, []string{"--max-age", "2h"}, all},
		{"explicit max age keeps fresh entries", time.Hour, []string{"--max-age", "200h"}, map[string]bool{}},
		{"max age zero fetches everything", 0, []string{"--max-age", "0"}, all},
	} {
		t.Run(tc.name, func(t *testing.T) {
			parallel(t)
			stubs := newAuditStubs(t)
			env := stubs.env()
			dir := t.TempDir()
			target := cloneFixture(t, dir, "pnpm/vuln-nextjs")
			cache := filepath.Join(dir, "cache")
			args := []string{"run", "--target", target, "--cache-dir", cache, "--package-freshness"}
			expect(t, 0, env, append(args, "--out", filepath.Join(dir, "warm"))...)
			full := stubs.snapshot()
			stubs.reset()
			env.Now = func() time.Time { return fixedTime.Add(tc.age) }
			expect(t, 0, env, append(append(args, tc.flags...), "--out", filepath.Join(dir, "again"))...)
			got := stubs.snapshot()
			for _, source := range sources {
				want := 0
				if tc.refetched[source] {
					want = full[source]
				}
				if got[source] != want || full[source] == 0 {
					t.Errorf("%s after %v %v: %d requests, want %d (warm run %d)", source, tc.age, tc.flags, got[source], want, full[source])
				}
			}
		})
	}
	t.Run("no-cache reads and writes nothing", func(t *testing.T) {
		parallel(t)
		stubs := newAuditStubs(t)
		env := stubs.env()
		dir := t.TempDir()
		target := cloneFixture(t, dir, "pnpm/vuln-nextjs")
		cache := filepath.Join(dir, "cache")
		args := []string{"run", "--target", target, "--cache-dir", cache, "--package-freshness"}
		expect(t, 0, env, append(args, "--out", filepath.Join(dir, "warm"))...)
		full := stubs.total()
		before := cacheTree(t, cache)
		stubs.reset()
		expect(t, 0, env, append(args, "--no-cache", "--out", filepath.Join(dir, "again"))...)
		if got := stubs.total(); got != full {
			t.Fatalf("--no-cache made %d requests, want %d", got, full)
		}
		if after := cacheTree(t, cache); !maps.EqualFunc(before, after, bytes.Equal) {
			t.Fatal("--no-cache changed the cache directory")
		}
		empty := filepath.Join(dir, "unused")
		expect(t, 0, env, "run", "--target", target, "--cache-dir", empty, "--no-cache", "--out", filepath.Join(dir, "third"))
		if _, err := os.Stat(empty); !os.IsNotExist(err) {
			t.Fatal("--no-cache created the cache directory")
		}
	})
}

func cacheTree(t *testing.T, dir string) map[string][]byte {
	t.Helper()
	files := map[string][]byte{}
	err := filepath.WalkDir(dir, func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dir, name)
		files[filepath.ToSlash(rel)] = get(t, name)
		return nil
	})
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return files
}

func TestRunRecordTimingsAndCache(t *testing.T) {
	parallel(t)
	fakeTools(t, "pnpm")
	stubs := newAuditStubs(t)
	env := stubs.env()
	var clock atomic.Int64
	now := func() time.Time { return fixedTime.Add(time.Duration(clock.Load())) }
	env.Now = now
	// Advisory lookups take a second each, registry fetches and package advisory queries a
	// tenth of a second; nothing else moves the injected clock.
	var advisoryMS, captureMS atomic.Int64
	stubs.advance = func(source string) {
		if source == "registry" || strings.HasSuffix(stubs.urls[len(stubs.urls)-1], "/v1/query") {
			clock.Add(int64(100 * time.Millisecond))
			captureMS.Add(100)
			return
		}
		clock.Add(int64(time.Second))
		advisoryMS.Add(1000)
	}
	dir := t.TempDir()
	target := cloneFixture(t, dir, "pnpm/vuln-nextjs")
	out := filepath.Join(dir, "out")
	expect(t, 0, env, "run", "--target", target, "--out", out, "--cache-dir", filepath.Join(dir, "cache"), "--remediation-facts")
	m := runManifest(t, out)
	if m.Timings == nil || m.Cache == nil {
		t.Fatal("run.json lacks timings or cache")
	}
	var names []string
	phases := map[string]int64{}
	for _, phase := range m.Timings.Phases {
		names = append(names, phase.Name)
		phases[phase.Name] = phase.MS
	}
	want := "discover,native_audit,copy_graph,advisories,candidate_capture,candidate_evaluation,usage_scan,digest,render,publish"
	if strings.Join(names, ",") != want {
		t.Fatalf("phases %v, want %s", names, want)
	}
	if phases["candidate_capture"] != captureMS.Load() || captureMS.Load() == 0 || phases["candidate_evaluation"] != 0 ||
		phases["advisories"] != advisoryMS.Load() || phases["copy_graph"] != 0 ||
		m.Timings.TotalMS != advisoryMS.Load()+captureMS.Load() {
		t.Fatalf("timings %+v; advisory %d ms, capture %d ms", m.Timings, advisoryMS.Load(), captureMS.Load())
	}
	limits := map[string]int64{"osv": 86400, "nvd": 604800, "epss": 86400, "kev": 86400, "registry": 86400}
	var sourceNames []string
	for _, source := range m.Cache.Sources {
		sourceNames = append(sourceNames, source.Name)
		if source.LimitS != limits[source.Name] || source.Requests == 0 || source.Hits != 0 {
			t.Errorf("unexpected source record %+v", source)
		}
	}
	if strings.Join(sourceNames, ",") != "osv,nvd,epss,kev,registry" || m.Cache.Dir != "flag" || !m.Cache.Enabled {
		t.Fatalf("cache record %+v", m.Cache)
	}
	if s := cacheSource(m, "nvd"); s.Keyed == nil || *s.Keyed {
		t.Fatal("unkeyed NVD run recorded as keyed")
	}

	// A raw replay reproduces the evidence byte for byte and writes its own timings.
	generated := findings(t, out).GeneratedAt
	at, err := time.Parse(time.RFC3339Nano, generated)
	if err != nil {
		t.Fatal(err)
	}
	stubs.reset()
	replayEnv := env
	replayEnv.Now = func() time.Time { return at }
	replay := filepath.Join(dir, "replay")
	expect(t, 0, replayEnv, "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay)
	for _, name := range []string{"findings.json", companionName} {
		if !bytes.Equal(get(t, filepath.Join(out, name)), get(t, filepath.Join(replay, name))) {
			t.Errorf("replay changed %s", name)
		}
	}
	replayed := runManifest(t, replay)
	if stubs.total() != 0 || replayed.Timings == nil || replayed.Cache != nil {
		t.Fatalf("replay record: timings %+v cache %+v requests %d", replayed.Timings, replayed.Cache, stubs.total())
	}

	// Only phases that ran are listed.
	plain := filepath.Join(dir, "plain")
	expect(t, 0, testEnv(), "run", "--target", target, "--out", plain, "--offline")
	names = nil
	for _, phase := range runManifest(t, plain).Timings.Phases {
		names = append(names, phase.Name)
	}
	if strings.Join(names, ",") != "discover,native_audit,copy_graph,advisories,usage_scan,digest,render,publish" {
		t.Fatalf("offline run phases %v", names)
	}
}

func TestNVDPacingNotice(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		lookups int
		want    string
	}{{11, "about 1 minute 30 seconds"}, {60, "about 6 minutes (5 per 30 s)"}, {207, "about 21 minutes (5 per 30 s)"}} {
		if got := nvdNotice(tc.lookups); !strings.Contains(got, tc.want) || !strings.HasPrefix(got, fmt.Sprintf("NVD: %d lookups without NVD_API_KEY", tc.lookups)) {
			t.Errorf("nvdNotice(%d) = %q", tc.lookups, got)
		}
	}
	fakeTools(t, "pnpm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "pnpm/vuln-nextjs")
	warmCache := filepath.Join(dir, "warm-cache")
	stubs := newAuditStubs(t)
	setenv(t, "NVD_API_KEY", "test-capture-key")
	expect(t, 0, stubs.env(), "run", "--target", target, "--out", filepath.Join(dir, "warm"), "--cache-dir", warmCache)
	for i, tc := range []struct {
		name    string
		key     string
		cache   string
		sources string
		notice  bool
	}{
		{"unkeyed and uncached", "", "", "osv,nvd,kev,epss", true},
		{"keyed", "test-capture-key", "", "osv,nvd,kev,epss", false},
		{"cache covers the lookups", "", warmCache, "osv,nvd,kev,epss", false},
		{"nvd not selected", "", "", "osv,kev,epss", false},
		{"no CVE lookups without OSV aliases", "", "", "nvd", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			parallel(t)
			setenv(t, "NVD_API_KEY", tc.key)
			stubs := newAuditStubs(t)
			out := filepath.Join(dir, fmt.Sprintf("out-%d", i))
			args := []string{"run", "--target", target, "--out", out, "--sources", tc.sources}
			if tc.cache != "" {
				args = append(args, "--cache-dir", tc.cache)
			}
			result := expect(t, 0, stubs.env(), args...)
			lines := strings.Count(result.stderr, "NVD: ")
			if !tc.notice {
				if lines != 0 {
					t.Fatalf("unexpected notice: %s", result.stderr)
				}
				return
			}
			nvdRequests := stubs.snapshot()["nvd"]
			wantLine := nvdNotice(nvdRequests)
			if lines != 1 || !strings.Contains(result.stderr, wantLine+"\n") || nvdRequests <= 10 {
				t.Fatalf("notice for %d lookups missing or repeated: %s", nvdRequests, result.stderr)
			}
			seconds := (nvdRequests + 4) / 5 * 30
			estimate := fmt.Sprintf("%d minutes", seconds/60)
			if seconds%60 != 0 {
				estimate += fmt.Sprintf(" %d seconds", seconds%60)
			}
			if !strings.Contains(wantLine, "about "+estimate+" (5 per 30 s)") {
				t.Fatalf("estimate in %q is not ceil(%d / 5) * 30 seconds", wantLine, nvdRequests)
			}
		})
	}
}

func TestCacheDirOutsideTargetAndOut(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "npm/mixed")
	out := filepath.Join(dir, "out")
	for _, cache := range []string{filepath.Join(target, "cache"), target, filepath.Join(out, "cache"), out} {
		result := expect(t, 2, testEnv(), "run", "--target", target, "--out", out, "--cache-dir", cache)
		if !strings.Contains(result.stderr, "--cache-dir") {
			t.Fatalf("message does not name the flag: %s", result.stderr)
		}
		if _, err := os.Stat(out); !os.IsNotExist(err) {
			t.Fatal("rejected run wrote output")
		}
	}
	setenv(t, cachedir.EnvVar, filepath.Join(target, "env-cache"))
	if result := expect(t, 2, testEnv(), "run", "--target", target, "--out", out); !strings.Contains(result.stderr, cachedir.EnvVar) {
		t.Fatalf("message does not name the variable: %s", result.stderr)
	}
	expect(t, 0, testEnv(), "run", "--target", target, "--out", out, "--cache-dir", filepath.Join(dir, "cache"))
	expect(t, 2, testEnv(), "enrich", "--out", out, "--offline", "--cache-dir", filepath.Join(out, "raw"))
}

func TestOldBundleLayoutStillManaged(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "npm/mixed")
	out := filepath.Join(dir, "out")
	expect(t, 0, testEnv(), "run", "--target", target, "--out", out)
	legacy := map[string][]byte{
		"advisories/osv/GHSA-f82v-jwr5-mffw.json": []byte(`{"fetched_at":"2026-11-29T00:00:00Z","url":"https://api.osv.dev/v1/vulns/GHSA-f82v-jwr5-mffw","http_status":404}`),
		"advisories/kev.json":                     []byte(`{}`),
		"candidate-metadata.json":                 []byte(`{}`),
		"package-metadata.json":                   []byte(`{"packages":{}}`),
	}
	plant := func() {
		for name, data := range legacy {
			put(t, filepath.Join(out, filepath.FromSlash(name)), data)
		}
	}
	gone := func(command string) {
		for _, name := range []string{"advisories", "candidate-metadata.json", "package-metadata.json"} {
			if _, err := os.Stat(filepath.Join(out, name)); !os.IsNotExist(err) {
				t.Fatalf("%s kept the old cache %s", command, name)
			}
		}
	}
	plant()
	expect(t, 0, testEnv(), "report", "--out", out)
	expect(t, 0, testEnv(), "enrich", "--out", out, "--offline")
	gone("enrich")
	plant()
	expect(t, 0, testEnv(), "run", "--target", target, "--out", out, "--replace")
	gone("run --replace")
	plant()
	if err := os.Symlink(filepath.Join(dir, "elsewhere"), filepath.Join(out, "advisories", "osv", "link.json")); err != nil {
		t.Fatal(err)
	}
	expect(t, 2, testEnv(), "run", "--target", target, "--out", out, "--replace")
}

func TestConcurrentFetchEqualsSequential(t *testing.T) {
	parallel(t)
	setenv(t, "NVD_API_KEY", "test-capture-key")
	fakeTools(t, "pnpm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "pnpm/vuln-nextjs")
	outputs := map[int]string{}
	for _, workers := range []int{4, 1} {
		stubs := newAuditStubs(t)
		env := stubs.env()
		env.fetchWorkers = workers
		out := filepath.Join(dir, fmt.Sprint("workers-", workers))
		expect(t, 0, env, "run", "--target", target, "--out", out, "--remediation-facts", "--package-freshness")
		if stubs.peak > workers || stubs.peak > 4 {
			t.Fatalf("%d workers allowed %d requests in flight", workers, stubs.peak)
		}
		outputs[workers] = out
	}
	for _, name := range []string{"findings.json", companionName, filepath.FromSlash(candidateInputsPath)} {
		if !bytes.Equal(get(t, filepath.Join(outputs[4], name)), get(t, filepath.Join(outputs[1], name))) {
			t.Errorf("%s depends on fetch concurrency", name)
		}
	}
}

func TestCacheUnwritableDirectory(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "npm/mixed")
	blocker := filepath.Join(dir, "blocker")
	put(t, blocker, []byte("a file where the cache directory would be"))
	setenv(t, cachedir.EnvVar, filepath.Join(blocker, "cache"))
	stubs := newAuditStubs(t)
	out := filepath.Join(dir, "out")
	expect(t, 0, stubs.env(), "run", "--target", target, "--out", out, "--package-freshness")
	c := runManifest(t, out).Cache
	if c == nil || c.Enabled || c.DisabledReason != "unwritable" || c.Dir != "env" {
		t.Fatalf("cache record %+v", c)
	}
	if data := get(t, blocker); !bytes.HasPrefix(data, []byte("a file")) {
		t.Fatal("blocker changed")
	}
	if stubs.total() == 0 {
		t.Fatal("run without a usable cache made no requests")
	}
}

func TestCacheDirKindRecorded(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "npm/mixed")
	flagDir, envDir := filepath.Join(dir, "flag-cache"), filepath.Join(dir, "env-cache")
	for i, tc := range []struct {
		env, kind, reason string
		args              []string
	}{
		{"", "user-cache", "", nil},
		{envDir, "env", "", nil},
		{envDir, "flag", "", []string{"--cache-dir", flagDir}},
		{"", "user-cache", "flag", []string{"--no-cache"}},
		{envDir, "env", "flag", []string{"--no-cache"}},
	} {
		setenv(t, cachedir.EnvVar, tc.env)
		out := filepath.Join(dir, fmt.Sprint("out-", i))
		expect(t, 0, testEnv(), append([]string{"run", "--target", target, "--out", out}, tc.args...)...)
		data := get(t, filepath.Join(out, "raw", "run.json"))
		c := runManifest(t, out).Cache
		if c == nil || c.Dir != tc.kind || c.DisabledReason != tc.reason || c.Enabled != (tc.reason == "") {
			t.Fatalf("case %d: cache record %+v", i, c)
		}
		for _, private := range []string{dir, flagDir, envDir, os.TempDir()} {
			if bytes.Contains(data, []byte(private)) {
				t.Fatalf("case %d: run.json names the cache path", i)
			}
		}
	}
	for _, chosen := range []string{flagDir, envDir} {
		if stat, err := os.Stat(filepath.Join(chosen, "v1")); err != nil || !stat.IsDir() {
			t.Fatalf("chosen cache directory %s was not created", filepath.Base(chosen))
		}
	}
}
