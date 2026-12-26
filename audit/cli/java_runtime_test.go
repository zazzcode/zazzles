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
func javaRun(t *testing.T, s *freshness.Snapshot, at time.Time, code int, more map[string]string) string {
	t.Helper()
	useSnapshot(t, s)
	dir := t.TempDir()
	target, out := filepath.Join(dir, "ledger"), filepath.Join(dir, "out")
	more["pom.xml"] = levelPom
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
	expect(t, code, env, "run", "--target", target, "--out", out)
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
