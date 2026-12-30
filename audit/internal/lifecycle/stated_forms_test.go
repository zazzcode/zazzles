package lifecycle

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// What a form does to its place. Whatever names a runtime, or can name one, leaves a declaration or a limit.
const (
	states = "states a version"
	opens  = "names no single version, so it leaves a trace and its place states nothing"
	other  = "is no source, so another file of the place counts"
)

// formVersions are the names in the tables below: {r} is the runtime, {a} its line in the form, {b} the line
// that another file of the same place names.
var formVersions = map[string]map[string]string{
	"node":   {"{r}": "node", "{R}": "NODE", "{a}": "18", "{b}": "24", "{action}": "actions/setup-node", "{Action}": "Actions/Setup-Node"},
	"php":    {"{r}": "php", "{R}": "PHP", "{a}": "8.1", "{b}": "8.4", "{action}": "shivammathur/setup-php", "{Action}": "ShivamMathur/Setup-PHP"},
	"python": {"{r}": "python", "{R}": "PYTHON", "{a}": "3.9", "{b}": "3.13", "{action}": "actions/setup-python", "{Action}": "Actions/Setup-Python"},
}

func fill(runtime, text string) string {
	for name, value := range formVersions[runtime] {
		text = strings.ReplaceAll(text, name, value)
	}
	return strings.ReplaceAll(text, "{digest}", "sha256:"+strings.Repeat("0a", 32))
}

// checkForm reads a tree in which file has the form, beside the good files of the same place that name {b}.
// place is the one that answers when they count.
func checkForm(t *testing.T, runtime, class, place, file string, tree, good map[string]string) {
	t.Helper()
	project := model.Project{Dir: ".", Ecosystem: ecosystemOf[runtime]}
	filled := map[string]string{}
	for name, content := range tree {
		filled[name] = fill(runtime, content)
	}
	a, b := formVersions[runtime]["{a}"], formVersions[runtime]["{b}"]
	want := "floor 1.0.0 floor"
	if class == states {
		want = place + " " + a + " line " + file
	}
	if got := said(ask(captured(t, filled, nil, project), ".", runtime, "1.0.0")); got != want {
		t.Errorf("alone %q, want %q", got, want)
	}
	for name, content := range good {
		filled[name] = fill(runtime, content)
	}
	raw := captured(t, filled, nil, project)
	got := ask(raw, ".", runtime, "1.0.0")
	row := slices.ContainsFunc(raw.Declarations, func(d model.RuntimeDeclaration) bool {
		return d.File == file && !slices.Contains(d.Normalized, b)
	})
	limit := slices.Contains(raw.Limits, limitUnreadable+file)
	if class == other {
		if got.Version != b || got.Place != place || row || limit {
			t.Errorf("%q with a row %t and the limits %q, want %s %s and no trace", said(got), row, raw.Limits, place, b)
		}
		return
	}
	if said(got) != "floor 1.0.0 floor" {
		t.Errorf("beside a good file %q, want the floor", said(got))
	}
	if !row && !limit {
		t.Error("no declaration and no limit names the file")
	}
}

// TestImageForms has the ordinary ways to write the reference of an image, for each runtime, in a Dockerfile, a
// Compose service and the job of a workflow.
func TestImageForms(t *testing.T) {
	forms := map[string][]string{
		states: {
			"{r}:{a}", "library/{r}:{a}", "docker.io/{r}:{a}", "docker.io/library/{r}:{a}", "{r}:{a}-slim", "{r}:{a}@{digest}",
			"registry.example/{r}:{a}", "registry.example:5000/{r}:{a}", "registry.example:5000/library/{r}:{a}-slim", "localhost/{r}:{a}",
			"public.ecr.aws/docker/library/{r}:{a}", "mirror.example/dockerhub/library/{r}:{a}",
			"{r}:${V:-{a}}", "{r}:${V-{a}}", "{r}:${V:-{a}}-slim", "${REG:-docker.io}/{r}:{a}", "registry.example:5000/{r}:${V:-{a}}", "${IMAGE:-{r}:{a}}",
			"${IMAGE:-registry.example:5000/{r}:{a}}",
		},
		opens: {
			// An image of an organization has a version number of its own.
			"shop/{r}:{a}", "shop/{r}:1.2.0", "docker.io/shop/{r}:{a}", "registry.example/team/{r}:{a}", "registry.example:5000/team/{r}:{a}", "registry.example/library/team/{r}:{a}", "registry.example/mylibrary/{r}:{a}", "shop/{r}", "shop/{r}:${V:?set it}",
			// The version is not there, or stands in a variable without a value.
			"{r}", "{r}:latest", "{r}@{digest}", "registry.example:5000/{r}", "{r}:$V", "{r}:${V}", "{r}:${V}-slim", "{r}:{a}${V}", "{r}:${V:?set_it}", "{r}:${V?set_it}",
			"{r}:${V:?a/b@c:d}", "{r}:${V:+{a}}", "{r}:${V+{a}}", "{r}:${V:-${W}}", "{r}:${V:-${W:-{a}}}", "{r}:${V:?${W:-x:y}}", "{r}:{a}-${OS:?os:x}",
			"registry.example:5000/{r}:${V:?set:it}", "{r}:${V:?x}@{digest}", "{r}:${V", "{R}:{a}",
			// The registry or the name stands in a variable, so it can be the image of the runtime.
			"$REG/{r}:{a}", "${REG}/{r}:{a}", "${REG:?set_it}/{r}:{a}", "${REG:+registry.example/}{r}:{a}", "${IMAGE}", "$IMAGE", "${IMAGE}:{a}", "${IMAGE:?set_it}", "${PREFIX}{r}:{a}",
			"{r}${V:+:$V}", "registry.example/${NAME}:{a}",
			// No image has the name of a local path.
			"/home/me/{r}:{a}", "/home/me/{r}:${V}",
		},
		other: {
			"shop/base:{a}", "{r}js:{a}", "{r}/base:{a}", "shop/base:${V}", "shop/base:${V:?{r}:{a}}", "shop/base:${V:-${W}}", "${REG}/base:{a}", "ubuntu:24.04", "registry.example:5000/base:{a}",
		},
	}
	for runtime := range formVersions {
		for class, list := range forms {
			for _, form := range list {
				t.Run(runtime+" Dockerfile "+form, func(t *testing.T) {
					checkForm(t, runtime, class, PlaceImage, "Dockerfile", map[string]string{"Dockerfile": "FROM " + form + "\n"}, map[string]string{"Dockerfile.dev": "FROM {r}:{b}\n"})
				})
				t.Run(runtime+" Compose "+form, func(t *testing.T) {
					checkForm(t, runtime, class, PlaceImage, "compose.yaml", map[string]string{"compose.yaml": "services:\n  web:\n    image: \"" + form + "\"\n"}, map[string]string{"Dockerfile": "FROM {r}:{b}\n"})
				})
				t.Run(runtime+" job "+form, func(t *testing.T) {
					class := class
					if class == states && strings.Contains(form, "$") {
						class = opens // a workflow has no such defaults
					}
					checkForm(t, runtime, class, PlaceCI, ".github/workflows/a.yml", map[string]string{".github/workflows/a.yml": "jobs:\n  a:\n    container: '" + form + "'\n    steps: []\n"},
						map[string]string{".github/workflows/b.yml": workflow(runtime, "{b}")})
				})
			}
		}
	}
}

// TestSourceForms has the ordinary ways to write what stands around an image or a version.
func TestSourceForms(t *testing.T) {
	const compose, docker, ci = "compose.yaml", "Dockerfile", ".github/workflows/a.yml"
	steps := func(rest string) string { return "jobs:\n  a:\n" + rest }
	step := "    steps:\n      - uses: {action}@v4\n        with:\n          {r}-version: "
	const twoStages = "two files that disagree, one of them with an earlier stage"
	for _, tc := range []struct{ name, class, file, content string }{
		// With build, image names the result.
		{"the image is the result of a build", other, compose, "services:\n  web:\n    build: .\n    image: shop/{r}:1.2.0\n"},
		{"the result of a build has the name of the runtime", other, compose, "services:\n  web:\n    build: {context: .}\n    image: {r}:{a}\n"},
		{"the result of a build has a name in a variable", other, compose, "services:\n  web:\n    build: .\n    image: ${IMAGE}\n"},
		{"the result of a build is an alias", other, compose, "x: &i {r}:{a}\nservices:\n  web:\n    build: .\n    image: *i\n"},
		{"the build stands in a merged block", other, compose, "x: &x {build: .}\nservices:\n  web:\n    <<: *x\n    image: shop/{r}:1.2.0\n"},
		{"the image and the build stand in a merged block", other, compose, "x: &x {build: ., image: 'shop/{r}:1.2.0'}\nservices:\n  web:\n    <<: *x\n"},
		{"the image stands in a merged block, the build does not", other, compose, "x: &x {image: 'shop/{r}:1.2.0'}\nservices:\n  web:\n    <<: *x\n    build: .\n"},
		{"a build without a value", states, compose, "services:\n  web:\n    build:\n    image: {r}:{a}\n"},
		{"a build that Compose takes away", states, compose, "services:\n  web:\n    build: !reset null\n    image: {r}:{a}\n"},
		{"a build of another service", opens, compose, "services:\n  a:\n    build: .\n  b:\n    image: shop/{r}:1.2.0\n"},
		// Shared settings.
		{"a merged block without an image", other, compose, "x: &x {restart: always}\nservices:\n  web:\n    <<: *x\n    build: .\n"},
		{"a merged block without an image and no build", other, compose, "x: &x {restart: always}\nservices:\n  web:\n    <<: *x\n"},
		{"a list of merged blocks without an image", other, compose, "x: &x {restart: always}\ny: &y {init: true}\nservices:\n  web:\n    <<: [*x, *y]\n"},
		{"a merged block with an image", states, compose, "x: &x {image: '{r}:{a}'}\nservices:\n  web:\n    <<: *x\n"},
		{"the second merged block has an image", states, compose, "x: &x {restart: always}\ny: &y {image: '{r}:{a}'}\nservices:\n  web:\n    <<: [*x, *y]\n"},
		{"a merged block with a merged block", states, compose, "x: &x {image: '{r}:{a}'}\ny: &y {<<: *x}\nservices:\n  web:\n    <<: *y\n"},
		{"a merged block with the image of another product", other, compose, "services:\n  a: &a\n    image: confluentinc/cp-kafka:7.6.0\n  b:\n    <<: *a\n    hostname: b\n"},
		{"a merged block with an image of the organization", opens, compose, "x: &x {image: 'shop/{r}:{a}'}\nservices:\n  web:\n    <<: *x\n"},
		{"a merged block with an image that can be any", opens, compose, "x: &x {image: '${IMAGE}'}\nservices:\n  web:\n    <<: *x\n"},
		{"the image of a service goes before the one of a merged block", states, compose, "x: &x {image: '{r}:{b}'}\nservices:\n  web:\n    <<: *x\n    image: {r}:{a}\n"},
		{"a merged block that holds itself", other, compose, "services:\n  web: &w\n    <<: *w\n"},
		{"a merged block that is no block", opens, compose, "x: &x text\nservices:\n  web:\n    <<: *x\n"},
		{"a service that is an alias without an image", other, compose, "x: &x {restart: always}\nservices:\n  web: *x\n"},
		{"a service that is an alias with an image", states, compose, "x: &x {image: '{r}:{a}'}\nservices:\n  web: *x\n"},
		{"merged services", opens, compose, "x: &x\n  web: {image: '{r}:{a}'}\nservices:\n  <<: *x\n"},
		{"a list of merged services", opens, compose, "x: &x\n  web: {image: '{r}:{a}'}\nservices:\n  <<: [*x]\n"},
		{"all services are an alias", opens, compose, "x: &x\n  web: {image: '{r}:{a}'}\nservices: *x\n"},
		{"an image that is an alias", states, compose, "x: &x '{r}:{a}'\nservices:\n  web: {image: *x}\n"},
		{"an alias of an image of another product", other, compose, "x: &x shop/base:{a}\nservices:\n  web: {image: *x}\n"},
		{"an alias of an image that is no text", opens, compose, "x: &x {name: '{r}:{a}'}\nservices:\n  web: {image: *x}\n"},
		{"an image that is no text", opens, compose, "services:\n  web:\n    image: {name: '{r}:{a}'}\n"},
		{"an image with a tag of Compose", opens, compose, "services:\n  web:\n    image: !override {r}:{a}\n"},
		{"an image without a value", other, compose, "services:\n  web:\n    image:\n"},
		{"two services of one name", opens, compose, "services:\n  web: {image: '{r}:{a}'}\n  web: {image: '{r}:{b}'}\n"},
		{"two images of one service", opens, compose, "services:\n  web:\n    image: {r}:{a}\n    image: {r}:{b}\n"},
		{"services without the key", states, "docker-compose.yml", "web:\n  image: {r}:{a}\n"},
		{"a file without services", other, compose, "version: '3'\nvolumes: {data: {}}\n"},

		// Dockerfiles.
		{twoStages, states, docker, "FROM {r}:{a}\n"},
		{"an earlier stage and a last stage without a version", opens, docker, "FROM {r}:{b} AS build\nFROM {r}:${V}-slim\n"},
		{"an earlier stage and an image of the organization", opens, docker, "FROM {r}:{b} AS build\nFROM shop/{r}:1.2.0\n"},
		{"an earlier stage and a last stage that can be any image", opens, docker, "FROM {r}:{b} AS build\nFROM ${BASE}\n"},
		{"a stage of a stage that can be any image", opens, docker, "FROM ${BASE} AS base\nFROM base\n"},
		{"a reference in quotes", opens, docker, "FROM \"{r}:{a}\"\n"},
		{"a tag in quotes", opens, docker, "FROM {r}:\"{a}\"\n"},
		{"an option that is not known", opens, docker, "FROM --other=x {r}:{a}\n"},
		{"a platform apart from its option", opens, docker, "FROM --platform linux/amd64 {r}:{a}\n"},
		{"a comment after the image", opens, docker, "FROM {r}:{a} # the runtime\n"},
		{"a template", opens, docker, "FROM {{ image }}\n"},
		{"a default over two lines", states, docker, "ARG V={a}\nFROM \\\n  {r}:${V} \\\n  AS app\n"},
		{"a default in quotes", states, docker, "ARG V=\"{a}\"\nFROM {r}:${V}\n"},
		{"a name and a version as defaults", states, docker, "ARG IMAGE={r}\nARG V={a}\nFROM ${IMAGE}:${V}\n"},
		{"a default of another default", states, docker, "ARG A={a}\nARG V=$A\nFROM {r}:$V\n"},
		{"a default that loses its value", opens, docker, "ARG V={a}\nARG V=$X\nFROM {r}:$V\n"},
		{"a default that cannot be read", opens, docker, "ARG V={a}\nARG V=${X:?set}\nFROM {r}:$V\n"},
		{"a comment after a default", states, docker, "ARG V={a} # the version, not x-y=1\nFROM {r}:$V\n"},
		{"options beside a default", states, docker, "ARG V={a}\nARG OPTIONS=\"--a=1 --b-c=2\"\nFROM --platform=$BUILDPLATFORM {r}:$V\n"},
		{"a default whose name stands in quotes", opens, docker, "ARG V={a}\nARG \"V={b}\"\nFROM {r}:$V\n"},
		{"another escape character", states, docker, "#escape=`\nFROM nginx AS web\nCOPY . C:\\\nFROM {r}:{a}\n"},
		{"a text for a command in the shell", states, docker, "FROM nginx AS web\nRUN bash -c 'read x <<< \"$Y\"' && cat <<<x\nFROM {r}:{a}\n"},
		{"files copied from an image", other, docker, "FROM nginx\nCOPY --from={r}:{a} /x /x\n"},

		// Workflows.
		{"a workflow named as a Compose file", states, ".github/workflows/docker-compose.yml", steps(step + "'{a}'\n")},
		{"a workflow named compose", states, ".github/workflows/compose.yml", steps(step + "'{a}'\n")},
		{"a workflow named as a Compose file with an environment", states, ".github/workflows/compose.prod.yaml", steps(step + "'{a}'\n")},
		{"a workflow named as a Dockerfile", states, ".github/workflows/dockerfile.yml", steps(step + "'{a}'\n")},
		{"an action in capital letters", states, ci, steps("    steps:\n      - uses: {Action}@v4\n        with: {{r}-version: '{a}'}\n")},
		{"an action in quotes", states, ci, steps("    steps:\n      - uses: '{action}@v4 '\n        with: {{r}-version: '{a}'}\n")},
		{"an action without a release", states, ci, steps("    steps:\n      - uses: {action}\n        with: {{r}-version: '{a}'}\n")},
		{"an input in capital letters", opens, ci, steps("    steps:\n      - uses: {action}@v4\n        with: {{R}-VERSION: '{a}'}\n")},
		{"two versions of one input", opens, ci, steps(step + "'{a}'\n          {r}-version: '{b}'\n")},
		{"a job whose name cannot be saved", opens, ci, "jobs:\n  a job:\n    steps:\n      - uses: {action}@v4\n        with: {{r}-version: '{a}'}\n"},
		{"the image of a job whose name cannot be saved", opens, ci, "jobs:\n  a job:\n    container: {r}:{a}\n"},
		{"the image of a job from a matrix", opens, ci, steps("    container: {r}:${{ matrix.v }}\n")},
		{"the image of a job is an expression", opens, ci, steps("    container:\n      image: ${{ matrix.image }}\n")},
		{"no image of a job", other, ci, steps("    container:\n    steps: []\n")},
		{"a service of a job", other, ci, steps("    services:\n      web: {image: '{r}:{a}'}\n    steps: []\n")},
	} {
		for runtime := range formVersions {
			t.Run(runtime+", "+tc.name, func(t *testing.T) {
				place, good := PlaceImage, map[string]string{"Dockerfile.dev": "FROM {r}:{b}\n"}
				if tc.name == twoStages {
					good["Dockerfile.dev"] = "FROM {r}:{b} AS deps\nFROM {r}:{b}\n"
				}
				if strings.HasPrefix(tc.file, ".github/") {
					place, good = PlaceCI, map[string]string{".github/workflows/z.yml": workflow(runtime, "{b}")}
				}
				if strings.HasPrefix(tc.name, "an earlier stage and") {
					good = nil // the file has the good version itself
				}
				checkForm(t, runtime, tc.class, place, tc.file, map[string]string{tc.file: tc.content}, good)
			})
		}
	}
}

// TestMatrixForms: a matrix states the version only when Audit reads all of its values.
func TestMatrixForms(t *testing.T) {
	const ci = ".github/workflows/a.yml"
	for _, tc := range []struct{ name, class, matrix string }{
		{"one value", states, "v: ['{a}']"},
		{"one value, and include adds something else", states, "v: ['{a}']\n        include: [{v2: x}]"},
		{"one value, and include is an expression", opens, "v: ['{a}']\n        include: ${{ fromJson(needs.a.outputs.x) }}"},
		{"one value, and an entry of include is an expression", opens, "v: ['{a}']\n        include: ['${{ fromJson(needs.a.outputs.x) }}']"},
		{"one value, and include is a block", opens, "v: ['{a}']\n        include: {v: '{b}'}"},
		{"one value, and include adds one", opens, "v: ['{a}']\n        include: [{v: '{b}'}]"},
		{"only include", opens, "include: [{v: '{a}'}]"},
		{"an expression as the list", opens, "v: ${{ fromJson('[1]') }}"},
		{"an expression in the list", opens, "v: ['{a}', '${{ env.V }}']"},
		{"an expression as the matrix", opens, "${{ fromJson(needs.a.outputs.x) }}"},
	} {
		for runtime := range formVersions {
			t.Run(runtime+", "+tc.name, func(t *testing.T) {
				content := "jobs:\n  a:\n    strategy:\n      matrix:\n        " + tc.matrix + "\n    steps:\n      - uses: {action}@v4\n        with: {{r}-version: '${{ matrix.v }}'}\n"
				checkForm(t, runtime, tc.class, PlaceCI, ci, map[string]string{ci: content}, map[string]string{".github/workflows/z.yml": workflow(runtime, "{b}")})
			})
		}
	}
}

// TestBuildArguments: Compose can pass another value for an ARG than the default in the Dockerfile. Then the
// default says nothing about the image. Every other argument leaves it alone.
func TestBuildArguments(t *testing.T) {
	const compose = "compose.yaml"
	const plain = "ARG V={a}\nFROM {r}:$V\n"
	build := func(rest string) string { return "services:\n  web:\n    build:\n      context: .\n" + rest }
	args := func(rest string) string { return build("      args:" + rest + "\n") }
	for _, tc := range []struct{ name, class, compose, docker string }{
		{"a block", opens, args("\n        V: '{b}'"), plain},
		{"a number", opens, args(" {V: 7}"), plain},
		{"a list", opens, args("\n        - V={b}"), plain},
		{"a value of the environment", opens, args(" [V]"), plain},
		{"a name without a value", opens, args(" {V: }"), plain},
		{"a variable", opens, args(" {V: '${V}'}"), plain},
		{"a variable with another default", opens, args(" {V: '${V:-{b}}'}"), plain},
		{"the form with braces", opens, args(" {V: '{b}'}"), "ARG V={a}\nFROM {r}:${V}-slim\n"},
		{"a default in the image", opens, args(" {V: '{b}'}"), "ARG V\nFROM {r}:${V:-{a}}\n"},
		{"a default of another default", opens, args(" {A: '{b}'}"), "ARG A={a}\nARG V=$A\nFROM {r}:$V\n"},
		{"two stages", opens, args(" {V: '{b}'}"), "ARG V={a}\nFROM {r}:$V AS base\nFROM base\n"},
		{"the whole image", opens, args(" {V: '{r}:{b}'}"), "ARG V={r}:{a}\nFROM $V\n"},
		{"the name of a stage", opens, args(" {V: other}"), "ARG V=base\nFROM {r}:{a} AS base\nFROM nginx AS other\nFROM $V\n"},
		{"the registry", opens, args(" {V: registry.example/team}"), "ARG V=docker.io\nFROM $V/{r}:{a}\n"},
		{"args that are an alias", opens, "x: &x {V: '{b}'}\n" + args(" *x"), plain},
		{"merged args", opens, "x: &x {V: '{b}'}\n" + args(" {<<: *x, W: x}"), plain},
		{"a list of merged args", opens, "x: &x {V: '{b}'}\ny: &y {W: x}\n" + args(" {<<: [*y, *x]}"), plain},
		{"args in a merged build", opens, "x: &x {args: {V: '{b}'}}\n" + build("      <<: *x\n"), plain},
		{"a build that is an alias", opens, "x: &x {context: ., args: {V: '{b}'}}\nservices:\n  web:\n    build: *x\n", plain},
		{"a build in a merged service", opens, "x: &x {build: {context: ., args: {V: '{b}'}}}\nservices:\n  web:\n    <<: *x\n", plain},
		{"a service that is an alias", opens, "x: &x {build: {context: ., args: {V: '{b}'}}}\nservices:\n  web: *x\n", plain},
		{"a list with an alias", opens, "x: &x V={b}\n" + args(" [*x]"), plain},
		{"a tag of Compose", opens, args(" !override {V: '{b}'}"), plain},
		{"services without the key", opens, "web:\n  build:\n    context: .\n    args: {V: '{b}'}\n", plain},
		{"a variable as the name", opens, args(" ['${N}={b}']"), plain},
		{"args that are an expression", opens, args(" ${ARGS}"), plain},
		{"args that are merged with a text", opens, "x: &x text\n" + args(" {<<: *x}"), plain},
		{"one name twice", opens, args("\n        V: '{a}'\n        V: '{b}'"), plain},

		{"another name", states, args(" {UID: '1000', TZ: '${TZ}'}"), plain},
		{"another name in a list", states, args(" [UID=1000, GID]"), plain},
		{"a name that starts the same", states, args(" {VERSION: '{b}'}"), plain},
		{"the same value", states, args(" {V: '{a}'}"), plain},
		{"the same value without quotes", states, args(" {V: {a}}"), plain},
		{"another value without quotes", opens, args(" {V: {b}}"), plain},
		{"the same value in a list", states, args(" [V={a}]"), plain},
		{"the same value as a default", states, args(" {V: '${V:-{a}}'}"), plain},
		{"a name that the Dockerfile does not declare", states, args(" {V: '{b}'}"), "FROM {r}:${V:-{a}}\n"},
		{"a name after the image", states, args(" {V: '{b}'}"), "FROM {r}:{a}\nARG V=1\n"},
		{"no args", states, args(""), plain},
		{"args that Compose takes away", states, args(" !reset null"), plain},
		{"a build that is a path", states, "services:\n  web:\n    build: .\n", plain},
	} {
		for runtime := range formVersions {
			t.Run(runtime+", "+tc.name, func(t *testing.T) {
				// The Compose file stands above the Dockerfile or beside it.
				for _, dir := range []string{"", "app/"} {
					raw := captured(t, map[string]string{compose: fill(runtime, tc.compose), dir + "Dockerfile": fill(runtime, tc.docker)}, nil,
						model.Project{Dir: "app", Ecosystem: ecosystemOf[runtime]})
					want := "floor 1.0.0 floor"
					if tc.class == states {
						want = PlaceImage + " " + formVersions[runtime]["{a}"] + " line " + dir + "Dockerfile"
					}
					if got := said(ask(raw, "app", runtime, "1.0.0")); got != want {
						t.Errorf("%q, want %q, limits %q", got, want, raw.Limits)
					}
					row := slices.ContainsFunc(raw.Declarations, func(d model.RuntimeDeclaration) bool { return strings.Contains(d.Declaration, "$") })
					if tc.class == opens && !row && !slices.Contains(raw.Limits, limitUnreadable+dir+"Dockerfile") {
						t.Errorf("no trace: %q", raw.Limits)
					}
				}
			})
		}
	}
	// A Compose file that was not read can pass any argument.
	for runtime := range formVersions {
		raw := captured(t, map[string]string{compose: "a: 1\n---\nb: 2\n", "app/Dockerfile": fill(runtime, plain)}, nil, model.Project{Dir: "app", Ecosystem: ecosystemOf[runtime]})
		if got := said(ask(raw, "app", runtime, "1.0.0")); got != "floor 1.0.0 floor" {
			t.Errorf("%s, a Compose file that was not read: %q", runtime, got)
		}
	}
}

// TestNearestVersionFile: the nearest directory with a version file governs, also when the file names no version.
func TestNearestVersionFile(t *testing.T) {
	for runtime, v := range map[string]struct {
		file, above string
		open        []string
	}{
		"node":   {".nvmrc", "18.19.0", []string{"lts/*", "node", ">=18", "", "# nothing\n"}},
		"php":    {".php-version", "8.1.2", []string{"8", "system", ">=8.1", "", "# nothing\n"}},
		"python": {".python-version", "3.9.10", []string{"3", "system", ">=3.9", "", "# nothing\n"}},
	} {
		for _, open := range v.open {
			for _, above := range []string{"", "apps/"} {
				raw := captured(t, map[string]string{"apps/web/" + v.file: open, above + v.file: v.above}, nil, model.Project{Dir: "apps/web", Ecosystem: ecosystemOf[runtime]})
				if got := said(ask(raw, "apps/web", runtime, "1.0.0")); got != "floor 1.0.0 floor" {
					t.Errorf("%s %q: %q", runtime, open, got)
				}
			}
		}
		raw := captured(t, map[string]string{v.file: v.above}, nil, model.Project{Dir: "apps/web", Ecosystem: ecosystemOf[runtime]})
		if got := said(ask(raw, "apps/web", runtime, "1.0.0")); got != "pin "+v.above+" exact "+v.file {
			t.Errorf("%s, a file above: %q", runtime, got)
		}
	}
}

// TestLockWithSeveralLines: a lock states a version when all of its rows for the project name the same line. Of a
// version file the first row counts.
func TestLockWithSeveralLines(t *testing.T) {
	targets := func(specs ...string) string {
		out := "[metadata]\n"
		for _, spec := range specs {
			out += "[[metadata.targets]]\nrequires_python = \"" + spec + "\"\n"
		}
		return out
	}
	for name, tc := range map[string]struct {
		files map[string]string
		want  string
	}{
		"one line":              {map[string]string{"pdm.lock": targets("==3.9.*")}, "pin 3.9 line pdm.lock"},
		"one line twice":        {map[string]string{"pdm.lock": targets("==3.9.*", "==3.9.*")}, "pin 3.9 line pdm.lock"},
		"two lines":             {map[string]string{"pdm.lock": targets("==3.9.*", "==3.12.*")}, "image 3.13 line Dockerfile"},
		"a line and a range":    {map[string]string{"pdm.lock": targets("==3.9.*", ">=3.10")}, "image 3.13 line Dockerfile"},
		"a range and a line":    {map[string]string{"pdm.lock": targets(">=3.10", "==3.9.*")}, "image 3.13 line Dockerfile"},
		"a range beside a lock": {map[string]string{"uv.lock": "requires-python = \">=3.9\"\n", "Pipfile.lock": `{"_meta":{"requires":{"python_version":"3.12"}}}`}, "pin 3.12 line Pipfile.lock"},
		"a version file":        {map[string]string{".python-version": "3.9\n3.12\n"}, "pin 3.9 line .python-version"},
	} {
		tree := maps.Clone(tc.files)
		tree["Dockerfile"] = "FROM python:3.13\n"
		raw := captured(t, tree, nil, model.Project{Dir: ".", Ecosystem: "python"})
		if got := said(ask(raw, ".", "python", "")); got != tc.want {
			t.Errorf("%s: %q, want %q", name, got, tc.want)
		}
	}
}

// TestImagesOfADirectory: each file of the nearest directory with an image of the runtime gives one answer, and all
// of them have to name one line. Else the images state nothing, and CI is asked.
func TestImagesOfADirectory(t *testing.T) {
	const served = "FROM {r}:{a} AS build\nFROM nginx:1.27\n"
	service := func(image string) string { return "services:\n  web:\n    image: " + image + "\n" }
	for _, tc := range []struct {
		name   string
		files  map[string]string
		want   string // "" when CI answers
		beside []string
	}{
		{"a page that nginx serves, and a development image", map[string]string{"Dockerfile": served, "Dockerfile.dev": "FROM {r}:{b}\n"}, "", []string{"image {r}:{a} Dockerfile", "image {r}:{b} Dockerfile.dev"}},
		{"a page that nginx serves, and a service", map[string]string{"Dockerfile": served, "compose.yaml": service("{r}:{b}")}, "", []string{"image {r}:{a} Dockerfile", "image {r}:{b} compose.yaml"}},
		{"a page that nginx serves, and a service of the same line", map[string]string{"Dockerfile": served, "compose.yaml": service("{r}:{a}-slim")}, "image {a} line Dockerfile", []string{}},
		{"a page that nginx serves, and a development image of the same line", map[string]string{"Dockerfile": served, "Dockerfile.dev": "FROM {r}:{a}\n"}, "image {a} line Dockerfile", []string{}},
		{"two pages that nginx serves", map[string]string{"Dockerfile": served, "Dockerfile.admin": "FROM {r}:{b} AS build\nFROM nginx\n"}, "", []string{"image {r}:{a} Dockerfile", "image {r}:{b} Dockerfile.admin"}},
		{"one file with two stages", map[string]string{"Dockerfile": "FROM {r}:{a} AS build\nFROM {r}:{b}\n"}, "image {b} line Dockerfile", []string{"image {r}:{a} Dockerfile"}},
		{"two files with two stages, and the last ones agree", map[string]string{"Dockerfile": "FROM {r}:{a} AS build\nFROM {r}:{b}\n", "Dockerfile.dev": "FROM {r}:{b}\n"}, "image {b} line Dockerfile", []string{"image {r}:{a} Dockerfile"}},
		{"build stages that disagree", map[string]string{"Dockerfile": "FROM {r}:{a} AS a\nFROM {r}:{b} AS b\nFROM nginx\n"}, "", []string{"image {r}:{a} Dockerfile", "image {r}:{b} Dockerfile"}},
		{"build stages that agree", map[string]string{"Dockerfile": "FROM {r}:{a} AS a\nFROM {r}:{a}-slim AS b\nFROM nginx\n"}, "image {a} line Dockerfile", []string{}},
		{"an image without a version that builds", map[string]string{"Dockerfile": "FROM {r}:latest AS build\nFROM nginx\n", "Dockerfile.dev": "FROM {r}:{b}\n"}, "", []string{"image {r}:latest Dockerfile", "image {r}:{b} Dockerfile.dev"}},
		{"an image without a version that runs", map[string]string{"Dockerfile": served, "compose.yaml": service("{r}:latest")}, "", []string{"image {r}:{a} Dockerfile", "image {r}:latest compose.yaml"}},
		{"an image of the organization that runs", map[string]string{"Dockerfile": served, "compose.yaml": service("shop/{r}:{a}")}, "", []string{"image {r}:{a} Dockerfile", "image docker.io/shop/{r}:{a} compose.yaml"}},
		{"two services that disagree", map[string]string{"compose.yaml": service("{r}:{a}") + "  worker:\n    image: {r}:{b}\n"}, "", []string{"image {r}:{a} compose.yaml", "image {r}:{b} compose.yaml"}},
		{"a service that is built", map[string]string{"Dockerfile": served, "compose.yaml": "services:\n  web:\n    build: .\n    image: {r}:{b}\n"}, "image {a} line Dockerfile", []string{}},
		{"a nearer directory", map[string]string{"app/Dockerfile": served, "Dockerfile": "FROM {r}:{b}\n"}, "image {a} line app/Dockerfile", []string{"image {r}:{b} Dockerfile"}},
		{"a nearer directory that disagrees", map[string]string{"app/Dockerfile": served, "app/Dockerfile.dev": "FROM {r}:{b}\n", "Dockerfile": "FROM {r}:{b}\n"}, "",
			[]string{"image {r}:{a} app/Dockerfile", "image {r}:{b} Dockerfile", "image {r}:{b} app/Dockerfile.dev"}},
		{"a nearer directory without the runtime", map[string]string{"app/Dockerfile": "FROM nginx\n", "app/compose.yaml": service("nginx"), "Dockerfile": served}, "image {a} line Dockerfile", []string{}},
	} {
		for runtime := range formVersions {
			t.Run(runtime+", "+tc.name, func(t *testing.T) {
				const ci = ".github/workflows/ci.yml"
				ciLine := map[string]string{"node": "22", "php": "8.3", "python": "3.12"}[runtime]
				tree := map[string]string{ci: workflow(runtime, ciLine)}
				for name, content := range tc.files {
					tree[name] = fill(runtime, content)
				}
				raw := captured(t, tree, nil, model.Project{Dir: "app", Ecosystem: ecosystemOf[runtime]})
				got := ask(raw, "app", runtime, "")
				want, beside := fill(runtime, tc.want), []string{}
				for _, text := range tc.beside {
					beside = append(beside, fill(runtime, text))
				}
				if want == "" {
					want = "ci " + ciLine + " line " + ci
				} else {
					beside = append(beside, "ci "+ciLine+" "+ci)
				}
				if said(got) != want || !slices.Equal(listed(got), beside) || len(raw.Limits) != 0 {
					t.Errorf("%q beside %q, want %q beside %q, limits %q", said(got), listed(got), want, beside, raw.Limits)
				}
			})
		}
	}
}

// TestNumberInBuildArguments: Compose reads a value without quotes as a number and writes it again. Only a number that
// stays the same text is the value of the file.
func TestNumberInBuildArguments(t *testing.T) {
	for _, tc := range []struct{ runtime, value, want string }{
		{"node", "18", "image 18 line Dockerfile"}, {"node", "18.12", "image 18.12 line Dockerfile"}, {"node", "18.1.0", "image 18.1.0 exact Dockerfile"},
		{"node", "18.0", ""}, {"node", "018", ""}, {"node", "020", ""}, {"node", "18.10", ""},
		{"php", "8.4", "image 8.4 line Dockerfile"}, {"php", "8.0", ""}, {"python", "3.13", "image 3.13 line Dockerfile"}, {"python", "3.10", ""},
		{"python", "'3.10'", "image 3.10 line Dockerfile"},
	} {
		text := strings.Trim(tc.value, "'")
		raw := captured(t, map[string]string{"Dockerfile": "ARG V=" + text + "\nFROM " + tc.runtime + ":$V\n",
			"compose.yaml": "services:\n  web:\n    build:\n      context: .\n      args:\n        V: " + tc.value + "\n"}, nil, model.Project{Dir: ".", Ecosystem: ecosystemOf[tc.runtime]})
		if got := said(ask(raw, ".", tc.runtime, "")); got != tc.want {
			t.Errorf("%s %s: %q, want %q", tc.runtime, tc.value, got, tc.want)
		}
	}
}

// TestManyImagesReplay: a run that had to cut its rows replays, also when Compose builds some of the images.
// The checks of a replay are in captured.
func TestManyImagesReplay(t *testing.T) {
	for runtime := range formVersions {
		services := "services:\n"
		for i := range 5 {
			services += fmt.Sprintf("  a%d:\n    build: .\n    image: shop/{r}:%d\n  b%d:\n    image: {r}:{a}\n", i, i, i)
		}
		var projects []model.Project
		for i := range 210 {
			projects = append(projects, model.Project{Dir: fmt.Sprintf("p%03d", i), Ecosystem: ecosystemOf[runtime]})
		}
		tree := map[string]string{"compose.yaml": fill(runtime, services), "Dockerfile": fill(runtime, strings.Repeat("FROM {r}:{a}\n", 6))}
		raw := captured(t, tree, nil, projects...)
		if len(raw.Declarations) != declarationCap || !slices.Contains(raw.Limits, limitDeclarations) {
			t.Errorf("%s: %d rows, limits %q", runtime, len(raw.Declarations), raw.Limits)
		}
	}
}

// TestLongVersionInAMatrix: a release that no publisher has does not end the run.
func TestLongVersionInAMatrix(t *testing.T) {
	const ci = ".github/workflows/ci.yml"
	for runtime, version := range map[string]string{"node": "22.1.", "php": "8.4.", "python": "3.13."} {
		content := "jobs:\n  a:\n    strategy:\n      matrix:\n        v: ['" + version + strings.Repeat("9", 300) + "']\n    steps:\n      - uses: {action}@v4\n        with: {{r}-version: '${{ matrix.v }}'}\n"
		raw := captured(t, map[string]string{ci: fill(runtime, content)}, nil, model.Project{Dir: ".", Ecosystem: ecosystemOf[runtime]})
		line := VersionLine(runtime, version+"0")
		if got := said(ask(raw, ".", runtime, "")); got != "ci "+line+" line "+ci {
			t.Errorf("%s: %q", runtime, got)
		}
	}
}
