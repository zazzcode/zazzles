package cli

import (
	"bytes"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
)

func TestRecommendationReportParity(t *testing.T) {
	fakeTools(t)
	dir := t.TempDir()
	target, out := filepath.Join(dir, "fixture"), filepath.Join(dir, "out")
	write := func(name, body string) string {
		file := filepath.Join(target, name)
		put(t, file, []byte(body))
		return file
	}
	args := []string{"ingest", "--target", target, "--out", out, "--sources", "osv,nvd,kev,epss", "--remediation-facts"}
	add := func(flag, project, file string) { args = append(args, flag, project+"="+file) }
	manifest, lock := nodeRecommendationLock(true)
	write("node/package.json", manifest)
	write("node/package-lock.json", lock)
	// Give enrichment a controlled advisory identity; its transport returns an unavailable status.
	npmReport := strings.ReplaceAll(nodeRecommendationNative(false), `"title":"Fixture advisory"`, `"title":"Fixture advisory","url":"https://github.com/advisories/GHSA-xxxx-xxxx-xxxx"`)
	add("--npm-all", "node", write("node/npm.json", npmReport))
	add("--npm-prod", "node", write("node/npm.json", npmReport))
	manifest, _ = nodeRecommendationLock(false)
	write("pnpm/package.json", manifest)
	write("pnpm/pnpm-lock.yaml", pnpmRecommendationLock(true))
	add("--pnpm-all", "pnpm", write("pnpm/audit.json", nodeRecommendationNative(true)))
	add("--pnpm-prod", "pnpm", write("pnpm/audit.json", nodeRecommendationNative(true)))
	write("python/uv.lock", uvRecommendationLock)
	write("python/pyproject.toml", pythonManifest)
	add("--osv-python", "python::uv.lock", write("python/audit.json", pythonNativeFixture()))
	write("pins/requirements.txt", recommendationChild+"==1.0.0\n")
	add("--pip-all", "pins::requirements.txt", write("pins/audit.json",
		`{"dependencies":[{"name":"zazzles-fixture-child","version":"1.0.0","vulns":[{"id":"CVE-2026-11111","fix_versions":["1.1.0"]}]}],"fixes":[]}`))
	manifest, lock, all, prod := phpRecommendationFixture()
	write("php/composer.json", manifest)
	write("php/composer.lock", lock)
	add("--composer-all", "php", write("php/all.json", all))
	add("--composer-prod", "php", write("php/prod.json", prod))
	env := testEnv()
	env.publicPyPIDefaults = func(string) bool { return true }
	env.advisoryTransport = adviceTransport(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 403, Body: http.NoBody}, nil
	})
	calls := 0
	env.packageTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
		calls++
		switch req.URL.Host {
		case "registry.npmjs.org":
			return npmRecommendationResponse(req)
		case "repo.packagist.org":
			return packagistFixtureResponse(req)
		case "pypi.org":
			reply, _ := pypiFixtureResponse(req)
			body, _ := io.ReadAll(reply.Body)
			reply.Body.Close()
			return releaseReply(bytes.ReplaceAll(body, []byte("1.1.0"), []byte("1.2.0")))
		default:
			t.Fatalf("unexpected host %s", req.URL)
		}
		return nil, nil
	})
	// Rewrite the version-specific route along with the version advertised in the
	// project document so the two registries issue different exact releases.
	wrapped := env.packageTransport
	env.packageTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
		if req.URL.Host == "pypi.org" && strings.HasSuffix(req.URL.Path, "/1.2.0/json") {
			req = req.Clone(req.Context())
			req.URL.Path = strings.Replace(req.URL.Path, "/1.2.0/json", "/1.1.0/json", 1)
		}
		return wrapped.RoundTrip(req)
	})
	expect(t, 0, env, args...)
	verified := readRecommendationCompanion(t, out)
	if len(verified.Candidates) != 5 {
		t.Fatalf("missing recommendations for mixed inputs: %v", len(verified.Candidates))
	}
	var npmTarget, pyTarget string
	for _, entry := range verified.Candidates {
		if entry.Dir != "node" && entry.Dir != "python" {
			continue
		}
		for _, rec := range *entry.Recommendations {
			if rec.Controller.Name != recommendationParent {
				continue
			}
			for _, copy := range rec.Covered {
				if copy.Record.Name == recommendationChild {
					if entry.Dir == "node" {
						npmTarget = copy.Target
					} else {
						pyTarget = copy.Target
					}
				}
			}
		}
	}
	if npmTarget != "1.1.0" || pyTarget != "1.2.0" {
		t.Fatalf("mixed registry identity collision: npm %q PyPI %q", npmTarget, pyTarget)
	}
	for _, name := range []string{"report.html", "summary.md"} {
		rendered := get(t, filepath.Join(out, name))
		for _, needle := range []string{"parent-upgrade", "1.0.2", "child-refresh", "1.2.0", "2 covered", "2 require a named child resolution",
			"separate controller", "unresolved dependency", "npm audit", "pnpm audit", "osv-scanner", "pip-audit", "composer audit",
			"npm registry", "PyPI", "Packagist", "CISA KEV", "FIRST EPSS", "NVD", "OSV", "unavailable"} {
			if !bytes.Contains(bytes.ToLower(rendered), []byte(strings.ToLower(needle))) {
				t.Errorf("%s missing %q", name, needle)
			}
		}
		if name == "report.html" {
			if findings, guidance := bytes.Index(rendered, []byte("<h2>Scope and limits</h2>")), bytes.Index(rendered, []byte(`id="remediation-candidates"`)); findings < 0 || guidance < findings {
				t.Error("remediation guidance must follow the findings and scope")
			}
			for _, column := range []string{"Declaration and scope", "Action or blocker", "Copies to verify"} {
				if !bytes.Contains(rendered, []byte(`<th scope="col">`+column+`</th>`)) {
					t.Errorf("remediation table missing %q column", column)
				}
			}
			if !bytes.Contains(rendered, []byte(`<details id="candidate-edge-details">`)) || bytes.Contains(rendered, []byte(`href="#candidate-gap-`)) {
				t.Error("exact edge diagnostics must start collapsed without repeated gap links")
			}
			for _, project := range verified.Candidates {
				for _, gap := range *project.EdgeGaps {
					if count := bytes.Count(rendered, []byte(`id="candidate-gap-`+gap.ID+`"`)); count != 1 {
						t.Errorf("gap %s appears %d times in the HTML; want once", gap.ID, count)
					}
				}
			}
		} else if findings, guidance := bytes.Index(rendered, []byte("## Project status")), bytes.Index(rendered, []byte("## Remediation candidates")); findings < 0 || guidance < findings {
			t.Error("summary remediation guidance must follow the findings")
		}
	}
	captured := calls
	replay := filepath.Join(dir, "replayed")
	expect(t, 0, env, "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay)
	if calls != captured || !bytes.Equal(get(t, filepath.Join(out, companionName)), get(t, filepath.Join(replay, companionName))) {
		t.Fatal("mixed replay changed normalized evidence or used live registry")
	}
}
