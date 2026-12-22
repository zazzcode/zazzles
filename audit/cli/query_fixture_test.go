package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/report"
)

// The two-controller query fixture: zq-alpha (production) and zq-beta (development) share
// zq-shared and zq-common, and each has a private child. zq-alpha 1.1.0 clears zq-shared and
// zq-pa; zq-beta 2.0.0 is a major move that clears zq-shared together with zq-alpha 1.1.0, a
// joint recommendation; zq-pb and zq-common have no clearing release.
var queryPackages = map[string]map[string]map[string]string{
	"zq-alpha": {
		"1.0.0": {"zq-shared": "1.0.0", "zq-pa": "1.0.0", "zq-common": "1.0.0"},
		"1.1.0": {"zq-shared": "^1.1.0", "zq-pa": "^1.1.0", "zq-common": "1.0.0"},
	},
	"zq-beta": {
		"1.0.0": {"zq-shared": "1.0.0", "zq-pb": "1.0.0", "zq-common": "1.0.0"},
		"2.0.0": {"zq-shared": "^1.1.0", "zq-pb": "1.0.0", "zq-common": "1.0.0"},
	},
	"zq-shared": {"1.0.0": {}, "1.1.0": {}},
	"zq-pa":     {"1.0.0": {}, "1.1.0": {}},
	"zq-pb":     {"1.0.0": {}},
	"zq-common": {"1.0.0": {}},
	// zq-delta declares zq-dc by a range that admits its clearing release, so a refresh of
	// zq-dc is a refresh-set member that needs no other row.
	"zq-delta": {"1.0.0": {"zq-dc": "^1.0.0"}},
	"zq-dc":    {"1.0.0": {}, "1.1.0": {}},
}

// queryAdvisories are the fixture's vulnerable packages, severities and GitHub advisory IDs.
var queryAdvisories = []struct{ name, severity, ghsa string }{
	{"zq-shared", "critical", "GHSA-zq00-0000-0001"},
	{"zq-pa", "high", "GHSA-zq00-0000-0002"},
	{"zq-pb", "moderate", "GHSA-zq00-0000-0003"},
	{"zq-common", "low", "GHSA-zq00-0000-0004"},
	{"zq-dc", "moderate", "GHSA-zq00-0000-0005"},
}

func queryRegistry(req *http.Request) (*http.Response, error) {
	name := strings.TrimPrefix(req.URL.Path, "/")
	releases := map[string]any{}
	for version, deps := range queryPackages[name] {
		releases[version] = map[string]any{"name": name, "version": version, "dependencies": deps,
			"dist": map[string]string{"tarball": "https://registry.npmjs.org/" + name + "/-/" + name + "-" + version + ".tgz"}}
	}
	if len(releases) == 0 {
		return &http.Response{StatusCode: 404, Body: http.NoBody}, nil
	}
	data, _ := json.Marshal(map[string]any{"name": name, "versions": releases})
	return releaseReply(data)
}

// queryNative is npm audit output for the fixture; the production pass omits zq-pb.
func queryNative(prod bool) string {
	vulnerabilities := map[string]any{}
	counts := map[string]int{}
	for i, a := range queryAdvisories {
		if prod && a.name == "zq-pb" {
			continue
		}
		counts[a.severity]++
		vulnerabilities[a.name] = map[string]any{
			"name": a.name, "isDirect": false, "severity": a.severity, "range": "<1.1.0",
			"nodes": []string{"node_modules/" + a.name}, "fixAvailable": true,
			"via": []any{map[string]any{"source": 200 + i, "name": a.name, "title": "Fixture advisory " + a.name,
				"url": "https://github.com/advisories/" + a.ghsa, "severity": a.severity, "range": "<1.1.0"}},
		}
	}
	counts["total"] = len(vulnerabilities)
	data, _ := json.Marshal(map[string]any{"auditReportVersion": 2, "vulnerabilities": vulnerabilities, "metadata": map[string]any{"vulnerabilities": counts}})
	return string(data)
}

// queryTwoControllers audits the two-controller fixture with remediation facts, the usage
// scan and the evaluation trace, and returns the bundle directory.
func queryTwoControllers(t *testing.T) string {
	t.Helper()
	return queryTwoControllersWith(t, 0)
}

// queryTwoControllersWith audits the two-controller fixture with extra run arguments and
// expects the given exit code.
func queryTwoControllersWith(t *testing.T, code int, extra ...string) string {
	t.Helper()
	fakeTools(t, "npm")
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	manifest := `{"name":"zq-fixture","version":"1.0.0","dependencies":{"zq-alpha":"^1.0.0","zq-delta":"^1.0.0"},"devDependencies":{"zq-beta":"^1.0.0"}}`
	packages := map[string]any{
		"": map[string]any{"name": "zq-fixture", "version": "1.0.0", "dependencies": map[string]string{"zq-alpha": "^1.0.0", "zq-delta": "^1.0.0"},
			"devDependencies": map[string]string{"zq-beta": "^1.0.0"}},
	}
	for name, versions := range queryPackages {
		row := map[string]any{"version": "1.0.0", "resolved": "https://registry.npmjs.org/" + name + "/-/" + name + "-1.0.0.tgz"}
		if deps := versions["1.0.0"]; len(deps) > 0 {
			row["dependencies"] = deps
		}
		if name == "zq-beta" || name == "zq-pb" {
			row["dev"] = true
		}
		packages["node_modules/"+name] = row
	}
	lock, _ := json.Marshal(map[string]any{"name": "zq-fixture", "version": "1.0.0", "lockfileVersion": 3, "packages": packages})
	put(t, filepath.Join(target, "package.json"), []byte(manifest))
	put(t, filepath.Join(target, "package-lock.json"), lock)
	put(t, filepath.Join(target, "index.js"), []byte("const alpha = require('zq-alpha');\nconst beta = require('zq-beta');\nconst delta = require('zq-delta');\n"))
	put(t, filepath.Join(target, "all.json"), []byte(queryNative(false)))
	put(t, filepath.Join(target, "prod.json"), []byte(queryNative(true)))
	env := testEnv()
	env.advisoryTransport = adviceTransport(noAdvisoryLookup)
	env.packageTransport = adviceTransport(queryRegistry)
	out := filepath.Join(dir, "out")
	args := append([]string{"run", "--target", target, "--out", out, "--sources", "osv", "--remediation-facts", "--min-release-age=0",
		"--no-cache", "--evaluation-trace"}, extra...)
	expect(t, code, env, args...)
	return out
}

// queryWorkspace audits the pnpm workspace fixture, whose root and member both declare next,
// without remediation facts, and returns the bundle directory.
func queryWorkspace(t *testing.T) string {
	t.Helper()
	fakeTools(t, "npm", "pnpm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "pnpm/vuln-nextjs")
	out := filepath.Join(dir, "out")
	expect(t, 0, testEnv(), "run", "--target", target, "--out", out, "--no-cache")
	return out
}

// retouchFindings rewrites findings.json through the model, records its new digest and
// rebuilds evidence.json, as a bundle whose package metadata carries the change would have it.
func retouchFindings(t *testing.T, out string, change func(*model.Findings)) {
	t.Helper()
	f, err := report.ReadFindings(get(t, filepath.Join(out, "findings.json")))
	if err != nil {
		t.Fatal(err)
	}
	change(&f)
	data, err := report.EncodeFindings(f)
	if err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(out, "findings.json"), data)
	m := runManifest(t, out)
	if m.AdvisoryEvidence != nil {
		m.AdvisoryEvidence.SHA256 = digest(data)
	}
	if err := writeRunManifest(out, m); err != nil {
		t.Fatal(err)
	}
	// Such a bundle carries the evidence this build derives from the changed findings.
	if err := os.Remove(filepath.Join(out, evidenceName)); err != nil {
		t.Fatal(err)
	}
	if _, err := writeEvidence(out, out); err != nil {
		t.Fatal(err)
	}
}

// queryFixtureMetadata gives the fixture's advisories affected symbols from OSV and NVD, an
// EPSS score and a KEV listing, and puts control characters into one advisory's patched text.
func queryFixtureMetadata(f *model.Findings) {
	for i := range f.Projects {
		for j := range f.Projects[i].Libraries {
			l := &f.Projects[i].Libraries[j]
			for k := range l.Advisories {
				a := &l.Advisories[k]
				status := model.SourceStatus{OSV: "fetched", NVD: "fetched", KEV: "fetched", EPSS: "fetched"}
				switch l.Name {
				case "zq-shared":
					var osv, nvd []model.AffectedSymbol
					for n := 12; n >= 1; n-- {
						osv = append(osv, model.AffectedSymbol{Name: fmt.Sprintf("parse%02d", n), SourceField: "ecosystem_specific"})
					}
					nvd = append(nvd, model.AffectedSymbol{Name: "parse01", SourceField: "description"}, model.AffectedSymbol{Name: "merge", SourceField: "description"})
					a.Enrichment = &model.Enrichment{Aliases: []string{"CVE-2026-0001"}, Status: status,
						OSV:  &model.OSVDetail{ID: a.ID(), AffectedSymbols: osv},
						NVD:  []model.NVDDetail{{CVE: "CVE-2026-0001", URL: "https://nvd.nist.gov/vuln/detail/CVE-2026-0001", AnalysisStatus: "Analyzed", AffectedSymbols: nvd}},
						KEV:  []model.KEVEntry{{CVE: "CVE-2026-0001", Listed: true, CatalogVersion: "2026.11.29"}},
						EPSS: []model.EPSSScore{{CVE: "CVE-2026-0001", Score: 0.25}}}
				case "zq-pa":
					a.Enrichment = &model.Enrichment{Aliases: []string{}, Status: status,
						NVD: []model.NVDDetail{{CVE: "CVE-2026-0002", URL: "https://nvd.nist.gov/vuln/detail/CVE-2026-0002", AnalysisStatus: "Analyzed",
							AffectedSymbols: []model.AffectedSymbol{{Name: "render", SourceField: "description"}}}}}
				case "zq-common":
					a.Patched = "\x1b[31mnone\x07"
				}
			}
		}
	}
}

// copyBundle copies a bundle directory for a test that changes it.
func copyBundle(t *testing.T, from string) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "bundle")
	copyTree(t, from, out)
	return out
}

// queryRun runs one query in t's environment and returns its result.
func queryRun(t *testing.T, args ...string) cliResult {
	return invoke(ownEnv(t, testEnv()), append([]string{"query"}, args...)...)
}

// queryOK runs one query that must succeed.
func queryOK(t *testing.T, args ...string) string {
	t.Helper()
	r := queryRun(t, args...)
	if r.code != 0 || r.stderr != "" {
		t.Fatalf("audit query %v: exit %d\nstdout: %s\nstderr: %s", args, r.code, r.stdout, r.stderr)
	}
	return r.stdout
}

// jsonLines decodes JSON Lines output.
func jsonLines(t *testing.T, output string) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, line := range strings.Split(strings.TrimSuffix(output, "\n"), "\n") {
		if line == "" {
			continue
		}
		var v map[string]any
		decoder := json.NewDecoder(bytes.NewReader([]byte(line)))
		decoder.UseNumber()
		if err := decoder.Decode(&v); err != nil {
			t.Fatalf("not a JSON line: %s", line)
		}
		out = append(out, v)
	}
	return out
}

func fileExists(name string) bool {
	_, err := os.Stat(name)
	return err == nil
}

// queryTwoInstalls audits a project where zq-dup is reached through two installs of zq-mid:
// the declared zq-mid 1.0.0 and zq-gamma's nested zq-mid 2.0.0. zq-mid 1.1.0 clears zq-dup
// at the first install, and zq-gamma's exact selector excludes it at the second.
func queryTwoInstalls(t *testing.T) string {
	t.Helper()
	fakeTools(t, "npm")
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	registry := map[string]map[string]map[string]string{
		"zq-mid":   {"1.0.0": {"zq-dup": "1.0.0"}, "1.1.0": {"zq-dup": "^1.1.0"}, "2.0.0": {"zq-dup": "1.0.0"}},
		"zq-gamma": {"1.0.0": {"zq-mid": "2.0.0"}},
		"zq-dup":   {"1.0.0": {}, "1.1.0": {}},
	}
	row := func(name, version string, deps map[string]string) map[string]any {
		r := map[string]any{"version": version, "resolved": "https://registry.npmjs.org/" + name + "/-/" + name + "-" + version + ".tgz"}
		if len(deps) > 0 {
			r["dependencies"] = deps
		}
		return r
	}
	roots := map[string]string{"zq-mid": "^1.0.0", "zq-gamma": "^1.0.0"}
	packages := map[string]any{
		"":                      map[string]any{"name": "zq-installs", "version": "1.0.0", "dependencies": roots},
		"node_modules/zq-mid":   row("zq-mid", "1.0.0", registry["zq-mid"]["1.0.0"]),
		"node_modules/zq-gamma": row("zq-gamma", "1.0.0", registry["zq-gamma"]["1.0.0"]),
		"node_modules/zq-gamma/node_modules/zq-mid": row("zq-mid", "2.0.0", registry["zq-mid"]["2.0.0"]),
		"node_modules/zq-dup":                       row("zq-dup", "1.0.0", nil),
	}
	manifest, _ := json.Marshal(map[string]any{"name": "zq-installs", "version": "1.0.0", "dependencies": roots})
	lock, _ := json.Marshal(map[string]any{"name": "zq-installs", "version": "1.0.0", "lockfileVersion": 3, "packages": packages})
	native, _ := json.Marshal(map[string]any{"auditReportVersion": 2, "metadata": map[string]any{"vulnerabilities": map[string]int{"high": 1, "total": 1}},
		"vulnerabilities": map[string]any{"zq-dup": map[string]any{"name": "zq-dup", "isDirect": false, "severity": "high", "range": "<1.1.0",
			"nodes": []string{"node_modules/zq-dup"}, "fixAvailable": true,
			"via": []any{map[string]any{"source": 300, "name": "zq-dup", "title": "Fixture advisory zq-dup",
				"url": "https://github.com/advisories/GHSA-zq00-0000-0005", "severity": "high", "range": "<1.1.0"}}}}})
	put(t, filepath.Join(target, "package.json"), manifest)
	put(t, filepath.Join(target, "package-lock.json"), lock)
	put(t, filepath.Join(target, "index.js"), []byte("require('zq-mid');\nrequire('zq-gamma');\n"))
	put(t, filepath.Join(target, "all.json"), native)
	put(t, filepath.Join(target, "prod.json"), native)
	env := testEnv()
	env.advisoryTransport = adviceTransport(noAdvisoryLookup)
	env.packageTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
		name := strings.TrimPrefix(req.URL.Path, "/")
		releases := map[string]any{}
		for version, deps := range registry[name] {
			releases[version] = map[string]any{"name": name, "version": version, "dependencies": deps,
				"dist": map[string]string{"tarball": "https://registry.npmjs.org/" + name + "/-/" + name + "-" + version + ".tgz"}}
		}
		if len(releases) == 0 {
			return &http.Response{StatusCode: 404, Body: http.NoBody}, nil
		}
		data, _ := json.Marshal(map[string]any{"name": name, "versions": releases})
		return releaseReply(data)
	})
	out := filepath.Join(dir, "out")
	expect(t, 0, env, "run", "--target", target, "--out", out, "--sources", "osv", "--remediation-facts", "--min-release-age=0",
		"--no-cache", "--evaluation-trace")
	return out
}
