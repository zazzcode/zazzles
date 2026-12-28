package mavenversion

import (
	"regexp"
	"strings"
)

// PreRelease reports whether Maven orders a version before its own plain number, as it does with
// 1.0-rc-1. A version that starts with no number, such as Neumann-SR1, is none.
func PreRelease(version string) bool {
	plain, _ := split(version)
	return plain != "" && Compare(version, plain) < 0
}

// Eligible reports whether a release may take the place of an installed version by its text: it is
// no pre-release, and it is its plain number for Maven or carries the installed version's
// qualifier. So 33.8.0-jre may follow 32.0.0-jre, and 33.8.0-android may not.
func Eligible(installed, release string) bool {
	plain, qualifier := split(release)
	if !Valid(release) || plain == "" || PreRelease(release) {
		return false
	}
	_, has := split(installed)
	return Compare(release, plain) == 0 || flavour(qualifier) == flavour(has)
}

// split returns the leading numbers of a version and the rest, which is its qualifier.
func split(version string) (plain, qualifier string) {
	plain = leadingNumbers.FindString(version)
	return plain, strings.TrimLeft(version[len(plain):], ".-_+")
}

var buildDate = regexp.MustCompile(`[0-9]{6,}`)

// flavour is a qualifier without a build date, which says when and not what: 9.4.42.v20210604
// follows 9.4.29.v20200521. A short number stays, because jre8 and jre11 are two flavours.
func flavour(qualifier string) string {
	return buildDate.ReplaceAllString(strings.ToLower(qualifier), "#")
}
