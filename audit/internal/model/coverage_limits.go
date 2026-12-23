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
)

// NotChecked words what a project's run limit leaves unchecked. rank orders the reasons, the
// most important first. ok is false for a limit that is not about coverage.
func NotChecked(limit string) (rank int, text string, ok bool) {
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
	if limit == LimitUnlisted {
		return 0, "the packages that the listed ones bring in, if the requirements files do not list them", true
	}
	if strings.HasPrefix(limit, "osv-scanner.toml beside ") && strings.HasSuffix(limit, LimitSuppressed) {
		return 1, "what `osv-scanner.toml` tells OSV-Scanner to ignore", true
	}
	if text, ok = counted(LimitUnread, "locked package whose source Audit does not read", "locked packages whose source Audit does not read"); ok {
		return 2, text, true
	}
	if text, ok = counted(LimitNotLocked, "entry of `package.json` that `yarn.lock` does not hold", "entries of `package.json` that `yarn.lock` does not hold"); ok {
		return 3, text, true
	}
	if strings.HasPrefix(limit, LimitSkippedRequirements) {
		return 4, "the requirements files beside a lockfile", true
	}
	return 0, "", false
}
