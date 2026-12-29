package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/lifecycle"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

func withFiles(t *testing.T, files map[string]string) func(string) {
	return func(target string) {
		for name, content := range files {
			if content == "" {
				if err := os.Remove(filepath.Join(target, filepath.FromSlash(name))); err != nil {
					t.Fatal(err)
				}
				continue
			}
			put(t, filepath.Join(target, filepath.FromSlash(name)), []byte(content))
		}
	}
}

// needing is a registry whose fixed release of the package needs another Node.js.
func needing(t *testing.T, fixture, from, to string) adviceTransport {
	registry := runtimeFixtureRegistry(t, fixture)
	return func(req *http.Request) (*http.Response, error) {
		resp, err := registry(req)
		if err != nil || resp.StatusCode != 200 {
			return resp, err
		}
		data, err := io.ReadAll(resp.Body)
		if !bytes.Contains(data, []byte(from)) {
			t.Errorf("the registry does not say %s", from)
		}
		resp.Body = io.NopCloser(bytes.NewReader(bytes.ReplaceAll(data, []byte(from), []byte(to))))
		return resp, err
	}
}

// A replay reads the run and nothing else, and gives the bytes of the run.
func replaysExactly(t *testing.T, out string) {
	t.Helper()
	replay := filepath.Join(t.TempDir(), "replay")
	if got := invoke(ownEnv(t, replayEnv(t, lifecycleTime)), "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay); got.code > 1 {
		t.Fatalf("replay: exit %d, %s", got.code, got.stderr)
	}
	for _, file := range []string{"findings.json", companionName, planName, dependenciesName, digestName} {
		if !bytes.Equal(get(t, filepath.Join(replay, file)), get(t, filepath.Join(out, file))) {
			t.Errorf("the replay gives another %s", file)
		}
	}
	if got := invoke(testEnv(), "query", "validate", "--bundle", out); got.code != 0 {
		t.Errorf("validate: exit %d, %s%s", got.code, got.stdout, got.stderr)
	}
}

// A project that allows Node 22 to 26, builds with 24 and runs an image that names no version line needs no
// newer Node.js, in its root and in a folder below. CI names several lines, one job alone names 22.
func TestBuildImageNeedsNoUpgrade(t *testing.T) {
	lines := func(target string) {
		put(t, filepath.Join(target, "Dockerfile"), []byte("FROM node:24 AS installer\nFROM gcr.io/distroless/nodejs24-debian13\nCOPY --from=installer /app /app\n"))
		put(t, filepath.Join(target, "infrastructure", "Dockerfile"), []byte("FROM node:20.19.2-bookworm AS base\nFROM base\n"))
		put(t, filepath.Join(target, ".github", "workflows", "ci.yml"), []byte("env:\n  V: 24\njobs:\n  lint:\n    steps:\n      - uses: actions/setup-node@v4\n        with:\n          node-version: ${{ env.V }}\n"+
			"  test:\n    strategy:\n      matrix:\n        node: [22, 24, 26]\n    steps:\n      - uses: actions/setup-node@v4\n        with:\n          node-version: ${{ matrix.node }}\n"))
		put(t, filepath.Join(target, ".github", "workflows", "fix.yml"), []byte("jobs:\n  fix:\n    steps:\n      - uses: actions/setup-node@v4\n        with:\n          node-version: 22\n"))
	}
	run := func(edit func(string)) string {
		return nodeFixtureRunOn(t, "node-ordering", needing(t, "node-ordering", ">=20", ">=22.12.0"), func(target string) {
			withLockedNodeEngines(t, "zz-newer", "^20.19.0 || >=22.12.0")(target)
			for _, file := range []string{"package.json", "package-lock.json"} {
				name := filepath.Join(target, file)
				put(t, name, bytes.ReplaceAll(get(t, name), []byte(`\u003e=18`), []byte(`>=18`)))
				put(t, name, bytes.ReplaceAll(get(t, name), []byte(`>=18`), []byte(`22 - 26`)))
			}
			if err := os.Remove(filepath.Join(target, ".nvmrc")); err != nil {
				t.Fatal(err)
			}
			entries, err := os.ReadDir(target)
			if err != nil {
				t.Fatal(err)
			}
			for _, entry := range entries {
				put(t, filepath.Join(target, "frontend", entry.Name()), get(t, filepath.Join(target, entry.Name())))
			}
			if edit != nil {
				edit(target)
			}
		})
	}
	// requests counts the planned pull requests for the runtime, and gives the need of each step.
	requests := func(out string) (upgrades int, states []string) {
		for _, p := range savedPlan(t, out).Projects {
			for _, u := range p.Units {
				if u.Kind == remediationplan.UnitRuntime {
					upgrades++
				}
			}
			for _, s := range p.Steps {
				states = append(states, s.Runtime.State)
			}
		}
		return upgrades, states
	}
	// Without the images, the lowest release that the range allows is not enough.
	floor := run(nil)
	if upgrades, _ := requests(floor); upgrades != 2 {
		t.Fatalf("%d upgrades of the runtime from the range alone, want 2", upgrades)
	}
	out := run(lines)
	candidates := readRecommendationCompanion(t, out).Candidates
	if len(candidates) != 2 {
		t.Fatalf("%d projects", len(candidates))
	}
	for _, c := range candidates {
		rt := c.Runtime
		if rt.Current != "24" || rt.CurrentBasis != "line" || rt.CurrentSource != "Dockerfile" || rt.CurrentStatus != "supported" || rt.Evaluated != "24" {
			t.Errorf("%s: %s %s from %s, %s, evaluated on %s", c.Dir, rt.Current, rt.CurrentBasis, rt.CurrentSource, rt.CurrentStatus, rt.Evaluated)
		}
		if rt.StatedBy == nil || rt.StatedBy.RuntimeStatement != (facts.RuntimeStatement{File: "Dockerfile", Text: "node:24", Place: "image_builds"}) {
			t.Fatalf("%s: stated by %+v", c.Dir, rt.StatedBy)
		}
		// Only the root has the image below it.
		below := slices.Contains(rt.StatedBy.Others, facts.RuntimeStatement{File: "infrastructure/Dockerfile", Text: "node:20.19.2-bookworm", Place: "image_runs"})
		if below != (c.Dir == ".") || !slices.ContainsFunc(rt.StatedBy.Others, func(o facts.RuntimeStatement) bool { return o.Place == "ci" && o.Text == "22" }) {
			t.Errorf("%s: beside it %+v", c.Dir, rt.StatedBy.Others)
		}
		if slices.ContainsFunc(c.Plan.Actions, func(a facts.PlanAction) bool { return a.Action == "runtime-upgrade" || a.Prerequisite != "" }) {
			t.Errorf("%s: the plan needs a newer runtime: %+v", c.Dir, c.Plan.Actions)
		}
	}
	upgrades, states := requests(out)
	if upgrades != 0 || len(states) != 2 || states[0] != remediationplan.RuntimeMet || states[1] != remediationplan.RuntimeMet {
		t.Errorf("%d upgrades, steps %q", upgrades, states)
	}
	// The warning speaks of the version that the project declares, whatever states the version it uses.
	for name, from := range map[string]string{"the range": floor, "the image": out} {
		text := string(get(t, filepath.Join(from, digestName)))
		for _, dir := range []string{".", "frontend"} {
			want := "- Node floor, `" + dir + "` (npm): the project declares Node `22.0.0`, but locked production packages do not support it: `zz-newer 1.0.0` needs `^20.19.0 || >=22.12.0`."
			if !strings.Contains(text, want) {
				t.Errorf("%s: no warning for %s:\n%s", name, dir, text)
			}
		}
	}
	if text := string(get(t, filepath.Join(out, digestName))); !strings.Contains(text, "Runtime: `node` `24` (supported), from `Dockerfile`; images declare ") {
		t.Errorf("the digest does not name the file:\n%s", text)
	}
	replaysExactly(t, out)
}

// Each place gives the version and its file to the plan, and the run replays to its own bytes.
func TestStatedVersionInARun(t *testing.T) {
	const ci = ".github/workflows/ci.yml"
	node := func(files map[string]string, extra ...string) func(t *testing.T) string {
		return func(t *testing.T) string { return nodeFixtureRun(t, "node-ordering", withFiles(t, files), extra...) }
	}
	php := func(files map[string]string) func(t *testing.T) string {
		return func(t *testing.T) string {
			return phpFixtureRun(t, "php-conflict", func(target string) {
				withPHPFloor(t, "^8.1")(target)
				withFiles(t, files)(target)
			})
		}
	}
	python := func(files map[string]string) func(t *testing.T) string {
		return func(t *testing.T) string {
			return pythonFixtureRun(t, "python-eol-plan", pythonFixtureRegistry(t, "python-eol-plan", nil), withPythonFiles(t, files))
		}
	}
	matrix := "jobs:\n  a:\n    strategy:\n      matrix:\n        node: [22.4.0]\n    steps:\n      - uses: actions/setup-node@v4\n        with:\n          node-version: ${{ matrix.node }}\n"
	for _, tc := range []struct {
		name                                  string
		run                                   func(t *testing.T) string
		current, basis, source, status, moved string
		stated                                facts.RuntimeStatement
	}{
		{"an exact pin keeps its words", node(nil), "18.19.0", "exact", "pin", "eol", "26.x", facts.RuntimeStatement{File: ".nvmrc", Text: "18.19.0", Place: "pin"}},
		{"a pinned line", node(map[string]string{".nvmrc": "v24\n"}), "24", "line", ".nvmrc", "supported", "", facts.RuntimeStatement{File: ".nvmrc", Text: "v24", Place: "pin"}},
		{"a pinned line that ended", node(map[string]string{".nvmrc": "18\n"}), "18", "line", ".nvmrc", "eol", "26.x", facts.RuntimeStatement{File: ".nvmrc", Text: "18", Place: "pin"}},
		{"the newest line, near its end, moves nowhere", node(map[string]string{".nvmrc": "26\n"}), "26", "line", ".nvmrc", "supported", "", facts.RuntimeStatement{File: ".nvmrc", Text: "26", Place: "pin"}},
		{"the image behind a stage", node(map[string]string{".nvmrc": "", "Dockerfile": "FROM node:18.5.0-slim AS base\nFROM base\n"}),
			"18.5.0", "exact", "Dockerfile", "eol", "26.x", facts.RuntimeStatement{File: "Dockerfile", Text: "node:18.5.0-slim", Place: "image_runs"}},
		{"a matrix with one release", node(map[string]string{".nvmrc": "", ci: matrix}),
			"22.4.0", "exact", ci, "ending", "26.x", facts.RuntimeStatement{File: ci, Text: "22.4.0", Place: "ci"}},
		{"the floor", node(map[string]string{".nvmrc": ""}), "18.0.0", "floor", "engines", "eol", "26.x", facts.RuntimeStatement{File: "package.json", Text: ">=18", Place: "floor"}},
		{"php, an image", php(map[string]string{"Dockerfile": "FROM php:8.4-fpm\n"}), "8.4", "line", "Dockerfile", "supported", "", facts.RuntimeStatement{File: "Dockerfile", Text: "php:8.4-fpm", Place: "image_runs"}},
		{"php, a version file", php(map[string]string{".php-version": "8.1.2\n"}), "8.1.2", "exact", ".php-version", "eol", "8.6.x", facts.RuntimeStatement{File: ".php-version", Text: "8.1.2", Place: "pin"}},
		{"python, an image", python(map[string]string{".python-version": "", "Dockerfile": "FROM python:3.13.3-alpine\n"}),
			"3.13.3", "exact", "Dockerfile", "supported", "", facts.RuntimeStatement{File: "Dockerfile", Text: "python:3.13.3-alpine", Place: "image_runs"}},
		{"python, a line", python(map[string]string{".python-version": "", "Dockerfile": "FROM python:3.10\n"}),
			"3.10", "line", "Dockerfile", "eol", "", facts.RuntimeStatement{File: "Dockerfile", Text: "python:3.10", Place: "image_runs"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := tc.run(t)
			rt := baselineOf(t, out)
			if rt.Current != tc.current || rt.CurrentBasis != tc.basis || rt.CurrentSource != tc.source || rt.CurrentStatus != tc.status {
				t.Errorf("%s %s from %s, %s", rt.Current, rt.CurrentBasis, rt.CurrentSource, rt.CurrentStatus)
			}
			if moved := rt.Evaluated != rt.Current; moved != (tc.moved != "") || moved && rt.Evaluated != tc.moved {
				t.Errorf("evaluated on %s", rt.Evaluated)
			}
			if rt.StatedBy == nil || rt.StatedBy.RuntimeStatement != tc.stated || rt.StatedBy.Others == nil {
				t.Errorf("stated by %+v, want %+v", rt.StatedBy, tc.stated)
			}
			replaysExactly(t, out)
		})
	}
}

// An image file that Audit could not read can name another version. The run names the file, and the images
// beside it state nothing, in the run and in its replay.
func TestUnreadImageFileInARun(t *testing.T) {
	out := nodeFixtureRun(t, "node-ordering", func(target string) {
		withFiles(t, map[string]string{".nvmrc": "", "Dockerfile.dev": "FROM node:22\n", "docker/node.txt": "FROM node:24\n"})(target)
		if err := os.Symlink(filepath.Join("docker", "node.txt"), filepath.Join(target, "Dockerfile")); err != nil {
			t.Fatal(err)
		}
	})
	if rt := baselineOf(t, out); rt.Current != "18.0.0" || rt.StatedBy == nil || rt.StatedBy.Place != "floor" ||
		!slices.Contains(rt.StatedBy.Others, facts.RuntimeStatement{File: "Dockerfile.dev", Text: "node:22", Place: "image_runs"}) {
		t.Errorf("%s, stated by %+v", rt.Current, rt.StatedBy)
	}
	if text := string(get(t, filepath.Join(out, "raw", "run.json"))); !strings.Contains(text, `"runtime_declaration_unreadable:Dockerfile"`) {
		t.Error("the run does not name the file")
	}
	replaysExactly(t, out)
}

// The warning about a Python floor speaks of what the project declares. An image is no declared floor.
func TestImageIsNoPythonFloor(t *testing.T) {
	base := pythonFixtureRegistry(t, "python-eol-plan", nil)
	registry := adviceTransport(func(req *http.Request) (*http.Response, error) {
		resp, err := base(req)
		if err != nil || !strings.HasPrefix(req.URL.Path, "/pypi/zz-web/") || resp.StatusCode != 200 {
			return resp, err
		}
		data, err := io.ReadAll(resp.Body)
		resp.Body = io.NopCloser(bytes.NewReader(bytes.ReplaceAll(data, []byte(`"requires_python": ""`), []byte(`"requires_python": ">=3.9.2"`))))
		return resp, err
	})
	for file, warns := range map[string]bool{".python-version": true, "Dockerfile": false} {
		out := pythonFixtureRun(t, "python-eol-plan", registry, func(target string) {
			manifest := filepath.Join(target, "pyproject.toml")
			put(t, manifest, bytes.Replace(get(t, manifest), []byte(`requires-python = ">=3.9"`), nil, 1))
			withPythonFiles(t, map[string]string{".python-version": ""})(target)
			put(t, filepath.Join(target, file), []byte(map[bool]string{true: "3.9.1\n", false: "FROM python:3.9.1\n"}[warns]))
		})
		if rt := baselineOf(t, out); rt.Current != "3.9.1" {
			t.Fatalf("%s: %s", file, rt.Current)
		}
		if got := strings.Contains(string(get(t, filepath.Join(out, digestName))), "Python floor"); got != warns {
			t.Errorf("%s: a warning: %t", file, got)
		}
	}
}

// Composer's packages and extensions are read on the PHP of the image, not on the floor.
func TestExtensionsMoveWithTheStatedPHP(t *testing.T) {
	composerJSON := []byte(`{"require":{"php":">=8.1","ext-json":"*"}}`)
	lock := []byte(`{"packages":[{"name":"zz/a","version":"1.0.0","require":{"php":">=8.1","ext-mbstring":">=8.3"}}],"packages-dev":[],"platform":{"php":">=8.1","ext-json":"*"}}`)
	row := model.RuntimeDeclaration{ID: "rd:1", Project: ".", Runtime: "php", Source: "container_stage", File: "Dockerfile", Line: 1,
		Declaration: "php:8.4.2", Kind: "exact", Normalized: []string{"8.4"}, Environment: "runtime", StageRole: "final", Binding: "direct"}
	b := bundle{Raw: map[string][]byte{"composer.json": composerJSON, "composer.lock": lock}, candidates: &candidateEvidence{},
		Manifest: manifest{RuntimeLifecycle: &lifecycle.Raw{Declarations: []model.RuntimeDeclaration{row}},
			Projects: []projectRun{{Project: model.Project{Dir: ".", Ecosystem: "php"}, Composer: &model.Input{Path: "composer.json"}, Lock: &model.Input{Path: "composer.lock"}}}}}
	if base := b.phpBaseline(0); base == nil || base.Current != "8.4.2" {
		t.Fatalf("%+v", base)
	}
	if got := b.candidates.phpPlatforms[0]["php"]; got != "8.4.2" {
		t.Errorf("Composer's platform has PHP %q", got)
	}
}

// Composer obeys a platform value of the major only. It names no line, and an image does not replace it.
func TestPlatformOfTheMajorStays(t *testing.T) {
	out := phpFixtureRun(t, "php-conflict", func(target string) {
		withPHPFloor(t, "^8.1")(target)
		editJSON(t, filepath.Join(target, "composer.json"), func(doc map[string]any) {
			doc["config"] = map[string]any{"platform": map[string]any{"php": "8"}}
		})
		put(t, filepath.Join(target, "Dockerfile"), []byte("FROM php:8.4.2\n"))
	})
	if rt := baselineOf(t, out); rt.Current != "8" || rt.CurrentSource != "platform" || rt.StatedBy != nil {
		t.Errorf("%s from %s, stated by %+v", rt.Current, rt.CurrentSource, rt.StatedBy)
	}
	replaysExactly(t, out)
}

// A measured release counts when no file states a version.
func TestMeasuredVersionInARun(t *testing.T) {
	record := observationRecord(t, t.TempDir(), "node.json", ".", "node", "24.11.1")
	out := nodeFixtureRun(t, "node-floor", withoutNodeEngines(t), "--runtime-evidence", record)
	rt := baselineOf(t, out)
	if rt.Current != "24.11.1" || rt.CurrentBasis != "exact" || rt.CurrentSource != "measured:production" ||
		rt.StatedBy == nil || rt.StatedBy.RuntimeStatement != (facts.RuntimeStatement{Text: "24.11.1", Place: "measured"}) {
		t.Errorf("%+v, stated by %+v", rt, rt.StatedBy)
	}
	replaysExactly(t, out)
}

// The declarations beside the version are bounded, and the rest is counted.
func TestStatedOthersAreBounded(t *testing.T) {
	jobs := "jobs:\n"
	for _, major := range strings.Fields("4 5 6 7 8 9 10 11 12 13 14 15 16") {
		jobs += "  j" + major + ":\n    steps:\n      - uses: actions/setup-node@v4\n        with:\n          node-version: " + major + "\n"
	}
	rt := baselineOf(t, nodeFixtureRun(t, "node-ordering", withFiles(t, map[string]string{".github/workflows/ci.yml": jobs})))
	if rt.StatedBy == nil || len(rt.StatedBy.Others) != 10 || rt.StatedBy.OthersMore != 4 {
		// 13 jobs and the floor.
		t.Errorf("stated by %+v", rt.StatedBy)
	}
}

// A run whose saved declarations do not give its saved plan is refused, and so is one of a build that did
// not ask the order. Neither gets another plan without a word.
func TestRunWithAnotherChoiceIsRefused(t *testing.T) {
	out := nodeFixtureRun(t, "node-ordering", withFiles(t, map[string]string{".nvmrc": "", "Dockerfile": "FROM node:24.1.0 AS base\nFROM base\n",
		".github/workflows/ci.yml": "jobs:\n  a:\n    strategy:\n      matrix:\n        node: [22]\n    steps:\n      - uses: actions/setup-node@v4\n        with:\n          node-version: ${{ matrix.node }}\n"}))
	replaysExactly(t, out)
	run := get(t, filepath.Join(out, "raw", "run.json"))
	companion := get(t, filepath.Join(out, companionName))
	found := get(t, filepath.Join(out, "findings.json"))
	declarations := func(edit func([]model.RuntimeDeclaration) []model.RuntimeDeclaration) func() {
		return func() {
			var doc map[string]any
			if err := json.Unmarshal(run, &doc); err != nil {
				t.Fatal(err)
			}
			saved := doc["runtime_lifecycle"].(map[string]any)
			data, _ := json.Marshal(saved["declarations"])
			var rows []model.RuntimeDeclaration
			if err := json.Unmarshal(data, &rows); err != nil {
				t.Fatal(err)
			}
			saved["declarations"] = edit(rows)
			data, _ = json.Marshal(doc)
			put(t, filepath.Join(out, "raw", "run.json"), data)
		}
	}
	resolved := func(source, text string) func() {
		return declarations(func(rows []model.RuntimeDeclaration) []model.RuntimeDeclaration {
			changed := 0
			for i := range rows {
				if rows[i].Source == source && rows[i].ResolvesTo != "" {
					rows[i].ResolvesTo = text
					changed++
				}
			}
			if changed == 0 {
				t.Errorf("no %s with a resolved text", source)
			}
			return rows
		})
	}
	for name, change := range map[string]func(){
		"a declaration is gone": declarations(func(rows []model.RuntimeDeclaration) []model.RuntimeDeclaration {
			return slices.DeleteFunc(rows, func(d model.RuntimeDeclaration) bool { return d.Source == "container_stage" })
		}),
		"another image behind the stage": resolved("container_stage", "node:24.9.0"),
		"no image behind the stage":      resolved("container_stage", ""),
		"another line behind the stage":  resolved("container_stage", "node:22.1.0"),
		"another version of the matrix":  resolved("setup_node", "20"),
		"text that is no version":        resolved("setup_node", "$(id)"),
		"the plan of a build without the order": func() {
			// It says what the floor alone gives.
			var doc map[string]any
			if err := json.Unmarshal(companion, &doc); err != nil {
				t.Fatal(err)
			}
			rt := doc["candidates"].([]any)[0].(map[string]any)["runtime"].(map[string]any)
			delete(rt, "stated_by")
			rt["current"], rt["current_basis"], rt["current_source"] = "18.0.0", "floor", "engines"
			data, _ := json.Marshal(doc)
			changed := bytes.ReplaceAll(found, []byte(digest(companion)), []byte(digest(data)))
			put(t, filepath.Join(out, companionName), data)
			put(t, filepath.Join(out, "findings.json"), changed)
			manifest := bytes.ReplaceAll(run, []byte(digest(companion)), []byte(digest(data)))
			put(t, filepath.Join(out, "raw", "run.json"), bytes.ReplaceAll(manifest, []byte(digest(found)), []byte(digest(changed))))
		},
	} {
		t.Run(name, func(t *testing.T) {
			change()
			got := invoke(ownEnv(t, replayEnv(t, lifecycleTime)), "ingest", "--raw", out, "--out", filepath.Join(t.TempDir(), "again"))
			if got.code != 3 || !strings.Contains(got.stderr, "Run the audit again with this build.") {
				t.Errorf("exit %d, %s", got.code, got.stderr)
			}
			put(t, filepath.Join(out, companionName), companion)
			put(t, filepath.Join(out, "findings.json"), found)
			put(t, filepath.Join(out, "raw", "run.json"), run)
		})
	}
	replaysExactly(t, out)
}
