package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/publisher"
	"github.com/zazzcode/zazzles/audit/internal/report"
	"github.com/zazzcode/zazzles/audit/internal/schema"
)

// recordedPublishers answers with the recorded advisories and an OSV that knows none of them.
func recordedPublishers(t *testing.T) *publishers {
	return &publishers{advisories: map[string][]byte{
		"npm/undici": get(t, "../testdata/publisher/undici.json"), "npm/marked": get(t, "../testdata/publisher/marked.json"),
		"pypi/urllib3": get(t, "../testdata/publisher/urllib3.json"), "egulias/EmailValidator": get(t, "../testdata/publisher/email-validator.json"),
		"sebastianbergmann/phpunit": get(t, "../testdata/publisher/phpunit.json"),
	}}
}

// npmProject writes an npm project that needs name@version, and holder with a nested copy of it.
func npmProject(t *testing.T, dir, name, version, nested string) {
	t.Helper()
	entry := func(name, version string) map[string]any {
		return map[string]any{"version": version, "resolved": "https://registry.npmjs.org/" + name + "/-/" + name + "-" + version + ".tgz"}
	}
	root := map[string]any{"name": "app", "version": "1.0.0", "dependencies": map[string]string{name: "*"}}
	packages := map[string]any{"node_modules/" + name: entry(name, version)}
	if nested != "" {
		root["dependencies"].(map[string]string)["holder"] = "1.0.0"
		holder := entry("holder", "1.0.0")
		holder["dependencies"] = map[string]string{name: nested}
		packages["node_modules/holder"], packages["node_modules/holder/node_modules/"+name] = holder, entry(name, nested)
	}
	manifest, _ := json.Marshal(root)
	packages[""] = root
	lock, _ := json.Marshal(map[string]any{"name": "app", "version": "1.0.0", "lockfileVersion": 3, "packages": packages})
	put(t, filepath.Join(dir, "package.json"), manifest)
	put(t, filepath.Join(dir, "package-lock.json"), lock)
	put(t, filepath.Join(dir, "audit.json"), []byte(npmReport()))
}

// npmReport is npm audit output; each row names a package, its advisory, range and severity.
func npmReport(rows ...[4]string) string {
	vulnerabilities, counts := map[string]any{}, map[string]int{"total": len(rows)}
	for i, r := range rows {
		counts[r[3]]++
		vulnerabilities[r[0]] = map[string]any{"name": r[0], "isDirect": true, "severity": r[3], "range": r[2],
			"nodes": []string{"node_modules/" + r[0]}, "fixAvailable": true, "via": []any{map[string]any{"source": 900 + i, "name": r[0],
				"title": "t", "url": "https://github.com/advisories/" + r[1], "severity": r[3], "range": r[2]}}}
	}
	data, _ := json.Marshal(map[string]any{"auditReportVersion": 2, "vulnerabilities": vulnerabilities, "metadata": map[string]any{"vulnerabilities": counts}})
	return string(data)
}

func uvProject(t *testing.T, dir, name, version string) {
	t.Helper()
	put(t, filepath.Join(dir, "pyproject.toml"), []byte("[project]\nname = 'app'\nversion = '0.1.0'\ndependencies = ['"+name+"']\n"))
	put(t, filepath.Join(dir, "uv.lock"), fmt.Appendf(nil, "version = 1\nrequires-python = \">=3.10\"\n\n[[package]]\nname = \"app\"\nversion = \"0.1.0\"\n"+
		"source = { virtual = \".\" }\ndependencies = [{ name = %q }]\n\n[[package]]\nname = %q\nversion = %q\nsource = { registry = \"https://pypi.org/simple\" }\n", name, name, version))
	put(t, filepath.Join(dir, "audit.json"), []byte(`{"results":[]}`))
}

func composerProject(t *testing.T, dir, name, version, repository string) {
	t.Helper()
	commit := strings.Repeat("a", 40)
	put(t, filepath.Join(dir, "composer.json"), fmt.Appendf(nil, `{"name":"app/app","require":{%q:"*"}}`, name))
	put(t, filepath.Join(dir, "composer.lock"), fmt.Appendf(nil, `{"content-hash":"0123456789abcdef0123456789abcdef","packages":[{"name":%q,"version":%q,`+
		`"source":{"type":"git","url":"https://github.com/%s.git","reference":%q},"dist":{"type":"zip","url":"https://api.github.com/repos/%s/zipball/%s","reference":%q},`+
		`"notification-url":"https://packagist.org/downloads/","type":"library"}],"packages-dev":[],"platform":{},"platform-dev":{}}`, name, version, repository, commit, repository, commit, commit))
	put(t, filepath.Join(dir, "audit.json"), []byte(`{"advisories":[],"abandoned":[]}`))
}

// ingestPublishers ingests the projects under target with the publishers' advisories. Each input
// is an ecosystem and a directory.
func ingestPublishers(t *testing.T, env Env, target string, inputs [][2]string, extra ...string) (string, cliResult) {
	t.Helper()
	out := filepath.Join(t.TempDir(), "out")
	args := []string{"ingest", "--target", target, "--out", out, "--sources", "osv", "--publisher-advisories"}
	for _, in := range inputs {
		value := in[1] + "=" + filepath.Join(target, in[1], "audit.json")
		switch in[0] {
		case "npm":
			args = append(args, "--npm-all", value, "--npm-prod", value)
		case "composer":
			args = append(args, "--composer-all", value, "--composer-prod", value)
		case "python":
			args = append(args, "--osv-python", value)
		}
	}
	return out, invoke(ownEnv(t, env), append(args, extra...)...)
}

func bundleFindings(t *testing.T, out string) model.Findings {
	t.Helper()
	data := get(t, filepath.Join(out, "findings.json"))
	if err := schema.Validate(schema.Findings, data, schema.Current); err != nil {
		t.Fatal(err)
	}
	f, err := report.ReadFindings(data)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func oneRecord(t *testing.T, p model.Project, name, version string) model.Library {
	t.Helper()
	i := slices.IndexFunc(p.Libraries, func(l model.Library) bool { return l.Name == name && l.Version == version })
	if i < 0 {
		t.Fatalf("%s: no record of %s %s", p.Dir, name, version)
	}
	return p.Libraries[i]
}

func advisoryOf(l model.Library, id string) *model.Advisory {
	for i := range l.Advisories {
		if slices.Contains(l.Advisories[i].IDs, id) {
			return &l.Advisories[i]
		}
	}
	return nil
}

func TestPublisherFindings(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		kind, name, repository string
		affected, id, fix      string
		fixed                  string
	}{
		{"npm", "undici", "", "8.12.4", "GHSA-fgj4-8x8v-fqhm", "8.14.1", "8.14.1"},
		{"python", "urllib3", "", "2.8.0", "GHSA-rhw4-jf8v-p749", "2.8.1", "2.8.1"},
		// GHSA-pq67-6m6q-mj2v (<2.5.0) names no fix; 2.8.1 clears it too.
		{"python", "urllib3", "", "2.4.0", "GHSA-rhw4-jf8v-p749", "2.8.1", "2.8.1"},
		{"composer", "egulias/email-validator", "egulias/EmailValidator", "4.0.4", "GHSA-9h5m-6mj8-8r36", "4.0.5", "4.0.5"},
		{"composer", "phpunit/phpunit", "sebastianbergmann/phpunit", "9.6.32", "GHSA-vvj3-c3rp-c85p", "9.6.33", "9.6.39"},
	} {
		for _, version := range []string{tc.affected, tc.fixed} {
			target := filepath.Join(t.TempDir(), "target")
			switch tc.kind {
			case "npm":
				npmProject(t, target, tc.name, version, "")
			case "python":
				uvProject(t, target, tc.name, version)
			case "composer":
				composerProject(t, target, tc.name, version, tc.repository)
			}
			out, got := ingestPublishers(t, recordedPublishers(t).env(), target, [][2]string{{tc.kind, "."}}, "--fail-on", "high")
			f := bundleFindings(t, out)
			check := f.PublisherAdvisories
			if check == nil || check.State != "done" || check.PackagesChecked != 1 || check.RepositoriesAnswered != 1 || len(check.Undecided) != 0 {
				t.Fatalf("%s %s: %+v\n%s", tc.name, version, check, got.stderr)
			}
			if version == tc.fixed {
				if len(f.Projects[0].Libraries) != 0 || got.code != 0 || f.Totals.PublisherOnly.Total() != 0 {
					t.Errorf("%s %s: exit %d, %+v", tc.name, version, got.code, f.Projects[0].Libraries)
				}
				continue
			}
			l := oneRecord(t, f.Projects[0], tc.name, version)
			a := advisoryOf(l, tc.id)
			if a == nil || a.Severity != "high" || a.Source != "publisher" || a.PublisherOnly() == nil || !*a.PublisherOnly() ||
				a.Publisher.Entries[0].Range == "" || !strings.HasPrefix(a.URL, "https://github.com/"+a.Publisher.Repository) || a.Affected == "" {
				t.Errorf("%s %s: %+v", tc.name, version, a)
			}
			if !l.Fix.Available || l.Fix.Target != tc.fix || l.Fix.Source != "publisher" || l.Fix.Package != tc.name || len(l.Fix.Unresolved) != 0 || l.Scope != "prod" ||
				l.Direct == l.DirectnessUnknown {
				t.Errorf("%s %s: fix %+v", tc.name, version, l.Fix)
			}
			if got.code != 1 || f.Totals.Advisories.High == 0 || f.Totals.PublisherOnly.High != f.Totals.Advisories.High || *f.Totals.PublisherNotCompared != 0 {
				t.Errorf("%s %s: exit %d, totals %+v", tc.name, version, got.code, f.Totals)
			}
		}
	}
}

// One advisory in two versions and two projects, one of them reported by the audit tool, is one
// advisory everywhere.
func TestPublisherCounts(t *testing.T) {
	parallel(t)
	const id = "GHSA-4232-7jh5-4qqf"
	target := filepath.Join(t.TempDir(), "target")
	npmProject(t, filepath.Join(target, "a"), "undici", "8.12.4", "8.14.0")
	npmProject(t, filepath.Join(target, "b"), "undici", "8.14.0", "")
	// The tool's narrower range must not contradict the publisher's.
	put(t, filepath.Join(target, "a", "audit.json"), []byte(npmReport([4]string{"undici", id, ">=8.12.0 <8.13.0", "low"})))
	out, _ := ingestPublishers(t, recordedPublishers(t).env(), target, [][2]string{{"npm", "a"}, {"npm", "b"}})
	f := bundleFindings(t, out)
	rows := jsonLines(t, queryOK(t, "advisories", "--bundle", out, "--id", id))
	if len(rows) != 1 || len(rows[0]["copies"].([]any)) != 3 || rows[0]["publisher_only"] != true || rows[0]["source"] != "publisher" {
		t.Errorf("query: %v", rows)
	}
	tool, wide, other := advisoryOf(oneRecord(t, f.Projects[0], "undici", "8.12.4"), id), advisoryOf(oneRecord(t, f.Projects[0], "undici", "8.14.0"), id),
		advisoryOf(oneRecord(t, f.Projects[1], "undici", "8.14.0"), id)
	if tool.Source != "npm" || wide.Source != "publisher" || other.Source != "publisher" || !slices.Equal(tool.IDs, wide.IDs) || !slices.Equal(tool.IDs, other.IDs) {
		t.Errorf("%+v\n%+v\n%+v", tool, wide, other)
	}
	// The publisher's fix also settles what the audit tool reports without a target.
	if fix := oneRecord(t, f.Projects[0], "undici", "8.12.4").Fix; fix.Target != "8.14.1" || len(fix.Unresolved) != 0 {
		t.Errorf("fix %+v", fix)
	}
	if want := len(jsonLines(t, queryOK(t, "advisories", "--bundle", out))); f.Totals.Advisories.Total() != want || f.Totals.PublisherOnly.Total() != want {
		t.Errorf("%d advisories, totals %+v %+v", want, f.Totals.Advisories, f.Totals.PublisherOnly)
	}
	// The tool calls it low. Totals and queries both take the highest band.
	if got := len(jsonLines(t, queryOK(t, "advisories", "--bundle", out, "--band", "low"))); got != f.Totals.Advisories.Low {
		t.Errorf("--band low: %d rows, totals %+v", got, f.Totals.Advisories)
	}
	if got := len(jsonLines(t, queryOK(t, "advisories", "--bundle", out, "--source", "npm"))); got != 1 {
		t.Errorf("--source npm: %d rows", got)
	}
	nested := oneRecord(t, f.Projects[0], "undici", "8.14.0")
	if nested.Direct || nested.PathCount != 1 || strings.Join(nested.Paths[0].Chain, ">") != "holder>undici" || nested.Paths[0].Workspace != "." {
		t.Errorf("nested copy: %+v", nested.Paths)
	}
	var companion copyCompanion
	if err := json.Unmarshal(get(t, filepath.Join(out, companionName)), &companion); err != nil {
		t.Fatal(err)
	}
	copies := 0
	for _, p := range companion.Projects {
		for _, c := range p.Copies {
			copies++
			if c.Status != "affected" || !slices.ContainsFunc(c.AdvisoryIDs, func(id string) bool { return slices.Contains(tool.IDs, id) }) {
				t.Errorf("%s %s: %s %s %v", p.Dir, c.Version, c.Status, c.Reason, c.AdvisoryIDs)
			}
		}
	}
	if copies != 3 {
		t.Errorf("%d copies", copies)
	}

	// The audit tool did not claim what the publisher did.
	evidence := string(get(t, filepath.Join(out, evidenceName)))
	if err := schema.Validate(schema.Evidence, []byte(evidence), schema.Current); err != nil {
		t.Error(err)
	}
	var saved struct {
		Sources       []map[string]any `json:"sources"`
		Disagreements []struct {
			Project, Reason string
			Claims          []struct{ Source, Advisory string }
		} `json:"disagreements"`
	}
	if err := json.Unmarshal([]byte(evidence), &saved); err != nil {
		t.Fatal(err)
	}
	states := map[string]any{}
	for _, row := range saved.Sources {
		states[fmt.Sprint(row["project"], row["scope"], row["source"])] = row["state"]
	}
	if states["balldetector"] != "no_matches" || states["ballpublisher"] != "matches" || states["aalldetector"] != "matches" {
		t.Errorf("%v", states)
	}
	absent := 0
	for _, d := range saved.Disagreements {
		if d.Reason == "advisory_absent_from_source" && d.Project == "b" {
			absent++
			if !slices.ContainsFunc(d.Claims, func(c struct{ Source, Advisory string }) bool { return c.Source == "publisher" }) {
				t.Errorf("%+v", d.Claims)
			}
		}
	}
	if absent == 0 {
		t.Error("no disagreement for an advisory OSV does not have")
	}
}

// An advisory that does not settle the installed version is listed, is no finding, and leaves the
// copy open. marked 4.0.9 is neither in the range nor fixed.
func TestPublisherUndecided(t *testing.T) {
	parallel(t)
	target := filepath.Join(t.TempDir(), "target")
	npmProject(t, target, "marked", "4.0.8", "4.0.9")
	out, got := ingestPublishers(t, recordedPublishers(t).env(), target, [][2]string{{"npm", "."}})
	f := bundleFindings(t, out)
	check := f.PublisherAdvisories
	if check.State != "partial" || len(check.Undecided) != 2 || check.Undecided[0].Version != "4.0.9" || check.Undecided[0].Entries[0].Range != "< 4.0.9" ||
		!strings.Contains(got.stderr, "partial, 2 of 2 public packages checked, 2 advisory matches undecided.") {
		t.Fatalf("%+v\n%s", check, got.stderr)
	}
	if l := oneRecord(t, f.Projects[0], "marked", "4.0.8"); l.Fix.Target != "4.0.10" || len(f.Projects[0].Libraries) != 1 {
		t.Errorf("%+v", f.Projects[0].Libraries)
	}
	var companion copyCompanion
	if err := json.Unmarshal(get(t, filepath.Join(out, companionName)), &companion); err != nil {
		t.Fatal(err)
	}
	for _, c := range companion.Projects[0].Copies {
		if want := map[string]string{"4.0.8": "affected", "4.0.9": "unknown advisory_range_unknown"}[c.Version]; strings.TrimSpace(c.Status+" "+c.Reason) != want {
			t.Errorf("%s: %s %s", c.Version, c.Status, c.Reason)
		}
	}
}

// An advisory without any entry settles nothing: it is listed, and the audit still completes.
func TestPublisherWithoutEntries(t *testing.T) {
	parallel(t)
	target := filepath.Join(t.TempDir(), "target")
	npmProject(t, target, "undici", "8.14.1", "")
	p := recordedPublishers(t)
	p.advisories["npm/undici"] = []byte(`[{"ghsa_id":"GHSA-2222-2222-2222","state":"published","severity":"high","summary":"s","vulnerabilities":[]}]`)
	out, _ := ingestPublishers(t, p.env(), target, [][2]string{{"npm", "."}})
	f := bundleFindings(t, out)
	if open := f.PublisherAdvisories.Undecided; len(open) != 1 || !open[0].EveryVersion || len(f.Projects[0].Libraries) != 0 {
		t.Errorf("%+v", f.PublisherAdvisories)
	}
}

// Composer names an advisory by its own ID and the CVE. The publisher's advisory with that CVE is the
// same one, and its fix settles it.
func TestPublisherSharesCVE(t *testing.T) {
	parallel(t)
	target := filepath.Join(t.TempDir(), "target")
	composerProject(t, target, "phpunit/phpunit", "9.6.32", "sebastianbergmann/phpunit")
	put(t, filepath.Join(target, "audit.json"), []byte(`{"advisories":{"phpunit/phpunit":[{"advisoryId":"PKSA-aaaa-bbbb-cccc","packageName":"phpunit/phpunit",`+
		`"cve":"CVE-2026-24765","title":"t","link":"https://example.com/a","affectedVersions":">=9.0.0,<9.6.33","severity":"high","sources":[]}]},"abandoned":[]}`))
	out, _ := ingestPublishers(t, recordedPublishers(t).env(), target, [][2]string{{"composer", "."}})
	l := oneRecord(t, bundleFindings(t, out).Projects[0], "phpunit/phpunit", "9.6.32")
	if len(l.Advisories) != 1 || l.Advisories[0].Source != "composer" || l.Fix.Target != "9.6.33" || len(l.Fix.Unresolved) != 0 {
		t.Errorf("%+v", l)
	}
}

// The audit tool's IDs for the advisory hold no GHSA ID. Another project has the advisory from the
// publisher only: it counts as the same one, and OSV is asked for the publisher's own ID.
func TestPublisherTakesOverCVE(t *testing.T) {
	parallel(t)
	const cve, ghsa = "CVE-2026-24765", "GHSA-vvj3-c3rp-c85p"
	target := filepath.Join(t.TempDir(), "target")
	composerProject(t, filepath.Join(target, "a"), "phpunit/phpunit", "9.6.32", "sebastianbergmann/phpunit")
	composerProject(t, filepath.Join(target, "b"), "phpunit/phpunit", "9.6.31", "sebastianbergmann/phpunit")
	put(t, filepath.Join(target, "a", "audit.json"), []byte(`{"advisories":{"phpunit/phpunit":[{"advisoryId":"PKSA-aaaa-bbbb-cccc","packageName":"phpunit/phpunit",`+
		`"cve":"`+cve+`","title":"t","link":"https://example.com/a","affectedVersions":"9.6.32","severity":"high","sources":[]}]},"abandoned":[]}`))
	for _, known := range []string{ghsa, cve} {
		p := recordedPublishers(t)
		p.osv = func(id string) (int, []byte) {
			if id != known {
				return 404, nil
			}
			return 200, fmt.Appendf(nil, `{"id":%q,"modified":"2026-12-20T00:00:00Z","affected":[]}`, id)
		}
		out, _ := ingestPublishers(t, p.env(), target, [][2]string{{"composer", "a"}, {"composer", "b"}})
		check := func(step string) {
			f := bundleFindings(t, out)
			tool, own := advisoryOf(oneRecord(t, f.Projects[0], "phpunit/phpunit", "9.6.32"), cve), advisoryOf(oneRecord(t, f.Projects[1], "phpunit/phpunit", "9.6.31"), cve)
			if !slices.Equal(tool.IDs, own.IDs) || own.Source != "publisher" || f.Totals.Advisories.Total() != 1 {
				t.Errorf("%s: %v %v, totals %+v", step, tool.IDs, own.IDs, f.Totals.Advisories)
			}
			if only := own.PublisherOnly(); only == nil || *only != (known != ghsa) || (f.Totals.PublisherOnly.Total() == 1) != (known != ghsa) {
				t.Errorf("%s: OSV has %s, asked for %v: publisher only %v, totals %+v", step, known, p.asked(ghsa), own.Enrichment.Status.OSV, f.Totals.PublisherOnly)
			}
			// Evidence says OSV lacks the ID it was asked for.
			absent := strings.Contains(string(get(t, filepath.Join(out, evidenceName))), `{"source":"osv","advisory":"`+ghsa+`"`)
			if absent != (known != ghsa) {
				t.Errorf("%s: OSV has %s, evidence of %s absent: %t", step, known, ghsa, absent)
			}
		}
		check("ingest")
		rows := jsonLines(t, queryOK(t, "advisories", "--bundle", out, "--id", ghsa))
		if len(rows) != 1 || rows[0]["id"] != cve || len(rows[0]["versions"].([]any)) != 2 {
			t.Errorf("query of the publisher's ID: %v", rows)
		}
		// The findings alone are enough to ask for the same ID.
		if err := os.RemoveAll(filepath.Join(out, "raw")); err != nil {
			t.Fatal(err)
		}
		if got := invoke(ownEnv(t, p.env()), "enrich", "--out", out, "--sources", "osv"); got.code != 0 {
			t.Fatalf("enrich: exit %d %s", got.code, got.stderr)
		}
		check("enrich")
	}
}

// pip-audit writes the version of a pin in its normal form. Both forms are one record.
func TestPublisherPythonVersionForms(t *testing.T) {
	parallel(t)
	target := filepath.Join(t.TempDir(), "target")
	put(t, filepath.Join(target, "requirements.txt"), []byte("urllib3==2.8.0RC1\n"))
	put(t, filepath.Join(target, "audit.json"), []byte(`{"dependencies":[{"name":"urllib3","version":"2.8.0rc1","vulns":[{"id":"PYSEC-2026-1","aliases":["CVE-2026-141412"],"fix_versions":["2.8.1"]}]}]}`))
	out, input := filepath.Join(t.TempDir(), "out"), filepath.Join(target, "audit.json")
	got := invoke(ownEnv(t, recordedPublishers(t).env()), "ingest", "--target", target, "--out", out, "--sources", "osv", "--publisher-advisories",
		"--pip-prod", input, "--fail-on", "high")
	if got.code != 1 {
		t.Fatalf("exit %d %s", got.code, got.stderr)
	}
	f := bundleFindings(t, out)
	if libraries := f.Projects[0].Libraries; len(libraries) != 1 || len(libraries[0].Advisories) < 2 || advisoryOf(libraries[0], "GHSA-rhw4-jf8v-p749") != nil {
		t.Errorf("%+v\n%s", libraries, got.stderr)
	}
}

// publisher_only follows OSV's answer for the ID.
func TestPublisherCompared(t *testing.T) {
	parallel(t)
	target := filepath.Join(t.TempDir(), "target")
	composerProject(t, target, "egulias/email-validator", "4.0.4", "egulias/EmailValidator")
	known := []byte(`{"id":"GHSA-9h5m-6mj8-8r36","modified":"2026-12-20T00:00:00Z","affected":[]}`)
	for _, tc := range []struct {
		name  string
		osv   func(string) (int, []byte)
		extra []string
		want  string
	}{
		{"unknown", func(string) (int, []byte) { return 404, nil }, nil, "true"},
		{"known", func(string) (int, []byte) { return 200, known }, nil, "false"},
		{"failed", func(string) (int, []byte) { return 400, nil }, nil, "absent"},
		{"not asked", func(string) (int, []byte) { return 200, known }, []string{"--sources", "kev"}, "absent"},
	} {
		p := recordedPublishers(t)
		p.osv = tc.osv
		out, run := ingestPublishers(t, p.env(), target, [][2]string{{"composer", "."}}, tc.extra...)
		f := bundleFindings(t, out)
		if len(f.Projects[0].Libraries) != 1 {
			t.Fatalf("%s: %+v\n%s", tc.name, f.Projects[0], run.stderr)
		}
		got := "absent"
		if only := f.Projects[0].Libraries[0].Advisories[0].PublisherOnly(); only != nil {
			got = fmt.Sprint(*only)
		}
		if got != tc.want || (f.Totals.PublisherOnly.High == 1) != (tc.want == "true") || (*f.Totals.PublisherNotCompared == 1) != (tc.want == "absent") {
			t.Errorf("%s: %s, totals %+v %d", tc.name, got, f.Totals.PublisherOnly, *f.Totals.PublisherNotCompared)
		}
	}
	saved := `{"ids":["GHSA-9h5m-6mj8-8r36"],"severity":"high","source":"publisher","publisher_only":true}`
	if err := json.Unmarshal([]byte(saved), new(model.Advisory)); err == nil {
		t.Error("publisher_only without the evidence for it is accepted")
	}
}

func TestPublisherAbsent(t *testing.T) {
	parallel(t)
	target := filepath.Join(t.TempDir(), "target")
	npmProject(t, target, "undici", "8.12.4", "")
	input := filepath.Join(target, "audit.json")
	p := recordedPublishers(t)
	out := filepath.Join(t.TempDir(), "out")
	expect(t, 0, ownEnv(t, p.env()), "ingest", "--target", target, "--out", out, "--sources", "osv", "--npm-all", input, "--npm-prod", input)
	for _, name := range []string{"findings.json", evidenceName, "raw/run.json", "dependencies.jsonl"} {
		if strings.Contains(string(get(t, filepath.Join(out, name))), "publisher") {
			t.Errorf("%s names a publisher without the flag", name)
		}
	}
	if len(p.requests) != 0 || len(bundleFindings(t, out).Projects[0].Libraries) != 0 {
		t.Errorf("%d requests", len(p.requests))
	}
}

func TestPublisherReplay(t *testing.T) {
	parallel(t)
	target := filepath.Join(t.TempDir(), "target")
	npmProject(t, filepath.Join(target, "a"), "undici", "8.12.4", "8.14.0")
	uvProject(t, filepath.Join(target, "b"), "urllib3", "2.8.0")
	composerProject(t, filepath.Join(target, "c"), "phpunit/phpunit", "9.6.32", "sebastianbergmann/phpunit")
	out, got := ingestPublishers(t, recordedPublishers(t).env(), target, [][2]string{{"npm", "a"}, {"python", "b"}, {"composer", "c"}})
	replay := testEnv()
	replay.advisoryTransport, replay.packageTransport = failingTransport(t), failingTransport(t)
	again := filepath.Join(t.TempDir(), "again")
	expect(t, got.code, replay, "ingest", "--raw", out, "--out", again)
	for _, name := range []string{"findings.json", evidenceName, companionName, "dependencies.jsonl"} {
		if string(get(t, filepath.Join(out, name))) != string(get(t, filepath.Join(again, name))) {
			t.Errorf("the replay changed %s", name)
		}
	}
	first := bundleFindings(t, out)
	expect(t, got.code, ownEnv(t, recordedPublishers(t).env()), "enrich", "--out", again, "--sources", "osv")
	second := bundleFindings(t, again)
	for i := range first.Projects {
		if fmt.Sprint(first.Projects[i].Libraries[0].Fix) != fmt.Sprint(second.Projects[i].Libraries[0].Fix) || len(second.Projects[i].Libraries[0].Advisories) == 0 {
			t.Errorf("enrich changed the record: %+v", second.Projects[i].Libraries[0].Fix)
		}
	}

	// An edited finding no longer follows from the saved answers.
	put(t, filepath.Join(out, "findings.json"), []byte(strings.Replace(string(get(t, filepath.Join(out, "findings.json"))), "GHSA-fgj4-8x8v-fqhm", "GHSA-fgj4-8x8v-fqhc", 1)))
	expect(t, 3, replay, "ingest", "--raw", out, "--out", filepath.Join(t.TempDir(), "edited"))
}

// foldFix raises a target until every advisory of the publisher leaves it clear.
func TestPublisherFix(t *testing.T) {
	policy := versionPolicy("npm")
	for _, tc := range []struct {
		name, version, target, pkg string
		unresolved                 []string
		entries                    [][2]string
		want, left                 string
	}{
		{"named fix", "1.0.0", "", "", nil, [][2]string{{"<1.2.0", "1.2.0"}}, "1.2.0", ""},
		{"raised past a wider range", "1.0.0", "1.1.0", "p", nil, [][2]string{{">=1.0.5, <1.2.0", "1.2.0"}, {">=1.2.0, <1.3.0", "1.3.0"}}, "1.3.0", ""},
		{"kept", "1.0.0", "1.4.0", "p", []string{"T"}, [][2]string{{"<1.2.0", "1.2.0"}}, "1.4.0", "T"},
		{"no fix", "1.0.0", "1.1.0", "p", nil, [][2]string{{">=1.0.5", ""}}, "", "T"},
		{"no fix, but another one clears it", "1.0.0", "", "", nil, [][2]string{{"<1.2.0", ""}, {"<1.4.0", "1.4.0"}}, "1.4.0", ""},
		{"no fix in between", "1.0.0", "", "", nil, [][2]string{{"<1.2.0", "1.2.0"}, {">=1.2.0, <1.3.0", ""}, {">=1.3.5, <1.4.0", "1.4.0"}}, "1.4.0", ""},
		{"settled by the raised target", "1.0.0", "1.1.0", "p", []string{"G0", "T"}, [][2]string{{"<1.2.0", "1.2.0"}}, "1.2.0", "T"},
		{"settles nothing", "1.0.0", "1.1.0", "p", nil, [][2]string{{"some versions", ""}}, "1.1.0", ""},
		{"no fix above the tool's target", "1.0.0", "2.3.0", "p", nil, [][2]string{{"<1.1.0", "1.1.0"}, {">=2.0.0", ""}}, "", "G0 T"},
		{"undecided alone", "1.0.5", "", "", []string{"T"}, [][2]string{{"<1.0.5", "1.0.6"}}, "", "G0 T"},
		{"parent upgrade", "1.0.0", "9.0.0", "parent", nil, [][2]string{{"<1.2.0", "1.2.0"}}, "9.0.0", "G0"},
	} {
		l := model.Library{Name: "p", Version: tc.version, Advisories: []model.Advisory{{IDs: []string{"T"}}},
			Fix: model.Fix{Available: tc.target != "", Package: tc.pkg, Target: tc.target, Unresolved: append([]string{}, tc.unresolved...)}}
		f := model.Findings{Projects: []model.Project{{Ecosystem: "npm", Libraries: []model.Library{l}}}}
		var entries [][]model.PublisherEntry
		for i, e := range tc.entries {
			entries = append(entries, []model.PublisherEntry{{Ecosystem: "npm", Package: "p", Range: e[0], Patched: e[1]}})
			f.Projects[0].Libraries = append(f.Projects[0].Libraries, model.Library{Name: "p", Version: "0.0.0", Advisories: []model.Advisory{
				{IDs: []string{fmt.Sprintf("G%d", i)}, Source: "publisher", Publisher: &model.PublisherStatement{Entries: entries[i]}}}})
		}
		got, _ := foldFix(l, recordStatements(f, "npm", "p"), nil, policy)
		if got.Target != tc.want || got.Available != (tc.want != "") || strings.Join(got.Unresolved, " ") != tc.left {
			t.Errorf("%s: %+v", tc.name, got)
		}
		// The rule runs again after enrichment, which found nothing new here.
		l.Fix = got
		if again, changed := foldFix(l, recordStatements(f, "npm", "p"), nil, policy); changed {
			t.Errorf("%s, again: %+v", tc.name, again)
		}
	}
}

func publisherRecord(name, version, id, affected, patched string, fix model.Fix) model.Library {
	return model.Library{Name: name, Version: version, Fix: fix, Advisories: []model.Advisory{{IDs: []string{id}, Source: "publisher",
		Publisher: &model.PublisherStatement{Entries: []model.PublisherEntry{{Ecosystem: "npm", Package: name, Range: affected, Patched: patched}}}}}}
}

func TestPublisherFixOfRecords(t *testing.T) {
	policy := versionPolicy("npm")
	entry := []model.PublisherEntry{{Ecosystem: "npm", Package: "p", Range: "<1.2.0", Patched: "1.2.0"}}
	line, _ := publisher.Match("npm", "p", entry)
	stated := []publisher.Stated{{Advisory: publisher.Advisory{ID: "G0"}, Line: line}}
	// The audit tool's own range still covers the target that the publisher names.
	l := model.Library{Name: "p", Version: "1.0.0", Advisories: []model.Advisory{{IDs: []string{"T0", "G0"}, Source: "npm", Affected: "<1.3.0"},
		{IDs: []string{"T1"}, Source: "npm", Affected: "<1.1.0 || >=1.2.0 <1.5.0"}}, Fix: model.Fix{Available: true, Package: "p", Target: "1.1.0"}}
	if fix, _ := foldFix(l, stated, nil, policy); fix.Target != "1.2.0" || strings.Join(fix.Unresolved, " ") != "T0 T1" {
		t.Errorf("covered by the tool's range: %+v", fix)
	}

	// The next fold must not lose it: OSV's fix for T1, 1.1.0, has taken T1 from the list since.
	l.Fix = model.Fix{Available: true, Package: "p", Target: "1.2.0", Source: "publisher", Unresolved: []string{"T0"}}
	if fix, _ := foldFix(l, stated, nil, policy); fix.Target != "1.2.0" || strings.Join(fix.Unresolved, " ") != "T0 T1" {
		t.Errorf("covered by the tool's range after enrichment: %+v", fix)
	}
	l.Fix.Source, l.ToolFix = "osv", &model.Fix{Source: "publisher"}
	if fix, _ := foldFix(l, stated, nil, policy); strings.Join(fix.Unresolved, " ") != "T0 T1" {
		t.Errorf("raised by OSV: %+v", fix)
	}

	// npm can report a fix without a release. An open advisory alone does not take that back.
	l = model.Library{Name: "p", Version: "1.0.5", Advisories: []model.Advisory{{IDs: []string{"T"}, Source: "npm"}},
		Fix: model.Fix{Available: true, Change: "unknown", Source: "tool", Unresolved: []string{"T"}}}
	open, _ := publisher.Match("npm", "p", []model.PublisherEntry{{Ecosystem: "npm", Package: "p", Range: "<1.0.5", Patched: "1.0.6"}})
	if fix, _ := foldFix(l, []publisher.Stated{{Advisory: publisher.Advisory{ID: "G0"}, Line: open}}, nil, policy); !fix.Available || fix.Source != "tool" ||
		fix.Target != "" || strings.Join(fix.Unresolved, " ") != "G0 T" {
		t.Errorf("open advisory, no release: %+v", fix)
	}

	// A parent upgrade is checked with the parent's own advisories.
	f := model.Findings{PublisherAdvisories: &model.PublisherAdvisories{}, Projects: []model.Project{{Ecosystem: "npm", Libraries: []model.Library{
		{Name: "p", Version: "1.0.0", Advisories: []model.Advisory{{IDs: []string{"T"}}}, Fix: model.Fix{Available: true, Package: "parent", Target: "9.0.0"}},
		publisherRecord("parent", "8.0.0", "G9", "<9.1.0", "9.1.0", model.Fix{}),
	}}}}
	foldPublisherFixes(&f, nil, false)
	if fix := f.Projects[0].Libraries[0].Fix; fix.Target != "9.0.0" || fix.Package != "parent" || strings.Join(fix.Unresolved, " ") != "G9" {
		t.Errorf("parent upgrade: %+v", fix)
	}

	// The records alone cannot show what left no release, so enrichment names none either.
	none := model.Fix{Package: "p", Change: "unknown", Source: "publisher", Unresolved: []string{"G0", "G1"}}
	for _, enriched := range []bool{false, true} {
		f.Projects[0].Libraries = []model.Library{publisherRecord("p", "1.0.0", "G0", "<1.2.0", "1.2.0", none)}
		l := &f.Projects[0].Libraries[0]
		if enriched {
			l.Fix, l.ToolFix = model.Fix{Available: true, Package: "p", Target: "1.2.0", Source: "osv"}, &none
		}
		foldPublisherFixes(&f, nil, true)
		if l.Fix.Target != "" || len(l.Fix.Unresolved) != 2 || l.ToolFix != nil {
			t.Errorf("enriched %t: %+v", enriched, l.Fix)
		}
	}
}

func TestComparePublisher(t *testing.T) {
	parallel(t)
	audit := func(name, version string, checked bool, change func(*publishers)) string {
		target := filepath.Join(t.TempDir(), "target")
		npmProject(t, target, name, version, "")
		p := recordedPublishers(t)
		if change != nil {
			change(p)
		}
		if !checked {
			out, input := filepath.Join(t.TempDir(), "out"), filepath.Join(target, "audit.json")
			expect(t, 0, ownEnv(t, p.env()), "ingest", "--target", target, "--out", out, "--sources", "osv", "--npm-all", input, "--npm-prod", input)
			return out
		}
		out, _ := ingestPublishers(t, p.env(), target, [][2]string{{"npm", "."}})
		return out
	}
	down := func(p *publishers) { p.down = true }
	affected := audit("undici", "8.12.4", true, nil)
	other := audit("marked", "18.0.2", false, nil)
	const open = "inconclusive anchor publisher_check_incomplete"
	for _, tc := range []struct{ name, before, after, want string }{
		{"not checked after", affected, audit("undici", "8.14.1", false, nil), open},
		{"failed after", affected, audit("undici", "8.14.1", true, down), open},
		{"undecided after", audit("marked", "4.0.8", true, nil), audit("marked", "4.0.9", true, nil), open},
		{"not checked before", audit("undici", "8.14.1", false, nil), affected, open},
		{"checked after", affected, audit("undici", "8.14.1", true, nil), "cleared anchor+before_predicate binding_unbound successor_outside_before_predicate"},
		{"removed", affected, other, "inconclusive route_removed binding_unbound"},
		{"newly installed", other, affected, "new new_install new_install remediation_regression"},
	} {
		_, rows, _ := compareStream(t, tc.before, tc.after)
		found := false
		for _, r := range rows {
			if r.Kind != "advisory" {
				continue
			}
			found = true
			if got := strings.Join(append([]string{r.Outcome, r.MatchBasis}, r.Reasons...), " "); got != tc.want {
				t.Errorf("%s: %s", tc.name, got)
			}
		}
		if !found {
			t.Errorf("%s: no advisory row", tc.name)
		}
	}
	// A query and a comparison read the saved answers, so they refuse changed ones.
	raw := filepath.Join(affected, publisherAdvisoriesPath)
	put(t, raw, append(get(t, raw), ' '))
	if got := queryRun(t, "copy", "node_modules/undici", "--bundle", affected); got.code != 3 {
		t.Errorf("a query of a changed file: exit %d %s", got.code, got.stdout)
	}
	if got := invoke(testEnv(), compareArgs(affected, other)...); got.code != 3 {
		t.Errorf("a comparison of a changed file: exit %d %s", got.code, got.stdout)
	}
}

// A publisher raises the target above the last version OSV knows as affected, which settles the audit
// tool's advisory there. When the publisher leaves every release open, nothing is settled.
func TestPublisherAndLastAffected(t *testing.T) {
	parallel(t)
	for _, tc := range []struct{ entry, unresolved, above string }{
		{"", "", "GHSA-2222-3333-4444"}, {">=2.12.0", "G1 GHSA-2222-3333-4444", ""},
	} {
		const id = "GHSA-2222-3333-4444"
		l := publisherRecord("example", "2.1.0", "G1", "<2.12.0", "2.12.0", model.Fix{Available: true, Package: "example", Target: "2.5.0", Source: "tool", Unresolved: []string{id}})
		l.Advisories = append(l.Advisories, model.Advisory{IDs: []string{id}, ToolRanges: []model.ToolRange{{Expression: "<=2.10.1"}}, Affected: "<=2.10.1", Enrichment: &model.Enrichment{
			OSV: &model.OSVDetail{ID: id, Affected: []model.OSVAffected{{Ecosystem: "npm", Package: "example",
				Ranges: []model.OSVRange{{Type: "SEMVER", Events: []model.OSVRangeEvent{{Introduced: "0"}, {LastAffected: "2.10.1"}}}}}}}}})
		f := model.Findings{PublisherAdvisories: &model.PublisherAdvisories{}, Projects: []model.Project{{Ecosystem: "npm", Libraries: []model.Library{l}}}}
		if tc.entry != "" {
			f.Projects[0].Libraries = append(f.Projects[0].Libraries, publisherRecord("example", "2.13.0", id, tc.entry, "", model.Fix{}))
		}
		settleFixes(&f, nil)
		fix, above := f.Projects[0].Libraries[0].Fix, ""
		for _, a := range fix.AboveLastAffected {
			above += a.ID
		}
		if tc.entry == "" && fix.Target != "2.12.0" || strings.Join(fix.Unresolved, " ") != tc.unresolved || above != tc.above {
			t.Errorf("%s: %+v", tc.entry, fix)
		}
	}
}

// A requirements line that Audit cannot check leaves the others checked, and the check incomplete.
func TestPublisherPartlyAudited(t *testing.T) {
	parallel(t)
	_, out := checkInputs(t, recordedPublishers(t).env(), map[string]string{"a.json": `{"dependencies":[],"fixes":[]}`,
		"requirements.txt": "urllib3==2.8.0\nown @ git+https://git.example.com/own.git\n"}, "--pip-all", ".=a.json")
	f := findings(t, out)
	if l := f.Projects[0].Libraries; len(l) != 1 || l[0].Fix.Target != "2.8.1" {
		t.Errorf("libraries: %+v", l)
	}
	if c := f.PublisherAdvisories; c.State != "partial" || c.PackagesChecked != 1 || len(c.NotChecked) != 1 || c.NotChecked[0].Reason != "inventory_incomplete" {
		t.Errorf("check: %+v", c)
	}
}
