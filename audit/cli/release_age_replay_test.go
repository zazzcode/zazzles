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
	report = string(withoutReplayMarker([]byte(report)))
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
	parallel(t)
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
	// The run conditions and the report say when the wait ends.
	from, until := young.UTC().Format(time.RFC3339), young.Add(24*time.Hour).UTC().Format(time.RFC3339)
	note := "- Fixes too new to install, `.` (npm): each of these releases clears advisories that stay open, but it, or a new package that it needs, is younger than the minimum release age. "
	if text := string(get(t, filepath.Join(out, "digest.md"))); !strings.Contains(text, note) || !strings.Contains(text, " was published `"+from+"` and can be installed from `"+until+"`") {
		t.Errorf("digest.md does not say when the wait ends:\n%s", text)
	}
	if page := string(get(t, filepath.Join(out, "report.html"))); !strings.Contains(page, "(published "+from+"; can be installed from "+until+")") {
		t.Error("report.html does not say when the wait ends")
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
	// and without release_age. Its companion's applied minimum is shown, nothing is inferred.
	for _, tc := range []struct {
		name, floor, want string
	}{
		{"floor applied", "--min-release-age=24h", "Release age: declared not captured; effective 1440 minutes (`zazzles-floor`)."},
		{"no minimum applied", "--min-release-age=0", "Release age: not captured."},
	} {
		plain := releaseAgeCase{tool: "npm", args: []string{tc.floor}}
		target, _, _, env = releaseAgeEnv(t, plain)
		current := filepath.Join(dir, tc.name, "current")
		if result := releaseAgeRun(t, plain, env, target, current); result.code != 0 {
			t.Fatalf("exit %d: %s", result.code, result.stderr)
		}
		if p := findings(t, current).Projects[0].ReleaseAgePolicy; p == nil || p.Declared.State != "none" {
			t.Fatalf("current bundle policy %+v", p)
		}
		earlier := filepath.Join(dir, tc.name, "earlier")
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
		replayed := filepath.Join(dir, tc.name, "replay")
		expect(t, 0, env, "ingest", "--raw", earlier, "--out", replayed)
		if p := findings(t, replayed).Projects[0].ReleaseAgePolicy; p != nil {
			t.Fatalf("%s: an uncaptured policy was inferred: %+v", tc.name, p)
		}
		if got, saved := companionCandidates(t, replayed)[0].ReleaseAge, companionCandidates(t, current)[0].ReleaseAge; !reflect.DeepEqual(got, saved) {
			t.Fatalf("%s: candidates[].release_age changed: %+v, saved %+v", tc.name, got, saved)
		}
		expect(t, 0, env, "report", "--out", replayed)
		summary, report = runConditions(t, replayed)
		html := strings.NewReplacer("(`", "(<code>", "`)", "</code>)").Replace(tc.want)
		if !strings.Contains(summary, tc.want) || !strings.Contains(report, html) || digestReleaseAge(t, replayed) != tc.want {
			t.Fatalf("%s overview:\n%s\n%s\ndigest: %s", tc.name, summary, report, digestReleaseAge(t, replayed))
		}
	}
}

// TestReleaseAgeForecastMinimum is Audit 12 AC4: the release a refresh selects today (the
// forecast) is held by the same minimum and assessment time as the recommended target. The
// direct dependency's 1.2.0 is two hours old: under the declared one-day minimum both name
// 1.1.0; with no minimum the forecast moves to 1.2.0, so a forecast that used another minimum
// would change the output.
func TestReleaseAgeForecastMinimum(t *testing.T) {
	parallel(t)
	young := fixedTime.Add(-2 * time.Hour)
	for _, tc := range []struct {
		name, npmrc, resolves string
	}{
		{"declared one day", "min-release-age=1\n", "1.1.0"},
		{"no minimum", "", "1.2.0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{}
			if tc.npmrc != "" {
				files[".npmrc"] = tc.npmrc
			}
			c := releaseAgeCase{tool: "npm", files: files, args: []string{"--min-release-age=0"}}
			target, _, _, env := releaseAgeEnv(t, c)
			env.packageTransport = adviceTransport(agedRecommendationResponse(map[string]time.Time{recommendationDirect + "@1.2.0": young}))
			out := filepath.Join(t.TempDir(), "out")
			if result := releaseAgeRun(t, c, env, target, out); result.code != 0 {
				t.Fatalf("exit %d: %s", result.code, result.stderr)
			}
			found := false
			for _, rec := range *companionCandidates(t, out)[0].Recommendations {
				for _, action := range rec.Actions {
					if action.Package != recommendationDirect {
						continue
					}
					found = true
					if action.Target != "1.1.0" || action.ResolvesTo != tc.resolves {
						t.Fatalf("direct action target %s resolves_to %s, want 1.1.0 and %s", action.Target, action.ResolvesTo, tc.resolves)
					}
				}
			}
			if !found {
				t.Fatal("no recommendation action for the direct dependency")
			}
		})
	}
}
