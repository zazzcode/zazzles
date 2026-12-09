package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/schema"
)

// consolidatedTarget is an npm project with two controllers, zz-alpha and zz-beta, that both
// pin a shared child, zz-chip, which zz-kilo also pins. On zz-alpha's own graph the shared
// child's step is a zz-beta upgrade below the release zz-beta's own recommendation picks.
func consolidatedTarget(t *testing.T, dir string) (string, Env) {
	t.Helper()
	fakeTools(t, "npm")
	target := filepath.Join(dir, "target")
	roots := map[string]string{"zz-alpha": "^1.0.0", "zz-beta": "^1.0.0", "zz-kilo": "^1.0.0"}
	deps := map[string]map[string]string{"zz-alpha": {"zz-chip": "1.0.0"}, "zz-beta": {"zz-chip": "1.0.0", "zz-dent": "1.0.0"},
		"zz-kilo": {"zz-chip": "1.0.0"}}
	packages := map[string]any{"": map[string]any{"name": "fixture-consolidated", "version": "1.0.0", "dependencies": roots}}
	for _, name := range []string{"zz-alpha", "zz-beta", "zz-kilo", "zz-chip", "zz-dent"} {
		row := map[string]any{"name": name, "version": "1.0.0", "resolved": "https://registry.npmjs.org/" + name + "/-/" + name + "-1.0.0.tgz"}
		if deps[name] != nil {
			row["dependencies"] = deps[name]
		}
		packages["node_modules/"+name] = row
	}
	manifest, _ := json.Marshal(map[string]any{"name": "fixture-consolidated", "version": "1.0.0", "dependencies": roots})
	lock, _ := json.Marshal(map[string]any{"name": "fixture-consolidated", "lockfileVersion": 3, "packages": packages})
	put(t, filepath.Join(target, "package.json"), manifest)
	put(t, filepath.Join(target, "package-lock.json"), lock)
	vulnerabilities := map[string]any{}
	for i, name := range []string{"zz-alpha", "zz-chip", "zz-dent"} {
		vulnerabilities[name] = map[string]any{"name": name, "isDirect": name == "zz-alpha", "severity": "high", "range": "<1.1.0",
			"nodes": []string{"node_modules/" + name}, "fixAvailable": true,
			"via": []any{map[string]any{"source": 200 + i, "name": name, "title": "Fixture advisory", "severity": "high", "range": "<1.1.0"}}}
	}
	native, _ := json.Marshal(map[string]any{"auditReportVersion": 2, "vulnerabilities": vulnerabilities,
		"metadata": map[string]any{"vulnerabilities": map[string]int{"high": 3, "total": 3}}})
	for _, name := range []string{"all.json", "prod.json"} {
		put(t, filepath.Join(target, name), native)
	}
	env := testEnv()
	env.advisoryTransport = adviceTransport(noAdvisoryLookup)
	env.packageTransport = adviceTransport(consolidatedRegistry)
	return target, env
}

func consolidatedRegistry(req *http.Request) (*http.Response, error) {
	name := strings.TrimPrefix(req.URL.Path, "/")
	releases := map[string]map[string]string{"1.0.0": {}}
	switch name {
	case "zz-alpha":
		releases = map[string]map[string]string{"1.0.0": {"zz-chip": "1.0.0"}, "1.1.0": {"zz-chip": ">=1.1.0"}}
	case "zz-beta":
		releases = map[string]map[string]string{"1.0.0": {"zz-chip": "1.0.0", "zz-dent": "1.0.0"},
			"1.1.0": {"zz-chip": ">=1.1.0", "zz-dent": "1.0.0"}, "1.2.0": {"zz-chip": ">=1.1.0", "zz-dent": ">=1.1.0"}}
	case "zz-kilo":
		releases = map[string]map[string]string{"1.0.0": {"zz-chip": "1.0.0"}}
	case "zz-chip":
		releases = map[string]map[string]string{"1.0.0": {}, "1.1.0": {}, "1.2.0": {}}
	case "zz-dent":
		releases = map[string]map[string]string{"1.0.0": {}, "1.1.0": {}}
	}
	versions := map[string]any{}
	for version, deps := range releases {
		versions[version] = map[string]any{"name": name, "version": version, "dependencies": deps,
			"dist": map[string]string{"tarball": fmt.Sprintf("https://registry.npmjs.org/%s/-/%s-%s.tgz", name, name, version)}}
	}
	data, _ := json.Marshal(map[string]any{"name": name, "versions": versions})
	return releaseReply(data)
}

// AC6: a bundle of this evaluator replays byte for byte, and a bundle of the previous one is
// refused without --reevaluate and re-evaluated to the same companion with it.
func TestConsolidatedResidualRawReplay(t *testing.T) {
	dir := t.TempDir()
	target, env := consolidatedTarget(t, dir)
	out := filepath.Join(dir, "out")
	recommendationRun(t, env, target, out, "--no-cache", "--usage-scan=off")
	companion := get(t, filepath.Join(out, companionName))
	var doc struct {
		Candidates []facts.ProjectCandidates `json:"candidates"`
	}
	if err := json.Unmarshal(companion, &doc); err != nil {
		t.Fatal(err)
	}
	plan := doc.Candidates[0].Plan
	if plan == nil || len(plan.Recommendations) != 2 {
		t.Fatalf("plan = %+v", plan)
	}
	i := slices.IndexFunc(plan.Remaining, func(c facts.RecommendationCopy) bool { return c.Name == "zz-chip" })
	if i < 0 || slices.ContainsFunc(plan.Remaining[i].NextSteps, func(s facts.RecommendationStep) bool { return s.Package == "zz-beta" }) {
		t.Fatalf("the shared child keeps a step below the plan's zz-beta target: %+v", plan.Remaining)
	}
	if len(plan.CoveredCopies) != len(plan.Covered) || slices.Contains(plan.CoveredCopies, "") {
		t.Fatalf("covered_copies %v does not match covered %v", plan.CoveredCopies, plan.Covered)
	}
	env.packageTransport, env.advisoryTransport = failingTransport(t), failingTransport(t)
	replay := filepath.Join(dir, "replay")
	expect(t, 0, env, "ingest", "--raw", out, "--out", replay)
	if !bytes.Equal(get(t, filepath.Join(replay, companionName)), companion) {
		t.Fatal("raw replay does not reproduce remediation.json")
	}
	previous := evaluatorBundle(t, out, filepath.Join(dir, "previous"), recommendationEvaluator-1)
	result := expect(t, 3, env, "ingest", "--raw", previous, "--out", filepath.Join(dir, "refused"))
	if !strings.Contains(result.stderr, "--reevaluate") {
		t.Fatalf("mismatch error does not name --reevaluate: %s", result.stderr)
	}
	again := filepath.Join(dir, "reevaluated")
	expect(t, 0, env, "ingest", "--raw", previous, "--reevaluate", "--out", again)
	if !bytes.Equal(get(t, filepath.Join(again, companionName)), companion) {
		t.Fatal("re-evaluation differs from this evaluator's companion on the same inputs")
	}
	if mode, err := schema.ValidateBundle(again, recommendationEvaluator); err != nil || mode != schema.Current {
		t.Fatalf("re-evaluated bundle: %s %v", mode, err)
	}
}
