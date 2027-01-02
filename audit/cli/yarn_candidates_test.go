package cli

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/json"
	"html"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	depdigest "github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// yarnReleases is the saved registry the Yarn candidate tests read: each package's releases
// and their dependencies. A name it does not list is not found.
var yarnReleases = map[string]map[string]map[string]string{
	"minimist":   {"0.0.8": {}, "1.2.5": {}, "1.2.6": {}},
	"mkdirp":     {"0.5.1": {"minimist": "0.0.8"}, "0.5.6": {"minimist": "^1.2.6"}},
	"node-fetch": {"2.6.0": {}, "2.6.7": {"whatwg-url": "^5.0.0"}},
	"lodash":     {"4.17.20": {}, "4.17.21": {}, "4.18.0": {}},
	"ms":         {"2.0.0": {}, "2.1.2": {}, "2.1.3": {}},
	"debug":      {"4.3.4": {"ms": "2.1.2"}},
}

// yarnRegistry answers registry requests from yarnReleases and records the names asked for.
// It gives no publish times.
func yarnRegistry(asked *[]string, mu *sync.Mutex) func(*http.Request) (*http.Response, error) {
	return yarnAgedRegistry(asked, mu, nil)
}

// yarnAgedRegistry is yarnRegistry with publish times when published is not nil: a release it
// names was published then, any other a year before fixedTime.
func yarnAgedRegistry(asked *[]string, mu *sync.Mutex, published map[string]time.Time) func(*http.Request) (*http.Response, error) {
	return func(req *http.Request) (*http.Response, error) {
		name := strings.TrimPrefix(req.URL.Path, "/")
		mu.Lock()
		*asked = append(*asked, name)
		mu.Unlock()
		versions, ok := yarnReleases[name]
		if !ok {
			return noAdvisoryLookup(req)
		}
		releases, times := map[string]any{}, map[string]string{}
		for version, deps := range versions {
			releases[version] = map[string]any{"name": name, "version": version, "dependencies": deps,
				"dist": map[string]string{"tarball": "https://registry.npmjs.org/" + name + "/-/" + name + "-" + version + ".tgz"}}
			times[version] = cmp.Or(published[name+"@"+version], fixedTime.AddDate(-1, 0, 0)).Format(time.RFC3339)
		}
		document := map[string]any{"name": name, "versions": releases}
		if published != nil {
			document["time"] = times
		}
		data, _ := json.Marshal(document)
		return releaseReply(data)
	}
}

// yarnCandidateRun runs a Yarn fixture target with candidate evaluation against the saved
// registry and returns the output directory and the package names the registry was asked for.
func yarnCandidateRun(t *testing.T, target, name string, args ...string) (string, []string) {
	t.Helper()
	return yarnCandidateRunRaw(t, target, fixture(t, filepath.Join("yarn", name), "all.json"), args...)
}

// yarnCandidateRunRaw is yarnCandidateRun with the OSV-Scanner answer given.
func yarnCandidateRunRaw(t *testing.T, target string, raw []byte, args ...string) (string, []string) {
	t.Helper()
	yarnScanner(t, raw, 1, "")
	var asked []string
	var mu sync.Mutex
	env := testEnv()
	env.advisoryTransport = adviceTransport(noAdvisoryLookup)
	env.packageTransport = adviceTransport(yarnRegistry(&asked, &mu))
	out := filepath.Join(t.TempDir(), "out")
	expect(t, 0, env, append([]string{"run", "--target", target, "--out", out, "--sources", "osv", "--remediation-facts", "--min-release-age=0"}, args...)...)
	return out, asked
}

// digestRecords reads dependencies.jsonl.
func digestRecords(t *testing.T, out string) []depdigest.Record {
	t.Helper()
	var records []depdigest.Record
	scanner := bufio.NewScanner(bytes.NewReader(get(t, filepath.Join(out, "dependencies.jsonl"))))
	scanner.Buffer(nil, 1<<24)
	for scanner.Scan() {
		var r depdigest.Record
		if err := json.Unmarshal(scanner.Bytes(), &r); err != nil {
			t.Fatal(err)
		}
		records = append(records, r)
	}
	return records
}

// editText replaces the first old in a target file with new, failing when old is absent.
func editText(t *testing.T, file, old, new string) {
	t.Helper()
	data := string(get(t, file))
	if !strings.Contains(data, old) {
		t.Fatalf("%s has no %q", file, old)
	}
	put(t, file, []byte(strings.Replace(data, old, new, 1)))
}

// osvWithout is an OSV-Scanner answer without the package version given.
func osvWithout(t *testing.T, raw []byte, name, version string) []byte {
	t.Helper()
	var answer struct {
		Results []map[string]any `json:"results"`
	}
	if err := json.Unmarshal(raw, &answer); err != nil {
		t.Fatal(err)
	}
	for _, result := range answer.Results {
		result["packages"] = slices.DeleteFunc(result["packages"].([]any), func(p any) bool {
			pkg := p.(map[string]any)["package"].(map[string]any)
			return pkg["name"] == name && pkg["version"] == version
		})
	}
	data, err := json.Marshal(answer)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// planLine reads the digest's Planned and Left counts.
func planLine(t *testing.T, out string) string {
	t.Helper()
	m := plannedLine.FindStringSubmatch(string(get(t, filepath.Join(out, "digest.md"))))
	if m == nil {
		t.Fatal("digest has no Planned line")
	}
	return "planned " + m[1] + " left " + m[2]
}

// v1 lockfile entries the resolution scenarios edit.
const (
	yarnMinimist008 = "minimist@0.0.8:\n  version \"0.0.8\"\n  resolved \"https://registry.yarnpkg.com/minimist/-/minimist-0.0.8.tgz#857fcabfc3397d2625b8228262e86aa7a011b05d\"\n  integrity sha512-miQKw5Hv4NS1Psg2517mV4e4dYNaO3++hjAvLOAzKqZ61rH8NS1SK+vbfBWZ5PY/Me/bEWhUwqMghEW5Fb9T7Q==\n\n"
	yarnMinimist125 = "  version \"1.2.5\"\n  resolved \"https://registry.yarnpkg.com/minimist/-/minimist-1.2.5.tgz#67d66014b66a6a8aaa0c083c5fd58df4e4e97602\"\n  integrity sha512-FM9nNUYrRBAELZQT3xeZQ7fmMOBg6nWNmJKTcgsJeaLstP/UODVpGsr5OhXhhXg6f+qtJ8uiZ+PUxkDWcgIXLw==\n\n"
	yarnMkdirpDeps  = "  dependencies:\n    minimist \"0.0.8\"\n"
)

// AC17: with saved candidate inputs a Yarn project's candidate coverage is not unsupported, it
// has a recommendation with a target, every action with a target writes the yarn add command of
// the project's Yarn line (Audit 22, D-6), `audit query release` answers, and the digest, summary
// and report render it.
// With registry_public false no package name reaches the registry and candidates are held as
// for npm.
func TestYarnRecommendations(t *testing.T) {
	parallel(t)
	for _, name := range []string{"v1-basic", "berry-basic"} {
		t.Run(name, func(t *testing.T) {
			target := yarnTarget(t, name)
			if name == "berry-basic" {
				// The test registry gives no publish times: at metadata 8 the lockfile does not
				// apply Yarn's default release age (#402), so --min-release-age=0 leaves none.
				put(t, filepath.Join(target, "yarn.lock"), get(t, filepath.Join(target, "yarn-metadata-8.lock")))
			}
			out, asked := yarnCandidateRun(t, target, name)
			if !slices.Contains(asked, "minimist") {
				t.Fatalf("registry asked for %q", asked)
			}
			f := findings(t, out)
			if status := f.Remediation.Projects[0].Candidates; status == "unsupported" || status == "" {
				t.Fatalf("candidate coverage %q", status)
			}
			c := readRecommendationCompanion(t, out).Candidates[0]
			if c.Status == "unsupported" || c.Recommendations == nil {
				t.Fatalf("candidates %+v", c)
			}
			i := slices.IndexFunc(*c.Recommendations, func(r facts.Recommendation) bool {
				return r.Controller.Name == "minimist" && len(r.Actions) > 0 && r.Actions[0].Target == "1.2.6"
			})
			if i < 0 {
				t.Fatalf("no minimist recommendation with a target: %+v", *c.Recommendations)
			}
			add := map[string]string{"v1-basic": "yarn add --ignore-scripts --exact '", "berry-basic": "yarn add --mode=update-lockfile -E '"}[name]
			actions := 0
			for _, r := range digestRecords(t, out) {
				for _, a := range []*depdigest.Action{r.Action, r.Fallback} {
					if a == nil || a.Class == "" {
						continue
					}
					actions++
					// A runtime prerequisite has no command in any ecosystem.
					if a.Class == "runtime-prerequisite" {
						if len(a.Commands) != 0 || a.CommandReason != "no_command_for_class" {
							t.Errorf("record %s action %+v", r.ID, a)
						}
						continue
					}
					// Every declaration of these fixtures is an exact pin.
					if a.Target != "" && (!slices.Equal(a.Commands, []string{add + r.Name + "@" + a.Target + "'"}) || a.CommandReason != "") {
						t.Errorf("record %s action %+v: commands %q, reason %q", r.ID, a, a.Commands, a.CommandReason)
					}
					if a.Target == "" && (len(a.Commands) != 0 || a.CommandReason == "") {
						t.Errorf("record %s action %+v without a target: commands %q, reason %q", r.ID, a, a.Commands, a.CommandReason)
					}
				}
			}
			if actions == 0 {
				t.Fatal("no digest action")
			}
			for file, want := range map[string]string{planName: "1.2.6", "report.html": "1.2.6", "digest.md": planPageName, "summary.md": planPageName} {
				text := string(get(t, filepath.Join(out, file)))
				if !strings.Contains(text, want) || strings.Contains(text, "unsupported (ecosystem)") {
					t.Errorf("%s does not have %s", file, want)
				}
			}
			release := queryOK(t, "release", "minimist", "1.2.6", "--bundle", out)
			if !strings.Contains(release, `"action":"direct-upgrade","at":"minimist@1.2.5","result":"clears"`) {
				t.Errorf("query release:\n%s", release)
			}
		})
	}
	for _, tc := range []struct{ name, file, settings string }{
		{"v1-basic", ".yarnrc", "registry \"https://npm.example.test\"\n"},
		{"berry-basic", ".yarnrc.yml", "npmRegistryServer: \"https://npm.example.test\"\n"},
	} {
		t.Run(tc.name+"-private", func(t *testing.T) {
			target := yarnTarget(t, tc.name)
			put(t, filepath.Join(target, tc.file), []byte(tc.settings))
			out, asked := yarnCandidateRun(t, target, tc.name)
			if len(asked) != 0 {
				t.Fatalf("registry asked for %q", asked)
			}
			c := readRecommendationCompanion(t, out).Candidates[0]
			if c.Status == "unsupported" || slices.ContainsFunc(*c.Recommendations, func(r facts.Recommendation) bool {
				return r.Status == "candidate-found"
			}) {
				t.Fatalf("private registry proposed a candidate: %+v", c)
			}
			for _, a := range c.Assessments {
				if a.Status == "candidate-found" || !slices.ContainsFunc(a.Results, func(r facts.CandidateResult) bool { return r.Reason == "registry_ineligible" }) {
					t.Fatalf("candidates not held as registry_ineligible: %+v", c.Assessments)
				}
			}
		})
	}
}

// AC16: a bare-name resolution is an override on the copies reached by that name, never on an
// alias of it; a parent-path resolution holds candidates with overrides_incompletely_captured;
// a member's resolutions change no copy and give the D-8 limit.
func TestYarnResolutions(t *testing.T) {
	parallel(t)
	for _, name := range []string{"v1-resolutions", "berry-resolutions"} {
		t.Run(name, func(t *testing.T) {
			// As written, the parent-path resolution mkdirp/minimist holds the candidates.
			out, _ := yarnCandidateRun(t, yarnTarget(t, name), name)
			c := readRecommendationCompanion(t, out).Candidates[0]
			if !slices.Contains(c.Reasons, "overrides_incompletely_captured") ||
				slices.ContainsFunc(*c.Recommendations, func(r facts.Recommendation) bool { return r.Status == "candidate-found" }) {
				t.Fatalf("parent-path resolution did not hold the candidates: %+v %+v", c.Reasons, *c.Recommendations)
			}
			// Without it the bare-name resolution ms is an override on ms@2.1.3 only.
			target := yarnTarget(t, name)
			manifest := strings.Replace(string(get(t, filepath.Join(target, "package.json"))), `,
    "mkdirp/minimist": "1.2.6"`, "", 1)
			put(t, filepath.Join(target, "package.json"), []byte(manifest))
			out, _ = yarnCandidateRun(t, target, name)
			companion := readRecommendationCompanion(t, out)
			if slices.Contains(companion.Candidates[0].Reasons, "overrides_incompletely_captured") {
				t.Fatalf("bare-name resolutions held the candidates: %+v", companion.Candidates[0].Reasons)
			}
			for _, copy := range companion.Projects[0].Copies {
				want := copy.Name == "ms"
				if (copy.Override != nil) != want || want && (copy.Override.Selector != "ms" || copy.Override.Range != "2.1.3" || copy.Override.Source != "package.json") {
					t.Errorf("copy %s override %+v", copy.Location, copy.Override)
				}
			}
		})
	}
	// An alias edge my-ms: npm:ms@2.0.0 is not bound by the resolution ms (Yarn keys a resolution
	// on the declared name).
	target := yarnTarget(t, "v1-basic")
	manifest := strings.Replace(string(get(t, filepath.Join(target, "package.json"))), `"private": true,`, `"private": true, "resolutions": {"ms": "2.1.2"},`, 1)
	put(t, filepath.Join(target, "package.json"), []byte(manifest))
	out, _ := yarnCandidateRun(t, target, "v1-basic")
	for _, copy := range readRecommendationCompanion(t, out).Projects[0].Copies {
		if want := copy.Location == "ms@2.1.2"; (copy.Override != nil) != want {
			t.Errorf("copy %s override %+v", copy.Location, copy.Override)
		}
	}
	// Review r1 (A): a resolution on minimist does not bind the alias mini2: npm:minimist@1.2.5, so
	// the alias pins minimist@1.2.5 and only an edit of mini2 moves it; no refresh is planned.
	target = yarnTarget(t, "v1-basic")
	editText(t, filepath.Join(target, "package.json"), `"private": true,`, `"private": true, "resolutions": {"minimist": "^1.2.5"},`)
	editText(t, filepath.Join(target, "package.json"), `"minimist": "1.2.5",`, `"minimist": "^1.2.5", "mini2": "npm:minimist@1.2.5",`)
	editText(t, filepath.Join(target, "yarn.lock"), yarnMinimist008, "")
	editText(t, filepath.Join(target, "yarn.lock"), "minimist@1.2.5:\n", "\"mini2@npm:minimist@1.2.5\":\n"+yarnMinimist125+"minimist@0.0.8, minimist@^1.2.5:\n")
	raw := osvWithout(t, fixture(t, "yarn/v1-basic", "all.json"), "minimist", "0.0.8")
	out, _ = yarnCandidateRunRaw(t, target, raw)
	plan := readRecommendationCompanion(t, out).Candidates[0].Plan
	for _, a := range plan.Actions {
		if a.Location == "minimist@1.2.5" && !slices.ContainsFunc(a.ManifestEdits, func(e facts.Edge) bool { return e.Name == "mini2" }) {
			t.Errorf("an action that leaves the alias pin is planned: %+v", a)
		}
	}
	if !slices.Contains(plan.Covered, "minimist@1.2.5") || planLine(t, out) != "planned 1 left 0" {
		t.Errorf("alias pin: covered %q, %s", plan.Covered, planLine(t, out))
	}
	// Review r1 (B): a copy reached only by aliases has no override step, as no resolution on
	// minimist reaches it; the transitive alias with no admitting parent release holds it.
	target = yarnTarget(t, "v1-basic")
	editText(t, filepath.Join(target, "package.json"), `"private": true,`, `"private": true, "resolutions": {"minimist": "^1.2.5"},`)
	editText(t, filepath.Join(target, "package.json"), `"minimist": "1.2.5",`, `"mini2": "npm:minimist@1.2.5",`)
	editText(t, filepath.Join(target, "yarn.lock"), yarnMinimist008, "")
	editText(t, filepath.Join(target, "yarn.lock"), yarnMkdirpDeps, "")
	editText(t, filepath.Join(target, "yarn.lock"), "minimist@1.2.5:\n", "\"mini2@npm:minimist@1.2.5\", \"mini3@npm:minimist@1.2.5\":\n")
	editText(t, filepath.Join(target, "yarn.lock"), "    ms \"2.1.2\"\n", "    ms \"2.1.2\"\n    mini3 \"npm:minimist@1.2.5\"\n")
	out, _ = yarnCandidateRunRaw(t, target, raw)
	plan = readRecommendationCompanion(t, out).Candidates[0].Plan
	i := slices.IndexFunc(plan.Remaining, func(c facts.RecommendationCopy) bool { return c.Location == "minimist@1.2.5" })
	if i < 0 || len(plan.Remaining[i].NextSteps) != 1 || plan.Remaining[i].NextSteps[0].Action != "upgrade-blocked" ||
		plan.Remaining[i].NextSteps[0].Reason != "parent_selector_excludes:debug npm:minimist@1.2.5" || planLine(t, out) != "planned 0 left 1" {
		t.Errorf("aliases only: remaining %+v, %s", plan.Remaining, planLine(t, out))
	}
	// Review r1 (C): a direct dependency its own resolution pins to the affected release is not
	// bumped: the resolution must change first.
	target = yarnTarget(t, "v1-basic")
	editText(t, filepath.Join(target, "package.json"), `"private": true,`, `"private": true, "resolutions": {"minimist": "1.2.5"},`)
	editText(t, filepath.Join(target, "yarn.lock"), yarnMinimist008, "")
	editText(t, filepath.Join(target, "yarn.lock"), "minimist@1.2.5:\n", "minimist@0.0.8, minimist@1.2.5:\n")
	out, _ = yarnCandidateRunRaw(t, target, raw)
	plan = readRecommendationCompanion(t, out).Candidates[0].Plan
	i = slices.IndexFunc(plan.Remaining, func(c facts.RecommendationCopy) bool { return c.Location == "minimist@1.2.5" })
	if i < 0 || len(plan.Remaining[i].NextSteps) != 1 || plan.Remaining[i].NextSteps[0].Action != "upgrade-blocked" ||
		plan.Remaining[i].NextSteps[0].Reason != "override_removal_requires_resolution" || planLine(t, out) != "planned 0 left 1" {
		t.Errorf("pinned by its resolution: remaining %+v, %s", plan.Remaining, planLine(t, out))
	}
	// A member's resolutions are not Yarn's: no copy carries an override, and the limit says so.
	target = yarnTarget(t, "v1-workspaces")
	yarnScanner(t, fixture(t, "yarn/v1-workspaces", "all.json"), 1, "")
	out = filepath.Join(t.TempDir(), "out")
	expect(t, 3, testEnv(), "run", "--target", target, "--out", out, "--remediation-facts", "--offline", "--no-cache")
	f := findings(t, out)
	if !slices.Contains(projectLimits(f, yarnProject(t, f)), yarnMemberLimit) {
		t.Errorf("limits %q", projectLimits(f, yarnProject(t, f)))
	}
	for _, copy := range readRecommendationCompanion(t, out).Projects[0].Copies {
		if copy.Override != nil {
			t.Errorf("member resolution made %s an override: %+v", copy.Location, copy.Override)
		}
	}
}

// Lead decision (slice 3 review): a copy no declared root reaches is never planned or cleared
// by a candidate that cannot reach it. It stays affected and is reported with no route.
func TestYarnUnreachedCopy(t *testing.T) {
	parallel(t)
	for _, name := range []string{"v1-basic", "berry-basic"} {
		t.Run(name, func(t *testing.T) {
			target := yarnTarget(t, name)
			manifest := strings.Replace(string(get(t, filepath.Join(target, "package.json"))), `"minimist": "1.2.5",`, "", 1)
			put(t, filepath.Join(target, "package.json"), []byte(manifest))
			if name == "berry-basic" {
				lock := strings.Replace(string(get(t, filepath.Join(target, "yarn.lock"))), "    minimist: \"npm:1.2.5\"\n", "", 1)
				put(t, filepath.Join(target, "yarn.lock"), []byte(lock))
			}
			out, _ := yarnCandidateRun(t, target, name)
			companion := readRecommendationCompanion(t, out)
			i := slices.IndexFunc(companion.Projects[0].Copies, func(c facts.Copy) bool { return c.Location == "minimist@1.2.5" })
			if i < 0 || companion.Projects[0].Copies[i].Status != "affected" {
				t.Fatalf("unreached copy %+v", companion.Projects[0].Copies)
			}
			c := companion.Candidates[0]
			for _, r := range *c.Recommendations {
				for _, covered := range r.Covered {
					if covered.Location == "minimist@1.2.5" {
						t.Errorf("recommendation %s covers the unreached copy: %+v", r.Controller.Name, r)
					}
				}
			}
			j := slices.IndexFunc(c.Assessments, func(a facts.CandidateAssessment) bool { return a.Location == "minimist@1.2.5" })
			if j < 0 || c.Assessments[j].Status != "unknown" || len(c.Assessments[j].Results) != 1 ||
				c.Assessments[j].Results[0].Action != "range-refresh" || c.Assessments[j].Results[0].Reason != "selectors_unavailable" {
				t.Fatalf("unreached copy assessment %+v", c.Assessments)
			}
			// Review r1: it is left because nothing selects it, not because another controller owns it.
			k := slices.IndexFunc(c.Plan.Remaining, func(r facts.RecommendationCopy) bool { return r.Location == "minimist@1.2.5" })
			if k < 0 || c.Plan.Remaining[k].Reason != "selectors_unavailable" {
				t.Errorf("plan remaining %+v", c.Plan.Remaining)
			}
			grouped := false
			for _, r := range digestRecords(t, out) {
				if r.Group != nil && r.Group.ByReason["selectors_unavailable"] == 1 && r.Group.ByReason["separate_controller"] == 0 {
					grouped = true
				}
			}
			if !grouped {
				t.Error("no digest group leaves the unreached copy with selectors_unavailable")
			}
			if doc := reportDoc(t, out); strings.Contains(doc, "separate_controller") || !slices.ContainsFunc(instanceRow.FindAllStringSubmatch(doc, -1),
				func(m []string) bool { return html.UnescapeString(m[2]) == "minimist@1.2.5" }) {
				t.Error("report.html does not list the unreached copy")
			}
		})
	}
	// No release is looked up for it: with no other copy of its name, the registry is not asked
	// for minimist at all.
	target := yarnTarget(t, "v1-basic")
	editText(t, filepath.Join(target, "package.json"), `"minimist": "1.2.5",`, "")
	editText(t, filepath.Join(target, "yarn.lock"), yarnMinimist008, "")
	editText(t, filepath.Join(target, "yarn.lock"), yarnMkdirpDeps, "")
	out, asked := yarnCandidateRunRaw(t, target, osvWithout(t, fixture(t, "yarn/v1-basic", "all.json"), "minimist", "0.0.8"))
	if slices.Contains(asked, "minimist") {
		t.Errorf("registry asked for %q", asked)
	}
	if line := planLine(t, out); line != "planned 0 left 1" {
		t.Errorf("unreached copy alone: %s", line)
	}
}

// AC26: npmMinimalAgeGate in .yarnrc.yml is the declared minimum with source .yarnrc.yml; a value
// Yarn refuses is not read as absent; a longer per-scope gate wins with its limit; a Berry
// project without the key and without evidence of Yarn 4.15 or later records none with the
// default limit and the environment changes nothing; a v1 project records none with no limit.
// The metadata 8 cases keep the berry-basic lockfile from applying Yarn's default (#402).
func TestYarnReleaseAgeCLI(t *testing.T) {
	parallel(t)
	scoped := ".yarnrc.yml sets a release age per scope; the longest is applied to every package"
	for _, tc := range []struct {
		name, fixture, settings string
		state                   string
		minutes                 int
		limits                  []string
		// metadata8 replaces yarn.lock with the same lockfile at metadata 8; pin is the root
		// packageManager; source is the declared source when it is not .yarnrc.yml.
		metadata8   bool
		pin, source string
	}{
		{"3d", "berry-basic", "npmMinimalAgeGate: 3d\n", "", 4320, nil, false, "", ""},
		{"quoted", "berry-basic", "npmMinimalAgeGate: \"4320\"\n", "", 4320, nil, false, "", ""},
		{"number", "berry-basic", "npmMinimalAgeGate: 4320\n", "", 4320, nil, false, "", ""},
		{"decimal days", "berry-basic", "npmMinimalAgeGate: 1.5d\n", "", 2160, nil, false, "", ""},
		{"seconds", "berry-basic", "npmMinimalAgeGate: 45s\n", "", 1, nil, false, "", ""},
		{"zero", "berry-basic", "npmMinimalAgeGate: 0\n", "disabled", 0, nil, false, "", ""},
		{"negative", "berry-basic", "npmMinimalAgeGate: -1\n", "unknown", 0, []string{yarnReleaseAgeInvalidLimit}, false, "", ""},
		{"upper unit", "berry-basic", "npmMinimalAgeGate: 3D\n", "unknown", 0, []string{yarnReleaseAgeInvalidLimit}, false, "", ""},
		{"words", "berry-basic", "npmMinimalAgeGate: \"3 days\"\n", "unknown", 0, []string{yarnReleaseAgeInvalidLimit}, false, "", ""},
		{"text", "berry-basic", "npmMinimalAgeGate: abc\n", "unknown", 0, []string{yarnReleaseAgeInvalidLimit}, false, "", ""},
		{"per scope", "berry-basic", "npmMinimalAgeGate: 1d\nnpmScopes:\n  acme:\n    npmMinimalAgeGate: 3d\n", "", 4320, []string{scoped}, false, "", ""},
		{name: "absent", fixture: "berry-basic", state: "none", limits: []string{yarnReleaseAgeDefaultLimit}, metadata8: true},
		// Review r1: a per-scope gate of zero with no top-level gate sets nothing.
		{"scope zero", "berry-basic", "npmScopes:\n  acme:\n    npmMinimalAgeGate: 0\n", "none", 0, []string{yarnReleaseAgeDefaultLimit, scoped}, true, "", ""},
		{"scope only", "berry-basic", "npmScopes:\n  acme:\n    npmMinimalAgeGate: 2h\n", "", 120, []string{yarnReleaseAgeDefaultLimit, scoped}, true, "", ""},
		{name: "two documents", fixture: "berry-basic", settings: "npmMinimalAgeGate: 1d\n---\nnpmMinimalAgeGate: 2d\n", state: "unknown", limits: []string{yarnReleaseAgeInvalidLimit}},
		{name: "v1", fixture: "v1-basic", settings: "npmMinimalAgeGate: 3d\n", state: "none"},
		// #402: Yarn's default release age (1,440 minutes since 4.15.0) when the Yarn version is
		// known. The packageManager pin and the yarnPath release name the Yarn that runs; without
		// either, a metadata 10 lockfile shows Yarn 4.15 or later wrote it. A pin to an earlier
		// Yarn wins over the metadata, and the key itself wins over every pin.
		{name: "packageManager 4.19.0", fixture: "berry-basic", minutes: 1440, pin: "yarn@4.19.0", source: model.YarnDefaultPackageManager},
		{name: "packageManager with hash", fixture: "berry-basic", minutes: 1440, metadata8: true, pin: "yarn@4.19.0+sha512.0123abcd", source: model.YarnDefaultPackageManager},
		{name: "packageManager 4.15.0", fixture: "berry-basic", minutes: 1440, metadata8: true, pin: "yarn@4.15.0", source: model.YarnDefaultPackageManager},
		{name: "packageManager 4.14.0", fixture: "berry-basic", state: "none", limits: []string{yarnReleaseAgeEarlierLimit}, pin: "yarn@4.14.0"},
		{name: "packageManager 3", fixture: "berry-basic", state: "none", limits: []string{yarnReleaseAgeEarlierLimit}, pin: "yarn@3.8.7"},
		{name: "packageManager prerelease", fixture: "berry-basic", state: "none", limits: []string{yarnReleaseAgeDefaultLimit}, metadata8: true, pin: "yarn@4.15.0-rc.1"},
		// Review r1: a prerelease past 4.15 applies the default.
		{name: "packageManager prerelease past 4.15", fixture: "berry-basic", minutes: 1440, metadata8: true, pin: "yarn@4.16.0-rc.1", source: model.YarnDefaultPackageManager},
		// Review r1: Yarn 1 cannot have written a Berry lockfile; its pin is skipped and the
		// lockfile decides.
		{name: "Yarn 1 pin, metadata 10", fixture: "berry-basic", minutes: 1440, pin: "yarn@1.22.22", source: model.YarnDefaultLockfile},
		{name: "Yarn 1 pin, metadata 8", fixture: "berry-basic", state: "none", limits: []string{yarnReleaseAgeDefaultLimit}, metadata8: true, pin: "yarn@1.22.22"},
		{name: "packageManager without a version", fixture: "berry-basic", minutes: 1440, limits: []string{yarnPinUnknownLimit}, pin: "yarn@berry", source: model.YarnDefaultLockfile},
		{name: "metadata 10", fixture: "berry-basic", minutes: 1440, source: model.YarnDefaultLockfile},
		{name: "metadata 8", fixture: "berry-basic", state: "none", limits: []string{yarnReleaseAgeDefaultLimit}, metadata8: true},
		{name: "yarnPath 4.19.0", fixture: "berry-basic", settings: "yarnPath: .yarn/releases/yarn-4.19.0.cjs\n", minutes: 1440, metadata8: true, source: model.YarnDefaultYarnPath},
		{name: "yarnPath 4.14.1", fixture: "berry-basic", settings: "yarnPath: .yarn/releases/yarn-4.14.1.cjs\n", state: "none", limits: []string{yarnReleaseAgeEarlierLimit}},
		{name: "yarnPath over packageManager", fixture: "berry-basic", settings: "yarnPath: .yarn/releases/yarn-4.14.0.cjs\n", state: "none", limits: []string{yarnReleaseAgeEarlierLimit}, pin: "yarn@4.19.0"},
		{name: "yarnPath over an earlier pin", fixture: "berry-basic", settings: "yarnPath: .yarn/releases/yarn-4.19.0.cjs\n", minutes: 1440, metadata8: true, pin: "yarn@4.14.0", source: model.YarnDefaultYarnPath},
		{name: "yarnPath without a version", fixture: "berry-basic", settings: "yarnPath: .yarn/releases/yarn-berry.cjs\n", state: "none", limits: []string{yarnReleaseAgeEarlierLimit}, pin: "yarn@4.14.0"},
		{name: "yarnPath without a version, metadata 10", fixture: "berry-basic", settings: "yarnPath: .yarn/releases/yarn-berry.cjs\n", minutes: 1440, source: model.YarnDefaultLockfile},
		{name: "key over a pin", fixture: "berry-basic", settings: "npmMinimalAgeGate: 0\n", state: "disabled", pin: "yarn@4.19.0"},
		{name: "key over an earlier pin", fixture: "berry-basic", settings: "npmMinimalAgeGate: 3d\n", minutes: 4320, pin: "yarn@4.14.0"},
		{name: "scope over the default", fixture: "berry-basic", settings: "npmScopes:\n  acme:\n    npmMinimalAgeGate: 3d\n", minutes: 4320, limits: []string{scoped}, pin: "yarn@4.19.0"},
		{name: "default over a scope", fixture: "berry-basic", settings: "npmScopes:\n  acme:\n    npmMinimalAgeGate: 2h\n", minutes: 1440, limits: []string{scoped}, pin: "yarn@4.19.0", source: model.YarnDefaultPackageManager},
		{name: "v1 with a Yarn 4 pin", fixture: "v1-basic", state: "none", pin: "yarn@4.19.0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			parallel(t)
			target := yarnTarget(t, tc.fixture)
			if tc.settings != "" {
				put(t, filepath.Join(target, ".yarnrc.yml"), []byte(tc.settings))
			}
			if tc.metadata8 {
				put(t, filepath.Join(target, "yarn.lock"), get(t, filepath.Join(target, "yarn-metadata-8.lock")))
			}
			if tc.pin != "" {
				editText(t, filepath.Join(target, "package.json"), "{\n", "{\n  \"packageManager\": \""+tc.pin+"\",\n")
			}
			source := cmp.Or(tc.source, ".yarnrc.yml")
			yarnScanner(t, fixture(t, filepath.Join("yarn", tc.fixture), "all.json"), 1, "")
			setenv(t, "YARN_NPM_MINIMAL_AGE_GATE", "10d")
			out := filepath.Join(t.TempDir(), "out")
			expect(t, 0, testEnv(), "run", "--target", target, "--out", out, "--remediation-facts", "--offline", "--no-cache", "--min-release-age=0")
			f := findings(t, out)
			p := yarnProject(t, f)
			policy := p.ReleaseAgePolicy
			if policy == nil {
				t.Fatal("no release-age policy")
			}
			d := policy.Declared
			if d.State != tc.state || tc.state == "" && (d.Minutes == nil || *d.Minutes != tc.minutes || d.Source != source) ||
				tc.state == "disabled" && d.Source != source {
				t.Fatalf("declared %+v", d)
			}
			limits := projectLimits(f, p)
			for _, limit := range []string{yarnReleaseAgeInvalidLimit, yarnReleaseAgeDefaultLimit, yarnReleaseAgeEarlierLimit, scoped, yarnReleaseAgeOutsideLimit, yarnReleaseAgeOutsideUnknownLimit, yarnPinUnknownLimit} {
				if slices.Contains(limits, limit) != slices.Contains(tc.limits, limit) {
					t.Errorf("limits %q, want %q", limits, tc.limits)
				}
			}
			if condition := model.ReleaseAgeCondition(policy, nil, depdigest.CodeSpan); !strings.Contains(string(get(t, filepath.Join(out, "summary.md"))), condition) {
				t.Errorf("summary.md does not state %q", condition)
			}
			replay := filepath.Join(t.TempDir(), "replay")
			expect(t, 0, testEnv(), "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay)
			if !bytes.Equal(get(t, filepath.Join(out, "findings.json")), get(t, filepath.Join(replay, "findings.json"))) {
				t.Fatal("replay changed findings.json")
			}
		})
	}
}

// #402: the evidence that applies Yarn's default release age, in order: yarnPath, the Yarn that
// runs; the packageManager pin; a metadata 10 or later lockfile. A pin whose version cannot be
// read, or a Yarn 1 pin (which cannot write a Berry lockfile), is skipped and the next evidence
// decides; a pin of another manager is no Yarn pin. A readable pin to an earlier Yarn gives its
// own limit (review r1).
func TestYarnDefaultSource(t *testing.T) {
	parallel(t)
	const unknown, earlier = yarnReleaseAgeDefaultLimit, yarnReleaseAgeEarlierLimit
	for _, tc := range []struct {
		name, pin, yarnPath string
		metadata            int
		want, limit         string
	}{
		{"packageManager", "yarn@4.19.0", "", 8, model.YarnDefaultPackageManager, ""},
		{"packageManager with hash", "yarn@4.19.0+sha224.0123abcd", "", 8, model.YarnDefaultPackageManager, ""},
		{"earlier packageManager", "yarn@4.14.0", "", 10, "", earlier},
		{"Yarn 3 pin", "yarn@3.8.7", "", 10, "", earlier},
		{"Yarn 1 pin, metadata 10", "yarn@1.22.22", "", 10, model.YarnDefaultLockfile, ""},
		{"Yarn 1 pin, metadata 8", "yarn@1.22.22", "", 8, "", unknown},
		{"metadata 10", "", "", 10, model.YarnDefaultLockfile, ""},
		{"metadata 9", "", "", 9, "", unknown},
		{"metadata 8", "", "", 8, "", unknown},
		{"npm pin", "npm@10.8.0", "", 8, "", unknown},
		{"pnpm pin", "pnpm@9.15.0", "", 8, "", unknown},
		{"pnpm pin, metadata 10", "pnpm@9.15.0", "", 10, model.YarnDefaultLockfile, ""},
		{"pin without a version", "yarn@4", "", 10, model.YarnDefaultLockfile, ""},
		{"pin as a URL", "yarn@https://example.test/yarn.tgz", "", 8, "", unknown},
		{"prerelease of 4.15.0", "yarn@4.15.0-rc.1", "", 8, "", unknown},
		{"prerelease past 4.15", "yarn@4.16.0-rc.1", "", 8, model.YarnDefaultPackageManager, ""},
		{"yarnPath", "", ".yarn/releases/yarn-4.19.0.cjs", 8, model.YarnDefaultYarnPath, ""},
		{"yarnPath .js", "", "releases/yarn-4.15.0.js", 8, model.YarnDefaultYarnPath, ""},
		{"earlier yarnPath", "yarn@4.19.0", ".yarn/releases/yarn-4.14.0.cjs", 10, "", earlier},
		{"Yarn 1 yarnPath", "yarn@4.19.0", ".yarn/releases/yarn-1.22.22.cjs", 8, model.YarnDefaultPackageManager, ""},
		{"yarnPath over an earlier pin", "yarn@4.14.0", ".yarn/releases/yarn-4.19.0.cjs", 8, model.YarnDefaultYarnPath, ""},
		{"yarnPath without a version", "yarn@4.19.0", ".yarn/releases/yarn-berry.cjs", 8, model.YarnDefaultPackageManager, ""},
		{"yarnPath that is not text", "", "", 10, model.YarnDefaultLockfile, ""},
	} {
		if got, limit := yarnDefaultSource(tc.pin, tc.yarnPath, tc.metadata); got != tc.want || limit != tc.limit {
			t.Errorf("%s: %q %q, want %q %q", tc.name, got, limit, tc.want, tc.limit)
		}
	}
}

// #402: yarnPath is read from the nearest .yarnrc.yml that sets it in the project or a parent
// inside the repository, as the gate is.
func TestYarnDefaultYarnPathNearest(t *testing.T) {
	parallel(t)
	setenv(t, "HOME", t.TempDir())
	target := t.TempDir()
	lock := get(t, filepath.Join("..", "testdata", "yarn", "berry-basic", "yarn-metadata-8.lock"))
	put(t, filepath.Join(target, ".yarnrc.yml"), []byte("yarnPath: .yarn/releases/yarn-4.19.0.cjs\n"))
	put(t, filepath.Join(target, "app", ".yarnrc.yml"), []byte("enableTelemetry: false\n"))
	for _, tc := range []struct {
		name, nearer string
		minutes      int
		source       string
	}{
		{"parent", "", 1440, model.YarnDefaultYarnPath},
		{"nearer earlier release", "yarnPath: ../.yarn/releases/yarn-4.14.0.cjs\n", 0, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.nearer != "" {
				put(t, filepath.Join(target, "app", ".yarnrc.yml"), []byte(tc.nearer))
			}
			root, err := os.OpenRoot(target)
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			var d copyDeclarations
			limits := d.readYarnReleaseAge(testVarsOf(t), root, target, model.Project{Dir: "app", Ecosystem: model.EcosystemYarn}, lock)
			switch {
			case tc.source == "" && (d.ReleaseAge != nil || !slices.Equal(limits, []string{yarnReleaseAgeEarlierLimit})):
				t.Fatalf("%+v %q, want none with the earlier-pin limit", d.ReleaseAge, limits)
			case tc.source != "" && (d.ReleaseAge == nil || d.ReleaseAge.Minutes != tc.minutes || d.ReleaseAge.Source != tc.source || len(limits) != 0):
				t.Fatalf("%+v %q, want %d %s", d.ReleaseAge, limits, tc.minutes, tc.source)
			}
		})
	}
}

// Review r1 (#402): Yarn's default release age reaches candidate evaluation. With Audit's floor
// off, a metadata 10 lockfile or a Yarn 4.19.0 pin makes the default the effective minimum: the
// companion's candidates[].release_age and the policy name the evidence, the clearing release
// published two hours before the run is held as release_too_new and is no target, and the raw
// replay reproduces findings.json and the companion byte for byte.
func TestYarnDefaultReleaseAgeCandidates(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		name, pin, source string
		metadata8         bool
	}{
		{"metadata 10", "", model.YarnDefaultLockfile, false},
		{"packageManager pin", "yarn@4.19.0", model.YarnDefaultPackageManager, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			target := yarnTarget(t, "berry-basic")
			if tc.metadata8 {
				put(t, filepath.Join(target, "yarn.lock"), get(t, filepath.Join(target, "yarn-metadata-8.lock")))
			}
			if tc.pin != "" {
				editText(t, filepath.Join(target, "package.json"), "{\n", "{\n  \"packageManager\": \""+tc.pin+"\",\n")
			}
			yarnScanner(t, fixture(t, "yarn/berry-basic", "all.json"), 1, "")
			var asked []string
			var mu sync.Mutex
			env := testEnv()
			env.advisoryTransport = adviceTransport(noAdvisoryLookup)
			env.packageTransport = adviceTransport(yarnAgedRegistry(&asked, &mu, map[string]time.Time{"minimist@1.2.6": fixedTime.Add(-2 * time.Hour)}))
			out := filepath.Join(t.TempDir(), "out")
			expect(t, 0, env, "run", "--target", target, "--out", out, "--sources", "osv", "--remediation-facts", "--min-release-age=0")

			policy := yarnProject(t, findings(t, out)).ReleaseAgePolicy
			age := companionCandidates(t, out)[0].ReleaseAge
			if policy == nil || policy.Declared.Minutes == nil || *policy.Declared.Minutes != 1440 || policy.Declared.Source != tc.source ||
				policy.Effective.Minutes == nil || *policy.Effective.Minutes != 1440 || policy.Effective.Source != tc.source ||
				age == nil || age.Minutes != 1440 || age.Source != tc.source {
				t.Fatalf("policy %+v, candidates[].release_age %+v", policy, age)
			}
			companion := get(t, filepath.Join(out, companionName))
			if !bytes.Contains(companion, []byte(`"release_too_new:`)) {
				t.Fatal("the clearing release two hours old was not held as release_too_new")
			}
			c := readRecommendationCompanion(t, out).Candidates[0]
			if c.Recommendations != nil && slices.ContainsFunc(*c.Recommendations, func(r facts.Recommendation) bool {
				return slices.ContainsFunc(r.Actions, func(a facts.RecommendationAction) bool { return a.Package == "minimist" && a.Target == "1.2.6" })
			}) {
				t.Fatal("a release younger than Yarn's default is a target")
			}

			env.packageTransport, env.advisoryTransport = failingTransport(t), failingTransport(t)
			replay := filepath.Join(t.TempDir(), "replay")
			expect(t, 0, env, "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay)
			for _, name := range []string{"findings.json", companionName} {
				if !bytes.Equal(get(t, filepath.Join(out, name)), get(t, filepath.Join(replay, name))) {
					t.Errorf("raw replay did not reproduce %s", name)
				}
			}
		})
	}
}

// Slice 4 review r1, 8b: .yarnrc.yml is read once, when the lockfile is saved. A gate changed
// while OSV-Scanner runs reaches neither the saved policy nor the limits, so both state the
// same reading, and the replay rebuilds it byte for byte.
func TestYarnReleaseAgeReadOnce(t *testing.T) {
	parallel(t)
	target := yarnTarget(t, "berry-basic")
	settings := filepath.Join(target, ".yarnrc.yml")
	put(t, settings, []byte("npmMinimalAgeGate: 3d\n"))
	yarnScanner(t, fixture(t, "yarn/berry-basic", "all.json"), 1, "printf 'npmMinimalAgeGate: abc\\n' > "+shellWord(settings))
	out := filepath.Join(t.TempDir(), "out")
	expect(t, 0, testEnv(), "run", "--target", target, "--out", out, "--remediation-facts", "--offline", "--no-cache", "--min-release-age=0")
	if !strings.Contains(string(get(t, settings)), "abc") {
		t.Fatal("the scan did not change .yarnrc.yml")
	}
	f := findings(t, out)
	p := yarnProject(t, f)
	if d := p.ReleaseAgePolicy.Declared; d.State != "" || d.Minutes == nil || *d.Minutes != 4320 || d.Source != ".yarnrc.yml" {
		t.Fatalf("declared %+v, want the gate read before the scan", d)
	}
	if limits := projectLimits(f, p); slices.Contains(limits, yarnReleaseAgeInvalidLimit) {
		t.Fatalf("limits %q state a second reading", limits)
	}
	replay := filepath.Join(t.TempDir(), "replay")
	expect(t, 0, testEnv(), "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay)
	if !bytes.Equal(get(t, filepath.Join(out, "findings.json")), get(t, filepath.Join(replay, "findings.json"))) {
		t.Fatal("replay changed findings.json")
	}
}

// Review r1: a .yarnrc.yml outside the repository is never read for the policy. One that sets a
// gate is stated; one that cannot be read (invalid, a value Yarn refuses, too large, not a
// regular file) is stated apart, as a gate there that is not known.
func TestYarnReleaseAgeOutside(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		name  string
		write func(file string)
		limit string
	}{
		{"set", func(file string) { put(t, file, []byte("npmMinimalAgeGate: 3d\n")) }, yarnReleaseAgeOutsideLimit},
		{"scope set", func(file string) { put(t, file, []byte("npmScopes:\n  acme:\n    npmMinimalAgeGate: 3d\n")) }, yarnReleaseAgeOutsideLimit},
		{"no gate", func(file string) { put(t, file, []byte("enableTelemetry: false\n")) }, ""},
		{"invalid", func(file string) { put(t, file, []byte("npmMinimalAgeGate: [\n")) }, yarnReleaseAgeOutsideUnknownLimit},
		{"refused value", func(file string) { put(t, file, []byte("npmMinimalAgeGate: 3D\n")) }, yarnReleaseAgeOutsideUnknownLimit},
		{"too large", func(file string) { put(t, file, bytes.Repeat([]byte("#"), copyFileLimit+1)) }, yarnReleaseAgeOutsideUnknownLimit},
		{"not a file", func(file string) {
			if err := os.Mkdir(file, 0o755); err != nil {
				t.Fatal(err)
			}
		}, yarnReleaseAgeOutsideUnknownLimit},
	} {
		t.Run(tc.name, func(t *testing.T) {
			target := yarnTarget(t, "berry-basic")
			// At metadata 8 the lockfile does not apply Yarn's default (#402).
			put(t, filepath.Join(target, "yarn.lock"), get(t, filepath.Join(target, "yarn-metadata-8.lock")))
			yarnScanner(t, fixture(t, "yarn/berry-basic", "all.json"), 1, "")
			tc.write(filepath.Join(getenv(t, "HOME"), ".yarnrc.yml"))
			out := filepath.Join(t.TempDir(), "out")
			expect(t, 0, testEnv(), "run", "--target", target, "--out", out, "--remediation-facts", "--offline", "--no-cache", "--min-release-age=0")
			f := findings(t, out)
			p := yarnProject(t, f)
			if d := p.ReleaseAgePolicy.Declared; d.State != "none" {
				t.Fatalf("declared %+v", d)
			}
			limits := projectLimits(f, p)
			for _, limit := range []string{yarnReleaseAgeOutsideLimit, yarnReleaseAgeOutsideUnknownLimit} {
				if slices.Contains(limits, limit) != (limit == tc.limit) {
					t.Errorf("limits %q, want %q", limits, tc.limit)
				}
			}
		})
	}
}

// AC19: a Yarn project has Node lifecycle rows with ecosystem yarn, its locked database drivers
// are inventoried, package freshness is evaluated, and the limits that said otherwise are gone.
func TestYarnRuntime(t *testing.T) {
	parallel(t)
	target := yarnTarget(t, "berry-basic")
	put(t, filepath.Join(target, ".nvmrc"), []byte("18.20.0\n"))
	// The driver inventory reads the lockfile: lock the driver as a direct production dependency.
	manifest := strings.Replace(string(get(t, filepath.Join(target, "package.json"))), `"debug": "4.3.4",`, `"debug": "4.3.4", "mongodb": "4.17.0",`, 1)
	put(t, filepath.Join(target, "package.json"), []byte(manifest))
	lock := string(get(t, filepath.Join(target, "yarn.lock")))
	lock = strings.Replace(lock, "    minimist: \"npm:1.2.5\"\n", "    minimist: \"npm:1.2.5\"\n    mongodb: \"npm:4.17.0\"\n", 1)
	lock = strings.Replace(lock, "\"mkdirp@npm:0.5.1\":", "\"mongodb@npm:4.17.0\":\n  version: 4.17.0\n  resolution: \"mongodb@npm:4.17.0\"\n  checksum: 10c0/"+strings.Repeat("a", 128)+"\n  languageName: node\n  linkType: hard\n\n\"mkdirp@npm:0.5.1\":", 1)
	put(t, filepath.Join(target, "yarn.lock"), []byte(lock))
	raw := strings.Replace(string(fixture(t, "yarn/berry-basic", "all.json")), `"packages": [`,
		`"packages": [{"package": {"name": "mongodb", "version": "4.17.0", "ecosystem": "npm", "purl": "pkg:npm/mongodb@4.17.0"}},`, 1)
	yarnScanner(t, []byte(raw), 1, "")
	out := filepath.Join(t.TempDir(), "out")
	expect(t, 0, testEnv(), "run", "--target", target, "--out", out, "--remediation-facts", "--offline", "--no-cache", "--package-freshness")
	f := findings(t, out)
	p := yarnProject(t, f)
	for _, limit := range []string{"runtime lifecycle is not evaluated for Yarn projects yet",
		"database drivers are not inventoried for Yarn projects yet", "package freshness is not evaluated for Yarn projects yet"} {
		if slices.Contains(projectLimits(f, p), limit) {
			t.Errorf("limit %q remains", limit)
		}
	}
	if f.Runtimes == nil || !slices.ContainsFunc(f.Runtimes.Summary, func(r model.RuntimeRow) bool {
		return r.Project == "." && r.Ecosystem == "yarn" && r.Runtime == "node"
	}) {
		t.Fatalf("runtime rows %+v", f.Runtimes)
	}
	if f.Platform == nil || !slices.ContainsFunc(f.Platform.Drivers, func(d model.PlatformDriver) bool {
		return d.Ecosystem == "yarn" && d.Package == "mongodb" && d.Version == "4.17.0" && d.Scope == "prod" && d.Input == "yarn.lock"
	}) {
		t.Fatalf("drivers %+v", f.Platform)
	}
	if p.Maintenance == nil || strings.Contains(p.Maintenance.Notice, "not evaluated") || len(p.Maintenance.Runtime) == 0 {
		t.Fatalf("maintenance %+v", p.Maintenance)
	}
	replay := filepath.Join(t.TempDir(), "replay")
	expect(t, 0, testEnv(), "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay)
	if !bytes.Equal(get(t, filepath.Join(out, "findings.json")), get(t, filepath.Join(replay, "findings.json"))) {
		t.Fatal("replay changed findings.json")
	}
	if _, err := os.Stat(filepath.Join(out, "report.html")); err != nil {
		t.Fatal(err)
	}
}
