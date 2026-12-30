package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func buildInfoEnv(revision string) Env {
	env := testEnv()
	env.buildInfo = func() (*debug.BuildInfo, bool) {
		return &debug.BuildInfo{Settings: []debug.BuildSetting{
			{Key: "vcs.revision", Value: revision},
			{Key: "vcs.modified", Value: "false"},
		}}, true
	}
	return env
}

// rewriteSavedFindings mutates the saved findings.json of an enriched bundle and updates
// raw/run.json's advisory_evidence sha256 so the bundle remains internally consistent (as when an
// earlier Audit build wrote it).
func rewriteSavedFindings(t *testing.T, bundleDir string, mutate func(*model.Findings)) {
	t.Helper()
	findingsPath := filepath.Join(bundleDir, advisoryEvidencePath)
	rawFindings, err := os.ReadFile(findingsPath)
	if err != nil {
		t.Fatal(err)
	}
	var saved model.Findings
	if err := json.Unmarshal(rawFindings, &saved); err != nil {
		t.Fatal(err)
	}
	mutate(&saved)
	updatedFindings, err := json.Marshal(saved)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(findingsPath, updatedFindings, 0o644); err != nil {
		t.Fatal(err)
	}
	runPath := filepath.Join(bundleDir, "raw", "run.json")
	rawRun, err := os.ReadFile(runPath)
	if err != nil {
		t.Fatal(err)
	}
	var m manifest
	if err := json.Unmarshal(rawRun, &m); err != nil {
		t.Fatal(err)
	}
	if m.AdvisoryEvidence == nil {
		t.Fatalf("expected bundle %s to have advisory_evidence", bundleDir)
	}
	m.AdvisoryEvidence.SHA256 = digest(updatedFindings)
	updatedRun, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(runPath, append(updatedRun, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

func makeEnrichedBundleForReplayTest(t *testing.T, revision string) string {
	t.Helper()
	dir := t.TempDir()
	target := cloneFixture(t, dir, "npm/mixed")
	out := filepath.Join(dir, "bundle")
	env := buildInfoEnv(revision)
	// Use --package-freshness (offline) so recordAdvisories records advisory_evidence on findings.json
	// without needing live network lookups.
	expect(t, 0, env, "run", "--target", target, "--out", out, "--offline", "--package-freshness")
	return out
}

func TestReplayIgnoresAdvisoryDisplayTextDifferences(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm")
	oldRev := strings.Repeat("a", 40)
	newRev := strings.Repeat("b", 40)

	bundleDir := makeEnrichedBundleForReplayTest(t, oldRev)
	const savedURL = "https://example.com/older-advisory"
	var changed bool
	rewriteSavedFindings(t, bundleDir, func(f *model.Findings) {
		for pi := range f.Projects {
			for li := range f.Projects[pi].Libraries {
				for ai := range f.Projects[pi].Libraries[li].Advisories {
					f.Projects[pi].Libraries[li].Advisories[ai].Title = "older cleaned title [local path]"
					f.Projects[pi].Libraries[li].Advisories[ai].URL = savedURL
					changed = true
				}
			}
		}
	})
	if !changed {
		t.Fatal("fixture had no advisories to mutate")
	}

	replayed := filepath.Join(t.TempDir(), "replayed")
	expect(t, 0, buildInfoEnv(newRev), "ingest", "--raw", bundleDir, "--out", replayed)
	got := findings(t, replayed)
	if len(got.Projects) == 0 || len(got.Projects[0].Libraries) == 0 || len(got.Projects[0].Libraries[0].Advisories) == 0 {
		t.Fatalf("unexpected empty replayed findings: %+v", got)
	}
	adv := got.Projects[0].Libraries[0].Advisories[0]
	if adv.Title != "older cleaned title [local path]" {
		t.Errorf("replayed findings did not preserve saved advisory title: got %q", adv.Title)
	}
	if adv.URL != savedURL {
		t.Errorf("replayed findings did not preserve saved advisory url: got %q, want %q", adv.URL, savedURL)
	}
}

func TestReplayRefusesEvaluationFieldMismatchWithDiagnosis(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm")
	oldRev := strings.Repeat("a", 40)
	newRev := strings.Repeat("b", 40)

	t.Run("different build", func(t *testing.T) {
		bundleDir := makeEnrichedBundleForReplayTest(t, oldRev)
		rewriteSavedFindings(t, bundleDir, func(f *model.Findings) {
			f.Projects[0].Libraries[0].Advisories[0].Affected = "<0.0.1"
		})
		replayed := filepath.Join(t.TempDir(), "replayed")
		got := expect(t, exitNotClean, buildInfoEnv(newRev), "ingest", "--raw", bundleDir, "--out", replayed)
		for _, want := range []string{
			"enrichment replay evidence does not match the tool evidence",
			"projects[0].libraries[0].advisories[0].affected",
			oldRev[:12],
			newRev[:12],
			"intact",
		} {
			if !strings.Contains(got.stderr, want) {
				t.Errorf("stderr missing %q:\n%s", want, got.stderr)
			}
		}
		if strings.Contains(got.stderr, "A file of the bundle was changed") {
			t.Errorf("stderr should not accuse user of changing a file when builds differ:\n%s", got.stderr)
		}
	})

	t.Run("same build", func(t *testing.T) {
		bundleDir := makeEnrichedBundleForReplayTest(t, oldRev)
		rewriteSavedFindings(t, bundleDir, func(f *model.Findings) {
			f.Projects[0].Libraries[0].Advisories[0].Affected = "<0.0.1"
		})
		replayed := filepath.Join(t.TempDir(), "replayed")
		got := expect(t, exitNotClean, buildInfoEnv(oldRev), "ingest", "--raw", bundleDir, "--out", replayed)
		for _, want := range []string{
			"enrichment replay evidence does not match the tool evidence",
			"projects[0].libraries[0].advisories[0].affected",
			oldRev[:12],
			"same Audit build",
			"changed",
		} {
			if !strings.Contains(got.stderr, want) {
				t.Errorf("stderr missing %q:\n%s", want, got.stderr)
			}
		}
	})

	t.Run("unversioned dev build stays neutral", func(t *testing.T) {
		dir := t.TempDir()
		target := cloneFixture(t, dir, "npm/mixed")
		bundleDir := filepath.Join(dir, "bundle")
		env := testEnv()
		expect(t, 0, env, "run", "--target", target, "--out", bundleDir, "--offline", "--package-freshness")
		rewriteSavedFindings(t, bundleDir, func(f *model.Findings) {
			f.Projects[0].Libraries[0].Advisories[0].Affected = "<0.0.1"
		})
		replayed := filepath.Join(t.TempDir(), "replayed")
		got := expect(t, exitNotClean, env, "ingest", "--raw", bundleDir, "--out", replayed)
		if !strings.Contains(got.stderr, "projects[0].libraries[0].advisories[0].affected") {
			t.Errorf("stderr missing differing field path:\n%s", got.stderr)
		}
		if strings.Contains(got.stderr, "same Audit build") {
			t.Errorf("unversioned dev build should not claim same Audit build:\n%s", got.stderr)
		}
	})
}

func TestFirstJSONDiff(t *testing.T) {
	parallel(t)
	cases := []struct {
		name string
		a, b string
		want string
	}{
		{"nested key", `{"a":{"b":1}}`, `{"a":{"b":2}}`, "a.b"},
		{"missing key", `{"a":1,"b":2}`, `{"a":1}`, "b"},
		{"array element", `{"p":[{"x":"1"},{"x":"2"}]}`, `{"p":[{"x":"1"},{"x":"3"}]}`, "p[1].x"},
		{"array length", `{"p":[1,2]}`, `{"p":[1]}`, "p[1]"},
		{"equal", `{"a":[1,{"b":"c"}]}`, `{"a":[1,{"b":"c"}]}`, ""},
	}
	for _, tc := range cases {
		if got := firstJSONDiff([]byte(tc.a), []byte(tc.b)); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestEnrichReplayDisplayTextAndMismatchDiagnosis(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm")
	oldRev := strings.Repeat("a", 40)
	newRev := strings.Repeat("b", 40)

	t.Run("display text difference replays", func(t *testing.T) {
		bundleDir := makeEnrichedBundleForReplayTest(t, oldRev)
		rewriteSavedFindings(t, bundleDir, func(f *model.Findings) {
			f.Projects[0].Libraries[0].Advisories[0].Title = "older cleaned title"
			f.Projects[0].Libraries[0].Advisories[0].URL = "https://example.com/old"
		})
		expect(t, 0, buildInfoEnv(newRev), "enrich", "--out", bundleDir, "--offline", "--no-cache")
	})

	t.Run("evaluation field mismatch names builds", func(t *testing.T) {
		bundleDir := makeEnrichedBundleForReplayTest(t, oldRev)
		rewriteSavedFindings(t, bundleDir, func(f *model.Findings) {
			f.Projects[0].Libraries[0].Advisories[0].Affected = "<0.0.1"
		})
		got := expect(t, exitNotClean, buildInfoEnv(newRev), "enrich", "--out", bundleDir, "--offline", "--no-cache")
		for _, want := range []string{
			"projects[0].libraries[0].advisories[0].affected",
			oldRev[:12],
			newRev[:12],
			"intact",
		} {
			if !strings.Contains(got.stderr, want) {
				t.Errorf("enrich stderr missing %q:\n%s", want, got.stderr)
			}
		}
	})
}

func TestCheckReplayedFindingsDisplayTextAndMismatchDiagnosis(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm")
	oldRev := strings.Repeat("a", 40)
	newRev := strings.Repeat("b", 40)

	dir := t.TempDir()
	target := cloneFixture(t, dir, "npm/mixed")
	out := filepath.Join(dir, "plain")
	expect(t, 0, buildInfoEnv(oldRev), "run", "--target", target, "--out", out, "--offline")
	if runManifest(t, out).AdvisoryEvidence != nil {
		t.Fatal("expected unenriched bundle without advisory_evidence")
	}

	raw := filepath.Join(out, "raw")
	saved := findings(t, out)
	saved.Projects[0].Libraries[0].Advisories[0].Title = "older cleaned title"
	saved.Projects[0].Libraries[0].Advisories[0].URL = "https://example.com/old"
	running := runBuild(buildInfoEnv(newRev))
	if err := checkReplayedFindingsWithBuild(raw, saved, &running); err != nil {
		t.Fatalf("unenriched replay rejected display-only advisory changes: %v", err)
	}

	bad := findings(t, out)
	bad.Projects[0].Libraries[0].Advisories[0].Affected = "<0.0.1"
	var refused *queryError
	err := checkReplayedFindingsWithBuild(raw, bad, &running)
	if !errors.As(err, &refused) {
		t.Fatalf("expected queryError for evaluation-field mismatch, got %v", err)
	}
	msg := fmt.Sprint(refused.object)
	for _, want := range []string{
		"projects[0].libraries[0].advisories[0].affected",
		oldRev[:12],
		newRev[:12],
		"intact",
	} {
		if !strings.Contains(msg, want) {
			t.Errorf("compare refusal missing %q:\n%s", want, msg)
		}
	}
}

func TestReplayMismatchNormalizesNilAndFalseVCSModified(t *testing.T) {
	parallel(t)
	rev := strings.Repeat("c", 40)
	notModified := false
	b := bundle{
		Manifest: manifest{
			Run: &model.RunRecord{
				Build: &model.RunBuild{AuditVersion: "1.0.0", VCSRevision: rev, VCSModified: nil},
			},
		},
		runningBuild: &model.RunBuild{AuditVersion: "1.0.0", VCSRevision: rev, VCSModified: &notModified},
	}
	err := b.replayMismatchError([]byte(`{"a":1}`), []byte(`{"a":2}`))
	if !strings.Contains(err.Error(), "same Audit build") {
		t.Errorf("expected same Audit build when VCSModified differs only by nil vs &false, got: %s", err)
	}
	if strings.Contains(err.Error(), "; this build is") {
		t.Errorf("should not report identical builds as different: %s", err)
	}
}
