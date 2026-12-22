package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
)

// projectionTarget is an npm project whose test runner, zz-runner, installs an affected HTTP
// client with no fixed release, zz-oldhttp. The runner's 2.x line replaces it with zz-newhttp,
// which is not in the lock. The locked zz-helper has no registry metadata, so only the
// projected tree can judge the change.
func projectionTarget(t *testing.T, dir string) (string, Env) {
	t.Helper()
	fakeTools(t, "npm")
	target := filepath.Join(dir, "target")
	roots := map[string]string{"zz-runner": "^1.0.0"}
	packages := map[string]any{"": map[string]any{"name": "fixture-projection", "version": "1.0.0", "dependencies": roots}}
	rows := map[string]struct {
		version string
		deps    map[string]string
	}{
		"zz-runner":  {"1.0.0", map[string]string{"zz-oldhttp": "^1.0.0", "zz-helper": "^1.0.0"}},
		"zz-oldhttp": {"1.0.0", nil}, "zz-helper": {"1.2.0", nil},
	}
	for name, row := range rows {
		entry := map[string]any{"name": name, "version": row.version,
			"resolved": "https://registry.npmjs.org/" + name + "/-/" + name + "-" + row.version + ".tgz"}
		if row.deps != nil {
			entry["dependencies"] = row.deps
		}
		packages["node_modules/"+name] = entry
	}
	manifest, _ := json.Marshal(map[string]any{"name": "fixture-projection", "version": "1.0.0", "dependencies": roots})
	lock, _ := json.Marshal(map[string]any{"name": "fixture-projection", "lockfileVersion": 3, "packages": packages})
	put(t, filepath.Join(target, "package.json"), manifest)
	put(t, filepath.Join(target, "package-lock.json"), lock)
	vulnerabilities := map[string]any{"zz-oldhttp": map[string]any{"name": "zz-oldhttp", "isDirect": false, "severity": "high", "range": "<1.1.0",
		"nodes": []string{"node_modules/zz-oldhttp"}, "fixAvailable": false,
		"via": []any{map[string]any{"source": 300, "name": "zz-oldhttp", "title": "Fixture advisory", "severity": "high", "range": "<1.1.0"}}}}
	native, _ := json.Marshal(map[string]any{"auditReportVersion": 2, "vulnerabilities": vulnerabilities,
		"metadata": map[string]any{"vulnerabilities": map[string]int{"high": 1, "total": 1}}})
	for _, name := range []string{"all.json", "prod.json"} {
		put(t, filepath.Join(target, name), native)
	}
	env := testEnv()
	env.advisoryTransport = adviceTransport(emptyPackageAdvisories)
	env.packageTransport = adviceTransport(projectionRegistry)
	return target, env
}

// emptyPackageAdvisories answers OSV package queries with no advisory, so the captured advisory
// coverage of every package is complete; any other advisory request finds nothing.
func emptyPackageAdvisories(req *http.Request) (*http.Response, error) {
	if req.URL.Path == "/v1/query" {
		return releaseReply([]byte(`{}`))
	}
	return noAdvisoryLookup(req)
}

func projectionRegistry(req *http.Request) (*http.Response, error) {
	name := strings.TrimPrefix(req.URL.Path, "/")
	var releases map[string]map[string]string
	switch name {
	case "zz-runner":
		releases = map[string]map[string]string{"1.0.0": {"zz-oldhttp": "^1.0.0", "zz-helper": "^1.0.0"},
			"2.0.0": {"zz-newhttp": "^1.0.0", "zz-helper": "^1.1.0"}}
	case "zz-oldhttp":
		releases = map[string]map[string]string{"1.0.0": {}}
	case "zz-newhttp":
		releases = map[string]map[string]string{"1.0.0": {"zz-tiny": "^1.0.0"}}
	case "zz-tiny":
		releases = map[string]map[string]string{"1.0.0": {}, "1.1.0": {"zz-last": "^1.0.0"}}
	case "zz-last":
		releases = map[string]map[string]string{"1.0.0": {}}
	default:
		return &http.Response{StatusCode: 503, Body: http.NoBody}, nil
	}
	versions := map[string]any{}
	for version, deps := range releases {
		versions[version] = map[string]any{"name": name, "version": version, "dependencies": deps,
			"dist": map[string]string{"tarball": fmt.Sprintf("https://registry.npmjs.org/%s/-/%s-%s.tgz", name, name, version)}}
	}
	data, _ := json.Marshal(map[string]any{"name": name, "versions": versions})
	return releaseReply(data)
}

type projectionCompanion struct {
	Candidates []facts.ProjectCandidates `json:"candidates"`
}

func runnerRecommendation(t *testing.T, companion []byte) (facts.ProjectCandidates, facts.Recommendation) {
	t.Helper()
	var doc projectionCompanion
	if err := json.Unmarshal(companion, &doc); err != nil {
		t.Fatal(err)
	}
	for _, rec := range *doc.Candidates[0].Recommendations {
		if rec.Controller.Name == "zz-runner" {
			return doc.Candidates[0], rec
		}
	}
	t.Fatalf("no zz-runner recommendation: %s", companion)
	return facts.ProjectCandidates{}, facts.Recommendation{}
}

func projectedHeld(rec facts.Recommendation) []string {
	for _, trial := range rec.Evaluated {
		if trial.Target == "2.0.0" && trial.Projected {
			return trial.Held
		}
	}
	return nil
}

// replayExact replays a bundle offline and checks the companion and the saved inputs are
// reproduced byte for byte.
func replayExact(t *testing.T, env Env, out, replay string) {
	t.Helper()
	env.packageTransport, env.advisoryTransport = failingTransport(t), failingTransport(t)
	expect(t, 0, env, "ingest", "--raw", out, "--out", replay)
	for _, name := range []string{companionName, candidateInputsPath} {
		if !bytes.Equal(get(t, filepath.Join(replay, name)), get(t, filepath.Join(out, name))) {
			t.Fatalf("raw replay does not reproduce %s", name)
		}
	}
}

func savedStops(t *testing.T, out string) map[string]string {
	t.Helper()
	plain, err := gunzipBytes(get(t, filepath.Join(out, candidateInputsPath)), candidateInputLimit)
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := freshness.DecodeCandidateSnapshot(plain)
	if err != nil {
		t.Fatal(err)
	}
	return snapshot.ProjectionStops
}

// AC9: projection is deterministic and replays byte for byte, including runs whose projections
// stopped at the lookup allowance or the time bound; the previous evaluator's bundle needs
// --reevaluate.
func TestProjectionRawReplay(t *testing.T) {
	dir := t.TempDir()
	target, env := projectionTarget(t, dir)
	out := filepath.Join(dir, "out")
	recommendationRun(t, env, target, out, "--no-cache", "--usage-scan=off")
	companion := get(t, filepath.Join(out, companionName))
	_, rec := runnerRecommendation(t, companion)
	if rec.Projection == nil || rec.Actions[0].Target != "2.0.0" || len(rec.Covered) != 1 || rec.Covered[0].Reason != "removed_by_target" {
		t.Fatalf("projected recommendation: %+v", rec)
	}
	second := filepath.Join(dir, "second")
	recommendationRun(t, env, target, second, "--no-cache", "--usage-scan=off")
	if !bytes.Equal(get(t, filepath.Join(second, companionName)), companion) {
		t.Fatal("two live runs give different companions")
	}
	replayExact(t, env, out, filepath.Join(dir, "replay"))

	previous := evaluatorBundle(t, out, filepath.Join(dir, "previous"), recommendationEvaluator-1)
	if result := expect(t, 3, env, "ingest", "--raw", previous, "--out", filepath.Join(dir, "refused")); !strings.Contains(result.stderr, "--reevaluate") {
		t.Fatalf("mismatch error does not name --reevaluate: %s", result.stderr)
	}
	again := filepath.Join(dir, "reevaluated")
	env.packageTransport, env.advisoryTransport = failingTransport(t), failingTransport(t)
	expect(t, 0, env, "ingest", "--raw", previous, "--reevaluate", "--out", again)
	if !bytes.Equal(get(t, filepath.Join(again, companionName)), companion) {
		t.Fatal("re-evaluation differs from this evaluator's companion on the same inputs")
	}

	t.Run("lookup allowance", func(t *testing.T) {
		target, env := projectionTarget(t, t.TempDir())
		serial(t)
		saved := projectionLookupAllowance
		projectionLookupAllowance = 0
		defer func() { projectionLookupAllowance = saved }()
		out := filepath.Join(t.TempDir(), "out")
		recommendationRun(t, env, target, out, "--no-cache", "--usage-scan=off")
		project, rec := runnerRecommendation(t, get(t, filepath.Join(out, companionName)))
		if rec.Projection != nil || !slices.Contains(projectedHeld(rec), "projection_metadata_incomplete") ||
			!slices.Equal(project.Limits, []string{facts.ProjectionLookups}) || savedStops(t, out)["zz-tiny"] != freshness.ProjectionLookupsStop {
			t.Fatalf("allowance stop: %+v limits %v stops %v", rec.Evaluated, project.Limits, savedStops(t, out))
		}
		replayExact(t, env, out, filepath.Join(t.TempDir(), "replay"))
	})
	t.Run("time bound", func(t *testing.T) {
		target, env := projectionTarget(t, t.TempDir())
		var mu sync.Mutex
		now := fixedTime
		env.Now = func() time.Time {
			mu.Lock()
			defer mu.Unlock()
			now = now.Add(61 * time.Second)
			return now
		}
		out := filepath.Join(t.TempDir(), "out")
		recommendationRun(t, env, target, out, "--no-cache", "--usage-scan=off")
		project, rec := runnerRecommendation(t, get(t, filepath.Join(out, companionName)))
		if rec.Projection != nil || !slices.Contains(projectedHeld(rec), "projection_limit") ||
			!slices.Equal(project.Limits, []string{facts.ProjectionTime}) || savedStops(t, out)["zz-last"] != freshness.ProjectionTimeStop {
			t.Fatalf("time stop: %+v limits %v stops %v", rec.Evaluated, project.Limits, savedStops(t, out))
		}
		replayExact(t, env, out, filepath.Join(t.TempDir(), "replay"))
	})
}

// A prefetch never fetches a package whose projection lookup the allowance has stopped.
func TestProjectionPrefetchRespectsAllowance(t *testing.T) {
	target, env := projectionTarget(t, t.TempDir())
	serial(t)
	saved := projectionLookupAllowance
	projectionLookupAllowance = 0
	defer func() { projectionLookupAllowance = saved }()
	var mu sync.Mutex
	var asked []string
	env.packageTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
		mu.Lock()
		asked = append(asked, strings.TrimPrefix(req.URL.Path, "/"))
		mu.Unlock()
		return projectionRegistry(req)
	})
	out := filepath.Join(t.TempDir(), "out")
	recommendationRun(t, env, target, out, "--no-cache", "--usage-scan=off")
	stops := savedStops(t, out)
	if len(stops) == 0 {
		t.Fatal("no projection lookup was stopped")
	}
	for _, name := range asked {
		if stops[name] != "" {
			t.Errorf("%s was fetched although its projection lookup was stopped (requests %v)", name, asked)
		}
	}
}
