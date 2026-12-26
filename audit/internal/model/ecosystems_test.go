package model

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestNodeEcosystems(t *testing.T) {
	if NodeLockEcosystem("bun.lock") != "" || NodeLockEcosystem("") != "" {
		t.Error("NodeLockEcosystem names a lockfile Audit does not read")
	}
	for _, test := range []struct {
		ecosystem     string
		node, keyed   bool
		lock, osv, pu string
	}{
		{"npm", true, false, "package-lock.json", "npm", "npm"},
		{"pnpm", true, true, "pnpm-lock.yaml", "npm", "npm"},
		{"yarn", true, true, "yarn.lock", "npm", "npm"},
		{"python", false, false, "", "PyPI", "pypi"},
		{"php", false, false, "", "Packagist", "composer"},
		{"bun", false, false, "", "", ""},
		{"", false, false, "", "", ""},
	} {
		if got := NodeEcosystem(test.ecosystem); got != test.node {
			t.Errorf("NodeEcosystem(%q) = %v", test.ecosystem, got)
		}
		if got := KeyedLayout(test.ecosystem); got != test.keyed {
			t.Errorf("KeyedLayout(%q) = %v", test.ecosystem, got)
		}
		if got := NodeLockName(test.ecosystem); got != test.lock {
			t.Errorf("NodeLockName(%q) = %q", test.ecosystem, got)
		}
		if test.lock != "" && NodeLockEcosystem(test.lock) != test.ecosystem {
			t.Errorf("NodeLockEcosystem(%q) = %q", test.lock, NodeLockEcosystem(test.lock))
		}
		if got := OSVEcosystem(test.ecosystem); got != test.osv {
			t.Errorf("OSVEcosystem(%q) = %q", test.ecosystem, got)
		}
		if got := PackageURLType(test.ecosystem); got != test.pu {
			t.Errorf("PackageURLType(%q) = %q", test.ecosystem, got)
		}
	}
}

// The table gives what the helpers and lists gave before it. The values are written out, so that a
// changed cell fails here.
func TestEcosystemTableKeepsValues(t *testing.T) {
	type values struct {
		node, keyed, composer, known bool
		lock, toolLock, osv, purl    string
		manifest, feed, registry     string
		keepsFailed                  bool
	}
	for name, want := range map[string]values{
		"npm":    {true, false, false, true, "package-lock.json", "package-lock.json", "npm", "npm", "package.json", "npm", "npm registry", false},
		"pnpm":   {true, true, false, true, "pnpm-lock.yaml", "pnpm-lock.yaml", "npm", "npm", "package.json", "npm", "npm registry", false},
		"yarn":   {true, true, false, true, "yarn.lock", "", "npm", "npm", "package.json", "npm", "npm registry", true},
		"python": {false, false, false, true, "", "", "PyPI", "pypi", "requirements.txt", "pip", "PyPI", true},
		"php":    {false, false, true, true, "", "", "Packagist", "composer", "composer.json", "composer", "Packagist", true},
		"maven":  {false, false, false, true, "", "", "Maven", "maven", "pom.xml", "", "", true},
		"gradle": {false, false, false, true, "", "", "Maven", "maven", "build.gradle", "", "", true},
		// "composer" names a tool and graph nodes, never a project.
		"composer": {toolLock: "composer.lock"},
		"bun":      {known: true, manifest: "package.json"},
		"go":       {known: true}, "rust": {known: true}, "ruby": {known: true}, "jvm": {known: true}, "dotnet": {known: true},
		"": {}, "zz-unknown": {}, "pip-audit": {}, "osv-scanner": {},
	} {
		row := EcosystemOf(name)
		got := values{NodeEcosystem(name), KeyedLayout(name), ComposerEcosystem(name), AuditEcosystemKnown(name),
			NodeLockName(name), ToolLockName(name), OSVEcosystem(name), PackageURLType(name),
			row.Manifest, row.Feed, row.Registry, row.KeepsFailed}
		if got != want {
			t.Errorf("%q:\n got %+v\nwant %+v", name, got, want)
		}
	}
	tools := map[string]string{"npm": "npm: npm audit", "pnpm": "pnpm: pnpm audit", "yarn": "osv-scanner: ", "python": "pip-audit osv-scanner: ", "php": "composer: composer audit", "maven": "osv-scanner: ", "gradle": "osv-scanner: "}
	for _, row := range Ecosystems() {
		if got, want := strings.Join(row.Tools, " ")+": "+row.AuditCommand, cmp.Or(tools[row.Name], ": "); got != want {
			t.Errorf("%s: tools and command %q, want %q", row.Name, got, want)
		}
	}
	for name, want := range map[string]bool{"npm": true, "pnpm": true, "pip-audit": true, "osv-scanner": true, "composer": true, "yarn": false, "python": false, "": false} {
		if auditTool(name) != want {
			t.Errorf("auditTool(%q) = %t", name, !want)
		}
	}
	for name, manager := range map[string]string{"package-lock.json": "npm", "pnpm-lock.yaml": "pnpm", "yarn.lock": "yarn", "composer.lock": ""} {
		if got := NodeLockEcosystem(name); got != manager {
			t.Errorf("NodeLockEcosystem(%q) = %q", name, got)
		}
	}
	for name, project := range map[string]string{"": "npm", "composer": "php", "pnpm": "pnpm", "zz-unknown": "zz-unknown"} {
		if got := ProjectEcosystem(name); got != project {
			t.Errorf("ProjectEcosystem(%q) = %q", name, got)
		}
	}
	// Every audited ecosystem reads versions as npm does, under each of its names, and so do the
	// advisory records of Go modules.
	for _, name := range []string{"npm", "pnpm", "yarn", "python", "php", "composer", "", "PyPI", "Packagist", "go", "Go"} {
		if v := VersionsOf(name); v == nil || v.Compare("1.10.0", "1.9.0") != 1 || !v.Valid("1.2.3-rc.1") || v.Valid("2.9.10.8") ||
			v.Minimum(">=1.2.3") != "1.2.3" || v.Change("1.0.0", "1.2.0") != "minor" {
			t.Errorf("%q reads versions in another way than before", name)
		}
	}
}

// The evidence of a Maven or Gradle project is an inventory, and its versions follow Maven's order. No
// other row has one.
func TestMavenRow(t *testing.T) {
	for _, row := range Ecosystems() {
		if row.Inventory != (row.Name == EcosystemMaven || row.Name == EcosystemGradle) {
			t.Errorf("%s: evidence from an inventory = %v", row.Name, row.Inventory)
		}
	}
	row := EcosystemOf(EcosystemMaven)
	if row.Display != "Maven" || !slices.Equal(row.Tools, []string{"osv-scanner"}) || row.Lockfile != "" || row.GraphName != "" {
		t.Errorf("the row of Maven: %+v", row)
	}
	if v := VersionsOf(EcosystemMaven); v != MavenVersions || VersionsOf("Maven") != v || v.Compare("5.3.9.RELEASE", "5.3.10") != -1 {
		t.Error("Maven versions are not read with Maven's scheme")
	}
	if SameRegistry(EcosystemMaven, "npm") || NPMPackages(EcosystemMaven) {
		t.Error("Maven packages have the registry of npm")
	}
	// The two rows differ in their names and in the file that describes a project.
	gradle := EcosystemOf(EcosystemGradle)
	if gradle.Display != "Gradle" || !SameRegistry(EcosystemMaven, EcosystemGradle) || !KeepsReaderFix(EcosystemGradle) || VersionsOf(EcosystemGradle) != MavenVersions {
		t.Errorf("the row of Gradle: %+v", gradle)
	}
}

func TestUnknownEcosystemIsRefused(t *testing.T) {
	for _, name := range []string{"zz-unknown", "jvm", "rust", "ruby", "dotnet", "bun"} {
		if VersionsOf(name) != nil || SameRegistry(name, name) || SameRegistry(name, "npm") || NPMPackages(name) {
			t.Errorf("%q has the versions or the registry of another ecosystem", name)
		}
	}
	if SameRegistry("", "") || !SameRegistry("npm", "yarn") || SameRegistry("npm", "php") || !NPMPackages("") || !NPMPackages("pnpm") || NPMPackages("php") {
		t.Error("a known ecosystem has another registry than before")
	}
	l := Library{Name: "left", Version: "1.0.0", Advisories: []Advisory{{IDs: []string{"GHSA-1"}, Affected: "<2.0.0", Patched: ">=2.0.0"}}}
	if fix := NodeFix(l, rangeMatch, VersionsOf("zz-unknown")); fix.Available || fix.Target != "" || fix.Change != "unknown" || len(fix.Unresolved) != 1 {
		t.Errorf("a fix was chosen: %+v", fix)
	}
}

// rangeMatch holds the ranges "<X", "<=X" and ">=A <B" closely enough for the NodeFix cases.
func rangeMatch(version, rng string) (bool, bool) {
	for part := range strings.SplitSeq(rng, "||") {
		fields := strings.Fields(part)
		ok := len(fields) > 0
		for _, f := range fields {
			switch {
			case strings.HasPrefix(f, ">="):
				ok = ok && CompareVersions(version, f[2:]) >= 0
			case strings.HasPrefix(f, "<="):
				ok = ok && CompareVersions(version, f[2:]) <= 0
			case strings.HasPrefix(f, "<"):
				ok = ok && CompareVersions(version, f[1:]) < 0
			default:
				return false, false
			}
		}
		if ok {
			return true, true
		}
	}
	return false, true
}

// NodeFix, for OSV-Scanner records whose patched range is per locked version: the highest
// patched minimum is raised to the end of any affected interval that still holds it, and an
// advisory stays unresolved only when that interval has no exclusive end.
func TestNodeFix(t *testing.T) {
	advisory := func(id, affected, patched string) Advisory {
		return Advisory{IDs: []string{id}, Affected: affected, Patched: patched, Source: "osv-scanner"}
	}
	for _, tc := range []struct {
		name       string
		version    string
		advisories []Advisory
		target     string
		unresolved []string
	}{
		{"one fix", "1.0.5", []Advisory{advisory("A", "<1.2.0", ">=1.2.0")}, "1.2.0", []string{}},
		{"highest minimum", "1.0.5", []Advisory{advisory("A", "<1.2.0", ">=1.2.0"), advisory("B", "<1.3.0", ">=1.3.0")}, "1.3.0", []string{}},
		{"no patched version", "1.0.5", []Advisory{advisory("A", "<1.2.0", ">=1.2.0"), advisory("B", ">=1.0.0", "")}, "1.2.0", []string{"B"}},
		{"target raised past a later interval", "1.0.5", []Advisory{advisory("A", "<1.2.0", ">=1.2.0"),
			advisory("B", ">=1.0.0 <1.1.0 || >=1.2.0 <1.2.5", ">=1.1.0")}, "1.2.5", []string{}},
		// The review's counter-example: B's minimum lands inside A's second interval.
		{"raised into a resolved target", "0.1.0", []Advisory{advisory("A", "<0.2.1 || >=1.0.0 <1.2.3", ">=0.2.1"),
			advisory("B", "<1.1.0", ">=1.1.0")}, "1.2.3", []string{}},
		{"raise reaches another advisory", "0.1.0", []Advisory{advisory("A", "<0.2.1 || >=1.0.0 <1.2.3", ">=0.2.1"),
			advisory("B", "<1.1.0 || >=1.2.0 <1.4.0", ">=1.1.0")}, "1.4.0", []string{}},
		{"inclusive end", "1.0.5", []Advisory{advisory("A", "<1.2.0", ">=1.2.0"),
			advisory("B", ">=1.0.0 <1.1.0 || >=1.2.0 <=1.2.5", ">=1.1.0")}, "1.2.0", []string{"B"}},
		{"open end", "1.0.5", []Advisory{advisory("A", "<1.2.0", ">=1.2.0"),
			advisory("B", ">=1.0.0 <1.1.0 || >=1.2.0", ">=1.1.0")}, "1.2.0", []string{"B"}},
		{"range not understood", "1.0.5", []Advisory{advisory("A", "<1.2.0", ">=1.2.0"), advisory("B", "~1.2", ">=1.1.0")}, "1.2.0", []string{}},
		{"nothing patched", "1.0.5", []Advisory{advisory("A", "<9.0.0", "")}, "", []string{"A"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fix := NodeFix(Library{Name: "left", Version: tc.version, Advisories: tc.advisories}, rangeMatch, VersionsOf("yarn"))
			if fix.Target != tc.target || fix.Available != (tc.target != "") || !slices.Equal(fix.Unresolved, tc.unresolved) {
				t.Fatalf("fix %+v, want target %q unresolved %v", fix, tc.target, tc.unresolved)
			}
		})
	}
}

// pnpmFixFor is pnpm's fixFor before NodeFix replaced it (audit-yarn, slice 1).
func pnpmFixFor(l Library) Fix {
	fix := Fix{Source: "tool", Change: "unknown", Unresolved: []string{}}
	for _, advisory := range l.Advisories {
		candidate := ExactMinimum(advisory.Patched)
		switch {
		case candidate == "":
			fix.Unresolved = append(fix.Unresolved, advisory.IDs[0])
		case CompareVersions(candidate, fix.Target) > 0:
			fix.Target = candidate
		}
	}
	if fix.Target != "" {
		fix.Package = l.Name
		fix.Available = true
		fix.Change = VersionChange(l.Version, fix.Target)
	}
	return fix
}

// Advisories read from pnpm audit (npm's advisory-wide patched range) get exactly the fix the
// old pnpm function gave, whatever their affected range says and whatever the matcher answers.
func TestNodeFixPNPMUnchanged(t *testing.T) {
	advisory := func(id, affected, patched string) Advisory {
		return Advisory{IDs: []string{id}, Affected: affected, Patched: patched, Source: "pnpm"}
	}
	always := func(string, string) (bool, bool) { return true, true }
	for _, tc := range []struct {
		name       string
		version    string
		advisories []Advisory
	}{
		{"one fix", "1.0.5", []Advisory{advisory("A", "<1.2.0", ">=1.2.0")}},
		{"inclusive end equals patched", "1.0.0", []Advisory{advisory("A", "<=1.2.0", ">=1.2.0")}},
		{"later interval", "1.0.5", []Advisory{advisory("A", "<1.2.0", ">=1.2.0"),
			advisory("B", ">=1.0.0 <1.1.0 || >=1.2.0 <1.2.5", ">=1.1.0")}},
		{"counter-example", "0.1.0", []Advisory{advisory("A", "<0.2.1 || >=1.0.0 <1.2.3", ">=0.2.1"),
			advisory("B", "<1.1.0", ">=1.1.0")}},
		{"no patched version", "1.0.5", []Advisory{advisory("A", "<1.2.0", ">=1.2.0"), advisory("B", ">=1.0.0", "<0.0.0")}},
		{"nothing patched", "1.0.5", []Advisory{advisory("A", "<9.0.0", "")}},
		{"range patched", "1.0.5", []Advisory{advisory("A", "<1.2.0", "^1.2.0 || >=2.0.0")}},
		{"major change", "1.0.5", []Advisory{advisory("A", "<2.0.0", ">=2.0.0")}},
		{"no advisory", "1.0.5", nil},
	} {
		l := Library{Name: "left", Version: tc.version, Advisories: tc.advisories}
		want := pnpmFixFor(l)
		for name, match := range map[string]RangeMatcher{"ranges": rangeMatch, "always": always} {
			if got := NodeFix(l, match, VersionsOf("yarn")); fmt.Sprintf("%+v", got) != fmt.Sprintf("%+v", want) {
				t.Errorf("%s/%s: NodeFix %+v, old pnpm fix %+v", tc.name, name, got, want)
			}
		}
	}
}
