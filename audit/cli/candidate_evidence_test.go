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
	"sync"
	"sync/atomic"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

func TestCandidateReplayAndNetwork(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "npm/mixed")
	env := testEnv()
	env.advisoryTransport = adviceTransport(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 404, Body: http.NoBody}, nil
	})
	calls := 0
	// Prefetch fetches concurrently; the mutex orders the stub\'s counter.
	var callsMu sync.Mutex
	env.packageTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
		callsMu.Lock()
		calls++
		callsMu.Unlock()
		if req.URL.Host != "registry.npmjs.org" {
			t.Fatalf("unexpected package source: %s", req.URL.Host)
		}
		name := strings.TrimPrefix(req.URL.Path, "/")
		body := fmt.Sprintf(`{"name":%q,"versions":{"99.0.0":{"name":%q,"version":"99.0.0"}}}`, name, name)
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	base := filepath.Join(dir, "base")
	expect(t, 0, env, "run", "--target", target, "--out", base, "--sources", "osv")
	if calls != 0 {
		t.Fatal("candidate metadata was requested by default")
	}
	out := filepath.Join(dir, "candidates")
	expect(t, 2, env, "run", "--target", target, "--out", out, "--inspect-artifacts")
	expect(t, 0, env, "run", "--target", target, "--out", out, "--sources", "osv", "--remediation-facts")
	data := get(t, filepath.Join(out, companionName))
	if calls == 0 || !bytes.Contains(data, []byte(`"candidates"`)) {
		t.Fatal("opt-in candidate results did not use registry evidence")
	}
	f := findings(t, out)
	enabled, inspect := f.Run.CandidateOptions()
	if !enabled || inspect || f.Remediation.Projects[0].Candidates == "" {
		t.Fatal("missing effective candidate mode")
	}
	captured := calls
	replay := filepath.Join(dir, "replay")
	expect(t, 0, env, "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay)
	if calls != captured || !bytes.Equal(data, get(t, filepath.Join(replay, companionName))) {
		t.Fatal("replay made requests or changed candidate evidence")
	}
	// 09: the saved assessment is the per-controller detail of report.html and the candidate
	// evaluation condition of summary.md.
	for name, want := range map[string]string{"report.html": `<details class="controller">`, "summary.md": "Candidate evaluation: on."} {
		if !bytes.Contains(get(t, filepath.Join(replay, name)), []byte(want)) {
			t.Errorf("%s lost saved candidate assessment", name)
		}
	}
	expect(t, 0, env, "enrich", "--out", out, "--offline", "--remediation-facts")
	if calls != captured || !bytes.Contains(get(t, filepath.Join(out, companionName)), []byte(`"candidates"`)) {
		t.Fatal("offline enrichment made requests or lost candidate coverage")
	}
}

func TestCandidateEnrichInputs(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "npm/mixed")
	out := filepath.Join(dir, "out")
	env := testEnv()
	expect(t, 0, env, "run", "--target", target, "--out", out, "--remediation-facts")
	original := get(t, filepath.Join(out, "findings.json"))
	if err := os.RemoveAll(filepath.Join(out, "raw")); err != nil {
		t.Fatal(err)
	}
	expect(t, 3, env, "enrich", "--out", out, "--offline", "--remediation-facts")
	if !bytes.Equal(original, get(t, filepath.Join(out, "findings.json"))) {
		t.Fatal("failed refresh modified findings")
	}
	expect(t, 0, env, "enrich", "--out", out, "--offline")
	if f := findings(t, out); f.Remediation != nil || f.Totals.Copies != nil {
		t.Fatal("findings-only upgrade retained stale copy evidence")
	}
	if _, err := os.Lstat(filepath.Join(out, companionName)); !os.IsNotExist(err) {
		t.Fatal("findings-only upgrade retained stale companion")
	}
}

// npm and pnpm apply overrides only from the root manifest, so overrides a dependency release
// publishes never reach the evaluator.
func TestDependencyReleaseOverridesIgnored(t *testing.T) {
	evidence := &candidateEvidence{snapshot: freshness.CandidateSnapshot{Packages: map[string]freshness.CandidatePackage{
		"dep": {Complete: true, Releases: map[string]freshness.CandidateRelease{
			"1.0.0": {Integrity: "sha512-x", Overrides: map[string]string{"child": "9.9.9"}},
		}},
	}}}
	got := evidence.Releases(facts.Node{Name: "dep", Ecosystem: "npm", Public: true})
	release, ok := got.Releases["1.0.0"]
	if !ok || release.Overrides == nil || len(release.Overrides) != 0 {
		t.Fatalf("dependency release overrides reached the evaluator: %+v", release.Overrides)
	}
}

// A package's published advisories travel with its release evidence into the saved inputs
// and reach the evaluator, so replay needs no network.
func TestCandidateAdvisoriesCapturedAndReplayed(t *testing.T) {
	parallel(t)
	evidence := &candidateEvidence{snapshot: freshness.CandidateSnapshot{Packages: map[string]freshness.CandidatePackage{
		"dep": {Complete: true, AdvisoriesChecked: true,
			Advisories: []freshness.CandidateAdvisory{{ID: "GHSA-1", Affected: []model.OSVAffected{{Ecosystem: "npm", Package: "dep", Versions: []string{"1.0.0"}}}}},
			Releases:   map[string]freshness.CandidateRelease{"1.0.0": {Integrity: "sha512-x"}}},
		"bare": {Complete: true, AdvisoryReason: "advisories_offline", Releases: map[string]freshness.CandidateRelease{"1.0.0": {}}},
	}}}
	got := evidence.Releases(facts.Node{Name: "dep", Ecosystem: "npm", Public: true})
	if !got.AdvisoriesComplete || len(got.Advisories) != 1 || got.Advisories[0].ID != "GHSA-1" {
		t.Fatalf("advisories did not reach the evaluator: %+v", got)
	}
	if bare := evidence.Releases(facts.Node{Name: "bare", Ecosystem: "npm", Public: true}); bare.AdvisoriesComplete || len(bare.Advisories) != 0 {
		t.Fatalf("missing advisory evidence reported complete: %+v", bare)
	}

	fakeTools(t, "npm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "npm/mixed")
	env := testEnv()
	var queries atomic.Int32
	env.advisoryTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
		if req.Method == http.MethodPost && req.URL.Path == "/v1/query" {
			queries.Add(1)
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"vulns":[]}`))}, nil
		}
		return &http.Response{StatusCode: 404, Body: http.NoBody}, nil
	})
	env.packageTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
		name := strings.TrimPrefix(req.URL.Path, "/")
		body := fmt.Sprintf(`{"name":%q,"versions":{"99.0.0":{"name":%q,"version":"99.0.0"}}}`, name, name)
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	out := filepath.Join(dir, "out")
	expect(t, 0, env, "run", "--target", target, "--out", out, "--sources", "osv", "--remediation-facts")
	inputs, err := gunzipBytes(get(t, filepath.Join(out, filepath.FromSlash(candidateInputsPath))), candidateInputLimit)
	if err != nil || queries.Load() == 0 || !bytes.Contains(inputs, []byte(`"advisories_checked":true`)) {
		t.Fatalf("advisory evidence was not captured (%d queries)", queries.Load())
	}
	captured := queries.Load()
	replay := filepath.Join(dir, "replay")
	expect(t, 0, env, "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay)
	if queries.Load() != captured || !bytes.Equal(get(t, filepath.Join(out, companionName)), get(t, filepath.Join(replay, companionName))) {
		t.Fatal("replay queried advisories or changed the companion")
	}
}

func TestCandidateInputsKeepKnownEmpty(t *testing.T) {
	parallel(t)
	no := false
	tarball := func(version string) string {
		return "https://registry.npmjs.org/dep/-/dep-" + version + ".tgz"
	}
	snapshot := freshness.CandidateSnapshot{Schema: "zazzles.audit.candidate-inputs/v1", Artifacts: map[string]freshness.CandidateArchive{},
		Packages: map[string]freshness.CandidatePackage{"dep": {Fetched: fixedTime, Complete: true, Releases: map[string]freshness.CandidateRelease{
			// Known-empty: every map and list evidenced empty.
			"1.0.0": {Dependencies: map[string]string{}, OptionalDependencies: map[string]string{}, PeerDependencies: map[string]string{},
				Engines: map[string]string{}, Overrides: map[string]string{}, Bundled: []string{}, Deprecated: &no,
				Tarball: tarball("1.0.0"), Integrity: "sha512-" + strings.Repeat("A", 86) + "=="},
			// Unknown: nothing evidenced.
			"2.0.0": {Tarball: tarball("2.0.0")},
			// Omitted by a full release manifest: read as known-empty.
			"3.0.0": {Dependencies: map[string]string{"x": "^1.0.0"}, Tarball: tarball("3.0.0"),
				OmittedFields: []string{"bundled", "deprecated", "engines", "optional_dependencies", "overrides", "peer_dependencies"}},
		}}}}
	releases := func(s freshness.CandidateSnapshot) map[string]facts.Release {
		evidence := &candidateEvidence{snapshot: s}
		return evidence.Releases(facts.Node{Name: "dep", Ecosystem: "npm", Public: true}).Releases
	}
	plain, err := freshness.EncodeCandidateSnapshot(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	compressed, err := gzipBytes(plain)
	if err != nil {
		t.Fatal(err)
	}
	decompressed, err := gunzipBytes(compressed, candidateInputLimit)
	if err != nil || !bytes.Equal(decompressed, plain) {
		t.Fatalf("gzip round trip: %v", err)
	}
	decoded, err := freshness.DecodeCandidateSnapshot(decompressed)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(plain, []byte(`"1.0.0":{"dependencies":{},`)) || !bytes.Contains(plain, []byte(`"2.0.0":{"tarball":`)) ||
		bytes.Contains(plain, []byte("null")) || bytes.Contains(plain, []byte("omitted_fields")) || !bytes.Contains(plain, []byte(`"integrity":"sha512-`)) {
		t.Fatalf("known-empty and unknown are not distinct in %s", plain)
	}
	before, after := releases(snapshot), releases(decoded)
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("evaluator inputs changed:\n%+v\n%+v", before, after)
	}
	for version, release := range before {
		if facts.CompleteRelease(release) != facts.CompleteRelease(after[version]) || facts.TerminalRelease(release) != facts.TerminalRelease(after[version]) {
			t.Errorf("%s: release predicates changed", version)
		}
	}
	if !facts.TerminalRelease(after["1.0.0"]) || facts.CompleteRelease(after["2.0.0"]) || after["2.0.0"].Dependencies != nil {
		t.Fatal("known-empty and unknown releases read alike")
	}
	// An old file with omitted_fields still decodes as before.
	legacy := get(t, filepath.Join("..", "testdata", "recommendations", "legacy08", "raw", "remediation-inputs.json"))
	old, err := freshness.DecodeLegacyCandidateSnapshot(legacy)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := freshness.DecodeCandidateSnapshot(legacy); err == nil {
		t.Fatal("an old file passed as compact inputs")
	}
	reencoded, err := freshness.EncodeCandidateSnapshot(old)
	if err != nil {
		t.Fatal(err)
	}
	fresh, err := freshness.DecodeCandidateSnapshot(reencoded)
	if err != nil {
		t.Fatal(err)
	}
	for name := range old.Packages {
		a := (&candidateEvidence{snapshot: old}).Releases(facts.Node{Name: name, Ecosystem: "npm", Public: true})
		b := (&candidateEvidence{snapshot: fresh}).Releases(facts.Node{Name: name, Ecosystem: "npm", Public: true})
		if !reflect.DeepEqual(a, b) || len(a.Releases) == 0 || !facts.CompleteRelease(a.Releases["1.0.0"]) {
			t.Fatalf("%s: old omitted_fields evidence reads differently", name)
		}
	}
	// Replay of a bundle whose registry documents omit fields reproduces the companion.
	dir := t.TempDir()
	target, env := recommendationFixture(t, dir)
	out, replay := filepath.Join(dir, "out"), filepath.Join(dir, "replay")
	recommendationRun(t, env, target, out)
	expect(t, 0, env, "ingest", "--raw", out, "--out", replay)
	if !bytes.Equal(get(t, filepath.Join(out, companionName)), get(t, filepath.Join(replay, companionName))) {
		t.Fatal("replay of known-empty inputs changed the companion")
	}
}
