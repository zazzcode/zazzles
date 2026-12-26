package cli

import (
	"bytes"
	"fmt"
	"html"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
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
			for _, want := range []string{"This report has no step-by-step plan for " + name + ".", "Audit does not build recommendations for " + name + " yet.",
				"Audit does not look up support dates for " + name + " packages yet.", "Audit does not ask the publishers of " + name + " packages yet.",
				"not inspected; Audit does not inspect the archives of " + name + " packages yet."} {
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
	const mark = `<td class="scope-column">prod<span class="fix-note"><code>provided</code></span></td>`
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
	// Maven Central lists no later release of Commons IO, and no advisory of Commons Lang names a fix.
	releases := maps.Clone(gradleReleases)
	releases["commons-io:commons-io"] = []string{"2.6", "2.7"}
	scan := bytes.ReplaceAll(get(t, filepath.Join(suppliedData, "gradle-scan.json")), []byte(`"fixed": "3.18.0"`), []byte(`"last_affected": "3.17.0"`))
	target, out := gradleTarget(t), filepath.Join(t.TempDir(), "out")
	mavenScanner(t, scan, 1)
	expect(t, 0, releaseLists(t, releases), "run", "--target", target, "--out", out, "--java-inventory", ".="+suppliedInventory(t, gradleDocument(t)))
	text := mavenReports(t, out)["report.html"]
	for row, want := range map[string]string{
		"commons-io:commons-io 2.7 · ":               "An advisory names a fixed version, but no later stable release on Maven Central clears all such advisories. Audit counts only releases of the same kind: -jre is not followed by -android, nor a number by a date.",
		"org.apache.commons:commons-lang3 3.17.0 · ": "The advisories name no fixed version for this version.",
	} {
		if !strings.Contains(text, row+want) {
			t.Errorf("no reason after %q", row)
		}
		if strings.Count(text, want) != 2 {
			t.Errorf("%q must stand in the table and in the list, once each", want)
		}
	}
}

// TestMavenReportsShowTheWholeReason checks four ways in which a project fails, and that the reports name the
// inventory of the build when a package or a parent is not on Maven Central.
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
	}{
		{"no XML", "not XML", nil, "pom.xml", false},
		{"a parent that is nowhere", `<project><modelVersion>4.0.0</modelVersion><parent><groupId>org.example.private</groupId><artifactId>parent</artifactId><version>1</version></parent>` +
			`<artifactId>a</artifactId></project>`, map[string]*string{"org/example/private/parent/1/parent-1.pom": nil}, "Not on Maven Central, and Audit reads no other repository: org/example/private/parent/1/parent-1.pom", true},
		{"packages that Maven Central does not hold", "", absent, "Maven Central does not hold org.apache.commons:commons-collections4:4.1", true},
		{"no version in the range", `<project><modelVersion>4.0.0</modelVersion><groupId>g</groupId><artifactId>a</artifactId><version>1</version><dependencies><dependency>` +
			`<groupId>commons-fileupload</groupId><artifactId>commons-fileupload</artifactId><version>[99.0,)</version></dependency></dependencies></project>`,
			nil, "no version of commons-fileupload:commons-fileupload is within [99.0,)", false},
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
	const reason = `"copies_not_computed","message":"Audit does not count installed copies for Maven yet; the packages, paths and fix targets are in findings.json"}` + "\n"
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
