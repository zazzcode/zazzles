package publisher

import (
	"cmp"
	"regexp"
	"strconv"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// order is how one ecosystem reads and orders versions.
type order struct {
	valid   func(string) bool
	compare func(a, b string) int
	// lowest is the suffix of the lowest pre-release of a release, which ends the line before it.
	lowest string
}

// orderOf returns the version order of an ecosystem. In one without an order no version is valid. The
// orders are listed here and not in the ecosystem table, because they read build metadata and
// pre-releases in another way than its version schemes.
func orderOf(ecosystem string) order {
	switch ecosystem {
	case "python":
		return order{model.IsPythonVersion, func(a, b string) int {
			// An advisory about 2.8.0 is also about the local build 2.8.0+cu118.
			a, _, _ = strings.Cut(a, "+")
			b, _, _ = strings.Cut(b, "+")
			n, _ := model.ComparePythonVersions(a, b)
			return n
		}, ".dev0"}
	case "php":
		return order{model.IsComposerStable, model.CompareComposerVersions, ""}
	}
	if !model.NPMPackages(ecosystem) {
		return order{func(string) bool { return false }, func(string, string) int { return 0 }, ""}
	}
	return order{model.IsVersion, func(a, b string) int {
		// Build metadata has no precedence.
		a, _, _ = strings.Cut(a, "+")
		b, _, _ = strings.Cut(b, "+")
		return model.CompareVersions(strings.TrimPrefix(a, "v"), strings.TrimPrefix(b, "v"))
	}, "-0"}
}

var leadingNumbers = regexp.MustCompile(`^v?([0-9]+!)?([0-9]+)(?:\.([0-9]+))?`)

// line returns the numbers a version's release line is named by.
func line(version string) (epoch string, major, minor int) {
	m := leadingNumbers.FindStringSubmatch(version)
	if m == nil {
		return "", 0, 0
	}
	major, _ = strconv.Atoi(m[2])
	minor, _ = strconv.Atoi(m[3])
	return m[1], major, minor
}

func (o order) startOf(epoch string, major, minor int) string {
	return epoch + strconv.Itoa(major) + "." + strconv.Itoa(minor) + ".0" + o.lowest
}

// minorEnd and majorEnd are the first version after a version's minor and major release line;
// majorStart is the first of its major line.
func (o order) minorEnd(version string) string {
	epoch, major, minor := line(version)
	return o.startOf(epoch, major, minor+1)
}

func (o order) majorStart(version string) string {
	epoch, major, _ := line(version)
	return o.startOf(epoch, major, 0)
}

func (o order) majorEnd(version string) string {
	epoch, major, _ := line(version)
	return o.startOf(epoch, major+1, 0)
}

// place is a point on the version line: just before a version, or just after it. The zero place
// lies before every version.
type place struct {
	version string
	after   bool
}

func (o order) places(a, b place) int {
	if a.version == "" || b.version == "" {
		return cmp.Compare(len(a.version), len(b.version))
	}
	if n := o.compare(a.version, b.version); n != 0 {
		return n
	}
	switch {
	case a.after == b.after:
		return 0
	case a.after:
		return 1
	}
	return -1
}
