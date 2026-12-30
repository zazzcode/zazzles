package model

import (
	"strconv"
	"strings"
)

// The run limits that name packages or advisories of an audited project that Audit could not
// check. A limit is the project's label, for a counted one the number, and then this text.
const (
	LimitUnlisted            = "only listed packages were audited; transitive dependencies not listed are outside coverage"
	LimitSuppressed          = " can suppress advisories"
	LimitUnread              = " locked packages are not read (exec:, a file: tarball, a local path Audit does not follow, another protocol or a patch without its base); they are not in the inventory"
	LimitNotLocked           = " package.json declarations are not in yarn.lock"
	LimitSkippedRequirements = "requirements skipped because a lockfile is present: "
	// LimitConstraintsOnly names one file that serves only as constraints of the audited ones.
	LimitConstraintsOnly = "not audited, because the requirements name it only as constraints: "
)

// The run limits that name packages Audit reports as production because it does not know their
// scope. A development audit leaves them, and their advisories, out.
const (
	LimitNoScopeSplit  = "TOML lockfiles report all packages as production; development dependencies were not told apart"
	LimitSuppliedScope = "the supplied inventory has no development mark that Audit can use; all packages are reported as production"
	LimitUnreached     = " locked packages are reached from no declared root, likely installed peers; their scope is not known and they are reported as production"
	LimitNotRegistry   = " vulnerable packages are not registry copies; their scope and paths are not known"
)

// LimitSources names packages whose own dependencies Audit does not follow. One that
// otherwise only development packages need counts as development, and a production audit leaves it out.
const LimitSources = " locked packages come from git or a URL; their own dependencies are not followed"

// inventoryRank is the rank of the first kind of inventoryLimits. The others follow in the order of the
// table, before the kinds that only a lockfile has.
const inventoryRank = 5

// NotChecked words what a project's run limit leaves unchecked in an audit of the scope. rank
// orders the reasons, the most important first. ok is false for a limit that is not about coverage.
func NotChecked(limit, scope string) (rank int, text string, ok bool) {
	counted := func(suffix, one, many string) (string, bool) {
		digits, found := strings.CutSuffix(limit, suffix)
		n, err := strconv.Atoi(digits)
		if !found || err != nil || n < 1 {
			return "", false
		}
		if n == 1 {
			return "1 " + one, true
		}
		return digits + " " + many, true
	}
	_, unreached := counted(LimitUnreached, "", "")
	_, notRegistry := counted(LimitNotRegistry, "", "")
	if scope == "dev" && (limit == LimitNoScopeSplit || limit == LimitSuppliedScope || unreached || notRegistry) {
		return 0, "packages that Audit cannot tell apart from production packages", true
	}
	if file, ok := strings.CutPrefix(limit, LimitConstraintsOnly); ok {
		return 1, "the packages in the constraints file `" + strings.ReplaceAll(file, "`", "'") + "` that no requirements file lists", true
	}
	if limit == LimitUnlisted {
		return 2, "the packages that the listed ones bring in, if the requirements files do not list them", true
	}
	if strings.HasPrefix(limit, "osv-scanner.toml beside ") && strings.HasSuffix(limit, LimitSuppressed) {
		return 3, "what `osv-scanner.toml` tells OSV-Scanner to ignore", true
	}
	if text, ok = counted(LimitUnread, "locked package whose source Audit does not read", "locked packages whose source Audit does not read"); ok {
		return 4, text, true
	}
	if place, text, ok := inventoryGap(limit); ok {
		return inventoryRank + place, text, true
	}
	if text, ok = counted(LimitNotLocked, "entry of `package.json` that Audit does not find in `yarn.lock`", "entries of `package.json` that Audit does not find in `yarn.lock`"); ok {
		return 100, text, true
	}
	if strings.HasPrefix(limit, LimitSkippedRequirements) {
		return 101, "the requirements files beside a lockfile", true
	}
	if _, sources := counted(LimitSources, "", ""); sources && scope == "prod" {
		return 102, "the packages that git or URL packages bring in, if Audit counts them as development packages", true
	}
	return 0, "", false
}
