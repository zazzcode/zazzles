package cli

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// runConditions returns the release-age block of summary.md and report.html.
func runConditions(t *testing.T, out string) (string, string) {
	t.Helper()
	_, summary, ok := strings.Cut(string(get(t, filepath.Join(out, "summary.md"))), "\n## Run conditions\n")
	summary, _, _ = strings.Cut(summary, "\n## ")
	_, report, found := strings.Cut(string(get(t, filepath.Join(out, "report.html"))), `data-section="run-conditions"`)
	report, _, _ = strings.Cut(report, "</section>")
	if !ok || !found {
		t.Fatalf("%s lacks a run-conditions section", out)
	}
	return summary, report
}

// digestReleaseAge returns the release-age condition of the first project in digest.md.
func digestReleaseAge(t *testing.T, out string) string {
	t.Helper()
	_, line, ok := strings.Cut(string(get(t, filepath.Join(out, digestName))), " Release age: ")
	line, _, _ = strings.Cut(line, "\n")
	if !ok {
		t.Fatalf("%s digest has no release-age condition", out)
	}
	before, _, _ := strings.Cut(line, ". ")
	return "Release age: " + strings.TrimSuffix(before, ".") + "."
}

// TestNPMReleaseAgeRawReplay is Audit 12 AC4: a too-new clearing release stays upgrade-blocked
// with release_too_new under the declared minimum, and raw replay and report reproduce the
// policy, the candidates' release age and the overview; a bundle captured before the policy
// record renders "not captured".
func TestNPMReleaseAgeRawReplay(t *testing.T) {
	young := fixedTime.Add(-2 * time.Hour)
	tc := releaseAgeCase{tool: "npm", files: map[string]string{".npmrc": "min-release-age=1\n"}, args: []string{"--min-release-age=0"}}
	target, _, _, env := releaseAgeEnv(t, tc)
	env.packageTransport = adviceTransport(agedRecommendationResponse(map[string]time.Time{
		recommendationParent + "@1.0.1": young, recommendationParent + "@1.0.2": young,
		recommendationChild + "@1.1.0": young, recommendationSecond + "@1.1.0": young, recommendationDirect + "@1.1.0": young,
	}))
	dir := t.TempDir()
	out := filepath.Join(dir, "out")
	if result := releaseAgeRun(t, tc, env, target, out); result.code != 0 {
		t.Fatalf("exit %d: %s", result.code, result.stderr)
	}
	companion := get(t, filepath.Join(out, companionName))
	if !bytes.Contains(companion, []byte(`"release_too_new"`)) || !bytes.Contains(companion, []byte(`"upgrade-blocked"`)) {
		t.Fatal("a too-new clearing release was not held as upgrade-blocked with release_too_new")
	}
	policy := findings(t, out).Projects[0].ReleaseAgePolicy
	age := companionCandidates(t, out)[0].ReleaseAge
	if policy == nil || age == nil || policy.Effective.Minutes == nil || *policy.Effective.Minutes != 1440 || age.Minutes != 1440 ||
		policy.Effective.Source != ".npmrc" || age.Source != ".npmrc" {
		t.Fatalf("policy %+v, candidates[].release_age %+v", policy, age)
	}
	summary, report := runConditions(t, out)
	want := "Release age: declared 1440 minutes (`.npmrc`); effective 1440 minutes (`.npmrc`)."
	if !strings.Contains(summary, want) || !strings.Contains(report, "Release age: declared 1440 minutes (<code>.npmrc</code>); effective 1440 minutes (<code>.npmrc</code>).") ||
		digestReleaseAge(t, out) != want {
		t.Fatalf("overview:\n%s\n%s\ndigest: %s", summary, report, digestReleaseAge(t, out))
	}

	env.packageTransport, env.advisoryTransport = failingTransport(t), failingTransport(t)
	replay := filepath.Join(dir, "replay")
	expect(t, 0, env, "ingest", "--raw", out, "--out", replay)
	for _, name := range []string{"findings.json", companionName} {
		if !bytes.Equal(get(t, filepath.Join(out, name)), get(t, filepath.Join(replay, name))) {
			t.Errorf("raw replay did not reproduce %s", name)
		}
	}
	expect(t, 0, env, "report", "--out", replay)
	for _, bundle := range []string{replay} {
		gotSummary, gotReport := runConditions(t, bundle)
		if gotSummary != summary || gotReport != report || digestReleaseAge(t, bundle) != want {
			t.Errorf("%s does not reproduce the overview", bundle)
		}
	}

	// A bundle written before the policy record: declarations.json without release_age_checked
	// and without release_age.
	plain := releaseAgeCase{tool: "npm"}
	target, _, _, env = releaseAgeEnv(t, plain)
	current := filepath.Join(dir, "current")
	if result := releaseAgeRun(t, plain, env, target, current); result.code != 0 {
		t.Fatalf("exit %d: %s", result.code, result.stderr)
	}
	if p := findings(t, current).Projects[0].ReleaseAgePolicy; p == nil || p.Declared.State != "none" {
		t.Fatalf("current bundle policy %+v", p)
	}
	earlier := filepath.Join(dir, "earlier")
	copyTree(t, current, earlier)
	m := runManifest(t, earlier)
	ref := m.Projects[0].CopyDeclarations
	var declarations map[string]any
	if err := json.Unmarshal(get(t, filepath.Join(earlier, filepath.FromSlash(ref.Path))), &declarations); err != nil || declarations["release_age_checked"] != true {
		t.Fatalf("declarations.json lacks the capture marker: %v %v", err, declarations)
	}
	delete(declarations, "release_age_checked")
	data, _ := json.Marshal(declarations)
	put(t, filepath.Join(earlier, filepath.FromSlash(ref.Path)), data)
	ref.SHA256 = digest(data)
	writeManifest(t, earlier, m)
	env.packageTransport, env.advisoryTransport = failingTransport(t), failingTransport(t)
	replayed := filepath.Join(dir, "earlier-replay")
	expect(t, 0, env, "ingest", "--raw", earlier, "--out", replayed)
	if p := findings(t, replayed).Projects[0].ReleaseAgePolicy; p != nil {
		t.Fatalf("an uncaptured policy was inferred: %+v", p)
	}
	if got, saved := companionCandidates(t, replayed)[0].ReleaseAge, companionCandidates(t, current)[0].ReleaseAge; saved == nil || !reflect.DeepEqual(got, saved) {
		t.Fatalf("candidates[].release_age changed: %+v, saved %+v", got, saved)
	}
	summary, report = runConditions(t, replayed)
	if !strings.Contains(summary, "Release age: not captured.") || !strings.Contains(report, "Release age: not captured.") ||
		digestReleaseAge(t, replayed) != "Release age: not captured." {
		t.Fatalf("not captured overview:\n%s\n%s", summary, report)
	}
}
