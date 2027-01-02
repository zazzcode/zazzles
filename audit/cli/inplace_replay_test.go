package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	depdigest "github.com/zazzcode/zazzles/audit/internal/digest"
)

// inPlaceTarget is a project whose only affected copy, zz-kid, has an in-range clearing release
// that declares a dependency the lock does not hold (zz-leaf), and a later major of its
// controller zz-host that clears it with no dependency of its own.
func inPlaceTarget(t *testing.T, dir string) (string, Env) {
	t.Helper()
	fakeTools(t, "npm")
	target := filepath.Join(dir, "target")
	roots := map[string]string{"zz-host": "^1.0.0"}
	packages := map[string]any{
		"": map[string]any{"name": "fixture-inplace", "version": "1.0.0", "dependencies": roots},
		"node_modules/zz-host": map[string]any{"version": "1.0.0", "resolved": "https://registry.npmjs.org/zz-host/-/zz-host-1.0.0.tgz",
			"dependencies": map[string]string{"zz-kid": "^1.0.0"}},
		"node_modules/zz-kid": map[string]any{"version": "1.0.0", "resolved": "https://registry.npmjs.org/zz-kid/-/zz-kid-1.0.0.tgz"},
	}
	manifest, _ := json.Marshal(map[string]any{"name": "fixture-inplace", "version": "1.0.0", "dependencies": roots})
	lock, _ := json.Marshal(map[string]any{"name": "fixture-inplace", "lockfileVersion": 3, "packages": packages})
	put(t, filepath.Join(target, "package.json"), manifest)
	put(t, filepath.Join(target, "package-lock.json"), lock)
	put(t, filepath.Join(target, "index.js"), []byte("require('zz-host');\n"))
	native, _ := json.Marshal(map[string]any{"auditReportVersion": 2, "metadata": map[string]any{"vulnerabilities": map[string]int{"high": 1, "total": 1}},
		"vulnerabilities": map[string]any{"zz-kid": map[string]any{"name": "zz-kid", "isDirect": false, "severity": "high", "range": "<1.0.1",
			"nodes": []string{"node_modules/zz-kid"}, "fixAvailable": true,
			"via": []any{map[string]any{"source": 300, "name": "zz-kid", "title": "Fixture advisory", "severity": "high", "range": "<1.0.1"}}}}})
	for _, name := range []string{"all.json", "prod.json"} {
		put(t, filepath.Join(target, name), native)
	}
	env := testEnv()
	env.advisoryTransport = adviceTransport(noAdvisoryLookup)
	env.packageTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
		name := strings.TrimPrefix(req.URL.Path, "/")
		releases := map[string]map[string]map[string]string{
			"zz-host": {"1.0.0": {"zz-kid": "^1.0.0"}, "2.0.0": {"zz-kid": "^2.0.0"}},
			"zz-kid":  {"1.0.0": {}, "1.0.1": {"zz-leaf": "^1.0.0"}, "2.0.0": {}},
			"zz-leaf": {"1.0.0": {}},
		}[name]
		if releases == nil {
			return &http.Response{StatusCode: 404, Body: http.NoBody}, nil
		}
		versions := map[string]any{}
		for version, deps := range releases {
			versions[version] = map[string]any{"name": name, "version": version, "dependencies": deps,
				"dist": map[string]string{"tarball": fmt.Sprintf("https://registry.npmjs.org/%s/-/%s-%s.tgz", name, name, version)}}
		}
		data, _ := json.Marshal(map[string]any{"name": name, "versions": versions})
		return releaseReply(data)
	})
	return target, env
}

// A verified in-range refresh is the recommendation over a breaking release, the live run saves
// the registry document of the refreshed child's own dependency, and a raw replay reproduces
// the digest and the dependency records byte for byte.
func TestVerifiedInRangeRefreshIsSavedAndReplays(t *testing.T) {
	dir := t.TempDir()
	target, env := inPlaceTarget(t, dir)
	out := filepath.Join(dir, "out")
	recommendationRun(t, env, target, out, "--no-cache", "--usage-scan=off")
	refreshed := false
	for _, r := range digestRecords(t, out) {
		if r.Action != nil && r.Action.Class == depdigest.ClassMajor {
			t.Fatalf("the verified refresh was not the route: %s is a major move", r.ID)
		}
		refreshed = refreshed || r.Kind == depdigest.KindSet && r.Action != nil && r.Action.Class == depdigest.ClassRefresh
	}
	if !refreshed {
		t.Fatal("the verified refresh was not the route: no refresh set")
	}
	inputs, err := gunzipBytes(get(t, filepath.Join(out, filepath.FromSlash(candidateInputsPath))), candidateInputLimit)
	if err != nil || !bytes.Contains(inputs, []byte(`"zz-leaf"`)) {
		t.Fatalf("the document of the refreshed child's dependency was not saved: %v", err)
	}
	env.packageTransport, env.advisoryTransport = failingTransport(t), failingTransport(t)
	replay := filepath.Join(dir, "replay")
	expect(t, 0, env, "ingest", "--raw", out, "--out", replay)
	if !bytes.Equal(get(t, filepath.Join(out, "dependencies.jsonl")), get(t, filepath.Join(replay, "dependencies.jsonl"))) {
		t.Fatal("raw replay does not reproduce dependencies.jsonl")
	}
	live := digestGenerated.ReplaceAll(get(t, filepath.Join(out, "digest.md")), []byte("generated `-`"))
	again := digestGenerated.ReplaceAll(get(t, filepath.Join(replay, "digest.md")), []byte("generated `-`"))
	if !bytes.Equal(live, again) {
		t.Fatal("raw replay does not reproduce digest.md")
	}
}
