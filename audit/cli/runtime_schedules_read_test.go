package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/freshness"
)

// enginesResponse serves the npm recommendation fixture with every release requiring Node
// >=4, which every released Node line admits except the 0.x lines.
func enginesResponse(req *http.Request) (*http.Response, error) {
	reply, err := npmRecommendationResponse(req)
	if err != nil {
		return nil, err
	}
	data, err := io.ReadAll(reply.Body)
	if err != nil {
		return nil, err
	}
	var document struct {
		Name     string                    `json:"name"`
		Versions map[string]map[string]any `json:"versions"`
	}
	if err := json.Unmarshal(data, &document); err != nil {
		return nil, err
	}
	for _, release := range document.Versions {
		release["engines"] = map[string]string{"node": ">=4"}
	}
	data, _ = json.Marshal(document)
	return releaseReply(data)
}

// withoutNodeZeroLines is a valid snapshot equal to s without the Node 0.x lines, under its own
// id: a requirement of >=4 is met by every line it lists.
func withoutNodeZeroLines(t *testing.T, s *freshness.Snapshot) *freshness.Snapshot {
	t.Helper()
	edited := *s
	edited.ID = "runtime-schedules-no-node-0"
	edited.Runtimes = slices.Clone(s.Runtimes)
	node := &edited.Runtimes[0]
	node.Lines = slices.DeleteFunc(slices.Clone(node.Lines), func(line freshness.ScheduleLine) bool {
		return strings.HasPrefix(line.Line, "0.")
	})
	loaded, err := freshness.LoadSnapshot(freshness.Canonical(&edited))
	if err == nil {
		err = loaded.Validate()
	}
	if err != nil {
		t.Fatal(err)
	}
	return loaded
}

// engineBundle captures the npm recommendation fixture, whose targets require Node >=4 while
// the project binds no Node version: on the harness snapshot the targets need the recommended
// line, because Node 0.x lines are released.
func engineBundle(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	target, env := recommendationFixture(t, dir)
	env.packageTransport = adviceTransport(enginesResponse)
	out := filepath.Join(dir, "out")
	recommendationRun(t, env, target, out, "--usage-scan=off")
	if !strings.Contains(string(get(t, filepath.Join(out, dependenciesName))), `"runtime_status":"needs_recommended"`) {
		t.Fatalf("the captured records do not need the recommended Node line:\n%s\n%s", get(t, filepath.Join(out, dependenciesName)), get(t, filepath.Join(out, companionName)))
	}
	return out
}

// TestQueryReadsSavedRuntimeSchedules: query's in-memory build lists the runtime lines of the
// snapshot the bundle saved, not of the binary, and refuses a saved snapshot that fails its
// checks as replay does.
func TestQueryReadsSavedRuntimeSchedules(t *testing.T) {
	out := engineBundle(t)
	// Without stored records, query builds them in memory.
	withoutDigestReferences(t, out)
	deps := queryOK(t, "deps", "--bundle", out)
	summary := queryOK(t, "summary", "--project", ".", "--bundle", out)
	if !strings.Contains(deps, `"runtime_status":"needs_recommended"`) {
		t.Fatalf("in-memory records before the swap: %s", deps)
	}
	useSnapshot(t, withoutNodeZeroLines(t, embeddedSnapshot()))
	if got := queryOK(t, "deps", "--bundle", out); got != deps {
		t.Errorf("deps read the binary's snapshot:\n%s\nwant\n%s", got, deps)
	}
	if got := queryOK(t, "summary", "--project", ".", "--bundle", out); got != summary {
		t.Errorf("summary --project read the binary's snapshot:\n%s\nwant\n%s", got, summary)
	}
	for name, edit := range map[string]func(m map[string]any){
		"tampered": func(m map[string]any) {
			m["runtime_schedules"].(map[string]any)["snapshot"].(map[string]any)["id"] = "runtime-schedules-tampered"
		},
		"deleted": func(m map[string]any) { delete(m, "runtime_schedules") },
	} {
		bundle := filepath.Join(t.TempDir(), name)
		copyTree(t, out, bundle)
		rewriteManifest(t, bundle, edit)
		if r := queryRun(t, "summary", "--project", ".", "--bundle", bundle); r.code != 3 || !strings.Contains(r.stderr, "schedule") {
			t.Errorf("%s snapshot: exit %d, stderr %s", name, r.code, r.stderr)
		}
	}
}

// TestQueryLegacyBundleReadsLegacySchedule: a bundle of an evaluator before saved snapshots is
// read on the legacy snapshot, without --reevaluate.
func TestQueryLegacyBundleReadsLegacySchedule(t *testing.T) {
	parallel(t)
	q, err := openQuery(filepath.Join("..", "testdata", "recommendations", "legacy10"))
	if err != nil {
		t.Fatal(err)
	}
	defer q.close()
	b, err := q.rawBundle(false)
	if err != nil {
		t.Fatal(err)
	}
	if got := b.runtimeSnapshot(); got.ID != freshness.Legacy().ID {
		t.Fatalf("legacy10 read on %s", got.ID)
	}
}

// TestReportFallbackReadsSavedRuntimeSchedules: when raw/ fails its checks, report renders the
// stored records with the saved snapshot, the legacy one for an earlier evaluator, and writes no
// digest when the saved snapshot fails its checks.
func TestReportFallbackReadsSavedRuntimeSchedules(t *testing.T) {
	out := engineBundle(t)
	saved := embeddedSnapshot()
	useSnapshot(t, withoutNodeZeroLines(t, saved))
	f := findings(t, out)
	source, err := recordsSource(runManifest(t, out), reportCompanion(out, f))
	if err != nil || source.runtimeSnapshot().SHA256() != saved.SHA256() {
		t.Fatalf("fallback source: %v", err)
	}
	legacy := filepath.Join("..", "testdata", "recommendations", "legacy10")
	source, err = recordsSource(runManifest(t, legacy), reportCompanion(legacy, findings(t, legacy)))
	if err != nil || source.runtimeSnapshot().ID != freshness.Legacy().ID {
		t.Fatalf("legacy10 fallback source: %v", err)
	}
	// Break raw/ so the report falls back to the stored records, then tamper with the snapshot.
	for name := range manifestFiles(t, out) {
		if strings.HasSuffix(name, "package-lock.json") {
			if err := os.Remove(filepath.Join(out, filepath.FromSlash(name))); err != nil {
				t.Fatal(err)
			}
		}
	}
	if planned := planReportDigest(out, f); planned.markdown == nil {
		t.Fatalf("fallback with a valid snapshot wrote no digest: %s", planned.summary.notice)
	}
	rewriteManifest(t, out, func(m map[string]any) {
		m["runtime_schedules"].(map[string]any)["snapshot"].(map[string]any)["id"] = "runtime-schedules-tampered"
	})
	if planned := planReportDigest(out, findings(t, out)); planned.markdown != nil || planned.summary.notice == "" {
		t.Fatal("fallback rendered the digest with a tampered snapshot")
	}
}

// TestRuntimeScheduleDeletedSnapshotRejected: a bundle of an evaluator that saves snapshots and
// holds a runtime baseline but no snapshot is refused. A baseline that names the missing
// snapshot is refused even when re-evaluated; one that names none is re-evaluated.
func TestRuntimeScheduleDeletedSnapshotRejected(t *testing.T) {
	parallel(t)
	fakeTools(t)
	setenv(t, "XDG_CONFIG_DIRS", t.TempDir())
	dir := t.TempDir()
	php, _ := captureRuntimeFamilies(t, dir, fixedTime)
	rewriteManifest(t, php, func(m map[string]any) { delete(m, "runtime_schedules") })
	unnamed := filepath.Join(dir, "unnamed")
	copyTree(t, php, unnamed)
	name := filepath.Join(unnamed, companionName)
	edited := regexp.MustCompile(`,\s*"schedule_sha256":\s*"[0-9a-f]{64}"`).ReplaceAll(get(t, name), nil)
	put(t, name, edited)
	rewriteManifest(t, unnamed, func(m map[string]any) { m["remediation"].(map[string]any)["sha256"] = digest(edited) })
	env := replayEnv(t, fixedTime)
	for _, tc := range []struct {
		bundle string
		args   []string
		code   int
	}{
		{php, nil, 3},
		{php, []string{"--reevaluate"}, 3},
		{unnamed, nil, 3},
		{unnamed, []string{"--reevaluate"}, 0},
	} {
		out := filepath.Join(t.TempDir(), "out")
		got := invoke(ownEnv(t, env), append([]string{"ingest", "--raw", filepath.Join(tc.bundle, "raw"), "--out", out}, tc.args...)...)
		if got.code != tc.code || tc.code == 3 && !strings.Contains(got.stderr, "schedule snapshot the bundle does not hold") {
			t.Errorf("%s %v: exit %d, stderr %s", filepath.Base(tc.bundle), tc.args, got.code, got.stderr)
		}
	}
}

// TestRuntimeScheduleSizeIsCanonical: the 1 MiB bound applies to the snapshot's canonical
// bytes, not to the indented object run.json holds.
func TestRuntimeScheduleSizeIsCanonical(t *testing.T) {
	fakeTools(t)
	setenv(t, "XDG_CONFIG_DIRS", t.TempDir())
	padded := func(t *testing.T, size int) *freshness.Snapshot {
		edited := *embeddedSnapshot()
		edited.Runtimes = slices.Clone(edited.Runtimes)
		edited.Runtimes[0].Interpretation += strings.Repeat(" ", size-len(freshness.Canonical(&edited)))
		loaded, err := freshness.LoadSnapshot(freshness.Canonical(&edited))
		if err == nil {
			err = loaded.Validate()
		}
		if err != nil {
			t.Fatal(err)
		}
		return loaded
	}
	dir := t.TempDir()
	atLimit := padded(t, 1<<20)
	useSnapshot(t, atLimit)
	php, _ := captureRuntimeFamilies(t, dir, fixedTime)
	rewriteManifest(t, php, func(map[string]any) {})
	if data := get(t, filepath.Join(php, "raw", "run.json")); len(data) < 1<<20+4096 {
		t.Fatalf("run.json is %d bytes; the indented snapshot should exceed the bound", len(data))
	}
	expect(t, 0, replayEnv(t, fixedTime), "ingest", "--raw", filepath.Join(php, "raw"), "--out", filepath.Join(dir, "replay"))
	// One canonical byte over the bound is refused.
	rewriteManifest(t, php, func(m map[string]any) {
		var snapshot map[string]any
		_ = json.Unmarshal(atLimit.Bytes(), &snapshot)
		node := snapshot["runtimes"].([]any)[0].(map[string]any)
		node["interpretation"] = node["interpretation"].(string) + "x"
		m["runtime_schedules"].(map[string]any)["snapshot"] = snapshot
	})
	got := invoke(ownEnv(t, replayEnv(t, fixedTime)), "ingest", "--raw", filepath.Join(php, "raw"), "--out", filepath.Join(dir, "over"))
	if got.code != 3 || !strings.Contains(got.stderr, "schedule_too_large") {
		t.Fatalf("snapshot over the bound: exit %d, stderr %s", got.code, got.stderr)
	}
}
