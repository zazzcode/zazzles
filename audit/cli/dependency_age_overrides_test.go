package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// ageRelease is a registry release: its dependencies and whether it is "young", has no publish
// time ("none") or is a year old ("").
type ageRelease struct {
	deps map[string]string
	age  string
}

type ageReleases map[string]map[string]ageRelease

// ageProject is an npm project whose locked packages sit side by side, with one advisory.
type ageProject struct {
	overrides map[string]any
	root      map[string]string
	locked    map[string]map[string]string // "name@version" to its dependencies
	affected  [2]string                    // package and affected range
}

// run audits the project against the releases and returns the output directory.
func (p ageProject) run(t *testing.T, releases ageReleases) string {
	t.Helper()
	dir := t.TempDir()
	target, out := filepath.Join(dir, "target"), filepath.Join(dir, "out")
	manifest := map[string]any{"name": "zz-app", "version": "1.0.0", "dependencies": p.root}
	if p.overrides != nil {
		manifest["overrides"] = p.overrides
	}
	tarball := func(name, version string) string {
		return "https://registry.npmjs.org/" + name + "/-/" + name + "-" + version + ".tgz"
	}
	packages := map[string]any{"": manifest}
	for key, deps := range p.locked {
		name, version, _ := strings.Cut(key, "@")
		packages["node_modules/"+name] = map[string]any{"version": version, "resolved": tarball(name, version), "dependencies": deps}
	}
	name := p.affected[0]
	native := map[string]any{"auditReportVersion": 2, "metadata": map[string]any{"vulnerabilities": map[string]int{"high": 1, "total": 1}},
		"vulnerabilities": map[string]any{name: map[string]any{"name": name, "isDirect": p.root[name] != "", "severity": "high",
			"range": p.affected[1], "nodes": []string{"node_modules/" + name}, "fixAvailable": true,
			"via": []any{map[string]any{"source": 101, "name": name, "title": "Invented", "severity": "high", "range": p.affected[1]}}}}}
	input := filepath.Join(dir, "audit.json")
	for file, value := range map[string]any{filepath.Join(target, "package.json"): manifest, input: native,
		filepath.Join(target, "package-lock.json"): map[string]any{"name": "zz-app", "lockfileVersion": 3, "packages": packages}} {
		data, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		put(t, file, data)
	}
	env := testEnv()
	env.advisoryTransport = adviceTransport(noAdvisoryLookup)
	env.packageTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
		name := strings.TrimPrefix(req.URL.Path, "/")
		versions, times := map[string]any{}, map[string]string{}
		for version, release := range releases[name] {
			versions[version] = map[string]any{"name": name, "version": version, "dependencies": release.deps,
				"dist": map[string]string{"tarball": tarball(name, version)}}
			switch release.age {
			case "young":
				times[version] = fixedTime.Add(-2 * time.Hour).Format(time.RFC3339)
			case "":
				times[version] = fixedTime.AddDate(-1, 0, 0).Format(time.RFC3339)
			}
		}
		data, _ := json.Marshal(map[string]any{"name": name, "versions": versions, "time": times})
		return releaseReply(data)
	})
	expect(t, 0, env, "ingest", "--target", target, "--out", out, "--sources", "osv", "--remediation-facts", "--min-release-age=24h",
		"--npm-all", input, "--npm-prod", input)
	return out
}

// planned lists the plan's actions and the steps of what it leaves.
func planned(t *testing.T, out string) []string {
	t.Helper()
	var lines []string
	plan := readRecommendationCompanion(t, out).Candidates[0].Plan
	for _, a := range plan.Actions {
		if a.Action == "runtime-upgrade" {
			continue // The baseline of the test's runtime, not of the project.
		}
		lines = append(lines, strings.TrimSpace(fmt.Sprintf("%s %s %s %s", a.Action, a.Package, a.Target, strings.Join(a.UndatedDependencies, ","))))
	}
	for _, copy := range plan.Remaining {
		for _, step := range copy.NextSteps {
			lines = append(lines, fmt.Sprintf("left %s %s %s", step.Action, step.Package, step.Target))
		}
	}
	return lines
}

// A project with any root override gets the recommendations it got before new packages were
// checked for their age, and the run conditions say in one line that they were not checked. The
// wanted plans are those of the evaluator without the check.
func TestDependencyAgeOverrides(t *testing.T) {
	parallel(t)
	fakeTools(t)
	type deps = map[string]string
	pinned := ageProject{root: deps{"zz-run": "^1.0.0"}, locked: map[string]map[string]string{"zz-run@1.0.0": {"zz-pin": "^1.0.0"}, "zz-pin@1.2.0": nil},
		affected: [2]string{"zz-run", "<2.0.0"}}
	below := func(age string) ageReleases {
		return ageReleases{"zz-run": {"1.0.0": {deps: deps{"zz-pin": "^1.0.0"}}, "2.0.0": {deps: deps{"zz-pin": "^2.0.0"}}},
			"zz-pin": {"1.2.0": {}, "1.3.0": {}, "2.0.0": {deps: deps{"zz-deep": "^1.0.0"}}}, "zz-deep": {"1.0.0": {age: age}}}
	}
	unlocked := func(age string) ageReleases {
		return ageReleases{"zz-run": {"1.0.0": {}, "2.0.0": {deps: deps{"zz-new": "^1.2.0"}}}, "zz-new": {"1.0.0": {}, "1.2.0": {age: age}}}
	}
	child := ageProject{root: deps{"zz-run": "^1.0.0"}, locked: map[string]map[string]string{"zz-run@1.0.0": {"zz-kid": "^1.0.0"}, "zz-kid@1.0.0": nil},
		affected: [2]string{"zz-kid", "<1.0.1"}}
	refresh := func(age string) ageReleases {
		return ageReleases{"zz-run": {"1.0.0": {deps: deps{"zz-kid": "^1.0.0"}}},
			"zz-kid": {"1.0.0": {}, "1.0.1": {deps: deps{"zz-new": "^1.0.0"}}, "2.0.0": {}}, "zz-new": {"1.0.0": {age: age}}}
	}
	upgrade := []string{"direct-upgrade zz-run 2.0.0"}
	for _, tc := range []struct {
		name      string
		project   ageProject
		overrides map[string]any
		releases  func(string) ageReleases
		want      []string
	}{
		{"none", pinned, nil, below, []string{"left upgrade-blocked zz-run 2.0.0"}},
		{"keeps the locked copy", pinned, map[string]any{"zz-pin": "1.2.0"}, below, upgrade},
		{"does not match the lock", pinned, map[string]any{"zz-pin": "1.3.0"}, below, upgrade},
		{"limited to a range", pinned, map[string]any{"zz-pin@^2": "1.2.0"}, below, upgrade},
		{"under a parent", pinned, map[string]any{"zz-run": deps{"zz-pin": "1.2.0"}}, below, upgrade},
		{"another package", pinned, map[string]any{"zz-other": "1.0.0"}, below, upgrade},
		{"package not in the lock", pinned, map[string]any{"zz-new": "1.0.0"}, unlocked, upgrade},
		{"on the affected package", child, map[string]any{"zz-kid": "^1.0.0"}, refresh, []string{"child-refresh zz-kid 1.0.1"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, age := range []string{"young", "none", ""} {
				project := tc.project
				project.overrides = tc.overrides
				out := project.run(t, tc.releases(age))
				if tc.overrides == nil && age != "young" {
					continue
				}
				got := planned(t, out)
				if !slices.Equal(got, tc.want) {
					t.Fatalf("age %q: %q, want %q", age, got, tc.want)
				}
				wantNewUnchecked(t, out, tc.overrides != nil)
				for _, name := range []string{"digest.md", "summary.md", "report.html"} {
					want := 0
					if tc.overrides != nil && name != "report.html" { // It is about the new packages of a change.
						want = 1
					}
					if n := bytes.Count(get(t, filepath.Join(out, name)), []byte(model.NewPackagesUnchecked)); n != want {
						t.Errorf("%s says %d times that new packages were not checked, want %d", name, n, want)
					}
				}
			}
		})
	}
}

func wantNewUnchecked(t *testing.T, out string, want bool) {
	t.Helper()
	age := readRecommendationCompanion(t, out).Candidates[0].ReleaseAge
	if age == nil || age.NewUnchecked != want {
		t.Fatalf("release age %+v, want new packages unchecked %v", age, want)
	}
}

// Every form of a root override in pnpm and Yarn turns the check off too.
func TestDependencyAgeOverrideForms(t *testing.T) {
	parallel(t)
	fakeTools(t)
	for name, edit := range map[string]struct{ manifest, workspace string }{
		"none": {}, "empty": {manifest: `"pnpm":{"overrides":{}},`},
		"package.json":             {manifest: `"pnpm":{"overrides":{"zz-other":"1.0.0"}},`},
		"pnpm-workspace.yaml":      {workspace: "overrides:\n  zz-other: 1.0.0\n"},
		"under a parent":           {workspace: "overrides:\n  zz-parent>zz-other: 1.0.0\n"},
		"a form Audit cannot read": {workspace: "overrides: [zz-other]\n"},
	} {
		t.Run("pnpm "+name, func(t *testing.T) {
			dir := t.TempDir()
			target, out, input := filepath.Join(dir, "target"), filepath.Join(dir, "out"), filepath.Join(dir, "audit.json")
			manifest, _ := nodeRecommendationLock(false)
			put(t, filepath.Join(target, "package.json"), []byte(strings.Replace(manifest, "{", "{"+edit.manifest, 1)))
			put(t, filepath.Join(target, "pnpm-lock.yaml"), []byte(pnpmRecommendationLock(false)))
			if edit.workspace != "" {
				put(t, filepath.Join(target, "pnpm-workspace.yaml"), []byte(edit.workspace))
			}
			put(t, input, []byte(nodeRecommendationNative(true)))
			env := testEnv()
			env.advisoryTransport, env.packageTransport = adviceTransport(noAdvisoryLookup), adviceTransport(npmRecommendationResponse)
			expect(t, 0, env, "ingest", "--target", target, "--out", out, "--sources", "osv", "--remediation-facts", "--pnpm-all", input, "--pnpm-prod", input)
			wantNewUnchecked(t, out, name != "none" && name != "empty")
			if name == "none" {
				// A bundle saved without candidates did not read pnpm's overrides.
				earlier := filepath.Join(dir, "earlier")
				expect(t, 0, env, "ingest", "--target", target, "--out", earlier, "--sources", "osv", "--pnpm-all", input, "--pnpm-prod", input)
				expect(t, 0, env, "enrich", "--out", earlier, "--sources", "osv", "--remediation-facts")
				wantNewUnchecked(t, earlier, true)
			}
		})
	}
	for name, resolutions := range map[string]string{"none": "", "one": `"resolutions": {"ms": "2.1.2"},`, "under a parent": `"resolutions": {"debug/ms": "2.1.2"},`} {
		t.Run("Yarn "+name, func(t *testing.T) {
			target := cloneFixture(t, t.TempDir(), "yarn/v1-basic")
			editText(t, filepath.Join(target, "package.json"), `"private": true,`, `"private": true, `+resolutions)
			out, _ := yarnCandidateRun(t, target, "v1-basic", "--min-release-age=24h")
			wantNewUnchecked(t, out, resolutions != "")
		})
	}
}
