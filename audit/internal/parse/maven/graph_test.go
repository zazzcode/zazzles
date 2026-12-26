package maven

import (
	"path/filepath"
	"testing"
)

func TestMavenScopeRule(t *testing.T) {
	f := loadFixture(t, filepath.Join("testdata", "cases", "scope-rows"))
	for _, module := range []string{"s1", "s2", "s3", "s4", "s5", "s6", "s7", "s8", "s9"} {
		graph, _ := f.mustResolve(t, module+"/pom.xml")
		want := f.mavenResult(t, module)
		if len(want.packages) == 0 {
			t.Fatalf("%s: Maven's tree is empty", module)
		}
		for key, scope := range want.packages {
			if got := packagesOf(graph)[key]; got != scope {
				t.Errorf("%s: %s is %q, Maven says %q", module, key, got, scope)
			}
		}
		if module == "s8" || module == "s9" {
			if p, _ := findNode(graph, "t.cases.scopes:p"); p.Scope != "compile" {
				t.Errorf("%s: p is %q", module, p.Scope)
			}
		}
	}
}
