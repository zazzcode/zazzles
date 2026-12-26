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
)

// inventoryLimits are the words after the count of each kind of limit of an inventory.
var inventoryLimits = map[string]string{
	"registry_declarations_not_read": "declarations in packages of Maven Central could not be read; what they bring in is not in the inventory",
	"repositories_not_contacted":     "repositories that `pom.xml` names were not contacted; only Maven Central was read",
	"profiles_not_active":            "profiles of the project's `pom.xml` files were not active; a build that activates one can install other packages",
	"profile_conditions_not_read":    "profile conditions could not be read; those profiles were left off",
	"managed_not_applied":            "managed entries set a scope or exclusions for packages that other packages bring in; Audit applied the managed version only",
	"java_level_unknown": "profiles that a JDK activates were left off; `pom.xml` states no Java level in `maven.compiler.release`, " +
		"`maven.compiler.target` or `java.version`",
	"relocated":        "packages were moved by their publisher; the inventory names the new coordinates",
	"provided":         "packages have the scope `provided` or `system`: the build expects the server to supply them. They are reported as production",
	"modules_not_read": "modules that only a profile lists have no file and were not read",
}

// InventoryLimit words one limit of an inventory. It is "" for the kind that fails the project: its
// subjects are the reason. A kind without words is named, so that it is never lost.
func InventoryLimit(kind string, subjects []string) string {
	switch kind {
	case limitDeclarationsNotRead:
		return ""
	case limitJavaLevel:
		return "profiles that a JDK activates were evaluated for Java " + strings.Join(javaLevels(subjects), ", ")
	}
	words, ok := inventoryLimits[kind]
	if !ok {
		words = strings.ReplaceAll(kind, "_", " ")
	}
	return strconv.Itoa(len(subjects)) + " " + words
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
