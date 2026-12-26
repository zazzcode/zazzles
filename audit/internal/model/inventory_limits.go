package model

import (
	"slices"
	"strconv"
	"strings"
)

// The kinds of an inventory's limits that InventoryLimit words in another way than its count.
const (
	limitDeclarationsNotRead = "declarations_not_read"
	limitJavaLevel           = "java_level"
	limitSupplied            = "supplied"
	limitScopeNotSplit       = "scope_not_split"
	limitScopeFromMark       = "scope_from_mark"
	limitNoVersion           = "packages_without_version"
)

const scopeFromMark = "the packages that the build marked with `cdx:maven:package:test` in the supplied inventory are reported as development, and all others as production"

// MaxSubjects bounds the subjects that a reader of a supplied document gives one limit. One more
// subject then says how many there are beside them, as MoreSubjects writes it.
const MaxSubjects = 1000

// MoreSubjects is the last subject of a limit with more than MaxSubjects.
func MoreSubjects(n int) string { return "and " + strconv.Itoa(n) + " more" }

// countSubjects counts what the subjects stand for.
func countSubjects(subjects []string) int {
	if len(subjects) <= MaxSubjects {
		return len(subjects)
	}
	if digits, ok := strings.CutPrefix(subjects[MaxSubjects], "and "); ok && len(subjects) == MaxSubjects+1 {
		if n, err := strconv.Atoi(strings.TrimSuffix(digits, " more")); err == nil {
			return MaxSubjects + n
		}
	}
	return len(subjects)
}

// The limits of a Maven project that come from its fix targets and not from the inventory.
const (
	LimitFixesNotProvided  = "fixes_not_provided"
	LimitFixesNotNamed     = "fixes_not_named"
	LimitTargetsNotAudited = "targets_not_audited"
)

const noJavaLevel = "`pom.xml` states no Java level in `maven.compiler.release`, `maven.compiler.target` or `java.version`"

// inventoryLimits are the words after the count of each kind of limit, for one and for more.
var inventoryLimits = map[string][2]string{
	"registry_declarations_not_read": {
		"declaration in a package of Maven Central could not be read; what it brings in is not in the inventory",
		"declarations in packages of Maven Central could not be read; what they bring in is not in the inventory"},
	"repositories_not_contacted": {
		"repository that `pom.xml` names was not contacted; only Maven Central was read",
		"repositories that `pom.xml` names were not contacted; only Maven Central was read"},
	"profiles_not_active": {
		"profile of the project's `pom.xml` files was not active; a build that activates it can install other packages",
		"profiles of the project's `pom.xml` files were not active; a build that activates one can install other packages"},
	"profile_conditions_not_read": {
		"profile condition could not be read; that profile was left off",
		"profile conditions could not be read; those profiles were left off"},
	"registry_documents_not_read": {
		"package has a POM that Maven cannot use; Maven installs such a package without its dependencies",
		"packages have a POM that Maven cannot use; Maven installs such a package without its dependencies"},
	"registry_not_asked_for_own_name": {
		"module of the project is required with a range, and only the project's own versions were looked at",
		"modules of the project are required with a range, and only the project's own versions were looked at"},
	"registry_profiles_not_judged": {
		"profile in the POM of a dependency depends on the build: its computer, its Java version or a property; a build can install other packages",
		"profiles in the POMs of dependencies depend on the build: its computer, its Java version or a property; a build can install other packages"},
	"java_level_unknown": {
		"profile that a JDK activates was left off; " + noJavaLevel,
		"profiles that a JDK activates were left off; " + noJavaLevel},
	"relocated": {
		"package was moved by its publisher; the inventory names the new coordinates",
		"packages were moved by their publisher; the inventory names the new coordinates"},
	"provided": {
		"package has the scope `provided` or `system`: the build expects the server to supply it. It is reported as production",
		"packages have the scope `provided` or `system`: the build expects the server to supply them. They are reported as production"},
	"modules_not_read": {
		"module that only a profile lists has no file and was not read",
		"modules that only a profile lists have no file and were not read"},
	"components_not_maven": {
		"component of the supplied inventory has no Maven package URL and was not audited",
		"components of the supplied inventory have no Maven package URL and were not audited"},
	limitNoVersion: {
		"Maven package of the supplied inventory was not audited: its package URL does not name one version of a package",
		"Maven packages of the supplied inventory were not audited: their package URLs do not name one version of a package"},
	"paths_unknown": {
		"package is not reached from the project through the packages of the supplied inventory; it has no path, and whether the project itself needs it is not known",
		"packages are not reached from the project through the packages of the supplied inventory; they have no path, and whether the project itself needs them is not known"},
	"files_not_read": {
		"parent or module that a `pom.xml` names could not be read, for example because of a link; a parent was then looked for among the project's modules and on Maven Central, and a module was left out",
		"parents or modules that `pom.xml` files name could not be read, for example because of a link; a parent was then looked for among the project's modules and on Maven Central, and a module was left out"},
	LimitFixesNotProvided: {
		"vulnerable package has no fix target: an advisory names a fixed version, and Maven Central lists no later stable release of the installed version's kind that clears all such advisories",
		"vulnerable packages have no fix target: an advisory names a fixed version, and Maven Central lists no later stable release of the installed version's kind that clears all such advisories"},
	LimitFixesNotNamed: {
		"vulnerable package has no fix target: its advisories name no fixed version for the installed version",
		"vulnerable packages have no fix target: their advisories name no fixed version for the installed versions"},
	LimitTargetsNotAudited: {
		"fix target was checked only against the advisories of the installed version; it can have advisories of its own",
		"fix targets were checked only against the advisories of the installed versions; a target can have advisories of its own"},
}

// InventoryLimit words one limit of an inventory. It is "" for the kind that fails the project: its
// subjects are the reason, and for a counted kind without a subject. A kind without words is named, so
// that it is never lost.
func InventoryLimit(kind string, subjects []string) string {
	switch kind {
	case limitDeclarationsNotRead:
		return ""
	case limitScopeNotSplit:
		return LimitSuppliedScope
	case limitScopeFromMark:
		return scopeFromMark
	}
	if len(subjects) == 0 {
		return ""
	}
	switch {
	case kind == limitSupplied && len(subjects) == 2:
		return "the inventory `" + subjects[0] + "` was supplied by the owner, SHA-256 `" + subjects[1] + "`; Audit cannot tell whether it belongs to this revision"
	case kind == limitJavaLevel:
		return "profiles that a JDK activates were evaluated for Java " + strings.Join(javaLevels(subjects), ", ")
	}
	words, ok := inventoryLimits[kind]
	if !ok {
		name := strings.ReplaceAll(kind, "_", " ")
		words = [2]string{name, name}
	}
	if len(subjects) == 1 {
		return "1 " + words[0]
	}
	return strconv.Itoa(countSubjects(subjects)) + " " + words[1]
}

// javaLevels returns each level once from subjects such as "app/pom.xml: 17 from java.version".
func javaLevels(subjects []string) []string {
	var levels []string
	for _, subject := range subjects {
		_, text, _ := strings.Cut(subject, ": ")
		level, _, _ := strings.Cut(text, " from ")
		levels = append(levels, level)
	}
	slices.Sort(levels)
	return slices.Compact(levels)
}
