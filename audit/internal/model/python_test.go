package model

import (
	"slices"
	"testing"
)

func TestPythonFixOrdering(t *testing.T) {
	ordered := []string{
		"1.0.dev1", "1.0a0.dev1", "1.0a1", "1.0b1", "1.0rc1", "1.0",
		"1.0+abc", "1.0+1", "1.0.post0.dev0", "1.0.post0", "2.0", "1!0.0", "2!0.0",
	}
	for i, a := range ordered {
		for _, b := range ordered[i+1:] {
			if n, ok := ComparePythonVersions(a, b); !ok || n >= 0 {
				t.Errorf("%s should sort before %s", a, b)
			}
		}
	}
	for _, pair := range [][2]string{
		{"v01.2.0", "1.2"}, {"1.0c", "1.0rc0"}, {"1.1-01", "1.1.post1"},
		{"0!1.0+ABC_002", "1+abc.2"},
	} {
		if n, ok := ComparePythonVersions(pair[0], pair[1]); !ok || n != 0 || pythonVersionKey(pair[0]) != pythonVersionKey(pair[1]) {
			t.Errorf("expected equivalent versions: %v", pair)
		}
	}
	a := Advisory{IDs: []string{"CVE-1"}, Severity: "unknown", PythonFix: &PythonFixEvidence{
		Intervals: []PythonInterval{{"0", "2.0", "fixed"}, {"3.0rc1", "4.0", "fixed"}},
	}}
	b := Advisory{IDs: []string{"GHSA-2"}, Severity: "unknown", FixVersions: []string{"3.0.post1", "4.0"}}
	lib := Library{Name: "package", Version: "1.0", Scope: "prod", Advisories: []Advisory{a, b}}
	fix := MergePythonLibraries([]Library{lib}, "all")[0].Fix
	if !fix.Available || fix.Target != "3.0.post1" || fix.Change != "unknown" ||
		!slices.Equal(fix.Unresolved, []string{"CVE-1"}) {
		t.Fatalf("candidate should retain the advisory reintroduced before it: %+v", fix)
	}
	lib.Advisories[1].FixVersions = []string{"4.0"}
	fix = MergePythonLibraries([]Library{lib}, "all")[0].Fix
	if !fix.Available || fix.Target != "4.0" || len(fix.Unresolved) != 0 {
		t.Fatalf("closing an affected interval should resolve it: %+v", fix)
	}
	lib.Advisories = []Advisory{{IDs: []string{"CVE-3"}, Severity: "unknown", FixVersions: []string{"not-a-version"}}}
	fix = MergePythonLibraries([]Library{lib}, "all")[0].Fix
	if fix.Available || len(fix.Unresolved) != 1 {
		t.Fatalf("unorderable evidence should remain unresolved: %+v", fix)
	}
}

func TestMergePythonLibraries(t *testing.T) {
	first := Library{Name: "package", Version: "1", Scope: "dev", Advisories: []Advisory{
		{IDs: []string{"CVE-1"}, Severity: "unknown"}, {IDs: []string{"PYSEC-2"}, Severity: "unknown"},
	}}
	second := Library{Name: "package", Version: "1.0", Scope: "prod", Advisories: []Advisory{
		{IDs: []string{"CVE-1", "GHSA-3", "PYSEC-2"}, Severity: "unknown"},
	}}
	other := second
	other.Version = "1.0.post1"
	rows := MergePythonLibraries([]Library{first, second, other}, "all")
	if len(rows) != 2 || rows[0].Scope != "prod" || len(rows[0].Advisories) != 1 ||
		!slices.Equal(rows[0].Advisories[0].IDs, []string{"CVE-1", "GHSA-3", "PYSEC-2"}) {
		t.Fatalf("bad version/alias reconciliation: %+v", rows)
	}
}

func TestPythonFixIgnoresIncompleteMinimum(t *testing.T) {
	lib := Library{Name: "example", Version: "1", Scope: "prod", Advisories: []Advisory{
		{IDs: []string{"CVE-1"}, Severity: "unknown", PythonFix: &PythonFixEvidence{
			Intervals: []PythonInterval{{"0", "2", "fixed"}},
		}},
		{IDs: []string{"CVE-2"}, Severity: "unknown", PythonFix: &PythonFixEvidence{
			Intervals: []PythonInterval{{"0", "50", "fixed"}}, Incomplete: true,
		}},
	}}
	fix := MergePythonLibraries([]Library{lib}, "all")[0].Fix
	if !fix.Available || fix.Target != "2" || !slices.Equal(fix.Unresolved, []string{"CVE-2"}) {
		t.Fatalf("unsupported minimum changed target: %+v", fix)
	}
}
