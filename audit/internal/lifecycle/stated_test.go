package lifecycle

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/platform"
)

// captured writes a made-up tree and reads it with the real walk and discovery, as a run does. It
// gives what the run saves: the rows as they come back from JSON, after the checks of a replay.
func captured(t *testing.T, tree map[string]string, observed []model.RuntimeObservation, projects ...model.Project) Raw {
	t.Helper()
	root := t.TempDir()
	for name, content := range tree {
		file := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return capturedAt(t, root, observed, projects...)
}

func capturedAt(t *testing.T, root string, observed []model.RuntimeObservation, projects ...model.Project) Raw {
	t.Helper()
	images, _, limits, sites := platform.DiscoverRuntimes(root)
	raw, err := Discover(Input{Projects: projects, Images: images, Steps: sites.Steps, Aliases: sites.Aliases, Bases: sites.Bases, Built: sites.Built,
		PlatformLimits: limits, NotRead: sites.NotRead, Observed: observed, Schedule: harness(t), AssessedAt: assessed, CapturedBy: "run",
		Files: func(rel string) ([]byte, error) {
			name := filepath.Join(root, filepath.FromSlash(rel))
			switch info, err := os.Lstat(name); {
			case os.IsNotExist(err):
				return nil, fs.ErrNotExist
			case err != nil || !info.Mode().IsRegular() || info.Size() > 1<<20:
				return nil, fs.ErrInvalid
			}
			return os.ReadFile(name)
		}})
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(raw)
	if err != nil {
		t.Fatal(err)
	}
	var saved Raw
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	if err := Validate(saved, saved.Projects, harness(t)); err != nil {
		t.Fatal(err)
	}
	if err := ValidateRefs(saved, images); err != nil {
		t.Fatal(err)
	}
	return saved
}

var ecosystemOf = map[string]string{"node": "npm", "php": "php", "python": "python"}

func ask(raw Raw, project, runtime, floor string) Statement {
	return Stated(raw.Declarations, raw.Limits, project, runtime, floor)
}

func said(s Statement) string {
	if s.Ended {
		return "ended"
	}
	return strings.TrimSpace(fmt.Sprintf("%s %s %s %s", s.Place, s.Version, s.Kind, s.Declaration.File))
}

func listed(s Statement) []string {
	out := []string{}
	for _, o := range s.Others {
		out = append(out, o.Place+" "+o.Declaration.Text()+" "+o.Declaration.File)
	}
	return out
}

func workflow(runtime, version string) string {
	action := map[string]string{"node": "actions/setup-node@v4", "python": "actions/setup-python@v5", "php": "shivammathur/setup-php@v2"}[runtime]
	return "jobs:\n  test:\n    steps:\n      - uses: " + action + "\n        with:\n          " + runtime + "-version: '" + version + "'\n"
}

// TestStatedOrder adds one place after the other, from the last of the order to the first. The
// project is a folder below the root, so that the files above it are asked too. The
// measured release is older than each file, so it counts only beside the floor.
func TestStatedOrder(t *testing.T) {
	type step struct {
		file, content string
		want          string
	}
	for runtime, tc := range map[string]struct {
		measured, floor, floorFile, floorText, floorWant string
		steps                                            []step
	}{
		"node": {"16.20.2", "18.0.0", "app/package.json", `{"engines":{"node":">=18"}}`, "floor 18.0.0 floor app/package.json", []step{
			{".github/workflows/ci.yml", workflow("node", "19"), "ci 19 line .github/workflows/ci.yml"},
			{"Dockerfile", "FROM node:20 AS build\nFROM nginx:1\n", "image 20 line Dockerfile"},
			{"compose.yaml", "services:\n  web:\n    image: node:21.7.3\n", "ci 19 line .github/workflows/ci.yml"}, // two files that disagree
			{"app/Dockerfile", "FROM node:22-slim\n", "image 22 line app/Dockerfile"},
			{".nvmrc", "v23\n", "pin 23 line .nvmrc"},
			{"app/.nvmrc", "24\n", "pin 24 line app/.nvmrc"},
			{"app/.node-version", "24.1.0\n", "pin 24.1.0 exact app/.node-version"},
		}},
		"php": {"7.4.33", "8.0.0", "app/composer.json", `{"require":{"php":">=8.0"}}`, "floor 8.0.0 floor app/composer.json", []step{
			{".github/workflows/ci.yml", workflow("php", "8.1"), "ci 8.1 line .github/workflows/ci.yml"},
			{"Dockerfile", "FROM php:8.2-cli AS build\nFROM nginx:1\n", "image 8.2 line Dockerfile"},
			{"app/Dockerfile", "FROM php:8.3.4-fpm\n", "image 8.3.4 exact app/Dockerfile"},
			{".php-version", "8.4\n", "pin 8.4 line .php-version"},
			{"app/.php-version", "8.5.1\n", "pin 8.5.1 exact app/.php-version"},
			{"app/composer.lock", `{"platform-overrides":{"php":"8.1.2"}}`, "pin 8.1.2 exact app/composer.lock"},
			{"app/composer.json", `{"config":{"platform":{"php":"8.2.3"}}}`, "pin 8.2.3 exact app/composer.json"},
			{"app/composer.json", `{"config":{"platform":{"php":false}}}`, "ended"},
		}},
		"python": {"3.7.17", "3.8", "app/pyproject.toml", "[project]\nrequires-python = \">=3.8\"\n", "floor 3.8 floor app/pyproject.toml", []step{
			{".github/workflows/ci.yml", workflow("python", "3.9"), "ci 3.9 line .github/workflows/ci.yml"},
			{"Dockerfile", "FROM python:3.10 AS build\nFROM gcr.io/distroless/python3\n", "image 3.10 line Dockerfile"},
			{"app/Dockerfile", "FROM python:3.11.4-slim\n", "image 3.11.4 exact app/Dockerfile"},
			{"app/Pipfile.lock", `{"_meta":{"requires":{"python_version":"3.13"}}}`, "pin 3.13 line app/Pipfile.lock"},
			{".python-version", "3.13\n", "pin 3.13 line .python-version"},
			{"app/.python-version", "3.13.2\n", "pin 3.13.2 exact app/.python-version"},
		}},
	} {
		t.Run(runtime, func(t *testing.T) {
			project := model.Project{Dir: "app", Ecosystem: ecosystemOf[runtime]}
			observed := []model.RuntimeObservation{{Project: "app", Environment: "production", Runtime: runtime, Version: tc.measured,
				Flag: "--runtime-evidence", SHA256: strings.Repeat("a", 64)}}
			tree := map[string]string{}
			if got := said(ask(captured(t, tree, nil, project), "app", runtime, "")); got != "" {
				t.Errorf("nothing is there: %q", got)
			}
			if got, want := said(ask(captured(t, tree, observed, project), "app", runtime, "")), "measured "+tc.measured+" exact"; got != want {
				t.Errorf("measured: %q, want %q", got, want)
			}
			tree[tc.floorFile] = tc.floorText
			if got := said(ask(captured(t, tree, nil, project), "app", runtime, tc.floor)); got != tc.floorWant {
				t.Errorf("floor: %q, want %q", got, tc.floorWant)
			}
			if got, want := said(ask(captured(t, tree, observed, project), "app", runtime, tc.floor)), "measured "+tc.measured+" exact"; got != want {
				t.Errorf("floor, and measured: %q, want %q", got, want)
			}
			for _, s := range tc.steps {
				tree[s.file] = s.content
				if got := said(ask(captured(t, tree, observed, project), "app", runtime, tc.floor)); got != s.want {
					t.Errorf("%s added: %q, want %q", s.file, got, s.want)
				}
			}
		})
	}
}

// TestStatedImages has the rows of the table of images, read by the real walk.
func TestStatedImages(t *testing.T) {
	digest := "@sha256:" + strings.Repeat("0a", 32)
	bom := "\ufeff"
	for _, tc := range []struct {
		name, runtime, project string
		tree                   map[string]string
		want                   string
		others                 []string
	}{
		{"its own file, in lower case", "node", "frontend", map[string]string{"frontend/dockerfile": "FROM node:18.5.0-slim\n", "Dockerfile": "FROM node:20\n"},
			"image 18.5.0 exact frontend/dockerfile", []string{"image node:20 Dockerfile"}},
		{"the nearest one above", "node", "a/b", map[string]string{"a/Dockerfile": "FROM node:22\n", "Dockerfile": "FROM node:20\n"},
			"image 22 line a/Dockerfile", []string{"image node:20 Dockerfile"}},
		{"a file below the project", "node", ".", map[string]string{"infrastructure/Dockerfile": "FROM node:20.19.2\n"},
			"", nil},
		{"a file below, beside its own", "node", ".", map[string]string{"Dockerfile": "FROM node:24\n", "infrastructure/Dockerfile": "FROM node:20.19.2-bookworm AS base\nFROM base\n"},
			"image 24 line Dockerfile", []string{"image node:20.19.2-bookworm infrastructure/Dockerfile"}},
		{"a folder beside the project", "node", "frontend", map[string]string{"backend/Dockerfile": "FROM node:20\n"}, "", nil},
		{"a folder whose name starts the same", "node", "app", map[string]string{"app2/Dockerfile": "FROM node:20\n"}, "", nil},
		{"two files that disagree", "node", ".", map[string]string{"Dockerfile": "FROM node:22\n", "Dockerfile.dev": "FROM node:24\n"}, "", nil},
		{"two files that agree, one of them exact", "node", ".", map[string]string{"Dockerfile": "FROM node:22\n", "Dockerfile.dev": "FROM node:22.4.1\n"},
			"image 22.4.1 exact Dockerfile.dev", []string{}},
		{"two exact releases of one line", "node", ".", map[string]string{"Dockerfile": "FROM node:22.1.0\n", "Dockerfile.dev": "FROM node:22.4.1\n"},
			"image 22 line Dockerfile", []string{}},
		{"the last stage runs", "node", ".", map[string]string{"Dockerfile": "FROM node:24 AS build\nFROM node:22.4.1\nCOPY --from=build /app /app\n"},
			"image 22.4.1 exact Dockerfile", []string{"image node:24 Dockerfile"}},
		{"a stage names a stage", "node", ".", map[string]string{"Dockerfile": "FROM node:18.5.0 AS Base\nFROM base AS deps\nFROM DEPS\n"},
			"image 18.5.0 exact Dockerfile", []string{}},
		{"two releases of one line, the last stage names the first", "node", ".", map[string]string{"Dockerfile": "FROM node:18.5.0 AS a\nFROM node:18.20.1 AS b\nFROM a\n"},
			"image 18.5.0 exact Dockerfile", []string{}},
		{"the page is served by nginx", "node", ".", map[string]string{"Dockerfile": "FROM node:24 AS build\nFROM nginx:1.27\n"},
			"image 24 line Dockerfile", []string{}},
		{"the image of the stage that runs says too little", "node", ".", map[string]string{"Dockerfile": "FROM node:24 AS build\nFROM gcr.io/distroless/nodejs24-debian13\n"},
			"image 24 line Dockerfile", []string{}},
		{"its own build stage goes before a stage that runs above", "node", "app", map[string]string{"app/Dockerfile": "FROM node:24 AS build\nFROM nginx\n", "Dockerfile": "FROM node:20\n"},
			"image 24 line app/Dockerfile", []string{"image node:20 Dockerfile"}},
		{"its own image says too little, the one above is not asked", "node", "app", map[string]string{"app/Dockerfile": "FROM node:lts\n", "Dockerfile": "FROM node:20\n"}, "", nil},
		{"a Compose image", "node", ".", map[string]string{"docker-compose.yml": "services:\n  web:\n    image: node:22\n"}, "image 22 line docker-compose.yml", []string{}},
		{"a Compose build is not read", "node", ".", map[string]string{"compose.yaml": "services:\n  web:\n    build: ./web\n", "web/Dockerfile": "FROM node:22\n"}, "", nil},
		{"a default of ARG", "node", ".", map[string]string{"Dockerfile": "ARG V=18\nFROM node:$V\n"}, "image 18 line Dockerfile", []string{}},
		{"a default inside the variable", "node", ".", map[string]string{"Dockerfile": "FROM node:${V:-18.5.0}-slim\n"}, "image 18.5.0 exact Dockerfile", []string{}},
		{"ARG without a default", "node", ".", map[string]string{"Dockerfile": "ARG V\nFROM node:$V\n"}, "", nil},
		{"a variable without a value beside an image with a version", "node", ".", map[string]string{"Dockerfile": "ARG V\nFROM node:$V\n", "Dockerfile.dev": "FROM node:22\n"}, "", nil},
		{"latest beside an image with a version, Compose", "php", ".", map[string]string{"compose.yml": "services:\n  a:\n    image: php:8.4-fpm\n  b:\n    image: php:latest\n"}, "", nil},
		{"a major beside an image with a version, two build stages", "python", ".", map[string]string{"Dockerfile": "FROM python:3 AS tools\nFROM python:3.12 AS build\nFROM nginx\n"}, "", nil},
		{"a variable in the build stage does not touch the stage that runs", "node", ".", map[string]string{"Dockerfile": "ARG V\nFROM node:$V AS build\nFROM node:22\n"}, "image 22 line Dockerfile", []string{"image node:$V Dockerfile"}},
		{"ARG after FROM is for the stage only", "node", ".", map[string]string{"Dockerfile": "FROM nginx AS a\nARG V=18\nFROM node:$V\n"}, "", nil},
		{"a digest beside a tag", "node", ".", map[string]string{"Dockerfile": "FROM node:18" + digest + "\n"}, "image 18 line Dockerfile", []string{}},
		{"an exact tag with a digest", "python", ".", map[string]string{"Dockerfile": "FROM python:3.9.10-slim" + digest + "\n"}, "image 3.9.10 exact Dockerfile", []string{}},
		{"a digest without a tag", "node", ".", map[string]string{"Dockerfile": "FROM node" + digest + "\n"}, "", nil},
		{"another registry with a port", "node", ".", map[string]string{"Dockerfile": "FROM registry.example:5000/library/node:18.5.0\n"}, "image 18.5.0 exact Dockerfile", []string{}},
		{"a registry with a port and no tag", "node", ".", map[string]string{"Dockerfile": "FROM registry.example:5000/node\n"}, "", nil},
		{"an image of the organization", "node", ".", map[string]string{"Dockerfile": "FROM acme/base:18\n"}, "", nil},
		{"a distribution", "python", ".", map[string]string{"Dockerfile": "FROM ubuntu:24.04\nRUN apt-get install python3.12\n"}, "", nil},
		{"php:8", "php", ".", map[string]string{"Dockerfile": "FROM php:8-apache\n"}, "", nil},
		{"python:3", "python", ".", map[string]string{"Dockerfile": "FROM python:3-slim\n"}, "", nil},
		{"no tag", "node", ".", map[string]string{"Dockerfile": "FROM node\n"}, "", nil},
		{"a minor of Node", "node", ".", map[string]string{"Dockerfile": "FROM node:18.12-alpine\n"}, "image 18.12 line Dockerfile", []string{}},
		{"capital letters, comments and Windows line ends", "node", ".", map[string]string{"Dockerfile": "# FROM node:16\r\n\r\nfrom --platform=linux/amd64 node:22.1.0 as X\r\n# FROM node:14\r\n"},
			"image 22.1.0 exact Dockerfile", []string{}},
		{"a byte order mark", "node", "app", map[string]string{"app/Dockerfile": bom + "FROM node:22\n", "Dockerfile": "FROM node:20\n"},
			"image 22 line app/Dockerfile", []string{"image node:20 Dockerfile"}},
		{"COPY takes files from an image", "node", ".", map[string]string{"Dockerfile": "FROM nginx\nCOPY --from=node:20 /usr/local/bin/node /bin/node\n"}, "", nil},
		{"a file that was read in part", "node", "app", map[string]string{"app/Dockerfile": "FROM node:22\nRUN cat <<$X\nFROM node:24\n", "Dockerfile": "FROM node:20\n"}, "", nil},
		{"a file that was read in part, without the runtime", "node", "app", map[string]string{"app/Dockerfile": "FROM nginx\nRUN cat <<$X\nFROM node:24\n", "Dockerfile": "FROM node:20\n"}, "", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := ask(captured(t, tc.tree, nil, model.Project{Dir: tc.project, Ecosystem: ecosystemOf[tc.runtime]}), tc.project, tc.runtime, "")
			if said(got) != tc.want {
				t.Fatalf("%q, want %q", said(got), tc.want)
			}
			if tc.want != "" && !slices.Equal(listed(got), tc.others) {
				t.Errorf("beside it %q, want %q", listed(got), tc.others)
			}
		})
	}
}

// TestStatedNothing: a place that says too little is passed over, and the next one is asked.
func TestStatedNothing(t *testing.T) {
	const ci = ".github/workflows/ci.yml"
	matrix := func(values string) string {
		return "jobs:\n  test:\n    strategy:\n      matrix:\n        node: [" + values + "]\n    steps:\n      - uses: actions/setup-node@v4\n        with:\n          node-version: ${{ matrix.node }}\n"
	}
	for _, tc := range []struct {
		name string
		tree map[string]string
		want string
	}{
		{"two pins of different lines", map[string]string{".nvmrc": "22.1.0", ".node-version": "24.1.0", "Dockerfile": "FROM node:23"}, "image 23 line Dockerfile"},
		{"two pins of one line", map[string]string{".nvmrc": "22", ".node-version": "22.1.0"}, "pin 22.1.0 exact .node-version"},
		{"two releases of one line", map[string]string{".nvmrc": "22.4.0", ".node-version": "22.1.0"}, "pin 22 line .node-version"},
		{"an alias", map[string]string{".nvmrc": "lts/*", "Dockerfile": "FROM node:23"}, "image 23 line Dockerfile"},
		{"an alias beside a version", map[string]string{".nvmrc": "lts/*", ".node-version": "22.1.0"}, "pin 22.1.0 exact .node-version"},
		{"a range in a version file", map[string]string{".nvmrc": ">=22", "Dockerfile": "FROM node:23"}, "image 23 line Dockerfile"},
		{"a matrix of lines", map[string]string{ci: matrix("22, 24, 26")}, "floor 18.0.0 floor package.json"},
		{"a matrix with one line", map[string]string{ci: matrix("22")}, "ci 22 line " + ci},
		{"a matrix with one release", map[string]string{ci: matrix("22.1.0")}, "ci 22.1.0 exact " + ci},
		{"a matrix with two releases of one line", map[string]string{ci: matrix("22.1.0, 22.4.0")}, "ci 22 line " + ci},
		{"a matrix with a line and an alias", map[string]string{ci: matrix("22, lts/*")}, "floor 18.0.0 floor package.json"},
		{"a variable", map[string]string{ci: workflow("node", "${{ env.V }}")}, "floor 18.0.0 floor package.json"},
		{"a variable beside a version", map[string]string{ci: workflow("node", "${{ env.V }}"), ".github/workflows/lint.yml": workflow("node", "22")}, "floor 18.0.0 floor package.json"},
		{"two workflows of one line", map[string]string{ci: workflow("node", "22.1.0"), ".github/workflows/lint.yml": workflow("node", "22")}, "ci 22.1.0 exact " + ci},
		{"two workflows of different lines", map[string]string{ci: workflow("node", "24"), ".github/workflows/lint.yml": workflow("node", "22")}, "floor 18.0.0 floor package.json"},
		{"the image of a job", map[string]string{ci: "jobs:\n  test:\n    container: node:22.1.0\n    steps: []\n"}, "ci 22.1.0 exact " + ci},
		{"the image of a job and another line", map[string]string{ci: "jobs:\n  test:\n    container: node:20\n    steps: []\n", ".github/workflows/lint.yml": workflow("node", "22")}, "floor 18.0.0 floor package.json"},
		{"hostile text", map[string]string{".nvmrc": "$(touch x)\u202e22.1.0\x1b[31m", ci: workflow("node", "22; rm -rf /"), "Dockerfile": "FROM node:22`id`\n"}, "floor 18.0.0 floor package.json"},
		{"a very long version", map[string]string{".nvmrc": strings.Repeat("9", 5000), "Dockerfile": "FROM node:" + strings.Repeat("9", 5000)}, "floor 18.0.0 floor package.json"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tree := maps.Clone(tc.tree)
			tree["package.json"] = `{"engines":{"node":">=18"}}`
			if got := said(ask(captured(t, tree, nil, model.Project{Dir: ".", Ecosystem: "npm"}), ".", "node", "18.0.0")); got != tc.want {
				t.Errorf("%q, want %q", got, tc.want)
			}
		})
	}
	for _, tc := range []struct{ name, config, want string }{
		{"the platform check is off", `"platform-check":false`, "image 8.3.4 exact Dockerfile"},
		{"the platform check is off beside a platform", `"platform-check":false,"platform":{"php":"8.1.2"}`, "pin 8.1.2 exact composer.json"},
		{"a platform of the major only", `"platform":{"php":"8"}`, "image 8.3.4 exact Dockerfile"},
	} {
		raw := captured(t, map[string]string{"composer.json": `{"config":{` + tc.config + `}}`, "Dockerfile": "FROM php:8.3.4\n"}, nil, model.Project{Dir: ".", Ecosystem: "php"})
		if got := said(ask(raw, ".", "php", "")); got != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
	// pyenv takes the first version of the file. The others are there beside it.
	raw := captured(t, map[string]string{".python-version": "3.12.1\n3.11.4\n"}, nil, model.Project{Dir: ".", Ecosystem: "python"})
	if got := ask(raw, ".", "python", ""); said(got) != "pin 3.12.1 exact .python-version" || !slices.Equal(listed(got), []string{"pin 3.11.4 .python-version"}) {
		t.Errorf("a version file with two versions: %q, beside it %q", said(got), listed(got))
	}
}

// TestStatedMeasured: a measured release counts when no file states a version, and of several of one line the lowest.
func TestStatedMeasured(t *testing.T) {
	measured := func(environment, version string) model.RuntimeObservation {
		return model.RuntimeObservation{Project: ".", Environment: environment, Runtime: "php", Version: version, Flag: "--runtime-evidence", SHA256: strings.Repeat("a", 64)}
	}
	project := model.Project{Dir: ".", Ecosystem: "php"}
	for _, tc := range []struct {
		name     string
		tree     map[string]string
		observed []model.RuntimeObservation
		want     string
	}{
		{"an image that says too little", map[string]string{"Dockerfile": "FROM php:8-apache"}, []model.RuntimeObservation{measured("production", "8.3.4")}, "measured 8.3.4 exact"},
		{"two of one line", nil, []model.RuntimeObservation{measured("production", "8.3.4"), measured("staging", "8.3.9")}, "measured 8.3.4 exact"},
		{"two of different lines", nil, []model.RuntimeObservation{measured("production", "8.3.4"), measured("staging", "8.4.1")}, ""},
	} {
		if got := said(ask(captured(t, tc.tree, tc.observed, project), ".", "php", "")); got != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}

// TestStatedNotRead: what was not read can name any version, so a place with a gap states nothing.
func TestStatedNotRead(t *testing.T) {
	project := model.Project{Dir: "app", Ecosystem: "npm"}
	base := map[string]string{"app/package.json": "{}", "Dockerfile": "FROM node:20\n"}
	big := strings.Repeat("# a comment\n", 1<<17)
	for _, tc := range []struct {
		name string
		add  func(root string) error
		want string
	}{
		{"all was read", nil, "image 20 line Dockerfile"},
		{"a Dockerfile that is too large", func(root string) error {
			return os.WriteFile(filepath.Join(root, "app", "Dockerfile"), []byte(big), 0o644)
		}, ""},
		{"a Dockerfile that is a link", func(root string) error { return os.Symlink("../Dockerfile", filepath.Join(root, "app", "Dockerfile")) }, ""},
		{"a Compose file that is too large, beside a good file", func(root string) error {
			return os.WriteFile(filepath.Join(root, "compose.yml"), []byte(big), 0o644)
		}, ""},
		{"a large file in another folder", func(root string) error {
			if err := os.Mkdir(filepath.Join(root, "other"), 0o755); err != nil {
				return err
			}
			return os.WriteFile(filepath.Join(root, "other", "Dockerfile"), []byte(big), 0o644)
		}, "image 20 line Dockerfile"},
		{"a Compose file with an error", func(root string) error {
			return os.WriteFile(filepath.Join(root, "app", "compose.yml"), []byte("services: [\n"), 0o644)
		}, ""},
		{"a Compose file of two documents", func(root string) error {
			return os.WriteFile(filepath.Join(root, "app", "compose.yml"), []byte("a: 1\n---\nservices: {}\n"), 0o644)
		}, ""},
		{"a workflow that is too large", func(root string) error {
			if err := os.Remove(filepath.Join(root, "Dockerfile")); err != nil {
				return err
			}
			dir := filepath.Join(root, ".github", "workflows")
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(dir, "a.yml"), []byte(workflow("node", "22")), 0o644); err != nil {
				return err
			}
			return os.WriteFile(filepath.Join(dir, "b.yml"), []byte(big), 0o644)
		}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			for name, content := range base {
				file := filepath.Join(root, filepath.FromSlash(name))
				if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if tc.add != nil {
				if err := tc.add(root); err != nil {
					t.Fatal(err)
				}
			}
			if got := said(ask(capturedAt(t, root, nil, project), "app", "node", "")); got != tc.want {
				t.Errorf("%q, want %q", got, tc.want)
			}
		})
	}
	// The unread files that the limits name are bounded, and the rest is a gap that no limit names.
	many := Input{Projects: []model.Project{project}, Schedule: harness(t), AssessedAt: assessed, CapturedBy: "run", Files: func(string) ([]byte, error) { return nil, fs.ErrNotExist }}
	for i := range notReadCap + 1 {
		many.NotRead = append(many.NotRead, fmt.Sprintf("d%d/Dockerfile", i))
	}
	if got, err := Discover(many); err != nil || len(got.Limits) != notReadCap+1 || !slices.Contains(got.Limits, limitDiscovery) {
		t.Errorf("%d limits, %v", len(got.Limits), err)
	}
	many.Projects = []model.Project{{Dir: ".", Ecosystem: "maven"}}
	if got, err := Discover(many); err != nil || len(got.Limits) != 0 {
		t.Errorf("a project whose version no such file states has the limits %q, %v", got.Limits, err)
	}
	// CI has the same gap.
	jobs := captured(t, map[string]string{".github/workflows/ci.yml": workflow("node", "22")}, nil, model.Project{Dir: ".", Ecosystem: "npm"})
	for limit, want := range map[string]string{"": "ci 22 line .github/workflows/ci.yml", "runtime_discovery_limit": "", "runtime_declaration_cap": ""} {
		jobs.Limits = []string{limit}
		if got := said(ask(jobs, ".", "node", "")); got != want {
			t.Errorf("CI with the limit %q: %q, want %q", limit, got, want)
		}
	}
	// When the walk stopped, or the list of rows was cut, a nearer image or another job can be missing.
	raw := captured(t, map[string]string{"Dockerfile": "FROM node:20\n", ".nvmrc": "22"}, nil, model.Project{Dir: ".", Ecosystem: "npm"})
	for _, limit := range []string{"runtime_discovery_limit", "runtime_declaration_cap"} {
		raw.Limits = []string{limit}
		if got := said(ask(raw, ".", "node", "")); got != "pin 22 line .nvmrc" {
			t.Errorf("%s: a version file still counts, got %q", limit, got)
		}
		images := raw
		images.Declarations = slices.DeleteFunc(slices.Clone(raw.Declarations), func(d model.RuntimeDeclaration) bool { return d.Source == "nvmrc" })
		if got := said(ask(images, ".", "node", "")); got != "" {
			t.Errorf("%s: %q", limit, got)
		}
	}
}

// TestStatedKnowsNoLanguage gives the same rows and the same table under the name of another runtime.
func TestStatedKnowsNoLanguage(t *testing.T) {
	trees := map[string]map[string]string{
		"node": {".nvmrc": "24", ".node-version": "22", "Dockerfile": "FROM node:20.1.0 AS a\nFROM a\n", "infrastructure/Dockerfile": "FROM node:18\n",
			".github/workflows/ci.yml": workflow("node", "26"), "package.json": `{"engines":{"node":">=18"}}`},
		"php":    {"Dockerfile": "FROM php:8-apache\n", ".github/workflows/ci.yml": workflow("php", "8.3"), "composer.json": `{"require":{"php":">=8.1"}}`},
		"python": {"Dockerfile": "FROM python:3.10\n", "docker/Dockerfile": "FROM python:3.9\n", "pyproject.toml": "[project]\nrequires-python = \">=3.8\"\n"},
	}
	for runtime, tree := range trees {
		raw := captured(t, tree, nil, model.Project{Dir: ".", Ecosystem: ecosystemOf[runtime]})
		want := ask(raw, ".", runtime, "1.2.3")
		if want.Place == "" || len(want.Others) == 0 {
			t.Fatalf("%s: %+v", runtime, want)
		}
		order := slices.Clone(statedOrder)
		for i := range order {
			if order[i].runtime == runtime {
				order[i].runtime = "other"
			} else {
				order[i].runtime = "not asked"
			}
		}
		for i := range raw.Declarations {
			raw.Declarations[i].Runtime = "other"
		}
		got := stated(order, raw.Declarations, raw.Limits, ".", "other", "1.2.3")
		if said(got) != said(want) || !slices.Equal(listed(got), listed(want)) {
			t.Errorf("%s: %q beside %q, want %q beside %q", runtime, said(got), listed(got), said(want), listed(want))
		}
	}
}

// TestStatedOrderIsTheGuides compares the table that a person reads with the table of the code.
func TestStatedOrderIsTheGuides(t *testing.T) {
	names := map[string]string{
		"node_version_file": "`.node-version`", "nvmrc": "`.nvmrc`", "python_version_file": "`.python-version`", "php_version_file": "`.php-version`",
		"composer_platform": "`config.platform.php`", "lock_platform_override": "`platform-overrides` of the lock", "lock_requires_python": "a lock that names one version",
		"setup_node": "`actions/setup-node`", "setup_php": "`setup-php`", "setup_python": "`actions/setup-python`",
		"engines": "`engines.node`", "composer_require": "`require.php`", "requires_python": "`requires-python`", "runtime_evidence": "a measured release",
	}
	runtimes := []string{"node", "php", "python"}
	var want []string
	for _, place := range []string{PlaceMeasured, PlacePin, PlaceImage, PlaceCI, PlaceFloor} {
		var cells []string
		for _, runtime := range runtimes {
			var steps []string
			for _, s := range statedOrder {
				if s.runtime != runtime || s.place != place {
					continue
				}
				var said []string
				for _, source := range s.sources {
					name := names[source]
					if source == "container_stage" {
						name = "image `" + runtime + "`"
					}
					if name == "" {
						t.Errorf("the source %s has no name in the guide", source)
					}
					said = append(said, name)
				}
				steps = append(steps, strings.Join(said, " and "))
			}
			cells = append(cells, strings.Join(steps, ", then "))
		}
		want = append(want, fmt.Sprintf("`%s` | %s |", place, strings.Join(cells, " | ")))
	}
	// The order of the places in the code.
	var places []string
	for _, s := range statedOrder {
		if s.runtime == "node" && !slices.Contains(places, s.place) {
			places = append(places, s.place)
		}
	}
	if !slices.Equal(places, []string{PlaceMeasured, PlacePin, PlaceImage, PlaceCI, PlaceFloor}) {
		t.Errorf("the order of the places is %q", places)
	}
	page, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "audit", "reference", "rules", "runtime.md"))
	if err != nil {
		t.Fatal(err)
	}
	rest := string(page)
	for i, row := range want {
		row = fmt.Sprintf("| %d | %s", i+1, row)
		_, after, found := strings.Cut(rest, row)
		if !found {
			t.Fatalf("runtime.md does not have this row at its place:\n%s", row)
		}
		rest = after
	}
}

// TestStatedOnce: the same text in one file is listed once.
func TestStatedOnce(t *testing.T) {
	job := "  %s:\n    steps:\n      - uses: actions/setup-node@v4\n        with:\n          node-version: 22\n"
	raw := captured(t, map[string]string{".nvmrc": "24", ".github/workflows/ci.yml": "jobs:\n" + fmt.Sprintf(job, "a") + fmt.Sprintf(job, "b")},
		nil, model.Project{Dir: ".", Ecosystem: "npm"})
	if got := listed(ask(raw, ".", "node", "")); !slices.Equal(got, []string{"ci 22 .github/workflows/ci.yml"}) {
		t.Errorf("beside it %q", got)
	}
}

// TestResolvesToIsChecked: what a name stands for has to give the kind and the line of its row.
func TestResolvesToIsChecked(t *testing.T) {
	raw := captured(t, map[string]string{"Dockerfile": "FROM node:24.1.0 AS base\nFROM base\n",
		".github/workflows/ci.yml": "jobs:\n  a:\n    strategy:\n      matrix:\n        node: [22.1.0]\n    steps:\n      - uses: actions/setup-node@v4\n        with:\n          node-version: ${{ matrix.node }}\n"},
		nil, model.Project{Dir: ".", Ecosystem: "npm"})
	for _, tc := range []struct {
		source, text string
		valid        bool
	}{
		{"container_stage", "node:24.9.0", true}, // the images of the run decide this one, in ValidateRefs
		{"container_stage", "node:24", false}, {"container_stage", "node:22.1.0", false}, {"container_stage", "node:latest", false},
		{"setup_node", "22.4.0", true}, {"setup_node", "22", false}, {"setup_node", "24.1.0", false}, {"setup_node", "$(id)", false},
	} {
		edited := raw
		edited.Declarations = slices.Clone(raw.Declarations)
		changed := false
		for i := range edited.Declarations {
			if d := &edited.Declarations[i]; d.Source == tc.source && d.ResolvesTo != "" {
				d.ResolvesTo, changed = tc.text, true
			}
		}
		if !changed {
			t.Fatalf("no %s that stands for something", tc.source)
		}
		if err := Validate(edited, edited.Projects, harness(t)); (err == nil) != tc.valid {
			t.Errorf("%s %s: %v", tc.source, tc.text, err)
		}
	}
	// A row that names its version itself stands for nothing else.
	plain := captured(t, map[string]string{".nvmrc": "24.1.0"}, nil, model.Project{Dir: ".", Ecosystem: "npm"})
	plain.Declarations[0].ResolvesTo = "24.1.0"
	if Validate(plain, plain.Projects, harness(t)) == nil {
		t.Error("a version file that stands for something is accepted")
	}
}

// TestStatedSetupSteps: a setup step that names no single version, or that can be missing from what was
// read, leaves CI without an answer. A step of another runtime does not matter.
func TestStatedSetupSteps(t *testing.T) {
	const ci, lint = ".github/workflows/ci.yml", ".github/workflows/lint.yml"
	type versions struct{ action, a, b, c, other string }
	for runtime, v := range map[string]versions{
		"node":   {"actions/setup-node@v4", "20", "22", "24.1.0", "python"},
		"php":    {"shivammathur/setup-php@v2", "8.2", "8.3", "8.4.1", "node"},
		"python": {"actions/setup-python@v5", "3.9", "3.10", "3.12.1", "php"},
	} {
		step := "      - uses: " + v.action + "\n"
		with := func(value string) string {
			return step + "        with:\n          " + runtime + "-version: " + value + "\n"
		}
		job := func(steps string) string { return "jobs:\n  test:\n    steps:\n" + steps }
		list := func(values ...string) string { return "|\n            " + strings.Join(values, "\n            ") }
		none := []string{"ci  " + ci}
		for _, tc := range []struct {
			name, workflow, want string
			beside               []string // without the good workflow
			gap                  bool     // the workflow is named as not read in full
		}{
			{"one version in a block", job(with(list(v.b))), "ci " + v.b + " line " + ci, nil, false},
			{"two lines", job(with(list(v.a, v.b))), "", []string{"ci " + v.a + " " + v.b + " " + ci}, false},
			{"three lines, one of them exact", job(with(list(v.a, v.b, v.c))), "", []string{"ci " + v.a + " " + v.b + " " + v.c + " " + ci}, false},
			{"a list", job(with("[" + v.a + ", " + v.b + "]")), "", none, false},
			{"a range with a space", job(with("'>=" + v.a + " <" + v.b + "'")), "", []string{"ci >=" + v.a + " <" + v.b + " " + ci}, false},
			{"no input", job(step), "", none, false},
			{"another input", job(step + "        with:\n          cache: x\n"), "", none, false},
			{"no value", job(with("")), "", none, false},
			{"an alias as the value", "env:\n  V: &v " + v.a + "\n" + job(with("*v")), "", none, true},
			{"an alias as the inputs", "env: &w {" + runtime + "-version: " + v.a + "}\n" + job(step+"        with: *w\n"), "", none, true},
			{"merged inputs", "env: &w {" + runtime + "-version: " + v.a + "}\n" + job(step+"        with:\n          <<: *w\n"), "", none, true},
			{"an alias as the action", "env:\n  U: &u " + v.action + "\n" + job("      - uses: *u\n        with: {"+runtime+"-version: "+v.a+"}\n"), "", nil, true},
			{"an alias as the steps", "x: &s\n  - uses: " + v.action + "\n    with: {" + runtime + "-version: " + v.a + "}\njobs:\n  test:\n    steps: *s\n", "", nil, true},
			{"an alias as a step", "x: &s\n  uses: " + v.action + "\n  with: {" + runtime + "-version: " + v.a + "}\n" + job("      - *s\n"), "", nil, true},
			{"an alias as a job", "x: &j\n  steps:\n    - uses: " + v.action + "\njobs:\n  test: *j\n", "", nil, true},
			{"an alias as the image of a job", "x: &i " + runtime + ":" + v.a + "\njobs:\n  test:\n    container: *i\n    steps: []\n", "", nil, true},
			{"an alias that adds to a matrix", "x: &m [{v: '" + v.a + "'}]\njobs:\n  test:\n    strategy:\n      matrix:\n        v: ['" + v.b + "']\n        include: *m\n    steps:\n" + with("${{ matrix.v }}"), "", []string{"ci ${{ matrix.v }} " + ci}, true},
			{"an alias outside of the jobs", "on:\n  push: {paths: &p [src]}\n  pull_request: {paths: *p}\n" + job(with(v.b)), "ci " + v.b + " line " + ci, nil, false},
			{"a step of another runtime", job(with(v.b) + "      - uses: " + map[string]string{"node": "actions/setup-node@v4", "php": "shivammathur/setup-php@v2", "python": "actions/setup-python@v5"}[v.other] + "\n"), "ci " + v.b + " line " + ci, nil, false},
		} {
			t.Run(runtime+", "+tc.name, func(t *testing.T) {
				project := model.Project{Dir: ".", Ecosystem: ecosystemOf[runtime]}
				raw := captured(t, map[string]string{ci: tc.workflow, lint: workflow(runtime, v.b)}, nil, project)
				got := ask(raw, ".", runtime, "1.0.0")
				want, beside := tc.want, []string{"ci " + v.b + " " + lint}
				if want == "" {
					want = "floor 1.0.0 floor"
					beside = append(slices.Clone(tc.beside), beside...)
				} else {
					beside = []string{}
				}
				if said(got) != want || !slices.Equal(listed(got), beside) {
					t.Errorf("%q beside %q, want %q beside %q", said(got), listed(got), want, beside)
				}
				if gap := slices.Contains(raw.Limits, limitUnreadable+ci); gap != tc.gap {
					t.Errorf("the limits are %q", raw.Limits)
				}
				// A declaration names no line that the file does not state.
				for _, d := range raw.Declarations {
					for _, line := range d.Normalized {
						if !strings.Contains(tc.workflow+workflow(runtime, v.b), line) {
							t.Errorf("%q names the line %s", d.Declaration, line)
						}
					}
				}
			})
		}
	}
	// Java has no order. Its steps have the rows that name something, as before.
	raw, _ := captureJava(t, "maven", assessed, map[string]string{ci: "jobs:\n  a:\n    steps:\n      - uses: actions/setup-java@v5\n      - uses: actions/setup-java@v5\n        with: {java-version: [17, 21]}\n" +
		"      - uses: actions/setup-java@v5\n        with:\n          java-version: |\n            17\n            21\n"})
	steps := []string{}
	for _, d := range raw.Declarations {
		if d.Source == "setup_java" {
			steps = append(steps, d.Field+" "+d.Declaration+" "+d.Kind)
		}
	}
	if !slices.Equal(steps, []string{"with.java-version 17 21 unsupported_syntax"}) {
		t.Errorf("the steps of Java: %q", steps)
	}
}

// TestStatedGapClosesTheOrder: what was not read closes its place and each later one, for every language and
// place. A measured release and the floor are asked after it. A place before it keeps its version.
func TestStatedGapClosesTheOrder(t *testing.T) {
	const ci, unsafe = ".github/workflows/ci.yml", ".github/workflows/ci:test.yml"
	type files struct{ version, pin, image, line string }
	for runtime, v := range map[string]files{
		"node":   {".nvmrc", "18.19.0", "node:24", "22"},
		"php":    {".php-version", "8.1.2", "php:8.4-fpm", "8.3"},
		"python": {".python-version", "3.9.1", "python:3.13", "3.12"},
	} {
		stranger := map[string]string{"node": ".php-version", "php": ".python-version", "python": ".nvmrc"}[runtime]
		tag := strings.TrimSuffix(v.image[strings.Index(v.image, ":")+1:], "-fpm")
		image := func(file string) string { return "image " + tag + " line " + file }
		for _, tc := range []struct {
			name  string
			tree  map[string]string
			links []string
			want  string // "" is the floor
			limit string
		}{
			{"nothing is missing", map[string]string{"app/Dockerfile": "FROM " + v.image, ci: workflow(runtime, v.line)}, nil, image("app/Dockerfile"), ""},
			{"its version file is a link", map[string]string{"app/Dockerfile": "FROM " + v.image, ci: workflow(runtime, v.line)}, []string{"app/" + v.version}, "", limitUnreadable + "app/" + v.version},
			{"the version file above it is a link", map[string]string{"app/Dockerfile": "FROM " + v.image}, []string{v.version}, "", limitUnreadable + v.version},
			{"its version file is too large", map[string]string{"app/Dockerfile": "FROM " + v.image, "app/" + v.version: v.pin + "\n" + strings.Repeat("#\n", 1<<20)}, nil, "", limitUnreadable + "app/" + v.version},
			{"its own version file before a link above", map[string]string{"app/" + v.version: v.pin}, []string{v.version}, "pin " + v.pin + " exact app/" + v.version, ""},
			{"the version file of another runtime is a link", map[string]string{"app/Dockerfile": "FROM " + v.image}, []string{"app/" + stranger}, image("app/Dockerfile"), ""},
			{"an image file is a link, and CI has a version", map[string]string{ci: workflow(runtime, v.line)}, []string{"app/Dockerfile"}, "", limitUnreadable + "app/Dockerfile"},
			{"an image file above is a link, its own has a version", map[string]string{"app/Dockerfile": "FROM " + v.image}, []string{"Dockerfile"}, image("app/Dockerfile"), limitUnreadable + "Dockerfile"},
			{"an image file is a link, the version file is there", map[string]string{"app/" + v.version: v.pin}, []string{"app/Dockerfile"}, "pin " + v.pin + " exact app/" + v.version, limitUnreadable + "app/Dockerfile"},
			{"a workflow is a link", map[string]string{ci: workflow(runtime, v.line)}, []string{".github/workflows/b.yml"}, "", limitUnreadable + ".github/workflows/b.yml"},
			{"a workflow is a link, the image is there", map[string]string{"Dockerfile": "FROM " + v.image}, []string{ci}, image("Dockerfile"), limitUnreadable + ci},
			{"a workflow with a name that cannot be saved", map[string]string{unsafe: workflow(runtime, v.line), ci: workflow(runtime, v.line)}, nil, "", limitDiscovery},
			{"an image file with a name that cannot be saved", map[string]string{"Dockerfile.a:b": "FROM " + v.image, "Dockerfile": "FROM " + v.image}, nil, "", limitDiscovery},
			{"an image file whose name has a line break", map[string]string{"Dockerfile.a\nb": "FROM " + v.image, "Dockerfile": "FROM " + v.image}, nil, "", limitDiscovery},
			{"a version file beside such a name", map[string]string{"Dockerfile.a:b": "FROM " + v.image, v.version: v.pin}, nil, "pin " + v.pin + " exact " + v.version, limitDiscovery},
			{"another file with such a name", map[string]string{"a:b.yml": "a: 1", "Dockerfile": "FROM " + v.image}, nil, image("Dockerfile"), ""},
			{"a service is an alias", map[string]string{"compose.yml": "x: &x {image: '" + v.image + "'}\nservices:\n  a: *x\n  b:\n    image: " + v.image + "\n"}, nil, image("compose.yml"), ""},
			{"a service can get an image from a merge key", map[string]string{"compose.yml": "x: &x {image: '" + v.image + "'}\nservices:\n  a: {<<: *x}\n  b:\n    image: " + v.image + "\n"}, nil, image("compose.yml"), ""},
			{"an image is an alias", map[string]string{"compose.yml": "x: &x " + v.image + "\nservices:\n  a: {image: *x}\n  b:\n    image: " + v.image + "\n"}, nil, image("compose.yml"), ""},
			{"an alias of a service that has its image", map[string]string{"compose.yml": "x: &x {A: b}\nservices:\n  a: {image: '" + v.image + "', environment: *x}\n"}, nil, image("compose.yml"), ""},
		} {
			t.Run(runtime+", "+tc.name, func(t *testing.T) {
				root := t.TempDir()
				write := func(name, content string) {
					file := filepath.Join(root, filepath.FromSlash(name))
					if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
						t.Fatal(err)
					}
				}
				write("app/target.txt", v.pin+"\n")
				for name, content := range tc.tree {
					write(name, content)
				}
				for _, name := range tc.links {
					link := filepath.Join(root, filepath.FromSlash(name))
					if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
						t.Fatal(err)
					}
					if err := os.Symlink(filepath.Join(root, "app", "target.txt"), link); err != nil {
						t.Fatal(err)
					}
				}
				project := model.Project{Dir: "app", Ecosystem: ecosystemOf[runtime]}
				observed := []model.RuntimeObservation{{Project: "app", Environment: "production", Runtime: runtime, Version: v.pin, Flag: "--runtime-evidence", SHA256: strings.Repeat("a", 64)}}
				raw := capturedAt(t, root, observed, project)
				floor, measured := cmp.Or(tc.want, "floor 1.0.0 floor"), cmp.Or(tc.want, "measured "+v.pin+" exact")
				if strings.HasPrefix(tc.want, "pin "+v.pin+" exact ") { // the same release: the measured one is asked first
					measured = "measured " + v.pin + " exact"
				}
				if got := said(ask(capturedAt(t, root, nil, project), "app", runtime, "1.0.0")); got != floor {
					t.Errorf("nobody measured: %q, want %q", got, floor)
				}
				for _, lowest := range []string{"1.0.0", ""} {
					if got := said(ask(raw, "app", runtime, lowest)); got != measured {
						t.Errorf("with the floor %q: %q, want %q", lowest, got, measured)
					}
				}
				if want := []string{tc.limit}; tc.limit != "" && !slices.Equal(raw.Limits, want) || tc.limit == "" && len(raw.Limits) != 0 {
					t.Errorf("the limits are %q, want %q", raw.Limits, tc.limit)
				}
			})
		}
	}
}

// TestStatedGapInAManifestOrLock: composer.json and Pipfile.lock alone can name the version. Every other lock
// repeats what a manifest says, so a large one takes no answer away.
func TestStatedGapInAManifestOrLock(t *testing.T) {
	big := strings.Repeat("#\n", 1<<20)
	for _, tc := range []struct{ name, runtime, file, content, want string }{
		{"composer.json", "php", "composer.json", `{"require":[],"config":{"platform":{"php":"8.1.2"}}}`, ""},
		{"composer.lock", "php", "composer.lock", big, "image 8.4 line Dockerfile"},
		{"Pipfile.lock", "python", "Pipfile.lock", big, ""},
		{"uv.lock", "python", "uv.lock", big, "image 3.13 line Dockerfile"},
	} {
		image := map[string]string{"php": "FROM php:8.4\n", "python": "FROM python:3.13\n"}[tc.runtime]
		raw := captured(t, map[string]string{tc.file: tc.content, "Dockerfile": image}, nil, model.Project{Dir: ".", Ecosystem: ecosystemOf[tc.runtime]})
		if got := said(ask(raw, ".", tc.runtime, "")); got != tc.want || !slices.Contains(raw.Limits, limitUnreadable+tc.file) {
			t.Errorf("%s: %q, want %q, with the limits %q", tc.name, got, tc.want, raw.Limits)
		}
	}
	// The platform value of Composer was read, so a version file after it takes nothing away.
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "composer.json"), []byte(`{"config":{"platform":{"php":"8.1.2"}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("composer.json", filepath.Join(root, ".php-version")); err != nil {
		t.Fatal(err)
	}
	if got := said(ask(capturedAt(t, root, nil, model.Project{Dir: ".", Ecosystem: "php"}), ".", "php", "")); got != "pin 8.1.2 exact composer.json" {
		t.Errorf("the platform value beside a link: %q", got)
	}
}
