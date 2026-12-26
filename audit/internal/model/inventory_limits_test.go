package model

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"strconv"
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
		"fixes_not_named":                 "3 vulnerable packages have no fix target: their advisories name no fixed version in the range that holds the installed version, though some can name a fix for a later range of versions",
		"targets_not_audited":             "3 fix targets were checked only against the advisories of the installed versions; a target can have advisories of its own",
		"components_not_maven":            "3 components of the supplied inventory have no Maven package URL and were not audited",
		"packages_without_version":        "3 Maven packages of the supplied inventory were not audited: their package URLs do not name one version of a package",
		"paths_unknown":                   "3 packages are not reached from the project through the packages of the supplied inventory; they have no path, and whether the project itself needs them is not known",
		"a_later_kind":                    LimitWithoutWords + "`a_later_kind`, 3",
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

// TestMavenLimitTexts reads the kinds from the one table. A kind is worded, and it is either a gap that
// NotChecked names or it says why it leaves nothing unchecked.
func TestMavenLimitTexts(t *testing.T) {
	want := map[string]string{
		"packages_without_version":        "2 Maven packages that the supplied inventory does not name with one version",
		"registry_declarations_not_read":  "what 2 declarations in packages of Maven Central bring in, because Audit could not read them",
		"profiles_not_active":             "what 2 profiles of `pom.xml` bring in, because they were not active",
		"registry_profiles_not_judged":    "what 2 profiles in the POMs of dependencies bring in, because they depend on the build",
		"java_level_unknown":              "what 2 profiles that a JDK activates bring in, because `pom.xml` states no Java level",
		"profile_conditions_not_read":     "what 2 profiles bring in, because Audit could not read their conditions",
		"modules_not_read":                "2 modules that only a profile lists, because they have no file",
		"files_not_read":                  "2 parents or modules that `pom.xml` files name, because Audit could not read them",
		"registry_not_asked_for_own_name": "whether Maven Central holds higher versions of 2 modules that the project requires with a range",
		"repositories_not_contacted":      "2 repositories that `pom.xml` names",
		"components_not_maven":            "2 components of the supplied inventory without a Maven package URL",
		"supplied":                        "whether the supplied inventory belongs to this revision",
	}
	last, gaps := 0, 0
	for _, l := range inventoryLimits {
		text := InventoryLimit(l.kind, []string{"pom.xml: 17", "app/pom.xml: 21"})
		one := InventoryLimit(l.kind, []string{"a"})
		if text == "" != (l.kind == limitDeclarationsNotRead) || strings.Contains(text+one, "_") && l.kind != limitScopeFromMark {
			t.Errorf("%s has no words of its own: %q, %q", l.kind, text, one)
		}
		if (l.gapOne == "") == (l.covered == "") {
			t.Errorf("%s must have the words of its gap, or say why it has none", l.kind)
		}
		rank, got, ok := NotChecked(text, "all")
		if got != want[l.kind] || ok != (want[l.kind] != "") {
			t.Errorf("%s: %q, want %q", l.kind, got, want[l.kind])
		}
		if !ok {
			continue
		}
		gaps++
		if rank <= last {
			t.Errorf("%s has the rank %d after %d", l.kind, rank, last)
		}
		last = rank
		if l.one != "" {
			if _, got, _ = NotChecked(one, "all"); got != l.gapOne || !strings.Contains(got, "1 ") {
				t.Errorf("%s: %q", l.kind, got)
			}
		}
	}
	if gaps != len(want) {
		t.Errorf("%d gaps, want %d", gaps, len(want))
	}
}

// TestInventoryLimitKindsAreWorded finds the kinds in the code that writes them, so that a new kind
// without words fails here and not in a report.
func TestInventoryLimitKindsAreWorded(t *testing.T) {
	kind := regexp.MustCompile(`^[a-z]+(_[a-z]+)*$`)
	written := map[string]bool{}
	for dir, all := range map[string]bool{"../parse/maven": true, "../parse/mavenproject": true, "../parse/cyclonedx": true, "../inventory": false, ".": false} {
		files, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil || len(files) == 0 {
			t.Fatalf("%s: %v", dir, err)
		}
		for _, file := range files {
			if strings.HasSuffix(file, "_test.go") || dir == "." && file != "inventory_limits.go" {
				continue
			}
			parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ParseComments)
			if err != nil {
				t.Fatal(err)
			}
			for _, d := range parsed.Decls {
				group, ok := d.(*ast.GenDecl)
				if !ok || group.Tok != token.CONST {
					continue
				}
				for _, s := range group.Specs {
					spec := s.(*ast.ValueSpec)
					for n, name := range spec.Names {
						// internal/inventory names its kinds without the word, and says it in the comment.
						if n >= len(spec.Values) || !strings.HasPrefix(name.Name, "Limit") && (all || !strings.Contains(group.Doc.Text(), "the kind of limit")) {
							continue
						}
						if value, ok := spec.Values[n].(*ast.BasicLit); ok && value.Kind == token.STRING {
							if text, _ := strconv.Unquote(value.Value); kind.MatchString(text) {
								written[text] = true
							}
						}
					}
				}
			}
		}
	}
	for _, l := range inventoryLimits {
		if !written[l.kind] {
			t.Errorf("no code writes the kind %s", l.kind)
		}
		delete(written, l.kind)
	}
	for text := range written {
		t.Errorf("the kind %s has no row in inventoryLimits", text)
	}
}
