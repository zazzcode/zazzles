package cli

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/inventory"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/maven"
	"github.com/zazzcode/zazzles/audit/internal/schema"
)

// The run of a test is at fixedTime, 2026-11-29 12:00 UTC.
const (
	youngRelease = "2026-11-29T02:00:00Z"
	youngUntil   = "2026-11-30T02:00:00Z"
	oldRelease   = "2026-11-25T02:00:00Z"
	notHeld      = "404"
	refused      = "403"
)

// publishTimes gives the lists and the releases of Maven Central their times: a key is a package, or a package
// and a version. It returns the folder pages that the run asks for.
func publishTimes(t *testing.T, env Env, times map[string]string) (Env, *[]string) {
	t.Helper()
	paths := map[string]string{}
	for key, at := range times {
		path := maven.ReleaseList(key)
		if name, version, ok := strings.Cut(key, " "); ok {
			path = maven.ReleaseFolder(name, version)
		}
		paths[maven.Central+path] = at
	}
	asked, inner := &[]string{}, env.packageTransport
	env.packageTransport = adviceTransport(func(r *http.Request) (*http.Response, error) {
		url := r.URL.String()
		at, known := paths[url]
		folder := strings.HasSuffix(url, "/")
		if folder {
			*asked = append(*asked, strings.TrimPrefix(url, maven.Central))
		}
		if !known {
			return inner.RoundTrip(r)
		}
		switch at {
		case notHeld:
			return &http.Response{StatusCode: http.StatusNotFound, Body: http.NoBody}, nil
		case refused:
			return &http.Response{StatusCode: http.StatusForbidden, Body: http.NoBody}, nil
		}
		reply := listReply("<html></html>")
		if !folder {
			var err error
			if reply, err = inner.RoundTrip(r); err != nil {
				return nil, err
			}
		}
		when, err := time.Parse(time.RFC3339, at)
		if err != nil {
			t.Error(err)
		}
		reply.Header.Set("Last-Modified", when.Format(http.TimeFormat))
		return reply, nil
	})
	return env, asked
}

// youngProbe is a run of the probe in which Maven Central changed five of its lists on the same day.
func youngProbe(t *testing.T, args ...string) (out string, asked []string) {
	t.Helper()
	target, out := mavenTarget(t), filepath.Join(t.TempDir(), "out")
	mavenScanner(t, probeScan(t), 1)
	env, paths := publishTimes(t, mavenCentral(t, map[string]*string{
		releaseList("org.yaml:snakeyaml"):                    releaseListText("1.33", "2.0"),
		releaseList("commons-io:commons-io"):                 releaseListText("2.11.0", "2.14.0"),
		releaseList("commons-fileupload:commons-fileupload"): releaseListText("1.4", "1.5", "1.6.0"),
		releaseList("com.mysql:mysql-connector-j"):           releaseListText("8.0.33", "8.2.0"),
		releaseList("com.google.protobuf:protobuf-java"):     releaseListText("3.21.9", "3.25.5", "4.27.5"),
	}), map[string]string{
		"org.yaml:snakeyaml": youngRelease, "org.yaml:snakeyaml 2.0": refused,
		"commons-io:commons-io": youngRelease, "commons-io:commons-io 2.14.0": youngRelease,
		"commons-fileupload:commons-fileupload": youngRelease, "commons-fileupload:commons-fileupload 1.6.0": youngRelease, "commons-fileupload:commons-fileupload 1.5": oldRelease,
		"com.mysql:mysql-connector-j": youngRelease, "com.mysql:mysql-connector-j 8.2.0": notHeld,
		"com.google.protobuf:protobuf-java": youngRelease, "com.google.protobuf:protobuf-java 3.25.5": youngRelease, "com.google.protobuf:protobuf-java 4.27.5": oldRelease,
	})
	expect(t, 0, env, append([]string{"run", "--target", target, "--out", out}, args...)...)
	return out, *paths
}

func fixesOf(p model.Project) map[string]model.Fix {
	fixes := map[string]model.Fix{}
	for _, l := range p.Libraries {
		fixes[l.Name] = l.Fix
	}
	return fixes
}

func TestMavenFixTooYoung(t *testing.T) {
	parallel(t)
	out, asked := youngProbe(t)
	f := findings(t, out)
	p := mavenProjectOf(t, f)
	young := func(version, change string, clears ...string) []model.TooNew {
		return []model.TooNew{{Target: version, Change: change, Published: youngRelease, InstallableAt: youngUntil, Clears: clears}}
	}
	const unknown = model.ReleaseAgeUnknown
	fixes := fixesOf(p)
	for name, want := range map[string]model.Fix{
		"org.yaml:snakeyaml":                    {Target: "2.0", AgeReason: unknown},
		"commons-io:commons-io":                 {TooNew: young("2.14.0", "minor", "CVE-2024-47554"), Unresolved: []string{"CVE-2024-47554"}},
		"commons-fileupload:commons-fileupload": {Target: "1.5", TooNew: young("1.6.0", "minor", "CVE-2023-24998", "CVE-2025-48976"), Unresolved: []string{"CVE-2025-48976"}},
		"com.mysql:mysql-connector-j":           {Target: "8.2.0", AgeReason: unknown},
		"com.google.protobuf:protobuf-java":     {Target: "4.27.5", TooNew: young("3.25.5", "minor", "CVE-2024-7254")},
	} {
		got := fixes[name]
		if got.TooNew != nil {
			slices.Sort(got.TooNew[0].Clears)
		}
		if got.Target != want.Target || got.Available != (want.Target != "") || got.AgeReason != want.AgeReason || !reflect.DeepEqual(got.TooNew, want.TooNew) || !slices.Equal(got.Unresolved, want.Unresolved) {
			t.Errorf("%s: %+v %+v", name, got, got.TooNew)
		}
	}
	// The five other packages have lists that did not change, so nothing is asked and nothing is said.
	if len(asked) != 7 {
		t.Errorf("asked for %q", asked)
	}
	limits := projectLimits(f, p)
	if want := "1 vulnerable package has no fix target, and a release that clears at least one of its advisories is younger than the minimum release age"; !slices.Contains(limits, want) || targetCounts(limits) != len(p.Libraries) {
		t.Errorf("limits %q", limits)
	}
	if _, err := schema.ValidateBundle(out, recommendationEvaluator); err != nil {
		t.Error(err)
	}
	reports := mavenReports(t, out)
	for name, text := range reports {
		for _, want := range []string{
			"Fixes too new to install",
			"commons-io:commons-io 2.14.0 was published " + youngRelease + " and can be installed from " + youngUntil + " (minor; clears 1 of 1 advisory; no older release is a fix target)",
			"com.google.protobuf:protobuf-java 3.25.5 was published " + youngRelease + " and can be installed from " + youngUntil + " (minor; clears 1 of 1 advisory; the fix target 4.27.5 (major) clears the same)",
			"(minor; clears 2 of 2 advisories; of these, the fix target 1.5 (minor) leaves open CVE-2025-48976)",
			"Fix targets of unknown age", "com.mysql:mysql-connector-j 8.2.0; org.yaml:snakeyaml 2.0.",
		} {
			if !strings.Contains(text, want) {
				t.Errorf("%s does not say %q", name, want)
			}
		}
		if strings.Contains(text, "clears all such advisories") {
			t.Errorf("%s says that no release clears", name)
		}
	}
	page := reports["report.html"]
	for want, times := range map[string]int{
		// In the table and in the list of packages without a fix.
		"Too new to install: 2.14.0 (minor) was published " + youngRelease + " and can be installed from " + youngUntil + ". It clears 1 of 1 advisory; no older release is a fix target.": 2,
		"Too new to install: 3.25.5 (minor) was published ":                                                       1,
		"The publish time of the target is not known, so the target can be younger than the minimum release age.": 2,
	} {
		if got := strings.Count(page, want); got != times {
			t.Errorf("the page says %d times %q", got, want)
		}
	}
}

// A replay has other clocks and no network. The second one reads what the first one saved.
func TestMavenFixAgeReplay(t *testing.T) {
	parallel(t)
	out, _ := youngProbe(t)
	again := func(from string, now time.Time) string {
		dir, env := filepath.Join(t.TempDir(), "again"), testEnv()
		env.Now = func() time.Time { return now }
		env.packageTransport, env.advisoryTransport = failingTransport(t), failingTransport(t)
		expect(t, 0, env, "ingest", "--raw", filepath.Join(from, "raw"), "--out", dir)
		return dir
	}
	first := again(out, fixedTime)
	sameRun(t, out, first)
	later := again(again(out, fixedTime.AddDate(0, 1, 0)), fixedTime.AddDate(0, 2, 0))
	if a, b := mavenProjectOf(t, findings(t, out)), mavenProjectOf(t, findings(t, later)); !reflect.DeepEqual(a.Libraries, b.Libraries) {
		t.Error("a later replay gives other fixes")
	}
	for _, name := range []string{digestName, "summary.md"} {
		if a, b := ageLines(get(t, filepath.Join(out, name))), ageLines(get(t, filepath.Join(later, name))); len(a) != 3 || !slices.Equal(a, b) {
			t.Errorf("%s: %q and %q", name, a, b)
		}
	}
}

func ageLines(text []byte) []string {
	return slices.DeleteFunc(strings.Split(string(text), "\n"), func(line string) bool {
		return !strings.Contains(line, "effective 1440 minutes (`zazzles-floor`)") && !strings.Contains(line, "Fixes too new") && !strings.Contains(line, "unknown age")
	})
}

// A list that is older than the minimum shows that all its releases are, so none is asked for.
func TestMavenOldListAsksNoTime(t *testing.T) {
	parallel(t)
	target, out := mavenTarget(t), filepath.Join(t.TempDir(), "out")
	mavenScanner(t, probeScan(t), 1)
	env, asked := publishTimes(t, mavenCentral(t, nil), nil)
	expect(t, 0, env, "run", "--target", target, "--out", out)
	i := savedInventory(t, out)
	if len(*asked) != 0 || i.ReleasesAt != fixedTime.Format(time.RFC3339Nano) || len(i.Releases) != 10 {
		t.Errorf("asked for %q, %d lists at %q", *asked, len(i.Releases), i.ReleasesAt)
	}
	for _, r := range i.Releases {
		if r.Changed != "2026-11-01T08:00:00Z" || r.Published != nil {
			t.Errorf("%s: %q %v", r.Name, r.Changed, r.Published)
		}
	}
	for name, fix := range fixesOf(mavenProjectOf(t, findings(t, out))) {
		if fix.AgeReason != "" || fix.TooNew != nil {
			t.Errorf("%s: %+v", name, fix)
		}
	}
}

func TestMavenMinReleaseAge(t *testing.T) {
	parallel(t)
	for _, c := range []struct {
		flag, saved, target string
		// asked says that single releases were asked for, which a list older than the minimum makes needless.
		asked bool
	}{
		{"0", "0s", "3.25.5", false},
		{"1h", "1h0m0s", "3.25.5", false}, // published ten hours before the run
		{"200h", "200h0m0s", "", true},    // 4.27.5 is four days old
	} {
		out, asked := youngProbe(t, "--min-release-age", c.flag)
		f := findings(t, out)
		if got := f.Run.Options.MinReleaseAge; got != c.saved || !slices.Contains(f.Run.Args, "--min-release-age="+c.saved) {
			t.Errorf("%s: saved %q, %q", c.flag, got, f.Run.Args)
		}
		if got := fixesOf(mavenProjectOf(t, f))["com.google.protobuf:protobuf-java"].Target; got != c.target || (len(asked) > 0) != c.asked {
			t.Errorf("%s: target %q, asked %q", c.flag, got, asked)
		}
		if off := savedInventory(t, out).ReleasesAt == ""; off != (c.flag == "0") {
			t.Errorf("%s: times saved %v", c.flag, !off)
		}
		sameRun(t, out, replayed(t, 0, out))
	}
}

func TestGradleFixTooYoung(t *testing.T) {
	parallel(t)
	target, out := gradleTarget(t), filepath.Join(t.TempDir(), "out")
	mavenScanner(t, get(t, filepath.Join(suppliedData, "gradle-scan.json")), 1)
	const name = "commons-io:commons-io"
	env, _ := publishTimes(t, releaseLists(t, gradleReleases), map[string]string{name: youngRelease, name + " 2.14.0": youngRelease, name + " 2.15.0": oldRelease})
	expect(t, 0, env, "run", "--target", target, "--out", out, "--java-inventory", ".="+suppliedInventory(t, gradleDocument(t)))
	fix := fixesOf(findings(t, out).Projects[0])[name]
	if fix.Target != "2.15.0" || len(fix.TooNew) != 1 || fix.TooNew[0].Target != "2.14.0" {
		t.Errorf("%+v", fix)
	}
	sameRun(t, out, replayed(t, 0, out))
}

// oneProbe is a run of the probe with other releases and advisories of one package, whose list changed ten hours
// before the run. An advisory is its ranges, such as "0 <1.34, 2.0 <2.1"; "0 <=1.33" ends in a last affected version.
// " & " stands between the records of one CVE.
func oneProbe(t *testing.T, versions []string, times map[string]string, advisories []string, args ...string) (out string, asked []string) {
	t.Helper()
	const name = "org.yaml:snakeyaml"
	var scan map[string]any
	if err := json.Unmarshal(probeScan(t), &scan); err != nil {
		t.Fatal(err)
	}
	var records []any
	for n, advisory := range advisories {
		for _, record := range strings.Split(advisory, " & ") {
			var events []any
			for _, part := range strings.Split(record, ", ") {
				start, end, _ := strings.Cut(part, " <")
				kind := "fixed"
				if last, ok := strings.CutPrefix(end, "="); ok {
					kind, end = "last_affected", last
				}
				events = append(events, map[string]any{"introduced": start}, map[string]any{kind: end})
			}
			row := map[string]any{"id": fmt.Sprintf("GHSA-%d222-2222-2222", len(records)+2), "affected": []any{map[string]any{
				"package": map[string]any{"ecosystem": "Maven", "name": name}, "ranges": []any{map[string]any{"type": "ECOSYSTEM", "events": events}}}}}
			if strings.Contains(advisory, " & ") {
				row["aliases"] = []string{fmt.Sprintf("CVE-2026-%d", 1111+n)}
			}
			records = append(records, row)
		}
	}
	for _, row := range scan["results"].([]any)[0].(map[string]any)["packages"].([]any) {
		if row := row.(map[string]any); row["package"].(map[string]any)["name"] == name {
			row["vulnerabilities"], row["groups"] = records, []any{}
		}
	}
	raw, err := json.Marshal(scan)
	if err != nil {
		t.Fatal(err)
	}
	all := map[string]string{name: youngRelease}
	for version, at := range times {
		all[name+" "+version] = at
	}
	target, out := mavenTarget(t), filepath.Join(t.TempDir(), "out")
	mavenScanner(t, raw, 1)
	env, paths := publishTimes(t, mavenCentral(t, map[string]*string{releaseList(name): releaseListText(versions...)}), all)
	expect(t, 0, env, append([]string{"run", "--target", target, "--out", out}, args...)...)
	sameRun(t, out, replayed(t, 0, out))
	return out, *paths
}

func snakeyaml(t *testing.T, out string) model.Fix {
	t.Helper()
	return fixesOf(mavenProjectOf(t, findings(t, out)))["org.yaml:snakeyaml"]
}

// A release that is too young makes a second advisory decide, and no release clears both. The older one stays the target.
func TestMavenYoungReleaseTakesNoTarget(t *testing.T) {
	parallel(t)
	out, asked := oneProbe(t, []string{"1.33", "1.34", "2.0"}, map[string]string{"1.34": oldRelease, "2.0": youngRelease}, []string{"0 <1.34, 2.0 <2.1", "0 <2.0"})
	fix := snakeyaml(t, out)
	if fix.Target != "1.34" || !slices.Equal(fix.Unresolved, []string{"GHSA-3222-2222-2222"}) || len(fix.TooNew) != 1 || fix.TooNew[0].Target != "2.0" || !slices.Equal(fix.TooNew[0].Clears, fix.Unresolved) {
		t.Errorf("%+v", fix)
	}
	if len(asked) != 2 {
		t.Errorf("asked for %q", asked)
	}
}

// One CVE has a record that names the fix 2.0 and one that gives the last affected 1.33. A young 2.0 is named in every
// report, and none says that no release clears.
func TestMavenYoungReleaseOfTwoRecords(t *testing.T) {
	parallel(t)
	const tooNew = "2.0 was published " + youngRelease + " and can be installed from " + youngUntil + " (major; clears 1 of 1 advisory; "
	for _, c := range []struct {
		name     string
		versions []string
		times    map[string]string
		target   string
		row      string // in the digest and the summary
	}{
		{"2.0 is old", []string{"1.33", "2.0"}, map[string]string{"2.0": oldRelease}, "2.0", ""},
		{"2.0 is young", []string{"1.33", "2.0"}, map[string]string{"2.0": youngRelease}, "", tooNew + "no older release is a fix target)"},
		{"3.0 is old", []string{"1.33", "2.0", "3.0"}, map[string]string{"2.0": youngRelease, "3.0": oldRelease}, "3.0", tooNew + "the fix target 3.0 (major) clears the same)"},
	} {
		out, _ := oneProbe(t, c.versions, c.times, []string{"0 <2.0 & 0 <=1.33"})
		fix := snakeyaml(t, out)
		if fix.Target != c.target || (len(fix.TooNew) == 1 && fix.TooNew[0].Target == "2.0") != (c.row != "") {
			t.Errorf("%s: %+v", c.name, fix)
		}
		for name, text := range mavenReports(t, out) {
			if name != "report.html" && !strings.Contains(text, c.row) {
				t.Errorf("%s: %s does not say %q", c.name, name, c.row)
			}
			if (strings.Contains(text, "Too new to install: 2.0 (major)") || strings.Contains(text, "Fixes too new to install")) != (c.row != "") {
				t.Errorf("%s: %s names 2.0 as too new, or does not", c.name, name)
			}
			if strings.Contains(text, "clears all such advisories") {
				t.Errorf("%s: %s says that no release clears", c.name, name)
			}
			// The target is outside the ranges too, and the page still says why the advisory is unresolved.
			if name == "report.html" && c.target != "" && !strings.Contains(text, "has ranges that do not hold the target") {
				t.Errorf("%s: the page does not say why the advisory is unresolved", c.name)
			}
		}
	}
}

// 1.34 is old and clears the first advisory, a young 2.0.9 and an old 2.1.3 clear the second, and none clears both. The page
// says that, and not that no release clears the first.
func TestMavenYoungReleaseBesideConflict(t *testing.T) {
	parallel(t)
	out, _ := oneProbe(t, []string{"1.33", "1.34", "2.0.9", "2.1.3"}, map[string]string{"1.34": oldRelease, "2.0.9": youngRelease, "2.1.3": oldRelease},
		[]string{"0 <1.34, 2.0 <3", "0 <2.0.9, 2.1 <2.1.3"})
	if fix := snakeyaml(t, out); fix.Target != "" || len(fix.TooNew) != 1 || fix.TooNew[0].Target != "2.0.9" {
		t.Errorf("%+v", fix)
	}
	page := mavenReports(t, out)["report.html"]
	for _, want := range []string{"It clears 1 of 2 advisories; no older release is a fix target.", "no later stable release of the same kind on Maven Central clears all such advisories."} {
		if !strings.Contains(page, want) {
			t.Errorf("the page does not say %q", want)
		}
	}
	if strings.Contains(page, "cleared by no later stable release") {
		t.Error("the page says that no release clears an advisory")
	}
}

// The page does not say of a release whose time it gives that its age is not known, and it says so of another one.
func TestMavenNextReleaseAge(t *testing.T) {
	parallel(t)
	const notKnown, tooYoung = "Audit does not know its age", "It is younger than the minimum release age."
	out, _ := oneProbe(t, []string{"1.33", "2.0"}, map[string]string{"2.0": youngRelease}, []string{"0 <2.0", "0 <=1.33"})
	page := mavenReports(t, out)["report.html"]
	for _, want := range []string{"Too new to install: 2.0 (major)", "line is 2.0 (a major version)", tooYoung} {
		if !strings.Contains(page, want) {
			t.Errorf("the page does not say %q", want)
		}
	}
	if strings.Contains(page, notKnown) {
		t.Error("the page says that the age of 2.0 is not known")
	}
	// Nothing rests on 3.0, so its time is not read.
	out, _ = oneProbe(t, []string{"1.33", "1.34", "3.0"}, map[string]string{"1.34": oldRelease}, []string{"0 <1.34", "0 <=1.34"})
	if page := mavenReports(t, out)["report.html"]; !strings.Contains(page, "line is 3.0 (a major version)") || !strings.Contains(page, notKnown) {
		t.Error("the page does not say that the age of the later release is not known")
	}
}

// The times were read for the minimum of the run, so an enrich step with another one, or without, changes no
// target, and a comparison sees no other policy for the project.
func TestMavenMinimumAfterEnrich(t *testing.T) {
	parallel(t)
	run := func() string {
		out, _ := oneProbe(t, []string{"1.33", "2.0"}, map[string]string{"2.0": youngRelease}, []string{"0 <2.0"})
		return out
	}
	before, after := run(), run()
	want := snakeyaml(t, before)
	rows := func(other string) string {
		r := invoke(ownEnv(t, testEnv()), append(compareArgs(before, other), "--format", "jsonl")...)
		if r.code != 0 {
			t.Fatalf("exit %d: %s", r.code, r.stderr)
		}
		return r.stdout
	}
	for _, args := range [][]string{{"--offline"}, {"--offline", "--remediation-facts", "--min-release-age", "2h"}} {
		env := testEnv()
		env.packageTransport, env.advisoryTransport = failingTransport(t), failingTransport(t)
		expect(t, 0, env, append([]string{"enrich", "--out", after}, args...)...)
		if got := snakeyaml(t, after); !reflect.DeepEqual(got, want) || len(got.TooNew) != 1 {
			t.Errorf("%v: %+v", args, got)
		}
		again := replayed(t, 0, after)
		if got := snakeyaml(t, again); !reflect.DeepEqual(got, want) {
			t.Errorf("%v, replayed: %+v", args, got)
		}
		text := rows(after)
		if strings.Contains(text, "release_age_policy_changed") || len(args) == 1 && strings.Contains(text, "min_release_age_changed") {
			t.Errorf("%v: a changed minimum in\n%s", args, text)
		}
	}
	other, _ := oneProbe(t, []string{"1.33", "2.0"}, map[string]string{"2.0": youngRelease}, []string{"0 <2.0"}, "--min-release-age", "48h")
	if !strings.Contains(rows(other), "release_age_policy_changed") {
		t.Error("a run with another minimum is not told apart")
	}
}

// A project whose vulnerable packages were all repaired asked for no release, and has the minimum of its run all the same.
func TestMavenMinimumOfCleanProject(t *testing.T) {
	parallel(t)
	var scan map[string]any
	if err := json.Unmarshal(probeScan(t), &scan); err != nil {
		t.Fatal(err)
	}
	for _, row := range scan["results"].([]any)[0].(map[string]any)["packages"].([]any) {
		delete(row.(map[string]any), "vulnerabilities")
		delete(row.(map[string]any), "groups")
	}
	clean, err := json.Marshal(scan)
	if err != nil {
		t.Fatal(err)
	}
	run := func(raw []byte, exit int, minimum string) string {
		target, out := mavenTarget(t), filepath.Join(t.TempDir(), "out")
		mavenScanner(t, raw, exit)
		expect(t, 0, mavenCentral(t, nil), "run", "--target", target, "--out", out, "--min-release-age", minimum)
		if n := len(mavenProjectOf(t, findings(t, out)).Libraries); (n == 0) != (exit == 0) {
			t.Fatalf("%d vulnerable packages with exit %d", n, exit)
		}
		return out
	}
	for _, c := range []struct {
		before, after string
		changed       bool
	}{{"24h", "24h", false}, {"0", "0", false}, {"24h", "48h", true}, {"24h", "0", true}} {
		r := invoke(ownEnv(t, testEnv()), append(compareArgs(run(probeScan(t), 1, c.before), run(clean, 0, c.after)), "--format", "jsonl")...)
		if r.code != 0 {
			t.Fatalf("exit %d: %s", r.code, r.stderr)
		}
		if got := strings.Contains(r.stdout, "release_age_policy_changed"); got != c.changed {
			t.Errorf("%s and %s: a changed policy %v, want %v", c.before, c.after, got, c.changed)
		}
	}
	// A run of an earlier build with remediation facts saved a minimum and applied none to the releases that it lists.
	b := bundle{}
	b.Manifest.Run = &model.RunRecord{Options: &model.RunOptions{AdvisoryOptions: model.AdvisoryOptions{MinReleaseAge: "24h0m0s"}}}
	listed := inventory.Inventory{Releases: []inventory.Releases{{Name: "g:a", Versions: []string{"1"}}}}
	if got := b.inventoryAgeCondition(listed); got != "" {
		t.Errorf("releases without a time: %q", got)
	}
}

// A project that failed before its inventory was saved has the minimum of its run too, as an npm project that failed has its policy.
func TestMavenMinimumOfFailedProject(t *testing.T) {
	parallel(t)
	run := func(broken bool, minimum string) string {
		target, out, exit := mavenTarget(t), filepath.Join(t.TempDir(), "out"), 0
		mavenScanner(t, probeScan(t), 1)
		if broken {
			put(t, filepath.Join(target, "pom.xml"), []byte("not XML"))
			exit = 3
		}
		expect(t, exit, mavenCentral(t, nil), "run", "--target", target, "--out", out, "--min-release-age", minimum)
		if saved := runManifest(t, out).Projects[0].Inventory; (saved == nil) != broken {
			t.Fatalf("broken %v, inventory %v", broken, saved)
		}
		return out
	}
	failed, good := run(true, "24h"), run(false, "24h")
	for _, c := range []struct {
		name, before, after string
		changed             bool
	}{{"failed, then good", failed, good, false}, {"good, then failed", good, failed, false}, {"both failed, another minimum", failed, run(true, "48h"), true}, {"failed, then good with another", failed, run(false, "48h"), true}} {
		r := invoke(ownEnv(t, testEnv()), append(compareArgs(c.before, c.after), "--format", "jsonl")...)
		if r.code != 0 {
			t.Fatalf("%s: exit %d: %s", c.name, r.code, r.stderr)
		}
		if got := strings.Contains(r.stdout, "release_age_policy_changed"); got != c.changed {
			t.Errorf("%s: a changed policy %v, want %v", c.name, got, c.changed)
		}
	}
	// A project outside the requested ecosystems brings no minimum into the options of the run.
	for status, want := range map[string]string{"failed": "24h0m0s", "excluded": ""} {
		b := bundle{}
		b.Manifest.Projects = []projectRun{{Project: model.Project{Dir: ".", Ecosystem: model.EcosystemMaven, Status: status}}}
		b.recordOrigin("run", commonFlags{}, enrichmentFlags{minReleaseAge: 24 * time.Hour}, freshnessFlags{}, 0, nil, nil, testEnv())
		if got := b.Manifest.Run.Options.MinReleaseAge; got != want {
			t.Errorf("%s: recorded %q, want %q", status, got, want)
		}
	}
}

// A registry that does not answer for the page of a release, or asks to wait an hour, costs a run 30 seconds and one
// request. The clock is that of synctest, so the test waits for nothing.
func TestMavenFolderTimeout(t *testing.T) {
	names := []string{"g:a", "g:b", "g:c"}
	for _, kind := range []string{"no answer", "503"} {
		synctest.Test(t, func(t *testing.T) {
			asked := 0
			b := bundle{minReleaseAge: 24 * time.Hour, mavenRegistry: maven.NewHTTPRegistry("t", adviceTransport(func(r *http.Request) (*http.Response, error) {
				if !strings.HasSuffix(r.URL.Path, "/") {
					reply := listReply(*releaseListText("1", "2"))
					reply.Header.Set("Last-Modified", time.Now().UTC().Format(http.TimeFormat))
					return reply, nil
				}
				if asked++; kind == "503" {
					return &http.Response{StatusCode: http.StatusServiceUnavailable, Header: http.Header{"Retry-After": {"3600"}}, Body: http.NoBody}, nil
				}
				<-r.Context().Done()
				return nil, r.Context().Err()
			}))}
			b.Manifest.GeneratedAt = time.Now().UTC().Format(time.RFC3339Nano)
			packages, rows := inventory.Inventory{}, []string{}
			for _, name := range names {
				packages.Releases = append(packages.Releases, inventory.Releases{Name: name, Versions: []string{"1", "2"}})
				rows = append(rows, `{"package":{"name":"`+name+`","version":"1","ecosystem":"Maven"},"vulnerabilities":[{"id":"GHSA-2222-2222-2222","affected":[{"package":{"ecosystem":"Maven","name":"`+
					name+`"},"ranges":[{"type":"ECOSYSTEM","events":[{"introduced":"0"},{"fixed":"2"}]}]}]}]}`)
			}
			start := time.Now()
			b.readReleaseAges(t.Context(), &packages, []byte(`{"results":[{"source":{"type":"sbom"},"packages":[`+strings.Join(rows, ",")+`]}]}`))
			if took := time.Since(start); took != 30*time.Second || asked != 1 || !b.releaseTimesFailed {
				t.Errorf("%s: %v and %d requests, failed %v; want 30s and 1", kind, took, asked, b.releaseTimesFailed)
			}
		})
	}
}

// After the first read that fails, a run asks for no other release.
func TestMavenFailedTimeEndsTheQuestions(t *testing.T) {
	parallel(t)
	target, out := mavenTarget(t), filepath.Join(t.TempDir(), "out")
	mavenScanner(t, probeScan(t), 1)
	env, asked := publishTimes(t, mavenCentral(t, nil), map[string]string{"org.yaml:snakeyaml": youngRelease, "commons-io:commons-io": youngRelease})
	env.packageTransport = refuseFolders(asked, env.packageTransport)
	expect(t, 0, env, "run", "--target", target, "--out", out)
	fixes := fixesOf(mavenProjectOf(t, findings(t, out)))
	if len(*asked) != 1 || fixes["org.yaml:snakeyaml"].AgeReason == "" || fixes["commons-io:commons-io"].AgeReason == "" {
		t.Errorf("asked for %q: %+v", *asked, fixes)
	}
}

func refuseFolders(asked *[]string, inner http.RoundTripper) http.RoundTripper {
	return adviceTransport(func(r *http.Request) (*http.Response, error) {
		if strings.HasSuffix(r.URL.Path, "/") {
			*asked = append(*asked, r.URL.Path)
			return &http.Response{StatusCode: http.StatusForbidden, Body: http.NoBody}, nil
		}
		return inner.RoundTrip(r)
	})
}
