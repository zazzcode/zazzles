package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/inventory"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/cyclonedx"
	"github.com/zazzcode/zazzles/audit/internal/parse/maven"
	"github.com/zazzcode/zazzles/audit/internal/schema"
)

const mavenConfigLimit = "osv-scanner.toml beside pom.xml can suppress advisories"

const suppliedData = "../testdata/maven/supplied"

const (
	limitScopes = "the supplied inventory has no development mark that Audit can use; all packages are reported as production"
	limitMarked = "the packages that the build marked with `cdx:maven:package:test` in the supplied inventory are reported as development, and all others as production"
	limitPath   = "1 package is not reached from the project through the packages of the supplied inventory; it has no path, and whether the project itself needs it is not known"
	limitPaths  = " packages are not reached from the project through the packages of the supplied inventory; they have no path, and whether the project itself needs them is not known"
)

func limitSupplied(document []byte) string {
	return "the inventory `bom.json` was supplied by the owner, SHA-256 `" + digest(document) + "`; Audit cannot tell whether it belongs to this revision"
}

// gradleTarget is a directory with Gradle files only.
func gradleTarget(t *testing.T) string {
	t.Helper()
	target := filepath.Join(t.TempDir(), "shop")
	put(t, filepath.Join(target, "build.gradle"), []byte("throw new GradleException('Audit runs no build')\n"))
	put(t, filepath.Join(target, "settings.gradle"), nil)
	return target
}

// suppliedInventory writes a document outside the target and returns its path.
func suppliedInventory(t *testing.T, data []byte) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "bom.json")
	put(t, file, data)
	return file
}

// releaseLists answers for the release lists of these packages and refuses every other request.
func releaseLists(t *testing.T, releases map[string][]string) Env {
	t.Helper()
	lists := map[string]string{}
	for name, versions := range releases {
		lists[maven.Central+releaseList(name)] = *releaseListText(versions...)
	}
	env := testEnv()
	refuse := failingTransport(t)
	env.packageTransport = adviceTransport(func(r *http.Request) (*http.Response, error) {
		if text, ok := lists[r.URL.String()]; ok {
			return releaseReply([]byte(text))
		}
		return refuse.RoundTrip(r)
	})
	return env
}

// These are the packages of gradle.json with an advisory. Each list is a part of the real one.
var gradleReleases = map[string][]string{
	"commons-io:commons-io":               {"2.6", "2.7", "2.13.0", "2.14.0", "2.15.0"},
	"org.apache.commons:commons-lang3":    {"3.17.0", "3.18.0", "3.19.0"},
	"org.apache.commons:commons-text":     {"1.8", "1.9", "1.10.0", "1.11.0"},
	"org.apache.logging.log4j:log4j-api":  {"2.24.3", "2.25.4", "2.25.5", "3.0.0-beta3"},
	"org.apache.logging.log4j:log4j-core": {"2.24.3", "2.25.3", "2.25.4", "3.0.0-beta3"},
}

// cleanScan is OSV-Scanner's answer when it examined these packages, such as "g:a@1", without a finding.
func cleanScan(ids ...string) []byte {
	var rows []string
	for _, id := range ids {
		name, version, _ := strings.Cut(id, "@")
		rows = append(rows, fmt.Sprintf(`{"package":{"name":%q,"version":%q,"ecosystem":"Maven"}}`, name, version))
	}
	return []byte(`{"results":[{"source":{"path":"bom.cdx.json","type":"sbom"},"packages":[` + strings.Join(rows, ",") + `]}]}`)
}

// gradleDocument is the document that was reduced from a real build. Its mark names no test package.
func gradleDocument(t *testing.T) []byte {
	t.Helper()
	return get(t, filepath.Join(suppliedData, "gradle.json"))
}

// scanOf keeps two packages of OSV-Scanner's answer for gradleDocument and adds others.
func scanOf(t *testing.T, a, b string, others ...any) []byte {
	t.Helper()
	var scan struct {
		Results []struct {
			Source   any   `json:"source"`
			Packages []any `json:"packages"`
		} `json:"results"`
	}
	if err := json.Unmarshal(get(t, filepath.Join(suppliedData, "gradle-scan.json")), &scan); err != nil {
		t.Fatal(err)
	}
	scan.Results[0].Packages = append(slices.DeleteFunc(scan.Results[0].Packages, func(p any) bool {
		name := p.(map[string]any)["package"].(map[string]any)["name"]
		return name != a && name != b
	}), others...)
	raw, err := json.Marshal(scan)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

const testMark = `"properties": [{"name": "cdx:maven:package:test", "value": "false"}]`

// runGradle audits the Gradle target with a document that holds the packages of gradleDocument.
func runGradle(t *testing.T, document []byte, args ...string) (target, file, out string) {
	t.Helper()
	target, file, out = gradleTarget(t), suppliedInventory(t, document), filepath.Join(t.TempDir(), "out")
	mavenScanner(t, get(t, filepath.Join(suppliedData, "gradle-scan.json")), 1)
	expect(t, 0, releaseLists(t, gradleReleases), append([]string{"run", "--target", target, "--out", out, "--java-inventory", ".=" + file}, args...)...)
	return target, file, out
}

func TestSuppliedInventoryRun(t *testing.T) {
	parallel(t)
	target, file, out := runGradle(t, gradleDocument(t))
	f := findings(t, out)
	if len(f.Projects) != 1 {
		t.Fatalf("projects %+v", f.Projects)
	}
	p := f.Projects[0]
	if p.Dir != "." || p.Name != "." || p.Ecosystem != "gradle" || p.Language != "Java" || p.Status != "audited" || p.Reason != "" || p.Tool.Name != "osv-scanner" ||
		p.Lockfile != nil || !slices.Equal(p.Workspaces, []string{"."}) {
		t.Errorf("project %+v", p)
	}
	i := savedInventory(t, out)
	if m := i.Modules[0]; i.Level != inventory.Built || len(i.Modules) != 1 || len(m.Packages) != 12 || m.Version != "" || m.Manifest != "" {
		t.Errorf("level %s, modules %+v", i.Level, i.Modules)
	}
	// What needs jackson-bom is not among the twelve.
	if want := []string{limitPath, "5 fix targets were checked only against the advisories of the installed versions; a target can have advisories of its own",
		limitSupplied(get(t, file)), limitMarked}; !slices.Equal(projectLimits(f, p), want) {
		t.Errorf("limits %q", projectLimits(f, p))
	}
	got := map[string]string{}
	for _, l := range p.Libraries {
		if l.Scope != "prod" || l.DirectnessUnknown || len(l.Paths) == 0 {
			t.Errorf("%s %+v", l.Name, l)
			continue
		}
		got[l.Name] = fmt.Sprintf("%v %s %s", l.Direct, l.Fix.Target, strings.Join(l.Paths[0].Chain, " > "))
	}
	const starter = "org.springframework.boot:spring-boot-starter-log4j2 > "
	want := map[string]string{
		"commons-io:commons-io":               "true 2.14.0 commons-io:commons-io",
		"org.apache.commons:commons-lang3":    "false 3.18.0 org.apache.commons:commons-text > org.apache.commons:commons-lang3",
		"org.apache.commons:commons-text":     "true 1.10.0 org.apache.commons:commons-text",
		"org.apache.logging.log4j:log4j-api":  "false 2.25.5 " + starter + "org.apache.logging.log4j:log4j-core > org.apache.logging.log4j:log4j-api",
		"org.apache.logging.log4j:log4j-core": "false 2.25.4 " + starter + "org.apache.logging.log4j:log4j-core",
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("libraries %v\nand not   %v", got, want)
	}
	if _, err := schema.ValidateBundle(out, recommendationEvaluator); err != nil {
		t.Error(err)
	}
	// The SBOM names the document as its source, with its digest, and no file that was not read.
	sbom := string(get(t, filepath.Join(out, "sbom.cdx.json")))
	if n, sources := strings.Count(sbom, `"purl":"pkg:maven/`), strings.Count(sbom, `{"name":"zazzles:source","value":"supplied inventory bom.json"}`); n != 12 || sources != n {
		t.Errorf("%d packages in the SBOM, %d with their source", n, sources)
	}
	if want := `". · gradle · supplied inventory bom.json · captured · sha256 ` + digest(get(t, file)) + `"`; !strings.Contains(sbom, want) || strings.Contains(sbom, "build.gradle") {
		t.Errorf("the SBOM has no %s, or names build.gradle", want)
	}
	// The run says nothing of where the file was, and nothing was written into the target.
	for name := range manifestFiles(t, out) {
		if strings.Contains(string(get(t, filepath.Join(out, name))), filepath.Dir(file)) {
			t.Errorf("%s names the directory of the supplied file", name)
		}
	}
	if strings.Contains(string(get(t, filepath.Join(out, "raw", "run.json"))), filepath.Dir(file)) {
		t.Error("run.json names the directory of the supplied file")
	}
	if entries, err := os.ReadDir(target); err != nil || len(entries) != 2 {
		t.Errorf("target %v %v", entries, err)
	}
}

func TestSuppliedInventoryReplay(t *testing.T) {
	parallel(t)
	unmarked := bytes.ReplaceAll(gradleDocument(t), []byte(testMark), []byte(`"properties": []`))
	for _, scope := range []string{"all", "prod", "dev"} {
		target, file, out := runGradle(t, unmarked, "--scope", scope)
		if err := errors.Join(os.RemoveAll(target), os.Remove(file)); err != nil {
			t.Fatal(err)
		}
		// Every package counts as production, so a development audit must not read as clean.
		f := findings(t, out)
		if p := f.Projects[0]; (len(p.Libraries) == 0) != (scope == "dev") || !slices.Contains(projectLimits(f, p), limitScopes) {
			t.Errorf("%s: %d libraries, limits %q", scope, len(p.Libraries), f.Limits)
		}
		if noted := strings.Contains(string(get(t, filepath.Join(out, "digest.md"))), "Not checked: packages that Audit cannot tell apart from production packages"); noted != (scope == "dev") {
			t.Errorf("%s: the verdict names what was not checked: %v", scope, noted)
		}
		sameRun(t, out, replayed(t, 0, out))
	}
}

// The build marked Log4j and what brings it in as packages of the tests.
func TestSuppliedInventoryScopes(t *testing.T) {
	parallel(t)
	parts := strings.SplitAfter(string(gradleDocument(t)), testMark)
	for n, part := range parts {
		if strings.Contains(part, "log4j") || strings.Contains(part, "slf4j") {
			parts[n] = strings.Replace(part, `"false"`, `"true"`, 1)
		}
	}
	for scope, want := range map[string]struct {
		libraries  string
		production int
		tests      int
	}{
		"all":  {"commons-io prod true, commons-lang3 prod false, commons-text prod true, log4j-api dev false, log4j-core dev false", 6, 6},
		"prod": {"commons-io prod true, commons-lang3 prod false, commons-text prod true", 6, 0},
		"dev":  {"log4j-api dev false, log4j-core dev false", 0, 6},
	} {
		t.Run(scope, func(t *testing.T) {
			_, _, out := runGradle(t, []byte(strings.Join(parts, "")), "--scope", scope)
			f := findings(t, out)
			var got []string
			for _, l := range f.Projects[0].Libraries {
				_, name, _ := strings.Cut(l.Name, ":")
				got = append(got, fmt.Sprintf("%s %s %v", name, l.Scope, l.Direct))
				if len(l.Paths) == 0 || l.DirectnessUnknown {
					t.Errorf("%s has %d paths, directness unknown %v", name, len(l.Paths), l.DirectnessUnknown)
				}
			}
			slices.Sort(got)
			if strings.Join(got, ", ") != want.libraries {
				t.Errorf("libraries %q", got)
			}
			if limits := projectLimits(f, f.Projects[0]); !slices.Contains(limits, limitMarked) || slices.Contains(limits, limitScopes) {
				t.Errorf("limits %q", limits)
			}
			sbom := string(get(t, filepath.Join(out, "sbom.cdx.json")))
			production, tests := strings.Count(sbom, `{"name":"zazzles:scope","value":"prod"}]`), strings.Count(sbom, `{"name":"zazzles:scope","value":"dev"}]`)
			if production != want.production || tests != want.tests {
				t.Errorf("%d production and %d development packages in the SBOM", production, tests)
			}
			if text := string(get(t, filepath.Join(out, "digest.md"))); strings.Contains(text, "Not checked:") {
				t.Error("the digest says that something was not checked")
			}
			sameRun(t, out, replayed(t, 0, out))
		})
	}
}

// The document reaches Log4j's API, a production package, through a package of the tests only. Its path
// says so in every scope that reports it.
func TestSuppliedInventoryPathThroughTests(t *testing.T) {
	parallel(t)
	const document = `{"bomFormat":"CycloneDX","specVersion":"1.6","metadata":{"component":{"bom-ref":"root","name":"shop"}},"components":[
		{"bom-ref":"l","purl":"pkg:maven/org.apache.logging.log4j/log4j-core@2.24.3","properties":[{"name":"cdx:maven:package:test","value":"true"}]},
		{"bom-ref":"a","purl":"pkg:maven/org.apache.logging.log4j/log4j-api@2.24.3","properties":[{"name":"cdx:maven:package:test","value":"false"}]}],
		"dependencies":[{"ref":"root","dependsOn":["l"]},{"ref":"l","dependsOn":["a"]}]}`
	const core, api = "org.apache.logging.log4j:log4j-core", "org.apache.logging.log4j:log4j-api"
	for scope, want := range map[string][]string{
		"all":  {core + " direct=true [" + core + "]", api + " direct=false [" + core + " " + api + "]"},
		"prod": {api + " direct=false [" + core + " " + api + "]"},
		"dev":  {core + " direct=true [" + core + "]"},
	} {
		target, out := gradleTarget(t), filepath.Join(t.TempDir(), "out")
		mavenScanner(t, scanOf(t, "org.apache.logging.log4j:log4j-core", "org.apache.logging.log4j:log4j-api"), 1)
		expect(t, 0, releaseLists(t, gradleReleases), "run", "--target", target, "--out", out, "--scope", scope,
			"--java-inventory", ".="+suppliedInventory(t, []byte(document)))
		f := findings(t, out)
		var got []string
		for _, l := range f.Projects[0].Libraries {
			for _, p := range l.Paths {
				got = append(got, fmt.Sprintf("%s direct=%v %v", l.Name, l.Direct, p.Chain))
			}
			if l.DirectnessUnknown || l.PathCount != 1 {
				t.Errorf("%s: %+v", scope, l)
			}
		}
		slices.Sort(got)
		if slices.Sort(want); !slices.Equal(got, want) {
			t.Errorf("%s: %q", scope, got)
		}
		sameRun(t, out, replayed(t, 0, out))
	}
}

// A path that leads through something that is no package is not known. The packages behind it are found,
// and nothing is said about how they get there.
func TestSuppliedInventoryWithGaps(t *testing.T) {
	parallel(t)
	const document = `{"bomFormat":"CycloneDX","specVersion":"1.6","metadata":{"component":{"bom-ref":"root","name":"shop"PARTS}},"components":[
		{"bom-ref":"l","purl":"pkg:maven/org.apache.logging.log4j/log4j-core@2.24.3"},{"bom-ref":"a","purl":"pkg:maven/org.apache.logging.log4j/log4j-api@2.24.3"}OTHER],
		"dependencies":[{"ref":"root","dependsOn":["x","a"]},{"ref":"x","dependsOn":["l"]}]}`
	for _, c := range []struct {
		name, parts, other string
		others             []string // the limits beside those of every supplied inventory
		core               string   // how Log4j's core gets into the project
	}{
		{"a component that is left out", "", `,{"bom-ref":"x","name":"x"}`, []string{limitPath, "1 component of the supplied inventory has no Maven package URL and was not audited"}, "unknown"},
		{"a reference without a component", "", "", []string{limitPath}, "unknown"},
		{"a Maven package without a version", "", `,{"bom-ref":"x","name":"x","purl":"pkg:maven/com.example/x"}`,
			[]string{limitPath, "1 Maven package of the supplied inventory was not audited: its package URL does not name one version of a package"}, "unknown"},
		{"a module inside the project", `,"components":[{"bom-ref":"x","purl":"pkg:maven/com.example/x@1"}]`, "", nil, "com.example:x > org.apache.logging.log4j:log4j-core"},
	} {
		t.Run(c.name, func(t *testing.T) {
			data := []byte(strings.NewReplacer("PARTS", c.parts, "OTHER", c.other).Replace(document))
			target, out := gradleTarget(t), filepath.Join(t.TempDir(), "out")
			var others []any
			if c.others == nil {
				others = []any{map[string]any{"package": map[string]any{"name": "com.example:x", "version": "1", "ecosystem": "Maven"}}}
			}
			mavenScanner(t, scanOf(t, "org.apache.logging.log4j:log4j-core", "org.apache.logging.log4j:log4j-api", others...), 1)
			expect(t, 0, releaseLists(t, gradleReleases), "run", "--target", target, "--out", out, "--java-inventory", ".="+suppliedInventory(t, data))
			f := findings(t, out)
			got := map[string]string{}
			for _, l := range f.Projects[0].Libraries {
				_, name, _ := strings.Cut(l.Name, ":")
				switch {
				case l.DirectnessUnknown && !l.Direct && len(l.Paths) == 0 && l.PathCount == 0:
					got[name] = "unknown"
				case !l.DirectnessUnknown && len(l.Paths) > 0:
					got[name] = strings.Join(l.Paths[0].Chain, " > ")
				}
			}
			if want := map[string]string{"log4j-core": c.core, "log4j-api": "org.apache.logging.log4j:log4j-api"}; !maps.Equal(got, want) {
				t.Errorf("%v and not %v", got, want)
			}
			limits := slices.DeleteFunc(projectLimits(f, f.Projects[0]), func(l string) bool {
				return l == limitScopes || l == limitSupplied(data) || strings.HasPrefix(l, "2 fix targets")
			})
			if slices.Sort(limits); !slices.Equal(limits, slices.Sorted(slices.Values(c.others))) {
				t.Errorf("limits %q", limits)
			}
			sameRun(t, out, replayed(t, 0, out))
		})
	}
}

// The note about osv-scanner.toml names the build file that exists.
func TestSuppliedInventoryConfig(t *testing.T) {
	parallel(t)
	for _, name := range []string{"build.gradle", "build.gradle.kts"} {
		target, out := filepath.Join(t.TempDir(), "shop"), filepath.Join(t.TempDir(), "out")
		put(t, filepath.Join(target, name), nil)
		put(t, filepath.Join(target, "osv-scanner.toml"), []byte("[[IgnoredVulns]]\nid = \"GHSA-0000-0000-0000\"\n"))
		mavenScanner(t, cleanScan("org.example:text@1.2"), 0)
		env := testEnv()
		env.packageTransport = failingTransport(t)
		expect(t, 3, env, "run", "--target", target, "--out", out, "--java-inventory", "./="+suppliedInventory(t, get(t, filepath.Join(suppliedData, "small.json"))))
		f := findings(t, out)
		if want := "osv-scanner.toml beside " + name + " can suppress advisories"; !slices.Contains(projectLimits(f, f.Projects[0]), want) {
			t.Errorf("limits %q", f.Limits)
		}
		if reason := f.Projects[0].Reason; reason != "OSV-Scanner did not examine 1 packages of the inventory; osv-scanner.toml may exclude them" {
			t.Errorf("reason %s", reason)
		}
		sameRun(t, out, replayed(t, 3, out))
	}
}

// jvmProject is the entry of a JVM directory without a supplied inventory in findings.json, up to
// the support dates.
const jvmProject = `"dir":"DIR","name":"DIR","language":"JVM","ecosystem":"jvm","workspaces":["."],"tool":{"name":"","version":""},` +
	`"status":"unsupported","reason":"unsupported ecosystem: jvm","inputs":[],` +
	`"counts":{"critical":0,"high":0,"moderate":0,"low":0,"info":0,"unknown":0,"libraries":0},"libraries":[]`

func TestJVMWithoutInventoryUnchanged(t *testing.T) {
	parallel(t)
	// recorded returns the entry of a directory in run.json.
	recorded := func(out, dir string) string {
		var document struct{ Projects []json.RawMessage }
		if err := json.Unmarshal(get(t, filepath.Join(out, "raw", "run.json")), &document); err != nil {
			t.Fatal(err)
		}
		for _, entry := range document.Projects {
			if strings.Contains(string(entry), `"dir": "`+dir+`"`) || strings.Contains(string(entry), `"dir":"`+dir+`"`) {
				var compact bytes.Buffer
				if err := json.Compact(&compact, entry); err != nil {
					t.Fatal(err)
				}
				return compact.String()
			}
		}
		return ""
	}
	want := func(dir string) string {
		return `{"project":{` + strings.ReplaceAll(jvmProject, "DIR", dir) + `},"outcome":"unsupported","outcome_reason":"unsupported ecosystem: jvm","passes":[]}`
	}
	target, out := gradleTarget(t), filepath.Join(t.TempDir(), "out")
	env := testEnv()
	env.packageTransport = failingTransport(t)
	expect(t, 3, env, "run", "--target", target, "--out", out)
	if got := recorded(out, "."); got != want(".") {
		t.Errorf("%s\nand not\n%s", got, want("."))
	}
	// A supplied inventory changes nothing for another directory.
	put(t, filepath.Join(target, "tool", "build.gradle.kts"), nil)
	out = filepath.Join(t.TempDir(), "out")
	mavenScanner(t, cleanScan("org.example:text@1.2", "org.example:io@3.0"), 0)
	expect(t, 3, env, "run", "--target", target, "--out", out, "--java-inventory", ".="+suppliedInventory(t, get(t, filepath.Join(suppliedData, "small.json"))))
	if got := recorded(out, "tool"); got != want("tool") {
		t.Errorf("%s\nand not\n%s", got, want("tool"))
	}
	if p := findings(t, out).Projects[0]; p.Ecosystem != "gradle" || p.Status != "audited" {
		t.Errorf("%+v", p)
	}
}

// The files of the project are not resolved: its pom.xml is no XML, and every request fails the test.
func TestSuppliedInventoryForMaven(t *testing.T) {
	parallel(t)
	target, out := filepath.Join(t.TempDir(), "shop"), filepath.Join(t.TempDir(), "out")
	put(t, filepath.Join(target, "pom.xml"), []byte("not XML"))
	put(t, filepath.Join(target, "osv-scanner.toml"), []byte("[[IgnoredVulns]]\nid = \"GHSA-0000-0000-0000\"\n"))
	document := get(t, filepath.Join(suppliedData, "small.json"))
	mavenScanner(t, cleanScan("org.example:text@1.2", "org.example:io@3.0"), 0)
	env := testEnv()
	env.packageTransport = failingTransport(t)
	expect(t, 0, env, "run", "--target", target, "--out", out, "--java-inventory", ".="+suppliedInventory(t, document))
	f := findings(t, out)
	p := mavenProjectOf(t, f)
	i := savedInventory(t, out)
	if len(f.Projects) != 1 || p.Status != "audited" || i.Level != inventory.Built || len(i.Modules[0].Packages) != 2 || i.Modules[0].Name != "com.example:shop" || i.Releases != nil {
		t.Errorf("project %+v, inventory %+v", p, i)
	}
	if want := []string{mavenConfigLimit, "3 components of the supplied inventory have no Maven package URL and were not audited", limitSupplied(document), limitScopes, "2" + limitPaths}; !slices.Equal(slices.Sorted(slices.Values(projectLimits(f, p))), slices.Sorted(slices.Values(want))) {
		t.Errorf("limits %q", projectLimits(f, p))
	}
	if got := runManifest(t, out).Projects[0].Sources; len(got) != 1 || got[0].Source != scannerConfig || got[0].Raw.SHA256 != digest(get(t, filepath.Join(target, scannerConfig))) {
		t.Errorf("sources %+v", got)
	}
	sameRun(t, out, replayed(t, 0, out))
}

// Without edges the vulnerable packages are found, and nothing is said about how they get there.
func TestSuppliedInventoryWithoutEdges(t *testing.T) {
	parallel(t)
	var document map[string]any
	if err := json.Unmarshal(get(t, filepath.Join(suppliedData, "gradle.json")), &document); err != nil {
		t.Fatal(err)
	}
	delete(document, "dependencies")
	data, err := json.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	target, out := gradleTarget(t), filepath.Join(t.TempDir(), "out")
	mavenScanner(t, get(t, filepath.Join(suppliedData, "gradle-scan.json")), 1)
	expect(t, 0, releaseLists(t, gradleReleases), "run", "--target", target, "--out", out, "--java-inventory", ".="+suppliedInventory(t, data))
	f := findings(t, out)
	if !slices.Contains(projectLimits(f, f.Projects[0]), "12"+limitPaths) || len(f.Projects[0].Libraries) != 5 {
		t.Errorf("%d libraries, limits %q", len(f.Projects[0].Libraries), f.Limits)
	}
	for _, l := range f.Projects[0].Libraries {
		if l.Direct || !l.DirectnessUnknown || len(l.Paths) != 0 || l.PathCount != 0 || l.Fix.Target == "" {
			t.Errorf("%+v", l)
		}
	}
	sameRun(t, out, replayed(t, 0, out))
}

func TestSuppliedInventoryFailures(t *testing.T) {
	parallel(t)
	small := get(t, filepath.Join(suppliedData, "small.json"))
	const unread = "the supplied inventory bom.json could not be read: "
	for _, c := range []struct {
		name      string
		data      []byte // nil for no file
		raw       []byte
		exit      int
		reason    string
		inventory bool
	}{
		{name: "missing", reason: unread + "there is no such file"},
		{name: "too large", data: append(slices.Clone(small), make([]byte, cyclonedx.MaxSize)...), reason: unread + "too large: it has more than 64 MiB"},
		{name: "not JSON", data: []byte("<bom/>"), reason: unread + "not JSON"},
		{name: "not CycloneDX", data: []byte(`{"spdxVersion":"SPDX-2.3"}`), reason: unread + "not a CycloneDX document: its bomFormat is not CycloneDX"},
		{name: "an old version", data: []byte(`{"bomFormat":"CycloneDX","specVersion":"1.3"}`), reason: unread + `an unknown CycloneDX version: "1.3" is not 1.4, 1.5, 1.6 or 1.7`},
		{name: "a path for a version", data: []byte(`{"bomFormat":"CycloneDX","specVersion":"/home/someone/1.6"}`), reason: unread + `an unknown CycloneDX version: "1.6" is not 1.4, 1.5, 1.6 or 1.7`},
		{name: "no Maven package", data: []byte(`{"bomFormat":"CycloneDX","specVersion":"1.6","components":[{"name":"x","purl":"pkg:npm/x@1"}]}`),
			reason: "the supplied inventory names no Maven package with a version"},
		{name: "too many edges", data: []byte(`{"bomFormat":"CycloneDX","specVersion":"1.6","dependencies":[{"dependsOn":[""` + strings.Repeat(`,""`, 150_000) + `]}]}`),
			reason: unread + "too large: it has more than 150000 dependency entries"},
		{name: "the scanner fails", data: small, exit: 127, inventory: true, reason: "osv-scanner exited with code 127"},
		{name: "the scanner leaves out a package", data: small, raw: cleanScan("org.example:text@1.2"), inventory: true,
			reason: "OSV-Scanner did not examine 1 packages of the inventory"},
	} {
		t.Run(c.name, func(t *testing.T) {
			target, out, file := gradleTarget(t), filepath.Join(t.TempDir(), "out"), filepath.Join(t.TempDir(), "bom.json")
			if c.data != nil {
				put(t, file, c.data)
			}
			mavenScanner(t, c.raw, c.exit)
			env := testEnv()
			env.packageTransport = failingTransport(t)
			got := expect(t, 3, env, "run", "--target", target, "--out", out, "--java-inventory", ".="+file)
			p := findings(t, out).Projects[0]
			if p.Ecosystem != "gradle" || p.Status != "failed" || p.Reason != c.reason || len(p.Libraries) != 0 {
				t.Errorf("%s %s, %d libraries: %s", p.Ecosystem, p.Status, len(p.Libraries), p.Reason)
			}
			if saved := runManifest(t, out).Projects[0].Inventory != nil; saved != c.inventory {
				t.Errorf("an inventory was saved: %v", saved)
			}
			if strings.Contains(got.stdout+got.stderr, filepath.Dir(file)) {
				t.Errorf("the output names the directory of the file: %s", got.stderr)
			}
			if _, err := schema.ValidateBundle(out, recommendationEvaluator); err != nil {
				t.Error(err)
			}
			sameRun(t, out, replayed(t, 3, out))
		})
	}
}

func TestJavaInventoryFlag(t *testing.T) {
	parallel(t)
	target := gradleTarget(t)
	put(t, filepath.Join(target, "docs", "readme.md"), nil)
	put(t, filepath.Join(target, "web", "package.json"), []byte("{}"))
	put(t, filepath.Join(target, "web", "package-lock.json"), []byte("{}"))
	file := suppliedInventory(t, get(t, filepath.Join(suppliedData, "small.json")))
	setenv(t, "PATH", t.TempDir())
	for _, c := range []struct {
		name string
		args []string
		want string
	}{
		{"no build file", []string{"--java-inventory", "docs=" + file}, `names the directory "docs", and Audit finds no pom.xml, build.gradle or build.gradle.kts in it`},
		{"another ecosystem", []string{"--java-inventory", "web=" + file}, `names the directory "web", and Audit finds no pom.xml`},
		{"no directory", []string{"--java-inventory", "gone=" + file}, `names the directory "gone", and Audit finds no pom.xml`},
		{"twice in two forms", []string{"--java-inventory", ".=" + file, "--java-inventory", "./=" + file}, `names the directory "." twice`},
		{"an empty directory", []string{"--java-inventory", "=" + file}, "expected dir=file"},
		{"twice", []string{"--java-inventory", ".=" + file, "--java-inventory", ".=" + file}, `names the directory "." twice`},
		{"excluded", []string{"--java-inventory", ".=" + file, "--ecosystems", "npm"}, `names the directory ".", and --ecosystems excludes its project (gradle)`},
		{"no directory in the value", []string{"--java-inventory", file}, "expected dir=file"},
		{"no file in the value", []string{"--java-inventory", ".="}, "expected dir=file"},
		{"outside the target", []string{"--java-inventory", "../x=" + file}, `"../x=`},
	} {
		t.Run(c.name, func(t *testing.T) {
			out := filepath.Join(t.TempDir(), "out")
			env := testEnv()
			env.packageTransport = failingTransport(t)
			got := expect(t, exitUsage, env, append([]string{"run", "--target", target, "--out", out}, c.args...)...)
			if !strings.Contains(got.stderr, c.want) {
				t.Errorf("%s", got.stderr)
			}
			if _, err := os.Stat(out); !os.IsNotExist(err) {
				t.Error("something was written")
			}
		})
	}
	// The output must not take the place of the supplied file.
	out := filepath.Dir(file)
	if got := expect(t, exitUsage, testEnv(), "run", "--target", target, "--out", out, "--replace", "--java-inventory", ".="+file); got.stderr == "" {
		t.Error("no message")
	}
	get(t, file)
}

// A run with every option that asks more of a project gives a Gradle project the answers of a Maven
// project, and no file names it as one of npm.
func TestSuppliedInventoryRunOptions(t *testing.T) {
	parallel(t)
	target, out := gradleTarget(t), filepath.Join(t.TempDir(), "out")
	mavenScanner(t, get(t, filepath.Join(suppliedData, "gradle-scan.json")), 1)
	env := releaseLists(t, gradleReleases)
	env.advisoryTransport = adviceTransport(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusNotFound, Body: http.NoBody}, nil
	})
	expect(t, 0, env, "run", "--target", target, "--out", out, "--sources", "osv", "--package-freshness", "--publisher-advisories", "--remediation-facts",
		"--evaluation-trace", "--java-inventory", ".="+filepath.Join(suppliedData, "gradle.json"))
	if p := findings(t, out).Projects[0]; p.Status != "audited" || len(p.Libraries) != 5 {
		t.Errorf("%s %s", p.Status, p.Reason)
	}
	if text := string(get(t, filepath.Join(out, "findings.json"))); strings.Contains(text, `"ecosystem":"npm"`) || strings.Contains(text, `"ecosystem":""`) {
		t.Error("a part of the findings names npm")
	}
	if policy := rangePolicy(model.EcosystemGradle); !policy.Known() || versionPolicy(model.EcosystemGradle).Known() {
		t.Error("Gradle has other version policies than Maven")
	}
	expect(t, 0, testEnv(), "query", "validate", "--bundle", out)
	expect(t, 0, testEnv(), "report", "--out", out)
	expect(t, 0, testEnv(), compareArgs(out, out, "--format", "jsonl")...)
}
