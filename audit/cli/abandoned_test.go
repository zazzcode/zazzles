package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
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
		_, got := ingest(t, "all", answers, "--remediation-facts")
		if l := got["fixture/testkit"]; l.Abandoned == nil || !l.Abandoned.NotInLock || l.Scope != "dev" || !l.Direct || len(got) != 2 {
			t.Errorf("packages that only Packagist marks: %+v", got)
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
}
