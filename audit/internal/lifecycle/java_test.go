package lifecycle

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/maven"
	"github.com/zazzcode/zazzles/audit/internal/platform"
)

const (
	updatesPage = "https://openjdk.org/projects/jdk-updates/"
	jdk8uPage   = "https://wiki.openjdk.org/display/jdk8u/Main"
	modelPage   = "https://openjdk.org/projects/jdk/"
)

// captureJava discovers one Java project of a target on disk and derives its rows. It also checks
// that the saved object validates and derives the same rows again.
func captureJava(t *testing.T, ecosystem string, at time.Time, tree map[string]string, levels ...maven.JavaLevel) (Raw, model.Runtimes) {
	t.Helper()
	dir := t.TempDir()
	for name, text := range tree {
		file := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	_, _, _, sites := platform.DiscoverRuntimes(dir)
	s := freshness.Embedded()
	raw, err := Discover(Input{Projects: []model.Project{{Dir: ".", Ecosystem: ecosystem}}, Steps: sites.Steps, Unreadable: sites.Unreadable,
		JavaLevels: map[int][]maven.JavaLevel{0: levels}, Files: files(tree), Schedule: s, AssessedAt: at, CapturedBy: "run"})
	if err != nil {
		t.Fatal(err)
	}
	if err := Validate(raw, raw.Projects, s); err != nil {
		t.Fatal(err)
	}
	rows, err := Derive(raw, s)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows.Summary {
		if r.Vendor != "not_read" || len(r.Sources) == 0 || r.Suggested != "" {
			t.Errorf("%s row states its vendor, its page and no suggestion: %+v", r.Environment, r)
		}
		for _, page := range r.Sources {
			if !strings.HasPrefix(page.URL, "https://openjdk.org/") && !strings.HasPrefix(page.URL, "https://wiki.openjdk.org/") || page.Retrieved == "" {
				t.Errorf("%s row links %+v", r.Environment, page)
			}
		}
	}
	return raw, rows
}

func rowLines(r model.RuntimeRow) []string {
	lines := []string{}
	for _, l := range r.Lines {
		lines = append(lines, l.Line)
	}
	return lines
}

func compilerLevel(text string) maven.JavaLevel {
	return maven.JavaLevel{File: "pom.xml", Line: 9, Field: "properties.maven.compiler.release", Text: text}
}

func TestJavaRowStatus(t *testing.T) {
	later := time.Date(2027, 4, 1, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		level, status, reason, page string
		at                          time.Time
		lines                       []string
	}{
		{"8", "supported", "upstream_only", jdk8uPage, assessed, []string{"8"}},
		{"26", "eol", "not_long_term", modelPage, later, []string{"26"}},
		{"22", "eol", "upstream_retired", updatesPage, assessed, []string{"22"}},
		{"41", "unknown", "line_newer_than_schedule", updatesPage, assessed, []string{"41"}},
		{"${corp.jdk}", "unknown", "unresolved", updatesPage, assessed, []string{}},
	} {
		_, rows := captureJava(t, "maven", tc.at, nil, compilerLevel(tc.level))
		if len(rows.Summary) != 1 {
			t.Fatalf("level %q: %d rows", tc.level, len(rows.Summary))
		}
		r := row(t, rows, ".", "project")
		if r.Runtime != "java" || r.Status != tc.status || !slices.Equal(r.Reasons, []string{tc.reason}) ||
			!slices.Equal(rowLines(r), tc.lines) || r.Sources[0].URL != tc.page || !slices.Contains(r.Limits, "image_java_not_read") ||
			!slices.Contains(r.Limits, "deployment_unobserved") {
			t.Errorf("level %q: %+v", tc.level, r)
		}
	}
	_, rows := captureJava(t, "maven", assessed, nil)
	if r := row(t, rows, ".", "project"); r.Status != "unknown" || !slices.Equal(r.Reasons, []string{"no_declaration"}) {
		t.Errorf("no declaration: %+v", r)
	}
	// A level that something unread can change keeps its text, and names no line. captureJava also
	// validates the saved declaration, whose text alone would be line 21.
	for text, open := range map[string]string{"": "parent_not_read", "21": "parent_not_read", "9": "unsupported_syntax"} {
		level := compilerLevel(text)
		level.Open = open
		raw, rows := captureJava(t, "maven", assessed, nil, level)
		if r := row(t, rows, ".", "project"); r.Status != "unknown" || !slices.Equal(r.Reasons, []string{"unresolved"}) || len(r.Lines) != 0 ||
			!slices.Contains(r.Limits, open) || raw.Declarations[0].Declaration != text {
			t.Errorf("open level %q: %+v %+v", text, r, raw.Declarations)
		}
		raw.Declarations[0].Normalized = []string{"21"}
		if Validate(raw, raw.Projects, freshness.Embedded()) == nil {
			t.Errorf("open level %q: a saved declaration that also names a line is accepted", text)
		}
	}
	// A level that is not known beside a known one: as in every runtime, the known line decides the
	// status, and the row says with a reason and a limit that a level is open.
	for text, status := range map[string]string{"17": "supported", "22": "eol"} {
		_, rows := captureJava(t, "maven", assessed, nil, compilerLevel(text), maven.JavaLevel{File: "jobs/pom.xml", Line: 3, Field: "parent", Open: "parent_not_read"})
		if r := row(t, rows, ".", "project"); r.Status != status || !slices.Equal(rowLines(r), []string{text}) || !slices.Contains(r.Reasons, "unresolved") ||
			!slices.Contains(r.Limits, "parent_not_read") {
			t.Errorf("an open level beside %s: %+v", text, r)
		}
	}
	// Modules of two levels are two floors: both lines, and no conflict.
	module := maven.JavaLevel{File: "worker/pom.xml", Line: 4, Field: "properties.java.version", Text: "21"}
	raw, rows := captureJava(t, "maven", assessed, nil, compilerLevel("1.8"), module, module)
	if r := row(t, rows, ".", "project"); r.Conflict || r.Governing != "floor" || !slices.Equal(rowLines(r), []string{"8", "21"}) || len(raw.Declarations) != 2 {
		t.Errorf("two modules: %+v", r)
	}
}

// TestJavaDeclarationForms: a form that Audit reads names its line, and any other states none,
// with the reason.
func TestJavaDeclarationForms(t *testing.T) {
	for _, tc := range []struct {
		source, text, kind string
		lines              []string
		limit              string
	}{
		{"maven_compiler", "1.8", "floor", []string{"8"}, ""},
		{"maven_compiler", "8", "floor", []string{"8"}, ""},
		{"maven_compiler", "8.0", "floor", []string{"8"}, ""},
		{"maven_compiler", "${corp.jdk}", "unresolved", nil, "variable_unresolved"},
		{"maven_compiler", "latest", "unsupported_syntax", nil, "unsupported_syntax"},
		{"gradle_toolchain", "JavaLanguageVersion.of(21)", "line", []string{"21"}, ""},
		{"gradle_toolchain", `JavaLanguageVersion.of("17")`, "line", []string{"17"}, ""},
		{"gradle_toolchain", "JavaLanguageVersion.of(libs.versions.jdk.get())", "unresolved", nil, "variable_unresolved"},
		{"gradle_compatibility", "JavaVersion.VERSION_1_8", "floor", []string{"8"}, ""},
		{"gradle_compatibility", "JavaVersion.VERSION_11", "floor", []string{"11"}, ""},
		{"gradle_compatibility", "'1.8'", "floor", []string{"8"}, ""},
		{"gradle_compatibility", "JavaVersion.current()", "unresolved", nil, "variable_unresolved"},
		{"java_version_file", "latest", "floating", nil, ""},
		{"java_version_file", "temurin-17.0.9+9", "exact", []string{"17"}, ""},
		{"sdkmanrc", "11.0.21-zulu", "exact", []string{"11"}, ""},
		{"setup_java", "8 11 17", "unsupported_syntax", nil, "unsupported_syntax"},
		{"azure_task", "1.17", "line", []string{"17"}, ""},
		{"azure_task", "$(jdk)", "unresolved", nil, "variable_unresolved"},
		{"azure_task", "default", "floating", nil, ""},
	} {
		n, known := normalizeText("java", tc.source, "", tc.text, freshness.Embedded())
		if !known || n.kind != tc.kind || !slices.Equal(n.lines, tc.lines) || tc.limit != "" && !slices.Contains(n.limits, tc.limit) {
			t.Errorf("%s %q: %+v, want %s %v %s", tc.source, tc.text, n, tc.kind, tc.lines, tc.limit)
		}
	}
}

func TestJavaPipelines(t *testing.T) {
	_, rows := captureJava(t, "maven", assessed, map[string]string{
		".github/workflows/verify.yaml": `
jobs:
  compile:
    strategy:
      matrix:
        jdk: [17, 21]
    steps:
      - uses: actions/setup-java@v5
        with:
          distribution: zulu
          java-version: ${{ matrix.jdk }}
`}, compilerLevel("17"))
	if r := row(t, rows, ".", "ci"); r.Conflict || r.Status != "supported" || !slices.Equal(rowLines(r), []string{"17", "21"}) || r.Governing != "exact" {
		t.Errorf("matrix: %+v", r)
	}
	raw, rows := captureJava(t, "maven", assessed, map[string]string{
		".github/workflows/file.yml": "jobs:\n  a:\n    steps:\n      - uses: actions/setup-java@v5\n        with: {java-version-file: .java-version}\n",
		".github/workflows/list.yml": "jobs:\n  b:\n    steps:\n      - uses: actions/setup-java@v5\n        with:\n          java-version: |\n            8\n            11\n",
		"ci/azure-pipelines.yml": `
stages:
- stage: Build
  jobs:
  - job: Package
    steps:
    - task: Gradle@3
      inputs: {jdkVersionOption: '1.11'}
    - task: Maven@4
      inputs: {javaHomeOption: Path, jdkVersionOption: '1.7'}
    - task: Bash@3
      inputs: {jdkVersionOption: '1.6'}
`,
		"azure-pipelines-nightly.yml": "steps: [\n"})
	want := map[string][]string{"file_reference": {}, "unsupported_syntax": {}, "upstream_only": {"11"}}
	for _, r := range rows.Summary {
		if r.Environment != "ci" {
			continue
		}
		lines, ok := want[r.Reasons[0]]
		if !ok || !slices.Equal(rowLines(r), lines) {
			t.Errorf("%s: %+v", r.Context, r)
		}
		delete(want, r.Reasons[0])
	}
	if len(want) != 0 {
		t.Errorf("rows missing: %v", want)
	}
	if !slices.Contains(raw.Limits, "runtime_declaration_unreadable:azure-pipelines-nightly.yml") {
		t.Errorf("limits %v", raw.Limits)
	}
	if i := slices.IndexFunc(raw.Declarations, func(d model.RuntimeDeclaration) bool { return d.Source == "azure_task" }); i < 0 ||
		raw.Declarations[i].Context != "ci/azure-pipelines.yml#Package" || raw.Declarations[i].Field != "inputs.jdkVersionOption" {
		t.Errorf("Azure task: %+v", raw.Declarations)
	}
}

func TestJavaVersionFiles(t *testing.T) {
	raw, rows := captureJava(t, "maven", assessed, map[string]string{
		".sdkmanrc": "# tools\njava=21.0.2-tem\nmaven=3.9.6\n", ".tool-versions": "nodejs 22.1.0\njava corretto-17.0.9.8.1 zulu-11\n"})
	if r := row(t, rows, ".", "local"); !r.Conflict || !slices.Equal(rowLines(r), []string{"17", "21"}) {
		t.Errorf("two tools that disagree: %+v", r)
	}
	if d := raw.Declarations[0]; d.File != ".sdkmanrc" || d.Line != 2 || d.Declaration != "21.0.2-tem" {
		t.Errorf("declaration %+v", d)
	}
	// A file of other tools states nothing.
	_, rows = captureJava(t, "maven", assessed, map[string]string{".tool-versions": "python 3.12.1\n", ".sdkmanrc": "gradle=8.5\n"})
	if len(rows.Summary) != 1 {
		t.Errorf("rows without a Java version: %+v", rows.Summary)
	}
}

// TestJavaProductVersion: the number beside a name that is not listed can be a product's, so a
// version file or a setup step that has one names no line and never makes a supported Java end of life.
func TestJavaProductVersion(t *testing.T) {
	const step = "jobs:\n  a:\n    steps:\n      - uses: actions/setup-java@v5\n        with: {java-version: 19-acmejdk}\n"
	for _, tc := range []struct {
		file, text, environment, declared string
		line                              int
	}{
		{".sdkmanrc", "gradle=8.5\njava=23.1.13.1+1-nik\n", "local", "23.1.13.1+1-nik", 2},
		{".tool-versions", "java mandrel-22.3.5.0-Final+java17\n", "local", "mandrel-22.3.5.0-Final+java17", 1},
		{".java-version", "graalvm-19.0.0\n", "local", "graalvm-19.0.0", 1},
		{".github/workflows/native.yml", step, "ci", "19-acmejdk", 5},
	} {
		raw, rows := captureJava(t, "maven", assessed, map[string]string{tc.file: tc.text}, compilerLevel("21"))
		if r := row(t, rows, ".", tc.environment); r.Status != "unknown" || !slices.Equal(r.Reasons, []string{"unsupported_syntax"}) || len(r.Lines) != 0 {
			t.Errorf("%s: %+v", tc.file, r)
		}
		if i := slices.IndexFunc(raw.Declarations, func(d model.RuntimeDeclaration) bool { return d.File == tc.file }); i < 0 ||
			raw.Declarations[i].Kind != "unsupported_syntax" || raw.Declarations[i].Line != tc.line || raw.Declarations[i].Declaration != tc.declared {
			t.Errorf("%s: %+v", tc.file, raw.Declarations)
		}
	}
}

func TestGradleLevels(t *testing.T) {
	raw, rows := captureJava(t, "jvm", assessed, map[string]string{"build.gradle.kts": `
// sourceCompatibility = JavaVersion.VERSION_1_7
/* toolchain { languageVersion = JavaLanguageVersion.of(6) } */
tasks.test { include("**/*Spec.class") }
java {
    toolchain {
        languageVersion.set(JavaLanguageVersion.of(24))
    }
    targetCompatibility = JavaVersion.VERSION_11
}
val launcher = javaToolchains.launcherFor { languageVersion = JavaLanguageVersion.of(26) }
`})
	r := row(t, rows, ".", "project")
	if r.Status != "eol" || r.Governing != "exact" || !slices.Equal(rowLines(r), []string{"24"}) ||
		!slices.Equal(r.Listed, []model.RuntimeListed{{Line: "11", Kind: "floor"}}) || raw.Declarations[0].Line != 7 {
		t.Errorf("toolchain and level: %+v %+v", r, raw.Declarations)
	}
	_, rows = captureJava(t, "gradle", assessed, map[string]string{"build.gradle": "sourceCompatibility = '1.8'\ntargetCompatibility 11 // later\n" +
		"include '**/*.java'\n"})
	if r := row(t, rows, ".", "project"); r.Conflict || r.Governing != "floor" || !slices.Equal(rowLines(r), []string{"8", "11"}) {
		t.Errorf("two levels: %+v", r)
	}
	_, rows = captureJava(t, "gradle", assessed, map[string]string{"build.gradle": "java { toolchain { languageVersion = JavaLanguageVersion.of(rootProject.jdk) } }\n"})
	if r := row(t, rows, ".", "project"); r.Status != "unknown" || !slices.Contains(r.Limits, "variable_unresolved") {
		t.Errorf("expression: %+v", r)
	}
}

// TestJavaVersionFilesOfOtherTools: a version file that names no Java does not end the walk up, and
// the nearest one that names it does.
func TestJavaVersionFilesOfOtherTools(t *testing.T) {
	service := []model.Project{{Dir: "apps/billing", Ecosystem: "maven"}}
	for _, tc := range []struct{ name, text, file, line string }{
		{".tool-versions", "nodejs 22.1.0\n", ".java-version", "17"},
		{".sdkmanrc", "gradle=8.5\n", ".java-version", "17"},
		{".tool-versions", "java 21.0.2\n", "apps/billing/.tool-versions", "21"},
	} {
		raw := capture(t, service, map[string]string{"apps/billing/" + tc.name: tc.text, ".java-version": "17"}, freshness.Embedded())
		if len(raw.Declarations) != 1 || raw.Declarations[0].File != tc.file || !slices.Equal(raw.Declarations[0].Normalized, []string{tc.line}) {
			t.Errorf("%s %q: %+v", tc.name, tc.text, raw.Declarations)
		}
	}
}

// TestGradlePlaces: a level is read where a plain script sets it. The name of a setting in other
// code is recorded at its line without a level, and a name inside a text or a comment is nothing.
func TestGradlePlaces(t *testing.T) {
	const quotes = `"""`
	for _, tc := range []struct{ script, want string }{
		{"java {\n  toolchain {\n    languageVersion = JavaLanguageVersion.of(21)\n  }\n}", "3 java.toolchain.languageVersion 21"},
		{"java.toolchain { languageVersion.set(JavaLanguageVersion.of(21)) }", "1 java.toolchain.languageVersion 21"},
		{"java.toolchain.languageVersion = JavaLanguageVersion.of(21)", "1 java.toolchain.languageVersion 21"},
		{"plugins { id 'java' }\njava.sourceCompatibility = '11'", "2 java.sourceCompatibility 11"},
		{"java { targetCompatibility = 11; sourceCompatibility = 9 }", "1 java.targetCompatibility 11, 1 java.sourceCompatibility 9"},
		{"// it's\nsourceCompatibility 11 // later", "2 sourceCompatibility 11"},
		// Texts and comments.
		{`throw new GradleException("set sourceCompatibility = 7")`, ""},
		{"println 'targetCompatibility 7'", ""},
		{"description = '''\nsourceCompatibility = 7\n'''", ""},
		{"val help = " + quotes + "\n java { \"sourceCompatibility\" }\ntargetCompatibility = 7\n" + quotes + "\njava.sourceCompatibility = 11", "5 java.sourceCompatibility 11"},
		{"def files = '''/*'''\nsourceCompatibility = 11", "2 sourceCompatibility 11"},
		{"include '**/*.java'\nsourceCompatibility = 11 /* sourceCompatibility = 7 */", "2 sourceCompatibility 11"},
		// Other places.
		{"subprojects {\n  sourceCompatibility = 7\n}", "2 sourceCompatibility open"},
		{"allprojects { java { toolchain { languageVersion = JavaLanguageVersion.of(7) } } }", "1 languageVersion open"},
		{"sourceCompatibility = 11\ncompileTestJava { sourceCompatibility = 7 }", "1 sourceCompatibility 11, 2 sourceCompatibility open"},
		{"tasks.withType(JavaCompile) {\n  options.release = 7\n}", "2 options.release open"},
		{"if (old) sourceCompatibility = 7", "1 sourceCompatibility open"},
		{"if (old) { sourceCompatibility = 7 }", "1 sourceCompatibility open"},
		{"configure(\n  sourceCompatibility = 7\n)", "2 sourceCompatibility open"},
		{"'java' { sourceCompatibility = 7 }", "1 sourceCompatibility open"},
		{"subprojects\n{\n  sourceCompatibility = 7\n}", "3 sourceCompatibility open"},
		// A condition or a loop whose body stands on the next line.
		{"if (legacy)\n  sourceCompatibility = 7\nelse\n\n  sourceCompatibility = 21", "2 sourceCompatibility open, 5 sourceCompatibility open"},
		{"if (legacy) {\n  println 'old'\n} else if (jdks.any { it > 8 }) // note\n  targetCompatibility = 7", "4 targetCompatibility open"},
		{"for (v in [7, 9])\n  sourceCompatibility = v\nwhile (pending())\n  targetCompatibility = 9", "2 sourceCompatibility open, 4 targetCompatibility open"},
		{"if (legacy) println('old')\nsourceCompatibility = 11", "2 sourceCompatibility 11"},
		{"if (legacy)\n  println('old')\nsourceCompatibility = 11", "3 sourceCompatibility 11"},
		{"if (legacy) {\n  println 'old'\n}\nsourceCompatibility = 11", "4 sourceCompatibility 11"},
		{"notif (legacy)\nsourceCompatibility = 11", "2 sourceCompatibility 11"},
		// Code that only reads a level sets none.
		{"sourceCompatibility = 11\nprintln sourceCompatibility\njar { manifest { attributes('Target': targetCompatibility) } }", "1 sourceCompatibility 11"},
		{"assert java.sourceCompatibility == JavaVersion.VERSION_11\njava.targetCompatibility = 11", "2 java.targetCompatibility 11"},
		{"java.toolchain.languageVersion.get()\nval sourceCompatibility: String by project", ""},
		{"subprojects {\n  sourceCompatibility '7'\n  targetCompatibility legacyLevel\n}", "2 sourceCompatibility open, 3 targetCompatibility open"},
		{"allprojects {\n  sourceCompatibility = \n    7\n}", "2 sourceCompatibility open"},
		// Other forms.
		{"java {\n  setSourceCompatibility(7)\n}", "2 setSourceCompatibility open"},
		{"kotlin { jvmToolchain(7) }", "1 jvmToolchain open"},
		// Kotlin has a languageVersion of its own, which is no Java level. In a toolchain it is Java's.
		{"kotlin {\n  compilerOptions {\n    languageVersion.set(KotlinVersion.KOTLIN_2_0)\n  }\n}\njava.sourceCompatibility = 11", "6 java.sourceCompatibility 11"},
		{"kotlin { jvmToolchain { languageVersion.set(JavaLanguageVersion.of(7)) } }", "1 languageVersion open"},
		{"java.toolchain.languageVersion.set(\n  JavaLanguageVersion.of(7))", "1 languageVersion open"},
	} {
		raw, _ := captureJava(t, "gradle", assessed, map[string]string{"build.gradle": tc.script})
		var got []string
		for _, d := range raw.Declarations {
			line := "open"
			if len(d.Normalized) > 0 {
				line = d.Normalized[0]
			} else if d.Kind != "unresolved" || !slices.Equal(d.Limits, []string{"unsupported_syntax"}) {
				t.Errorf("%q: %+v", tc.script, d)
			}
			got = append(got, fmt.Sprintf("%d %s %s", d.Line, d.Field, line))
		}
		slices.Sort(got)
		want := strings.Split(tc.want, ", ")
		slices.Sort(want)
		if strings.Join(got, ", ") != strings.Join(want, ", ") {
			t.Errorf("%q: %q, want %q", tc.script, got, want)
		}
	}
}

// TestGradleLevelFromAnother: a level that takes the value of another one is one open setting; the
// name in its value is none.
func TestGradleLevelFromAnother(t *testing.T) {
	raw, rows := captureJava(t, "gradle", assessed, map[string]string{"build.gradle": "java {\n  sourceCompatibility = 21\n  targetCompatibility = sourceCompatibility\n}\n"})
	r := row(t, rows, ".", "project")
	if r.Status != "supported" || !slices.Equal(rowLines(r), []string{"21"}) || !slices.Contains(r.Reasons, "unresolved") || len(raw.Declarations) != 2 ||
		!slices.Contains(r.Limits, "variable_unresolved") || slices.Contains(r.Limits, "unsupported_syntax") {
		t.Errorf("%+v %+v", r, raw.Declarations)
	}
}

// TestJavaNeedsItsSchedule: on a snapshot without Java, as older bundles hold, a Java project has
// no rows, and another project beside it keeps its own.
func TestJavaNeedsItsSchedule(t *testing.T) {
	raw := capture(t, []model.Project{{Dir: ".", Ecosystem: "maven"}, {Dir: "web", Ecosystem: "npm"}},
		map[string]string{"web/.nvmrc": "24", ".java-version": "8"}, harness(t))
	if len(raw.Projects) != 1 || raw.Projects[0].Ecosystem != "npm" || len(raw.Declarations) != 1 {
		t.Errorf("projects %+v declarations %+v", raw.Projects, raw.Declarations)
	}
}
