package model

import (
	"regexp"
	"strings"
)

// PreRelease reports whether Maven orders a version before its own plain number, as it does with
// 1.0-rc-1. A version that starts with no number, such as Neumann-SR1, is none.
func MavenPreRelease(version string) bool {
	plain, _ := mavenSplit(version)
	return plain != "" && MavenCompare(version, plain) < 0
}

// Eligible reports whether a release may take the place of an installed version by its text: it is
// no pre-release, it is its plain number for Maven or carries the installed version's qualifier,
// and both are numbered by date or neither is. So 33.8.0-jre may follow 32.0.0-jre, and neither
// 33.8.0-android may, nor 20040902.021138 follow 1.6.1.
func MavenEligible(installed, release string) bool {
	plain, qualifier := mavenSplit(release)
	if !MavenIsVersion(release) || plain == "" || MavenPreRelease(release) {
		return false
	}
	from, has := mavenSplit(installed)
	if mavenDated.MatchString(from) != mavenDated.MatchString(plain) {
		return false
	}
	return MavenCompare(release, plain) == 0 || mavenFlavour(qualifier) == mavenFlavour(has)
}

// split returns the leading numbers of a version and the rest, which is its qualifier.
func mavenSplit(version string) (plain, qualifier string) {
	plain = mavenLeadingNumbers.FindString(version)
	return plain, strings.TrimLeft(version[len(plain):], ".-_+")
}

// dated matches a version that is numbered by date: its first number has six or more digits.
var mavenDated = regexp.MustCompile(`^[0-9]{6,}`)

var mavenBuildDate = regexp.MustCompile(`[0-9]{6,}`)

// flavour is a qualifier without a build date, which says when and not what: 9.4.42.v20210604
// follows 9.4.29.v20200521. A short number stays, because jre8 and jre11 are two flavours.
func mavenFlavour(qualifier string) string {
	return mavenBuildDate.ReplaceAllString(strings.ToLower(qualifier), "#")
}
