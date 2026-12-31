package cli

import (
	"bytes"
	"encoding/json"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	depdigest "github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
	pythonparse "github.com/zazzcode/zazzles/audit/internal/parse/python"
	"github.com/zazzcode/zazzles/audit/internal/report"
	"github.com/zazzcode/zazzles/audit/internal/run"
	"github.com/zazzcode/zazzles/audit/internal/support"
)

// supportTime is the assessment time of the contract's examples.
var supportTime = time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)

func useSupport(t *testing.T, snapshot *support.Snapshot) {
	t.Helper()
	saved := embeddedSupport
	embeddedSupport = func() *support.Snapshot { return snapshot }
	t.Cleanup(func() { embeddedSupport = saved })
}

func loadSupport(t *testing.T, edit func(string) string) *support.Snapshot {
	t.Helper()
	snapshot, err := support.Load([]byte(edit(string(embeddedSupport().Bytes()))))
	if err != nil {
		t.Fatal(err)
	}
	return snapshot
}

func supportEnv(at time.Time) Env {
	env := testEnv()
	env.Now = func() time.Time { return at }
	env.advisoryTransport = adviceTransport(noAdvisoryLookup)
	return env
}

// supportReleases are the releases of the npm fixture, with their publish times.
var supportReleases = map[string]map[string]string{
	"next":    {"13.4.19": "2023-08-24", "15.5.30": "2026-11-01", "15.5.31": "2026-12-01", "16.4.6": "2026-12-10", "17.0.0-rc.1": "2026-12-11"},
	"mongodb": {"2.2.36": "2018-09-24", "2.2.37": "2019-01-01", "7.9.1": "2026-11-01", "8.0.0": "2026-12-21"},
}

func supportRegistry(asked *[]string) adviceTransport {
	var mu sync.Mutex
	return func(req *http.Request) (*http.Response, error) {
		name := strings.TrimPrefix(req.URL.Path, "/")
		mu.Lock()
		*asked = append(*asked, req.URL.String())
		mu.Unlock()
		if supportReleases[name] == nil {
			return noAdvisoryLookup(req)
		}
		versions, times := map[string]any{}, map[string]string{}
		for version, day := range supportReleases[name] {
			versions[version] = map[string]any{"name": name, "version": version, "dependencies": map[string]string{},
				"dist": map[string]string{"tarball": "https://registry.npmjs.org/" + name + "/-/" + name + "-" + version + ".tgz"}}
			times[version] = day + "T08:00:00Z"
		}
		data, _ := json.Marshal(map[string]any{"name": name, "versions": versions, "time": times})
		return releaseReply(data)
	}
}

// supportTarget writes an npm project with one direct dependency for each case of the list.
func supportTarget(t *testing.T) string {
	t.Helper()
	target := t.TempDir()
	tarball := func(name, version string) string {
		return "https://registry.npmjs.org/" + name + "/-/" + name[strings.LastIndex(name, "/")+1:] + "-" + version + ".tgz"
	}
	dependencies := map[string]string{"next": "13.4.19", "mongodb": "^2.2.36", "express": "github:expressjs/express", "ui": "npm:react@18.2.0",
		"left": "*", "missing": "1.0.0", "private": "1.0.0"}
	dev := map[string]string{"react": "19.0.0"}
	root := map[string]any{"name": "zz-support", "version": "1.0.0", "dependencies": dependencies, "devDependencies": dev}
	writeJSON(t, filepath.Join(target, "package.json"), root)
	writeJSON(t, filepath.Join(target, "package-lock.json"), map[string]any{"name": "zz-support", "version": "1.0.0", "lockfileVersion": 3,
		"packages": map[string]any{"": root,
			"node_modules/next":       map[string]any{"version": "13.4.19", "resolved": tarball("next", "13.4.19"), "dependencies": map[string]string{"transitive": "1.0.0"}},
			"node_modules/transitive": map[string]any{"version": "1.0.0", "resolved": tarball("transitive", "1.0.0")},
			"node_modules/mongodb":    map[string]any{"version": "2.2.36", "resolved": tarball("mongodb", "2.2.36")},
			"node_modules/express":    map[string]any{"version": "4.21.0", "resolved": "git+ssh://git@github.com/expressjs/express.git#0123456789012345678901234567890123456789"},
			"node_modules/ui":         map[string]any{"name": "react", "version": "18.2.0", "resolved": tarball("react", "18.2.0")},
			"node_modules/react":      map[string]any{"version": "19.0.0", "resolved": tarball("react", "19.0.0"), "dev": true},
			"node_modules/left":       map[string]any{"version": "3.0.0", "resolved": tarball("left", "3.0.0")},
			"node_modules/private":    map[string]any{"version": "1.0.0", "resolved": "https://npm.internal.example/private/-/private-1.0.0.tgz"},
		}})
	advisory := func(name string, source int, version string, major bool) map[string]any {
		return map[string]any{"name": name, "isDirect": true, "severity": "high", "range": "<" + version, "nodes": []string{"node_modules/" + name},
			"fixAvailable": map[string]any{"name": name, "version": version, "isSemVerMajor": major},
			"via":          []any{map[string]any{"source": source, "name": name, "title": "Synthetic advisory", "severity": "high", "range": "<" + version}}}
	}
	for _, name := range []string{"all", "prod"} {
		writeJSON(t, filepath.Join(target, name+".json"), map[string]any{"auditReportVersion": 2, "vulnerabilities": map[string]any{
			"next": advisory("next", 9301, "15.5.31", true), "mongodb": advisory("mongodb", 9302, "2.2.37", false)},
			"metadata": map[string]any{"vulnerabilities": map[string]int{"high": 2, "total": 2}}})
		put(t, filepath.Join(target, name+".exit"), []byte("1\n"))
	}
	return target
}

func supportRun(t *testing.T, target string, asked *[]string, extra ...string) string {
	t.Helper()
	fakeTools(t, "npm")
	out := filepath.Join(t.TempDir(), "out")
	env := supportEnv(supportTime)
	env.packageTransport = supportRegistry(asked)
	expect(t, 0, env, append([]string{"run", "--target", target, "--out", out, "--no-input", "--sources", "osv", "--remediation-facts"}, extra...)...)
	return out
}

func supportRows(t *testing.T, out string) map[string]model.PackageSupport {
	t.Helper()
	rows := map[string]model.PackageSupport{}
	list := findings(t, out).Projects[0].Support
	if list == nil {
		t.Fatal("no support object")
	}
	for _, p := range list.Packages {
		key := p.Name + "@" + p.Version
		if _, twice := rows[key]; twice {
			t.Fatalf("%s is listed twice", key)
		}
		rows[key] = p
	}
	return rows
}

func proposedStatus(p model.PackageSupport, version, role string) string {
	for _, v := range p.Proposed {
		if v.Version == version && v.Role == role {
			return v.Support.Status + " " + v.Support.Until + " " + v.Support.Source
		}
	}
	return "not proposed"
}

func TestSupportNext(t *testing.T) {
	var asked []string
	out := supportRun(t, supportTarget(t), &asked)
	rows := supportRows(t, out)
	list := findings(t, out).Projects[0].Support
	if list.AsOf != "2026-12-23" || list.Snapshot != "support-dates-harness" || list.Retrieved != "2026-11-29" || list.Stale || list.Reason != "" {
		t.Errorf("list: %+v", list)
	}
	next := rows["next@13.4.19"]
	if want := (model.Support{Status: "ended", Line: "13", Until: "2024-12-21", Source: "https://endoflife.date/nextjs", Checked: "2026-12-23"}); next.Support != want {
		t.Errorf("installed next: %+v, want %+v", next.Support, want)
	}
	for _, role := range []string{model.ProposedFix, model.ProposedRecommended} {
		if got := proposedStatus(next, "15.5.31", role); got != "ending 2027-01-31 https://nextjs.org/support-policy" {
			t.Errorf("next 15.5.31 as %s: %s in %+v", role, got, next.Proposed)
		}
	}
	if next.Newest == nil || next.Newest.Version != "16.4.6" || next.Newest.Published != "2026-12-10T08:00:00Z" ||
		next.Newest.Support != (model.Support{Status: "ending", Line: "16", Until: "2027-10-22", Source: "https://endoflife.date/nextjs", Checked: "2026-12-23"}) {
		t.Errorf("newest next: %+v %q", next.Newest, next.NewestReason)
	}
	want := map[string]struct{ scope, status, reason string }{
		"next@13.4.19": {"prod", "ended", ""}, "mongodb@2.2.36": {"prod", "unknown", "no_policy"},
		"express@4.21.0": {"prod", "unknown", "not_a_release"}, "react@18.2.0": {"prod", "unknown", "no_end_date"},
		"react@19.0.0": {"dev", "unknown", "no_end_date"}, "left@3.0.0": {"prod", "unknown", "no_policy"},
		"missing@": {"prod", "unknown", "not_pinned"}, "private@1.0.0": {"prod", "unknown", "source_not_public"},
	}
	for key, w := range want {
		if got := rows[key]; got.Scope != w.scope || got.Support.Status != w.status || got.Support.Reason != w.reason {
			t.Errorf("%s: %+v, want %+v", key, got, w)
		}
	}
	if len(rows) != len(want) {
		t.Errorf("rows %v; a transitive package or none is missing", slices.Sorted(maps.Keys(rows)))
	}
	dev := supportRows(t, supportRun(t, supportTarget(t), &asked, "--scope", "dev"))
	if len(dev) != 1 || dev["react@19.0.0"].Scope != "dev" {
		t.Errorf("development scope: %+v", dev)
	}
}

func withoutSupport(t *testing.T, out string) []byte {
	t.Helper()
	f := findings(t, out)
	for i := range f.Projects {
		f.Projects[i].Support = nil
	}
	data, err := report.EncodeFindings(f)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestSupportChangesNoTarget(t *testing.T) {
	target := supportTarget(t)
	var asked, otherAsked []string
	out := supportRun(t, target, &asked)
	// Other dates: line 15 has ended, and 13 is supported for years.
	useSupport(t, loadSupport(t, func(s string) string {
		s = strings.Replace(s, `"line":"13","until":"2024-12-21"`, `"line":"13","until":"2036-12-21"`, 1)
		return strings.Replace(s, `"line":"15","until":"2027-01-31"`, `"line":"15","until":"2025-01-31"`, 1)
	}))
	other := supportRun(t, target, &otherAsked)
	if got := supportRows(t, other)["next@13.4.19"]; got.Support.Status != "supported" || !strings.HasPrefix(proposedStatus(got, "15.5.31", "fix"), "ended") {
		t.Fatalf("the other dates were not used: %+v", got)
	}
	slices.Sort(asked)
	slices.Sort(otherAsked)
	if !slices.Equal(asked, otherAsked) || len(asked) == 0 {
		t.Errorf("requests differ: %v and %v", asked, otherAsked)
	}
	if !bytes.Equal(withoutSupport(t, out), withoutSupport(t, other)) {
		t.Error("the dates changed another part of findings.json")
	}
	if !bytes.Equal(recordsWithoutSupport(t, out), recordsWithoutSupport(t, other)) {
		t.Error("the dates changed another part of dependencies.jsonl")
	}
	for _, name := range []string{companionName, candidateInputsPath} {
		if !bytes.Equal(get(t, filepath.Join(out, name)), get(t, filepath.Join(other, name))) {
			t.Errorf("the dates changed %s", name)
		}
	}
	// Without a snapshot the same evidence gives the same recommendations.
	dropSupportDates(t, out)
	replay := filepath.Join(t.TempDir(), "replay")
	expect(t, 0, supportEnv(supportTime), "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay)
	if findings(t, replay).Projects[0].Support != nil {
		t.Error("a bundle without support dates got support fields")
	}
	if !bytes.Equal(recordsWithoutSupport(t, out), get(t, filepath.Join(replay, dependenciesName))) {
		t.Error("the records differ without support dates")
	}
	if !bytes.Equal(withoutSupport(t, out), get(t, filepath.Join(replay, "findings.json"))) ||
		!bytes.Equal(get(t, filepath.Join(out, companionName)), get(t, filepath.Join(replay, companionName))) {
		t.Error("the recommendations differ without support dates")
	}
}

func recordsWithoutSupport(t *testing.T, out string) []byte {
	t.Helper()
	records, err := depdigest.Decode(get(t, filepath.Join(out, dependenciesName)))
	if err != nil {
		t.Fatal(err)
	}
	for i := range records {
		records[i].Support = nil
		for n := range records[i].Alternatives {
			records[i].Alternatives[n].Support = nil
		}
	}
	data, err := depdigest.Encode(records)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// dropSupportDates turns a bundle into one of an earlier build.
func dropSupportDates(t *testing.T, out string) {
	t.Helper()
	editSupportRun(t, out, func(m map[string]any) { delete(m, "support_dates") })
}

func editSupportRun(t *testing.T, out string, edit func(map[string]any)) {
	t.Helper()
	name := filepath.Join(out, "raw", "run.json")
	var m map[string]any
	if err := json.Unmarshal(get(t, name), &m); err != nil {
		t.Fatal(err)
	}
	edit(m)
	writeJSON(t, name, m)
}

func TestSupportReplay(t *testing.T) {
	var asked []string
	out := supportRun(t, supportTarget(t), &asked)
	want := findings(t, out).Projects[0].Support
	replayed := func(from string) *model.ProjectSupport {
		replay := filepath.Join(t.TempDir(), "replay")
		// Every date of the snapshot has passed by then.
		expect(t, 0, supportEnv(supportTime.AddDate(5, 0, 0)), "ingest", "--raw", filepath.Join(from, "raw"), "--out", replay)
		return findings(t, replay).Projects[0].Support
	}
	useSupport(t, loadSupport(t, func(s string) string {
		return strings.Replace(strings.Replace(s, "support-dates-harness", "support-dates-other", 1), "2024-12-21", "2036-12-21", 1)
	}))
	if got := replayed(out); !reflect.DeepEqual(got, want) {
		t.Errorf("replay: %+v\nwant %+v", got, want)
	}
	// Enrich keeps the saved dates too.
	expect(t, 0, supportEnv(supportTime.AddDate(5, 0, 0)), "enrich", "--out", out, "--offline")
	if got := findings(t, out).Projects[0].Support; got == nil || got.Snapshot != "support-dates-harness" || got.AsOf != "2026-12-23" {
		t.Errorf("enriched: %+v", got)
	}

	for name, edit := range map[string]func(map[string]any){
		"digest": func(m map[string]any) { m["sha256"] = strings.Repeat("0", 64) },
		"snapshot": func(m map[string]any) {
			m["snapshot"].(map[string]any)["retrieved"] = "2026-01-01"
		},
		"schema":  func(m map[string]any) { m["snapshot"].(map[string]any)["products"] = "none" },
		"time":    func(m map[string]any) { m["assessed_at"] = "today" },
		"project": func(m map[string]any) { m["public_defaults"] = []string{"elsewhere"} },
	} {
		bad := supportRun(t, supportTarget(t), &asked)
		editSupportRun(t, bad, func(m map[string]any) { edit(m["support_dates"].(map[string]any)) })
		expect(t, 3, supportEnv(supportTime), "ingest", "--raw", filepath.Join(bad, "raw"), "--out", filepath.Join(t.TempDir(), "bad"))
		if t.Failed() {
			t.Fatalf("changed %s", name)
		}
	}
}

func TestSupportEnrichWithoutRaw(t *testing.T) {
	var asked []string
	out := supportRun(t, supportTarget(t), &asked)
	if err := os.RemoveAll(filepath.Join(out, "raw")); err != nil || findings(t, out).Projects[0].Support == nil {
		t.Fatal("no support fields to remove", err)
	}
	expect(t, 0, supportEnv(supportTime), "enrich", "--out", out, "--offline")
	if got := findings(t, out).Projects[0].Support; got != nil {
		t.Errorf("enriched without raw evidence: %+v", got)
	}
}

func TestSupportPython(t *testing.T) {
	requirements := map[string]string{"requirements.txt": "Django==5.2\n"}
	pdm := func(pyproject string) map[string]string {
		return map[string]string{"pyproject.toml": pyproject, "pdm.lock": "[metadata]\ngroups = [\"default\"]\nstrategy = []\nlock_version = \"4.5.0\"\n[[metadata.targets]]\nrequires_python = \">=3.12\"\n\n" +
			"[[package]]\nname = \"django\"\nversion = \"5.2\"\ngroups = [\"default\"]\nfiles = [{file = \"django-5.2-py3-none-any.whl\", hash = \"sha256:" + strings.Repeat("0", 64) + "\"}]\n"}
	}
	project := "[project]\nname = \"zz\"\nversion = \"1\"\ndependencies = [\"django==5.2\"]\n"
	for name, tc := range map[string]struct {
		files  map[string]string
		public bool
		reason string
	}{
		"requirements":                                {requirements, true, ""},
		"requirements, other pip index":               {requirements, false, "source_not_public"},
		"requirements, index line":                    {map[string]string{"requirements.txt": "--index-url https://pypi.internal.example/simple\nDjango==5.2\n"}, true, "source_not_public"},
		"requirements, index after a byte order mark": {map[string]string{"requirements.txt": "\ufeff--index-url https://pypi.internal.example/simple\nDjango==5.2\n"}, true, "source_not_public"},
		"requirements, short include":                 {map[string]string{"requirements.txt": "-rother.txt\nDjango==5.2\n", "other.txt": "requests==2.32.3\n"}, true, ""},
		"requirements, two indexes in one line":       {map[string]string{"requirements.txt": "-i https://pypi.org/simple --extra-index-url https://pypi.internal.example/simple\nDjango==5.2\n"}, true, "source_not_public"},
		"requirements, include that was not read":     {map[string]string{"requirements.txt": "-r ../other.txt\nDjango==5.2\n"}, true, "source_not_public"},
		"requirements, option with a comment":         {map[string]string{"requirements.txt": "--require-hashes # comment\nDjango==5.2\n"}, true, ""},
		"requirements, index after a form feed":       {map[string]string{"requirements.txt": "# note\f--index-url https://pypi.internal.example/simple\nDjango==5.2\n"}, true, "source_not_public"},
		"requirements, byte order mark":               {map[string]string{"requirements.txt": "\ufeffDjango==5.2\n"}, true, ""},
		"pdm, default source":                         {pdm(project), true, ""},
		"pdm without the flag":                        {pdm(project), true, ""},
		"pdm, private source":                         {pdm(project + "[[tool.pdm.source]]\nname = \"private\"\nurl = \"https://pypi.internal.example/simple\"\n"), true, "source_not_public"},
		"requirements, uv index setting": {map[string]string{"requirements.txt": "Django==5.2\n",
			"pyproject.toml": "[tool.uv]\nindex-url = \"https://pypi.internal.example/simple\"\n"}, true, "source_not_public"},
		"requirements, uv pip setting": {map[string]string{"requirements.txt": "Django==5.2\n",
			"pyproject.toml": "[tool.uv.pip]\nextra-index-url = [\"https://pypi.internal.example/simple\"]\n"}, true, "source_not_public"},
		"requirements, public uv setting": {map[string]string{"requirements.txt": "Django == 5.2\n",
			"pyproject.toml": "[tool.uv]\nindex-url = \"https://pypi.org/simple\"\n"}, true, ""},
		"pdm, broken pyproject": {pdm("[project\n"), true, "source_not_public"},
	} {
		t.Run(name, func(t *testing.T) {
			fakeTools(t)
			tool := "pip-audit"
			raw := []byte(`{"dependencies":[{"name":"django","version":"5.2","vulns":[]}],"fixes":[]}`)
			if tc.files["pdm.lock"] != "" {
				tool, raw = "osv-scanner", []byte(`{"results":[]}`)
				fakeAuditTool(t, fakeTool{tool: tool, version: run.TestedOSVScanner, raw: raw})
			} else {
				pythonTool(t, tool, "2.10.1", "", raw, 0)
			}
			target, out := t.TempDir(), filepath.Join(t.TempDir(), "out")
			for file, data := range tc.files {
				put(t, filepath.Join(target, file), []byte(data))
			}
			env := supportEnv(supportTime)
			env.publicPyPIDefaults = func(string) bool { return tc.public }
			env.packageTransport = adviceTransport(noAdvisoryLookup)
			args := []string{"run", "--target", target, "--out", out, "--no-input", "--ecosystems", "python"}
			// Only this flag saves pyproject.toml, which names the direct dependencies.
			facts := strings.HasPrefix(name, "pdm,")
			if facts {
				args = append(args, "--remediation-facts")
			}
			got := invoke(ownEnv(t, env), args...)
			if got.code == 3 && !strings.Contains(got.stderr, "requirements line not audited") {
				t.Fatalf("%+v", got)
			}
			replay := filepath.Join(t.TempDir(), "replay")
			env.publicPyPIDefaults = func(string) bool { t.Error("a replay read the pip settings"); return false }
			expect(t, got.code, env, "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay)
			for _, dir := range []string{out, replay} {
				row, ok := supportRows(t, dir)["django@5.2"]
				if !ok || row.Support.Reason != tc.reason || (tc.reason == "") != (row.Support.Until == "2028-04") {
					t.Errorf("%s: %+v", filepath.Base(dir), findings(t, dir).Projects[0].Support)
				}
				if row.DirectnessUnknown != (!facts || strings.Contains(name, "broken")) {
					t.Errorf("directness of %+v", row)
				}
			}
		})
	}
}

func TestSupportNewest(t *testing.T) {
	no, yes := false, true
	release := func(day string) freshness.CandidateRelease {
		published := ""
		if day != "" {
			published = day + "T08:00:00Z"
		}
		return freshness.CandidateRelease{Published: published, Deprecated: &no}
	}
	with := func(r freshness.CandidateRelease, edit func(*freshness.CandidateRelease)) freshness.CandidateRelease {
		edit(&r)
		return r
	}
	next := func(more map[string]freshness.CandidateRelease) freshness.CandidatePackage {
		p := freshness.CandidatePackage{Complete: true, Releases: map[string]freshness.CandidateRelease{
			"15.5.31": release("2026-12-01"), "16.4.6": release("2026-12-10")}}
		for version, r := range more {
			p.Releases[version] = r
		}
		return p
	}
	type releases = map[string]freshness.CandidateRelease
	covering := func(p freshness.CandidatePackage) freshness.CandidatePackage {
		p.AdvisoriesChecked = true
		p.Advisories = []freshness.CandidateAdvisory{{ID: "CVE-2026-20001", Affected: []model.OSVAffected{{Versions: []string{"16.4.6"}}}}}
		return p
	}
	for name, tc := range map[string]struct {
		ecosystem, target string
		releases          freshness.CandidatePackage
		floor             time.Duration
		want, reason      string
		affected          *bool
	}{
		"other line":             {releases: next(nil), want: "16.4.6"},
		"too new":                {releases: next(releases{"16.5.0": release("2026-12-23")}), want: "16.4.6"},
		"no release age":         {releases: next(releases{"16.5.0": release("2026-12-23")}), floor: -1, want: "16.5.0"},
		"deprecated":             {releases: next(releases{"16.5.0": with(release("2026-12-11"), func(r *freshness.CandidateRelease) { r.Deprecated = &yes })}), want: "16.4.6"},
		"without files":          {releases: next(releases{"16.5.0": with(release("2026-12-11"), func(r *freshness.CandidateRelease) { r.Ineligible = "no_artifact" })}), want: "16.4.6"},
		"prerelease":             {releases: next(releases{"17.0.0-rc.1": release("2026-12-11")}), want: "16.4.6"},
		"line not listed yet":    {releases: next(releases{"17.0.0": release("2026-12-11")}), want: "17.0.0"},
		"on the newest line":     {target: "16.4.5", releases: next(nil)},
		"target is the newest":   {target: "16.4.6", releases: next(nil)},
		"only the target's line": {releases: freshness.CandidatePackage{Complete: true, Releases: releases{"15.5.31": release("2026-12-01"), "15.6.0": release("2026-12-02")}}},
		"no publish time":        {releases: next(releases{"17.0.0": release("")}), reason: "list_incomplete"},
		"deprecation unknown":    {releases: next(releases{"17.0.0": with(release("2026-12-11"), func(r *freshness.CandidateRelease) { r.Deprecated = nil })}), reason: "list_incomplete"},
		"identity unknown":       {releases: next(releases{"17.0.0": with(release("2026-12-11"), func(r *freshness.CandidateRelease) { r.EligibilityUnknown = "release_identity_unverified" })}), reason: "list_incomplete"},
		"unknown, same line":     {target: "16.4.6", releases: next(releases{"16.4.7": release("")})},
		"incomplete":             {releases: freshness.CandidatePackage{Releases: releases{"16.4.6": release("2026-12-10")}}, reason: "list_incomplete"},
		"not captured":           {releases: freshness.CandidatePackage{Complete: true}, reason: "not_captured"},
		"none eligible":          {releases: freshness.CandidatePackage{Complete: true, Releases: releases{"16.5.0": release("2026-12-23")}}, reason: "no_eligible_release"},
		"advisory covers it":     {releases: covering(next(nil)), want: "16.4.6", affected: &yes},
		"no advisory covers it":  {releases: covering(next(releases{"16.4.7": release("2026-12-11")})), want: "16.4.7", affected: &no},
		"PHP": {ecosystem: "php", target: "6.4.10", releases: freshness.CandidatePackage{Complete: true, Releases: releases{
			"6.4.10": {}, "8.2.0": {}, "8.3.0-BETA1": {}}}, want: "8.2.0"},
		"Python": {ecosystem: "python", target: "5.2", releases: freshness.CandidatePackage{Complete: true, Releases: releases{
			"5.2": {}, "6.1": {}, "6.2": {Ineligible: "yanked"}, "7.0a1": {}}}, want: "6.1"},
		"Python, unknown files": {ecosystem: "python", target: "5.2", releases: freshness.CandidatePackage{Complete: true, Releases: releases{
			"6.1": {EligibilityUnknown: "artifact_status_unknown"}}}, reason: "list_incomplete"},
	} {
		t.Run(name, func(t *testing.T) {
			ecosystem, target, floor := tc.ecosystem, tc.target, tc.floor
			if ecosystem == "" {
				ecosystem = "npm"
			}
			if target == "" {
				target = "15.5.31"
			}
			if floor == 0 {
				floor = 24 * time.Hour
			}
			pkg := map[string]string{"npm": "next", "php": "symfony/http-kernel", "python": "django"}[ecosystem]
			snapshot := freshness.CandidateSnapshot{Packages: map[string]freshness.CandidatePackage{pkg: tc.releases}}
			if ecosystem != "npm" {
				registry := map[string]string{"php": "composer", "python": "python"}[ecosystem]
				snapshot = freshness.CandidateSnapshot{Registries: map[string]freshness.CandidatePackage{freshness.RegistryCandidateKey(registry, pkg): tc.releases}}
			}
			l := &supportList{bundle: bundle{Manifest: manifest{Projects: []projectRun{{}}}, support: embeddedSupport(),
				candidates: &candidateEvidence{assessedAt: supportTime, floor: floor, snapshot: snapshot}},
				project: model.Project{Ecosystem: ecosystem}, at: supportTime}
			row := &supportRow{PackageSupport: model.PackageSupport{Name: pkg, Version: target}, release: true, public: true}
			got := l.finish(row)
			version := ""
			if got.Newest != nil {
				version = got.Newest.Version
				if (got.Newest.Published != "") != (ecosystem == "npm") || got.Newest.Support.Status == "" {
					t.Errorf("newest %+v", got.Newest)
				}
				if !reflect.DeepEqual(got.Newest.Affected, tc.affected) {
					t.Errorf("affected %v, want %v", got.Newest.Affected, tc.affected)
				}
			}
			if version != tc.want || got.NewestReason != tc.reason {
				t.Errorf("newest %q reason %q, want %q %q", version, got.NewestReason, tc.want, tc.reason)
			}
		})
	}
	// The release age of the run decides, end to end: a line that no source lists counts by its major.
	var asked []string
	for age, want := range map[string]string{"24h": "8.0.0", "168h": "7.9.1"} {
		got := supportRows(t, supportRun(t, supportTarget(t), &asked, "--min-release-age="+age))["mongodb@2.2.36"]
		if got.Newest == nil || got.Newest.Version != want {
			t.Errorf("release age %s: newest %+v %q, want %s", age, got.Newest, got.NewestReason, want)
		}
	}
}

// TestSupportRows covers the rows of the other lockfiles.
func TestSupportRows(t *testing.T) {
	collect := func(p model.Project, pr projectRun, raw map[string][]byte) (string, []string) {
		b := bundle{Manifest: manifest{Projects: []projectRun{pr}, SupportDates: &supportDates{PublicDefaults: []string{"."}}}, Raw: raw, support: embeddedSupport()}
		l := &supportList{bundle: b, project: p, at: supportTime, byLocation: map[string]int{}}
		reason := l.collect()
		var rows []string
		for n := range l.rows {
			got := l.finish(&l.rows[n])
			unknown := ""
			if got.DirectnessUnknown {
				unknown = "?"
			}
			rows = append(rows, strings.TrimSpace(got.Name+"@"+got.Version+unknown+" "+got.Scope+" "+got.Support.Status+" "+got.Support.Reason))
		}
		slices.Sort(rows)
		return reason, rows
	}
	lock := &model.Input{Path: "lock"}
	dist := func(name string) string {
		return `"dist":{"type":"zip","url":"https://api.github.com/repos/` + name + `/zipball/0123456789012345678901234567890123456789","reference":"0123456789012345678901234567890123456789"},"source":{"type":"git","url":"https://github.com/` + name + `.git","reference":"0123456789012345678901234567890123456789"},"notification-url":"https://packagist.org/downloads/"`
	}
	composerLock := []byte(`{"packages":[{"name":"symfony/http-kernel","version":"v5.4.1",` + dist("symfony/http-kernel") + `},
		{"name":"symfony/yaml","version":"7.4.x-dev",` + dist("symfony/yaml") + `},
		{"name":"acme/deep","version":"1.0.0",` + dist("acme/deep") + `}],"packages-dev":[],"aliases":[]}`)
	php := model.Project{Dir: ".", Ecosystem: "php"}
	python := model.Project{Dir: ".", Ecosystem: "python"}
	uvLock := []byte("version = 1\nrevision = 2\nrequires-python = \">=3.12\"\n[[package]]\nname = \"app\"\nsource = { virtual = \".\" }\n" +
		"[[package]]\nname = \"django\"\nversion = \"5.2\"\nsource = { registry = \"https://pypi.org/simple\" }\n[[package]]\nname = \"member\"\nsource = { editable = \"member\" }\n")
	sanitized, _ := pythonparse.SanitizeDeclarations([]byte("[project]\nname = \"app\"\ndependencies = [\"django\", \"member\"]\n"))
	declarations, err := json.Marshal(pythonDeclarations{Manifest: sanitized})
	if err != nil {
		t.Fatal(err)
	}
	sanitized, _ = pythonparse.SanitizeDeclarations([]byte("[project]\nname = \"App\"\n[project.optional-dependencies]\nweb = [\"django\"]\nall = [\"app[web]\"]\n"))
	ownExtra, err := json.Marshal(pythonDeclarations{Manifest: sanitized})
	if err != nil {
		t.Fatal(err)
	}
	for name, tc := range map[string]struct {
		project model.Project
		run     projectRun
		raw     map[string][]byte
		reason  string
		want    []string
	}{
		"composer": {php, projectRun{Lock: lock, Composer: &model.Input{Path: "manifest"}}, map[string][]byte{"lock": composerLock,
			"manifest": []byte(`{"require":{"php":">=8.1","ext-json":"*","symfony/http-kernel":"^5.4","symfony/yaml":"*"}}`)}, "",
			[]string{"symfony/http-kernel@v5.4.1 prod supported", "symfony/yaml@7.4.x-dev prod unknown not_a_release"}},
		"composer without its manifest": {php, projectRun{Lock: lock}, map[string][]byte{"lock": composerLock}, "",
			[]string{"acme/deep@1.0.0? prod unknown no_policy", "symfony/http-kernel@v5.4.1? prod supported", "symfony/yaml@7.4.x-dev? prod unknown not_a_release"}},
		"composer, a local path package": {php, projectRun{Lock: lock}, map[string][]byte{"lock": []byte(`{"packages":[{"name":"acme/local","version":"1.0.0","dist":{"type":"path","url":"../local"}}],"packages-dev":[]}`)}, "lockfile_not_readable", nil},
		"broken lockfile":                {php, projectRun{Lock: lock}, map[string][]byte{"lock": []byte("{")}, "lockfile_not_readable", nil},
		"no lockfile":                    {model.Project{Dir: ".", Ecosystem: "npm", Status: "no_lockfile"}, projectRun{}, nil, "no_lockfile", nil},
		"not captured":                   {model.Project{Dir: ".", Ecosystem: "npm", Status: "failed"}, projectRun{}, nil, "lockfile_not_readable", nil},
		"no Python input":                {model.Project{Dir: ".", Ecosystem: "python"}, projectRun{}, nil, "no_lockfile", nil},
		"Pipfile.lock": {model.Project{Dir: ".", Ecosystem: "python"}, projectRun{Python: []pythonRun{{Source: "Pipfile.lock", Scope: "all", Snapshot: lock},
			{Source: "requirements-dev.txt", Scope: "dev"}}}, map[string][]byte{"lock": []byte(`{"_meta":{"pipfile-spec":6,"sources":[{"name":"pypi","url":"https://pypi.org/simple","verify_ssl":true}]},
			"default":{"django":{"version":"==5.2","index":"pypi"},"requests":{"git":"https://github.com/psf/requests.git","ref":"0123456789"}},"develop":{"celery":{"version":"==5.0.0","extras":["redis"],"index":"pypi"}}}`)},
			"lockfile_not_readable", []string{"celery@5.0.0? dev unknown no_policy", "django@5.2? prod supported", "requests@? prod unknown not_a_release"}},
		"requirements with spaces": {python, projectRun{Python: []pythonRun{{Source: "requirements.txt", Scope: "all", Snapshot: lock}}},
			map[string][]byte{"lock": []byte("Django == 5.2\n")}, "", []string{"django@5.2? prod supported"}},
		"uv, a member without a version": {python, projectRun{Python: []pythonRun{{Source: "uv.lock", Scope: "all", Snapshot: lock}}, PythonDeclarations: &model.Input{Path: "declarations"}},
			map[string][]byte{"lock": uvLock, "declarations": declarations}, "", []string{"django@5.2 prod supported", "member@ prod unknown not_a_release"}},
		"uv, an extra that names its own project": {python, projectRun{Python: []pythonRun{{Source: "uv.lock", Scope: "all", Snapshot: lock}}, PythonDeclarations: &model.Input{Path: "declarations"}},
			map[string][]byte{"lock": uvLock, "declarations": ownExtra}, "", []string{"django@5.2 prod supported"}},
		"uv without its pyproject.toml": {python, projectRun{Python: []pythonRun{{Source: "uv.lock", Scope: "all", Snapshot: lock}}},
			map[string][]byte{"lock": uvLock}, "", []string{"django@5.2? prod supported", "member@? prod unknown not_a_release"}},
		"npm, a folder outside the project": {model.Project{Dir: ".", Ecosystem: "npm"}, projectRun{Lock: lock}, map[string][]byte{"lock": []byte(`{"lockfileVersion":3,"packages":{
			"":{"dependencies":{"outside":"file:../outside","missing":"1.0.0"}},"node_modules/outside":{"resolved":"../outside","link":true},"../outside":{"version":"1.0.0"}}}`)}, "",
			[]string{"missing@ prod unknown not_pinned", "outside@ prod unknown not_a_release"}},
	} {
		t.Run(name, func(t *testing.T) {
			reason, rows := collect(tc.project, tc.run, tc.raw)
			if reason != tc.reason || !slices.Equal(rows, tc.want) {
				t.Errorf("reason %q rows\n%s\nwant %q\n%s", reason, strings.Join(rows, "\n"), tc.reason, strings.Join(tc.want, "\n"))
			}
		})
	}
}

// TestSupportFixOfParent: npm names one release of the direct parent, which is no upgrade for a
// workspace member that already has a newer one.
func TestSupportFixOfParent(t *testing.T) {
	postcss := model.Library{Name: "postcss", Version: "8.4.31", Fix: model.Fix{Package: "next", Target: "15.5.31"}}
	for installed, want := range map[string][]int{"13.4.19 16.4.6": {1, 0}, "16.4.6": {1}} {
		l := &supportList{project: model.Project{Ecosystem: "npm", Libraries: []model.Library{postcss}}}
		for _, version := range strings.Fields(installed) {
			l.add("next", version, "prod", true, true, false)
		}
		l.fixes()
		for i, n := range want {
			if len(l.rows[i].Proposed) != n {
				t.Errorf("installed %s: next %s has %+v, want %d", installed, l.rows[i].Version, l.rows[i].Proposed, n)
			}
		}
	}
}

// TestSupportIndexAboveProject: uv reads the pyproject.toml files above a project too, also those
// above the audited folder.
func TestSupportIndexAboveProject(t *testing.T) {
	top := t.TempDir()
	put(t, filepath.Join(top, "services", "api", "requirements.txt"), []byte("Django==5.2\n"))
	env := supportEnv(supportTime)
	env.publicPyPIDefaults = func(string) bool { return true }
	check := func(want bool) {
		t.Helper()
		for dir, target := range map[string]string{"services/api": top, "api": filepath.Join(top, "services"), ".": filepath.Join(top, "services", "api")} {
			b := bundle{Manifest: manifest{Projects: []projectRun{{Project: model.Project{Dir: dir, Ecosystem: "python"}, Python: []pythonRun{{Source: "requirements.txt"}}}}}}
			b.captureSupportDates(target, env, supportTime)
			if got := slices.Equal(b.Manifest.SupportDates.PublicDefaults, []string{dir}); got != want {
				t.Errorf("project %s: public index %t, want %t", dir, got, want)
			}
		}
	}
	check(true)
	put(t, filepath.Join(top, "pyproject.toml"), []byte("[project]\nname = \"top\"\nversion = \"1\"\n"))
	check(true)
	put(t, filepath.Join(top, "pyproject.toml"), []byte("[[tool.uv.index]]\nurl = \"https://pypi.internal.example/simple\"\n"))
	check(false)
}

// TestSupportPythonFixSpelling: the finding has the normal form of the pinned version.
func TestSupportPythonFixSpelling(t *testing.T) {
	policy := func(installed, reported string) []model.ProposedVersion {
		l := &supportList{project: model.Project{Ecosystem: "python", Libraries: []model.Library{{Name: "certifi", Version: reported,
			Fix: model.Fix{Target: "2022.12.7"}}}}, rows: []supportRow{{PackageSupport: model.PackageSupport{Name: "certifi", Version: installed}}}}
		l.fixes()
		return l.rows[0].Proposed
	}
	if got := policy("2022.06.15", "2022.6.15"); len(got) != 1 || got[0].Version != "2022.12.7" || got[0].Role != model.ProposedFix {
		t.Errorf("proposed %+v", got)
	}
	if got := policy("2021.5.30", "2022.6.15"); len(got) != 0 {
		t.Errorf("another version got the fix: %+v", got)
	}
}

func TestKnownPinLines(t *testing.T) {
	for line, want := range map[string]bool{"Django==5.2": true, "# note": true, "-e ./local": true, "--require-hashes": true,
		"--index-url https://pypi.org/simple": true, "--new-index https://pypi.internal.example/simple": false, "\ufeff--index-url x": false} {
		if knownPinLines([]byte("requests==2.32.3\n"+line+"\n")) != want {
			t.Errorf("%q: want %v", line, want)
		}
	}
}

// supportRecord returns a record of a run's dependencies.jsonl.
func supportRecord(t *testing.T, out, id string) depdigest.Record {
	t.Helper()
	records, err := depdigest.Decode(get(t, filepath.Join(out, dependenciesName)))
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range records {
		if r.ID == id {
			return r
		}
	}
	t.Fatalf("no record %s", id)
	return depdigest.Record{}
}

// TestSupportReport checks the words of digest.md, summary.md and report.html for the case of the
// issue and for a bundle without support dates.
func TestSupportReport(t *testing.T) {
	var asked []string
	out := supportRun(t, supportTarget(t), &asked)
	both := []string{"Status on 2026-12-23, from dates read on or after 2026-11-29.",
		"warning, security fixes ended on 2024-12-21.", "warning, security fixes end on 2027-01-31, within twelve months.",
		"That does not mean supported."}
	section := func(out, name, start, end string) string {
		t.Helper()
		_, text, found := strings.Cut(string(get(t, filepath.Join(out, name))), start)
		text, _, closed := strings.Cut(text, end)
		if !found || !closed {
			t.Fatalf("%s has no support section", name)
		}
		return strings.NewReplacer("<code>", "`", "</code>", "`").Replace(text)
	}
	sections := func(out string) map[string]string {
		return map[string]string{
			"digest.md":   section(out, "digest.md", "## Support ends within twelve months or is unknown\n", "\n## "),
			"summary.md":  section(out, "summary.md", "## Support dates\n", "\n## "),
			"report.html": section(out, "report.html", `<h2>Support dates</h2>`, "</section>"),
		}
	}
	for name, text := range sections(out) {
		for _, want := range append(both, "Newest release, on another line: `16.") {
			if !strings.Contains(text, want) {
				t.Errorf("%s does not say %q:\n%s", name, want, text)
			}
		}
		// The proposed release is not the lowest one with a fix, so only the files with the recommendations name it.
		if proposed := strings.Contains(text, "Proposed `15.5.31`: "); proposed != (name != "report.html") {
			t.Errorf("%s has the support of the proposed release: %t", name, proposed)
		}
	}
	if text := sections(out)["digest.md"]; !strings.Contains(text, "is unknown, which does not mean supported: `mongodb`") {
		t.Errorf("digest.md does not name mongodb as unknown:\n%s", text)
	}
	clean := supportTarget(t)
	for _, name := range []string{"all", "prod"} {
		writeJSON(t, filepath.Join(clean, name+".json"), map[string]any{"auditReportVersion": 2, "vulnerabilities": map[string]any{},
			"metadata": map[string]any{"vulnerabilities": map[string]int{"total": 0}}})
		put(t, filepath.Join(clean, name+".exit"), []byte("0\n"))
	}
	for name, text := range sections(supportRun(t, clean, &asked)) {
		if !strings.Contains(text, "`next` `13.4.19`: warning, security fixes ended on 2024-12-21.") || !strings.Contains(text, "7 other direct dependencies: the end is unknown.") {
			t.Errorf("%s of a run without findings:\n%s", name, text)
		}
	}
	// Beside an incomplete Python project the section says which dates are missing.
	fakeTools(t)
	pythonTool(t, "pip-audit", "2.10.1", "", []byte(`{"dependencies":[{"name":"django","version":"5.2","vulns":[]}],"fixes":[]}`), 0)
	target, partial := t.TempDir(), filepath.Join(t.TempDir(), "out")
	put(t, filepath.Join(target, "requirements.txt"), []byte("Django==5.2\nrequests>=2\n"))
	env := supportEnv(supportTime)
	env.publicPyPIDefaults = func(string) bool { return true }
	env.packageTransport = adviceTransport(noAdvisoryLookup)
	expect(t, 3, ownEnv(t, env), "run", "--target", target, "--out", partial, "--no-input", "--ecosystems", "python")
	for name, text := range sections(partial) {
		if !strings.Contains(text, "1 installed package: security fixes for more than twelve months. 1 requirements line was not audited. The end of any package that it installs is unknown.") {
			t.Errorf("%s of a partly audited project:\n%s", name, text)
		}
	}
	dropSupportDates(t, out)
	old := filepath.Join(t.TempDir(), "old")
	expect(t, 0, supportEnv(supportTime), "ingest", "--raw", filepath.Join(out, "raw"), "--out", old)
	for name, text := range sections(old) {
		if !strings.Contains(text, model.SupportNotRecorded) || strings.Contains(text, "`next`") {
			t.Errorf("%s of a bundle without support dates:\n%s", name, text)
		}
	}
}

func TestSupportRecords(t *testing.T) {
	var asked []string
	out := supportRun(t, supportTarget(t), &asked)
	next := supportRecord(t, out, "dep:package.json:next")
	if next.Support == nil || next.Support.Installed.Until != "2024-12-21" || next.Support.Installed.Status != "ended" ||
		next.Support.Target == nil || next.Target.Version != "15.5.31" || next.Support.Target.Until != "2027-01-31" || next.Support.Target.Status != "ending" {
		t.Errorf("next: %+v", next.Support)
	}
	if got := supportRecord(t, out, "dep:package.json:mongodb").Support; got == nil || got.Installed.Reason != "no_policy" {
		t.Errorf("mongodb: %+v", got)
	}
	replay := filepath.Join(t.TempDir(), "replay")
	expect(t, 0, supportEnv(supportTime.AddDate(5, 0, 0)), "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay)
	if !bytes.Equal(get(t, filepath.Join(out, dependenciesName)), get(t, filepath.Join(replay, dependenciesName))) {
		t.Error("the replay wrote other records")
	}
	dropSupportDates(t, out)
	old := filepath.Join(t.TempDir(), "old")
	expect(t, 0, supportEnv(supportTime), "ingest", "--raw", filepath.Join(out, "raw"), "--out", old)
	if bytes.Contains(get(t, filepath.Join(old, dependenciesName)), []byte(`"support"`)) {
		t.Error("records of a bundle without support dates have them")
	}
}

// TestSupportRecordAlternative is the case of the issue: 15.5.31 is recommended for next, and
// 16.4.6, which alone also clears a transitive package, is its alternative. The dates decide
// neither, and a query that rebuilds the records gives the same dates.
func TestSupportRecordAlternative(t *testing.T) {
	target := supportTarget(t)
	for _, name := range []string{"all", "prod"} {
		file := filepath.Join(target, name+".json")
		var m map[string]any
		if err := json.Unmarshal(get(t, file), &m); err != nil {
			t.Fatal(err)
		}
		m["vulnerabilities"].(map[string]any)["transitive"] = map[string]any{"name": "transitive", "isDirect": false, "severity": "high", "range": "<2.0.0",
			"nodes": []string{"node_modules/transitive"}, "fixAvailable": false,
			"via": []any{map[string]any{"source": 9303, "name": "transitive", "title": "Synthetic advisory", "severity": "high", "range": "<2.0.0"}}}
		m["metadata"] = map[string]any{"vulnerabilities": map[string]int{"high": 3, "total": 3}}
		writeJSON(t, file, m)
	}
	var asked []string
	other := supportRegistry(&asked)
	registry := func(req *http.Request) (*http.Response, error) {
		one, two := map[string]string{"transitive": "1.0.0"}, map[string]string{"transitive": "2.0.0"}
		releases := map[string]map[string]map[string]string{
			"next":       {"13.4.19": one, "15.5.31": one, "16.4.6": two},
			"transitive": {"1.0.0": {}, "2.0.0": {}},
		}
		name := strings.TrimPrefix(req.URL.Path, "/")
		if releases[name] == nil {
			return other(req)
		}
		versions, times := map[string]any{}, map[string]string{}
		for version, dependencies := range releases[name] {
			versions[version] = map[string]any{"name": name, "version": version, "dependencies": dependencies,
				"dist": map[string]string{"tarball": "https://registry.npmjs.org/" + name + "/-/" + name + "-" + version + ".tgz"}}
			times[version] = "2026-11-01T08:00:00Z"
		}
		data, _ := json.Marshal(map[string]any{"name": name, "versions": versions, "time": times})
		return releaseReply(data)
	}
	bundleOf := func() string {
		fakeTools(t, "npm")
		out := filepath.Join(t.TempDir(), "out")
		env := supportEnv(supportTime)
		env.packageTransport = adviceTransport(registry)
		expect(t, 0, env, "run", "--target", target, "--out", out, "--no-input", "--sources", "osv", "--remediation-facts")
		return out
	}
	out := bundleOf()
	next := supportRecord(t, out, "dep:package.json:next")
	if next.Target == nil || next.Target.Version != "15.5.31" || len(next.Alternatives) != 1 || next.Alternatives[0].Target != "16.4.6" {
		t.Fatalf("next: %+v, alternatives %+v", next.Target, next.Alternatives)
	}
	if want := (model.Support{Status: "ending", Line: "16", Until: "2027-10-22", Source: "https://endoflife.date/nextjs", Checked: "2026-12-23"}); next.Alternatives[0].Support == nil || *next.Alternatives[0].Support != want {
		t.Errorf("alternative: %+v, want %+v", next.Alternatives[0].Support, want)
	}

	// A bundle without the records file is rebuilt from the saved snapshot, which is checked.
	stored, err := depdigest.EncodeRecord(next)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(out, dependenciesName)); err != nil {
		t.Fatal(err)
	}
	editSupportRun(t, out, func(m map[string]any) { delete(m, "dependencies") })
	query := []string{"query", "dep", "dep:package.json:next", "--bundle", out}
	if got := expect(t, 0, supportEnv(supportTime.AddDate(5, 0, 0)), query...); !strings.HasPrefix(got.stdout, string(stored)+"\n") {
		t.Errorf("query: %s\nwant %s", got.stdout, stored)
	}
	editSupportRun(t, out, func(m map[string]any) { m["support_dates"].(map[string]any)["sha256"] = strings.Repeat("0", 64) })
	expect(t, 3, supportEnv(supportTime), query...)

	// Other dates: line 15 has ended, and 16 is supported for years.
	useSupport(t, loadSupport(t, func(s string) string {
		s = strings.Replace(s, `"line":"16","until":"2027-10-22"`, `"line":"16","until":"2036-10-22"`, 1)
		return strings.Replace(s, `"line":"15","until":"2027-01-31"`, `"line":"15","until":"2025-01-31"`, 1)
	}))
	changed := supportRecord(t, bundleOf(), "dep:package.json:next")
	if changed.Support.Target.Status != "ended" || changed.Alternatives[0].Support.Status != "supported" {
		t.Fatalf("the other dates were not used: %+v", changed)
	}
	for _, r := range []*depdigest.Record{&next, &changed} {
		r.Support, r.Alternatives[0].Support = nil, nil
	}
	if !reflect.DeepEqual(next, changed) {
		t.Errorf("the dates changed the record: %+v\nwant %+v", changed, next)
	}
}
