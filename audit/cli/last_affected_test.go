package cli

import (
	"encoding/json"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/compare"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/composer"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
	"github.com/zazzcode/zazzles/audit/internal/parse/osvscanner"
	"github.com/zazzcode/zazzles/audit/internal/parse/pnpm"
)

func pyjwtReleases(req *http.Request) (*http.Response, error) {
	parts := strings.Split(strings.Trim(req.URL.Path, "/"), "/")
	files := map[string][]map[string]any{}
	for _, v := range []string{"2.1.0", "2.10.1", "2.15.0"} {
		files[v] = []map[string]any{{"filename": "pyjwt-" + v + "-py3-none-any.whl", "requires_python": "", "yanked": false,
			"digests": map[string]string{"sha256": strings.Repeat("a", 64)}}}
	}
	document := map[string]any{"info": map[string]any{"name": "pyjwt"}, "releases": files}
	if len(parts) != 3 {
		document = map[string]any{"info": map[string]any{"name": "pyjwt", "version": parts[2], "requires_dist": []string{}}, "urls": files[parts[2]]}
	}
	data, err := json.Marshal(document)
	if err != nil {
		return nil, err
	}
	return releaseReply(data)
}

// PyJWT 2.1.0 has an advisory without a fixed release. OSV's record of the CVE names no package;
// the record of its PYSEC alias ends the range at 2.10.1.
func TestLastAffectedEndsRange(t *testing.T) {
	parallel(t)
	const cve, pysec = "CVE-2025-45768", "PYSEC-2025-183"
	setenv(t, "PATH", t.TempDir())
	setenv(t, "XDG_CONFIG_DIRS", t.TempDir())
	dir := t.TempDir()
	capture := func(name, version, vulns string, aliasStatus int) (string, *[]string) {
		target, out := filepath.Join(dir, name, "target"), filepath.Join(dir, name, "out")
		put(t, filepath.Join(target, "requirements.txt"), []byte("pyjwt=="+version+"\n"))
		exit := 1
		if vulns == "" {
			exit = 0
		}
		pythonTool(t, "pip-audit", "2.10.1", "", []byte(`{"dependencies":[{"name":"pyjwt","version":"`+version+`","vulns":[`+vulns+`]}],"fixes":[]}`), exit)
		env := testEnv()
		env.publicPyPIDefaults = func(string) bool { return true }
		var asked []string
		env.advisoryTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
			id := path.Base(req.URL.Path)
			asked = append(asked, id)
			switch {
			case id == pysec && aliasStatus != 200:
				return &http.Response{StatusCode: aliasStatus, Body: http.NoBody}, nil
			case id == cve || id == pysec:
				return releaseReply(get(t, "../testdata/enrich/osv/"+id+".json"))
			}
			return noAdvisoryLookup(req)
		})
		env.packageTransport = adviceTransport(pyjwtReleases)
		env.fetchWorkers = 1
		expect(t, 0, env, "run", "--target", target, "--out", out, "--sources", "osv", "--remediation-facts", "--no-input")
		return out, &asked
	}
	const vulns = `{"id":"PYSEC-2026-4141","fix_versions":["2.15.0"]},{"id":"` + pysec + `","aliases":["` + cve + `"],"fix_versions":[]}`
	before, asked := capture("before", "2.1.0", vulns, 200)
	after, _ := capture("after", "2.15.0", "", 200)
	if !slices.Contains(*asked, pysec) {
		t.Fatalf("the alias record was not read: %v", *asked)
	}

	library := findings(t, before).Projects[0].Libraries[0]
	want := []model.LastAffected{{ID: cve, Version: "2.10.1"}}
	if library.Fix.Target != "2.15.0" || len(library.Fix.Unresolved) != 0 || !slices.Equal(library.Fix.AboveLastAffected, want) {
		t.Fatalf("fix %+v", library.Fix)
	}
	for _, a := range library.Advisories {
		if slices.Contains(a.IDs, cve) && (a.Enrichment.OSV.ID != cve || len(a.Enrichment.OSV.Affected) != 1 || a.Enrichment.OSV.Affected[0].Record != pysec) {
			t.Fatalf("OSV evidence %+v", a.Enrichment.OSV)
		}
	}
	companion := string(get(t, filepath.Join(before, companionName)))
	if strings.Contains(companion, "inconclusive_search") || !strings.Contains(companion, `"target":"2.15.0"`) {
		t.Fatalf("no group for the package: %s", companion)
	}
	if page := reportDoc(t, before); !strings.Contains(page, "above the last affected version 2.10.1") {
		t.Fatal("the report does not give the reason")
	}
	saved := []string{"findings.json", companionName, "report.html"}
	var written []string
	for _, name := range saved {
		written = append(written, string(get(t, filepath.Join(before, name))))
	}
	expect(t, 0, testEnv(), "report", "--out", before)
	for i, name := range saved {
		if string(get(t, filepath.Join(before, name))) != written[i] {
			t.Fatalf("the replay changes %s", name)
		}
	}

	compared := expect(t, 0, testEnv(), compareArgs(before, after, "--format", "jsonl")...).stdout
	if strings.Contains(compared, "predicate_unsupported") || !strings.Contains(compared, "\\u003c=2.10.1") && !strings.Contains(compared, "<=2.10.1") {
		t.Fatalf("comparison: %s", compared)
	}

	// Without the alias record the advisory stays undecided.
	undecided, _ := capture("failed", "2.1.0", vulns, 500)
	library = findings(t, undecided).Projects[0].Libraries[0]
	if !slices.Equal(library.Fix.Unresolved, []string{cve}) || len(library.Fix.AboveLastAffected) != 0 {
		t.Fatalf("fix without the alias record %+v", library.Fix)
	}
	if compared := expect(t, 0, testEnv(), compareArgs(undecided, after, "--format", "jsonl")...).stdout; !strings.Contains(compared, "predicate_unsupported") {
		t.Fatalf("comparison without the alias record: %s", compared)
	}
}

// Only complete evidence that agrees with the audit tool settles an advisory.
func TestSettleLastAffectedEvidence(t *testing.T) {
	for _, tc := range []struct {
		name, installed, tool string
		aliases, read         []string
		settled               bool
	}{
		{"complete", "2.1.0", "<=2.10.1", []string{"BIT-example-2025-1", "CVE-2025-0001"}, []string{"CVE-2025-0001"}, true},
		{"tool range missing", "2.1.0", "", nil, nil, false},
		{"tool range holds the target", "2.1.0", "<=3.0.0", nil, nil, false},
		{"tool range unreadable", "2.1.0", "unknown", nil, nil, false},
		{"OSV leaves the installed version out", "2.11.0", "<=2.12.0", nil, nil, false},
		{"alias not read", "2.1.0", "<=2.10.1", []string{"CVE-2025-0001"}, nil, false},
		{"alias Audit cannot look up", "2.1.0", "<=2.10.1", []string{"MAL-2025-1"}, nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const id = "GHSA-2222-3333-4444"
			advisory := model.Advisory{IDs: []string{id}, ToolRanges: []model.ToolRange{{Expression: tc.tool}}, Enrichment: &model.Enrichment{Aliases: tc.aliases,
				OSV: &model.OSVDetail{ID: id, AliasRecords: tc.read, Affected: []model.OSVAffected{{Ecosystem: "npm", Package: "example",
					Ranges: []model.OSVRange{{Type: "SEMVER", Events: []model.OSVRangeEvent{{Introduced: "0"}, {LastAffected: "2.10.1"}}}}}}}}}
			f := model.Findings{Projects: []model.Project{{Ecosystem: "npm", Libraries: []model.Library{{Name: "example", Version: tc.installed,
				Advisories: []model.Advisory{advisory}, Fix: model.Fix{Package: "example", Target: "2.15.0", Unresolved: []string{id}}}}}}}
			settleLastAffected(&f)
			if fix := f.Projects[0].Libraries[0].Fix; (len(fix.Unresolved) == 0) != tc.settled || (len(fix.AboveLastAffected) == 1) != tc.settled {
				t.Fatalf("fix %+v", fix)
			}
		})
	}
	// Every advisory with the ID must leave the target out, and npm orders a prerelease within a range.
	const id = "GHSA-2222-3333-4444"
	settle := func(target string, ranges ...string) model.Fix {
		l := model.Library{Name: "example", Version: "2.1.0", Fix: model.Fix{Target: target, Unresolved: []string{id, id}}}
		for _, affected := range ranges {
			l.Advisories = append(l.Advisories, model.Advisory{IDs: []string{id}, ToolRanges: []model.ToolRange{{Expression: affected}}, Enrichment: &model.Enrichment{
				OSV: &model.OSVDetail{ID: id, Affected: []model.OSVAffected{{Ecosystem: "npm", Package: "example",
					Ranges: []model.OSVRange{{Type: "SEMVER", Events: []model.OSVRangeEvent{{Introduced: "0"}, {LastAffected: "2.10.1"}}}}}}}}})
		}
		f := model.Findings{Projects: []model.Project{{Ecosystem: "npm", Libraries: []model.Library{l}}}}
		settleLastAffected(&f)
		return f.Projects[0].Libraries[0].Fix
	}
	for _, tc := range []struct {
		target  string
		ranges  []string
		settled bool
	}{
		{"2.15.0", []string{"<=2.10.1", ">=2.0.0 <=2.9.0"}, true},
		{"2.15.0", []string{"<=2.10.1", ">=2.0.0 <=3.0.0"}, false},
		{"2.15.0", []string{">=2.0.0 <=3.0.0", "<=2.10.1"}, false},
		{"2.15.0-beta.1", []string{"<=2.10.1"}, true},
		{"2.15.0-beta.1", []string{"<=1.0.0 || >=2.0.0 <=3.0.0"}, false},
		{"2.15.0-beta.1", []string{"<2.15.0"}, false},
		{"2.10.1+build.1", []string{"<=2.9.0"}, false},
	} {
		if fix := settle(tc.target, tc.ranges...); (len(fix.Unresolved) == 0) != tc.settled || (len(fix.AboveLastAffected) == 1) != tc.settled {
			t.Errorf("target %s, tool ranges %q: fix %+v", tc.target, tc.ranges, fix)
		}
	}
	// The tool's captured Python intervals count too: beside unreadable evidence, and for a prerelease.
	for _, tc := range []struct {
		target   string
		evidence model.PythonFixEvidence
		admits   bool
	}{
		{"2.15.0", model.PythonFixEvidence{Intervals: []model.PythonInterval{{Introduced: "0"}}}, false},
		{"2.15.0", model.PythonFixEvidence{Intervals: []model.PythonInterval{{Introduced: "0"}}, Incomplete: true}, false},
		{"2.15.0", model.PythonFixEvidence{Affected: []string{"2.15.0"}, Incomplete: true}, false},
		{"2.15.0rc1", model.PythonFixEvidence{Intervals: []model.PythonInterval{{Introduced: "0", End: "2.15.0", Close: "fixed"}}}, false},
		{"2.15.0", model.PythonFixEvidence{Intervals: []model.PythonInterval{{Introduced: "0", End: "2.10.1", Close: "last_affected"}}, Incomplete: true}, true},
	} {
		if got := toolRangeAdmits(versionPolicy("python"), model.Advisory{ToolRanges: []model.ToolRange{{Python: &tc.evidence}}}, tc.target); got != tc.admits {
			t.Errorf("target %s, tool evidence %+v: admits %t, want %t", tc.target, tc.evidence, got, tc.admits)
		}
	}
	// Only pip-audit has no range to give.
	for source, admits := range map[string]bool{"pip-audit": true, "osv-scanner": false} {
		if got := toolRangeAdmits(versionPolicy("python"), model.Advisory{Source: source}, "2.15.0"); got != admits {
			t.Errorf("%s without a range: admits %t, want %t", source, got, admits)
		}
	}
}

// The tool's range is what all its records say about the advisory, also a record that stands at
// another installed version, that no installed version matches or that findings.json leaves out.
func TestToolRangesOfEveryRecord(t *testing.T) {
	npmAudit := func(second string) ([]model.Library, error) {
		via := func(source, affected string) string {
			return `{"source":` + source + `,"name":"example","title":"t","severity":"high","url":"https://github.com/advisories/GHSA-2222-3333-4444","range":"` + affected + `"}`
		}
		libraries, _, err := npm.Read([]byte(`{"auditReportVersion":2,"vulnerabilities":{"example":{"name":"example","severity":"high","isDirect":true,"via":[`+
			via("1", "<=2.10.1")+`,`+via("2", second)+`],"effects":[],"range":"*","nodes":["node_modules/a/node_modules/example","node_modules/example"],"fixAvailable":true}},"metadata":{"vulnerabilities":{"high":1}}}`),
			[]byte(`{"lockfileVersion":3,"packages":{"":{"dependencies":{"a":"1.0.0","example":"^2.1.0"}},"node_modules/a":{"version":"1.0.0","dependencies":{"example":"2.13.0-beta.1"}},"node_modules/a/node_modules/example":{"version":"2.13.0-beta.1"},"node_modules/example":{"version":"2.1.0"}}}`), nil, false)
		return libraries, err
	}
	pnpmAudit := func(second string) ([]model.Library, error) {
		record := func(id, version, affected string) string {
			return `"` + id + `":{"id":` + id + `,"module_name":"example","title":"t","severity":"high","github_advisory_id":"GHSA-2222-3333-4444","vulnerable_versions":"` + affected +
				`","findings":[{"version":"` + version + `","paths":[".>example"]}]}`
		}
		libraries, _, err := pnpm.Read([]byte(`{"advisories":{` + record("1", "2.1.0", "<=2.10.1") + `,` + record("2", "2.13.0", second) + `},"metadata":{"vulnerabilities":{"high":2}}}`))
		return libraries, err
	}
	composerAudit := func(rows ...string) ([]model.Library, error) {
		return composer.Read([]byte(`{"advisories":{"acme/example":[`+strings.Join(rows, ",")+`]},"abandoned":[]}`), map[string]string{"acme/example": "2.1.0"}, nil, nil).Libraries, nil
	}
	ignoring := func(ignored string) ([]model.Library, error) {
		return composer.Read([]byte(`{"advisories":{"acme/example":[{"advisoryId":"PKSA-1","packageName":"acme/example","affectedVersions":"<=2.10.1","cve":"CVE-2025-0001"}]},"ignored-advisories":`+ignored+`,"abandoned":[]}`),
			map[string]string{"acme/example": "2.1.0"}, nil, nil).Libraries, nil
	}
	ignoredRow := func(id, affected string) string {
		return `{"acme/example":[{"advisoryId":"` + id + `","packageName":"acme/example","affectedVersions":"` + affected + `","cve":"CVE-2025-0001","ignoreReason":null}]}`
	}
	composerRow := func(id, affected string) string {
		return `{"advisoryId":"` + id + `","packageName":"acme/example","affectedVersions":"` + affected + `","title":"t","severity":"high"}`
	}
	osvAudit := func(ecosystem, kind, second string) []byte {
		row := func(version, id, events string) string {
			return `{"package":{"name":"example","version":"` + version + `","ecosystem":"` + ecosystem + `"},"vulnerabilities":[{"id":"` + id + `","aliases":["CVE-2025-0001"],"affected":[{"package":{"ecosystem":"` + ecosystem +
				`","name":"example"},"ranges":[{"type":"` + kind + `","events":[` + events + `]}]}]}]}`
		}
		return []byte(`{"results":[{"source":{"path":"lock","type":"lockfile"},"packages":[` +
			row("2.1.0", "GHSA-2222-3333-4444", `{"introduced":"0"},{"last_affected":"2.10.1"}`) + `,` + row("2.13.0", "GHSA-5555-6666-7777", second) + `]}]}`)
	}
	yarnAudit := func(second string) ([]model.Library, error) {
		rows, err := osvscanner.ReadNPM(osvAudit("npm", "SEMVER", second))
		var libraries []model.Library
		for _, row := range rows {
			libraries = append(libraries, model.Library{Name: row.Name, Version: row.Version, Advisories: row.Advisories})
		}
		return libraries, err
	}
	pythonAudit := func(second string) ([]model.Library, error) {
		return osvscanner.Read(osvAudit("PyPI", "ECOSYSTEM", second), nil, "uv.lock")
	}
	const ends, open = `{"introduced":"2.12.0"},{"last_affected":"2.14.0"}`, `{"introduced":"2.12.0"}`
	long := strings.Repeat(">=1.0.0,<1.0.1|", 70)
	for _, tc := range []struct {
		name, ecosystem string
		read            func() ([]model.Library, error)
		admits          bool
	}{
		{"npm, a record that ends", "npm", func() ([]model.Library, error) { return npmAudit(">=2.12.0 <=2.14.0") }, true},
		{"npm, a record that findings leave out", "npm", func() ([]model.Library, error) { return npmAudit(">=2.12.0") }, false},
		{"pnpm, a record that ends", "npm", func() ([]model.Library, error) { return pnpmAudit(">=2.12.0 <=2.14.0") }, true},
		{"pnpm, a record at another version", "npm", func() ([]model.Library, error) { return pnpmAudit(">=2.12.0") }, false},
		{"Composer, one record", "php", func() ([]model.Library, error) { return composerAudit(composerRow("PKSA-1", "<=2.10.1")) }, true},
		{"Composer, a second record with the ID", "php", func() ([]model.Library, error) {
			return composerAudit(composerRow("PKSA-1", "<=2.10.1"), composerRow("PKSA-1", ">=2.12.0"))
		}, false},
		{"Composer, a record without an ID", "php", func() ([]model.Library, error) {
			return composerAudit(composerRow("PKSA-1", "<=2.10.1"), composerRow("", ">=2.12.0"))
		}, false},
		{"Composer, a range that findings shorten", "php", func() ([]model.Library, error) { return composerAudit(composerRow("PKSA-1", long+">=2.0.0")) }, false},
		{"Composer, nothing ignored", "php", func() ([]model.Library, error) { return ignoring(`[]`) }, true},
		{"Composer, an ignored alias that ends", "php", func() ([]model.Library, error) { return ignoring(ignoredRow("PKSA-2", "<2.11.0")) }, true},
		{"Composer, an ignored alias", "php", func() ([]model.Library, error) { return ignoring(ignoredRow("PKSA-2", ">=2.12.0")) }, false},
		{"Composer, an ignored record without an ID", "php", func() ([]model.Library, error) { return ignoring(ignoredRow("", ">=2.12.0")) }, false},
		{"Composer, ignored records that cannot be read", "php", func() ([]model.Library, error) { return ignoring(`"PKSA-2"`) }, false},
		{"Yarn, a record that ends", "yarn", func() ([]model.Library, error) { return yarnAudit(ends) }, true},
		{"Yarn, an alias at another version", "yarn", func() ([]model.Library, error) { return yarnAudit(open) }, false},
		{"Python, a record that ends", "python", func() ([]model.Library, error) { return pythonAudit(ends) }, true},
		{"Python, an alias at another version", "python", func() ([]model.Library, error) { return pythonAudit(open) }, false},
	} {
		libraries, err := tc.read()
		i := slices.IndexFunc(libraries, func(l model.Library) bool { return l.Version == "2.1.0" })
		if err != nil || i < 0 {
			t.Fatalf("%s: %+v, %v", tc.name, libraries, err)
		}
		if got := toolRangeAdmits(versionPolicy(tc.ecosystem), libraries[i].Advisories[0], "2.15.0"); got != tc.admits {
			t.Errorf("%s: admits %t, want %t: %+v", tc.name, got, tc.admits, libraries[i].Advisories[0])
		}
	}
}

// The order of the records does not matter, at one installed version or at several.
func TestToolRangesInAnyOrder(t *testing.T) {
	library := func(version, id, end string) model.Library {
		interval := model.PythonInterval{Introduced: "0", End: end, Close: "last_affected"}
		return model.Library{Name: "example", Version: version, Advisories: []model.Advisory{{IDs: []string{"CVE-2025-0001", id},
			ToolRanges: []model.ToolRange{{Python: &model.PythonFixEvidence{Intervals: []model.PythonInterval{interval}}}}}}}
	}
	for _, second := range []string{"2.1.0", "2.2.0"} {
		for _, ends := range [][2]string{{"2.10.1", "3.0.0"}, {"3.0.0", "2.10.1"}} {
			for _, l := range model.MergePythonLibraries([]model.Library{library("2.1.0", "GHSA-1", ends[0]), library(second, "GHSA-2", ends[1])}, "all") {
				if toolRangeAdmits(versionPolicy("python"), l.Advisories[0], "2.15.0") {
					t.Errorf("versions 2.1.0 and %s, ends %v: %s admits 2.15.0", second, ends, l.Version)
				}
			}
		}
	}
}

// A saved advisory gets the ranges back only when every copy with its name and version has them.
func TestKeepToolRangesOfEveryCopy(t *testing.T) {
	library := func(ranges ...model.ToolRange) model.Library {
		return model.Library{Name: "example", Version: "2.1.0", Advisories: []model.Advisory{{IDs: []string{"CVE-2025-0001"}, ToolRanges: ranges}}}
	}
	findings := func(libraries ...model.Library) model.Findings {
		return model.Findings{Projects: []model.Project{{Libraries: libraries}}}
	}
	known := library(model.ToolRange{Expression: "<=2.10.1"})
	for want, raw := range map[int]model.Findings{1: findings(known), 0: findings(library(), known)} {
		saved := findings(library())
		keepToolRanges(raw, &saved)
		if got := saved.Projects[0].Libraries[0].Advisories[0].ToolRanges; len(got) != want {
			t.Errorf("%d copies: ranges %+v", len(raw.Projects[0].Libraries), got)
		}
	}
}

// OSV-Scanner must give a range that can be read and that leaves the target out. A later enrich
// reads it from the raw evidence, because findings.json does not hold it.
func TestEnrichKeepsToolRange(t *testing.T) {
	const cve, pysec = "CVE-2025-45768", "PYSEC-2025-183"
	setenv(t, "PATH", t.TempDir())
	env := testEnv()
	env.advisoryTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
		if id := path.Base(req.URL.Path); id == cve || id == pysec {
			return releaseReply(get(t, "../testdata/enrich/osv/"+id+".json"))
		}
		return noAdvisoryLookup(req)
	})
	const (
		ended  = `{"type":"ECOSYSTEM","events":[{"introduced":"0"},{"last_affected":"2.10.1"}]}`
		commit = `{"type":"GIT","events":[{"introduced":"0"}]}`
	)
	vulnerability := func(id, evidence string) string {
		return `{"id":"` + id + `","affected":[{"package":{"ecosystem":"PyPI","name":"pyjwt"},` + evidence + `}]}`
	}
	for _, tc := range []struct {
		name, evidence string
		settled        bool
	}{
		{"range that ends", `"ranges":[` + ended + `]`, true},
		{"range that ends beside commits", `"ranges":[` + commit + `,` + ended + `]`, true},
		{"range without an end", `"ranges":[{"type":"ECOSYSTEM","events":[{"introduced":"0"}]}]`, false},
		{"range past the target", `"ranges":[{"type":"ECOSYSTEM","events":[{"introduced":"0"},{"last_affected":"3.0.0"}]}]`, false},
		{"only a list of versions", `"versions":["2.1.0"]`, false},
		{"list of versions in a second entry", `"ranges":[` + ended + `]},{"package":{"ecosystem":"PyPI","name":"pyjwt"},"versions":["2.1.0"]`, false},
		{"list of versions in an alias record", `"ranges":[` + ended + `]}]},{"id":"` + cve + `","aliases":["` + pysec + `"],"affected":[{"package":{"ecosystem":"PyPI","name":"pyjwt"},"versions":["2.1.0"]`, false},
		{"alias record of another package", `"ranges":[` + ended + `]}]},{"id":"` + cve + `","aliases":["` + pysec + `"],"affected":[{"package":{"ecosystem":"PyPI","name":"other"},"ranges":[` + ended + `]`, false},
		{"commits only", `"ranges":[` + commit + `],"versions":["2.1.0"]`, false},
		{"range without events beside one that ends", `"ranges":[` + ended + `,{"type":"ECOSYSTEM","events":[]}]`, false},
		{"range of an unknown type beside one that ends", `"ranges":[` + ended + `,{"type":"OTHER","events":[{"introduced":"0"}]}]`, false},
		{"unreadable range beside one that ends", `"ranges":[` + ended + `,{"type":"ECOSYSTEM","events":[{"introduced":"2.12.0"},{"fixed":"next"}]}]`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			target, out := filepath.Join(dir, "target"), filepath.Join(dir, "out")
			put(t, filepath.Join(target, "uv.lock"), []byte("version = 1\n\n[[package]]\nname = \"pyjwt\"\nversion = \"2.1.0\"\nsource = { registry = \"https://pypi.org/simple\" }\n"))
			put(t, filepath.Join(target, "osv-scanner.toml"), []byte("# config\n"))
			pythonTool(t, "osv-scanner", "2.7.1", "", []byte(`{"results":[{"source":{"path":"uv.lock","type":"lockfile"},"packages":[{"package":{"name":"pyjwt","version":"2.1.0","ecosystem":"PyPI"},"vulnerabilities":[`+
				vulnerability("PYSEC-2026-4141", `"ranges":[{"type":"ECOSYSTEM","events":[{"introduced":"0"},{"fixed":"2.15.0"}]}]`)+`,`+vulnerability(pysec, tc.evidence)+`]}]}]}`), 1)
			check := func(step string, want bool) {
				t.Helper()
				if fix := findings(t, out).Projects[0].Libraries[0].Fix; fix.Target != "2.15.0" || (len(fix.Unresolved) == 0) != want || (len(fix.AboveLastAffected) == 1) != want {
					t.Errorf("%s: fix %+v", step, fix)
				}
			}
			expect(t, 0, env, "run", "--target", target, "--out", out, "--sources", "osv", "--no-input")
			check("run", tc.settled)
			expect(t, 0, env, "enrich", "--out", out, "--sources", "osv")
			check("enrich", tc.settled)
			if err := os.RemoveAll(filepath.Join(out, "raw")); err != nil {
				t.Fatal(err)
			}
			expect(t, 0, env, "enrich", "--out", out, "--sources", "osv")
			check("enrich without raw evidence", false)
		})
	}
}

// The same holds for a Yarn project, where findings.json holds the npm range that OSV-Scanner's
// records give but not what that range leaves out.
func TestEnrichKeepsYarnRange(t *testing.T) {
	const ghsa, cve = "GHSA-2222-3333-4444", "CVE-2025-0001"
	const ended = `{"type":"SEMVER","events":[{"introduced":"0"},{"last_affected":"2.10.1"}]}`
	record := func(id, name, evidence string) string {
		return `{"id":"` + id + `","aliases":["` + ghsa + `","` + cve + `"],"affected":[{"package":{"ecosystem":"npm","name":"` + name + `"},` + evidence + `}]}`
	}
	env := testEnv()
	env.advisoryTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
		if id := path.Base(req.URL.Path); id == ghsa || id == cve {
			return releaseReply([]byte(record(id, "example", `"ranges":[`+ended+`]`)))
		}
		return noAdvisoryLookup(req)
	})
	for _, tc := range []struct {
		name, records string
		settled       bool
	}{
		{"range that ends", record(ghsa, "example", `"ranges":[`+ended+`]`), true},
		{"listed versions inside the range", record(ghsa, "example", `"ranges":[`+ended+`],"versions":["2.1.0","2.10.1"]`), true},
		{"listed version outside the range", record(ghsa, "example", `"ranges":[`+ended+`],"versions":["2.1.0","2.15.0"]`), false},
		{"list of versions in a second entry", record(ghsa, "example", `"ranges":[`+ended+`]},{"package":{"ecosystem":"npm","name":"example"},"versions":["2.1.0"]`), false},
		{"list of versions in an alias record", record(ghsa, "example", `"ranges":[`+ended+`]`) + `,` + record(cve, "example", `"versions":["2.1.0"]`), false},
		{"alias record of another package", record(ghsa, "example", `"ranges":[`+ended+`]`) + `,` + record(cve, "other", `"ranges":[`+ended+`]`), false},
		{"alias record of another package first", record(cve, "other", `"ranges":[`+ended+`]`) + `,` + record(ghsa, "example", `"ranges":[`+ended+`]`), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			target, out := filepath.Join(dir, "target"), filepath.Join(dir, "out")
			put(t, filepath.Join(target, "package.json"), []byte(`{"name":"app","private":true,"dependencies":{"example":"^2.1.0"}}`))
			put(t, filepath.Join(target, "yarn.lock"), []byte("# THIS IS AN AUTOGENERATED FILE. DO NOT EDIT THIS FILE DIRECTLY.\n# yarn lockfile v1\n\n\nexample@^2.1.0:\n  version \"2.1.0\"\n  resolved \"https://registry.yarnpkg.com/example/-/example-2.1.0.tgz#0123456789012345678901234567890123456789\"\n"))
			yarnScanner(t, []byte(`{"results":[{"source":{"path":"yarn.lock","type":"lockfile"},"packages":[{"package":{"name":"example","version":"2.1.0","ecosystem":"npm"},"vulnerabilities":[`+
				`{"id":"GHSA-5555-6666-7777","affected":[{"package":{"ecosystem":"npm","name":"example"},"ranges":[{"type":"SEMVER","events":[{"introduced":"0"},{"fixed":"2.15.0"}]}]}]},`+tc.records+`]}]}]}`), 1, "")
			check := func(step string, want bool) {
				t.Helper()
				if fix := yarnProject(t, findings(t, out)).Libraries[0].Fix; fix.Target != "2.15.0" || (len(fix.Unresolved) == 0) != want || (len(fix.AboveLastAffected) == 1) != want {
					t.Errorf("%s: fix %+v", step, fix)
				}
			}
			expect(t, 0, env, "run", "--target", target, "--out", out, "--sources", "osv", "--no-input")
			check("run", tc.settled)
			expect(t, 0, env, "enrich", "--out", out, "--sources", "osv")
			check("enrich", tc.settled)
			if err := os.RemoveAll(filepath.Join(out, "raw")); err != nil {
				t.Fatal(err)
			}
			expect(t, 0, env, "enrich", "--out", out, "--sources", "osv")
			check("enrich without raw evidence", false)
		})
	}
}

// The comparison uses the OSV range when the tool names no fixed release above the installed version.
func TestComparePythonRange(t *testing.T) {
	for fix, want := range map[string]string{"": ">=2.1.0,<=2.1.2", "2.0.6": ">=2.1.0,<=2.1.2", "2.5.0": ""} {
		a := model.Advisory{IDs: []string{"PYSEC-2026-733"}, Source: "pip-audit", Enrichment: &model.Enrichment{OSV: &model.OSVDetail{ID: "PYSEC-2026-733",
			Affected: []model.OSVAffected{{Ecosystem: "PyPI", Package: "plone", Ranges: []model.OSVRange{
				{Type: "ECOSYSTEM", Events: []model.OSVRangeEvent{{Introduced: "2.1.0"}, {LastAffected: "2.1.2"}}}}}}}}}
		if fix != "" {
			a.FixVersions = []string{fix}
		}
		p := model.Project{Ecosystem: "python", Libraries: []model.Library{{Name: "plone", Version: "2.1.1", Advisories: []model.Advisory{a}}}}
		if got := sideProject(p, compare.Evidence{}, nil).Records[0].Advisories[0].Affected; got != want {
			t.Errorf("fixed release %q: range %q, want %q", fix, got, want)
		}
		// OSV-Scanner has its own range, so the OSV range alone says nothing.
		p.Libraries[0].Advisories[0].Source = "osv-scanner"
		if got := sideProject(p, compare.Evidence{}, nil).Records[0].Advisories[0].Affected; got != "" {
			t.Errorf("fixed release %q: OSV-Scanner's own range is ignored: %q", fix, got)
		}
	}
}
