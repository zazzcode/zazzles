package cli

import (
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/testprogram"
)

const releaseAgeGeneric = "unsupported package-manager configuration; audit scope and read-only execution could not be verified"

// releaseAgeCase is one synthetic npm or pnpm root for the release-age gate and record.
type releaseAgeCase struct {
	name, tool, pnpmVersion string
	// project is the project directory inside the target; "" is the target itself.
	project string
	// files are written relative to the target; "../" reaches above it, "~/" the home
	// directory and "@/" the pnpm user configuration directory.
	files map[string]string
	env   map[string]string
	args  []string
	// noFacts runs without --remediation-facts.
	noFacts bool
	// fail is the expected reason prefix of a gate failure (exit 3).
	fail     string
	declared model.ReleaseAgeValue
	floor    int
}

func minutes(n int) *int { return &n }

func declaredAge(n int, source string) model.ReleaseAgeValue {
	return model.ReleaseAgeValue{Minutes: minutes(n), Source: source}
}

// releaseAgeEnv writes the fixture and returns the target, the stub log and the environment
// log of the child processes.
func releaseAgeEnv(t *testing.T, tc releaseAgeCase) (string, string, string, Env) {
	t.Helper()
	log := fakeTools(t)
	bin := t.TempDir()
	envLog := filepath.Join(t.TempDir(), "env")
	script := strings.Replace(string(get(t, "../testdata/fake-tools/tool.sh")), "#!/bin/sh\n",
		"#!/bin/sh\nprintf '%s\\n' \"${npm_config_min_release_age-unset} ${NPM_CONFIG_MIN_RELEASE_AGE-unset} ${pnpm_config_minimum_release_age-unset}\" >> \"$FAKE_ENV_LOG\"\n", 1)
	for _, tool := range []string{"npm", "pnpm"} {
		testprogram.Write(t, filepath.Join(bin, tool), []byte(script))
	}
	setenv(t, "PATH", bin)
	setenv(t, "FAKE_ENV_LOG", envLog)
	home, config := getenv(t, "HOME"), getenv(t, "XDG_CONFIG_HOME")
	container := t.TempDir()
	target := filepath.Join(container, "target")
	project := filepath.Join(target, tc.project)
	manifest, lock := nodeRecommendationLock(false)
	lockName, native := "package-lock.json", nodeRecommendationNative(false)
	if tc.tool == "pnpm" {
		lockName, lock, native = "pnpm-lock.yaml", pnpmRecommendationLock(false), nodeRecommendationNative(true)
		setenv(t, "FAKE_PNPM_VERSION", tc.pnpmVersion)
	}
	put(t, filepath.Join(project, "package.json"), []byte(manifest))
	put(t, filepath.Join(project, lockName), []byte(lock))
	for _, name := range []string{"all.json", "prod.json"} {
		put(t, filepath.Join(project, name), []byte(native))
	}
	for name, content := range tc.files {
		switch {
		case strings.HasPrefix(name, "~/"):
			put(t, filepath.Join(home, name[2:]), []byte(content))
		case strings.HasPrefix(name, "@/"):
			put(t, filepath.Join(config, "pnpm", name[2:]), []byte(content))
		default:
			put(t, filepath.Join(target, filepath.FromSlash(name)), []byte(content))
		}
	}
	for key, value := range tc.env {
		setenv(t, key, value)
	}
	env := testEnv()
	env.advisoryTransport = adviceTransport(noAdvisoryLookup)
	env.packageTransport = adviceTransport(agedRecommendationResponse(nil))
	return target, log, envLog, env
}

// agedRecommendationResponse answers the npm fixture's packuments with publication times: a
// year before the fixed run time, or the given time for name@version. A published entry for a
// version the fixture lacks adds that release without dependencies.
func agedRecommendationResponse(published map[string]time.Time) func(*http.Request) (*http.Response, error) {
	return func(req *http.Request) (*http.Response, error) {
		reply, err := npmRecommendationResponse(req)
		if err != nil {
			return reply, err
		}
		body, _ := io.ReadAll(reply.Body)
		var doc map[string]any
		if json.Unmarshal(body, &doc) != nil {
			return releaseReply(body)
		}
		versions := doc["versions"].(map[string]any)
		for key := range published {
			name, version, _ := strings.Cut(key, "@")
			if _, ok := versions[version]; name == doc["name"] && !ok {
				versions[version] = map[string]any{"name": name, "version": version, "dependencies": map[string]string{},
					"dist": map[string]string{"tarball": "https://registry.npmjs.org/" + name + "/-/" + name + "-" + version + ".tgz"}}
			}
		}
		times := map[string]string{}
		for version := range versions {
			when := fixedTime.AddDate(-1, 0, 0)
			if at, ok := published[doc["name"].(string)+"@"+version]; ok {
				when = at
			}
			times[version] = when.Format(time.RFC3339)
		}
		doc["time"] = times
		data, _ := json.Marshal(doc)
		return releaseReply(data)
	}
}

func releaseAgeRun(t *testing.T, tc releaseAgeCase, env Env, target, out string) cliResult {
	t.Helper()
	args := []string{"run", "--target", target, "--out", out, "--sources", "osv", "--usage-scan=off"}
	if !tc.noFacts {
		args = append(args, "--remediation-facts")
	}
	return invoke(ownEnv(t, env), append(args, tc.args...)...)
}

func companionCandidates(t *testing.T, out string) []facts.ProjectCandidates {
	t.Helper()
	var c copyCompanion
	if err := json.Unmarshal(get(t, filepath.Join(out, companionName)), &c); err != nil {
		t.Fatal(err)
	}
	return c.Candidates
}

// TestNPMReleaseAgeConfigAndPolicy is Audit 12 AC1, AC2 and AC7: supported release-age
// settings pass the read-only gate and reach the policy record; settings outside the
// repository, malformed values, the other manager's key and unsafe keys fail with exit 3.
func TestNPMReleaseAgeConfigAndPolicy(t *testing.T) {
	parallel(t)
	floor := 1440
	for _, tc := range []releaseAgeCase{
		// AC1
		{name: "npm .npmrc days", tool: "npm", files: map[string]string{".npmrc": "min-release-age=1\n"}, declared: declaredAge(1440, ".npmrc"), floor: floor},
		{name: "pnpm workspace minutes", tool: "pnpm", pnpmVersion: "11.25.0", files: map[string]string{"pnpm-workspace.yaml": "minimumReleaseAge: 60\n"},
			declared: declaredAge(60, "pnpm-workspace.yaml"), floor: floor},
		{name: "pnpm 10 .npmrc minutes", tool: "pnpm", pnpmVersion: "10.20.0", files: map[string]string{".npmrc": "minimum-release-age=60\n"},
			declared: declaredAge(60, ".npmrc"), floor: floor},
		{name: "npm declaration above the floor", tool: "npm", files: map[string]string{".npmrc": "min-release-age=\"2\"\n//registry.npmjs.org/:_authToken=zz-age-secret-token\n"},
			declared: declaredAge(2880, ".npmrc"), floor: floor},
		// AC7
		{name: "pnpm 11 default", tool: "pnpm", pnpmVersion: "11.25.0", declared: declaredAge(1440, "pnpm-11-default"), floor: floor},
		// AC2: located settings
		{name: "npm ancestor inside the target", tool: "npm", project: "app", files: map[string]string{".npmrc": "min-release-age=2\n"},
			declared: declaredAge(2880, ".npmrc"), floor: floor},
		{name: "pnpm ancestor workspace inside the target", tool: "pnpm", pnpmVersion: "11.25.0", project: "app",
			files: map[string]string{"pnpm-workspace.yaml": "minimumReleaseAge: 90\n"}, declared: declaredAge(90, "pnpm-workspace.yaml"), floor: floor},
		{name: "nearest workspace wins", tool: "pnpm", pnpmVersion: "11.25.0", project: "app",
			files:    map[string]string{"pnpm-workspace.yaml": "minimumReleaseAge: 90\n", "app/pnpm-workspace.yaml": "minimumReleaseAge: 4320\n"},
			declared: declaredAge(4320, "pnpm-workspace.yaml"), floor: floor},
		// Review of PR 101: CR line ends, a comment naming the key, key case, sub-minute values.
		{name: "CR .npmrc with a valid value", tool: "npm", files: map[string]string{".npmrc": "registry=https://registry.npmjs.org/\rmin-release-age=30\r"},
			declared: declaredAge(43200, ".npmrc"), floor: floor},
		{name: "comment names the key", tool: "pnpm", pnpmVersion: "11.25.0", files: map[string]string{"pnpm-workspace.yaml": "packages: # see minimumReleaseAge\n  - '.'\n"},
			declared: declaredAge(1440, "pnpm-11-default"), floor: floor},
		{name: "sub-minute value", tool: "npm", files: map[string]string{".npmrc": "min-release-age=0.0001\n"}, declared: declaredAge(1, ".npmrc"), floor: floor},
		{name: "explicit zero", tool: "npm", files: map[string]string{".npmrc": "min-release-age=0\n"},
			declared: model.ReleaseAgeValue{State: "disabled", Source: ".npmrc"}, floor: floor},
		{name: "floor off", tool: "npm", args: []string{"--min-release-age=0"}, declared: model.ReleaseAgeValue{State: "none"}},
		{name: "environment is not read", tool: "npm", env: map[string]string{"npm_config_min_release_age": "5", "NPM_CONFIG_MIN_RELEASE_AGE": "5",
			"pnpm_config_minimum_release_age": "60"}, declared: model.ReleaseAgeValue{State: "none"}, floor: floor},
		{name: "no candidate evaluation", tool: "npm", noFacts: true, files: map[string]string{".npmrc": "min-release-age=1\n"}, declared: declaredAge(1440, ".npmrc")},
		// AC2: outside the repository
		{name: "npm .npmrc above the target", tool: "npm", files: map[string]string{"../.npmrc": "min-release-age=1\n"}, fail: "release_age_scope_unsupported"},
		{name: "npm user .npmrc", tool: "npm", files: map[string]string{"~/.npmrc": "min-release-age=1\n"}, fail: "release_age_scope_unsupported"},
		{name: "pnpm user .npmrc", tool: "pnpm", pnpmVersion: "11.25.0", files: map[string]string{"~/.npmrc": "minimum-release-age=60\n"}, fail: "release_age_scope_unsupported"},
		{name: "pnpm user rc", tool: "pnpm", pnpmVersion: "11.25.0", files: map[string]string{"@/rc": "minimum-release-age=60\n"}, fail: "release_age_scope_unsupported"},
		{name: "pnpm user config .npmrc", tool: "pnpm", pnpmVersion: "11.25.0", files: map[string]string{"@/.npmrc": "minimum-release-age=60\n"}, fail: "release_age_scope_unsupported"},
		{name: "pnpm user config.yaml", tool: "pnpm", pnpmVersion: "11.25.0", files: map[string]string{"@/config.yaml": "minimumReleaseAge: 60\n"}, fail: "release_age_scope_unsupported"},
		// AC2: malformed and out-of-range values
		{name: "abc", tool: "npm", files: map[string]string{".npmrc": "min-release-age=abc\n"}, fail: releaseAgeGeneric},
		{name: "1e3", tool: "npm", files: map[string]string{".npmrc": "min-release-age=1e3\n"}, fail: releaseAgeGeneric},
		{name: "NaN", tool: "npm", files: map[string]string{".npmrc": "min-release-age=NaN\n"}, fail: releaseAgeGeneric},
		{name: "Inf", tool: "npm", files: map[string]string{".npmrc": "min-release-age=Inf\n"}, fail: releaseAgeGeneric},
		{name: "-1", tool: "npm", files: map[string]string{".npmrc": "min-release-age=-1\n"}, fail: releaseAgeGeneric},
		{name: "1.", tool: "npm", files: map[string]string{".npmrc": "min-release-age=1.\n"}, fail: releaseAgeGeneric},
		{name: "3651 days", tool: "npm", files: map[string]string{".npmrc": "min-release-age=3651\n"}, fail: releaseAgeGeneric},
		{name: "5256001 minutes", tool: "pnpm", pnpmVersion: "11.25.0", files: map[string]string{"pnpm-workspace.yaml": "minimumReleaseAge: 5256001\n"}, fail: releaseAgeGeneric},
		// AC2: the other manager's key and unrelated unsafe keys
		{name: "pnpm key in an npm project", tool: "npm", files: map[string]string{".npmrc": "minimum-release-age=60\n"}, fail: releaseAgeGeneric},
		{name: "npm key in a pnpm project", tool: "pnpm", pnpmVersion: "10.20.0", files: map[string]string{".npmrc": "min-release-age=1\n"}, fail: releaseAgeGeneric},
		{name: "CR hides an unknown key", tool: "npm", files: map[string]string{".npmrc": "registry=https://registry.npmjs.org/\rmin-release-age=30\rbefore=2020-01-01\n"}, fail: releaseAgeGeneric},
		{name: "CR workspace out of range", tool: "pnpm", pnpmVersion: "11.25.0", files: map[string]string{"pnpm-workspace.yaml": "packages:\r  - '.'\rminimumReleaseAge: 99999999\r"}, fail: releaseAgeGeneric},
		{name: "key in another case", tool: "npm", files: map[string]string{".npmrc": "MIN-RELEASE-AGE=3\n"}, fail: releaseAgeGeneric},
		{name: "unrelated unsafe key", tool: "npm", files: map[string]string{".npmrc": "min-release-age=1\nscript-shell=/bin/zz\n"}, fail: releaseAgeGeneric},
	} {
		t.Run(tc.name, func(t *testing.T) {
			target, log, envLog, env := releaseAgeEnv(t, tc)
			out := filepath.Join(t.TempDir(), "out")
			result := releaseAgeRun(t, tc, env, target, out)
			f := findings(t, out)
			// A pnpm-workspace.yaml at the target root is discovered as a root project too; it has
			// no lockfile in these fixtures, which makes the run's exit 3.
			if _, ok := tc.files["pnpm-workspace.yaml"]; ok && tc.project != "" {
				if len(f.Projects) == 2 && f.Projects[0].Dir == "." && f.Projects[0].Status == "no_lockfile" && result.code == 3 {
					f.Projects, result.code = f.Projects[1:], 0
				}
			}
			if len(f.Projects) != 1 {
				t.Fatalf("projects: %+v", f.Projects)
			}
			p := f.Projects[0]
			if tc.fail != "" {
				if result.code != 3 || p.Status != "failed" || !strings.HasPrefix(p.Reason, tc.fail) || p.ReleaseAgePolicy != nil {
					t.Fatalf("exit %d, status %s, reason %q, policy %+v", result.code, p.Status, p.Reason, p.ReleaseAgePolicy)
				}
				if data, _ := os.ReadFile(log); strings.Contains(string(data), "audit --json") {
					t.Fatalf("a native audit ran past the gate:\n%s", data)
				}
				return
			}
			if result.code != 0 || p.Status != "audited" {
				t.Fatalf("exit %d, status %s %q: %s", result.code, p.Status, p.Reason, result.stderr)
			}
			scopes := []string{"audit --json --include=dev", "audit --json --omit=dev"}
			if tc.tool == "pnpm" {
				scopes = []string{"audit --json\t", "audit --json --prod"}
			}
			logged := string(get(t, log))
			for _, scope := range scopes {
				if !strings.Contains(logged, scope) {
					t.Fatalf("native scope %q did not run:\n%s", scope, logged)
				}
			}
			for _, line := range strings.Split(strings.TrimSpace(string(get(t, envLog))), "\n") {
				if line != "unset unset unset" {
					t.Fatalf("a release-age variable reached the child: %q", line)
				}
			}
			// No raw configuration text or credential reaches any output.
			forbidden := []string{"zz-age-secret-token", "_authToken"}
			for _, content := range tc.files {
				for _, line := range strings.Split(strings.TrimSpace(content), "\n") {
					forbidden = append(forbidden, line)
				}
			}
			err := filepath.WalkDir(out, func(name string, entry fs.DirEntry, err error) error {
				if err != nil || entry.IsDir() {
					return err
				}
				data := get(t, name)
				for _, raw := range forbidden {
					// The run record names the floor flag, --min-release-age=…, which is not config text.
					if strings.Count(string(data), raw) > strings.Count(string(data), "--"+raw) {
						t.Errorf("%s holds %q", name, raw)
					}
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			policy := p.ReleaseAgePolicy
			if policy == nil || !reflect.DeepEqual(policy.Declared, tc.declared) {
				t.Fatalf("declared %+v, want %+v", policy, tc.declared)
			}
			if tc.noFacts {
				if policy.FloorMinutes != nil || policy.Effective != (model.ReleaseAgeValue{State: "not_applied"}) {
					t.Fatalf("without candidate evaluation: %+v", policy)
				}
				return
			}
			var manager *releaseAgeDeclaration
			if d := tc.declared; d.Minutes != nil {
				manager = &releaseAgeDeclaration{Minutes: *d.Minutes, Source: d.Source}
			} else if d.State == "disabled" {
				manager = &releaseAgeDeclaration{Source: d.Source}
			}
			want := effectiveReleaseAge(manager, tc.floor)
			if policy.FloorMinutes == nil || *policy.FloorMinutes != tc.floor || policy.Effective.State != "" ||
				policy.Effective.Minutes == nil || *policy.Effective.Minutes != want.Minutes || policy.Effective.Source != want.Source {
				t.Fatalf("effective %+v floor %v, want %+v", policy.Effective, policy.FloorMinutes, want)
			}
			candidates := companionCandidates(t, out)
			if len(candidates) != 1 {
				t.Fatalf("candidates: %d", len(candidates))
			}
			got := candidates[0].ReleaseAge
			if want.Minutes == 0 && got != nil || want.Minutes > 0 && (got == nil || got.Minutes != want.Minutes || got.Source != want.Source) {
				t.Fatalf("candidates[].release_age %+v, want %+v", got, want)
			}
		})
	}
}

// TestPNPMVersionedReleaseAgeExclusion checks the saved declaration and the release
// evaluator used by Audit 14 AC6.
func TestPNPMVersionedReleaseAgeExclusion(t *testing.T) {
	parallel(t)
	exclusion := recommendationDirect + "@1.1.0||1.2.0"
	tc := releaseAgeCase{
		tool: "pnpm", pnpmVersion: "11.25.0",
		files: map[string]string{
			"pnpm-workspace.yaml": "minimumReleaseAge: 4320\nminimumReleaseAgeExclude:\n  - '" +
				recommendationDirect + "@1.1.0 || 1.2.0'\n",
		},
		args: []string{"--min-release-age=24h", "--no-cache"},
	}
	target, _, _, env := releaseAgeEnv(t, tc)
	aboveFloor := fixedTime.Add(-36 * time.Hour)
	belowFloor := fixedTime.Add(-12 * time.Hour)
	env.packageTransport = adviceTransport(agedRecommendationResponse(map[string]time.Time{
		recommendationDirect + "@1.1.0": aboveFloor,
		recommendationDirect + "@1.2.0": belowFloor,
		recommendationDirect + "@1.3.0": aboveFloor,
	}))
	out := filepath.Join(t.TempDir(), "out")
	if result := releaseAgeRun(t, tc, env, target, out); result.code != 0 {
		t.Fatalf("exit %d: %s", result.code, result.stderr)
	}

	m := runManifest(t, out)
	ref := m.Projects[0].CopyDeclarations
	if ref == nil {
		t.Fatal("the run manifest did not record copy declarations")
	}
	declarations, valid := loadCopyDeclarations(get(t, filepath.Join(out, filepath.FromSlash(ref.Path))))
	if age := declarations.ReleaseAge; !valid || age == nil || !reflect.DeepEqual(age.Exclude, []string{exclusion}) {
		t.Fatalf("persisted version exclusions: %+v", age)
	}
	policy := findings(t, out).Projects[0].ReleaseAgePolicy
	if policy == nil || policy.Effective.Minutes == nil || *policy.Effective.Minutes != 4320 ||
		policy.FloorMinutes == nil || *policy.FloorMinutes != 1440 {
		t.Fatalf("release-age policy: %+v", policy)
	}

	offline := testEnv()
	offline.packageTransport, offline.advisoryTransport = failingTransport(t), failingTransport(t)
	for _, check := range []struct {
		name, version, result, reason string
	}{
		{"excluded and older than the floor", "1.1.0", "clears", ""},
		{"excluded and younger than the floor", "1.2.0", "rejected", "release_too_new"},
		{"same age as an excluded version without its exclusion", "1.3.0", "rejected", "release_too_new"},
	} {
		t.Run(check.name, func(t *testing.T) {
			query := expect(t, 0, offline, "query", "release", recommendationDirect, check.version, "--bundle", out)
			for _, line := range strings.Split(strings.TrimSpace(query.stdout), "\n") {
				var got struct{ Package, Result, Reason string }
				if err := json.Unmarshal([]byte(line), &got); err != nil {
					t.Fatal(err)
				}
				if got.Package == recommendationDirect && got.Result == check.result && got.Reason == check.reason {
					return
				}
			}
			t.Fatalf("expected result %q and reason %q for %s, got %s", check.result, check.reason, check.version, query.stdout)
		})
	}
}
