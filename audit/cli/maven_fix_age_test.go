package cli

import (
	"net/http"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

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
		releaseList("org.yaml:snakeyaml"):                    releaseListText("1.33", "2.0", "2.1"),
		releaseList("commons-io:commons-io"):                 releaseListText("2.11.0", "2.14.0"),
		releaseList("commons-fileupload:commons-fileupload"): releaseListText("1.4", "1.5", "1.6.0"),
		releaseList("com.mysql:mysql-connector-j"):           releaseListText("8.0.33", "8.2.0"),
		releaseList("com.google.protobuf:protobuf-java"):     releaseListText("3.21.9", "3.25.5"),
	}), map[string]string{
		"org.yaml:snakeyaml": youngRelease, "org.yaml:snakeyaml 2.0": youngRelease, "org.yaml:snakeyaml 2.1": oldRelease,
		"commons-io:commons-io": youngRelease, "commons-io:commons-io 2.14.0": youngRelease,
		"commons-fileupload:commons-fileupload": youngRelease, "commons-fileupload:commons-fileupload 1.6.0": youngRelease, "commons-fileupload:commons-fileupload 1.5": oldRelease,
		"com.mysql:mysql-connector-j": youngRelease, "com.mysql:mysql-connector-j 8.2.0": notHeld,
		"com.google.protobuf:protobuf-java": youngRelease, "com.google.protobuf:protobuf-java 3.25.5": refused,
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
	young := func(version, change string, clears ...string) *model.TooNew {
		return &model.TooNew{Target: version, Change: change, Published: youngRelease, InstallableAt: youngUntil, Clears: clears}
	}
	const unknown = model.ReleaseAgeUnknown
	fixes := fixesOf(p)
	for name, want := range map[string]model.Fix{
		"org.yaml:snakeyaml":                    {Target: "2.1", TooNew: young("2.0", "major", "CVE-2022-1471")},
		"commons-io:commons-io":                 {TooNew: young("2.14.0", "minor", "CVE-2024-47554"), Unresolved: []string{"CVE-2024-47554"}},
		"commons-fileupload:commons-fileupload": {Target: "1.5", TooNew: young("1.6.0", "minor", "CVE-2023-24998", "CVE-2025-48976"), Unresolved: []string{"CVE-2025-48976"}},
		"com.mysql:mysql-connector-j":           {Target: "8.2.0", AgeReason: unknown},
		"com.google.protobuf:protobuf-java":     {Target: "3.25.5", AgeReason: unknown},
	} {
		got := fixes[name]
		if got.TooNew != nil {
			slices.Sort(got.TooNew.Clears)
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
	if want := "1 vulnerable package has no fix target: the release that clears its advisories is younger than the minimum release age"; !slices.Contains(limits, want) || targetCounts(limits) != len(p.Libraries) {
		t.Errorf("limits %q", limits)
	}
	if _, err := schema.ValidateBundle(out, recommendationEvaluator); err != nil {
		t.Error(err)
	}
	reports := mavenReports(t, out)
	for name, text := range reports {
		for _, want := range []string{
			"Fixes too new to install",
			"commons-io:commons-io 2.14.0 was published " + youngRelease + " and can be installed from " + youngUntil + " (clears 1 of 1 advisory; no older release is a fix target)",
			"org.yaml:snakeyaml 2.0 was published " + youngRelease + " and can be installed from " + youngUntil + " (clears 1 of 1 advisory; the fix target 2.1 clears the same)",
			"(clears 2 of 2 advisories; of these, the fix target 1.5 leaves open CVE-2025-48976)",
			"Fix targets of unknown age", "com.google.protobuf:protobuf-java 3.25.5; com.mysql:mysql-connector-j 8.2.0.",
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
		"Too new to install: 2.14.0 was published " + youngRelease + " and can be installed from " + youngUntil + ". It clears 1 of 1 advisory; no older release is a fix target.": 2,
		"Too new to install: 2.0 was published ": 1,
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
		if a, b := ageLines(get(t, filepath.Join(out, name))), ageLines(get(t, filepath.Join(later, name))); len(a) != 2 || !slices.Equal(a, b) {
			t.Errorf("%s: %q and %q", name, a, b)
		}
	}
}

func ageLines(text []byte) []string {
	return slices.DeleteFunc(strings.Split(string(text), "\n"), func(line string) bool {
		return !strings.Contains(line, "Fixes too new") && !strings.Contains(line, "unknown age")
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
		{"0", "0s", "2.0", false},
		{"1h", "1h0m0s", "2.0", false}, // published ten hours before the run
		{"200h", "200h0m0s", "", true}, // 2.1 is four days old
	} {
		out, asked := youngProbe(t, "--min-release-age", c.flag)
		f := findings(t, out)
		if got := f.Run.Options.MinReleaseAge; got != c.saved || !slices.Contains(f.Run.Args, "--min-release-age="+c.saved) {
			t.Errorf("%s: saved %q, %q", c.flag, got, f.Run.Args)
		}
		if got := fixesOf(mavenProjectOf(t, f))["org.yaml:snakeyaml"].Target; got != c.target || (len(asked) > 0) != c.asked {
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
	if fix.Target != "2.15.0" || fix.TooNew == nil || fix.TooNew.Target != "2.14.0" {
		t.Errorf("%+v", fix)
	}
	sameRun(t, out, replayed(t, 0, out))
}
