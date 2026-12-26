package model

import (
	"strings"
	"testing"
)

func TestInventoryLimit(t *testing.T) {
	subjects := []string{"pom.xml: 17 from java.version", "app/pom.xml: 21 from maven.compiler.release", "lib/pom.xml: 17 from maven.compiler.target"}
	for kind, want := range map[string]string{
		"registry_declarations_not_read":  "3 declarations in packages of Maven Central could not be read; what they bring in is not in the inventory",
		"repositories_not_contacted":      "3 repositories that `pom.xml` names were not contacted; only Maven Central was read",
		"profiles_not_active":             "3 profiles of the project's `pom.xml` files were not active; a build that activates one can install other packages",
		"profile_conditions_not_read":     "3 profile conditions could not be read; those profiles were left off",
		"registry_documents_not_read":     "3 packages have a POM that Maven cannot use; Maven installs such a package without its dependencies",
		"registry_not_asked_for_own_name": "3 modules of the project are required with a range, and only the project's own versions were looked at",
		"registry_profiles_not_judged":    "3 profiles in the POMs of dependencies depend on the build: its computer, its Java version or a property; a build can install other packages",
		"java_level_unknown":              "3 profiles that a JDK activates were left off; `pom.xml` states no Java level in `maven.compiler.release`, `maven.compiler.target` or `java.version`",
		"java_level":                      "profiles that a JDK activates were evaluated for Java 17, 21",
		"relocated":                       "3 packages were moved by their publisher; the inventory names the new coordinates",
		"provided":                        "3 packages have the scope `provided` or `system`: the build expects the server to supply them. They are reported as production",
		"modules_not_read":                "3 modules that only a profile lists have no file and were not read",
		"files_not_read":                  "3 parents or modules that `pom.xml` files name could not be read, for example because of a link; a parent was then looked for among the project's modules and on Maven Central, and a module was left out",
		"declarations_not_read":           "",
		"fixes_not_provided":              "3 vulnerable packages have no fix target: an advisory names a fixed version, and Maven Central lists no later stable release of the installed version's kind that clears all such advisories",
		"fixes_not_named":                 "3 vulnerable packages have no fix target: their advisories name no fixed version for the installed versions",
		"targets_not_audited":             "3 fix targets were checked only against the advisories of the installed versions; a target can have advisories of its own",
		"components_not_maven":            "3 components of the supplied inventory have no Maven package URL and were not audited",
		"packages_without_version":        "3 Maven packages of the supplied inventory were not audited: their package URLs do not name one version of a package",
		"paths_unknown":                   "3 packages are not reached from the project through the packages of the supplied inventory; they have no path, and whether the project itself needs them is not known",
		"a_later_kind":                    "3 a later kind",
	} {
		got := InventoryLimit(kind, subjects)
		if got != want {
			t.Errorf("%s: %q", kind, got)
		}
		if HasFilePath(strings.ReplaceAll(got, "`", "")) {
			t.Errorf("%s reads as a path of the machine", kind)
		}
	}
	for kind, want := range map[string]string{
		"provided":                        "1 package has ",
		"relocated":                       "1 package was moved by its publisher; ",
		"profiles_not_active":             "1 profile of ",
		"repositories_not_contacted":      "1 repository that `pom.xml` names was ",
		"registry_documents_not_read":     "1 package has a POM ",
		"registry_profiles_not_judged":    "1 profile in the POM of ",
		"registry_not_asked_for_own_name": "1 module of the project is required ",
		"modules_not_read":                "1 module that only a profile lists has ",
		"files_not_read":                  "1 parent or module that a `pom.xml` names could not be read, ",
		"fixes_not_provided":              "1 vulnerable package has ",
		"fixes_not_named":                 "1 vulnerable package has ",
		"components_not_maven":            "1 component of the supplied inventory has ",
		"packages_without_version":        "1 Maven package of ",
		"paths_unknown":                   "1 package is not reached ",
	} {
		if got := InventoryLimit(kind, subjects[:1]); !strings.HasPrefix(got, want) {
			t.Errorf("%s: %q", kind, got)
		}
	}
	if got := InventoryLimit("supplied", []string{"bom.json", "ab12"}); got != "the inventory `bom.json` was supplied by the owner, SHA-256 `ab12`; Audit cannot tell whether it belongs to this revision" {
		t.Error(got)
	}
	// Two kinds have no subject and are always worded. The others say nothing without one.
	for kind, want := range map[string]string{
		"scope_not_split": LimitSuppliedScope,
		"scope_from_mark": "the packages that the build marked with `cdx:maven:package:test` ",
		"paths_unknown":   "", "supplied": "", "java_level": "", "provided": "", "a_later_kind": "",
	} {
		if got := InventoryLimit(kind, []string{}); !strings.HasPrefix(got, want) || want == "" && got != "" {
			t.Errorf("%s: %q", kind, got)
		}
	}
	// A long list ends with the number of the subjects that it leaves out.
	many := append(make([]string, MaxSubjects), MoreSubjects(234))
	if got := InventoryLimit("components_not_maven", many); !strings.HasPrefix(got, "1234 components ") {
		t.Error(got)
	}
	if got := InventoryLimit("components_not_maven", []string{"a", MoreSubjects(234)}); !strings.HasPrefix(got, "2 components ") {
		t.Error(got)
	}
}
