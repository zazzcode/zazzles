package yarnlock

import (
	"path"
	"regexp"
	"strconv"
	"strings"
)

// CommandLines are the Yarn majors with confirmed command templates: the lines whose recorded
// runs of real Yarn the Audit's command templates are checked against.
var CommandLines = []int{1, 4}

// firstYarn4Metadata and lastYarn4Metadata bound the Berry metadata versions only Yarn 4 writes;
// Yarn 2 and 3 write lower ones, and a later Yarn may write higher ones.
const (
	firstYarn4Metadata = 8
	lastYarn4Metadata  = 10
)

var (
	// pinVersion is the version of a packageManager pin of Yarn: yarn@4.19.0, with or without
	// Corepack's +<hash> suffix.
	pinVersion = regexp.MustCompile(`^yarn@([^+]*)(\+.*)?$`)
	// releaseVersion is the version in the name of a yarnPath release file, as Yarn writes it:
	// .yarn/releases/yarn-4.19.0.cjs (or .js).
	releaseVersion = regexp.MustCompile(`^yarn-(.*)\.c?js$`)
)

// PinVersion is the version a packageManager pin of Yarn names, as written: yarn@4.19.0 gives
// 4.19.0, with or without Corepack's +<hash>. It is false for a pin of another manager or a pin
// with nothing after yarn@; the version may still be a range or a URL.
func PinVersion(packageManager string) (string, bool) {
	m := pinVersion.FindStringSubmatch(packageManager)
	if m == nil || m[1] == "" {
		return "", false
	}
	return m[1], true
}

// ReleaseVersion is the version in a yarnPath (or Yarn 1 yarn-path) release file name:
// .yarn/releases/yarn-4.19.0.cjs gives 4.19.0. It is false when the file name carries none.
func ReleaseVersion(yarnPath string) (string, bool) {
	m := releaseVersion.FindStringSubmatch(path.Base(yarnPath))
	if m == nil || m[1] == "" {
		return "", false
	}
	return m[1], true
}

// Line is the major version of Yarn that installs the project, from its packageManager value
// and its lockfile, or 0 when they disagree or neither tells it. A v1 lockfile gives 1 and a
// Berry lockfile at metadata 8 to 10 gives 4; a lower metadata version gives nothing, so only a
// pin of Yarn 2 or 3 names the line there. A pin of Yarn must name an exact version; a pin of
// another manager is ignored.
func Line(l Lock, packageManager string) int {
	lock := lockLine(l)
	if !strings.HasPrefix(packageManager, "yarn@") {
		return lock
	}
	version, ok := PinVersion(packageManager)
	if !ok || !validVersion(version) {
		return 0
	}
	pin, _ := strconv.Atoi(version[:strings.IndexByte(version, '.')])
	switch {
	case lock != 0 && pin == lock:
		return lock
	case lock == 0 && l.Format == Berry && (pin == 2 || pin == 3):
		return pin
	}
	return 0
}

// lockLine is the Yarn major a lockfile's format shows: 1 for v1, 4 for the Berry metadata only
// Yarn 4 writes, else 0.
func lockLine(l Lock) int {
	switch {
	case l.Format == V1:
		return 1
	case l.Format == Berry && l.Version >= firstYarn4Metadata && l.Version <= lastYarn4Metadata:
		return 4
	}
	return 0
}

// LineConflict reports a packageManager pin of Yarn whose major the lockfile's format rules out
// (a v1 lockfile and a pin of 2 or later, a Berry lockfile and a pin of 1), and the pin's major,
// read from the text before the first dot; the major is 0 for a pin of another manager or one
// whose major cannot be read. It is the format test only: a Berry lockfile below metadata 8 is
// no conflict for any pin of 2 or later.
func LineConflict(l Lock, packageManager string) (major int, conflict bool) {
	version, ok := strings.CutPrefix(packageManager, "yarn@")
	if !ok {
		return 0, false
	}
	n, err := strconv.Atoi(strings.SplitN(version, ".", 2)[0])
	if err != nil || n < 1 {
		return 0, false
	}
	return n, n == 1 && l.Format == Berry || n >= 2 && l.Format == V1
}
