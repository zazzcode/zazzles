package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/publisher"
)

// A run with the publishers' advisories alone takes the repository from the full documents that an
// earlier run saved, asks deps.dev and then npm for the others, and reads no full document itself.
// raw/run.json counts each host.
func TestSavedDocumentsForPublishers(t *testing.T) {
	parallel(t)
	fakeTools(t, "pnpm")
	target, cache := cloneFixture(t, t.TempDir(), "pnpm/vuln-nextjs"), t.TempDir()
	run := func(flags ...string) (out string, documents, deps, latest map[string]bool) {
		documents, deps, latest = map[string]bool{}, map[string]bool{}, map[string]bool{}
		stubs := newAuditStubs(t)
		env := stubs.env()
		reply := func(status int, body string) (*http.Response, error) {
			return &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(bytes.NewReader([]byte(body)))}, nil
		}
		serve := adviceTransport(func(req *http.Request) (*http.Response, error) {
			path := strings.TrimPrefix(req.URL.Path, "/")
			stubs.mu.Lock()
			defer stubs.mu.Unlock()
			switch req.URL.Host {
			case "api.github.com":
				return reply(200, "[]")
			case "api.deps.dev":
				name, version, _ := strings.Cut(strings.TrimPrefix(path, "v3/systems/npm/packages/"), "/versions/")
				key := fmt.Sprintf(`{"versionKey":{"system":"NPM","name":%q,"version":"99.0.0"},"isDefault":true`, name)
				deps[name] = true
				switch {
				case strings.HasPrefix(name, "@"): // It does not know these.
					return reply(404, "")
				case version == "":
					return reply(200, `{"versions":[`+key+`}]}`)
				}
				return reply(200, key+`,"links":[{"label":"SOURCE_REPO","url":"https://github.com/npm/`+name+`"}]}`)
			case "registry.npmjs.org":
				name, isLatest := strings.CutSuffix(path, "/latest")
				release := fmt.Sprintf(`"name":%q,"repository":"github:npm/%s"`, name, strings.NewReplacer("@", "", "/", "-").Replace(name))
				if isLatest {
					latest[name] = true
					return reply(200, "{"+release+"}")
				}
				documents[name] = true
				return reply(200, fmt.Sprintf(`{"name":%q,"dist-tags":{"latest":"99.0.0"},"versions":{"99.0.0":{"version":"99.0.0",%s}}}`, name, release))
			}
			return stubs.services.RoundTrip(req)
		})
		env.advisoryTransport, env.packageTransport = serve, serve
		out = filepath.Join(t.TempDir(), "out")
		expect(t, 0, env, append([]string{"run", "--target", target, "--out", out, "--cache-dir", cache}, flags...)...)
		return out, documents, deps, latest
	}
	_, saved, deps, latest := run("--package-freshness")
	if len(saved) == 0 || len(deps)+len(latest) != 0 {
		t.Fatalf("%d documents, %d and %d addresses", len(saved), len(deps), len(latest))
	}
	out, documents, deps, latest := run("--publisher-advisories")
	if len(documents) != 0 || len(deps) == 0 || len(latest) == 0 {
		t.Errorf("%d documents, %d names to deps.dev, %d to npm", len(documents), len(deps), len(latest))
	}
	for name := range deps {
		if saved[name] {
			t.Errorf("the address of %s was asked for, and its document is saved", name)
		}
		if latest[name] != strings.HasPrefix(name, "@") {
			t.Errorf("%s: npm was asked %t", name, latest[name])
		}
	}
	for name := range latest {
		if !deps[name] {
			t.Errorf("npm was asked for %s before deps.dev", name)
		}
	}
	check, err := publisher.Load(get(t, filepath.Join(out, "raw", "publisher-advisories.json")))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range check.Packages {
		if p.State != publisher.Checked {
			t.Errorf("%+v", p)
		}
	}
	var record struct {
		Cache struct {
			Sources []struct {
				Name     string
				Requests int
			}
		}
	}
	if err := json.Unmarshal(get(t, filepath.Join(out, "raw", "run.json")), &record); err != nil {
		t.Fatal(err)
	}
	requests := map[string]int{}
	for _, source := range record.Cache.Sources {
		requests[source.Name] = source.Requests
	}
	if want := 2*(len(deps)-len(latest)) + len(latest); requests["deps_dev"] != want || requests["repository"] != len(latest) || requests["registry"] != 0 {
		t.Errorf("requests %v, want %d to deps.dev and %d to npm", requests, want, len(latest))
	}
	t.Logf("%d documents saved, %d names to deps.dev, %d of them to npm", len(saved), len(deps), len(latest))
}
