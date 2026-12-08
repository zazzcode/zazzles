package cli

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/cachedir"
)

func TestFreshnessRunReplay(t *testing.T) {
	t.Setenv(cachedir.EnvVar, t.TempDir())
	env := testEnv()
	env.advisoryTransport = adviceTransport(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 404, Body: http.NoBody}, nil
	})
	var requests, selectedRequests atomic.Int32
	env.packageTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
		requests.Add(1)
		if req.URL.Host != "registry.npmjs.org" {
			t.Error("unexpected package registry")
		}
		name := strings.TrimPrefix(req.URL.Path, "/")
		switch name {
		case "mkdirp", "yargs", "semver":
		case "minimist":
			selectedRequests.Add(1)
		default:
			t.Errorf("transitive package was sent to the registry: %q", name)
		}
		body := fmt.Sprintf(`{"name":%q,"versions":{"0.0.8":{},"1.0.0":{},"2.0.0":{}},"time":{"0.0.8":"2019-01-01T00:00:00Z","1.0.0":"2020-01-01T00:00:00Z","2.0.0":"2022-01-01T00:00:00Z"}}`, name)
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	fakeTools(t, "npm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "npm/mixed")
	out := filepath.Join(dir, "out")
	args := []string{"run", "--target", target, "--out", out, "--package-freshness", "--sources", "osv"}
	expect(t, 0, env, args...)
	old := findings(t, out)
	maint := old.Projects[0].Maintenance
	count := requests.Load()
	if maint == nil || len(maint.Packages) != 3 || len(maint.Runtime) == 0 || count != 3 || selectedRequests.Load() != 0 ||
		!bytes.Contains(get(t, filepath.Join(out, "report.html")), []byte("Runtime and dependency maintenance")) {
		t.Fatal("package freshness output was not published")
	}
	if _, err := os.Stat(filepath.Join(out, "package-metadata.json")); !os.IsNotExist(err) {
		t.Fatal("package metadata cache was written into the bundle")
	}
	expect(t, 0, env, append(args, "--replace")...)
	if requests.Load() != count {
		t.Fatal("replacement did not reuse the shared package metadata cache")
	}
	env.Now = func() time.Time { return fixedTime.Add(time.Minute) }
	replay := filepath.Join(dir, "replay")
	expect(t, 0, env, "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay)
	got := findings(t, replay)
	got.GeneratedAt = old.GeneratedAt
	if requests.Load() != count || !reflect.DeepEqual(old, got) {
		t.Fatal("raw replay made requests or changed maintenance results")
	}
	offline := filepath.Join(dir, "offline")
	expect(t, 0, env, "ingest", "--target", target, "--out", offline, "--offline", "--package-freshness",
		"--npm-all", filepath.Join(target, "all.json"), "--npm-prod", filepath.Join(target, "prod.json"))
	if requests.Load() != count || findings(t, offline).Projects[0].Maintenance == nil {
		t.Fatal("offline ingest lost local maintenance results or sent a request")
	}
	offlineReplay := filepath.Join(dir, "offline-replay")
	expect(t, 0, env, "ingest", "--raw", filepath.Join(offline, "raw"), "--out", offlineReplay)
	if findings(t, offlineReplay).Projects[0].Maintenance == nil {
		t.Fatal("offline replay lost maintenance evidence")
	}
	expect(t, 0, env, append(args, "--replace", "--package-freshness-include", "minimist",
		"--package-freshness-include", "absent")...)
	packages := findings(t, out).Projects[0].Maintenance.Packages
	found := false
	for _, pkg := range packages {
		if pkg.Name == "minimist" && !pkg.Direct && pkg.Published == "2019-01-01T00:00:00Z" && pkg.LastPublished == "2022-01-01T00:00:00Z" {
			found = true
		}
		if !pkg.Direct && pkg.Name != "minimist" {
			t.Errorf("unexpected transitive package: %s", pkg.Name)
		}
	}
	if !found || requests.Load() != count+1 || selectedRequests.Load() != 1 {
		t.Fatal("expected exactly one additional lookup for the selected transitive package")
	}
	html := get(t, filepath.Join(out, "report.html"))
	if !bytes.Contains(html, []byte("2019-01-01")) || !bytes.Contains(html, []byte("2022-01-01")) {
		t.Fatal("expected both publication dates in the HTML report")
	}
	expect(t, 2, env, "run", "--target", target, "--out", out, "--package-freshness-include", "minimist")
}
