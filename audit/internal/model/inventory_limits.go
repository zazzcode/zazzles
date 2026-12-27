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
	LimitFixesTooNew       = "fixes_too_new"
	LimitTargetsNotAudited = "targets_not_audited"
)

const noJavaLevel = "`pom.xml` states no Java level in `maven.compiler.release`, `maven.compiler.target` or `java.version`"

// inventoryLimit is one kind of limit of a project with an inventory.
type inventoryLimit struct {
	kind string
	// one and many are the words after the count. They are empty for a kind that InventoryLimit words
	// in another way.
	one, many string
	// gapOne and gapMany say what stays unchecked, for NotChecked. %s is the count.
	gapOne, gapMany string
	// covered says why the kind leaves no package and no advisory unchecked. Each kind has either
	// this or the words of its gap.
	covered string
}

// inventoryLimits is the one table of the kinds. Its order is that of NotChecked: what matters most to
// a reader first, which is a package that can be missing.
var inventoryLimits = []inventoryLimit{
	{kind: limitNoVersion,
		one:     "Maven package of the supplied inventory was not audited: its package URL does not name one version of a package",
		many:    "Maven packages of the supplied inventory were not audited: their package URLs do not name one version of a package",
		gapOne:  "1 Maven package that the supplied inventory does not name with one version",
		gapMany: "%s Maven packages that the supplied inventory does not name with one version"},
	{kind: "registry_declarations_not_read",
		one:     "declaration in a package of Maven Central could not be read; what it brings in is not in the inventory",
		many:    "declarations in packages of Maven Central could not be read; what they bring in is not in the inventory",
		gapOne:  "what 1 declaration in a package of Maven Central brings in, because Audit could not read it",
		gapMany: "what %s declarations in packages of Maven Central bring in, because Audit could not read them"},
	{kind: "profiles_not_active",
		one:     "profile of the project's `pom.xml` files was not active; a build that activates it can install other packages",
		many:    "profiles of the project's `pom.xml` files were not active; a build that activates one can install other packages",
		gapOne:  "what 1 profile of `pom.xml` brings in, because it was not active",
		gapMany: "what %s profiles of `pom.xml` bring in, because they were not active"},
	{kind: "registry_profiles_not_judged",
		one:     "profile in the POM of a dependency depends on the build: its computer, its Java version or a property; a build can install other packages",
		many:    "profiles in the POMs of dependencies depend on the build: its computer, its Java version or a property; a build can install other packages",
		gapOne:  "what 1 profile in the POM of a dependency brings in, because it depends on the build",
		gapMany: "what %s profiles in the POMs of dependencies bring in, because they depend on the build"},
	{kind: "java_level_unknown",
		one:     "profile that a JDK activates was left off; " + noJavaLevel,
		many:    "profiles that a JDK activates were left off; " + noJavaLevel,
		gapOne:  "what 1 profile that a JDK activates brings in, because `pom.xml` states no Java level",
		gapMany: "what %s profiles that a JDK activates bring in, because `pom.xml` states no Java level"},
	{kind: "profile_conditions_not_read",
		one:     "profile condition could not be read; that profile was left off",
		many:    "profile conditions could not be read; those profiles were left off",
		gapOne:  "what 1 profile brings in, because Audit could not read its condition",
		gapMany: "what %s profiles bring in, because Audit could not read their conditions"},
	{kind: "modules_not_read",
		one:     "module that only a profile lists has no file and was not read",
		many:    "modules that only a profile lists have no file and were not read",
		gapOne:  "1 module that only a profile lists, because it has no file",
		gapMany: "%s modules that only a profile lists, because they have no file"},
	{kind: "files_not_read",
		one:     "parent or module that a `pom.xml` names could not be read, for example because of a link; a parent was then looked for among the project's modules and on Maven Central, and a module was left out",
		many:    "parents or modules that `pom.xml` files name could not be read, for example because of a link; a parent was then looked for among the project's modules and on Maven Central, and a module was left out",
		gapOne:  "1 parent or module that `pom.xml` names, because Audit could not read it",
		gapMany: "%s parents or modules that `pom.xml` files name, because Audit could not read them"},
	{kind: "registry_not_asked_for_own_name",
		one:     "module of the project is required with a range, and only the project's own versions were looked at",
		many:    "modules of the project are required with a range, and only the project's own versions were looked at",
		gapOne:  "whether Maven Central holds a higher version of 1 module that the project requires with a range",
		gapMany: "whether Maven Central holds higher versions of %s modules that the project requires with a range"},
	{kind: "repositories_not_contacted",
		one:     "repository that `pom.xml` names was not contacted; only Maven Central was read",
		many:    "repositories that `pom.xml` names were not contacted; only Maven Central was read",
		gapOne:  "1 repository that `pom.xml` names",
		gapMany: "%s repositories that `pom.xml` names"},
	{kind: "components_not_maven",
		one:     "component of the supplied inventory has no Maven package URL and was not audited",
		many:    "components of the supplied inventory have no Maven package URL and were not audited",
		gapOne:  "1 component of the supplied inventory without a Maven package URL",
		gapMany: "%s components of the supplied inventory without a Maven package URL"},
	{kind: limitSupplied, gapOne: "whether the supplied inventory belongs to this revision"},
	{kind: "registry_documents_not_read",
		one:     "package has a POM that Maven cannot use; Maven installs such a package without its dependencies",
		many:    "packages have a POM that Maven cannot use; Maven installs such a package without its dependencies",
		covered: "the inventory holds what Maven installs"},
	{kind: "relocated",
		one:     "package was moved by its publisher; the inventory names the new coordinates",
		many:    "packages were moved by their publisher; the inventory names the new coordinates",
		covered: "the new coordinates were audited"},
	{kind: "provided",
		one:     "package has the scope `provided` or `system`: the build expects the server to supply it. It is reported as production",
		many:    "packages have the scope `provided` or `system`: the build expects the server to supply them. They are reported as production",
		covered: "the packages were audited"},
	{kind: "paths_unknown",
		one:     "package is not reached from the project through the packages of the supplied inventory; it has no path, and whether the project itself needs it is not known",
		many:    "packages are not reached from the project through the packages of the supplied inventory; they have no path, and whether the project itself needs them is not known",
		covered: "the packages were audited"},
	{kind: LimitFixesNotProvided,
		one:     "vulnerable package has no fix target: an advisory names a fixed version, and Maven Central lists no later stable release of the installed version's kind that clears all such advisories",
		many:    "vulnerable packages have no fix target: an advisory names a fixed version, and Maven Central lists no later stable release of the installed version's kind that clears all such advisories",
		covered: "it is about fixes"},
	{kind: LimitFixesNotNamed,
		one:     "vulnerable package has no fix target: its advisories name no fixed version in the range that holds the installed version, though one can name a fix for a later range of versions",
		many:    "vulnerable packages have no fix target: their advisories name no fixed version in the range that holds the installed version, though some can name a fix for a later range of versions",
		covered: "it is about fixes"},
	{kind: LimitFixesTooNew,
		one:     "vulnerable package has no fix target, and a release that clears at least one of its advisories is younger than the minimum release age",
		many:    "vulnerable packages have no fix target, and for each a release that clears at least one of its advisories is younger than the minimum release age",
		covered: "it is about fixes"},
	{kind: LimitTargetsNotAudited,
		one:     "fix target was checked only against the advisories of the installed version; it can have advisories of its own",
		many:    "fix targets were checked only against the advisories of the installed versions; a target can have advisories of its own",
		covered: "it is about fixes"},
	{kind: limitJavaLevel, covered: "the profiles for this level were applied"},
	{kind: limitScopeFromMark, covered: "the packages were audited in the scope that the build gave them"},
	{kind: limitScopeNotSplit, covered: "the packages were audited as production; NotChecked words LimitSuppliedScope for a development audit"},
	{kind: limitDeclarationsNotRead, covered: "it fails the project, and its subjects are the reason"},
}

// count returns the count of a text of InventoryLimit that words this kind.
func (l inventoryLimit) count(limit string) (digits string, ok bool) {
	digits, words, _ := strings.Cut(limit, " ")
	if n, err := strconv.Atoi(digits); err != nil || n < 1 || l.one == "" {
		return "", false
	}
	return digits, digits == "1" && words == l.one || digits != "1" && words == l.many
}

const (
	suppliedStart = "the inventory `"
	suppliedEnd   = "`; Audit cannot tell whether it belongs to this revision"
)

// inventoryGap words what a text of InventoryLimit leaves unchecked, with its place in the table.
func inventoryGap(limit string) (place int, text string, ok bool) {
	for i, l := range inventoryLimits {
		switch digits, counted := l.count(limit); {
		case counted && digits == "1":
			return i, l.gapOne, l.gapOne != ""
		case counted:
			return i, strings.Replace(l.gapMany, "%s", digits, 1), l.gapMany != ""
		case l.kind == limitSupplied && strings.HasPrefix(limit, suppliedStart) && strings.HasSuffix(limit, suppliedEnd):
			return i, l.gapOne, true
		}
	}
	return 0, "", false
}

// LimitWithoutWords starts the text of a kind that inventoryLimits does not have.
const LimitWithoutWords = "a limit that this version of Audit has no words for: "

// InventoryLimit words one limit of an inventory. It is "" for the kind that fails the project: its
// subjects are the reason, and for a counted kind without a subject. A kind without words gives
// LimitWithoutWords, so that it is neither lost nor taken for a sentence. No run of a test may give it.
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
		return suppliedStart + subjects[0] + "` was supplied by the owner, SHA-256 `" + subjects[1] + suppliedEnd
	case kind == limitJavaLevel:
		return "profiles that a JDK activates were evaluated for Java " + strings.Join(javaLevels(subjects), ", ")
	}
	i := slices.IndexFunc(inventoryLimits, func(l inventoryLimit) bool { return l.kind == kind && l.one != "" })
	if i < 0 {
		return LimitWithoutWords + "`" + kind + "`, " + strconv.Itoa(countSubjects(subjects))
	}
	words := inventoryLimits[i]
	if len(subjects) == 1 {
		return "1 " + words.one
	}
	return strconv.Itoa(countSubjects(subjects)) + " " + words.many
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
