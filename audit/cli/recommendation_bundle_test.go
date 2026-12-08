package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/cachedir"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

const recommendationSecond = "zazzles-fixture-second"
const recommendationDirect = "zazzles-fixture-direct"

func nodeRecommendationLock(gap bool) (manifest, lock string) {
	dependencies := map[string]string{recommendationParent: "1.0.0", recommendationDirect: "^1.0.0"}
	packages := map[string]any{
		"": map[string]any{"name": "fixture-node", "version": "1.0.0", "dependencies": dependencies},
	}
	for _, name := range []string{recommendationParent, recommendationChild, recommendationSecond, recommendationDirect} {
		row := map[string]any{"name": name, "version": "1.0.0", "resolved": "https://registry.npmjs.org/" + name + "/-/" + name + "-1.0.0.tgz"}
		if name == recommendationParent {
			row["dependencies"] = map[string]string{recommendationChild: "1.0.0", recommendationSecond: "1.0.0"}
		}
		packages["node_modules/"+name] = row
	}
	if gap {
		dependencies["zazzles-fixture-other"] = "1.0.0"
		packages["node_modules/zazzles-fixture-other"] = map[string]any{"version": "1.0.0", "dependencies": map[string]string{"zazzles-fixture-missing": "^1.0.0"}}
	}
	manifestBytes, _ := json.Marshal(map[string]any{"name": "fixture-node", "version": "1.0.0", "dependencies": dependencies})
	lockBytes, _ := json.Marshal(map[string]any{"name": "fixture-node", "lockfileVersion": 3, "packages": packages})
	return string(manifestBytes), string(lockBytes)
}

func nodeRecommendationNative(pnpm bool) string {
	vulnerabilities := make(map[string]any)
	for i, name := range []string{recommendationChild, recommendationSecond, recommendationDirect} {
		id := 100 + i
		if pnpm {
			route := name
			if name != recommendationDirect {
				route = recommendationParent + ">" + name
			}
			vulnerabilities[fmt.Sprint(id)] = map[string]any{
				"id": id, "module_name": name, "title": "Fixture advisory", "severity": "high", "vulnerable_versions": "<1.1.0", "patched_versions": ">=1.1.0",
				"findings": []any{map[string]any{"version": "1.0.0", "paths": []string{".>" + route}}},
			}
		} else {
			vulnerabilities[name] = map[string]any{
				"name": name, "isDirect": name == recommendationDirect, "severity": "high", "range": "<1.1.0",
				"nodes": []string{"node_modules/" + name}, "fixAvailable": true,
				"via": []any{map[string]any{"source": id, "name": name, "title": "Fixture advisory", "severity": "high", "range": "<1.1.0"}},
			}
		}
	}
	meta := map[string]any{"vulnerabilities": map[string]int{"high": 3, "total": 3}}
	var data []byte
	if pnpm {
		data, _ = json.Marshal(map[string]any{"advisories": vulnerabilities, "metadata": meta})
	} else {
		data, _ = json.Marshal(map[string]any{"auditReportVersion": 2, "vulnerabilities": vulnerabilities, "metadata": meta})
	}
	return string(data)
}

func npmRecommendationResponse(req *http.Request) (*http.Response, error) {
	name := strings.TrimPrefix(req.URL.Path, "/")
	releases := map[string]any{}
	add := func(version string, deps map[string]string) {
		releases[version] = map[string]any{"name": name, "version": version, "dependencies": deps,
			"dist": map[string]string{"tarball": "https://registry.npmjs.org/" + name + "/-/" + name + "-" + version + ".tgz"}}
	}
	if name == recommendationParent {
		add("1.0.0", map[string]string{recommendationChild: "1.0.0", recommendationSecond: "1.0.0"})
		add("1.0.1", map[string]string{recommendationChild: "^1.1.0", recommendationSecond: "1.0.0"})
		add("1.0.2", map[string]string{recommendationChild: "^1.1.0", recommendationSecond: "^1.1.0"})
	} else {
		add("1.0.0", map[string]string{})
		add("1.1.0", map[string]string{})
	}
	data, _ := json.Marshal(map[string]any{"name": name, "versions": releases})
	return releaseReply(data)
}

func pnpmRecommendationLock(variant bool) string {
	data := fmt.Sprintf(`lockfileVersion: '9.0'
importers:
  .:
    dependencies:
      %[1]s: {specifier: 1.0.0, version: 1.0.0}
      %[2]s: {specifier: ^1.0.0, version: 1.0.0}
`, recommendationParent, recommendationDirect)
	if variant {
		data += "      zazzles-fixture-retainer: {specifier: 1.0.0, version: 1.0.0}\n"
	}
	data += "packages:\n"
	for _, name := range []string{recommendationChild, recommendationSecond, recommendationParent, recommendationDirect, "zazzles-fixture-retainer"} {
		data += fmt.Sprintf("  %[1]s@1.0.0:\n    resolution: {tarball: 'https://registry.npmjs.org/%[1]s/-/%[1]s-1.0.0.tgz'}\n", name)
	}
	data += fmt.Sprintf(`snapshots:
  %[1]s@1.0.0: {}
  %[2]s@1.0.0: {}
  %[3]s@1.0.0: {}
  %[4]s@1.0.0:
    dependencies:
      %[1]s: 1.0.0
      %[2]s: 1.0.0
`, recommendationChild, recommendationSecond, recommendationDirect, recommendationParent)
	if variant {
		data += fmt.Sprintf("  %[1]s@1.0.0(zazzles-fixture-peer@1.0.0): {}\n  zazzles-fixture-retainer@1.0.0:\n    dependencies:\n      %[1]s: 1.0.0(zazzles-fixture-peer@1.0.0)\n", recommendationChild)
	}
	return data
}

func TestNodeRecommendationAdapters(t *testing.T) {
	fakeTools(t)
	for _, mode := range []string{"npm", "npm-platform", "npm-nested-override", "pnpm", "pnpm-peer", "pnpm-override"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			target, out := filepath.Join(dir, "target"), filepath.Join(dir, "out")
			manifest, lock := nodeRecommendationLock(false)
			tool, lockName := "npm", "package-lock.json"
			if strings.HasPrefix(mode, "pnpm") {
				tool, lockName = "pnpm", "pnpm-lock.yaml"
				lock = pnpmRecommendationLock(mode == "pnpm-peer")
			}
			if mode == "npm-platform" {
				manifest = strings.Replace(manifest, `"name":"fixture-node"`, `"name":"fixture-node","os":["linux"],"optionalDependencies":{"fixture-darwin":"1.0.0"}`, 1)
				lock = strings.Replace(lock, `"packages":{"":{`, `"packages":{"node_modules/fixture-darwin":{"version":"1.0.0","os":["darwin"]},"":{"optionalDependencies":{"fixture-darwin":"1.0.0"},`, 1)
			}
			if mode == "npm-nested-override" {
				manifest = strings.Replace(manifest, `"name":"fixture-node"`, `"name":"fixture-node","overrides":{"zazzles-fixture-parent":{"zazzles-fixture-child":"1.0.0"}}`, 1)
			}
			if mode == "pnpm-override" {
				put(t, filepath.Join(target, "pnpm-workspace.yaml"), []byte("overrides:\n  zazzles-fixture-parent>zazzles-fixture-child: 1.0.0\n"))
			}

			put(t, filepath.Join(target, "package.json"), []byte(manifest))
			put(t, filepath.Join(target, lockName), []byte(lock))
			input := filepath.Join(dir, "audit.json")
			put(t, input, []byte(nodeRecommendationNative(tool == "pnpm")))
			env := testEnv()
			env.advisoryTransport = adviceTransport(noAdvisoryLookup)
			env.packageTransport = adviceTransport(npmRecommendationResponse)
			expect(t, 0, env, "ingest", "--target", target, "--out", out, "--sources", "osv", "--remediation-facts", "--min-release-age=0", "--"+tool+"-all", input, "--"+tool+"-prod", input)
			data := readRecommendationCompanion(t, out).Candidates[0]
			i := slices.IndexFunc(*data.Recommendations, func(r facts.Recommendation) bool { return r.Controller.Name == recommendationParent })
			if i < 0 {
				t.Fatalf("missing controller: %+v", data)
			}
			rec := (*data.Recommendations)[i]
			if mode == "npm-nested-override" {
				// A nested override holds only the package it pins; its sibling is still assessed.
				child := slices.IndexFunc(rec.Remaining, func(copy facts.RecommendationCopy) bool { return copy.Name == "zazzles-fixture-child" })
				if rec.Coverage == "complete" || child < 0 || rec.Remaining[child].Reason != "override_unverified" ||
					slices.ContainsFunc(rec.Covered, func(copy facts.RecommendationCopy) bool { return copy.Name == "zazzles-fixture-child" }) {
					t.Fatalf("nested override was not held for its package: %+v", rec)
				}
				return
			} else if strings.HasSuffix(mode, "override") {
				if rec.Status != "unknown" || rec.Coverage == "complete" || rec.Reason != "overrides_incompletely_captured" ||
					len(rec.GapIDs) == 0 || len(rec.Covered) != 0 {
					t.Fatalf("unprojected override did not hold the recommendation: %+v", rec)
				}
				if mode == "pnpm-override" {
					historical := filepath.Join(dir, "historical")
					expect(t, 0, env, "ingest", "--target", target, "--out", historical, "--sources", "osv", "--pnpm-all", input, "--pnpm-prod", input)
					expect(t, 0, env, "enrich", "--out", historical, "--sources", "osv", "--remediation-facts", "--min-release-age=0")
					refreshed := readRecommendationCompanion(t, historical).Candidates[0]
					if !slices.ContainsFunc(*refreshed.Recommendations, func(r facts.Recommendation) bool {
						return r.Controller.Name == recommendationParent && r.Reason == "declarations_unavailable" && r.Status == "unknown"
					}) {
						t.Fatalf("historical enrich treated missing pnpm declaration check as verified: %+v", refreshed)
					}
				}

				return
			}

			if rec.Status != "candidate-found" || len(rec.Covered) != 2 || rec.Actions[0].Target != "1.0.2" || rec.ConditionalCopies != 2 {
				t.Fatalf("unexpected recommendation: %+v", rec)
			}
			if mode == "pnpm-peer" {
				if rec.Coverage != "partial" || len(rec.Remaining) != 1 || !strings.Contains(rec.Remaining[0].Location, "(zazzles-fixture-peer@") {
					t.Fatalf("lost peer-qualified vulnerable copy: %+v", rec)
				}
			} else if rec.Coverage != "complete" {
				t.Fatalf("equivalent lock graph changed coverage: %+v", rec)
			}
			if mode == "npm-platform" && !slices.ContainsFunc(*data.EdgeGaps, func(g facts.EdgeGap) bool {
				return g.Excluded && g.Edge.Name == "fixture-darwin" && g.Edge.ExcludedBy == "declared-os:linux"
			}) {
				t.Fatalf("platform exclusion lacks captured declaration evidence: %+v", *data.EdgeGaps)
			}

		})
	}
}

func TestRecommendationBundleReplay(t *testing.T) {
	// The offline refresh below reads the registry documents the first run left in the shared cache.
	t.Setenv(cachedir.EnvVar, t.TempDir())
	fakeTools(t, "npm")
	dir := t.TempDir()
	target, out := filepath.Join(dir, "target"), filepath.Join(dir, "out")
	manifest, lock := nodeRecommendationLock(true)
	put(t, filepath.Join(target, "package.json"), []byte(manifest))
	put(t, filepath.Join(target, "package-lock.json"), []byte(lock))
	input := []byte(nodeRecommendationNative(false))
	for _, name := range []string{"all.json", "prod.json"} {
		put(t, filepath.Join(target, name), input)
	}
	env := testEnv()
	env.advisoryTransport = adviceTransport(noAdvisoryLookup)
	calls := 0
	// Prefetch fetches concurrently; the mutex orders the stub\'s counter.
	var callsMu sync.Mutex
	env.packageTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
		callsMu.Lock()
		calls++
		callsMu.Unlock()
		return npmRecommendationResponse(req)
	})
	before := filepath.Join(dir, "before")
	expect(t, 1, env, "run", "--target", target, "--out", before, "--sources", "osv", "--fail-on", "high")
	expect(t, 1, env, "run", "--target", target, "--out", out, "--sources", "osv", "--fail-on", "high", "--remediation-facts", "--min-release-age=0")
	data := get(t, filepath.Join(out, companionName))
	original := findings(t, before)
	captured := calls
	raw := filepath.Join(out, "raw")
	b, err := readBundle(raw)
	if err != nil {
		t.Fatal(err)
	}
	if b.Manifest.CandidateEvaluationVersion == nil || *b.Manifest.CandidateEvaluationVersion != recommendationEvaluator || calls == 0 {
		t.Fatal("missing current evaluator capture or registry request")
	}
	// The companion records the evaluator that produced it, so a reader of remediation.json
	// alone can tell which recommendation fields were computed.
	var companion struct {
		Version *int `json:"candidate_evaluation_version"`
	}
	if err := json.Unmarshal(data, &companion); err != nil || companion.Version == nil || *companion.Version != recommendationEvaluator {
		t.Fatalf("companion evaluator version = %v, %v", companion.Version, err)
	}
	replay, external := filepath.Join(dir, "replay"), filepath.Join(dir, "external")
	expect(t, 1, env, "ingest", "--raw", raw, "--out", replay)
	expect(t, 1, env, "ingest", "--target", target, "--out", external, "--sources", "osv", "--fail-on", "high", "--remediation-facts", "--min-release-age=0",
		"--no-cache", "--npm-all", filepath.Join(target, "all.json"), "--npm-prod", filepath.Join(target, "prod.json"))
	for _, folder := range []string{replay, external} {
		got := findings(t, folder)
		if !bytes.Equal(data, get(t, filepath.Join(folder, companionName))) || got.Projects[0].Counts != original.Projects[0].Counts {
			t.Fatalf("recommendation or native counts differed in %s", filepath.Base(folder))
		}
	}
	if calls != 2*captured {
		t.Fatalf("unexpected replay or external requests: %d (original %d)", calls, captured)
	}
	captured = calls
	expect(t, 1, env, "enrich", "--out", out, "--sources", "osv", "--offline", "--remediation-facts", "--min-release-age=0")
	var online copyCompanion
	if err := json.Unmarshal(data, &online); err != nil {
		t.Fatal(err)
	}
	offline := readRecommendationCompanion(t, out)
	if calls != captured || !reflect.DeepEqual(online.Candidates[0].Recommendations, offline.Candidates[0].Recommendations) ||
		!reflect.DeepEqual(online.Candidates[0].EdgeGaps, offline.Candidates[0].EdgeGaps) {
		t.Fatal("offline cache refresh changed normalized recommendations or used network")
	}

	if got := get(t, filepath.Join(target, "package-lock.json")); digest(got) != digest([]byte(lock)) {
		t.Fatal("lock file digest changed")
	}

	frozenPath := filepath.Join("../testdata", "recommendations", "legacy08", "raw")
	if *update {
		legacy := filepath.Join(dir, "legacy")
		b.candidates.evaluator = 0
		f := b.normalize()
		f.Remediation = &model.Remediation{}
		if err := b.publish(legacy, f, false, nil); err != nil {
			t.Fatal(err)
		}
		if err := filepath.WalkDir(filepath.Join(legacy, "raw"), func(name string, item fs.DirEntry, err error) error {
			if err != nil || item.IsDir() {
				return err
			}
			rel, err := filepath.Rel(filepath.Join(legacy, "raw"), name)
			if err == nil {
				put(t, filepath.Join(frozenPath, rel), get(t, name))
			}
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	legacyOut := filepath.Join(dir, "restored-08")
	expect(t, 1, env, "ingest", "--raw", frozenPath, "--out", legacyOut)
	legacy := get(t, filepath.Join(frozenPath, companionName))
	if !bytes.Equal(legacy, get(t, filepath.Join(legacyOut, companionName))) ||
		bytes.Contains(get(t, filepath.Join(legacyOut, "raw", "run.json")), []byte("candidate_evaluation_version")) ||
		!bytes.Contains(legacy, []byte("unresolved_route")) || !bytes.Contains(data, []byte("range-refresh")) {
		t.Fatal("legacy and localized evaluators failed their replay contracts")
	}
	if calls != captured {
		t.Fatal("legacy replay made registry requests")
	}
	offlineBundle, err := readBundle(raw)
	if err != nil {
		t.Fatal(err)
	}
	checkRecommendationTamper(t, offlineBundle, env, raw, dir)
}

func checkRecommendationTamper(t *testing.T, b bundle, env Env, raw, dir string) {
	t.Helper()
	manifestPath := filepath.Join(raw, "run.json")
	companionPath := filepath.Join(raw, companionName)
	origManifest, origData := get(t, manifestPath), get(t, companionPath)
	inputPath := filepath.Join(raw, strings.TrimPrefix(candidateInputsPath, "raw/"))
	origInputs := get(t, inputPath)
	for _, mode := range []string{"digest", "semantic", "evaluator", "future-evidence"} {
		t.Run(mode, func(t *testing.T) {
			defer put(t, manifestPath, origManifest)
			defer put(t, companionPath, origData)
			defer put(t, inputPath, origInputs)
			changed := b.Manifest
			switch mode {
			case "digest":
				put(t, companionPath, append(bytes.Clone(origData), ' '))
			case "semantic":
				tampered := bytes.Replace(origData, []byte(`"coverage": "partial"`), []byte(`"coverage": "complete"`), 1)
				if bytes.Equal(tampered, origData) {
					t.Fatal("fixture lost partial coverage")
				}
				reference := *changed.Remediation
				reference.SHA256 = digest(tampered)
				changed.Remediation = &reference
				put(t, companionPath, tampered)
			case "evaluator":
				changed.CandidateEvaluationVersion = new(99)
			case "future-evidence":
				snapshot, err := freshness.DecodeCandidateSnapshot(origInputs)
				if err != nil {
					t.Fatal(err)
				}
				for name, pkg := range snapshot.Packages {
					if pkg.Releases != nil {
						pkg.Fetched = fixedTime.Add(time.Hour)
						snapshot.Packages[name] = pkg
					}
				}
				encoded, err := freshness.EncodeCandidateSnapshot(snapshot)
				if err != nil {
					t.Fatal(err)
				}
				put(t, inputPath, encoded)
				reference := *changed.CandidateInputs
				reference.SHA256 = digest(encoded)
				changed.CandidateInputs = &reference
			}
			if mode != "digest" {
				encoded, err := json.Marshal(changed)
				if err != nil {
					t.Fatal(err)
				}
				put(t, manifestPath, encoded)
			}
			result := expect(t, 3, env, "ingest", "--raw", raw, "--out", filepath.Join(dir, "invalid-"+mode))
			if mode == "semantic" && !strings.Contains(result.stderr, "remediation evidence does not match the audit inputs") {
				t.Fatalf("digest-valid false coverage did not reach semantic validation: %s", result.stderr)
			}
		})
	}
}
