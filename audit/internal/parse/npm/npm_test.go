package npm

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// The CLI package owns the golden files. Accept its flag in the module-wide test command.
var _ = flag.Bool("update", false, "regenerate audit golden outputs")

func fixture(t *testing.T, subdir, file string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("../../../testdata/npm", subdir, file))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestNPMReader(t *testing.T) {
	lock := fixture(t, "mixed", "package-lock.json")
	libraries, _, err := Read(fixture(t, "mixed", "all.json"), lock, nil, false)
	if err != nil || len(libraries) != 3 {
		t.Fatalf("records=%d err=%v", len(libraries), err)
	}
	minimist, semver := libraries[0], libraries[1]
	if minimist.Name != "minimist" || minimist.Version != "0.0.8" || minimist.Direct ||
		len(minimist.Advisories) != 2 || minimist.Fix.Package != "mkdirp" || minimist.Fix.Target != "0.5.6" || minimist.Fix.Change != "patch" {
		t.Fatalf("minimist metadata: %+v", minimist)
	}
	if !reflect.DeepEqual(minimist.Paths[0].Chain, []string{"mkdirp", "minimist"}) ||
		!reflect.DeepEqual(libraries[2].Paths[0].Chain, []string{"yargs", "yargs-parser"}) {
		t.Fatalf("hoisted paths %+v %+v", minimist.Paths, libraries[2].Paths)
	}
	if semver.Name != "semver" || semver.Version != "7.3.7" || !semver.Direct ||
		semver.Advisories[0].IDs[0] != "GHSA-c2qf-rxjj-qqgw" {
		t.Fatalf("semver metadata: %+v", semver)
	}
	a := minimist.Advisories[0]
	if a.CVSS == nil || a.CVSS.Score != 5.6 || !strings.HasPrefix(a.CVSS.Vector, "CVSS:3.1/") ||
		!slices.Equal(a.CWE, []string{"CWE-1321"}) || a.IDs[1] != "npm-advisory:1096466" || a.Patched != "" {
		t.Fatalf("advisory mapping: %+v", a)
	}
	for _, tc := range []struct {
		file      string
		available bool
		change    string
	}{
		{"fix-true.json", true, "unknown"},
		{"fix-false.json", false, "none"},
	} {
		libraries, _, err := Read(fixture(t, "mixed", tc.file), lock, nil, false)
		if err != nil {
			t.Fatal(err)
		}
		fix := libraries[1].Fix
		if fix.Available != tc.available || fix.Change != tc.change || fix.Target != "" || len(fix.Unresolved) != 1 {
			t.Errorf("%s: %+v", tc.file, fix)
		}
	}
	libraries, limits, err := Read(fixture(t, "mixed", "all.json"), fixture(t, "mixed", "package-lock-v1.json"), nil, false)
	if err != nil || len(limits) == 0 || libraries[0].Version != "" || libraries[0].Fix.Change != "unknown" ||
		!slices.Equal(libraries[0].Paths[0].Chain, []string{"mkdirp", "minimist"}) {
		t.Fatalf("lock v1: %+v %v %v", libraries, limits, err)
	}
	raw := strings.Replace(string(fixture(t, "mixed", "all.json")), "https://github.com/advisories/GHSA-vh95-rmgr-6w4m", "https://example.org/GHSA-vh95-rmgr-6w4m", 1)
	raw = strings.Replace(raw, `"score": 5.6`, `"score": 0`, 1)
	raw = strings.Replace(raw, `"vectorString": "CVSS:3.1/AV:N/AC:H/PR:N/UI:N/S:U/C:L/I:L/A:L"`, `"vectorString": ""`, 1)
	libraries, _, err = Read([]byte(raw), lock, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range libraries[0].Advisories {
		if slices.Contains(a.IDs, "npm-advisory:1096466") && (len(a.IDs) != 1 || a.CVSS != nil) {
			t.Errorf("optional metadata was synthesized: %+v", a)
		}
	}
}

func TestNPMPaths(t *testing.T) {
	raw, lock := fixture(t, "paths", "all.json"), fixture(t, "paths", "package-lock.json")
	libraries, _, err := Read(raw, lock, nil, false)
	if err != nil || len(libraries) != 2 {
		t.Fatalf("records=%d err=%v", len(libraries), err)
	}
	a, b := libraries[0], libraries[1]
	if a.Version != "1.0.0" || a.PathCount != 7 || len(a.Paths) != 5 || a.Paths[4].Chain[0] != "parent-5" ||
		!slices.Equal(a.Advisories[0].IDs, []string{"npm-advisory:1"}) ||
		b.Version != "2.0.0" || b.PathCount != 1 || !slices.Equal(b.Paths[0].Chain, []string{"parent-7", "safe", "example"}) ||
		!slices.Equal(b.Advisories[0].IDs, []string{"npm-advisory:2"}) {
		t.Fatalf("path candidates: %+v %+v", a, b)
	}
	_, limits, err := Read([]byte(strings.Replace(string(raw), `"isDirect": false`, `"isDirect": true`, 1)), lock, nil, false)
	if err != nil || !slices.Contains(limits, "npm isDirect disagrees with the lockfile graph") {
		t.Fatalf("disagreement evidence: %v, %v", limits, err)
	}
}

func TestNPMRanges(t *testing.T) {
	for _, tc := range []struct {
		version, affected string
		match, known      bool
	}{
		{"3.1.1", "<2.0.0 || >=3.1.0 <3.2.0", true, true},
		{"2.0.0-rc.2", ">=2.0.0-rc.1 <2.0.0", true, true},
		{"1.5.0-beta.2", ">=1.0.0 <2.0.0", false, true},
		{"1.2.8", "1.2 - 1.3", true, true},
		{"0.2.1", "^0.2.0", true, true},
		{"2.1.1", "odd-range", false, false},
	} {
		if match, known := matchRange(tc.version, tc.affected); match != tc.match || known != tc.known {
			t.Errorf("%s %s = %v, %v", tc.version, tc.affected, match, known)
		}
	}
}

// npm leaves range empty on an entry that is affected only through a dependency. Such an entry
// carries no advisory of its own, so the empty range is accepted; an entry with its own advisory
// still needs one.
func TestNPMPropagationOnlyEntry(t *testing.T) {
	direct := false
	advisory := json.RawMessage(`{"source":1,"name":"ajv","title":"t","severity":"high","range":"<2.0.0","url":"https://github.com/advisories/GHSA-aaaa-bbbb-cccc"}`)
	for _, tc := range []struct {
		name string
		via  []json.RawMessage
		ok   bool
	}{
		{"propagation only", []json.RawMessage{json.RawMessage(`"fast-uri"`)}, true},
		{"own advisory", []json.RawMessage{advisory}, false},
		{"mixed", []json.RawMessage{json.RawMessage(`"fast-uri"`), advisory}, false},
		{"advisory with empty range", []json.RawMessage{json.RawMessage(`{"source":1,"name":"ajv","title":"t","severity":"high","range":""}`)}, false},
		{"empty parent name", []json.RawMessage{json.RawMessage(`""`)}, false},
		{"no via", nil, false},
	} {
		v := &vulnerability{Name: "ajv", Severity: "high", Direct: &direct, Nodes: []string{"node_modules/ajv"}, Via: tc.via, Fix: json.RawMessage("true")}
		got, err := readEntry("ajv", v, nil)
		if (err == nil) != tc.ok {
			t.Errorf("%s: err %v, want ok=%v", tc.name, err, tc.ok)
		}
		if tc.ok && len(got) != 0 {
			t.Errorf("%s: a propagation-only entry produced advisories %v", tc.name, got)
		}
	}
}
