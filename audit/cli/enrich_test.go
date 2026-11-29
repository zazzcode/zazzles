package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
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
	for _, file := range []string{"report.html", "summary.md"} {
		if !bytes.Contains(get(t, filepath.Join(out, file)), []byte("Advisory detail was not fetched")) {
			t.Fatalf("%s lacks offline state", file)
		}
	}
	expect(t, 0, env, "report", "--out", out)
	expect(t, 0, env, "ingest", "--raw", filepath.Join(out, "raw"), "--out", filepath.Join(dir, "replay"))
}

func TestEnrichCache(t *testing.T) {
	env := testEnv()
	services := fixtureServices(t)
	useServices(&env, services)
	t.Setenv("NVD_API_KEY", "test-capture-key")
	fakeTools(t, "pnpm")
	tool := filepath.Join(os.Getenv("PATH"), "pnpm")
	script := bytes.Replace(get(t, tool), []byte("#!/bin/sh"), []byte("#!/bin/sh\n[ -z \"${NVD_API_KEY:-}\" ] || exit 97"), 1)
	put(t, tool, script)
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
	expect(t, 0, env, "enrich", "--out", out)
	if len(services.requests) != count {
		t.Fatal("refresh with fresh cache triggered requests")
	}
	for i, name := range files {
		if !bytes.Equal(get(t, filepath.Join(out, name)), want[i]) {
			t.Fatalf("refresh changed %s", name)
		}
	}
	expect(t, 0, env, "enrich", "--out", out, "--max-age", "0")
	if len(services.requests) != 2*count {
		t.Fatalf("forced refresh made %d instead of %d requests", len(services.requests)-count, count)
	}
}

func TestEnrichedGolden(t *testing.T) {
	services := fixtureServices(t)
	env := testEnv()
	useServices(&env, services)
	t.Setenv("NVD_API_KEY", "test-capture-key")
	fakeTools(t, "pnpm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "pnpm/vuln-nextjs")
	out := filepath.Join(dir, "out")
	expect(t, 0, env, "run", "--target", target, "--out", out)
	f := findings(t, out)
	if len(f.Limits) != 0 {
		t.Fatalf("unexpected limits in captured run: %v", f.Limits)
	}
	multi, absent := false, false
	for _, p := range f.Projects {
		for _, l := range p.Libraries {
			for _, a := range l.Advisories {
				e := a.Enrichment
				if e == nil || e.Status.OSV == "" || a.Ordering == nil {
					t.Fatal("missing advisory evidence")
				}
				multi = multi || len(e.CVEStatus) > 1
				absent = absent || len(e.CVEStatus) == 0
			}
		}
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
	for _, needed := range []string{"<details class=\"severity-group\" open>", "NVD record CVE-2025-29927",
		"No affected functions named", "Attack vector:", "descriptions[lang=en].value", "EPSS CVE-2025-29927"} {
		if !bytes.Contains(html, []byte(needed)) {
			t.Errorf("missing %q", needed)
		}
	}
}

func TestFailOnBand(t *testing.T) {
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
