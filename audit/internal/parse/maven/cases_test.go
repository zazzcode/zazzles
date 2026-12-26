package maven

import (
	"errors"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// equalCases are the cases where the result must be Maven's: the module's name in Maven's files
// and the file of the project.
var equalCases = map[string]map[string]string{
	"revision":           {"root": "pom.xml", "lib": "lib/pom.xml", "app": "app/pom.xml"},
	"relative-parent":    {"child": "child/pom.xml", "child2": "child2/pom.xml"},
	"managed-relocation": {"root": "pom.xml"},
	"system-scope":       {"root": "pom.xml", "a": "a/pom.xml", "app": "app/pom.xml"},
	"two-scopes":         {"root": "pom.xml"},
	"scope-rows": {
		"root": "pom.xml", "p": "p/pom.xml", "a": "a/pom.xml", "r": "r/pom.xml", "x": "x/pom.xml", "y": "y/pom.xml", "q": "q/pom.xml",
		"s1": "s1/pom.xml", "s2": "s2/pom.xml", "s3": "s3/pom.xml", "s4": "s4/pom.xml", "s5": "s5/pom.xml",
		"s6": "s6/pom.xml", "s7": "s7/pom.xml", "s8": "s8/pom.xml", "s9": "s9/pom.xml",
	},
	"range":              {"root": "pom.xml"},
	"optional-exclusion": {"root": "pom.xml"},
	"placeholder":        {"root": "pom.xml"},
	// The last of two declarations with one key counts, and an active profile's replaces the main part's.
	"duplicate-declaration": {"root": "pom.xml"},
	"profile-override":      {"root": "pom.xml"},
}

func loadCase(t *testing.T, name string) *fixture {
	t.Helper()
	f := loadFixture(t, filepath.Join("testdata", "cases", name))
	if *record {
		f.recordCase(t)
	}
	return f
}

func TestCases(t *testing.T) {
	for _, name := range slices.Sorted(maps.Keys(equalCases)) {
		t.Run(name, func(t *testing.T) {
			f := loadCase(t, name)
			for _, module := range slices.Sorted(maps.Keys(equalCases[name])) {
				t.Run(module, func(t *testing.T) {
					graph, limits := f.mustResolve(t, equalCases[name][module])
					equalsMaven(t, graph, f.mavenResult(t, module))
					if got := subjects(limits, LimitDeclarationsNotRead); got != nil {
						t.Errorf("left out: %q", got)
					}
				})
			}
		})
	}

	t.Run("conflict", func(t *testing.T) {
		f := loadCase(t, "conflict")
		for _, module := range []string{"a", "b", "root"} {
			graph, _ := f.mustResolve(t, map[string]string{"a": "a/pom.xml", "b": "b/pom.xml", "root": "pom.xml"}[module])
			equalsMaven(t, graph, f.mavenResult(t, module))
		}
		_, _, err := f.resolve(t, "app/pom.xml")
		var unresolvable *Unresolvable
		if !errors.As(err, &unresolvable) || unresolvable.File != "app/pom.xml" {
			t.Fatalf("error %v", err)
		}
		if !strings.Contains(unresolvable.Reason, "commons-io:commons-io") || !strings.Contains(unresolvable.Reason, "[2.11.0] [2.6]") {
			t.Errorf("the reason does not name the two ranges: %s", unresolvable.Reason)
		}
	})

	// Maven fails here: failure.txt. A child does not take the version of its parent's declaration.
	for name, file := range map[string]string{"no-version": "pom.xml", "child-no-version": "child/pom.xml"} {
		t.Run(name, func(t *testing.T) {
			graph, limits := loadCase(t, name).mustResolve(t, file)
			want := []string{file + ": declaration commons-io:commons-io: it has no version"}
			if got := subjects(limits, LimitDeclarationsNotRead); !slices.Equal(got, want) {
				t.Errorf("declarations_not_read %q", got)
			}
			if got := packagesOf(graph); !maps.Equal(got, map[string]string{"org.slf4j:slf4j-api@2.0.9": "compile"}) {
				t.Errorf("packages %v", got)
			}
		})
	}

	// The two stated differences are derived from Maven's own result, so that each is the only one.
	t.Run("managed-scope", func(t *testing.T) {
		f := loadCase(t, "managed-scope")
		graph, limits := f.mustResolve(t, "pom.xml")
		want := f.mavenResult(t, "root")
		if want.packages["commons-logging:commons-logging@1.2"] != "test" {
			t.Fatal("Maven's file does not hold the managed scope")
		}
		want.packages["commons-logging:commons-logging@1.2"] = "compile"
		equalsMaven(t, graph, want)
		if got := subjects(limits, LimitManagedNotApplied); !slices.Equal(got, []string{"pom.xml: commons-logging:commons-logging: scope"}) {
			t.Errorf("managed_not_applied %q", got)
		}
	})

	t.Run("managed-exclusion", func(t *testing.T) {
		f := loadCase(t, "managed-exclusion")
		graph, limits := f.mustResolve(t, "pom.xml")
		want := f.mavenResult(t, "root")
		if _, ok := want.packages["commons-codec:commons-codec@1.11"]; ok {
			t.Fatal("Maven's file holds the excluded package")
		}
		want.packages["commons-codec:commons-codec@1.11"] = "compile"
		want.edges = append(want.edges, "org.apache.httpcomponents:httpclient@4.5.13 > commons-codec:commons-codec@1.11")
		slices.Sort(want.edges)
		equalsMaven(t, graph, want)
		if got := subjects(limits, LimitManagedNotApplied); !slices.Equal(got, []string{"pom.xml: org.apache.httpcomponents:httpclient: exclusions"}) {
			t.Errorf("managed_not_applied %q", got)
		}
	})
}
