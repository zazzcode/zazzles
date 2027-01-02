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
		if rt.StatedBy == nil || rt.StatedBy.RuntimeStatement != (facts.RuntimeStatement{File: "Dockerfile", Text: "node:24", Place: "image"}) {
			t.Fatalf("%s: stated by %+v", c.Dir, rt.StatedBy)
		}
		// Only the root has the image below it.
		below := slices.Contains(rt.StatedBy.Others, facts.RuntimeStatement{File: "infrastructure/Dockerfile", Text: "node:20.19.2-bookworm", Place: "image"})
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
	const ci, compose = ".github/workflows/ci.yml", "docker-compose.yml"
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
		{"an exact pin keeps its words", node(nil), "18.19.0", "exact", "pin", "eol", "24.x", facts.RuntimeStatement{File: ".nvmrc", Text: "18.19.0", Place: "pin"}},
		{"a pinned line", node(map[string]string{".nvmrc": "v24\n"}), "24", "line", ".nvmrc", "supported", "", facts.RuntimeStatement{File: ".nvmrc", Text: "v24", Place: "pin"}},
		{"a pinned line that ended", node(map[string]string{".nvmrc": "18\n"}), "18", "line", ".nvmrc", "eol", "24.x", facts.RuntimeStatement{File: ".nvmrc", Text: "18", Place: "pin"}},
		{"the newest line, near its end, moves nowhere", node(map[string]string{".nvmrc": "26\n"}), "26", "line", ".nvmrc", "supported", "", facts.RuntimeStatement{File: ".nvmrc", Text: "26", Place: "pin"}},
		{"the image behind a stage", node(map[string]string{".nvmrc": "", "Dockerfile": "FROM node:18.5.0-slim AS base\nFROM base\n"}),
			"18.5.0", "exact", "Dockerfile", "eol", "24.x", facts.RuntimeStatement{File: "Dockerfile", Text: "node:18.5.0-slim", Place: "image"}},
		{"a matrix with one release", node(map[string]string{".nvmrc": "", ci: matrix}),
			"22.4.0", "exact", ci, "ending", "24.x", facts.RuntimeStatement{File: ci, Text: "22.4.0", Place: "ci"}},
		{"the floor", node(map[string]string{".nvmrc": ""}), "18.0.0", "floor", "engines", "eol", "24.x", facts.RuntimeStatement{File: "package.json", Text: ">=18", Place: "floor"}},
		{"php, an image", php(map[string]string{"Dockerfile": "FROM php:8.4-fpm\n"}), "8.4", "line", "Dockerfile", "supported", "", facts.RuntimeStatement{File: "Dockerfile", Text: "php:8.4-fpm", Place: "image"}},
		{"php, a version file", php(map[string]string{".php-version": "8.1.2\n"}), "8.1.2", "exact", ".php-version", "eol", "8.3.x", facts.RuntimeStatement{File: ".php-version", Text: "8.1.2", Place: "pin"}},
		{"python, an image", python(map[string]string{".python-version": "", "Dockerfile": "FROM python:3.13.3-alpine\n"}),
			"3.13.3", "exact", "Dockerfile", "supported", "", facts.RuntimeStatement{File: "Dockerfile", Text: "python:3.13.3-alpine", Place: "image"}},
		{"python, a line", python(map[string]string{".python-version": "", "Dockerfile": "FROM python:3.10\n"}),
			"3.10", "line", "Dockerfile", "eol", "", facts.RuntimeStatement{File: "Dockerfile", Text: "python:3.10", Place: "image"}},
		{"node, an image that a build makes", node(map[string]string{".nvmrc": "", "Dockerfile": "FROM node:24\n", compose: "services:\n  web:\n    build: .\n    image: shop/node:18.1.0\n"}),
			"24", "line", "Dockerfile", "supported", "", facts.RuntimeStatement{File: "Dockerfile", Text: "node:24", Place: "image"}},
		{"python, a build with other arguments", python(map[string]string{".python-version": "", "Dockerfile": "ARG V=3.13\nARG UID=0\nFROM python:$V\n",
			compose: "services:\n  web:\n    build:\n      context: .\n      args: {UID: 1000}\n"}),
			"3.13", "line", "Dockerfile", "supported", "", facts.RuntimeStatement{File: "Dockerfile", Text: "python:3.13", Place: "image"}},
		{"node, a mirror of the official image", node(map[string]string{".nvmrc": "", "Dockerfile": "FROM public.ecr.aws/docker/library/node:24\n"}),
			"24", "line", "Dockerfile", "supported", "", facts.RuntimeStatement{File: "Dockerfile", Text: "public.ecr.aws/docker/library/node:24", Place: "image"}},
		{"php, shared settings without an image", php(map[string]string{compose: "x-common: &common\n  restart: always\nservices:\n  web:\n    <<: *common\n    build: .\n  cli:\n    <<: *common\n    image: php:8.4-cli\n"}),
			"8.4", "line", compose, "supported", "", facts.RuntimeStatement{File: compose, Text: "php:8.4-cli", Place: "image"}},
		{"node, a shared block with the image of another product", node(map[string]string{".nvmrc": "", "Dockerfile": "FROM node:24\n",
			compose: "services:\n  kafka1: &kafka\n    image: confluentinc/cp-kafka:7.6.0\n  kafka2:\n    <<: *kafka\n    hostname: kafka2\n"}),
			"24", "line", "Dockerfile", "supported", "", facts.RuntimeStatement{File: "Dockerfile", Text: "node:24", Place: "image"}},
		{"python, a shared block with the image", python(map[string]string{".python-version": "", compose: "x-app: &app\n  image: python:3.13\nservices:\n  web:\n    <<: *app\n  worker: *app\n"}),
			"3.13", "line", compose, "supported", "", facts.RuntimeStatement{File: compose, Text: "python:3.13", Place: "image"}},
		{"php, an argument without quotes", php(map[string]string{"Dockerfile": "ARG PHP_VERSION=8.4\nFROM php:${PHP_VERSION}-fpm\nRUN bash -c 'read x <<< \"$Y\"'\n",
			compose: "services:\n  web:\n    build:\n      context: .\n      args:\n        PHP_VERSION: 8.4\n"}),
			"8.4", "line", "Dockerfile", "supported", "", facts.RuntimeStatement{File: "Dockerfile", Text: "php:8.4-fpm", Place: "image"}},
		{"python, a workflow with the name of a Compose file", python(map[string]string{".python-version": "",
			".github/workflows/docker-compose.yml": "jobs:\n  a:\n    steps:\n      - uses: Actions/Setup-Python@v5\n        with: {python-version: '3.13'}\n"}),
			"3.13", "line", ".github/workflows/docker-compose.yml", "supported", "", facts.RuntimeStatement{File: ".github/workflows/docker-compose.yml", Text: "3.13", Place: "ci"}},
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
		!slices.Contains(rt.StatedBy.Others, facts.RuntimeStatement{File: "Dockerfile.dev", Text: "node:22", Place: "image"}) {
		t.Errorf("%s, stated by %+v", rt.Current, rt.StatedBy)
	}
	if text := string(get(t, filepath.Join(out, "raw", "run.json"))); !strings.Contains(text, `"runtime_declaration_unreadable:Dockerfile"`) {
		t.Error("the run does not name the file")
	}
	replaysExactly(t, out)
}

// What was not read, and a setup step that names no single version, take the answer from their place and from
// each later one. The run shows it, plans on the floor and replays to its own bytes.
func TestUnreadPlaceInARun(t *testing.T) {
	const ci, lint, compose = ".github/workflows/ci.yml", ".github/workflows/lint.yml", "docker-compose.yml"
	type edit struct {
		files map[string]string
		links []string
	}
	apply := func(e edit) func(string) {
		return func(target string) {
			withFiles(t, e.files)(target)
			for _, name := range e.links {
				put(t, filepath.Join(target, "config", "version.txt"), []byte("1.2.3\n"))
				if err := os.Symlink(filepath.Join("config", "version.txt"), filepath.Join(target, name)); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	node := func(t *testing.T, e edit) string { return nodeFixtureRun(t, "node-ordering", apply(e)) }
	php := func(t *testing.T, e edit) string {
		return phpFixtureRun(t, "php-conflict", func(target string) {
			withPHPFloor(t, "^8.1")(target)
			apply(e)(target)
		})
	}
	python := func(t *testing.T, e edit) string {
		return pythonFixtureRun(t, "python-eol-plan", pythonFixtureRegistry(t, "python-eol-plan", nil), apply(e))
	}
	steps := func(action, inputs string) string {
		return "jobs:\n  test:\n    steps:\n      - uses: " + action + "\n" + inputs
	}
	unread := "runtime_declaration_unreadable:"
	for _, tc := range []struct {
		name            string
		run             func(*testing.T, edit) string
		edit            edit
		current, source string
		beside          facts.RuntimeStatement // shown beside the floor
		limit           string
	}{
		{"python, two versions in one step", python, edit{files: map[string]string{".python-version": "",
			ci: steps("actions/setup-python@v5", "        with:\n          python-version: |\n            3.9\n            3.10\n")}},
			"3.9", "requires-python", facts.RuntimeStatement{File: ci, Text: "3.9 3.10", Place: "ci"}, ""},
		{"node, three versions in one step", node, edit{files: map[string]string{".nvmrc": "",
			ci: steps("actions/setup-node@v4", "        with:\n          node-version: |\n            20\n            22\n            24\n")}},
			"18.0.0", "engines", facts.RuntimeStatement{File: ci, Text: "20 22 24", Place: "ci"}, ""},
		{"node, a step without a version", node, edit{files: map[string]string{".nvmrc": "", ci: steps("actions/setup-node@v4", "      - run: npm test\n"),
			lint: steps("actions/setup-node@v4", "        with:\n          node-version: 24\n")}},
			"18.0.0", "engines", facts.RuntimeStatement{File: ci, Place: "ci"}, ""},
		{"node, an alias as the version", node, edit{files: map[string]string{".nvmrc": "", ci: "env:\n  V: &v 18\n" + steps("actions/setup-node@v4", "        with:\n          node-version: *v\n"),
			lint: steps("actions/setup-node@v4", "        with:\n          node-version: 24\n")}},
			"18.0.0", "engines", facts.RuntimeStatement{File: ci, Place: "ci"}, unread + ci},
		{"php, an alias as the steps", php, edit{files: map[string]string{ci: "x: &s\n  - uses: shivammathur/setup-php@v2\n    with: {php-version: '8.2'}\njobs:\n  test:\n    steps: *s\n",
			lint: steps("shivammathur/setup-php@v2", "        with:\n          php-version: '8.4'\n")}},
			"8.1.0", "require", facts.RuntimeStatement{File: lint, Text: "8.4", Place: "ci"}, unread + ci},
		{"node, a version file that is a link", node, edit{files: map[string]string{".nvmrc": "", "Dockerfile": "FROM node:24\n"}, links: []string{".nvmrc"}},
			"18.0.0", "engines", facts.RuntimeStatement{File: "Dockerfile", Text: "node:24", Place: "image"}, unread + ".nvmrc"},
		{"node, a link beside a version file", node, edit{files: map[string]string{".nvmrc": "", ".node-version": "24.1.0\n"}, links: []string{".nvmrc"}},
			"18.0.0", "engines", facts.RuntimeStatement{File: ".node-version", Text: "24.1.0", Place: "pin"}, unread + ".nvmrc"},
		{"php, a version file that is a link", php, edit{files: map[string]string{"Dockerfile": "FROM php:8.4-fpm\n"}, links: []string{".php-version"}},
			"8.1.0", "require", facts.RuntimeStatement{File: "Dockerfile", Text: "php:8.4-fpm", Place: "image"}, unread + ".php-version"},
		{"python, a version file that is a link", python, edit{files: map[string]string{".python-version": "", "Dockerfile": "FROM python:3.13\n"}, links: []string{".python-version"}},
			"3.9", "requires-python", facts.RuntimeStatement{File: "Dockerfile", Text: "python:3.13", Place: "image"}, unread + ".python-version"},
		{"node, a workflow whose name cannot be saved", node, edit{files: map[string]string{".nvmrc": "", ".github/workflows/ci:test.yml": steps("actions/setup-node@v4", "        with:\n          node-version: 18\n"),
			lint: steps("actions/setup-node@v4", "        with:\n          node-version: 24\n")}},
			"18.0.0", "engines", facts.RuntimeStatement{File: lint, Text: "24", Place: "ci"}, "runtime_discovery_limit"},
		{"php, an image of the organization", php, edit{files: map[string]string{"Dockerfile": "FROM shop/php:8.4.1\n"}},
			"8.1.0", "require", facts.RuntimeStatement{File: "Dockerfile", Text: "docker.io/shop/php:8.4.1", Place: "image"}, ""},
		{"python, a version that has to be set", python, edit{files: map[string]string{".python-version": "", "Dockerfile.dev": "FROM python:3.13\n",
			compose: "services:\n  web:\n    image: python:${V:?set it}\n"}},
			"3.9", "requires-python", facts.RuntimeStatement{File: compose, Text: "python:${V:?set it}", Place: "image"}, ""},
		{"node, an image that can be any", node, edit{files: map[string]string{".nvmrc": "", "Dockerfile.dev": "FROM node:24\n", compose: "services:\n  web:\n    image: ${IMAGE}\n"}},
			"18.0.0", "engines", facts.RuntimeStatement{File: "Dockerfile.dev", Text: "node:24", Place: "image"}, unread + compose},
		{"node, files that disagree and an earlier stage", node, edit{files: map[string]string{".nvmrc": "", "Dockerfile": "FROM node:22 AS deps\nFROM node:22\n", "Dockerfile.dev": "FROM node:24\n"}},
			"18.0.0", "engines", facts.RuntimeStatement{File: "Dockerfile", Text: "node:22", Place: "image"}, ""},
		{"node, a version that Compose passes to the build", node, edit{files: map[string]string{".nvmrc": "", "Dockerfile": "ARG V=18\nFROM node:$V\n",
			compose: "services:\n  web:\n    build:\n      context: .\n      args: {V: 22}\n"}},
			"18.0.0", "engines", facts.RuntimeStatement{File: "Dockerfile", Text: "node:$V", Place: "image"}, ""},
		{"php, an image that Compose passes to the build", php, edit{files: map[string]string{"Dockerfile": "ARG BASE=php:8.4\nFROM $BASE\n", "Dockerfile.dev": "FROM php:8.4-cli\n",
			compose: "services:\n  web:\n    build:\n      context: .\n      args: ['BASE=php:8.2']\n"}},
			"8.1.0", "require", facts.RuntimeStatement{File: "Dockerfile.dev", Text: "php:8.4-cli", Place: "image"}, unread + "Dockerfile"},
		{"node, a local path as an image", node, edit{files: map[string]string{".nvmrc": "", "Dockerfile": "FROM /home/me/node:${V}\n", "Dockerfile.dev": "FROM node:24\n"}},
			"18.0.0", "engines", facts.RuntimeStatement{File: "Dockerfile.dev", Text: "node:24", Place: "image"}, unread + "Dockerfile"},
		{"node, a registry in a text that is cut", node, edit{files: map[string]string{".nvmrc": "", "Dockerfile": "FROM ${REG:?" + strings.Repeat("x", 300) + "}/node:18\n", "Dockerfile.dev": "FROM node:24\n"}},
			"18.0.0", "engines", facts.RuntimeStatement{File: "Dockerfile.dev", Text: "node:24", Place: "image"}, ""},
		{"node, a matrix to which an expression adds", node, edit{files: map[string]string{".nvmrc": "",
			ci: "jobs:\n  a:\n    strategy:\n      matrix:\n        v: [24]\n        include: ${{ fromJson(needs.b.outputs.x) }}\n    steps:\n      - uses: actions/setup-node@v4\n        with: {node-version: '${{ matrix.v }}'}\n"}},
			"18.0.0", "engines", facts.RuntimeStatement{File: ci, Text: "${{ matrix.v }}", Place: "ci"}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := tc.run(t, tc.edit)
			rt := baselineOf(t, out)
			if rt.Current != tc.current || rt.CurrentBasis != "floor" || rt.CurrentSource != tc.source || rt.CurrentStatus != "eol" {
				t.Errorf("%s %s from %s, %s", rt.Current, rt.CurrentBasis, rt.CurrentSource, rt.CurrentStatus)
			}
			if rt.StatedBy == nil || rt.StatedBy.Place != "floor" || !slices.Contains(rt.StatedBy.Others, tc.beside) {
				t.Errorf("stated by %+v, want %+v beside it", rt.StatedBy, tc.beside)
			}
			if run := string(get(t, filepath.Join(out, "raw", "run.json"))); tc.limit != "" && !strings.Contains(run, `"`+tc.limit+`"`) {
				t.Errorf("the run does not have the limit %s", tc.limit)
			}
			replaysExactly(t, out)
		})
	}
}

// The images of a project have to agree. In a run and in its replay, a page that nginx serves and a development image
// of another line state nothing, for each language.
func TestImagesOfADirectoryInARun(t *testing.T) {
	const compose, served = "docker-compose.yml", "FROM {a} AS build\nFROM nginx:1.27\n"
	type language struct {
		a, b, line, floor, status string // a and b are images, line is the one of b
		run                       func(*testing.T, func(string)) string
	}
	languages := map[string]language{
		"node": {"node:18", "node:24", "24", "18.0.0 floor engines", "supported", func(t *testing.T, edit func(string)) string {
			return nodeFixtureRunOn(t, "node-ordering", needing(t, "node-ordering", ">=20", ">=20.1.0"), func(target string) {
				withFiles(t, map[string]string{".nvmrc": ""})(target)
				edit(target)
			})
		}},
		"php": {"php:8.2-fpm", "php:8.4-cli", "8.4", "8.1.0 floor require", "supported", func(t *testing.T, edit func(string)) string {
			return phpFixtureRun(t, "php-conflict", func(target string) {
				withPHPFloor(t, "^8.1")(target)
				edit(target)
			})
		}},
		"python": {"python:3.10", "python:3.13-slim", "3.13", "3.9 floor requires-python", "supported", func(t *testing.T, edit func(string)) string {
			return pythonFixtureRun(t, "python-eol-plan", pythonFixtureRegistry(t, "python-eol-plan", nil), func(target string) {
				withFiles(t, map[string]string{".python-version": ""})(target)
				edit(target)
			})
		}},
	}
	for _, tc := range []struct {
		name   string
		files  map[string]string
		file   string // the file that states the line of b, "" when the images state nothing
		beside string // a declaration beside it
	}{
		{"a page that nginx serves, and a development image", map[string]string{"Dockerfile": served, "Dockerfile.dev": "FROM {b}\n"}, "", "Dockerfile.dev {b}"},
		{"a page that nginx serves, and a service", map[string]string{"Dockerfile": served, compose: "services:\n  web:\n    image: {b}\n"}, "", compose + " {b}"},
		{"files that agree", map[string]string{"Dockerfile": "FROM {b} AS build\nFROM nginx\n", "Dockerfile.dev": "FROM {b}\n"}, "Dockerfile", ""},
		{"one file with two stages", map[string]string{"Dockerfile": "FROM {a} AS build\nFROM {b}\n"}, "Dockerfile", "Dockerfile {a}"},
		{"build stages that disagree", map[string]string{"Dockerfile": "FROM {a} AS a\nFROM {b} AS b\nFROM nginx\n"}, "", "Dockerfile {b}"},
		{"an image without a version", map[string]string{"Dockerfile": "FROM {r}:latest AS build\nFROM nginx\n", "Dockerfile.dev": "FROM {b}\n"}, "", "Dockerfile {r}:latest"},
		// The recorded results of the other two fixtures are for a project in the root.
		{"a nearer directory", map[string]string{"web/Dockerfile": "FROM {b} AS build\nFROM nginx\n", "Dockerfile": "FROM {a}\n"}, "web/Dockerfile", "Dockerfile {a}"},
	} {
		for runtime, l := range languages {
			if tc.file == "web/Dockerfile" && runtime != "node" {
				continue
			}
			t.Run(runtime+", "+tc.name, func(t *testing.T) {
				fill := strings.NewReplacer("{a}", l.a, "{b}", l.b, "{r}", runtime).Replace
				out := l.run(t, func(target string) {
					if tc.file == "web/Dockerfile" {
						entries, err := os.ReadDir(target)
						if err != nil {
							t.Fatal(err)
						}
						put(t, filepath.Join(target, "web", "README"), nil)
						for _, entry := range entries {
							if err := os.Rename(filepath.Join(target, entry.Name()), filepath.Join(target, "web", entry.Name())); err != nil {
								t.Fatal(err)
							}
						}
					}
					for name, content := range tc.files {
						put(t, filepath.Join(target, filepath.FromSlash(name)), []byte(fill(content)))
					}
				})
				rt := baselineOf(t, out)
				want, stated := l.floor, facts.RuntimeStatement{Place: "floor"}
				if tc.file != "" {
					want, stated = l.line+" line "+tc.file, facts.RuntimeStatement{File: tc.file, Text: l.b, Place: "image"}
				}
				if got := rt.Current + " " + rt.CurrentBasis + " " + rt.CurrentSource; got != want {
					t.Errorf("%s, want %s", got, want)
				}
				if rt.StatedBy == nil || rt.StatedBy.Place != stated.Place || tc.file != "" && rt.StatedBy.RuntimeStatement != stated {
					t.Fatalf("stated by %+v, want %+v", rt.StatedBy, stated)
				}
				if file, text, found := strings.Cut(fill(tc.beside), " "); found && !slices.Contains(rt.StatedBy.Others, facts.RuntimeStatement{File: file, Text: text, Place: "image"}) {
					t.Errorf("beside it %+v, want %s", rt.StatedBy.Others, tc.beside)
				}
				for _, p := range savedPlan(t, out).Projects {
					for _, s := range p.Steps {
						if met := s.Runtime.State == remediationplan.RuntimeMet; runtime == "node" && met != (tc.file != "") {
							t.Errorf("a step that needs >=20.1.0 is %s", s.Runtime.State)
						}
					}
				}
				replaysExactly(t, out)
			})
		}
	}
}

// The version file of a project governs it, also when it names no version. The exact pin above it is for the root.
func TestNearestVersionFileInARun(t *testing.T) {
	out := nodeFixtureRun(t, "node-ordering", func(target string) {
		entries, err := os.ReadDir(target)
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			put(t, filepath.Join(target, "web", entry.Name()), get(t, filepath.Join(target, entry.Name())))
		}
		withFiles(t, map[string]string{"web/.nvmrc": "lts/*\n"})(target)
	})
	want := map[string]string{".": "18.19.0 exact pin", "web": "18.0.0 floor engines"}
	for _, c := range readRecommendationCompanion(t, out).Candidates {
		if got := c.Runtime.Current + " " + c.Runtime.CurrentBasis + " " + c.Runtime.CurrentSource; got != want[c.Dir] {
			t.Errorf("%s: %s, want %s", c.Dir, got, want[c.Dir])
		}
		delete(want, c.Dir)
		if c.Dir == "web" && !slices.Contains(c.Runtime.StatedBy.Others, facts.RuntimeStatement{File: "web/.nvmrc", Text: "lts/*", Place: "pin"}) {
			t.Errorf("beside it %+v", c.Runtime.StatedBy.Others)
		}
	}
	if len(want) > 0 {
		t.Errorf("no project %v", want)
	}
	replaysExactly(t, out)
}

// Two version files that name different lines state nothing, also when only one of them names a release. The project uses
// one of those lines, so its floor does not count.
func TestVersionFilesThatDisagree(t *testing.T) {
	for _, tc := range []struct {
		name                   string
		files                  map[string]string
		current, basis, source string
	}{
		{"a release and a line", map[string]string{".nvmrc": "22.1.0\n", ".node-version": "24\n"}, "", "unbound", "unbound"},
		{"a line and a release", map[string]string{".nvmrc": "24\n", ".node-version": "22.1.0\n"}, "", "unbound", "unbound"},
		{"an image after them", map[string]string{".nvmrc": "22.1.0\n", ".node-version": "24\n", "Dockerfile": "FROM node:20\n"}, "20", "line", "Dockerfile"},
		{"a release and its line", map[string]string{".nvmrc": "22.1.0\n", ".node-version": "22\n"}, "22.1.0", "exact", "pin"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := nodeFixtureRun(t, "node-ordering", withFiles(t, tc.files))
			if rt := baselineOf(t, out); rt.Current != tc.current || rt.CurrentBasis != tc.basis || rt.CurrentSource != tc.source {
				t.Errorf("%s %s from %s", rt.Current, rt.CurrentBasis, rt.CurrentSource)
			}
			replaysExactly(t, out)
		})
	}
}

// Without a floor, nothing is left of a version file that stands beside one that was not read.
func TestUnreadVersionFileWithoutAFloor(t *testing.T) {
	out := nodeFixtureRun(t, "node-ordering", func(target string) {
		withoutNodeEngines(t)(target)
		withFiles(t, map[string]string{".nvmrc": "", ".node-version": "24.1.0\n"})(target)
		if err := os.Symlink(".node-version", filepath.Join(target, ".nvmrc")); err != nil {
			t.Fatal(err)
		}
	})
	if rt := baselineOf(t, out); rt.Current != "" || rt.CurrentBasis != "unbound" || rt.StatedBy != nil {
		t.Errorf("%s %s, stated by %+v", rt.Current, rt.CurrentBasis, rt.StatedBy)
	}
	replaysExactly(t, out)
}

// Composer's packages are recommended for the PHP that the project uses, not for the lowest that it allows:
// the fixed release needs ^8.2.
func TestRecommendationsOnTheStatedPHP(t *testing.T) {
	out := phpFixtureRun(t, "php-conflict", func(target string) {
		withPHPFloor(t, "^8.1")(target)
		put(t, filepath.Join(target, "Dockerfile"), []byte("FROM php:8.4-fpm\n"))
	})
	c := readRecommendationCompanion(t, out).Candidates[0]
	if !slices.ContainsFunc(*c.Recommendations, func(r facts.Recommendation) bool {
		return r.Controller.Name == "zz/fixable" && r.Status == "candidate-found"
	}) {
		t.Errorf("no recommendation for zz/fixable: %+v", *c.Recommendations)
	}
	if !slices.ContainsFunc(c.Plan.Actions, func(a facts.PlanAction) bool { return a.Package == "zz/fixable" && a.Target == "1.1.0" }) {
		t.Errorf("the plan does not raise zz/fixable: %+v", c.Plan.Actions)
	}
}

// The report names the file as it is.
func TestReportNamesTheFile(t *testing.T) {
	out := nodeFixtureRun(t, "node-ordering", withFiles(t, map[string]string{".nvmrc": "", "Dockerfile.my_app": "FROM node:24\n"}))
	if text := string(get(t, filepath.Join(out, "report.html"))); !strings.Contains(text, "source Dockerfile.my_app") {
		t.Error("the report does not name Dockerfile.my_app")
	}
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
	if base := b.runtimeBaseline(0, "php"); base == nil || base.Current != "8.4.2" {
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
