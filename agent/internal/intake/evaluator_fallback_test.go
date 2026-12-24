package intake

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	audit "github.com/zazzcode/zazzles/audit/cli"
)

const evaluatorFixtureRevision = "1111111111111111111111111111111111111111"

func evaluatorFixtureRequest(t *testing.T, bundle Bundle) Request {
	t.Helper()
	report := filepath.Join(bundle.Directory, findingsPath)
	original := fixtureFile(t, report)
	editJSON(t, report, func(doc map[string]json.RawMessage) {
		doc["target_revision"] = json.RawMessage(`"` + evaluatorFixtureRevision + `"`)
	})
	updated := fixtureFile(t, report)
	run := filepath.Join(bundle.Directory, manifestPath)
	editJSON(t, run, func(doc map[string]json.RawMessage) {
		doc["target_revision"] = json.RawMessage(`"` + evaluatorFixtureRevision + `"`)
		doc["advisory_evidence"] = bytes.ReplaceAll(doc["advisory_evidence"],
			[]byte(digest(original)), []byte(digest(updated)))
	})
	prod := bundle
	bundle.Scope, prod.Scope = "all", "production"
	request := Request{
		Tree: evaluatorFixtureRevision, Revision: evaluatorFixtureRevision, Bundles: []Bundle{bundle, prod},
		Projects: []Project{{ID: "npm:.", Dir: ".", Ecosystem: "npm", Members: []string{"."},
			ExpectedLockSHA256: digest(fixtureFile(t, filepath.Join(bundle.Directory, "raw/projects/1/package-lock.json")))}},
	}
	repin(t, &request)
	return request
}

func adjustEvaluator(companion, manifest []byte, version string) ([]byte, []byte) {
	return bytes.Replace(companion, []byte(`"candidate_evaluation_version":14`), []byte(`"candidate_evaluation_version":`+version), 1),
		bytes.Replace(manifest, []byte(`"candidate_evaluation_version": 14`), []byte(`"candidate_evaluation_version": `+version), 1)
}

func TestInspectEvaluatorFallbackEvidence(t *testing.T) {
	requests := refuseNetwork(t)
	wantKeys := []string{"copy|npm:.|c-86c04d14a7|npm-advisory:9101", "copy|npm:.|c-dcf37e76d8|npm-advisory:9100"}
	for _, c := range []struct{ version, reason, recovery string }{
		{"10", "candidate_evaluator_outdated:10", "reevaluate_copy"},
		{"11", "candidate_evaluator_outdated:11", "reevaluate_copy"},
		{"13", "candidate_evaluator_outdated:13", "reevaluate_copy"},
		{"15", "candidate_evaluator_newer:15", "recapture"},
	} {
		t.Run(c.version, func(t *testing.T) {
			bundle := nodeFloorCompanion(t, func(companion, manifest []byte) ([]byte, []byte) {
				return adjustEvaluator(companion, manifest, c.version)
			})
			request := evaluatorFixtureRequest(t, bundle)
			got, err := Inspect(request)
			if err != nil || !got.Qualified || !slices.Equal(got.Keys, wantKeys) || len(got.Coverage) != 2 {
				t.Fatalf("detector evidence: qualified=%t keys=%v reasons=%v err=%v", got.Qualified, got.Keys, got.Reasons, err)
			}
			if got.RecommendationsAvailable || len(got.Strategy) != 1 || len(got.Strategy[0].Candidates) != 0 {
				t.Errorf("unreproduced strategy candidates are visible: available=%t strategy count=%d", got.RecommendationsAvailable, len(got.Strategy))
			}
			for _, coverage := range got.Coverage {
				r := coverage.RecommendationEvidence
				if !coverage.Qualified || !slices.Equal(r.Reasons, []string{c.reason}) || r.Recovery != c.recovery ||
					r.Status != "missing" || r.Plan != nil || r.Runtime != nil || r.Recommendations != nil {
					t.Errorf("%s coverage=%v recommendation=%+v", coverage.Scope, coverage.Reasons, r)
				}
			}
			if c.recovery == "reevaluate_copy" {
				recovered, err := Inspect(reevaluateFixture(t, request))
				if err != nil || !recovered.Qualified || !slices.Equal(recovered.Keys, wantKeys) ||
					len(recovered.Strategy) != 1 || len(recovered.Strategy[0].Candidates) == 0 {
					t.Errorf("migrated detector or strategy evidence: qualified=%t keys=%v reasons=%v err=%v",
						recovered.Qualified, recovered.Keys, recovered.Reasons, err)
				}
			}
		})
	}
	if n := requests.Load(); n != 0 {
		t.Errorf("%d network requests", n)
	}
}

func TestInspectEvaluatorFallbackIncompleteDetectorEvidence(t *testing.T) {
	bundle := nodeFloorCompanion(t, func(companion, manifest []byte) ([]byte, []byte) {
		companion, manifest = adjustEvaluator(companion, manifest, "10")
		var doc struct {
			Schema     string                       `json:"schema"`
			Evaluator  int                          `json:"candidate_evaluation_version"`
			Projects   []map[string]json.RawMessage `json:"projects"`
			Candidates json.RawMessage              `json:"candidates"`
		}
		if err := json.Unmarshal(companion, &doc); err != nil || len(doc.Projects) != 1 {
			t.Fatalf("read fixture projects: %v", err)
		}
		doc.Projects[0]["copies"] = json.RawMessage(`[]`)
		doc.Projects[0]["records"] = json.RawMessage(`[]`)
		data, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		return data, manifest
	})
	request := evaluatorFixtureRequest(t, bundle)
	result, err := Inspect(request)
	if err != nil || result.Qualified || len(result.Keys) != 0 || len(result.Strategy) != 0 ||
		!slices.ContainsFunc(result.Reasons, func(reason string) bool { return strings.Contains(reason, "remediation projects differ") }) {
		t.Errorf("incomplete detector evidence: qualified=%t keys=%v strategy count=%d reasons=%v err=%v",
			result.Qualified, result.Keys, len(result.Strategy), result.Reasons, err)
	}
}

// refuseNetwork replaces http.DefaultTransport, for the test, with a clone whose dialer refuses
// and counts every connection. A clone keeps the *http.Transport type, so a client that clones
// the default transport, as Audit's registry client does, inherits the refusing dialer instead
// of failing its type assertion.
func refuseNetwork(t *testing.T) *atomic.Int64 {
	t.Helper()
	var requests atomic.Int64
	saved := http.DefaultTransport
	refusing := saved.(*http.Transport).Clone()
	refusing.Proxy = nil
	refusing.DialContext = func(_ context.Context, network, address string) (net.Conn, error) {
		requests.Add(1)
		return nil, errors.New("network refused in test: " + network + " " + address)
	}
	http.DefaultTransport = refusing
	t.Cleanup(func() { http.DefaultTransport = saved })
	return &requests
}

// treeDigests maps every file under dir to its SHA-256.
func treeDigests(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(name string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		out[name] = digest(fixtureFile(t, name))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// TestIntakeEvaluatorRecovery uses the original evaluator-10 output, which has incomplete
// lock evidence. Candidate recovery must preserve those independent holds and exact copy keys.
func TestIntakeEvaluatorRecovery(t *testing.T) {
	requests := refuseNetwork(t)
	source := filepath.Join(t.TempDir(), "legacy10")
	if err := os.CopyFS(source, os.DirFS(filepath.Join("..", "..", "..", "audit", "testdata", "recommendations", "legacy10"))); err != nil {
		t.Fatal(err)
	}
	bundle, err := diagnosticBundle(source)
	if err != nil {
		t.Fatal(err)
	}
	request := evaluatorFixtureRequest(t, bundle)
	before := treeDigests(t, source)
	wantKeys := []string{
		"copy|npm:.|c-4e9b62e079|npm-advisory:101",
		"copy|npm:.|c-7947d9f589|npm-advisory:102",
		"copy|npm:.|c-e53789083b|npm-advisory:100",
	}
	wantHolds := []string{
		"installed copy count is incomplete for zazzles-fixture-child@1.0.0",
		"installed copy count is incomplete for zazzles-fixture-direct@1.0.0",
		"installed copy count is incomplete for zazzles-fixture-second@1.0.0",
		"installed copy evidence is partial (unresolved_dependency)",
	}
	check := func(request Request) Result {
		t.Helper()
		got, err := Inspect(request)
		if err != nil || got.Qualified || !slices.Equal(got.Keys, wantKeys) || len(got.Coverage) != 2 {
			t.Fatalf("legacy intake: qualified=%t keys=%v reasons=%v err=%v", got.Qualified, got.Keys, got.Reasons, err)
		}
		all, prod := got.Coverage[0], got.Coverage[1]
		if all.Scope != "all" || all.Qualified || !slices.Equal(all.Reasons, wantHolds) ||
			prod.Scope != "production" || !prod.Qualified || len(prod.Reasons) != 0 {
			t.Errorf("legacy coverage: all=%v production=%v", all.Reasons, prod.Reasons)
		}
		return got
	}

	old := check(request)
	if len(old.Strategy) != 1 || len(old.Strategy[0].Candidates) != 0 {
		t.Errorf("legacy strategy exposes unverified candidates")
	}
	for i, want := range []string{"recapture", "reevaluate_copy"} {
		r := old.Coverage[i].RecommendationEvidence
		if r.Status != "missing" || r.Recovery != want || !slices.Contains(r.Reasons, "candidate_evaluator_outdated:10") {
			t.Errorf("legacy %s evidence %+v", old.Coverage[i].Scope, r)
		}
	}

	recovered := check(reevaluateFixture(t, request))
	for _, scope := range recovered.Coverage {
		r := scope.RecommendationEvidence
		if r.Evaluator != 14 || (r.Status != "available" && r.Status != "partial") ||
			slices.Contains(r.Reasons, "candidate_evaluator_outdated:10") {
			t.Errorf("recovered %s evidence %+v", scope.Scope, r)
		}
	}
	if after := treeDigests(t, source); !maps.Equal(before, after) {
		t.Error("intake or recovery changed the source copy")
	}
	if n := requests.Load(); n != 0 {
		t.Errorf("%d network requests", n)
	}
}

func reevaluateFixture(t *testing.T, request Request) Request {
	t.Helper()
	source, migrated := request.Bundles[0].Directory, filepath.Join(t.TempDir(), "migrated")
	var report findings
	if err := json.Unmarshal(fixtureFile(t, filepath.Join(source, findingsPath)), &report); err != nil {
		t.Fatal(err)
	}
	env := audit.Env{Now: func() time.Time { return report.GeneratedAt }}
	var log bytes.Buffer
	if code := audit.Run([]string{"ingest", "--raw", filepath.Join(source, "raw"), "--reevaluate", "--out", migrated}, env, &log, &log); code != 0 && code != 1 {
		t.Fatalf("ingest --raw --reevaluate exited %d: %s", code, log.String())
	}
	request.Bundles = slices.Clone(request.Bundles)
	for i := range request.Bundles {
		request.Bundles[i].Directory = migrated
	}
	repin(t, &request)
	return request
}

// nodeFloorCompanion copies the node-floor bundle and rewrites its companion and manifest through
// edit. The companion digest in findings.json and raw/run.json, and the findings digest in
// raw/run.json, follow the edit.
func nodeFloorCompanion(t *testing.T, edit func(companion, manifest []byte) ([]byte, []byte)) Bundle {
	t.Helper()
	source := filepath.Join(t.TempDir(), "node-floor")
	if err := os.CopyFS(source, os.DirFS(filepath.Join("..", "..", "..", "audit", "testdata", "agent-intake", "node-floor"))); err != nil {
		t.Fatal(err)
	}
	companion, report, run := filepath.Join(source, companionPath), filepath.Join(source, findingsPath), filepath.Join(source, manifestPath)
	before, original := fixtureFile(t, companion), fixtureFile(t, report)
	after, manifest := edit(before, fixtureFile(t, run))
	if bytes.Equal(before, after) {
		t.Fatal("the edit left the companion unchanged")
	}
	edited := bytes.ReplaceAll(original, []byte(digest(before)), []byte(digest(after)))
	manifest = bytes.ReplaceAll(manifest, []byte(digest(before)), []byte(digest(after)))
	manifest = bytes.ReplaceAll(manifest, []byte(digest(original)), []byte(digest(edited)))
	for name, data := range map[string][]byte{companion: after, report: edited, run: manifest} {
		if err := os.WriteFile(name, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	bundle, err := diagnosticBundle(source)
	if err != nil {
		t.Fatal(err)
	}
	return bundle
}

// TestIntakeNewerEvaluator: a bundle from a newer candidate evaluator than this build's is never
// sent down the reevaluate_copy path, which would downgrade its evaluation. Its projects report
// candidate_evaluator_newer with recovery recapture, for a matching Audit build. A companion
// changed under the same evaluator still fails intake: the reevaluated replay verifies only a
// bundle from another evaluator.
func TestIntakeNewerEvaluator(t *testing.T) {
	bundle := nodeFloorCompanion(t, func(companion, manifest []byte) ([]byte, []byte) {
		return bytes.Replace(companion, []byte(`"candidate_evaluation_version":14`), []byte(`"candidate_evaluation_version":15`), 1),
			bytes.Replace(manifest, []byte(`"candidate_evaluation_version": 14`), []byte(`"candidate_evaluation_version": 15`), 1)
	})
	saved, err := loadCapture(bundle)
	if err != nil {
		t.Fatalf("intake refused the evaluator-15 bundle: %v", err)
	}
	if len(saved.reports) != 1 {
		t.Fatalf("projects %d", len(saved.reports))
	}
	for id := range saved.reports {
		r := saved.recommendations(id, true)
		if r.Status != "missing" || r.Recovery != "recapture" || !slices.Equal(r.Reasons, []string{"candidate_evaluator_newer:15"}) ||
			r.Recommendations != nil || r.Plan != nil || r.Runtime != nil {
			t.Errorf("newer evidence %+v", r)
		}
	}

	tampered := nodeFloorCompanion(t, func(companion, manifest []byte) ([]byte, []byte) {
		return bytes.Replace(companion, []byte(`"target":"1.0.1"`), []byte(`"target":"1.0.2"`), 1), manifest
	})
	if _, err := loadCapture(tampered); err == nil {
		t.Fatal("intake accepted a changed companion under the same evaluator")
	}
}
