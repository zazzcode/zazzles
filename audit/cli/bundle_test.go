package cli

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/schema"
)

// recommendationFixture writes the npm recommendation target (with an unresolved edge) and an
// environment whose registry and advisory stubs answer it.
func recommendationFixture(t *testing.T, dir string) (string, Env) {
	t.Helper()
	fakeTools(t, "npm")
	target := filepath.Join(dir, "target")
	manifest, lock := nodeRecommendationLock(true)
	put(t, filepath.Join(target, "package.json"), []byte(manifest))
	put(t, filepath.Join(target, "package-lock.json"), []byte(lock))
	for _, name := range []string{"all.json", "prod.json"} {
		put(t, filepath.Join(target, name), []byte(nodeRecommendationNative(false)))
	}
	env := testEnv()
	env.advisoryTransport = adviceTransport(noAdvisoryLookup)
	env.packageTransport = adviceTransport(npmRecommendationResponse)
	return target, env
}

// recommendationRun audits the fixture with remediation facts and OSV enrichment.
func recommendationRun(t *testing.T, env Env, target, out string, extra ...string) {
	t.Helper()
	args := append([]string{"run", "--target", target, "--out", out, "--sources", "osv", "--remediation-facts", "--min-release-age=0"}, extra...)
	expect(t, 0, env, args...)
}

// failingTransport fails the test on any request.
func failingTransport(t *testing.T) http.RoundTripper {
	return adviceTransport(func(req *http.Request) (*http.Response, error) {
		t.Errorf("unexpected request to %s", req.URL)
		return &http.Response{StatusCode: 500, Body: http.NoBody}, nil
	})
}

// manifestFiles lists every path and digest run.json records for a file of the bundle.
func manifestFiles(t *testing.T, out string) map[string]string {
	t.Helper()
	var doc any
	if err := json.Unmarshal(get(t, filepath.Join(out, "raw", "run.json")), &doc); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	var walk func(v any)
	walk = func(v any) {
		switch value := v.(type) {
		case map[string]any:
			path, hasPath := value["path"].(string)
			sum, hasSum := value["sha256"].(string)
			if hasPath && hasSum && (strings.HasPrefix(path, "raw/") || path == "findings.json" || path == companionName) {
				files[path] = sum
			}
			for _, member := range value {
				walk(member)
			}
		case []any:
			for _, item := range value {
				walk(item)
			}
		}
	}
	walk(doc)
	return files
}

func TestBundleLayoutSingleCopies(t *testing.T) {
	parallel(t)
	dir := t.TempDir()
	target, env := recommendationFixture(t, dir)
	out := filepath.Join(dir, "out")
	recommendationRun(t, env, target, out)
	for _, name := range []string{"raw/enrichment.json", "raw/remediation.json", "candidate-metadata.json", "raw/remediation-inputs.json"} {
		if _, err := os.Stat(filepath.Join(out, filepath.FromSlash(name))); !os.IsNotExist(err) {
			t.Errorf("bundle contains %s", name)
		}
	}
	files := manifestFiles(t, out)
	for _, name := range []string{advisoryEvidencePath, companionName, candidateInputsPath} {
		if files[name] == "" {
			t.Errorf("run.json does not record %s", name)
		}
	}
	for name, sum := range files {
		if digest(get(t, filepath.Join(out, filepath.FromSlash(name)))) != sum {
			t.Errorf("%s does not match its recorded digest", name)
		}
	}
	m := runManifest(t, out)
	if m.AdvisoryEvidence == nil || m.AdvisoryEvidence.Path != "findings.json" || m.CandidateInputs.Path != candidateInputsPath {
		t.Fatalf("manifest paths: %+v %+v", m.AdvisoryEvidence, m.CandidateInputs)
	}
	if mode, err := schema.ValidateBundle(out, recommendationEvaluator); err != nil || mode != schema.Current {
		t.Fatalf("bundle does not validate in current mode: %s %v", mode, err)
	}
}

func TestCompactAndPrettyEncoding(t *testing.T) {
	parallel(t)
	dir := t.TempDir()
	target, env := recommendationFixture(t, dir)
	compact, pretty := filepath.Join(dir, "compact"), filepath.Join(dir, "pretty")
	recommendationRun(t, env, target, compact)
	recommendationRun(t, env, target, pretty, "--pretty")
	decode := func(data []byte) map[string]any {
		var value map[string]any
		if err := json.Unmarshal(data, &value); err != nil {
			t.Fatal(err)
		}
		// The run record holds --pretty and the companion digest follows its bytes.
		delete(value, "run")
		if r, ok := value["remediation"].(map[string]any); ok {
			delete(r, "sha256")
		}
		return value
	}
	for _, name := range []string{"findings.json", companionName} {
		small, indented := get(t, filepath.Join(compact, name)), get(t, filepath.Join(pretty, name))
		if bytes.IndexByte(small, '\n') != len(small)-1 {
			t.Errorf("%s is not compact with one trailing newline", name)
		}
		if !bytes.Contains(indented, []byte("\n  \"")) || indented[len(indented)-1] != '\n' {
			t.Errorf("%s is not indented with --pretty", name)
		}
		if !reflect.DeepEqual(decode(small), decode(indented)) {
			t.Errorf("compact and pretty %s decode to different values", name)
		}
	}
	if m := runManifest(t, pretty); m.Run == nil || !m.Run.Options.Pretty || runManifest(t, compact).Run.Options.Pretty {
		t.Fatal("run.options.pretty does not record --pretty")
	}
	replay := filepath.Join(dir, "replay")
	expect(t, 0, env, "ingest", "--raw", pretty, "--out", replay)
	for _, name := range []string{"findings.json", companionName} {
		if !bytes.Equal(get(t, filepath.Join(pretty, name)), get(t, filepath.Join(replay, name))) {
			t.Errorf("replay of a pretty bundle changed %s", name)
		}
	}
	expect(t, 2, env, "ingest", "--raw", pretty, "--out", filepath.Join(dir, "rejected"), "--pretty")
}

func TestRawReplayNewLayout(t *testing.T) {
	parallel(t)
	dir := t.TempDir()
	target, env := recommendationFixture(t, dir)
	out := filepath.Join(dir, "out")
	recommendationRun(t, env, target, out)
	env.packageTransport, env.advisoryTransport = failingTransport(t), failingTransport(t)
	fromBundle, fromRaw := filepath.Join(dir, "from-bundle"), filepath.Join(dir, "from-raw")
	expect(t, 0, env, "ingest", "--raw", out, "--out", fromBundle)
	expect(t, 0, env, "ingest", "--raw", filepath.Join(out, "raw"), "--out", fromRaw)
	for _, name := range []string{"findings.json", companionName, filepath.FromSlash(candidateInputsPath)} {
		original := get(t, filepath.Join(out, name))
		if !bytes.Equal(original, get(t, filepath.Join(fromBundle, name))) || !bytes.Equal(original, get(t, filepath.Join(fromRaw, name))) {
			t.Errorf("replay did not reproduce %s byte for byte", name)
		}
	}
	// A raw/ folder copied alone lacks the top-level files its run.json names.
	alone := filepath.Join(dir, "alone", "raw")
	copyTree(t, filepath.Join(out, "raw"), alone)
	result := expect(t, 3, env, "ingest", "--raw", alone, "--out", filepath.Join(dir, "alone-out"))
	if !strings.Contains(result.stderr, "findings.json is missing") {
		t.Fatalf("raw/ alone did not name findings.json: %s", result.stderr)
	}
	// Without enrichment the companion is the first top-level file it needs.
	plain := filepath.Join(dir, "plain")
	expect(t, 0, testEnv(), "run", "--target", target, "--out", plain)
	if runManifest(t, plain).AdvisoryEvidence != nil {
		t.Fatal("offline run recorded advisory evidence")
	}
	aloneCopies := filepath.Join(dir, "alone-copies", "raw")
	copyTree(t, filepath.Join(plain, "raw"), aloneCopies)
	result = expect(t, 3, env, "ingest", "--raw", aloneCopies, "--out", filepath.Join(dir, "alone-copies-out"))
	if !strings.Contains(result.stderr, "remediation.json is missing") {
		t.Fatalf("raw/ alone did not name remediation.json: %s", result.stderr)
	}
}

// TestReplayNamesOtherBuild: a build that cleaned advisory text in another way saved other titles.
// The refusal says what helps, also when only one of two audits comes from that build.
func TestReplayNamesOtherBuild(t *testing.T) {
	parallel(t)
	dir := t.TempDir()
	target, env := recommendationFixture(t, dir)
	out := filepath.Join(dir, "out")
	recommendationRun(t, env, target, out)
	file := filepath.Join(out, "findings.json")
	editJSON(t, file, func(doc map[string]any) {
		library := doc["projects"].([]any)[0].(map[string]any)["libraries"].([]any)[0].(map[string]any)
		library["advisories"].([]any)[0].(map[string]any)["title"] = "`a`[local path]"
	})
	rewriteManifest(t, out, func(doc map[string]any) {
		doc["advisory_evidence"].(map[string]any)["sha256"] = digest(get(t, file))
	})
	for _, args := range [][]string{
		{"ingest", "--raw", filepath.Join(out, "raw"), "--out", filepath.Join(dir, "again")},
		{"enrich", "--out", out},
	} {
		got := expect(t, 3, env, args...)
		for _, text := range []string{"another Audit build", "Run the audit again with this build", "both audits, before and after, with the same build"} {
			if !strings.Contains(got.stderr, text) {
				t.Errorf("%s does not say %q: %s", args[0], text, got.stderr)
			}
		}
	}
}

func TestCandidateInputsDeterministicGzip(t *testing.T) {
	parallel(t)
	dir := t.TempDir()
	target, env := recommendationFixture(t, dir)
	first, second := filepath.Join(dir, "first"), filepath.Join(dir, "second")
	recommendationRun(t, env, target, first, "--no-cache")
	recommendationRun(t, env, target, second, "--no-cache")
	a, b := get(t, filepath.Join(first, filepath.FromSlash(candidateInputsPath))), get(t, filepath.Join(second, filepath.FromSlash(candidateInputsPath)))
	if !bytes.Equal(a, b) {
		t.Fatal("compressed inputs differ between two runs with the same inputs")
	}
	// gzip header: no FNAME flag and a zero modification time.
	if len(a) < 10 || a[0] != 0x1f || a[1] != 0x8b || a[3]&0x08 != 0 || !bytes.Equal(a[4:8], []byte{0, 0, 0, 0}) {
		t.Fatalf("gzip header carries a name or time: % x", a[:10])
	}
	plain, err := gunzipBytes(a, candidateInputLimit)
	if err != nil || bytes.Contains(plain, []byte(":null")) || bytes.Contains(plain, []byte("omitted_fields")) {
		t.Fatalf("inputs keep null padding: %v", err)
	}
	if _, err := freshness.DecodeCandidateSnapshot(plain); err != nil {
		t.Fatal(err)
	}
}

func copyTree(t *testing.T, from, to string) {
	t.Helper()
	err := filepath.WalkDir(from, func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		rel, err := filepath.Rel(from, name)
		if err == nil {
			put(t, filepath.Join(to, rel), get(t, name))
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

// writeManifest encodes run.json as publish does.
func writeManifest(t *testing.T, out string, m manifest) {
	t.Helper()
	var data bytes.Buffer
	e := json.NewEncoder(&data)
	e.SetIndent("", "  ")
	if err := e.Encode(m); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(out, "raw", "run.json"), data.Bytes())
}

// evaluatorFourBundle copies the fixture bundle and rewrites it as evaluator 4 wrote it:
// candidate_evaluation_version 4 in run.json and remediation.json, with every digest that
// follows recomputed.
func evaluatorFourBundle(t *testing.T, dir string) string {
	t.Helper()
	return evaluatorBundle(t, fixtureBundlePath, filepath.Join(dir, "evaluator-4"), 4)
}

// evaluatorBundle copies a bundle and rewrites it as the given earlier evaluator wrote it.
func evaluatorBundle(t *testing.T, src, out string, version int) string {
	t.Helper()
	copyTree(t, src, out)
	m := runManifest(t, out)
	companion := get(t, filepath.Join(out, companionName))
	rewritten := bytes.Replace(companion, []byte(`"candidate_evaluation_version":`+itoa(recommendationEvaluator)),
		[]byte(`"candidate_evaluation_version":`+itoa(version)), 1)
	if bytes.Equal(rewritten, companion) {
		t.Fatal("fixture companion lacks its evaluator version")
	}
	put(t, filepath.Join(out, companionName), rewritten)
	findingsData := bytes.ReplaceAll(get(t, filepath.Join(out, "findings.json")), []byte(m.Remediation.SHA256), []byte(digest(rewritten)))
	put(t, filepath.Join(out, "findings.json"), findingsData)
	m.Remediation.SHA256 = digest(rewritten)
	m.AdvisoryEvidence.SHA256 = digest(findingsData)
	m.CandidateEvaluationVersion = new(version)
	writeManifest(t, out, m)
	return out
}

func TestReevaluateOlderBundle(t *testing.T) {
	parallel(t)
	fakeTools(t)
	dir := t.TempDir()
	saved := evaluatorFourBundle(t, dir)
	env := testEnv()
	env.packageTransport, env.advisoryTransport = failingTransport(t), failingTransport(t)
	result := expect(t, 3, env, "ingest", "--raw", saved, "--out", filepath.Join(dir, "refused"))
	if !strings.Contains(result.stderr, "--reevaluate") {
		t.Fatalf("mismatch error does not name --reevaluate: %s", result.stderr)
	}
	expect(t, 2, env, "ingest", "--target", saved, "--out", filepath.Join(dir, "usage"), "--reevaluate", "--npm-all", "x")
	out := filepath.Join(dir, "reevaluated")
	expect(t, 0, env, "ingest", "--raw", saved, "--reevaluate", "--out", out)
	m := runManifest(t, out)
	if m.CandidateEvaluationVersion == nil || *m.CandidateEvaluationVersion != recommendationEvaluator || m.ReevaluatedFrom == nil ||
		m.ReevaluatedFrom.CandidateEvaluationVersion != 4 || m.ReevaluatedFrom.RunSHA256 != digest(get(t, filepath.Join(saved, "raw", "run.json"))) {
		t.Fatalf("re-evaluation stamps: %+v %+v", m.CandidateEvaluationVersion, m.ReevaluatedFrom)
	}
	// The current evaluator on the same saved inputs gives the fixture's own companion.
	if !bytes.Equal(get(t, filepath.Join(out, companionName)), get(t, filepath.Join(fixtureBundlePath, companionName))) {
		t.Fatal("re-evaluation differs from the current evaluator's result on the same inputs")
	}
	replay := filepath.Join(dir, "replay")
	expect(t, 0, env, "ingest", "--raw", out, "--out", replay)
	for _, name := range []string{"findings.json", companionName} {
		if !bytes.Equal(get(t, filepath.Join(out, name)), get(t, filepath.Join(replay, name))) {
			t.Errorf("re-evaluated bundle does not replay %s", name)
		}
	}
	if mode, err := schema.ValidateBundle(out, recommendationEvaluator); err != nil || mode != schema.Current {
		t.Fatalf("re-evaluated bundle: %s %v", mode, err)
	}
}

func TestReevaluateMissingPackageIsMetadataLimit(t *testing.T) {
	parallel(t)
	fakeTools(t)
	dir := t.TempDir()
	env := testEnv()
	env.packageTransport, env.advisoryTransport = failingTransport(t), failingTransport(t)
	full := filepath.Join(dir, "full")
	expect(t, 0, env, "ingest", "--raw", evaluatorFourBundle(t, filepath.Join(dir, "a")), "--reevaluate", "--out", full)
	saved := evaluatorFourBundle(t, filepath.Join(dir, "b"))
	inputsPath := filepath.Join(saved, filepath.FromSlash(candidateInputsPath))
	plain, err := gunzipBytes(get(t, inputsPath), candidateInputLimit)
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := freshness.DecodeCandidateSnapshot(plain)
	if err != nil {
		t.Fatal(err)
	}
	if _, held := snapshot.Packages[recommendationSecond]; !held {
		t.Fatal("fixture inputs lack the package to remove")
	}
	delete(snapshot.Packages, recommendationSecond)
	if plain, err = freshness.EncodeCandidateSnapshot(snapshot); err != nil {
		t.Fatal(err)
	}
	compressed, err := gzipBytes(plain)
	if err != nil {
		t.Fatal(err)
	}
	put(t, inputsPath, compressed)
	m := runManifest(t, saved)
	m.CandidateInputs.SHA256 = digest(compressed)
	writeManifest(t, saved, m)
	out := filepath.Join(dir, "out")
	expect(t, 0, env, "ingest", "--raw", saved, "--reevaluate", "--out", out)
	read := func(bundle string) freshness.CandidateSnapshot {
		data, err := gunzipBytes(get(t, filepath.Join(bundle, filepath.FromSlash(candidateInputsPath))), candidateInputLimit)
		if err != nil {
			t.Fatal(err)
		}
		s, err := freshness.DecodeCandidateSnapshot(data)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	got, want := read(out), read(full)
	if missing := got.Packages[recommendationSecond]; missing.Reason != "metadata_limit" || missing.Releases != nil {
		t.Fatalf("missing package answered as %+v", missing)
	}
	for name, pkg := range want.Packages {
		if name != recommendationSecond && !reflect.DeepEqual(got.Packages[name], pkg) {
			t.Errorf("held package %s changed", name)
		}
	}
	if len(got.Packages) != len(want.Packages) {
		t.Fatalf("packages %d, want %d", len(got.Packages), len(want.Packages))
	}
	// Assessments of copies that never consult the missing package are unchanged.
	gotCompanion, wantCompanion := readRecommendationCompanion(t, out), readRecommendationCompanion(t, full)
	if !bytes.Contains(get(t, filepath.Join(out, companionName)), []byte("metadata_limit")) {
		t.Fatal("companion does not report metadata_limit")
	}
	for i, assessment := range wantCompanion.Candidates[0].Assessments {
		mentions, _ := json.Marshal(assessment)
		if !bytes.Contains(mentions, []byte(recommendationSecond)) && !reflect.DeepEqual(gotCompanion.Candidates[0].Assessments[i], assessment) {
			t.Errorf("assessment of %s changed", assessment.Location)
		}
	}
	replay := filepath.Join(dir, "replay")
	expect(t, 0, env, "ingest", "--raw", out, "--out", replay)
	if !bytes.Equal(get(t, filepath.Join(out, companionName)), get(t, filepath.Join(replay, companionName))) {
		t.Fatal("the recorded metadata_limit answer does not replay")
	}
}

// oldLayoutBundle rewrites a copy of the fixture bundle in the layout builds before Audit
// 13.02 wrote: indented companion without the new fields, duplicated under raw/ with the
// findings, and uncompressed inputs with explicit nulls.
func oldLayoutBundle(t *testing.T, dir string) string {
	t.Helper()
	out := filepath.Join(dir, "old-layout")
	copyTree(t, fixtureBundlePath, out)
	m := runManifest(t, out)
	var companion any
	if err := json.Unmarshal(get(t, filepath.Join(out, companionName)), &companion); err != nil {
		t.Fatal(err)
	}
	old, err := json.MarshalIndent(withoutKeys(companion, "copy", "covered_copies", "anchor", "anchor_fallback", "copy-id"), "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	old = append(old, '\n')
	plain, err := gunzipBytes(get(t, filepath.Join(out, filepath.FromSlash(candidateInputsPath))), candidateInputLimit)
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := freshness.DecodeCandidateSnapshot(plain)
	if err != nil {
		t.Fatal(err)
	}
	legacyInputs, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	findingsData := bytes.ReplaceAll(get(t, filepath.Join(out, "findings.json")), []byte(m.Remediation.SHA256), []byte(digest(old)))
	if err := os.Remove(filepath.Join(out, filepath.FromSlash(candidateInputsPath))); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{"findings.json": findingsData, enrichmentEvidencePath: findingsData,
		companionName: old, rawCompanion: old, legacyCandidateInputsPath: legacyInputs} {
		put(t, filepath.Join(out, filepath.FromSlash(name)), data)
	}
	m.Remediation.SHA256 = digest(old)
	m.AdvisoryEvidence.Path, m.AdvisoryEvidence.SHA256 = enrichmentEvidencePath, digest(findingsData)
	m.CandidateInputs.Path, m.CandidateInputs.SHA256 = legacyCandidateInputsPath, digest(legacyInputs)
	writeManifest(t, out, m)
	return out
}

func TestOldLayoutBundleStillRead(t *testing.T) {
	parallel(t)
	fakeTools(t)
	dir := t.TempDir()
	env := testEnv()
	env.packageTransport, env.advisoryTransport = failingTransport(t), failingTransport(t)
	// legacy08 holds only raw/; an old bundle also carried the top-level copies.
	legacy := filepath.Join(dir, "legacy08")
	frozen := filepath.Join("..", "testdata", "recommendations", "legacy08", "raw")
	copyTree(t, frozen, filepath.Join(legacy, "raw"))
	put(t, filepath.Join(legacy, "findings.json"), get(t, filepath.Join(frozen, "enrichment.json")))
	put(t, filepath.Join(legacy, companionName), get(t, filepath.Join(frozen, companionName)))
	for _, tc := range []struct {
		name   string
		bundle string
		exit   int
	}{{"legacy08", legacy, 1}, {"built", oldLayoutBundle(t, dir), 0}} {
		t.Run(tc.name, func(t *testing.T) {
			saved := get(t, filepath.Join(tc.bundle, filepath.FromSlash(rawCompanion)))
			if digest(saved) != runManifest(t, tc.bundle).Remediation.SHA256 {
				t.Fatal("saved companion does not match its manifest digest")
			}
			if mode, err := schema.ValidateBundle(tc.bundle, recommendationEvaluator); err != nil || mode != schema.Legacy {
				t.Fatalf("old bundle: %s %v", mode, err)
			}
			replay := filepath.Join(dir, tc.name+"-replay")
			expect(t, tc.exit, env, "ingest", "--raw", tc.bundle, "--out", replay)
			if !sameOldCompanion(saved, get(t, filepath.Join(replay, companionName))) {
				t.Fatal("re-derived companion differs from the saved one as decoded values")
			}
			if _, err := os.Stat(filepath.Join(replay, filepath.FromSlash(rawCompanion))); !os.IsNotExist(err) {
				t.Fatal("replay of an old bundle kept the raw/ copy")
			}
			// enrich replays the saved bundle, so it compares the companion too. report checks the
			// companion's digest and replays only a companion that holds recommendations: the
			// built bundle, not legacy08, whose first-evaluator companion has none.
			reported := filepath.Join(dir, tc.name+"-report")
			copyTree(t, tc.bundle, reported)
			expect(t, tc.exit, env, "report", "--out", reported)
			if bytes.Contains(get(t, filepath.Join(reported, "summary.md")), []byte("Installed copy details are unavailable.")) {
				t.Fatal("report could not validate the old companion")
			}
			enriched := filepath.Join(dir, tc.name+"-enrich")
			copyTree(t, tc.bundle, enriched)
			expect(t, tc.exit, env, "enrich", "--out", enriched, "--offline", "--sources", "osv", "--no-cache")
			if _, err := os.Stat(filepath.Join(enriched, filepath.FromSlash(enrichmentEvidencePath))); !os.IsNotExist(err) {
				t.Fatal("enrich kept the old raw/ copies")
			}
		})
	}
	mixed := filepath.Join(dir, "mixed")
	copyTree(t, fixtureBundlePath, mixed)
	put(t, filepath.Join(mixed, filepath.FromSlash(rawCompanion)), get(t, filepath.Join(mixed, companionName)))
	result := expect(t, 3, env, "ingest", "--raw", mixed, "--out", filepath.Join(dir, "mixed-out"))
	if !strings.Contains(result.stderr, "mixes") {
		t.Fatalf("a bundle with both layouts was not rejected as such: %s", result.stderr)
	}
}

// bundleSize is the total size of every file under a bundle directory.
func bundleSize(t *testing.T, dir string) int64 {
	t.Helper()
	var total int64
	err := filepath.WalkDir(dir, func(_ string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		info, err := entry.Info()
		total += info.Size()
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return total
}

func fileSize(t *testing.T, name string) int64 {
	t.Helper()
	info, err := os.Stat(name)
	if err != nil {
		t.Fatal(err)
	}
	return info.Size()
}

func TestLargeGraphBundleBudget(t *testing.T) {
	skipUnderRace(t)
	fakeTools(t)
	out := largeGraphBundle(t)
	companion := readRecommendationCompanion(t, out)
	affected := 0
	for _, c := range companion.Projects[0].Copies {
		if c.Status == "affected" {
			affected++
		}
	}
	if affected != 190 || companion.Candidates[0].Recommendations == nil || len(*companion.Candidates[0].Recommendations) == 0 {
		t.Fatalf("generated graph has %d affected copies and no recommendations", affected)
	}
	remediation, total := fileSize(t, filepath.Join(out, companionName)), bundleSize(t, out)
	t.Logf("remediation.json %d bytes, findings.json %d bytes, inputs %d bytes, bundle %d bytes", remediation,
		fileSize(t, filepath.Join(out, "findings.json")), fileSize(t, filepath.Join(out, filepath.FromSlash(candidateInputsPath))), total)
	if remediation > 2_000_000 || total > 10_000_000 {
		t.Fatalf("remediation.json %d bytes (budget 2.0 MB), bundle %d bytes (budget 10 MB)", remediation, total)
	}
}

// An old enriched bundle counted an absent optional peer along with a required
// missing edge. Re-evaluation must prove that old count from the lock, and
// write the current one for the next replay.
func TestReevaluateLegacyNPMSkippedEdges(t *testing.T) {
	parallel(t)
	dir := t.TempDir()
	target, env := recommendationFixture(t, dir)
	lockPath := filepath.Join(target, "package-lock.json")
	var lock struct {
		Name     string                    `json:"name"`
		Version  int                       `json:"lockfileVersion"`
		Packages map[string]map[string]any `json:"packages"`
	}
	if err := json.Unmarshal(get(t, lockPath), &lock); err != nil {
		t.Fatal(err)
	}
	parent := lock.Packages["node_modules/"+recommendationParent]
	parent["peerDependencies"] = map[string]string{"absent-optional": "*"}
	parent["peerDependenciesMeta"] = map[string]any{"absent-optional": map[string]bool{"optional": true}}
	writeJSON(t, lockPath, lock)
	current := filepath.Join(dir, "current")
	recommendationRun(t, env, target, current)
	saved := evaluatorBundle(t, current, filepath.Join(dir, "old"), 5)
	fpath := filepath.Join(saved, "findings.json")
	currentText := get(t, fpath)
	modern := []byte("npm dependency graph skipped 1 missing or unsupported edges")
	historical := []byte("npm dependency graph skipped 2 missing or unsupported edges")
	if !bytes.Contains(currentText, modern) {
		t.Fatal("fixture lost its required missing edge")
	}
	writeOld := func(limit []byte) {
		t.Helper()
		data := bytes.Replace(currentText, modern, limit, 1)
		put(t, fpath, data)
		m := runManifest(t, saved)
		m.AdvisoryEvidence.SHA256 = digest(data)
		writeManifest(t, saved, m)
	}
	env.packageTransport, env.advisoryTransport = failingTransport(t), failingTransport(t)
	writeOld([]byte("npm dependency graph skipped 999 missing or unsupported edges"))
	expect(t, 3, env, "ingest", "--raw", saved, "--reevaluate", "--out", filepath.Join(dir, "forged"))
	writeOld(historical)
	out := filepath.Join(dir, "new")
	expect(t, 0, env, "ingest", "--raw", saved, "--reevaluate", "--out", out)
	data := get(t, filepath.Join(out, "findings.json"))
	if !bytes.Contains(data, modern) || bytes.Contains(data, historical) {
		t.Fatal("re-evaluation did not publish current graph limits")
	}
	replay := filepath.Join(dir, "replay")
	expect(t, 0, env, "ingest", "--raw", out, "--out", replay)
	if !bytes.Equal(data, get(t, filepath.Join(replay, "findings.json"))) {
		t.Fatal("published bundle did not replay")
	}
}
