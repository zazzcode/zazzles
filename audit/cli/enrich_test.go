package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/cachedir"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/testprogram"
)

type adviceTransport func(*http.Request) (*http.Response, error)

func (f adviceTransport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

type capturedServices struct {
	entries  map[string][]byte
	mu       sync.Mutex
	requests []string
}

func fixtureServices(t *testing.T) *capturedServices {
	t.Helper()
	f := &capturedServices{entries: map[string][]byte{}}
	for _, source := range []string{"osv", "nvd", "kev", "epss"} {
		entries, err := filepath.Glob(filepath.Join("../testdata/enrich", source, "*.json"))
		if err != nil || len(entries) == 0 {
			t.Fatalf("missing %s captures: %v", source, err)
		}
		for _, path := range entries {
			f.entries[source+"/"+filepath.Base(path)] = get(t, path)
		}
	}
	return f
}

func (f *capturedServices) RoundTrip(req *http.Request) (*http.Response, error) {
	f.mu.Lock()
	f.requests = append(f.requests, req.URL.String())
	f.mu.Unlock()
	status := 200
	var data []byte
	switch req.URL.Host {
	case "api.osv.dev":
		data = f.entries["osv/"+filepath.Base(req.URL.Path)+".json"]
	case "services.nvd.nist.gov":
		data = f.entries["nvd/"+req.URL.Query().Get("cveIds")+".json"]
	case "www.cisa.gov":
		data = f.entries["kev/catalog.json"]
	case "api.first.org":
		// The capture includes CVEs used by reader tests as well as Next.js.
		// Replay the service's normal filtering for the requested batch.
		ids := strings.Split(req.URL.Query().Get("cve"), ",")
		var dataSet struct {
			Data []json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(f.entries["epss/batch-1.json"], &dataSet); err != nil {
			return nil, err
		}
		var rows = []json.RawMessage{}
		for _, item := range dataSet.Data {
			var row struct{ CVE string }
			if err := json.Unmarshal(item, &row); err != nil {
				return nil, err
			}
			if slices.Contains(ids, row.CVE) {
				rows = append(rows, item)
			}
		}
		body, err := json.Marshal(map[string]any{"status": "OK", "status-code": 200, "data": rows})
		if err != nil {
			return nil, err
		}
		data = body
	default:
		return nil, fmt.Errorf("unexpected advisory host")
	}
	if data == nil {
		status = 404
	}
	return &http.Response{StatusCode: status, Body: io.NopCloser(bytes.NewReader(data))}, nil
}

func useServices(env *Env, services *capturedServices) {
	env.advisoryTransport = services
	now := fixedTime
	env.advisoryClock = func() time.Time { return now }
	env.advisoryWait = func(_ context.Context, elapsed time.Duration) error {
		now = now.Add(elapsed)
		return nil
	}
}

func TestOffline(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm")
	env := testEnv()
	env.advisoryTransport = adviceTransport(func(*http.Request) (*http.Response, error) {
		t.Error("offline command attempted an advisory request")
		return nil, fmt.Errorf("offline request")
	})
	dir := t.TempDir()
	target := cloneFixture(t, dir, "npm/mixed")
	out := filepath.Join(dir, "out")
	expect(t, 0, env, "run", "--target", target, "--out", out, "--offline")
	expect(t, 0, env, "enrich", "--out", out, "--offline")
	// 09: the offline state is a trust-limiting run condition of report.html.
	for _, file := range []string{"report.html"} {
		if !bytes.Contains(get(t, filepath.Join(out, file)), []byte("Advisory detail was not fetched")) {
			t.Fatalf("%s lacks offline state", file)
		}
	}
	expect(t, 0, env, "report", "--out", out)
	expect(t, 0, env, "ingest", "--raw", filepath.Join(out, "raw"), "--out", filepath.Join(dir, "replay"))
}

func TestEnrichCache(t *testing.T) {
	parallel(t)
	// The shared cache, not the output directory, carries responses between runs.
	setenv(t, cachedir.EnvVar, t.TempDir())
	env := testEnv()
	services := fixtureServices(t)
	useServices(&env, services)
	setenv(t, "NVD_API_KEY", "test-capture-key")
	fakeTools(t, "pnpm")
	tool := filepath.Join(getenv(t, "PATH"), "pnpm")
	script := bytes.Replace(get(t, tool), []byte("#!/bin/sh"), []byte("#!/bin/sh\n[ -z \"${NVD_API_KEY:-}\" ] || exit 97"), 1)
	testprogram.Write(t, tool, script)
	dir := t.TempDir()
	target := cloneFixture(t, dir, "pnpm/vuln-nextjs")
	out := filepath.Join(dir, "out")
	args := []string{"run", "--target", target, "--out", out}
	expect(t, 0, env, args...)
	count := len(services.requests)
	if count < 60 {
		t.Fatal("default run did not enrich")
	}
	files := []string{"findings.json", "report.html", "summary.md"}
	original := findings(t, out)
	want := make([][]byte, len(files))
	for i, name := range files {
		want[i] = get(t, filepath.Join(out, name))
		if bytes.Contains(want[i], []byte("test-capture-key")) {
			t.Fatal("test key in output")
		}
	}
	expect(t, 0, env, append(args, "--replace")...)
	if len(services.requests) != count {
		t.Fatal("fresh cache triggered requests")
	}
	// The run evidence states each source's acquisition: from here on every response is a
	// cache hit, so the cached run is the baseline the refresh must keep.
	for i, name := range files {
		want[i] = get(t, filepath.Join(out, name))
	}
	expect(t, 0, env, "enrich", "--out", out)
	if len(services.requests) != count {
		t.Fatal("refresh with fresh cache triggered requests")
	}
	refreshed := findings(t, out)
	if refreshed.Run == nil || len(refreshed.Run.Steps) != 1 || refreshed.Run.Steps[0].Command != "enrich" {
		t.Fatal("cache refresh did not record enrichment provenance")
	}
	refreshed.Run.Steps = nil
	if !reflect.DeepEqual(refreshed, original) {
		t.Fatal("cache refresh changed findings beyond enrichment provenance")
	}
	for i, name := range files {
		if name == "findings.json" {
			continue
		}
		if !bytes.Equal(withoutReplayMarker(get(t, filepath.Join(out, name))), withoutReplayMarker(want[i])) {
			t.Fatalf("refresh changed %s", name)
		}
	}
	expect(t, 0, env, "enrich", "--out", out, "--max-age", "0")
	if len(services.requests) != 2*count {
		t.Fatalf("forced refresh made %d instead of %d requests", len(services.requests)-count, count)
	}
}

func TestEnrichedGolden(t *testing.T) {
	parallel(t)
	services := fixtureServices(t)
	env := testEnv()
	useServices(&env, services)
	setenv(t, "NVD_API_KEY", "test-capture-key")
	fakeTools(t, "pnpm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "pnpm/vuln-nextjs")
	out := filepath.Join(dir, "out")
	expect(t, 0, env, "run", "--target", target, "--out", out)
	f := findings(t, out)
	if len(f.Limits) != 0 {
		t.Fatalf("unexpected limits in captured run: %v", f.Limits)
	}
	multi, absent, pnpmEvidence := false, false, false
	for _, p := range f.Projects {
		for _, l := range p.Libraries {
			for _, a := range l.Advisories {
				e := a.Enrichment
				if e == nil || e.Status.OSV == "" || a.Ordering == nil {
					t.Fatal("missing advisory evidence")
				}
				if p.Ecosystem == "pnpm" && slices.Contains(a.IDs, "GHSA-f82v-jwr5-mffw") {
					pnpmEvidence = e.OSV != nil && len(e.OSV.Affected) > 0
				}
				multi = multi || len(e.CVEStatus) > 1
				absent = absent || len(e.CVEStatus) == 0
			}
		}
	}
	if !pnpmEvidence {
		t.Fatal("pnpm advisory did not get matching npm ecosystem ranges")
	}
	if !absent {
		t.Fatal("no advisory without a CVE in fixture")
	}
	if !multi {
		t.Log("captured sample has no multi-CVE advisory; covered by the report test")
	}
	for _, name := range []string{"findings.json", "report.html", "summary.md"} {
		want := filepath.Join("../testdata/enrich", "vuln-nextjs.enriched."+name)
		actual := get(t, filepath.Join(out, name))
		if *update {
			put(t, want, actual)
		}
		if !bytes.Equal(actual, get(t, want)) {
			t.Errorf("%s differs from enriched golden", name)
		}
	}
	html := get(t, filepath.Join(out, "report.html"))
	if bytes.Contains(html, []byte("severity-group")) {
		t.Fatal("severity groups should not split the scope tables")
	}
	// 09: advisory blocks link the NVD record and show the EPSS marker; vector terms and source
	// fields stay in findings.json.
	for _, needed := range []string{"Findings are ordered by CVSS, with critical and high findings first", ">NVD CVE-2025-29927</a>", " · EPSS "} {
		if !bytes.Contains(html, []byte(needed)) {
			t.Errorf("missing %q", needed)
		}
	}
	for _, removed := range []string{"Attack vector:", "descriptions[lang=en].value", "CVSS:3.1/"} {
		if bytes.Contains(html, []byte(removed)) {
			t.Errorf("advisory detail still shows %q", removed)
		}
	}
}

func TestFailOnBand(t *testing.T) {
	parallel(t)
	nvdScore := 7.5
	f := model.Findings{FailOn: "high", AdvisoryDetails: "enabled", Projects: []model.Project{
		{Status: "audited", Libraries: []model.Library{
			{Advisories: []model.Advisory{{IDs: []string{"CVE-2025-29927"}, Severity: "moderate", Ordering: &model.Ordering{Source: "nvd_cvss_3.1", Score: &nvdScore, Band: "high"}}}},
		}},
	}}
	if got := f.ExitCode(); got != 1 {
		t.Fatalf("CVSS band gate exit %d", got)
	}
	f.AdvisoryDetails = "offline"
	if got := f.ExitCode(); got != 0 {
		t.Fatalf("offline tool severity gate exit %d", got)
	}
}

func TestReplayEnrichedFindings(t *testing.T) {
	parallel(t)
	services := fixtureServices(t)
	env := testEnv()
	useServices(&env, services)
	fakeTools(t, "pnpm")
	setenv(t, "NVD_API_KEY", "test-capture-key")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "pnpm/vuln-nextjs")
	out := filepath.Join(dir, "out")
	expect(t, 0, env, "run", "--target", target, "--out", out)
	old := findings(t, out)
	var seen bool
	for _, p := range old.Projects {
		for _, l := range p.Libraries {
			seen = seen || l.Rank > 0
		}
	}
	if !seen {
		t.Fatal("missing enriched rank")
	}
	before := len(services.requests)
	env.Now = func() time.Time { return fixedTime.Add(time.Minute) }
	replay := filepath.Join(dir, "replay")
	expect(t, 0, env, "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay)
	if len(services.requests) != before {
		t.Fatal("enriched replay called an advisory source")
	}
	got := findings(t, replay)
	got.GeneratedAt = old.GeneratedAt
	if !reflect.DeepEqual(old, got) {
		t.Fatal("enriched replay changed saved findings")
	}
	evidence := filepath.Join(out, advisoryEvidencePath)
	put(t, evidence, append(get(t, evidence), ' '))
	expect(t, 3, env, "ingest", "--raw", filepath.Join(out, "raw"), "--out", filepath.Join(dir, "tampered"))
}

func TestRefreshUsesBinaryUserAgent(t *testing.T) {
	parallel(t)
	services := fixtureServices(t)
	env := testEnv()
	useServices(&env, services)
	base := env.advisoryTransport
	env.advisoryTransport = adviceTransport(func(r *http.Request) (*http.Response, error) {
		if r.UserAgent() != "zazzles-audit/"+version {
			t.Error("refresh sent a saved metadata value in the User-Agent")
		}
		return base.RoundTrip(r)
	})
	fakeTools(t, "pnpm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "pnpm/vuln-nextjs")
	out := filepath.Join(dir, "out")
	expect(t, 0, env, "run", "--target", target, "--out", out, "--offline")
	// A findings-only bundle can provide saved metadata different from the
	// current executable, but the request still identifies this binary.
	f := findings(t, out)
	f.AuditVersion = "private-fixture-metadata"
	f.Run.Build.AuditVersion = f.AuditVersion
	data, err := json.Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	standalone := filepath.Join(dir, "findings-only")
	put(t, filepath.Join(standalone, "findings.json"), data)
	expect(t, 0, env, "enrich", "--out", standalone, "--sources", "osv")
}
