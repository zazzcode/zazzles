package intake

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// yarnFixtures is the Audit module's Yarn fixtures, written by real Yarn.
var yarnFixtures = filepath.Join("..", "..", "..", "audit", "testdata", "yarn")

// yarnProjects puts the Yarn fixtures beside an npm project with one affected package: v1 and
// Berry, each alone and with workspace members (the v1 member lockfile left out).
var yarnProjects = map[string]string{
	"v1": "v1-basic", "berry": "berry-basic", "v1-workspaces": "v1-workspaces", "berry-workspaces": "berry-workspaces",
}

// yarnRequest commits the Yarn fixtures named by projects (directory to fixture) and an npm
// project, npm-app, into a fresh repository and captures it with Audit offline and the
// comparison context, as the Agent does. A fake OSV-Scanner answers each yarn.lock with its
// fixture's saved output.
func yarnRequest(t *testing.T, projects map[string]string, extra ...string) (string, Request) {
	t.Helper()
	repo, request, _ := yarnRequestWith(t, projects, nil, extra...)
	return repo, request
}

// yarnInline is a Yarn project written by the test: its files, and the exit and output the fake
// OSV-Scanner answers its yarn.lock with.
type yarnInline struct {
	files  map[string]string
	exit   int
	output string
}

// yarnRequestWith is yarnRequest with projects written inline beside the fixtures. It also
// returns a function that captures the same commit again with more arguments, such as a scope.
func yarnRequestWith(t *testing.T, projects map[string]string, inline map[string]yarnInline, extra ...string) (string, Request, func(out string, more ...string) Bundle) {
	t.Helper()
	base := t.TempDir()
	repo := filepath.Join(base, "fixture")
	responses := filepath.Join(base, "osv")
	for _, dir := range []string{repo, responses} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	for dir, name := range projects {
		copyYarnFixture(t, filepath.Join(yarnFixtures, name), filepath.Join(repo, dir))
		for _, file := range []string{"yarn.lock", "all.json"} {
			data := fixtureFile(t, filepath.Join(yarnFixtures, name, file))
			if err := os.WriteFile(filepath.Join(responses, dir+"."+strings.TrimPrefix(path.Ext(file), ".")), data, 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
	for dir, p := range inline {
		for name, body := range p.files {
			writeFixture(t, filepath.Join(repo, dir, name), body)
		}
		writeFixture(t, filepath.Join(responses, dir+".lock"), p.files["yarn.lock"])
		writeFixture(t, filepath.Join(responses, dir+".json"), p.output)
		writeFixture(t, filepath.Join(responses, dir+".exit"), fmt.Sprint(p.exit))
	}
	const npmManifest = `{"name":"npm-app","version":"1.0.0","dependencies":{"fixture-leaf":"1.0.0"}}`
	npmFiles := map[string]string{
		"package.json": npmManifest,
		"package-lock.json": `{"name":"npm-app","lockfileVersion":3,"packages":{"":` + npmManifest + `,` +
			`"node_modules/fixture-leaf":{"name":"fixture-leaf","version":"1.0.0","resolved":"https://registry.npmjs.org/fixture-leaf/-/fixture-leaf-1.0.0.tgz"}}}`,
	}
	for name, body := range npmFiles {
		writeFixture(t, filepath.Join(repo, "npm-app", name), body)
	}
	fixtureGit(t, repo, "init", "-q")
	fixtureGit(t, repo, "add", ".")
	fixtureGit(t, repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false", "commit", "-qm", "yarn")
	revision := fixtureGit(t, repo, "rev-parse", "HEAD")
	tree, inventory, err := Inventory(repo, revision)
	if err != nil {
		t.Fatal(err)
	}
	report := `{"auditReportVersion":2,"vulnerabilities":{"fixture-leaf":{"name":"fixture-leaf","isDirect":true,"severity":"high","range":"<1.1.0","nodes":["node_modules/fixture-leaf"],"fixAvailable":true,"via":[{"source":101,"name":"fixture-leaf","title":"Synthetic test advisory","url":"https://github.com/advisories/GHSA-2345-2345-2345","severity":"high","range":"<1.1.0"}]}},"metadata":{"vulnerabilities":{"high":1,"total":1}}}`
	fakeNPM(t, report, 1, "")
	fakeYarnScanner(t, responses)
	roots := append(slices.Collect(maps.Keys(projects)), "npm-app")
	roots = append(roots, slices.Collect(maps.Keys(inline))...)
	slices.Sort(roots)
	declaration, err := json.Marshal(map[string]any{
		"schema": comparisonContextSchema, "kind": "declaration", "lineage": "yarn", "baseline_revision": revision,
		"project_roots": roots, "resolver": map[string]string{"executable": "osv-scanner", "version": "2.7.1"},
		"runtime":         []map[string]string{{"runtime": "node 24", "platform": "linux-x64"}},
		"evidence_origin": map[string]string{"class": "saved_outputs"},
	})
	if err != nil {
		t.Fatal(err)
	}
	context := filepath.Join(base, "context.json")
	writeFixture(t, context, string(declaration))
	capture := func(out string, more ...string) Bundle {
		args := append([]string{"--no-input", "--comparison-context", context}, extra...)
		return auditCapture(t, repo, filepath.Join(base, out), 0, append(args, more...)...)
	}
	all := capture("saved")
	prod := all
	prod.Scope = "production"
	return repo, Request{Revision: revision, Tree: tree, Projects: inventory, Bundles: []Bundle{all, prod}}, capture
}

// copyYarnFixture copies a fixture's manifests, lockfile and settings, without its captured
// output and without a member's own lockfile, which the intake refuses.
func copyYarnFixture(t *testing.T, source, target string) {
	t.Helper()
	err := filepath.WalkDir(source, func(file string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		rel, err := filepath.Rel(source, file)
		if err != nil {
			return err
		}
		switch name := filepath.Base(rel); {
		case name == "all.json" || name == "expected.json" || strings.HasPrefix(name, "yarn-metadata-"):
			return nil
		case name == "yarn.lock" && rel != "yarn.lock":
			return nil
		}
		writeFixture(t, filepath.Join(target, rel), string(fixtureFile(t, file)))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func writeFixture(t *testing.T, file, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
}

// fakeYarnScanner adds to the fake npm's PATH an OSV-Scanner 2.7.1 that scans only a yarn.lock
// and answers it with the saved output whose lockfile has the same bytes, in responses as
// <name>.lock and <name>.json, exiting 1 or with the code in <name>.exit.
func fakeYarnScanner(t *testing.T, responses string) {
	t.Helper()
	script := fmt.Sprintf(`#!/bin/sh
case "$*" in
  '--version') printf 'osv-scanner version: 2.7.1\n' ;;
  'scan source --help') printf -- '--lockfile --format --no-resolve --all-packages\n' ;;
  'scan source --lockfile '*'/yarn.lock --format json --no-resolve --all-packages')
    for lock in %q/*.lock; do
      if [ "$(/bin/cat "$lock")" = "$(/bin/cat "$4")" ]; then
        /bin/cat "${lock%%.lock}.json"
        if [ -f "${lock%%.lock}.exit" ]; then exit "$(/bin/cat "${lock%%.lock}.exit")"; fi
        exit 1
      fi
    done
    exit 97 ;;
  *) exit 98 ;;
esac
`, responses)
	if err := os.WriteFile(filepath.Join(os.Getenv("PATH"), "osv-scanner"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
}

func coverageOf(t *testing.T, r Result, id, scope string) Coverage {
	t.Helper()
	i := slices.IndexFunc(r.Coverage, func(c Coverage) bool { return c.ProjectID == id && c.Scope == scope })
	if i < 0 {
		t.Fatalf("no %s coverage for %s: %+v", scope, id, r.Coverage)
	}
	return r.Coverage[i]
}

// A v1 member's file: selector is matched after Yarn 1 rewrites it from the member's directory:
// a member's file:../shared binds the key file:packages/shared, while a member's file:./libs/x
// is refused when only the root's file:./libs/x key exists, also for a member with no package
// name (Audit 23 D-3).
func TestYarnV1LocalSelectors(t *testing.T) {
	lock := []byte("# yarn lockfile v1\n\n\n\"zz-shared@file:packages/shared\":\n  version \"1.0.0\"\n\n\"zz-x@file:./libs/x\":\n  version \"1.0.0\"\n")
	root := `{"name":"zz-root","private":true,"workspaces":["packages/a"],"dependencies":{"zz-x":"file:./libs/x"}}`
	for _, tc := range []struct{ name, member, want string }{
		{"parent path", `{"name":"zz-a","dependencies":{"zz-shared":"file:../shared"}}`, ""},
		{"root's key of the same text", `{"name":"zz-a","dependencies":{"zz-x":"file:./libs/x"}}`, `workspace "packages/a" dependencies selector for "zz-x" is missing or differs`},
		{"unnamed member", `{"dependencies":{"zz-x":"file:./libs/x"}}`, `workspace "packages/a" dependencies selector for "zz-x" is missing or differs`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := verifyLockedSelectors("yarn", lock, map[string][]byte{".": []byte(root), "packages/a": []byte(tc.member)})
			if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
				t.Fatalf("got %v, want %q", err, tc.want)
			}
		})
	}
}

// AC21: the intake binds a v1 and a Berry project, alone and with members, from a saved bundle:
// its inventory names the ecosystem yarn and the members, coverage qualifies with no unsupported
// reason for the ecosystem, the committed inputs (.yarnrc.yml among them) match the capture,
// selectors reconcile and the locked versions come from internal/yarnlock. bun.lock, Bun's
// binary bun.lockb and competing lockfiles are still refused, each named.
func TestIntakeYarn(t *testing.T) {
	repo, request := yarnRequest(t, yarnProjects)
	members := map[string][]string{
		"yarn:v1": {"."}, "yarn:berry": {"."}, "npm:npm-app": {"."},
		"yarn:v1-workspaces":    {".", "packages/a", "packages/b"},
		"yarn:berry-workspaces": {".", "packages/a", "packages/a/sub", "packages/b"},
	}
	if len(request.Projects) != len(members) {
		t.Fatalf("inventory %+v", request.Projects)
	}
	for _, p := range request.Projects {
		want, ok := members[p.ID]
		if !ok || !slices.Equal(p.Members, want) || strings.HasPrefix(p.ID, "yarn:") != (p.Ecosystem == "yarn") {
			t.Errorf("inventory entry %+v, want members %v", p, want)
		}
	}
	got, err := Inspect(request)
	if err != nil || !got.Qualified {
		t.Fatalf("qualified=%t reasons=%v error=%v", got.Qualified, got.Reasons, err)
	}
	for id := range members {
		for _, scope := range []string{"all", "production"} {
			c := coverageOf(t, got, id, scope)
			if !c.Qualified || len(c.Reasons) != 0 {
				t.Errorf("%s %s: reasons %v", scope, id, c.Reasons)
			}
			if strings.HasPrefix(id, "yarn:") && (c.DetectorVersion != "2.7.1" || c.LockSHA256 == "" || c.AssociationCount == nil && scope == "all") {
				t.Errorf("%s %s: coverage %+v", scope, id, c)
			}
		}
	}
	if err := Bind(repo, request, request.Revision); err != nil {
		t.Fatalf("Bind: %v", err)
	}
	locked, err := BoundVersions(repo, request, request.Revision)
	if err != nil {
		t.Fatal(err)
	}
	versions := locked.Versions
	for _, id := range []string{"yarn:v1", "yarn:berry"} {
		// The alias my-ms locks ms@2.0.0 under its real name.
		if v := versions[id]; !slices.Equal(v["ms"], []string{"2.0.0", "2.1.2"}) || !slices.Equal(v["minimist"], []string{"0.0.8", "1.2.5"}) || v["my-ms"] != nil {
			t.Errorf("%s versions %v", id, v)
		}
	}
	if !locked.Unread["yarn:v1-workspaces"]["@ws/b"] {
		t.Errorf("workspace member not named: %v", locked.Unread["yarn:v1-workspaces"])
	}
	if v := versions["yarn:v1-workspaces"]; !slices.Equal(v["lodash"], []string{"4.17.20"}) || v["@ws/b"] != nil {
		t.Errorf("v1 workspace versions %v", v)
	}

	t.Run("refused", func(t *testing.T) {
		lock := string(fixtureFile(t, filepath.Join(yarnFixtures, "v1-basic", "yarn.lock")))
		manifest := string(fixtureFile(t, filepath.Join(yarnFixtures, "v1-basic", "package.json")))
		binaryBun := "\x00invented-binary-lockfile\xff"
		for _, tc := range []struct {
			name  string
			files map[string]string
			want  string
		}{
			{"bun", map[string]string{"package.json": manifest, "bun.lock": "{}"}, "bun.lock"},
			{"yarn and npm", map[string]string{"package.json": manifest, "yarn.lock": lock, "package-lock.json": "{}"}, "yarn.lock"},
			{"yarn and bun", map[string]string{"package.json": manifest, "yarn.lock": lock, "bun.lock": "{}"}, "bun.lock"},
			{"binary bun", map[string]string{"package.json": manifest, "bun.lockb": binaryBun}, "found [bun.lockb]"},
			{"bun after migration", map[string]string{"package.json": manifest, "bun.lock": "{}", "bun.lockb": binaryBun}, "found [bun.lock bun.lockb]"},
			{"yarn and binary bun", map[string]string{"package.json": manifest, "yarn.lock": lock, "bun.lockb": binaryBun}, "found [yarn.lock bun.lockb]"},
			{"member keeps binary bun", map[string]string{"package.json": `{"workspaces":["api"]}`, "package-lock.json": "{}",
				"api/package.json": `{"dependencies":{"abc":"1.0.0"}}`, "api/bun.lockb": binaryBun}, `independent lockfile "bun.lockb"`},
			{"pin names pnpm", map[string]string{"package.json": strings.Replace(manifest, `"private": true,`, `"private": true, "packageManager": "pnpm@9.0.0",`, 1), "yarn.lock": lock}, "packageManager"},
			{"unreadable lock", map[string]string{"package.json": manifest, "yarn.lock": "not a lockfile\n"}, "yarn.lock could not be read"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				repo := t.TempDir()
				for name, body := range tc.files {
					writeFixture(t, filepath.Join(repo, name), body)
				}
				fixtureGit(t, repo, "init", "-q")
				fixtureGit(t, repo, "add", ".")
				fixtureGit(t, repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false", "commit", "-qm", tc.name)
				_, projects, err := Inventory(repo, fixtureGit(t, repo, "rev-parse", "HEAD"))
				if err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Fatalf("Inventory = %+v, %v; want an error naming %q", projects, err, tc.want)
				}
			})
		}
	})

	t.Run("drifted selector", func(t *testing.T) {
		manifest := filepath.Join(repo, "v1", "package.json")
		data := strings.Replace(string(fixtureFile(t, manifest)), `"jsonfile": "6.1.0"`, `"jsonfile": "6.1.0", "left-pad": "1.3.0"`, 1)
		writeFixture(t, manifest, data)
		fixtureGit(t, repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false", "commit", "-qam", "drift")
		revision := fixtureGit(t, repo, "rev-parse", "HEAD")
		tree, projects, err := Inventory(repo, revision)
		if err != nil {
			t.Fatal(err)
		}
		err = Bind(repo, Request{Tree: tree, Revision: revision, Projects: projects}, revision)
		if err == nil || !strings.Contains(err.Error(), `"left-pad"`) {
			t.Fatalf("Bind = %v, want the undeclared selector named", err)
		}
	})
}

// checkYarnHeld checks a held Yarn project's evidence in both scopes: unsupported with recovery
// review_capability, the reasons yarn_commands_unverified and second, then the assessment's own,
// no recommendation, plan or group passed on, and no candidates in the strategy.
func checkYarnHeld(t *testing.T, got Result, saved *capture, id, second string) {
	t.Helper()
	for _, scope := range []string{"all", "production"} {
		r := coverageOf(t, got, id, scope).RecommendationEvidence
		want := append([]string{"yarn_commands_unverified", second}, saved.assessments[id].Reasons...)
		if r.Status != "unsupported" || r.Recovery != "review_capability" || !slices.Equal(r.Reasons, want) {
			t.Errorf("%s %s: %s %s %v, want unsupported review_capability %v", scope, id, r.Status, r.Recovery, r.Reasons, want)
		}
		if len(r.Recommendations) != 0 || r.Plan != nil || len(r.Groups) != 0 {
			t.Errorf("%s %s: held evidence passes on work: %+v", scope, id, r)
		}
	}
	i := slices.IndexFunc(got.Strategy, func(s Strategy) bool { return s.ProjectID == id })
	if i < 0 || got.Strategy[i].Candidates != nil {
		t.Errorf("strategy of held %s passes on candidates", id)
	}
}

// AC12 of Audit 22: a v1 and a Berry metadata 10 project on a confirmed line, with no yarnPath
// and no zero-install layout, are admitted when intake reads the committed revision. Their
// evidence is read as an npm project's: available or partial for the assessment's own reasons,
// with the bundle's recommendations and plan, and the strategy has their candidates. The npm
// project of the same bundle is unchanged. Without the repository intake cannot read the
// committed Yarn settings, so the same projects stay held with yarn_line_unconfirmed. A pin, a
// yarnPath or a Yarn 1 yarn-path naming a committed release of the same major admits the project
// too.
func TestIntakeYarnAdmitted(t *testing.T) {
	same := func(manifest string) string { return manifest }
	pinned := func(manifest string) string {
		return strings.Replace(manifest, `"private": true,`, `"private": true, "packageManager": "yarn@4.19.0+sha512.0123abcd",`, 1)
	}
	repo, request, _ := yarnRequestWith(t, map[string]string{"v1": "v1-basic", "berry": "berry-basic"}, map[string]yarnInline{
		"berry-release": yarnVariant(t, "berry-basic", "", pinned, map[string]string{".yarnrc.yml": "yarnPath: .yarn/releases/yarn-4.19.0.cjs\n", ".yarn/releases/yarn-4.19.0.cjs": "// release\n"}),
		"v1-release":    yarnVariant(t, "v1-basic", "", same, map[string]string{".yarnrc": "# Yarn 1\nyarn-path \".yarn/releases/yarn-1.22.22.js\"\n", ".yarn/releases/yarn-1.22.22.js": "// release\n"}),
	}, "--remediation-facts")
	admitted := []string{"yarn:v1", "yarn:berry", "yarn:berry-release", "yarn:v1-release"}
	saved, err := loadCapture(request.Bundles[0])
	if err != nil {
		t.Fatal(err)
	}
	got, err := InspectCommitted(repo, request)
	if err != nil || !got.Qualified {
		t.Fatalf("qualified=%t reasons=%v error=%v", got.Qualified, got.Reasons, err)
	}
	for _, id := range admitted {
		assessment := saved.assessments[id]
		if len(assessment.Recommendations) == 0 || assessment.Plan == nil {
			t.Fatalf("%s: the bundle has no recommendations or plan to admit: %+v", id, assessment)
		}
		for _, scope := range []string{"all", "production"} {
			r := coverageOf(t, got, id, scope).RecommendationEvidence
			if r.Status != "available" && r.Status != "partial" || slices.ContainsFunc(r.Reasons, func(reason string) bool { return strings.HasPrefix(reason, "yarn_") }) {
				t.Errorf("%s %s: %s %s %v, want the assessment's own reasons", scope, id, r.Status, r.Recovery, r.Reasons)
			}
			own := append(slices.Clone(assessment.Reasons), assessment.Limits...)
			if !slices.Equal(r.Reasons[:min(len(own), len(r.Reasons))], own) {
				t.Errorf("%s %s: reasons %v, want the assessment's %v first", scope, id, r.Reasons, own)
			}
			if len(r.Recommendations) != len(assessment.Recommendations) || r.Plan == nil || len(r.Plan.Actions) != len(assessment.Plan.Actions) {
				t.Errorf("%s %s: admitted evidence lost work: %d of %d recommendations, plan %+v", scope, id, len(r.Recommendations), len(assessment.Recommendations), r.Plan)
			}
		}
		i := slices.IndexFunc(got.Strategy, func(s Strategy) bool { return s.ProjectID == id })
		if i < 0 || got.Strategy[i].Candidates == nil || string(got.Strategy[i].Candidates) != string(saved.candidates[id]) {
			t.Errorf("strategy of admitted %s lacks its candidates", id)
		}
	}
	unbound, err := Inspect(request)
	if err != nil || !unbound.Qualified {
		t.Fatalf("qualified=%t reasons=%v error=%v", unbound.Qualified, unbound.Reasons, err)
	}
	for _, scope := range []string{"all", "production"} {
		npm, before := coverageOf(t, got, "npm:npm-app", scope), coverageOf(t, unbound, "npm:npm-app", scope)
		if !reflect.DeepEqual(npm, before) || npm.RecommendationEvidence.Status == "unsupported" || len(npm.RecommendationEvidence.Recommendations) == 0 {
			t.Errorf("%s npm coverage changed with the repository: %+v, without %+v", scope, npm, before)
		}
	}
	for _, id := range admitted {
		checkYarnHeld(t, unbound, saved, id, "yarn_line_unconfirmed")
	}
	if unbound.RecommendationsAvailable {
		t.Error("Yarn read without its committed settings left recommendations_available")
	}
}

// yarnVariant is a Yarn fixture written inline: its manifest edited by edit, its lockfile
// replaced by the fixture file named lock when set, and the extra committed files added.
func yarnVariant(t *testing.T, fixture, lock string, edit func(string) string, extra map[string]string) yarnInline {
	t.Helper()
	dir := filepath.Join(yarnFixtures, fixture)
	if lock == "" {
		lock = "yarn.lock"
	}
	files := map[string]string{
		"package.json": edit(string(fixtureFile(t, filepath.Join(dir, "package.json")))),
		"yarn.lock":    string(fixtureFile(t, filepath.Join(dir, lock))),
	}
	maps.Copy(files, extra)
	return yarnInline{files: files, exit: 1, output: string(fixtureFile(t, filepath.Join(dir, "all.json")))}
}

// AC13 of Audit 22: a Yarn project stays held when the Yarn that runs is not known or not
// confirmed (yarn_line_unconfirmed), or when it installs from committed archives or generated
// Plug'n'Play code (yarn_zero_installs). Each row is unsupported with review_capability, the
// reasons yarn_commands_unverified and its own, then the assessment's, and passes no
// recommendation or candidate on.
func TestIntakeYarnHeld(t *testing.T) {
	same := func(manifest string) string { return manifest }
	pin := func(version string) func(string) string {
		return func(manifest string) string {
			return strings.Replace(manifest, `"private": true,`, `"private": true, "packageManager": "yarn@`+version+`",`, 1)
		}
	}
	rows := []struct {
		dir, fixture, lock string
		edit               func(string) string
		extra              map[string]string
		want               string
	}{
		{"metadata-6", "berry-basic", "yarn-metadata-6.lock", same, nil, "yarn_line_unconfirmed"},
		{"pin-disagrees", "v1-basic", "", pin("4.19.0"), nil, "yarn_line_unconfirmed"},
		{"yarnpath-yarn-3", "berry-basic", "", same, map[string]string{".yarnrc.yml": "yarnPath: .yarn/releases/yarn-3.6.4.cjs\n"}, "yarn_line_unconfirmed"},
		{"yarnpath-no-version", "berry-basic", "", same, map[string]string{".yarnrc.yml": "yarnPath: .yarn/releases/yarn.cjs\n"}, "yarn_line_unconfirmed"},
		{"yarn-path-yarn-4", "v1-basic", "", same, map[string]string{".yarnrc": "yarn-path \".yarn/releases/yarn-4.19.0.cjs\"\n"}, "yarn_line_unconfirmed"},
		{"pnp", "berry-basic", "", same, map[string]string{".pnp.cjs": "module.exports = {};\n"}, "yarn_zero_installs"},
		{"cache", "berry-basic", "", same, map[string]string{".yarn/cache/zz-child-npm-1.0.1-0.zip": "archive\n"}, "yarn_zero_installs"},
		{"offline-mirror", "v1-basic", "", same, map[string]string{".yarnrc": "yarn-offline-mirror \"./npm-packages-offline-cache\"\n"}, "yarn_zero_installs"},
	}
	inline := map[string]yarnInline{}
	for _, row := range rows {
		inline[row.dir] = yarnVariant(t, row.fixture, row.lock, row.edit, row.extra)
	}
	repo, request, _ := yarnRequestWith(t, nil, inline, "--remediation-facts")
	saved, err := loadCapture(request.Bundles[0])
	if err != nil {
		t.Fatal(err)
	}
	got, err := InspectCommitted(repo, request)
	if err != nil || !got.Qualified {
		t.Fatalf("qualified=%t reasons=%v error=%v", got.Qualified, got.Reasons, err)
	}
	if got.RecommendationsAvailable {
		t.Error("held Yarn recommendations left recommendations_available")
	}
	for _, row := range rows {
		t.Run(row.dir, func(t *testing.T) {
			id := "yarn:" + row.dir
			if len(saved.assessments[id].Recommendations) == 0 {
				t.Fatalf("the bundle has no recommendations to hold: %+v", saved.assessments[id])
			}
			checkYarnHeld(t, got, saved, id, row.want)
		})
	}
}

// A capture with --scope prod serves the intake's production scope for a Yarn project: Audit
// saves its one OSV-Scanner pass with scope all, the row qualifies and the project is admitted.
func TestIntakeYarnProductionCapture(t *testing.T) {
	repo, request, capture := yarnRequestWith(t, map[string]string{"berry": "berry-basic"}, nil, "--remediation-facts")
	prod := capture("saved-prod", "--scope", "prod")
	prod.Scope = "production"
	request.Bundles[1] = prod
	saved, err := loadCapture(prod)
	if err != nil {
		t.Fatal(err)
	}
	if saved.manifest.Scope != "prod" {
		t.Fatalf("capture scope %q", saved.manifest.Scope)
	}
	if passes := saved.projects["yarn:berry"].Passes; len(passes) != 1 || passes[0].Scope != "all" {
		t.Fatalf("yarn passes %+v", passes)
	}
	got, err := InspectCommitted(repo, request)
	if err != nil || !got.Qualified {
		t.Fatalf("qualified=%t reasons=%v error=%v", got.Qualified, got.Reasons, err)
	}
	c := coverageOf(t, got, "yarn:berry", "production")
	r := c.RecommendationEvidence
	if !c.Qualified || r.CaptureScope != "prod" || r.Status == "unsupported" || r.Status == "missing" ||
		slices.Contains(r.Reasons, "yarn_commands_unverified") || len(r.Recommendations) == 0 {
		t.Fatalf("production coverage %+v", c)
	}
}

// OSV-Scanner exits 128 when it extracts no package. Audit records such a Yarn project audited
// only when its lockfile has no registry copy, and the intake accepts that pass on the same
// terms: an empty v1 lockfile with no dependencies qualifies.
func TestIntakeYarnEmptyLock(t *testing.T) {
	empty := yarnInline{files: map[string]string{
		"package.json": `{"name":"empty","version":"1.0.0","private":true}`,
		"yarn.lock":    "# yarn lockfile v1\n",
	}, exit: 128}
	repo, request, _ := yarnRequestWith(t, nil, map[string]yarnInline{"empty": empty})
	saved, err := loadCapture(request.Bundles[0])
	if err != nil {
		t.Fatal(err)
	}
	if p := saved.projects["yarn:empty"]; p == nil || len(p.Passes) != 1 || p.Passes[0].Exit == nil || *p.Passes[0].Exit != 128 {
		t.Fatalf("empty project run %+v", p)
	}
	got, err := Inspect(request)
	if err != nil || !got.Qualified {
		t.Fatalf("qualified=%t reasons=%v error=%v", got.Qualified, got.Reasons, err)
	}
	for _, scope := range []string{"all", "production"} {
		if c := coverageOf(t, got, "yarn:empty", scope); !c.Qualified {
			t.Errorf("%s: %v", scope, c.Reasons)
		}
	}
	if err := Bind(repo, request, request.Revision); err != nil {
		t.Fatalf("Bind: %v", err)
	}
}

// The gate reads Yarn's settings as Yarn does, upward from the project directory with the nearest
// file deciding, fails closed on a settings file it cannot read, and refuses a request whose tree
// or pinned lock is not the committed revision's.
func TestYarnGateSettings(t *testing.T) {
	berry := filepath.Join(yarnFixtures, "berry-basic")
	v1 := filepath.Join(yarnFixtures, "v1-basic")
	project := func(fixture string) map[string]string {
		return map[string]string{
			"outer/app/package.json": string(fixtureFile(t, filepath.Join(fixture, "package.json"))),
			"outer/app/yarn.lock":    string(fixtureFile(t, filepath.Join(fixture, "yarn.lock"))),
		}
	}
	const release = "// a Yarn release\n"
	members := []string{".", "pkg"}
	alone := []string{"."}
	for _, tc := range []struct {
		name, fixture string
		members       []string
		files         map[string]string
		want          string
	}{
		{"ancestor yarnPath of another major", berry, alone, map[string]string{"outer/.yarnrc.yml": "yarnPath: .yarn/releases/yarn-3.6.4.cjs\n"}, yarnLineUnconfirmed},
		{"nearest yarnPath decides", berry, alone, map[string]string{".yarnrc.yml": "yarnPath: .yarn/releases/yarn-3.6.4.cjs\n", "outer/app/.yarnrc.yml": "yarnPath: .yarn/releases/yarn-4.19.0.cjs\n", "outer/app/.yarn/releases/yarn-4.19.0.cjs": release}, ""},
		{"yarnPath not committed", berry, alone, map[string]string{"outer/app/.yarnrc.yml": "yarnPath: .yarn/releases/yarn-4.19.0.cjs\n"}, yarnLineUnconfirmed},
		{"yarnPath committed beside another file", berry, alone, map[string]string{"outer/.yarnrc.yml": "yarnPath: .yarn/releases/yarn-4.19.0.cjs\n", "outer/app/.yarn/releases/yarn-4.19.0.cjs": release}, yarnLineUnconfirmed},
		{"yarnPath outside the tree", berry, alone, map[string]string{"outer/app/.yarnrc.yml": "yarnPath: ../../../yarn-4.19.0.cjs\n"}, yarnLineUnconfirmed},
		{"yarnPath absolute", berry, alone, map[string]string{"outer/app/.yarnrc.yml": "yarnPath: /opt/yarn/yarn-4.19.0.cjs\n"}, yarnLineUnconfirmed},
		{"yarnPath a symlink", berry, alone, map[string]string{"outer/app/.yarnrc.yml": "yarnPath: .yarn/releases/yarn-4.19.0.cjs\n", "outer/app/.yarn/releases/yarn-4.19.0.cjs": "symlink:/opt/yarn.cjs"}, yarnLineUnconfirmed},
		{"unreadable settings", berry, alone, map[string]string{"outer/app/.yarnrc.yml": "yarnPath: [\n"}, yarnLineUnconfirmed},
		{"settings a symlink", berry, alone, map[string]string{"outer/app/.yarnrc.yml": "symlink:/etc/yarnrc.yml"}, yarnLineUnconfirmed},
		{"oversized settings", berry, alone, map[string]string{"outer/app/.yarnrc.yml": "#" + strings.Repeat("x", settingsLimit) + "\n"}, yarnLineUnconfirmed},
		{"oversized manifest", berry, alone, map[string]string{"outer/app/package.json": `{"name":"app","description":"` + strings.Repeat("x", settingsLimit) + `"}`}, yarnLineUnconfirmed},
		{"yarnPath not text", berry, alone, map[string]string{"outer/app/.yarnrc.yml": "yarnPath: [a, b]\n"}, yarnLineUnconfirmed},
		{"quoted yarn-path of the same major", v1, alone, map[string]string{"outer/.yarnrc": "\"yarn-path\" \".yarn/releases/yarn-1.22.22.js\"\n", "outer/.yarn/releases/yarn-1.22.22.js": release}, ""},
		{"empty yarn-path", v1, alone, map[string]string{"outer/app/.yarnrc": "yarn-path\n"}, yarnLineUnconfirmed},
		{"ancestor offline mirror", v1, alone, map[string]string{".yarnrc": "yarn-offline-mirror ./mirror\n"}, yarnZeroInstalls},
		{"npmrc offline mirror", v1, alone, map[string]string{"outer/.npmrc": "registry=https://registry.npmjs.org/\nyarn-offline-mirror = ./mirror\n"}, yarnZeroInstalls},
		{"commented npmrc offline mirror", v1, alone, map[string]string{"outer/app/.npmrc": "; yarn-offline-mirror=./mirror\n# yarn-offline-mirror=./mirror\n"}, ""},
		{"cache of another project", berry, alone, map[string]string{"outer/.yarn/cache/zz-child-npm-1.0.1-0.zip": "archive\n"}, ""},
		{"commented offline mirror", v1, alone, map[string]string{"outer/app/.yarnrc": "# yarn-offline-mirror ./mirror\n"}, ""},
		{"cacheFolder committed", berry, alone, map[string]string{"outer/app/.yarnrc.yml": "cacheFolder: ./deps\n", "outer/app/deps/zz-child-npm-1.0.1-0.zip": "archive\n"}, yarnZeroInstalls},
		{"cacheFolder not committed", berry, alone, map[string]string{"outer/app/.yarnrc.yml": "cacheFolder: ./deps\n"}, ""},
		{"ancestor cacheFolder resolves from its file", berry, alone, map[string]string{"outer/.yarnrc.yml": "cacheFolder: shared\n", "outer/shared/zz-child-npm-1.0.1-0.zip": "archive\n"}, yarnZeroInstalls},
		{"cacheFolder outside the tree", berry, alone, map[string]string{"outer/app/.yarnrc.yml": "cacheFolder: ../../../cache\n"}, yarnZeroInstalls},
		{"cacheFolder absolute", berry, alone, map[string]string{"outer/app/.yarnrc.yml": "cacheFolder: /var/cache/yarn\n"}, yarnZeroInstalls},
		{"cacheFolder from the environment", berry, alone, map[string]string{"outer/app/.yarnrc.yml": "cacheFolder: \"${HOME}/cache\"\n"}, yarnZeroInstalls},
		{"pnpDataPath default committed", berry, alone, map[string]string{"outer/app/.pnp.data.json": "{}\n"}, yarnZeroInstalls},
		{"virtualFolder committed", berry, alone, map[string]string{"outer/app/.yarnrc.yml": "virtualFolder: ./virtual\n", "outer/app/virtual/x/package.json": "{}\n"}, yarnZeroInstalls},
		{"cache a symlink", berry, alone, map[string]string{"outer/app/.yarn/cache": "symlink:/var/cache/yarn"}, yarnZeroInstalls},
		{"cache a file", berry, alone, map[string]string{"outer/app/.yarn/cache": "archive\n"}, yarnZeroInstalls},
		{".yarn a symlink", berry, alone, map[string]string{"outer/app/.yarn": "symlink:/var/yarn"}, yarnZeroInstalls},
		{"member yarnPath of another major", berry, members, map[string]string{"outer/app/pkg/.yarnrc.yml": "yarnPath: .yarn/releases/yarn-3.6.4.cjs\n", "outer/app/pkg/.yarn/releases/yarn-3.6.4.cjs": release}, yarnLineUnconfirmed},
		{"member yarnPath of the same major", berry, members, map[string]string{"outer/app/pkg/.yarnrc.yml": "yarnPath: .yarn/releases/yarn-4.19.0.cjs\n", "outer/app/pkg/.yarn/releases/yarn-4.19.0.cjs": release}, ""},
		{"member cacheFolder committed", berry, members, map[string]string{"outer/app/pkg/.yarnrc.yml": "cacheFolder: ./c\n", "outer/app/pkg/c/zz-child-npm-1.0.1-0.zip": "archive\n"}, yarnZeroInstalls},
		{"member offline mirror", v1, members, map[string]string{"outer/app/pkg/.yarnrc": "yarn-offline-mirror ./mirror\n"}, yarnZeroInstalls},
		{"member npmrc offline mirror", v1, members, map[string]string{"outer/app/pkg/.npmrc": "yarn-offline-mirror=./mirror\n"}, yarnZeroInstalls},
		{"member unreadable settings", berry, members, map[string]string{"outer/app/pkg/.yarnrc.yml": "cacheFolder: [\n"}, yarnLineUnconfirmed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := t.TempDir()
			files := project(tc.fixture)
			maps.Copy(files, tc.files)
			for name, body := range files {
				file := filepath.Join(repo, filepath.FromSlash(name))
				if target, link := strings.CutPrefix(body, "symlink:"); link {
					if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
						t.Fatal(err)
					}
					if err := os.Symlink(target, file); err != nil {
						t.Fatal(err)
					}
					continue
				}
				writeFixture(t, file, body)
			}
			fixtureGit(t, repo, "init", "-q")
			fixtureGit(t, repo, "add", ".")
			fixtureGit(t, repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false", "commit", "-qm", "gate")
			revision := fixtureGit(t, repo, "rev-parse", "HEAD")
			tree := fixtureGit(t, repo, "rev-parse", "HEAD^{tree}")
			p := Project{ID: "yarn:outer/app", Dir: "outer/app", Ecosystem: "yarn", Members: tc.members, ExpectedLockSHA256: digest([]byte(files["outer/app/yarn.lock"]))}
			request := Request{Tree: tree, Revision: revision, Projects: []Project{p}}
			gates, err := newSnapshot(repo).yarnGates(request)
			if err != nil || gates[p.ID] != tc.want {
				t.Fatalf("gate %q, %v; want %q", gates[p.ID], err, tc.want)
			}
			request.Tree = revision
			if _, err := newSnapshot(repo).yarnGates(request); err == nil || !strings.Contains(err.Error(), "tree") {
				t.Errorf("another tree: %v", err)
			}
			request.Tree, request.Projects[0].ExpectedLockSHA256 = tree, strings.Repeat("0", 64)
			if _, err := newSnapshot(repo).yarnGates(request); err == nil || !strings.Contains(err.Error(), "pinned lock") {
				t.Errorf("another lock: %v", err)
			}
		})
	}
}
