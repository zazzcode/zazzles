package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/schema"
)

// TestAbandonedOnPackagist: composer.lock's mark is as old as the entry, so remediation facts read
// Packagist's. The report says who marks the package, and a replay gives the same findings.
func TestAbandonedOnPackagist(t *testing.T) {
	parallel(t)
	fakeTools(t)
	dir := t.TempDir()
	manifest, lock, all, prod := phpRecommendationFixture()
	// The lock marks the framework and the test kit; it does not mark the cache.
	marked := `"abandoned":{"fixture/framework":"fixture/old-advice","fixture/testkit":null}`
	files := map[string]string{"composer.json": manifest, "composer.lock": lock,
		"all.json": strings.Replace(all, `"abandoned":[]`, marked, 1), "prod.json": strings.Replace(prod, `"abandoned":[]`, `"abandoned":{"fixture/framework":"fixture/old-advice"}`, 1)}
	for name, text := range files {
		put(t, filepath.Join(dir, "target", name), []byte(text))
	}
	ingest := func(t *testing.T, scope string, packagist adviceTransport, more ...string) (string, map[string]model.Library) {
		env := testEnv()
		env.advisoryTransport = adviceTransport(noAdvisoryLookup)
		env.packageTransport = packagist
		out := filepath.Join(t.TempDir(), "out")
		target := filepath.Join(dir, "target")
		args := append([]string{"ingest", "--target", target, "--out", out, "--sources", "osv", "--scope", scope,
			"--composer-prod", filepath.Join(target, "prod.json")}, more...)
		if scope == "all" {
			args = append(args, "--composer-all", filepath.Join(target, "all.json"))
		}
		expect(t, 0, env, args...)
		got := map[string]model.Library{}
		for _, l := range findings(t, out).Projects[0].Libraries {
			got[l.Name] = l
		}
		return out, got
	}
	answers := adviceTransport(func(req *http.Request) (*http.Response, error) {
		reply, err := packagistFixtureResponse(req)
		if err != nil || !strings.HasSuffix(req.URL.Path, "/cache.json") && !strings.HasSuffix(req.URL.Path, "/testkit.json") {
			return reply, err
		}
		var body bytes.Buffer
		body.ReadFrom(reply.Body)
		text := body.String()
		if strings.HasSuffix(req.URL.Path, "/cache.json") {
			text = strings.Replace(text, `"version":`, `"abandoned":"fixture/new-cache","version":`, 1)
		} else {
			text = strings.Replace(text, `"version":`, `"abandoned":true,"version":`, 1)
		}
		return releaseReply([]byte(text))
	})
	t.Run("read", func(t *testing.T) {
		out, got := ingest(t, "all", answers, "--remediation-facts")
		for name, want := range map[string]model.Abandoned{
			"fixture/framework": {Replacement: "fixture/old-advice", Packagist: "not_abandoned"},
			"fixture/cache":     {Replacement: "fixture/new-cache", Packagist: "abandoned", NotInLock: true},
			"fixture/testkit":   {Packagist: "abandoned"},
		} {
			if a := got[name].Abandoned; a == nil || *a != want {
				t.Errorf("%s: %+v, want %+v", name, a, want)
			}
		}
		if mode, err := schema.ValidateBundle(out, recommendationEvaluator); err != nil || mode != schema.Current {
			t.Errorf("bundle does not validate: %s %v", mode, err)
		}
		html := string(get(t, filepath.Join(out, "report.html")))
		for _, text := range []string{"Abandoned on Packagist. composer.lock does not say so", "No longer abandoned on Packagist"} {
			if !strings.Contains(html, text) {
				t.Errorf("report.html lacks %q", text)
			}
		}
		again := filepath.Join(t.TempDir(), "again")
		expect(t, 0, replayEnv(t, testEnv().Now()), "ingest", "--raw", filepath.Join(out, "raw"), "--out", again)
		first, _ := json.Marshal(findings(t, out).Projects[0].Libraries)
		second, _ := json.Marshal(findings(t, again).Projects[0].Libraries)
		if !bytes.Equal(first, second) {
			t.Errorf("replay changed the packages:\n%s\n%s", first, second)
		}
	})
	t.Run("production scope", func(t *testing.T) {
		if _, got := ingest(t, "prod", answers, "--remediation-facts"); got["fixture/testkit"].Name != "" || got["fixture/cache"].Abandoned == nil {
			t.Errorf("packages of a production run: %+v", got)
		}
	})
	t.Run("a package without an advisory", func(t *testing.T) {
		all, prod := files["all.json"], files["prod.json"]
		defer func() {
			put(t, filepath.Join(dir, "target", "all.json"), []byte(all))
			put(t, filepath.Join(dir, "target", "prod.json"), []byte(prod))
		}()
		put(t, filepath.Join(dir, "target", "all.json"), []byte(composerClean))
		put(t, filepath.Join(dir, "target", "prod.json"), []byte(composerClean))
		out, got := ingest(t, "all", answers, "--remediation-facts")
		if l := got["fixture/testkit"]; l.Abandoned == nil || !l.Abandoned.NotInLock || l.Scope != "dev" || !l.Direct || len(got) != 2 {
			t.Errorf("packages that only Packagist marks: %+v", got)
		}
		// The saved record is not read as a result of the audit tool when the bundle is derived again.
		again := filepath.Join(t.TempDir(), "again")
		expect(t, 0, replayEnv(t, testEnv().Now()), "ingest", "--raw", filepath.Join(out, "raw"), "--out", again)
		for _, name := range []string{"findings.json", "remediation.json"} {
			if !bytes.Equal(get(t, filepath.Join(out, name)), get(t, filepath.Join(again, name))) {
				t.Errorf("replay changed %s", name)
			}
		}
	})
	t.Run("a failed project", func(t *testing.T) {
		target := filepath.Join(dir, "target")
		bad := filepath.Join(target, "bad.json")
		put(t, bad, []byte("[]"))
		env := testEnv()
		env.advisoryTransport, env.packageTransport = adviceTransport(noAdvisoryLookup), answers
		out, again := filepath.Join(t.TempDir(), "out"), filepath.Join(t.TempDir(), "again")
		expect(t, 3, env, "ingest", "--target", target, "--out", out, "--sources", "osv", "--remediation-facts",
			"--composer-all", bad, "--composer-prod", bad)
		// Its only records are marks of Packagist, so the overview shows no counts.
		html := string(get(t, filepath.Join(out, "report.html")))
		if !strings.Contains(html, "<td>failed</td><td>—</td><td>—</td>") || !strings.Contains(html, "Abandoned on Packagist") {
			t.Error("the report gives counts for a project that was not audited, or the mark is missing")
		}
		expect(t, 3, replayEnv(t, testEnv().Now()), "ingest", "--raw", filepath.Join(out, "raw"), "--out", again)
		if !bytes.Equal(get(t, filepath.Join(out, "findings.json")), get(t, filepath.Join(again, "findings.json"))) {
			t.Error("replay changed findings.json")
		}
	})
	t.Run("not read", func(t *testing.T) {
		out, got := ingest(t, "all", func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 503, Body: http.NoBody}, nil
		}, "--remediation-facts")
		if a := got["fixture/testkit"].Abandoned; a == nil || *a != (model.Abandoned{Packagist: "unknown"}) || got["fixture/cache"].Abandoned != nil {
			t.Errorf("a failed lookup changed the marks: %+v", got)
		}
		if !strings.Contains(string(get(t, filepath.Join(out, "report.html"))), "Abandoned in composer.lock. The current status on Packagist is unknown") {
			t.Error("the report does not say that the mark comes from the lock file")
		}
		if limits := findings(t, out).Limits; !slices.Contains(limits, "current abandonment on Packagist, .: it is unknown for 3 of 3 packages; composer.lock can be older") {
			t.Errorf("no limit names the packages without an answer: %q", limits)
		}
	})
	t.Run("enrich", func(t *testing.T) {
		// The second answers no longer mark the cache; the framework's lookup fails.
		later := adviceTransport(func(req *http.Request) (*http.Response, error) {
			if strings.HasSuffix(req.URL.Path, "/framework.json") {
				return &http.Response{StatusCode: 503, Body: http.NoBody}, nil
			}
			return packagistFixtureResponse(req)
		})
		out, _ := ingest(t, "all", answers, "--remediation-facts")
		enrich := func(more ...string) map[string]model.Library {
			env := testEnv()
			env.advisoryTransport = adviceTransport(noAdvisoryLookup)
			env.packageTransport = later
			expect(t, 0, env, append([]string{"enrich", "--out", out, "--sources", "osv", "--no-cache"}, more...)...)
			got := map[string]model.Library{}
			for _, l := range findings(t, out).Projects[0].Libraries {
				got[l.Name] = l
			}
			return got
		}
		got := enrich("--remediation-facts")
		if a := got["fixture/cache"].Abandoned; a != nil {
			t.Errorf("cache keeps an old answer: %+v", a)
		}
		if a := got["fixture/framework"].Abandoned; a == nil || *a != (model.Abandoned{Replacement: "fixture/old-advice", Packagist: "unknown"}) {
			t.Errorf("framework: %+v", a)
		}
		if a := got["fixture/testkit"].Abandoned; a == nil || *a != (model.Abandoned{Packagist: "not_abandoned"}) {
			t.Errorf("testkit: %+v", a)
		}
		// Without remediation facts the bundle holds no answers, so the findings show none.
		if a := enrich()["fixture/testkit"].Abandoned; a == nil || *a != (model.Abandoned{}) {
			t.Errorf("testkit without remediation facts: %+v", a)
		}
		if limits := findings(t, out).Limits; slices.ContainsFunc(limits, func(l string) bool { return strings.HasPrefix(l, publisherStatusLimit) }) {
			t.Errorf("a limit of the earlier answers stays: %q", limits)
		}
	})
	t.Run("offline run", func(t *testing.T) {
		out, got := ingest(t, "all", func(req *http.Request) (*http.Response, error) {
			t.Errorf("request in an offline run: %s", req.URL)
			return nil, errors.New("offline")
		}, "--remediation-facts", "--offline", "--no-cache")
		if a := got["fixture/testkit"].Abandoned; a == nil || a.Packagist != "unknown" {
			t.Errorf("testkit: %+v", a)
		}
		// Findings without enrichment have no saved digest; compare derives them again.
		if err := checkReplayedFindings(filepath.Join(out, "raw"), findings(t, out)); err != nil {
			t.Errorf("compare refuses the bundle: %v", err)
		}
		// Another build can have saved other text; the refusal says what helps.
		other := findings(t, out)
		other.Projects[0].Libraries[0].Version = "0.0.1"
		var refused *queryError
		if err := checkReplayedFindings(filepath.Join(out, "raw"), other); !errors.As(err, &refused) || !strings.Contains(fmt.Sprint(refused.object), otherBuildHelp) {
			t.Errorf("compare does not say what helps: %v", err)
		}
	})
	t.Run("with a publisher's advisory", func(t *testing.T) {
		// Only its publisher lists an advisory for phpunit. Packagist marks both packages.
		p := recordedPublishers(t)
		p.releases = map[string][]string{"phpunit/phpunit": {"9.6.32", "9.6.33"}, "fixture/cache": {"9.6.32"}}
		env := p.env()
		env.packageTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
			reply, err := p.RoundTrip(req)
			if err != nil || !strings.HasPrefix(req.URL.Path, "/p2/") {
				return reply, err
			}
			var body bytes.Buffer
			body.ReadFrom(reply.Body)
			return releaseReply(bytes.ReplaceAll(body.Bytes(), []byte(`"version":`), []byte(`"abandoned":true,"version":`)))
		})
		for _, inLock := range []bool{false, true} {
			target := filepath.Join(t.TempDir(), "target")
			composerProject(t, target, "phpunit/phpunit", "9.6.32", "sebastianbergmann/phpunit")
			lock := string(get(t, filepath.Join(target, "composer.lock")))
			_, entry, _ := strings.Cut(lock, `"packages":[`)
			entry, _, _ = strings.Cut(entry, `],"packages-dev"`)
			cache := strings.NewReplacer("sebastianbergmann/phpunit", "fixture/cache", "phpunit/phpunit", "fixture/cache").Replace(entry)
			put(t, filepath.Join(target, "composer.lock"), []byte(strings.Replace(lock, entry, cache+","+entry, 1)))
			if inLock {
				put(t, filepath.Join(target, "audit.json"), []byte(`{"advisories":[],"abandoned":{"phpunit/phpunit":null}}`))
			}
			out, run := ingestPublishers(t, env, target, [][2]string{{"composer", "."}}, "--remediation-facts", "--min-release-age=0", "--fail-on", "high")
			f := bundleFindings(t, out)
			tested, other := oneRecord(t, f.Projects[0], "phpunit/phpunit", "9.6.32"), oneRecord(t, f.Projects[0], "fixture/cache", "9.6.32")
			if len(tested.Advisories) != 1 || tested.Fix.Target != "9.6.33" || tested.Abandoned == nil || tested.Abandoned.NotInLock == inLock ||
				len(other.Advisories) != 0 || other.Abandoned == nil || !other.Abandoned.NotInLock {
				t.Errorf("records: %+v", f.Projects[0].Libraries)
			}
			// The mark changes no total, exit code or last line.
			if run.code != 1 || f.Projects[0].Counts.Libraries != 2 || f.Totals.Records != 1 || f.Totals.Advisories.Total() != 1 ||
				!strings.Contains(run.stdout, "1 advisory found in 1 package version: 1 high.") {
				t.Errorf("exit %d, counts %+v, totals %+v\n%s", run.code, f.Projects[0].Counts, *f.Totals, run.stdout)
			}
			again := filepath.Join(t.TempDir(), "again")
			expect(t, 1, replayEnv(t, testEnv().Now()), "ingest", "--raw", filepath.Join(out, "raw"), "--out", again)
			for _, name := range []string{"findings.json", companionName, evidenceName, digestName} {
				if !bytes.Equal(get(t, filepath.Join(out, name)), get(t, filepath.Join(again, name))) {
					t.Errorf("replay changed %s", name)
				}
			}
			if got := invoke(testEnv(), compareArgs(out, again)...); got.code != 0 {
				t.Errorf("compare: exit %d %s", got.code, got.stdout)
			}
			expect(t, 1, replayEnv(t, testEnv().Now()), "report", "--out", again)
			expect(t, 1, env, "enrich", "--out", again, "--sources", "osv", "--remediation-facts", "--min-release-age=0")
			first, _ := json.Marshal(f.Projects)
			second, _ := json.Marshal(bundleFindings(t, again).Projects)
			if !bytes.Equal(first, second) {
				t.Errorf("enrich changed the projects:\n%s\n%s", first, second)
			}
		}
	})
	t.Run("one request per package", func(t *testing.T) {
		var mu sync.Mutex
		requests := map[string]int{}
		ingest(t, "all", func(req *http.Request) (*http.Response, error) {
			mu.Lock()
			requests[req.URL.Path]++
			mu.Unlock()
			return answers(req)
		}, "--remediation-facts", "--no-cache")
		if want := map[string]int{"/p2/fixture/cache.json": 1, "/p2/fixture/framework.json": 1, "/p2/fixture/testkit.json": 1}; !maps.Equal(requests, want) {
			t.Errorf("requests %v, want %v", requests, want)
		}
	})
	t.Run("two projects and a private package", func(t *testing.T) {
		target, out := t.TempDir(), filepath.Join(t.TempDir(), "out")
		// The cache comes from a private host here, so Packagist never hears its name.
		private := strings.Replace(lock, "api.github.com/repos/fixture/cache", "git.example.test/repos/fixture/cache", 1)
		if private == lock {
			t.Fatal("the fixture has no public cache package")
		}
		args := []string{"ingest", "--target", target, "--out", out, "--sources", "osv", "--remediation-facts", "--no-cache"}
		for _, name := range []string{"one", "two"} {
			put(t, filepath.Join(target, name, "composer.json"), []byte(manifest))
			put(t, filepath.Join(target, name, "composer.lock"), []byte(private))
			put(t, filepath.Join(target, name+"-all.json"), []byte(files["all.json"]))
			put(t, filepath.Join(target, name+"-prod.json"), []byte(files["prod.json"]))
			args = append(args, "--composer-all", name+"="+filepath.Join(target, name+"-all.json"), "--composer-prod", name+"="+filepath.Join(target, name+"-prod.json"))
		}
		var mu sync.Mutex
		requests := map[string]int{}
		env := testEnv()
		env.advisoryTransport = adviceTransport(noAdvisoryLookup)
		env.packageTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
			mu.Lock()
			requests[req.URL.Path]++
			mu.Unlock()
			return answers(req)
		})
		expect(t, 0, env, args...)
		if want := map[string]int{"/p2/fixture/framework.json": 1, "/p2/fixture/testkit.json": 1}; !maps.Equal(requests, want) {
			t.Errorf("requests %v, want %v", requests, want)
		}
		for _, p := range findings(t, out).Projects {
			for _, l := range p.Libraries {
				if public := l.Name != "fixture/cache"; public != (l.Abandoned != nil && l.Abandoned.Packagist != "") {
					t.Errorf("%s %s: %+v", p.Dir, l.Name, l.Abandoned)
				}
			}
		}
	})
}
