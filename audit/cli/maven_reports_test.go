package cli

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"html"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/inventory"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/schema"
)

var htmlTag = regexp.MustCompile(`<[^>]*>`)

// mavenReports returns what a person reads in the three files of a run: the text of report.html
// without its tags, and the Markdown without the marks of code.
func mavenReports(t *testing.T, out string) map[string]string {
	t.Helper()
	texts := map[string]string{}
	for _, name := range []string{"digest.md", "summary.md", "report.html"} {
		text := string(get(t, filepath.Join(out, name)))
		if name == "report.html" {
			text, _, _ = strings.Cut(text, "<script>")
			text = html.UnescapeString(htmlTag.ReplaceAllString(text, ""))
		}
		texts[name] = strings.ReplaceAll(text, "`", "")
	}
	return texts
}

func TestMavenReportsNameTheSource(t *testing.T) {
	parallel(t)
	_, maven, _ := runProbe(t)
	_, _, gradle := runGradle(t, gradleDocument(t))
	for _, c := range []struct{ out, source string }{
		{maven, "Maven packages resolved by Audit from pom.xml and 2 modules, inventory sha256:" + digest(get(t, filepath.Join(maven, "raw", "projects", "1", inventoryName)))[:8]},
		{gradle, "Gradle packages from the supplied inventory bom.json sha256:" + digest(gradleDocument(t))[:8]},
	} {
		for name, text := range mavenReports(t, c.out) {
			if !strings.Contains(text, "osv-scanner 2.7.1, "+c.source+"; copies not computed (not built yet for ") {
				t.Errorf("%s does not say %q", name, c.source)
			}
			if name == "report.html" && !strings.Contains(text, "\nSource: "+c.source) {
				t.Errorf("the project block does not say %q", c.source)
			}
			if strings.Contains(text, "lockfile") && name != "report.html" {
				t.Errorf("%s names a lockfile", name)
			}
		}
	}
}

// TestMavenReportsGiveNoWrongReason checks a run without an option and one with every option that asks for a
// part that Audit does not have for such a project. Both give the same true reasons.
func TestMavenReportsGiveNoWrongReason(t *testing.T) {
	parallel(t)
	flags := []string{"--remediation-facts", "--publisher-advisories", "--package-freshness", "--inspect-artifacts"}
	_, plain, _ := runProbe(t)
	_, maven, _ := runProbe(t, flags...)
	_, _, gradle := runGradle(t, gradleDocument(t), flags...)
	for out, name := range map[string]string{plain: "Maven", maven: "Maven", gradle: "Gradle"} {
		for file, text := range mavenReports(t, out) {
			for _, wrong := range []string{"no_repository", "ockfile not readable", "could not be read from a lockfile", "no companion", "with --remediation-facts",
				"not proven public", "The lockfile or the requirements", "No supported projection", "plan for maven", "plan for gradle",
				"--publisher-advisories", "--inspect-artifacts", "not requested", "publishers is not complete", "publishers were not asked", "coverage unsupported", "Order: canonical",
				"without an available candidate", "No installation records", "one installed instance of"} {
				if strings.Contains(text, wrong) {
					t.Errorf("%s %s says %q", name, file, wrong)
				}
			}
			plan := []string{"This report has no step-by-step plan for " + name + ".", "Audit does not build recommendations for " + name + " yet."}
			if file == "report.html" {
				for _, advice := range plan {
					if strings.Contains(text, advice) {
						t.Errorf("%s %s says %q", name, file, advice)
					}
				}
				plan = []string{"Why there are no steps: remediation plan."}
			}
			for _, want := range append(plan, "Audit does not look up support dates for "+name+" packages yet.", "Audit does not ask the publishers of "+name+" packages yet.",
				"not inspected; Audit does not inspect the archives of "+name+" packages yet.") {
				if !strings.Contains(text, want) {
					t.Errorf("%s %s does not say %q", name, file, want)
				}
			}
			if file == "summary.md" && out != plain && !strings.Contains(text, "candidate coverage not built yet for "+name+".") {
				t.Errorf("%s: no word on the candidate coverage", name)
			}
			if file == "report.html" {
				for _, want := range []string{"Not available: the support of the Java version and the age of the packages (not built yet for " + name + ").", "Audit does not count installed copies for " + name + " yet. See affected packages."} {
					if !strings.Contains(text, want) {
						t.Errorf("%s does not say %q", file, want)
					}
				}
				if strings.Contains(text, "report.html") {
					t.Error("the page sends the reader to itself")
				}
			}
			// The evidence names a missing input for the publishers. The sentence beside it says that none is.
			if beside := strings.Contains(text, "For them no input is missing."); beside != (out != plain && file != "digest.md") {
				t.Errorf("%s %s: no input is missing: %v", name, file, beside)
			}
		}
		if got := queryOK(t, "runtime", "--bundle", out); !strings.Contains(got, `"availability":["the support of the Java version and the age of the packages (not built yet for `+name+`)"]`) {
			t.Errorf("%s: %s", name, got)
		}
	}
}

// TestMavenReportsNameTheScopeAndTheTargets checks the mark of a package that the server supplies, what a
// fix target leaves open, the place of the names behind the limits, and that no backtick is left on the page.
func TestMavenReportsNameTheScopeAndTheTargets(t *testing.T) {
	parallel(t)
	target, out := mavenTarget(t), filepath.Join(t.TempDir(), "out")
	pom := filepath.Join(target, "app", "pom.xml")
	data := get(t, pom)
	changed := bytes.Replace(data, []byte("<artifactId>commons-fileupload</artifactId>"), []byte("<artifactId>commons-fileupload</artifactId><scope>provided</scope>"), 1)
	if bytes.Equal(data, changed) {
		t.Fatal("the probe declares no commons-fileupload")
	}
	put(t, pom, changed)
	mavenScanner(t, probeScan(t), 1)
	expect(t, 0, mavenCentral(t, nil), "run", "--target", target, "--out", out)
	for name, text := range mavenReports(t, out) {
		for _, want := range []string{"10 packages have a fix target", "Names behind the limits", "raw/projects/1/inventory.json, in limits[].subjects."} {
			if !strings.Contains(text, want) {
				t.Errorf("%s does not say %q", name, want)
			}
		}
	}
	page, _, _ := strings.Cut(string(get(t, filepath.Join(out, "report.html"))), "<script>")
	if strings.Contains(htmlTag.ReplaceAllString(page, ""), "`") {
		t.Error("a backtick on the page")
	}
	const mark = `<td class="scope-column">prod · <span class="fix-note"><code>provided</code></span></td>`
	row, _, _ := strings.Cut(page[strings.Index(page, `data-name="commons-fileupload:commons-fileupload"`):], "</tr>")
	if !strings.Contains(row, mark) {
		t.Errorf("no scope of the build beside the package: %s", row)
	}
	// A replay reads the same inventory.
	again := filepath.Join(t.TempDir(), "again")
	expect(t, 0, testEnv(), "ingest", "--raw", filepath.Join(out, "raw"), "--out", again)
	if !strings.Contains(string(get(t, filepath.Join(again, "report.html"))), mark) {
		t.Error("the replay has no mark")
	}
}

// TestMavenReportsSayWhyThereIsNoFix checks the reason beside the package.
func TestMavenReportsSayWhyThereIsNoFix(t *testing.T) {
	parallel(t)
	// Maven Central lists no later release of Commons IO, and no advisory of Commons Lang names a later fix.
	releases := maps.Clone(gradleReleases)
	releases["commons-io:commons-io"] = []string{"2.6", "2.7"}
	scan := bytes.ReplaceAll(get(t, filepath.Join(suppliedData, "gradle-scan.json")), []byte(`"fixed": "3.18.0"`), []byte(`"last_affected": "3.17.0"`))
	target, out := gradleTarget(t), filepath.Join(t.TempDir(), "out")
	mavenScanner(t, scan, 1)
	expect(t, 0, releaseLists(t, releases), "run", "--target", target, "--out", out, "--java-inventory", ".="+suppliedInventory(t, gradleDocument(t)))
	text := mavenReports(t, out)["report.html"]
	if strings.Contains(text, "names a fixed release") || strings.Contains(text, "name a fixed release") {
		t.Error("a count of the advisories stands in place of the reason, or beside it")
	}
	for row, want := range map[string]string{
		"commons-io:commons-io 2.7 · ":               "An advisory names a fixed version, but no later stable release of the same kind on Maven Central clears all such advisories.",
		"org.apache.commons:commons-lang3 3.17.0 · ": "No advisory states a fix for the range that holds this version. Of the advisories, 1 gives only a last affected version (3.17.0). On Maven Central, the newest stable release of the same kind in the 3 line is 3.19.0. It is outside the range of every advisory listed for the installed version.",
	} {
		if !strings.Contains(text, row+want) {
			t.Errorf("no reason after %q", row)
		}
		if strings.Count(text, want) != 2 {
			t.Errorf("%q must stand in the table and in the list, once each", want)
		}
	}
}

// TestMavenReportsShowTheWholeReason checks six ways in which a project fails. The reports name the inventory of
// the build when a package or a parent is not on Maven Central, and the file when a declaration in it is wrong.
func TestMavenReportsShowTheWholeReason(t *testing.T) {
	parallel(t)
	absent := map[string]*string{}
	for _, path := range []string{"commons-fileupload/commons-fileupload/1.4/commons-fileupload-1.4.pom", "mysql/mysql-connector-java/8.0.33/mysql-connector-java-8.0.33.pom",
		"org/apache/commons/commons-collections4/4.1/commons-collections4-4.1.pom", "junit/junit/4.13.2/junit-4.13.2.pom"} {
		absent[path] = nil
	}
	for _, c := range []struct {
		name, pom string
		changed   map[string]*string
		want      string
		way       bool
		// correct is set when the file itself is wrong, so that the reader must correct it.
		correct bool
	}{
		{"no XML", "not XML", nil, "pom.xml", false, false},
		{"a parent that is nowhere", `<project><modelVersion>4.0.0</modelVersion><parent><groupId>org.example.private</groupId><artifactId>parent</artifactId><version>1</version></parent>` +
			`<artifactId>a</artifactId></project>`, map[string]*string{"org/example/private/parent/1/parent-1.pom": nil}, "Not on Maven Central, and Audit reads no other repository: org/example/private/parent/1/parent-1.pom", true, false},
		{"packages that Maven Central does not hold", "", absent, "Maven Central does not hold org.apache.commons:commons-collections4:4.1", true, false},
		{"no version in the range", `<project><modelVersion>4.0.0</modelVersion><groupId>g</groupId><artifactId>a</artifactId><version>1</version><dependencies><dependency>` +
			`<groupId>commons-fileupload</groupId><artifactId>commons-fileupload</artifactId><version>[99.0,)</version></dependency></dependencies></project>`,
			nil, "no version of commons-fileupload:commons-fileupload is within [99.0,)", false, false},
		{"a declaration without a version", `<project><modelVersion>4.0.0</modelVersion><groupId>g</groupId><artifactId>a</artifactId><version>1</version><dependencies><dependency>` +
			`<groupId>commons-fileupload</groupId><artifactId>commons-fileupload</artifactId></dependency></dependencies></project>`,
			nil, "declaration commons-fileupload:commons-fileupload: it has no version", false, true},
		{"a misspelt element", `<project><modelVersion>4.0.0</modelVersion><groupId>g</groupId><artifactId>a</artifactId><version>1</version><dependencies><dependancy>` +
			`<groupId>commons-fileupload</groupId><artifactId>commons-fileupload</artifactId><version>1.4</version></dependancy></dependencies></project>`,
			nil, "<dependancy> stands in a list of dependencies and is no dependency", false, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			target, out := mavenTarget(t), filepath.Join(t.TempDir(), "out")
			if c.pom != "" {
				target = t.TempDir()
				put(t, filepath.Join(target, "pom.xml"), []byte(c.pom))
			}
			mavenScanner(t, probeScan(t), 1)
			expect(t, 3, mavenCentral(t, maps.Clone(c.changed)), "run", "--target", target, "--out", out)
			reason := strings.ReplaceAll(mavenProjectOf(t, findings(t, out)).Reason, "`", "")
			if !strings.Contains(reason, c.want) || len(c.changed) > 1 && len(reason) < 300 {
				t.Fatalf("reason %q", reason)
			}
			for name, text := range mavenReports(t, out) {
				// A code span shows a backtick as an apostrophe.
				text, whole := strings.ReplaceAll(text, "'", ""), strings.ReplaceAll(strings.TrimSuffix(reason, "."), "'", "")
				if strings.Count(text, whole) < 2 {
					t.Errorf("%s does not show the whole reason twice: %q", name, whole)
				}
				if strings.Contains(text, "Audit reads the file with --java-inventory .=<file>. See") != c.way {
					t.Errorf("%s: the way out %v", name, !c.way)
				}
				if strings.Contains(text, "Correct the declarations that the reason names") != c.correct {
					t.Errorf("%s: correct the file %v", name, !c.correct)
				}
				for _, wrong := range []string{"packages resolved by Audit", "copies not computed (not built yet"} {
					if strings.Contains(text, wrong) {
						t.Errorf("%s says %q of a project that failed", name, wrong)
					}
				}
				if strings.Contains(text, whole+"..") {
					t.Errorf("%s ends the reason with two periods", name)
				}
			}
		})
	}
}

// TestMavenQueryAndCompareDecideNothing checks that a query for copies gives the true reason and no silent
// empty answer, that a zero of the summary is explained, and that a comparison calls nothing cleared
// or new because of the order of two versions.
func TestMavenQueryAndCompareDecideNothing(t *testing.T) {
	parallel(t)
	_, out, _ := runProbe(t)
	_, asked, _ := runProbe(t, "--remediation-facts")
	const reason = `"copies_not_computed","message":"Audit does not count installed copies for Maven yet; findings.json has each vulnerable package with its paths and fix target"}` + "\n"
	const name = "commons-fileupload:commons-fileupload"
	for _, bundle := range []string{out, asked} {
		for _, args := range [][]string{{"copy", name}, {"why", name}, {"release", name, "1.6.0"}} {
			if r := queryRun(t, append(args, "--bundle", bundle)...); r.code != 3 || r.stdout != "" || r.stderr != `{"error":`+reason {
				t.Errorf("%v: exit %d\nstdout: %q\nstderr: %s", args, r.code, r.stdout, r.stderr)
			}
		}
		for _, args := range [][]string{{"deps"}, {"residual"}, {"deps", "--project", "."}} {
			if r := queryRun(t, append(args, "--bundle", bundle)...); r.code != 0 || r.stdout != "" || r.stderr != `{"note":`+reason {
				t.Errorf("%v: exit %d\nstdout: %q\nstderr: %s", args, r.code, r.stdout, r.stderr)
			}
		}
	}
	_, _, before := runGradle(t, gradleDocument(t))
	for out, limit := range map[string]string{
		out:    ". (maven): Audit does not count installed copies for Maven yet, so the totals leave this project out",
		before: ". (gradle): Audit does not count installed copies for Gradle yet, so the totals leave this project out",
	} {
		for _, args := range [][]string{{"summary", "--bundle", out}, {"summary", "--bundle", out, "--project", "."}} {
			if got := queryOK(t, args...); !strings.Contains(got, limit) || !strings.Contains(got, `"complete":false`) {
				t.Errorf("%v: %s", args, got)
			}
		}
	}

	// Log4j's core is replaced by another version, once a higher and once a lower one, and the scanner
	// reports nothing for it. The answer is the same.
	var scan []string
	for _, p := range savedInventory(t, before).Modules[0].Packages {
		if p.Name != "org.apache.logging.log4j:log4j-core" {
			scan = append(scan, p.ID())
		}
	}
	var answers []string
	for _, version := range []string{"2.25.4", "2.3.1"} {
		document := bytes.ReplaceAll(gradleDocument(t), []byte("log4j-core@2.24.3"), []byte("log4j-core@"+version))
		target, after := gradleTarget(t), filepath.Join(t.TempDir(), "out")
		mavenScanner(t, cleanScan(append(scan, "org.apache.logging.log4j:log4j-core@"+version)...), 0)
		expect(t, 0, releaseLists(t, nil), "run", "--target", target, "--out", after, "--java-inventory", ".="+suppliedInventory(t, document))
		r := invoke(ownEnv(t, testEnv()), compareArgs(before, after)...)
		s := decodeSummary(t, r.stdout)
		if r.code != 0 || s.Counts.Record.Whole == nil || s.Counts.Copy.Whole != nil {
			t.Fatalf("exit %d: %s", r.code, r.stdout)
		}
		answers = append(answers, fmt.Sprintf("%s %+v", s.Status, *s.Counts.Record.Whole))
	}
	if answers[0] != answers[1] {
		t.Errorf("the order of the versions decides: %s", answers)
	}
}

// TestMavenReportsGolden keeps the three reports of both kinds of inventory.
func TestMavenReportsGolden(t *testing.T) {
	parallel(t)
	_, maven, _ := runProbe(t)
	_, _, gradle := runGradle(t, gradleDocument(t))
	for name, out := range map[string]string{"probe": maven, "supplied": gradle} {
		for _, file := range []string{"digest.md", "summary.md", "report.html"} {
			golden, actual := filepath.Join("../testdata/maven/golden", name+"."+file), get(t, filepath.Join(out, file))
			if *update {
				put(t, golden, actual)
			}
			if !bytes.Equal(actual, get(t, golden)) {
				t.Errorf("%s differs from %s", file, golden)
			}
		}
	}
}

// TestCleanMavenReportsNameTheGaps checks that a clean result says in words what stays unchecked.
func TestCleanMavenReportsNameTheGaps(t *testing.T) {
	parallel(t)
	var scan []string
	for _, m := range savedInventory(t, func() string { _, out, _ := runProbe(t); return out }()).Modules {
		for _, p := range m.Packages {
			scan = append(scan, p.ID())
		}
	}
	slices.Sort(scan)
	target, maven := mavenTarget(t), filepath.Join(t.TempDir(), "out")
	mavenScanner(t, cleanScan(slices.Compact(scan)...), 0)
	expect(t, 0, mavenCentral(t, nil), "run", "--target", target, "--out", maven)

	target, gradle := gradleTarget(t), filepath.Join(t.TempDir(), "out")
	mavenScanner(t, cleanScan("org.example:text@1.2", "org.example:io@3.0"), 0)
	expect(t, 0, releaseLists(t, nil), "run", "--target", target, "--out", gradle, "--java-inventory", ".="+suppliedInventory(t, get(t, filepath.Join(suppliedData, "small.json"))))
	for out, want := range map[string]string{
		maven:  "No known advisories found. Not checked: what 1 profile of pom.xml brings in, because it was not active. The limits in the run conditions give 1 more reason.",
		gradle: "No known advisories found. Not checked: 3 components of the supplied inventory without a Maven package URL. The limits in the run conditions give 1 more reason.",
	} {
		for name, text := range mavenReports(t, out) {
			if !strings.Contains(text, want) {
				t.Errorf("%s does not say %q", name, want)
			}
		}
	}
}

// TestUnreadGradleReports checks the whole reports of a run that has only a Gradle project without an
// inventory: they name no part that Audit does not have for it and no option that does nothing.
func TestUnreadGradleReports(t *testing.T) {
	parallel(t)
	target := t.TempDir()
	put(t, filepath.Join(target, "build.gradle"), []byte("plugins { id 'java' }\n"))
	for _, flags := range [][]string{nil, {"--remediation-facts", "--publisher-advisories", "--package-freshness", "--inspect-artifacts"}} {
		out := filepath.Join(t.TempDir(), "out")
		expect(t, 3, testEnv(), append([]string{"run", "--target", target, "--out", out}, flags...)...)
		for name, text := range mavenReports(t, out) {
			for _, wrong := range []string{"--publisher-advisories", "--inspect-artifacts", "--remediation-facts", "ockfile", "requirements file", "Order: canonical", "one installed instance of",
				"not requested", "no companion", "was not used", "No supported projection", "Audit does not count installed copies for jvm", "\nActions"} {
				if strings.Contains(text, wrong) {
					t.Errorf("%v %s says %q", flags, name, wrong)
				}
			}
			for _, want := range []string{"Audit reads the file with --java-inventory .=<file>.", "Audit does not ask the publishers of Gradle packages yet.",
				"not inspected; Audit does not inspect the archives of Gradle packages yet.", "Audit does not look up support dates for Gradle packages yet."} {
				if !strings.Contains(text, want) {
					t.Errorf("%v %s does not say %q", flags, name, want)
				}
			}
		}
		const reason = `"copies_not_computed","message":"Audit does not count installed copies for Gradle yet, and the project was not audited"}` + "\n"
		if r := queryRun(t, "copy", "x", "--bundle", out); r.code != 3 || r.stderr != `{"error":`+reason {
			t.Errorf("copy: exit %d %s", r.code, r.stderr)
		}
		if r := queryRun(t, "deps", "--bundle", out); r.code != 0 || r.stdout != "" || r.stderr != `{"note":`+reason {
			t.Errorf("deps: exit %d %s", r.code, r.stderr)
		}
	}
}

// TestReportWithoutRawFiles checks that the page says why it marks no scope, and shows no backtick.
func TestReportWithoutRawFiles(t *testing.T) {
	parallel(t)
	const sentence = "This page does not mark the packages with the scope provided or system: the marks need the raw files of the run, in raw/."
	_, out, _ := runProbe(t)
	if strings.Contains(mavenReports(t, out)["report.html"], sentence) {
		t.Error("the page of a whole run says that its marks are missing")
	}
	if err := os.RemoveAll(filepath.Join(out, "raw")); err != nil {
		t.Fatal(err)
	}
	expect(t, 0, testEnv(), "report", "--out", out)
	page, _, _ := strings.Cut(string(get(t, filepath.Join(out, "report.html"))), "<script>")
	if text := html.UnescapeString(htmlTag.ReplaceAllString(page, "")); !strings.Contains(text, sentence) || strings.Contains(text, "`") {
		t.Errorf("the sentence %v, a backtick %v", strings.Contains(text, sentence), strings.Contains(text, "`"))
	}
}

// The shapes are packages whose ranges and releases differ from those of the other fixtures. A range is
// "introduced fixed <X" or "introduced last <X", and without an end it has only its start.
var shapes = map[string]struct {
	installed string
	ranges    [][]string // for each advisory
	releases  []string
}{
	"shape:next":        {"5.2.7", [][]string{{"5.2.0 <5.2.20"}, {"0 <=5.3.40", "6.1.0 <6.1.14"}, {"0 <=5.3.39", "6.1.0 <=6.1.21", "6.2.0 <6.2.19"}, {"5.0 <5.2.9", "6.2.19 <6.2.21"}}, []string{"5.2.7", "5.2.20", "5.3.39", "6.1.14", "6.2.18", "6.2.19", "6.2.21", "6.2.20"}},
	"shape:between":     {"1.0", [][]string{{"0 <=1.4", "2.0 <2.5"}}, []string{"1.0", "1.4", "1.5", "2.0", "2.5"}},
	"shape:gap-end":     {"1.0", [][]string{{"0 <=1.4", "1.6 <1.8"}}, []string{"1.0", "1.4", "1.5", "1.6"}},
	"shape:next-line":   {"1.0", [][]string{{"0 <=1.4", "1.6 <=1.7"}, {"0 <1.2", "2.1 <2.3"}}, []string{"1.0", "1.2", "1.5", "1.7", "2.0", "2.1", "2.3", "3.0"}},
	"shape:two-ranges":  {"1.0", [][]string{{"0 <1.5", "0.5 <=1.6"}, {"0 <1.2"}}, []string{"1.0", "1.2", "1.5", "1.6", "1.7"}},
	"shape:pre-release": {"1.0", [][]string{{"0 <=1.4"}}, []string{"1.0", "1.5-rc1", "2.0-M1", "2.0"}},
	"shape:only-pre":    {"1.0", [][]string{{"0 <=1.4"}}, []string{"1.0", "1.5-rc1"}},
	"shape:flavour":     {"31.0-jre", [][]string{{"0 <=31.0-jre"}}, []string{"31.0-jre", "31.5-android", "32.0-jre"}},
	"shape:other":       {"20.0", [][]string{{"0 <32.0-android"}}, []string{"20.0", "32.0-android", "32.0-jre"}},
	"shape:dated":       {"1.6.1", [][]string{{"0 <=1.6.1"}}, []string{"1.6.1", "20040902.021138"}},
	"shape:open":        {"1.0", [][]string{{"0"}, {"0 <1.2"}}, []string{"1.0", "1.2", "3.0"}},
	"shape:gone":        {"1.0", [][]string{{"0 <=1.0"}}, []string{"1.0"}},
}

// runShapes audits the shapes as the inventory of a Gradle build, alone or with the files of other projects beside it.
func runShapes(t *testing.T, beside map[string]string, args ...string) string {
	t.Helper()
	var components, packages []string
	releases := map[string][]string{}
	for n, name := range slices.Sorted(maps.Keys(shapes)) {
		s := shapes[name]
		group, artifact, _ := strings.Cut(name, ":")
		components = append(components, fmt.Sprintf(`{"type":"library","bom-ref":%q,"group":%q,"name":%q,"version":%q,"purl":"pkg:maven/%s/%s@%s?type=jar"}`, name, group, artifact, s.installed, group, artifact, s.installed))
		var groups, records []string
		for k, ranges := range s.ranges {
			id := fmt.Sprintf("GHSA-%04d-%04d-aaaa", n+2222, k+2222)
			var events []string
			for _, r := range ranges {
				start, end, _ := strings.Cut(r, " <")
				events = append(events, fmt.Sprintf(`{"introduced":%q}`, start))
				if last, found := strings.CutPrefix(end, "="); found {
					events = append(events, fmt.Sprintf(`{"last_affected":%q}`, last))
				} else if end != "" {
					events = append(events, fmt.Sprintf(`{"fixed":%q}`, end))
				}
				events[len(events)-1] += "\n"
			}
			var written []string
			for _, r := range strings.Split(strings.TrimSuffix(strings.Join(events, ","), "\n"), "\n,") {
				written = append(written, `{"type":"ECOSYSTEM","events":[`+r+`]}`)
			}
			groups = append(groups, fmt.Sprintf(`{"ids":[%q],"aliases":[%q],"max_severity":"7.5"}`, id, id))
			records = append(records, fmt.Sprintf(`{"id":%q,"summary":"s","database_specific":{"severity":"HIGH"},"affected":[{"package":{"ecosystem":"Maven","name":%q},"ranges":[%s]}]}`, id, name, strings.Join(written, ",")))
		}
		packages = append(packages, fmt.Sprintf(`{"package":{"name":%q,"version":%q,"ecosystem":"Maven"},"groups":[%s],"vulnerabilities":[%s]}`, name, s.installed, strings.Join(groups, ","), strings.Join(records, ",")))
		releases[name] = s.releases
	}
	document := `{"bomFormat":"CycloneDX","specVersion":"1.5","version":1,"metadata":{"component":{"type":"application","bom-ref":"app","group":"g","name":"app","version":"1"}},"components":[` + strings.Join(components, ",") + `]}`
	target, dir, code, out := gradleTarget(t), ".", 0, filepath.Join(t.TempDir(), "out")
	if beside != nil {
		target, dir, code = filepath.Dir(target), "shop", 3
	}
	for name, text := range beside {
		put(t, filepath.Join(target, name), []byte(text))
	}
	mavenScanner(t, []byte(`{"results":[{"source":{"path":"bom.cdx.json","type":"sbom"},"packages":[`+strings.Join(packages, ",")+`]}]}`), 1)
	expect(t, code, releaseLists(t, releases), append([]string{"run", "--target", target, "--out", out, "--java-inventory", dir + "=" + suppliedInventory(t, []byte(document))}, args...)...)
	return out
}

var namedRelease = regexp.MustCompile(`in the (\d+) line is (\S+?)( \(a major version\))?\. It is outside the range of every advisory listed for the installed version\.`)

// majorOf is the first number of a version.
func majorOf(version string) string { return regexp.MustCompile(`^\d*`).FindString(version) }

// whyNoRelease recomputes why a row names no later release, from the saved ranges and the releases of the kind.
func whyNoRelease(l model.Library, listed, later, others []string, clear func(string) bool) string {
	namesFix := func(a model.Advisory) bool {
		return slices.ContainsFunc(strings.Split(a.Affected, "||"), func(part string) bool {
			inside, _ := model.MavenMatchRange(l.Version, part)
			return inside && strings.Contains(part, "<") && !strings.Contains(part, "<=")
		})
	}
	why := ""
	switch {
	case l.Fix.Target == "" && slices.ContainsFunc(l.Advisories, namesFix):
		why = "An advisory names a fixed version, but no later stable release of the same kind on Maven Central clears all such advisories."
	case clear(cmp.Or(l.Fix.Target, l.Version)):
		return "is outside the range of every advisory listed for the installed version."
	case slices.ContainsFunc(l.Advisories, func(a model.Advisory) bool { return a.Affected == "" }):
		return "because Audit cannot compare one with every advisory."
	case listed == nil:
		return "the list of releases is in the raw files of the run, in raw/."
	case len(later) == 0:
		why = "Maven Central has no later stable release of the same kind."
	default:
		why = "the newest stable release of the same kind on Maven Central, " + later[len(later)-1] + ", is inside the range of an advisory listed for the installed version."
	}
	if len(others) > 0 && clear(others[len(others)-1]) {
		why += " A later release of another kind is outside"
	}
	return why
}

// TestJavaReportsKeepTheirProperties walks every project of some runs and checks what holds for each: a later
// release that a page names, or the reason why it names none, follows from the saved files, no text sends the
// reader to packages that were not saved, no option is named that does nothing, and each limit has words. The
// checks read the saved files and use no function of the reports.
func TestJavaReportsKeepTheirProperties(t *testing.T) {
	parallel(t)
	const coordinate = "<groupId>g</groupId><artifactId>a</artifactId><version>1</version>"
	const misspelt = coordinate + "<dependencies><dependancy/></dependencies>"
	project := func(pom string) string { return "<project><modelVersion>4.0.0</modelVersion>" + pom + "</project>" }
	failing := func(changed map[string]*string, pom string) string {
		target, out := t.TempDir(), filepath.Join(t.TempDir(), "out")
		put(t, filepath.Join(target, "pom.xml"), []byte(project(pom)))
		mavenScanner(t, cleanScan(), 0)
		expect(t, 3, mavenCentral(t, changed), "run", "--target", target, "--out", out)
		return out
	}
	unread := func() string {
		target, out := t.TempDir(), filepath.Join(t.TempDir(), "out")
		put(t, filepath.Join(target, "build.gradle"), nil)
		expect(t, 3, testEnv(), "run", "--target", target, "--out", out)
		return out
	}
	clean := func() string {
		target, out := gradleTarget(t), filepath.Join(t.TempDir(), "out")
		mavenScanner(t, cleanScan("org.example:text@1.2", "org.example:io@3.0"), 0)
		expect(t, 0, releaseLists(t, nil), "run", "--target", target, "--out", out, "--java-inventory", ".="+suppliedInventory(t, get(t, filepath.Join(suppliedData, "small.json"))))
		return out
	}
	_, probe, _ := runProbe(t)
	_, _, gradle := runGradle(t, gradleDocument(t))
	bare := filepath.Join(t.TempDir(), "bare")
	copyTree(t, probe, bare)
	if err := os.RemoveAll(filepath.Join(bare, "raw")); err != nil {
		t.Fatal(err)
	}
	expect(t, 0, testEnv(), "report", "--out", bare)
	named, refused := 0, 0
	for name, out := range map[string]string{
		"probe": probe, "gradle": gradle, "shapes": runShapes(t, nil), "without raw": bare, "unread": unread(), "clean": clean(),
		"options":  runShapes(t, nil, "--remediation-facts", "--publisher-advisories", "--package-freshness", "--inspect-artifacts"),
		"mixed":    runShapes(t, map[string]string{"a/pom.xml": project(misspelt), "z/build.gradle": ""}),
		"parent":   failing(map[string]*string{"x/p/1/p-1.pom": nil}, "<parent><groupId>x</groupId><artifactId>p</artifactId><version>1</version></parent><artifactId>a</artifactId>"),
		"version":  failing(map[string]*string{"x/b/9/b-9.pom": nil}, coordinate+"<dependencies><dependency><groupId>x</groupId><artifactId>b</artifactId><version>9</version></dependency></dependencies>"),
		"misspelt": failing(nil, misspelt),
	} {
		f := findings(t, out)
		if want := map[bool]int{true: 3, false: 1}[name == "mixed"]; len(f.Projects) != want {
			t.Fatalf("%s: %d projects, want %d", name, len(f.Projects), want)
		}
		page, _, _ := strings.Cut(string(get(t, filepath.Join(out, "report.html"))), "<script>")
		page, unfixed, _ := strings.Cut(page, "<h3>No single fix recorded</h3>")
		unfixed, _, _ = strings.Cut(unfixed, `id="advisories"`)
		if n := strings.Count(unfixed, laterReleaseNote); n > 1 || n == 0 && strings.Contains(unfixed, "the installed version.") {
			t.Errorf("%s: the note stands %d times in the list", name, n)
		}
		for i, p := range f.Projects {
			name := name + " " + p.Dir
			texts := mavenReports(t, out)
			saved, listed := false, map[string][]string{}
			if data, err := os.ReadFile(filepath.Join(out, "raw", "projects", fmt.Sprint(i+1), inventoryName)); err == nil {
				inv, err := inventory.Decode(data)
				if err != nil {
					t.Fatal(err)
				}
				for _, m := range inv.Modules {
					saved = saved || slices.ContainsFunc(m.Packages, func(p inventory.Package) bool { return p.Missing == "" })
				}
				for _, r := range inv.Releases {
					listed[r.Name] = r.Versions
				}
			}
			if out != bare {
				texts["summary"] = queryOK(t, "summary", "--bundle", out)
				if !strings.Contains(texts["summary"], p.Dir+" ("+p.Ecosystem+"): ") || !strings.Contains(texts["summary"], "leave this project out") {
					t.Errorf("%s: the summary does not name the project: %s", name, texts["summary"])
				}
				for _, args := range [][]string{{"deps"}, {"residual"}, {"copy", "x"}, {"why", "x"}} {
					query, text := args[0], queryRun(t, append(args, "--bundle", out, "--project", p.Dir)...).stderr
					texts[query] = text
					if sent := strings.Contains(text, "with its paths and fix target"); sent != (saved && len(p.Libraries) > 0) {
						t.Errorf("%s: %s sends the reader to the packages: %v, saved: %v, vulnerable: %d", name, query, sent, saved, len(p.Libraries))
					}
					if none := strings.Contains(text, "no vulnerable package was found"); none != (saved && len(p.Libraries) == 0 && p.Status == "audited") {
						t.Errorf("%s: %s says that no vulnerable package was found: %v", name, query, none)
					}
					if p.Status == "failed" && !strings.Contains(text, "failed") {
						t.Errorf("%s: %s does not say that the project failed: %s", name, query, text)
					}
				}
			}
			for file, text := range texts {
				for _, wrong := range []string{"--publisher-advisories", "--inspect-artifacts", "--remediation-facts", "has no words for"} {
					if strings.Contains(text, wrong) {
						t.Errorf("%s: %s says %q", name, file, wrong)
					}
				}
				if strings.Contains(text, "Names behind the limits") && !slices.ContainsFunc(f.Projects, func(p model.Project) bool { return len(projectLimits(f, p)) > 0 }) {
					t.Errorf("%s: %s names the place of the names behind no limit", name, file)
				}
			}

			// A row names the newest release of the lowest major line in which that one is clear, or the reason why there is none.
			_, section, found := strings.Cut(page, fmt.Sprintf(`id="project-%d-%s"`, i, p.Ecosystem))
			if section, _, _ = strings.Cut(section, ` id="project-`); !found {
				t.Fatalf("%s: no section on the page", name)
			}
			reasons := 0
			for _, l := range p.Libraries {
				open := l.Fix.Target == "" || len(l.Fix.Unresolved) > 0
				here := cmp.Or(l.Fix.Target, l.Version)
				clear := func(version string) bool {
					return !slices.ContainsFunc(l.Advisories, func(a model.Advisory) bool {
						inside, understood := model.MavenMatchRange(version, a.Affected)
						return inside || !understood
					})
				}
				var later, others, ways []string
				for _, r := range slices.SortedFunc(slices.Values(listed[l.Name]), model.MavenCompare) {
					if model.MavenCompare(r, here) <= 0 || model.MavenPreRelease(r) {
						continue
					}
					if model.MavenEligible(l.Version, r) {
						later = append(later, r)
					} else {
						others = append(others, r)
					}
				}
				for n, r := range later {
					if (n+1 == len(later) || majorOf(later[n+1]) != majorOf(r)) && clear(r) {
						ways = append(ways, r)
					}
				}
				rows := 0
				for _, row := range strings.Split(section, "<tr")[1:] {
					if !strings.Contains(row, `data-name="`+l.Name+`"`) || !strings.Contains(row, l.Version) {
						continue
					}
					rows++
					text := html.UnescapeString(htmlTag.ReplaceAllString(row, ""))
					if open {
						reasons++
					}
					got := namedRelease.FindStringSubmatch(text)
					// Another release of the package in the note can only be a last affected version.
					_, note, _ := strings.Cut(text, "unresolved")
					for _, word := range strings.FieldsFunc(note, func(r rune) bool { return strings.ContainsRune(" (),;", r) }) {
						word = strings.TrimSuffix(word, ".")
						if slices.Contains(listed[l.Name], word) && model.MavenCompare(word, here) > 0 && (got == nil || word != got[2]) &&
							!slices.ContainsFunc(l.Advisories, func(a model.Advisory) bool { return strings.Contains(a.Affected+" ", "<="+word+" ") }) &&
							!strings.Contains(note, "Maven Central, "+word+", is inside") {
							t.Errorf("%s: %s names %s beside its way on: %s", name, l.Name, word, note)
						}
					}
					switch {
					case got == nil && open && !clear(here) && len(ways) > 0:
						t.Errorf("%s: %s %s names no release, and %s is one", name, l.Name, l.Version, ways[0])
					case got == nil && open:
						refused++
						why := whyNoRelease(l, listed[l.Name], later, others, clear)
						if !strings.Contains(text, why) || strings.Contains(text, "release of another kind") != strings.Contains(why, "release of another kind") {
							t.Errorf("%s: %s %s does not say %q: %s", name, l.Name, l.Version, why, text)
						}
					case got == nil:
					case !open || clear(here) || len(ways) == 0 || got[2] != ways[0] || got[1] != majorOf(got[2]) || (got[3] != "") != (got[1] != majorOf(l.Version)):
						t.Errorf("%s: %s %s names %q, want the lowest of %q", name, l.Name, l.Version, got, ways)
					default:
						named++
					}
				}
				if rows == 0 {
					t.Errorf("%s: no row for %s", name, l.Name)
				}
			}
			if n := strings.Count(section, laterReleaseNote); n != min(reasons, 1) {
				t.Errorf("%s: the note stands %d times above %d rows with a reason", name, n, reasons)
			}
		}
	}
	if named < 12 || refused < 12 {
		t.Errorf("%d rows name a release and %d do not, so the walk checks too little", named, refused)
	}
}

// laterReleaseNote is the part of the note that says what a named release was not compared with.
const laterReleaseNote = "A later version can have advisories of its own, which this audit did not ask for."

// TestQueryNamesTheProjectsWithoutCopies checks a run with an npm and a Maven project: an answer from copies
// says that the Maven project is not in it.
func TestQueryNamesTheProjectsWithoutCopies(t *testing.T) {
	_, out, _ := runProbe(t)
	manifest := runManifest(t, out)
	files, err := schema.OpenRoot(out)
	if err != nil {
		t.Fatal(err)
	}
	defer files.Close()
	q := &queryBundle{m: manifest, hasRun: true, files: files}
	npm := manifest.Projects[0]
	npm.Project.Dir, npm.Project.Ecosystem, npm.Inventory = "web", "npm", nil
	q.m.Projects = append(q.m.Projects, npm)
	const name = "commons-fileupload:commons-fileupload"
	line := outLine{obj: object{{"id", "x"}}}
	for _, c := range []struct {
		project string
		note    bool
	}{{"", true}, {".", true}, {"web", false}} {
		lines, err := q.orNoCopies(queryOptions{project: c.project}, []outLine{line})
		var qe *queryError
		if errors.As(err, &qe) != c.note || c.note && (qe.exit != exitOK || len(qe.lines) != 1) || !c.note && len(lines) != 1 {
			t.Errorf("project %q: %d lines, %v", c.project, len(lines), err)
		}
		if err := q.unknownCopy(queryOptions{project: c.project, args: []string{"nope"}}); err.Error() != `{"error":"unknown_id","id":"nope"}` {
			t.Errorf("project %q: a name that no inventory has: %v", c.project, err)
		}
		for id, want := range map[string]string{name: "copies_not_computed", name + "@1.4": "copies_not_computed", "nope": "unknown_id"} {
			if !c.note {
				want = "unknown_id"
			}
			if err := q.unknownCopy(queryOptions{project: c.project, args: []string{id}}); !strings.Contains(err.Error(), `{"error":"`+want+`"`) {
				t.Errorf("project %q, %s: %v", c.project, id, err)
			}
		}
	}
	if _, only := q.noCopies(""); only {
		t.Error("the npm project has copies")
	}
}
