package compare

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
)

const frozenExample = `{"schema_version":1,"authority":"https://registry.npmjs.org","captured_at":"2026-12-11T00:00:00Z","predicate":"npm-semver-v1","packages":{"alpha":{"coverage":"all_versions","advisories":[{"source":23,"name":"alpha","title":"Alpha advisory","url":"https://github.com/advisories/GHSA-xxxx-yyyy-zzzz","severity":"high","range":"<2.0.0"}]},"clean":{"coverage":"listed_versions","versions":["1.0.0"],"advisories":[]}}}`

const frozenLock = `{"lockfileVersion":3,"packages":{"":{"dependencies":{"clean":"*"},"devDependencies":{"alpha":"*"}},"node_modules/clean":{"version":"1.0.0","resolved":"https://registry.npmjs.org/clean/-/clean-1.0.0.tgz"},"node_modules/alpha":{"dev":true,"version":"1.0.0","resolved":"https://registry.npmjs.org/alpha/-/alpha-1.0.0.tgz"}}}`

func TestFrozenExplicitCoverage(t *testing.T) {
	c, err := ParseFrozenNPMCatalog([]byte(frozenExample))
	if err != nil {
		t.Fatal(err)
	}
	for _, scope := range []string{"all", "prod"} {
		raw, err := c.Match([]byte(frozenLock), nil, scope)
		if err != nil {
			t.Fatal(err)
		}
		replay, err := c.Match([]byte(frozenLock), nil, scope)
		if err != nil || !bytes.Equal(raw, replay) {
			t.Fatal("unstable local report")
		}
		libs, limits, err := npm.Read(raw, []byte(frozenLock), nil, scope == "prod")
		if err != nil || len(limits) != 0 || scope == "prod" && len(libs) != 0 || scope == "all" && (len(libs) != 1 || libs[0].Name != "alpha" || libs[0].Version != "1.0.0") {
			t.Fatalf("%s libraries %v limits %v err %v", scope, libs, limits, err)
		}
	}
}

func TestFrozenRejectsUnprovenEvidence(t *testing.T) {
	c, err := ParseFrozenNPMCatalog([]byte(frozenExample))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, old, new string }{
		{"uncovered package", "clean", "other"},
		{"unseen negative version", "1.0.0", "3.0.0"},
		{"shadow lock", `"packages":{`, `"Packages":{},"packages":{`},
		{"shadow scope", `"dev":true`, `"dev":true,"DEV":true`},
		{"private origin", "registry.npmjs.org", "registry.invalid"},
		{"missing resolved", "resolved", "other"},
		{"alias", `"node_modules/alpha":{`, `"node_modules/alpha":{"name":"other",`},
		{"unresolved dependency", `"clean":"*"`, `"missing":"*"`},
		{"scope conflict", `"dev":true`, `"dev":false`},
		{"missing version", `"version":"1.0.0"`, `"version":""`},
		{"orphan", `"alpha":"*"`, `"clean":"*"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if raw, err := c.Match([]byte(strings.ReplaceAll(frozenLock, tc.old, tc.new)), nil, "prod"); err == nil || raw != nil {
				t.Fatal("unproven graph produced a report")
			}
		})
	}
}
func TestFrozenCatalogHolds(t *testing.T) {
	for _, tc := range []struct{ name, old, new string }{
		{"ordinary npm report", frozenExample, `{"auditReportVersion":2,"vulnerabilities":{}}`},
		{"authority", "registry.npmjs.org", "example.org"},
		{"unsupported predicate", "<2.0.0", "* || broken"},
		{"unsupported comparator", "<2.0.0", ">>>*"},
		{"missing negatives", `,"advisories":[]`, ``},
		{"null negatives", `"advisories":[]`, `"advisories":null`},
		{"field case alias", `"coverage":"all_versions"`, `"coverage":"all_versions","Coverage":"listed_versions"`},
		{"duplicate packages", `"packages":{`, `"packages":{},"packages":{`},
		{"no listed versions", `["1.0.0"]`, `[]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ParseFrozenNPMCatalog([]byte(strings.ReplaceAll(frozenExample, tc.old, tc.new))); err == nil {
				t.Fatal("invalid coverage accepted")
			}
		})
	}
}

func TestFrozenMatchesExactCopyLocations(t *testing.T) {
	// The dev root installs alpha@1; clean carries a second production alpha@2.
	// A package-level hit must never flag the safe production copy.
	lock := strings.Replace(frozenLock, `"node_modules/clean":{"version"`, `"node_modules/clean":{"dependencies":{"alpha":"2.0.0"},"version"`, 1)
	lock = strings.TrimSuffix(lock, "}}") + `,"node_modules/clean/node_modules/alpha":{"version":"2.0.0","resolved":"https://registry.npmjs.org/alpha/-/alpha-2.0.0.tgz"}}}`
	c, err := ParseFrozenNPMCatalog([]byte(frozenExample))
	if err != nil {
		t.Fatal(err)
	}
	for _, scope := range []string{"all", "prod"} {
		raw, err := c.Match([]byte(lock), nil, scope)
		if err != nil {
			t.Fatal(err)
		}
		graph, err := npm.CopyGraph([]byte(lock), nil)
		if err != nil {
			t.Fatal(err)
		}
		exact := npm.ExactCopyAdvisories(raw, graph)
		if len(exact["node_modules/clean/node_modules/alpha"]) != 0 || scope == "all" && !slices.Equal(exact["node_modules/alpha"], []string{"npm-advisory:23"}) || scope == "prod" && len(exact) != 0 {
			t.Fatalf("%s exact copy matches: %v", scope, exact)
		}
	}
}
