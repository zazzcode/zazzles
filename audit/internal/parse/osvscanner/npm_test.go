package osvscanner

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func TestReadNPM(t *testing.T) {
	raw, err := os.ReadFile("../../../testdata/yarn/v1-basic/all.json")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := ReadNPM(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 16 {
		t.Fatalf("%d rows, want every package of the lockfile (16)", len(rows))
	}
	vulnerable := map[string][]model.Advisory{}
	for _, row := range rows {
		if row.Ecosystem != "npm" || row.Name == "" || row.Version == "" {
			t.Fatalf("row %+v", row)
		}
		if len(row.Advisories) > 0 {
			for i := range row.Advisories {
				a := &row.Advisories[i]
				if len(a.ToolRanges) == 0 || a.ToolRanges[0].Expression != a.Affected {
					t.Errorf("%s: tool ranges %+v", row.Name, a.ToolRanges)
				}
				a.ToolRanges = nil
			}
			vulnerable[row.Name+"@"+row.Version] = row.Advisories
		}
	}
	want := map[string][]model.Advisory{
		"minimist@0.0.8": {
			{IDs: []string{"CVE-2020-7598", "GHSA-vh95-rmgr-6w4m"}, Severity: "moderate", CVSS: &model.CVSS{Score: 5.6}, Source: "osv-scanner",
				Title: "Prototype Pollution in minimist", Affected: "<0.2.1 || >=1.0.0 <1.2.3", Patched: ">=0.2.1"},
			{IDs: []string{"CVE-2021-44906", "GHSA-xvch-5gv4-984h"}, Severity: "critical", CVSS: &model.CVSS{Score: 9.8}, Source: "osv-scanner",
				Title: "Prototype Pollution in minimist", Affected: "<0.2.4 || >=1.0.0 <1.2.6", Patched: ">=0.2.4"},
		},
		"minimist@1.2.5": {
			{IDs: []string{"CVE-2021-44906", "GHSA-xvch-5gv4-984h"}, Severity: "critical", CVSS: &model.CVSS{Score: 9.8}, Source: "osv-scanner",
				Title: "Prototype Pollution in minimist", Affected: "<0.2.4 || >=1.0.0 <1.2.6", Patched: ">=1.2.6"},
		},
	}
	if !reflect.DeepEqual(vulnerable, want) {
		t.Fatalf("advisories:\n got  %+v\n want %+v", vulnerable, want)
	}
}

// npmOutput is a one-row OSV-Scanner output with one vulnerability.
func npmOutput(ecosystem, name, version, ranges string) string {
	return `{"results":[{"source":{"path":"yarn.lock","type":"lockfile"},"packages":[{"package":{"name":"` + name +
		`","version":"` + version + `","ecosystem":"` + ecosystem + `","commit":"0123456789abcdef0123456789abcdef01234567"},` +
		`"groups":[{"ids":["GHSA-aaaa-bbbb-cccc"],"aliases":["GHSA-aaaa-bbbb-cccc","CVE-2026-0001"],"max_severity":"7.5"}],` +
		`"vulnerabilities":[{"id":"GHSA-aaaa-bbbb-cccc","aliases":["CVE-2026-0001"],"summary":"Example","affected":[{"package":{"ecosystem":"npm","name":"` + name +
		`"},"ranges":[` + ranges + `]}]}]}]}]}`
}

func TestReadNPMRanges(t *testing.T) {
	for _, test := range []struct {
		label, version, ranges, affected, patched string
	}{
		{"one interval", "1.0.0", `{"type":"SEMVER","events":[{"introduced":"1.0.0"},{"fixed":"1.0.4"}]}`, ">=1.0.0 <1.0.4", ">=1.0.4"},
		{"two intervals in one range", "2.1.0", `{"type":"SEMVER","events":[{"introduced":"0"},{"fixed":"1.2.0"},{"introduced":"2.0.0"},{"fixed":"2.3.1"}]}`, "<1.2.0 || >=2.0.0 <2.3.1", ">=2.3.1"},
		{"open interval", "3.0.0", `{"type":"SEMVER","events":[{"introduced":"2.0.0"}]}`, ">=2.0.0", ""},
		{"last affected", "1.5.0", `{"type":"SEMVER","events":[{"introduced":"1.0.0"},{"last_affected":"1.5.0"}]}`, ">=1.0.0 <=1.5.0", ""},
		{"limit cannot be written", "1.0.0", `{"type":"SEMVER","events":[{"introduced":"1.0.0"},{"limit":"2.0.0"}]}`, "", ""},
		{"not SEMVER", "1.0.0", `{"type":"ECOSYSTEM","events":[{"introduced":"1.0.0"},{"fixed":"1.0.4"}]}`, "", ""},
		{"bad version", "1.0.0", `{"type":"SEMVER","events":[{"introduced":"1.0"},{"fixed":"1.0.4"}]}`, "", ""},
		{"no events", "1.0.0", `{"type":"SEMVER","events":[]}`, "", ""},
		{"events out of order", "1.1.0", `{"type":"SEMVER","events":[{"fixed":"1.2.0"},{"introduced":"2.0.0"},{"introduced":"0"},{"fixed":"2.3.1"}]}`, "<1.2.0 || >=2.0.0 <2.3.1", ">=1.2.0"},
	} {
		rows, err := ReadNPM([]byte(npmOutput("npm", "left", test.version, test.ranges)))
		if err != nil || len(rows) != 1 || len(rows[0].Advisories) != 1 {
			t.Fatalf("%s: %v %+v", test.label, err, rows)
		}
		a := rows[0].Advisories[0]
		if a.Affected != test.affected || a.Patched != test.patched || a.Severity != "high" ||
			!reflect.DeepEqual(a.IDs, []string{"CVE-2026-0001", "GHSA-aaaa-bbbb-cccc"}) || a.Title != "Example" {
			t.Errorf("%s: affected %q patched %q severity %q ids %q title %q; want %q %q", test.label, a.Affected, a.Patched, a.Severity, a.IDs, a.Title, test.affected, test.patched)
		}
	}
}

func TestReadNPMRejects(t *testing.T) {
	semver := `{"type":"SEMVER","events":[{"introduced":"0"},{"fixed":"1.0.4"}]}`
	for _, test := range []struct{ label, raw string }{
		{"not JSON", "{"},
		{"two results", `{"results":[{"source":{"type":"lockfile"},"packages":[]},{"source":{"type":"lockfile"},"packages":[]}]}`},
		{"not a lockfile result", `{"results":[{"source":{"type":"directory"},"packages":[]}]}`},
		{"no packages", `{"results":[{"source":{"type":"lockfile"}}]}`},
		{"vulnerable PyPI row", npmOutput("PyPI", "left", "1.0.0", semver)},
		{"vulnerable invalid version", npmOutput("npm", "left", "1.0", semver)},
		{"vulnerable invalid name", npmOutput("npm", "../left", "1.0.0", semver)},
		{"invalid advisory ID", strings.ReplaceAll(npmOutput("npm", "left", "1.0.0", semver), "GHSA-aaaa-bbbb-cccc", "bad id")},
	} {
		if _, err := ReadNPM([]byte(test.raw)); err == nil {
			t.Errorf("%s: accepted", test.label)
		}
	}
	// A git dependency is a GIT row; a vulnerable one is kept with its commit for the lockfile match.
	rows, err := ReadNPM([]byte(npmOutput("GIT", "https://example.com/owner/left", "1.0.0", semver)))
	if err != nil || len(rows) != 1 || rows[0].Commit != "0123456789abcdef0123456789abcdef01234567" || len(rows[0].Advisories) != 1 ||
		rows[0].Advisories[0].Affected != "" {
		t.Fatalf("git row: %v %+v", err, rows)
	}
	noCommit := strings.Replace(npmOutput("GIT", "https://example.com/owner/left", "1.0.0", semver), "0123456789abcdef0123456789abcdef01234567", "", 1)
	if _, err := ReadNPM([]byte(noCommit)); err == nil {
		t.Fatal("a vulnerable git row without a commit is accepted")
	}
	// Rows without vulnerabilities are listed whatever they are: they are compared, not recorded.
	clean := `{"results":[{"source":{"path":"yarn.lock","type":"lockfile"},"packages":[{"package":{"name":"left","version":"0.0.0-use.local","ecosystem":"npm"}},{"package":{"name":"https://example.com/owner/x","version":"","ecosystem":"GIT","commit":"abc"}}]}]}`
	if rows, err := ReadNPM([]byte(clean)); err != nil || len(rows) != 2 {
		t.Fatalf("clean rows: %v %+v", err, rows)
	}
}

func TestReadNPMGroups(t *testing.T) {
	// Two records of one OSV group are one advisory: IDs joined, ranges joined, the known severity kept.
	raw := `{"results":[{"source":{"path":"yarn.lock","type":"lockfile"},"packages":[{"package":{"name":"left","version":"1.1.0","ecosystem":"npm"},` +
		`"groups":[{"ids":["GHSA-aaaa-bbbb-cccc","MAL-2026-1"],"aliases":["CVE-2026-0001"],"max_severity":"9.1"}],` +
		`"vulnerabilities":[` +
		`{"id":"GHSA-aaaa-bbbb-cccc","aliases":["CVE-2026-0001"],"summary":"First","affected":[{"package":{"ecosystem":"npm","name":"left"},"ranges":[{"type":"SEMVER","events":[{"introduced":"1.0.0"},{"fixed":"1.2.0"}]}]}]},` +
		`{"id":"MAL-2026-1","aliases":["CVE-2026-0001"],"summary":"Second","affected":[{"package":{"ecosystem":"npm","name":"left"},"ranges":[{"type":"SEMVER","events":[{"introduced":"0"},{"fixed":"0.9.0"}]}]}]}` +
		`]}]}]}`
	rows, err := ReadNPM([]byte(raw))
	if err != nil || len(rows) != 1 || len(rows[0].Advisories) != 1 {
		t.Fatalf("%v %+v", err, rows)
	}
	a := rows[0].Advisories[0]
	if !reflect.DeepEqual(a.IDs, []string{"CVE-2026-0001", "GHSA-aaaa-bbbb-cccc", "MAL-2026-1"}) || a.Severity != "critical" ||
		a.Affected != "<0.9.0 || >=1.0.0 <1.2.0" || a.Patched != ">=1.2.0" || a.Title != "First" {
		t.Fatalf("merged advisory %+v", a)
	}
}

// The primary ID can belong to a record whose own range leaves the installed version out. Then
// the advisory names the record that covers the version, and its IDs stay.
func TestReadNPMCoveringRecord(t *testing.T) {
	read := func(version string) model.Advisory {
		t.Helper()
		record := func(id, title, ranges string) string {
			return `{"id":"` + id + `","aliases":["CVE-2026-0001"],"summary":"` + title + `","affected":[{"package":{"ecosystem":"npm","name":"left"},"ranges":[{"type":"SEMVER","events":[` + ranges + `]}]}]}`
		}
		raw := `{"results":[{"source":{"path":"yarn.lock","type":"lockfile"},"packages":[{"package":{"name":"left","version":"` + version + `","ecosystem":"npm"},` +
			`"groups":[{"ids":["GHSA-2222-2222-2222","GHSA-9999-9999-9999"],"aliases":["CVE-2026-0001"],"max_severity":"7.5"}],"vulnerabilities":[` +
			record("GHSA-2222-2222-2222", "Narrow", `{"introduced":"0"},{"fixed":"0.1.13"}`) + "," +
			record("GHSA-9999-9999-9999", "Wide", `{"introduced":"0"},{"fixed":"0.1.10"},{"introduced":"0.2.0"},{"fixed":"1.9.0"}`) + `]}]}]}`
		rows, err := ReadNPM([]byte(raw))
		if err != nil || len(rows) != 1 || len(rows[0].Advisories) != 1 {
			t.Fatalf("%v %+v", err, rows)
		}
		return rows[0].Advisories[0]
	}
	for _, tc := range []struct{ version, shown, title, url string }{
		{"1.2.1", "GHSA-9999-9999-9999", "Wide", "https://github.com/advisories/GHSA-9999-9999-9999"},
		{"0.1.7", "GHSA-2222-2222-2222", "Narrow", ""},
		{"0.1.11", "GHSA-2222-2222-2222", "Narrow", ""},
	} {
		a := read(tc.version)
		if a.ID() != "GHSA-2222-2222-2222" || !reflect.DeepEqual(a.IDs, []string{"CVE-2026-0001", "GHSA-2222-2222-2222", "GHSA-9999-9999-9999"}) {
			t.Errorf("%s: the IDs changed: %+v", tc.version, a)
		}
		if a.ShownID() != tc.shown || a.Title != tc.title || a.URL != tc.url {
			t.Errorf("%s: shown %s %q %q, want %+v", tc.version, a.ShownID(), a.Title, a.URL, tc)
		}
	}
}
