package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
)

// useSnapshot installs a schedule as the embedded snapshot for one test.
func useSnapshot(t *testing.T, snapshot *freshness.Snapshot) {
	t.Helper()
	serial(t)
	saved := embeddedSnapshot
	embeddedSnapshot = func() *freshness.Snapshot { return snapshot }
	t.Cleanup(func() { embeddedSnapshot = saved })
}

func loadSnapshotFile(t *testing.T, name string) *freshness.Snapshot {
	t.Helper()
	snapshot, err := freshness.LoadSnapshot(get(t, name))
	if err == nil {
		err = snapshot.Validate()
	}
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return snapshot
}

// refusingTransport fails the test on any request: replay never reaches a network.
func refusingTransport(t *testing.T) adviceTransport {
	return func(req *http.Request) (*http.Response, error) {
		t.Errorf("unexpected request: %s", req.URL)
		return nil, errors.New("refused")
	}
}

// unboundPyPI serves the fixture child: 1.0.0 is affected and 1.1.0, the fix, requires
// Python >=3.8.
func unboundPyPI(t *testing.T) adviceTransport {
	return func(req *http.Request) (*http.Response, error) {
		if req.URL.Host != "pypi.org" {
			t.Errorf("unexpected request: %s", req.URL)
			return nil, errors.New("refused")
		}
		parts := strings.Split(strings.Trim(req.URL.Path, "/"), "/")
		file := func(version, python string) map[string]any {
			return map[string]any{"filename": "zazzles_fixture_child-" + version + "-py3-none-any.whl",
				"requires_python": python, "yanked": false, "digests": map[string]string{"sha256": strings.Repeat("b", 64)}}
		}
		files := map[string][]map[string]any{"1.0.0": {file("1.0.0", "")}, "1.1.0": {file("1.1.0", ">=3.8")}}
		document := map[string]any{"info": map[string]any{"name": parts[1]}}
		if len(parts) == 3 {
			document["releases"] = files
		} else {
			info := map[string]any{"name": parts[1], "version": parts[2], "requires_dist": []string{}}
			if parts[2] == "1.1.0" {
				info["requires_python"] = ">=3.8"
			}
			document["info"], document["urls"] = info, files[parts[2]]
		}
		data, _ := json.Marshal(document)
		return releaseReply(data)
	}
}

// captureRuntimeFamilies assesses the PHP (vuln-symfony) and the unbound Python fixture at a
// clock instant, with candidate facts, and returns the two bundle folders.
func captureRuntimeFamilies(t *testing.T, dir string, at time.Time) (php, python string) {
	t.Helper()
	env := testEnv()
	env.Now = func() time.Time { return at }
	env.advisoryTransport = adviceTransport(noAdvisoryLookup)
	env.packageTransport = refusingTransport(t)
	target := cloneFixture(t, filepath.Join(dir, "php"), "composer/vuln-symfony")
	php = filepath.Join(dir, "php-out")
	expect(t, 0, env, "ingest", "--target", target, "--out", php, "--sources", "osv", "--remediation-facts", "--offline",
		"--composer-all", filepath.Join(target, "all.json"), "--composer-prod", filepath.Join(target, "prod.json"))
	env.publicPyPIDefaults = func(string) bool { return true }
	env.packageTransport = unboundPyPI(t)
	target = cloneFixture(t, filepath.Join(dir, "python"), "runtime/python-unbound")
	python = filepath.Join(dir, "python-out")
	expect(t, 0, env, "ingest", "--target", target, "--out", python, "--sources", "osv", "--remediation-facts",
		"--osv-python", ".::uv.lock="+filepath.Join(target, "osv-python.json"))
	return php, python
}

func runtimeOf(t *testing.T, bundle string) *facts.RuntimeBaseline {
	t.Helper()
	candidates := readRecommendationCompanion(t, bundle).Candidates
	if len(candidates) != 1 || candidates[0].Runtime == nil {
		t.Fatalf("%s: expected one runtime baseline: %+v", bundle, candidates)
	}
	return candidates[0].Runtime
}

// replayEnv replays saved raw evidence later, with no transport that answers.
func replayEnv(t *testing.T, at time.Time) Env {
	env := testEnv()
	env.Now = func() time.Time { return at }
	env.advisoryTransport, env.packageTransport = refusingTransport(t), refusingTransport(t)
	env.publicPyPIDefaults = func(string) bool {
		t.Error("raw replay consulted host registry configuration")
		return false
	}
	return env
}

// withoutJava is a snapshot as builds saved it before Java was recorded.
func withoutJava(t *testing.T, s *freshness.Snapshot) *freshness.Snapshot {
	t.Helper()
	older := *s
	older.Runtimes = slices.DeleteFunc(slices.Clone(s.Runtimes), func(rt freshness.RuntimeSchedule) bool { return rt.Runtime == "java" })
	loaded, err := freshness.LoadSnapshot(freshness.Canonical(&older))
	if err != nil {
		t.Fatal(err)
	}
	return loaded
}

func TestHarnessSnapshotMatchesEmbedded(t *testing.T) {
	// The harness has no Java, as every snapshot before Java was recorded, so the goldens of the
	// other runtimes keep the identity of their schedule. Java tests use the embedded snapshot.
	harness, real := get(t, harnessSchedulePath), withoutJava(t, freshness.Embedded()).Bytes()
	retrieved := `"retrieved":"` + *freshness.Embedded().Retrieved + `"`
	want := strings.Replace(strings.Replace(string(real), `"id":"`+freshness.Embedded().ID+`"`, `"id":"runtime-schedules-harness"`, 1),
		retrieved, `"retrieved":"2026-11-29"`, 1)
	if string(harness) != want {
		t.Fatal("the harness snapshot differs from the embedded one beyond its id, its retrieval date and Java")
	}
	if got := embeddedSnapshot(); got.ID != "runtime-schedules-harness" || *got.Retrieved != fixedTime.Format(time.DateOnly) {
		t.Fatalf("harness not installed: %s", got.ID)
	}
}

// TestRuntimeScheduleReplayIdentity captures both runtime families on the real snapshot at T1,
// then replays at T2 with a different embedded snapshot: replay reads the saved one.
func TestRuntimeScheduleReplayIdentity(t *testing.T) {
	fakeTools(t)
	setenv(t, "XDG_CONFIG_DIRS", t.TempDir())
	t1, t2 := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC), time.Date(2027, 1, 15, 12, 0, 0, 0, time.UTC)
	real := freshness.Embedded()
	useSnapshot(t, real)
	dir := t.TempDir()
	php, python := captureRuntimeFamilies(t, filepath.Join(dir, "t1"), t1)
	for _, tc := range []struct {
		bundle, runtime, recommended, fallback string
	}{{php, "php", "8.6.x", "8.3.x"}, {python, "python", "3.15.x", "3.12.x"}} {
		base := runtimeOf(t, tc.bundle)
		if base.Runtime != tc.runtime || base.Recommended != tc.recommended || fallbackLine(base) != tc.fallback || base.ScheduleID != real.ID ||
			base.ScheduleSHA256 != real.SHA256() || base.ScheduleRetrieved != "2026-12-12" || len(base.Limits) != 0 {
			t.Fatalf("%s baseline at T1: %+v", tc.runtime, base)
		}
		if digest, snapshot := savedSnapshot(t, tc.bundle); digest != real.SHA256() || !bytes.Equal(snapshot, real.Bytes()) {
			t.Fatalf("%s bundle does not hold the exact snapshot", tc.runtime)
		}
	}
	useSnapshot(t, loadSnapshotFile(t, "../testdata/runtime/schedules/replacement.json"))
	for _, bundle := range []string{php, python} {
		replay := bundle + "-replay"
		expect(t, 0, replayEnv(t, t2), "ingest", "--raw", filepath.Join(bundle, "raw"), "--out", replay)
		if a, snapshot := savedSnapshot(t, replay); a != real.SHA256() || !bytes.Equal(snapshot, real.Bytes()) {
			t.Errorf("%s: replay at T2 saved another snapshot", filepath.Base(bundle))
		}
		for _, name := range []string{companionName, "digest.md", "dependencies.jsonl"} {
			// The digest header states when the digest was written, which is the replay's clock.
			if !bytes.Equal(withoutGenerated(get(t, filepath.Join(bundle, name))), withoutGenerated(get(t, filepath.Join(replay, name)))) {
				t.Errorf("%s: replay at T2 changed %s", filepath.Base(bundle), name)
			}
		}
	}
	// A fresh assessment at T2 reads the new embedded snapshot.
	freshPHP, freshPython := captureRuntimeFamilies(t, filepath.Join(dir, "t2"), t2)
	for _, tc := range []struct {
		before, after, fallback string
	}{{php, freshPHP, "8.4.x"}, {python, freshPython, "3.13.x"}} {
		before, after := runtimeOf(t, tc.before), runtimeOf(t, tc.after)
		if after.ScheduleID != "runtime-schedules-replacement" || after.Recommended != before.Recommended ||
			after.RecommendedEOL != before.RecommendedEOL || after.Current != before.Current ||
			fallbackLine(after) != tc.fallback || before.Fallback == nil || after.Fallback == nil || after.Fallback.End == before.Fallback.End {
			t.Errorf("fresh %s baseline at T2: %+v", after.Runtime, after)
		}
	}
	// A tampered saved snapshot is refused.
	tampered := filepath.Join(dir, "tampered")
	copyTree(t, php, tampered)
	rewriteManifest(t, tampered, func(m map[string]any) {
		m["runtime_schedules"].(map[string]any)["snapshot"].(map[string]any)["id"] = "runtime-schedules-tampered"
	})
	if got := invoke(ownEnv(t, replayEnv(t, t2)), "ingest", "--raw", filepath.Join(tampered, "raw"), "--out", filepath.Join(dir, "tampered-out")); got.code != 3 {
		t.Fatalf("tampered snapshot: exit %d, stderr %s", got.code, got.stderr)
	}
}

// savedSnapshot returns the digest recorded in raw/run.json and the canonical bytes of the
// inline snapshot.
func savedSnapshot(t *testing.T, bundle string) (string, []byte) {
	t.Helper()
	var m manifest
	if err := json.Unmarshal(get(t, filepath.Join(bundle, "raw", "run.json")), &m); err != nil {
		t.Fatal(err)
	}
	if m.RuntimeSchedules == nil {
		return "", nil
	}
	snapshot, err := freshness.LoadSnapshot(m.RuntimeSchedules.Snapshot)
	if err != nil {
		t.Fatal(err)
	}
	return m.RuntimeSchedules.SHA256, freshness.Canonical(snapshot)
}

// withoutGenerated drops a digest's generation time, which records the replay's own clock.
func withoutGenerated(data []byte) []byte {
	return generatedAt.ReplaceAll(data, []byte("generated `-`"))
}

var generatedAt = regexp.MustCompile("generated `[^`]*`")

// rewriteManifest edits raw/run.json and keeps it canonical for the reader.
func rewriteManifest(t *testing.T, bundle string, edit func(m map[string]any)) {
	t.Helper()
	name := filepath.Join(bundle, "raw", "run.json")
	var m map[string]any
	if err := json.Unmarshal(get(t, name), &m); err != nil {
		t.Fatal(err)
	}
	edit(m)
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	put(t, name, append(data, '\n'))
}

func TestRuntimeScheduleSwappedCompanionRejected(t *testing.T) {
	parallel(t)
	fakeTools(t)
	setenv(t, "XDG_CONFIG_DIRS", t.TempDir())
	dir := t.TempDir()
	php, _ := captureRuntimeFamilies(t, dir, fixedTime)
	replacement := get(t, "../testdata/runtime/schedules/replacement.json")
	// A valid different snapshot with its digest rewritten in run.json: the companion's baseline
	// still names the captured snapshot.
	swapped := filepath.Join(dir, "swapped")
	copyTree(t, php, swapped)
	rewriteManifest(t, swapped, func(m map[string]any) {
		m["runtime_schedules"] = map[string]any{"sha256": digest(replacement), "snapshot": json.RawMessage(replacement)}
	})
	// A companion whose baseline digest differs from the saved snapshot.
	companion := filepath.Join(dir, "companion")
	copyTree(t, php, companion)
	name := filepath.Join(companion, companionName)
	edited := bytes.Replace(get(t, name), []byte(embeddedSnapshot().SHA256()), []byte(digest(replacement)), 1)
	put(t, name, edited)
	rewriteManifest(t, companion, func(m map[string]any) {
		m["remediation"].(map[string]any)["sha256"] = digest(edited)
	})
	for _, bundle := range []string{swapped, companion} {
		got := invoke(ownEnv(t, replayEnv(t, fixedTime)), "ingest", "--raw", filepath.Join(bundle, "raw"), "--out", bundle+"-out")
		if got.code != 3 || !strings.Contains(got.stderr, "schedule") {
			t.Errorf("%s: exit %d, stderr %s", filepath.Base(bundle), got.code, got.stderr)
		}
	}
}

// TestRuntimeScheduleLegacyBundle re-evaluates the frozen evaluator-10 bundle: it holds no
// snapshot, so its baseline is evaluated on the legacy conversion and says so.
func TestRuntimeScheduleLegacyBundle(t *testing.T) {
	parallel(t)
	dir := t.TempDir()
	legacy := filepath.Join(dir, "legacy10")
	copyTree(t, "../testdata/recommendations/legacy10", legacy)
	env := replayEnv(t, fixedTime.AddDate(1, 0, 0))
	// Without --reevaluate the saved evaluator is refused.
	if got := invoke(ownEnv(t, env), "ingest", "--raw", filepath.Join(legacy, "raw"), "--out", filepath.Join(dir, "plain")); got.code != 3 {
		t.Fatalf("evaluator-10 replay without --reevaluate: exit %d", got.code)
	}
	out := filepath.Join(dir, "out")
	expect(t, 0, env, "ingest", "--raw", filepath.Join(legacy, "raw"), "--out", out, "--reevaluate")
	base := runtimeOf(t, out)
	if base.ScheduleID != "legacy-2026-12-07" || base.ScheduleSHA256 != freshness.Legacy().SHA256() || base.ScheduleRetrieved != "" ||
		!slices.Equal(base.Limits, []string{"schedule_assumed:legacy-2026-12-07"}) || base.Recommended != "24.x" || base.RecommendedEOL != "2028-04-30" {
		t.Fatalf("re-evaluated legacy baseline: %+v", base)
	}
	if digest, snapshot := savedSnapshot(t, out); digest != freshness.Legacy().SHA256() || !bytes.Equal(snapshot, freshness.Legacy().Bytes()) {
		t.Fatal("re-evaluated bundle does not save the legacy snapshot")
	}
	// The re-evaluated bundle now replays on its saved legacy snapshot.
	again := filepath.Join(dir, "again")
	expect(t, 0, env, "ingest", "--raw", filepath.Join(out, "raw"), "--out", again)
	if !bytes.Equal(get(t, filepath.Join(out, companionName)), get(t, filepath.Join(again, companionName))) {
		t.Fatal("replay of the re-evaluated bundle changed the companion")
	}
}

// TestEnrichRawLifecycleReplay: enrich of a raw bundle records its own candidate assessment time
// and evaluates the baseline on the snapshot the capture bound, keeping it under another
// embedded snapshot. Lifecycle part: the runtime lifecycle keeps its assessed_at and
// rows, and run.json records lifecycle_replayed_by enrich.
func TestEnrichRawLifecycleReplay(t *testing.T) {
	fakeTools(t)
	setenv(t, "XDG_CONFIG_DIRS", t.TempDir())
	dir := t.TempDir()
	target := cloneFixture(t, dir, "composer/vuln-symfony")
	plain := filepath.Join(dir, "plain")
	env := testEnv()
	env.packageTransport = refusingTransport(t)
	expect(t, 0, env, "ingest", "--target", target, "--out", plain, "--composer-all", filepath.Join(target, "all.json"),
		"--composer-prod", filepath.Join(target, "prod.json"))
	// Without a runtime baseline the lifecycle capture binds the embedded snapshot.
	if digest, _ := savedSnapshot(t, plain); digest != embeddedSnapshot().SHA256() {
		t.Fatal("the lifecycle capture did not bind the embedded snapshot")
	}
	captured := findings(t, plain).Runtimes
	if captured == nil || captured.AssessedAt != fixedTime.Format(time.RFC3339Nano) || runManifest(t, plain).LifecycleReplayedBy != "" {
		t.Fatalf("captured lifecycle: %+v", captured)
	}
	keepsLifecycle := func(step string) {
		t.Helper()
		m := runManifest(t, plain)
		if m.LifecycleReplayedBy != lifecycleReplayEnrich || m.RuntimeLifecycle == nil || m.RuntimeLifecycle.AssessedAt != captured.AssessedAt {
			t.Fatalf("%s: lifecycle marker %q, object %+v", step, m.LifecycleReplayedBy, m.RuntimeLifecycle)
		}
		if got := findings(t, plain).Runtimes; !reflect.DeepEqual(got, captured) {
			t.Fatalf("%s changed findings.runtimes:\n%+v\nwant\n%+v", step, got, captured)
		}
	}
	// Enrich runs on a later clock than the capture.
	enrichAt := fixedTime.Add(3 * time.Hour)
	env.Now = func() time.Time { return enrichAt }
	expect(t, 0, env, "enrich", "--out", plain, "--offline", "--remediation-facts")
	if got := runManifest(t, plain).CandidateAssessedAt; got != enrichAt.Format(time.RFC3339Nano) {
		t.Fatalf("enrich recorded candidate_assessed_at %q, want its own clock %s", got, enrichAt.Format(time.RFC3339Nano))
	}
	base := runtimeOf(t, plain)
	if _, snapshot := savedSnapshot(t, plain); base.ScheduleID != "runtime-schedules-harness" || !bytes.Equal(snapshot, embeddedSnapshot().Bytes()) {
		t.Fatalf("enriched baseline: %+v", base)
	}
	keepsLifecycle("enrich")
	// A second enrich, with another embedded snapshot, keeps the saved one.
	useSnapshot(t, loadSnapshotFile(t, "../testdata/runtime/schedules/replacement.json"))
	againAt := enrichAt.Add(24 * time.Hour)
	env.Now = func() time.Time { return againAt }
	expect(t, 0, env, "enrich", "--out", plain, "--offline", "--remediation-facts")
	if again := runtimeOf(t, plain); again.ScheduleID != "runtime-schedules-harness" || again.ScheduleSHA256 != base.ScheduleSHA256 {
		t.Fatalf("re-enriched baseline left its saved snapshot: %+v", again)
	}
	if got := runManifest(t, plain).CandidateAssessedAt; got != againAt.Format(time.RFC3339Nano) {
		t.Fatalf("second enrich recorded candidate_assessed_at %q, want %s", got, againAt.Format(time.RFC3339Nano))
	}
	keepsLifecycle("second enrich")
}
