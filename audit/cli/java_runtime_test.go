package cli

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/schema"
)

const levelPom = `<project>
  <modelVersion>4.0.0</modelVersion>
  <groupId>org.acme</groupId><artifactId>ledger</artifactId><version>4</version>
  <properties><maven.compiler.release>8</maven.compiler.release></properties>
</project>
`

// javaRun audits a target with a Maven project without dependencies at the root, on a schedule
// snapshot, and returns the bundle.
func javaRun(t *testing.T, s *freshness.Snapshot, at time.Time, code int, more map[string]string, flags ...string) string {
	t.Helper()
	useSnapshot(t, s)
	dir := t.TempDir()
	target, out := filepath.Join(dir, "ledger"), filepath.Join(dir, "out")
	if more["pom.xml"] == "" {
		more["pom.xml"] = levelPom
	}
	for name, text := range more {
		file := filepath.Join(target, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mavenScanner(t, nil, 128)
	env := testEnv()
	env.Now = func() time.Time { return at }
	env.packageTransport = failingTransport(t)
	expect(t, code, env, append([]string{"run", "--target", target, "--out", out}, flags...)...)
	if err := os.RemoveAll(target); err != nil {
		t.Fatal(err)
	}
	return out
}

// TestJavaRuntimeRow audits a project that states only its compiler level, and follows its one
// row through every output and a later replay without the network.
func TestJavaRuntimeRow(t *testing.T) {
	const page = "https://wiki.openjdk.org/display/jdk8u/Main"
	at := time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC)
	out := javaRun(t, freshness.Embedded(), at, 0, map[string]string{})
	captured := findings(t, out).Runtimes
	if captured == nil || len(captured.Summary) != 1 {
		t.Fatalf("runtimes %+v", captured)
	}
	row := captured.Summary[0]
	if row.Runtime != "java" || row.Ecosystem != "maven" || row.Environment != "project" || row.Status != "supported" || row.Vendor != "not_read" ||
		!slices.Equal(row.Reasons, []string{"upstream_only"}) || len(row.Lines) != 1 || row.Lines[0].Line != "8" ||
		!slices.Equal(row.Sources, []model.RuntimeSource{{URL: page, Retrieved: "2026-12-26"}}) {
		t.Errorf("row %+v", row)
	}
	if _, err := schema.ValidateBundle(out, recommendationEvaluator); err != nil {
		t.Error(err)
	}
	for name, want := range map[string][]string{
		"report.html": {`<a href="` + page + `">`, "read 2026-12-26", "vendor not read", "properties.maven.compiler.release"},
		"digest.md":   {"`java` lifecycle `supported`", "vendor not read", page + " (read 2026-12-26)"},
	} {
		text := string(get(t, filepath.Join(out, name)))
		for _, part := range want {
			if !strings.Contains(text, part) {
				t.Errorf("%s lacks %q", name, part)
			}
		}
		if strings.Contains(text, "level that is not known") {
			t.Errorf("%s says that a level is open", name)
		}
		if strings.Contains(text, "support of the Java version") || strings.Contains(text, "endoflife.date") {
			t.Errorf("%s says that the Java version is not read, or names a third party", name)
		}
	}
	queried := expect(t, 0, testEnv(), "query", "runtime", "--bundle", out, "--runtime", "java").stdout
	for _, part := range []string{`"vendor":"not_read"`, `"sources":[{"url":"` + page + `","retrieved":"2026-12-26"}]`} {
		if !strings.Contains(queried, part) {
			t.Errorf("query lacks %s: %s", part, queried)
		}
	}
	// Another build with another schedule, a year later: the rows stay. A report states the time
	// at which it was written, so the bytes are compared at the first clock.
	useSnapshot(t, loadSnapshotFile(t, harnessSchedulePath))
	replay := func(at time.Time) string {
		dest := filepath.Join(t.TempDir(), "replay")
		expect(t, 0, replayEnv(t, at), "ingest", "--raw", filepath.Join(out, "raw"), "--out", dest)
		return dest
	}
	if got := findings(t, replay(at.AddDate(1, 0, 0))).Runtimes; !reflect.DeepEqual(got, captured) {
		t.Errorf("a later replay gives %+v, want %+v", got, captured)
	}
	sameRun(t, out, replay(at))
}

// modulePom is a module of the parent org.acme:fleet:2 at ../pom.xml.
func modulePom(name, body string) string {
	return "<project><modelVersion>4.0.0</modelVersion><parent><groupId>org.acme</groupId><artifactId>fleet</artifactId><version>2</version></parent>" +
		"<artifactId>" + name + "</artifactId>" + body + "</project>"
}

// fleetPom is that parent. It states level 17.
const fleetPom = `<project>
<modelVersion>4.0.0</modelVersion><groupId>org.acme</groupId><artifactId>fleet</artifactId><version>2</version><packaging>pom</packaging>
<properties><maven.compiler.release>17</maven.compiler.release></properties>
<modules><module>routes</module><module>drivers</module></modules>
</project>
`

// TestJavaOpenLevelInText: a line beside a level that is not known is not stated as the whole
// answer, also in the texts that show no reasons.
func TestJavaOpenLevelInText(t *testing.T) {
	out := javaRun(t, freshness.Embedded(), fixedTime, 0, map[string]string{"pom.xml": fleetPom, "routes/pom.xml": modulePom("routes", ""),
		"drivers/pom.xml": modulePom("drivers", "<properties><maven.compiler.release>${env.LEVEL}</maven.compiler.release></properties>")})
	if row := runtimeRow(t, findings(t, out), ".", "project", ""); row.Status != "supported" || !slices.Equal(rowLines(row), []string{"17"}) {
		t.Fatalf("row %+v", row)
	}
	for name, want := range map[string]string{
		"digest.md":  "lines `17`, and a level that is not known (`unresolved`), status from ",
		"summary.md": "`java` `supported` (1 `supported` of 1 row), with a level that is not known in 1 row.",
	} {
		if !strings.Contains(string(get(t, filepath.Join(out, name))), want) {
			t.Errorf("%s lacks %q", name, want)
		}
	}
	// The text of another runtime stays as it is.
	for runtime, want := range map[string]bool{"java": true, "python": false} {
		row := model.RuntimeRow{Runtime: runtime, Lines: []model.RuntimeLine{{Line: "17"}}, Reasons: []string{"unresolved"}}
		if row.OpenLevel() != want {
			t.Errorf("%s: an open level is %t, want %t", runtime, !want, want)
		}
	}
	// A row without a line is unknown, and there is no known line that the open level stands beside.
	if row := (model.RuntimeRow{Runtime: "java", Status: "unknown", Reasons: []string{"unresolved"}}); row.OpenLevel() {
		t.Error("a row without a line has an open level beside a known one")
	}
	if !strings.Contains(queryUsage, "--runtime "+strings.Join(runtimeNames, "|")+"]") {
		t.Errorf("the usage of query does not list the runtimes %v", runtimeNames)
	}
}

// TestJavaLevelWithSuppliedInventory: a parent in the repository is read for a project with a
// supplied inventory too, also when no project of the run is resolved by Audit.
func TestJavaLevelWithSuppliedInventory(t *testing.T) {
	useSnapshot(t, freshness.Embedded())
	document := get(t, filepath.Join(suppliedData, "small.json"))
	for _, supplied := range [][]string{{"routes"}, {".", "routes", "drivers"}} {
		target, out := t.TempDir(), filepath.Join(t.TempDir(), "out")
		put(t, filepath.Join(target, "pom.xml"), []byte(fleetPom))
		for _, name := range []string{"routes", "drivers"} {
			put(t, filepath.Join(target, name, "pom.xml"), []byte(modulePom(name, "")))
		}
		args := []string{"run", "--target", target, "--out", out}
		for _, dir := range supplied {
			args = append(args, "--java-inventory", dir+"="+suppliedInventory(t, document))
		}
		mavenScanner(t, cleanScan("org.example:text@1.2", "org.example:io@3.0"), 0)
		invoke(releaseLists(t, nil), args...)
		f := findings(t, out)
		row := runtimeRow(t, f, "routes", "project", "")
		if d := rowDeclarations(f, row); row.Status != "supported" || !slices.Equal(rowLines(row), []string{"17"}) || len(d) != 1 || d[0].File != "pom.xml" ||
			d[0].Line != 3 || d[0].Binding != "inherited" {
			t.Errorf("supplied %v: %+v %+v", supplied, row, d)
		}
	}
}

// TestOlderBundleWithoutJava: a bundle whose snapshot has no Java replays on a build that has it,
// and its Java project still has no row.
func TestOlderBundleWithoutJava(t *testing.T) {
	out := javaRun(t, loadSnapshotFile(t, harnessSchedulePath), fixedTime, exitNotClean, map[string]string{
		"web/package.json": `{"name":"web","version":"1.0.0"}`, "web/package-lock.json": `{"lockfileVersion":3,"packages":{}}`, "web/.nvmrc": "24.1.0"})
	captured := findings(t, out).Runtimes
	if captured == nil || slices.ContainsFunc(captured.Summary, func(r model.RuntimeRow) bool { return r.Runtime == "java" }) {
		t.Fatalf("runtimes %+v", captured)
	}
	useSnapshot(t, freshness.Embedded())
	replay := filepath.Join(t.TempDir(), "replay")
	expect(t, exitNotClean, replayEnv(t, fixedTime.AddDate(0, 1, 0)), "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay)
	if got := findings(t, replay).Runtimes; !reflect.DeepEqual(got, captured) {
		t.Errorf("replay %+v, want %+v", got, captured)
	}
}

// TestPipelineLeavesOtherProjects: an Azure pipeline changes the output of a project without Java
// no more than any other YAML file, which the usage scan counts, also when Audit cannot read it. A
// Java project names such a file.
func TestPipelineLeavesOtherProjects(t *testing.T) {
	large := "steps: []\n" + strings.Repeat("#", runtimeDeclarationLimit)
	for name, pipeline := range map[string]string{"large": large, "broken": "steps: [\n", "read": "steps:\n- task: Maven@4\n  inputs: {jdkVersionOption: '1.7'}\n"} {
		run := func(file string) string {
			return nodeFixtureRun(t, "node-floor", func(target string) { put(t, filepath.Join(target, file), []byte(pipeline)) })
		}
		out, plain := run("azure-pipelines.yml"), run("other-pipelines.yml")
		for _, file := range []string{"findings.json", "report.html", "summary.md", "digest.md"} {
			if string(get(t, filepath.Join(out, file))) != string(get(t, filepath.Join(plain, file))) {
				t.Errorf("%s: the pipeline changes %s", name, file)
			}
		}
	}
	java := findings(t, javaRun(t, freshness.Embedded(), fixedTime, 0, map[string]string{"azure-pipelines.yml": large}))
	if !slices.Contains(java.Runtimes.Limits, "runtime_declaration_unreadable:azure-pipelines.yml") {
		t.Errorf("a Java project with a pipeline that is too large: %v", java.Runtimes.Limits)
	}
}

// TestJavaMeasuredRelease: a record with what java -version printed gives an observed row, also in
// the form that Java 8 prints and for the first release of a line. An alias, a product's version and
// a text with other characters are refused.
func TestJavaMeasuredRelease(t *testing.T) {
	at := time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC)
	for version, line := range map[string]string{"1.8.0_402": "8", "17.0.9": "17", "11.0.9.1": "11", "25": "25", "21+35": "21"} {
		record := observationRecord(t, t.TempDir(), "java.json", ".", "java", version)
		f := findings(t, javaRun(t, freshness.Embedded(), at, 0, map[string]string{}, "--runtime-evidence", record))
		row := runtimeRow(t, f, ".", "observed:production", "")
		if d := rowDeclarations(f, row); len(d) != 1 || d[0].Declaration != version || d[0].Kind != "exact" || d[0].Binding != "observed" ||
			!slices.Equal(rowLines(row), []string{line}) || row.Status != "supported" || row.Vendor != "not_read" || len(row.Sources) != 1 {
			t.Errorf("%s: observed row %+v %+v", version, row, d)
		}
		if project := runtimeRow(t, f, ".", "project", ""); !slices.Equal(project.Limits, []string{"image_java_not_read"}) {
			t.Errorf("%s: a measured release leaves the project row with %v", version, project.Limits)
		}
	}
	for _, version := range []string{"latest", "17.0.9 ", "21 35", "17.0.9+<b>", "graalvm-22.3.1+java17", "24.2.0.0-mandrel", "21.0.4-acmejdk"} {
		record := observationRecord(t, t.TempDir(), "java.json", ".", "java", version)
		javaRun(t, freshness.Embedded(), at, 2, map[string]string{}, "--runtime-evidence", record)
	}
}
