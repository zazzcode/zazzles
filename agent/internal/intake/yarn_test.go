package intake

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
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
	versions, err := BoundVersions(repo, request, request.Revision)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"yarn:v1", "yarn:berry"} {
		// The alias my-ms locks ms@2.0.0 under its real name.
		if v := versions[id]; !slices.Equal(v["ms"], []string{"2.0.0", "2.1.2"}) || !slices.Equal(v["minimist"], []string{"0.0.8", "1.2.5"}) || v["my-ms"] != nil {
			t.Errorf("%s versions %v", id, v)
		}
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

// AC29: a bound Yarn project whose bundle has recommendations is held. Its evidence is
// unsupported with recovery review_capability, its first reason is yarn_commands_unverified
// and the rest are the assessment's own, and it carries no recommendation or plan. The npm
// project of the same bundle keeps its own.
func TestIntakeYarnHeld(t *testing.T) {
	_, request := yarnRequest(t, map[string]string{"v1": "v1-basic", "berry": "berry-basic"}, "--remediation-facts")
	saved, err := loadCapture(request.Bundles[0])
	if err != nil {
		t.Fatal(err)
	}
	got, err := Inspect(request)
	if err != nil || !got.Qualified {
		t.Fatalf("qualified=%t reasons=%v error=%v", got.Qualified, got.Reasons, err)
	}
	if got.RecommendationsAvailable {
		t.Error("held Yarn recommendations left recommendations_available")
	}
	for _, id := range []string{"yarn:v1", "yarn:berry"} {
		assessment := saved.assessments[id]
		if len(assessment.Recommendations) == 0 {
			t.Fatalf("%s: the bundle has no recommendations to hold: %+v", id, assessment)
		}
		for _, scope := range []string{"all", "production"} {
			r := coverageOf(t, got, id, scope).RecommendationEvidence
			want := append([]string{"yarn_commands_unverified"}, assessment.Reasons...)
			if r.Status != "unsupported" || r.Recovery != "review_capability" || !slices.Equal(r.Reasons, want) {
				t.Errorf("%s %s: %s %s %v, want unsupported review_capability %v", scope, id, r.Status, r.Recovery, r.Reasons, want)
			}
			if len(r.Recommendations) != 0 || r.Plan != nil || len(r.Groups) != 0 {
				t.Errorf("%s %s: held evidence passes on work: %+v", scope, id, r)
			}
		}
	}
	npm := coverageOf(t, got, "npm:npm-app", "all").RecommendationEvidence
	own := saved.assessments["npm:npm-app"].Recommendations
	if npm.Status == "unsupported" || slices.Contains(npm.Reasons, "yarn_commands_unverified") || len(own) == 0 || len(npm.Recommendations) != len(own) {
		t.Errorf("npm evidence %s %v with %d of %d recommendations", npm.Status, npm.Reasons, len(npm.Recommendations), len(own))
	}
	// The strategy withholds a held project's candidates, as for an evaluator mismatch; the npm
	// project keeps its own.
	for _, s := range got.Strategy {
		if held := strings.HasPrefix(s.ProjectID, "yarn:"); held != (s.Candidates == nil) {
			t.Errorf("strategy %s: candidates present %t", s.ProjectID, s.Candidates != nil)
		}
	}
}

// A capture with --scope prod serves the intake's production scope for a Yarn project: Audit
// saves its one OSV-Scanner pass with scope all, the row qualifies and the hold is intact.
func TestIntakeYarnProductionCapture(t *testing.T) {
	_, request, capture := yarnRequestWith(t, map[string]string{"berry": "berry-basic"}, nil, "--remediation-facts")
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
	got, err := Inspect(request)
	if err != nil || !got.Qualified {
		t.Fatalf("qualified=%t reasons=%v error=%v", got.Qualified, got.Reasons, err)
	}
	c := coverageOf(t, got, "yarn:berry", "production")
	r := c.RecommendationEvidence
	if !c.Qualified || r.CaptureScope != "prod" || r.Status != "unsupported" || r.Recovery != "review_capability" ||
		len(r.Reasons) == 0 || r.Reasons[0] != "yarn_commands_unverified" || len(r.Recommendations) != 0 || r.Plan != nil {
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
