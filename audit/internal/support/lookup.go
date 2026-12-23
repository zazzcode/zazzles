package support

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// Installed is a package version to look up. The caller says what the saved files prove about
// it: Release that it is a registry release and not a git, URL, path or workspace dependency,
// and Public that it comes from the public registry. An empty Version means that no installed
// version is known.
type Installed struct {
	Ecosystem, Name, Version string
	Release, Public          bool
}

// Lookup returns the support of a package version at an instant.
func (s *Snapshot) Lookup(p Installed, at time.Time) model.Support {
	switch {
	case !p.Release:
		return unknown(model.SupportNotARelease)
	case p.Version == "":
		return unknown(model.SupportNotPinned)
	case !p.Public:
		return unknown(model.SupportSourceNotPublic)
	}
	ref, ok := s.packages[packageKey(model.PackageURLType(p.Ecosystem), p.Name)]
	if !ok {
		return unknown(model.SupportNoPolicy)
	}
	v, ok := parseVersion(p.Ecosystem, p.Version)
	if !ok {
		return unknown(model.SupportNotARelease)
	}
	line := ref.match(v.numbers)
	if line == nil {
		return unknown(model.SupportLineNotListed)
	}
	out := status(*line, at)
	out.Line, out.Source, out.Checked = line.Line, ref.product.URL, ref.product.Checked
	if line.Source != "" {
		out.Source, out.Checked = line.Source, line.Checked
	}
	if v.prerelease && out.Status != model.SupportEnded {
		// The dates of a line are those of its releases.
		out.Status, out.Reason, out.Until = model.SupportUnknown, model.SupportPrerelease, ""
	}
	return out
}

// OnLine reports whether two versions of a package are on the same listed line. known is false
// when the line of the first version is not listed.
func (s *Snapshot) OnLine(ecosystem, name, version, other string) (same, known bool) {
	ref, ok := s.packages[packageKey(model.PackageURLType(ecosystem), name)]
	if !ok {
		return false, false
	}
	v, okV := parseVersion(ecosystem, version)
	o, okO := parseVersion(ecosystem, other)
	if !okV || !okO {
		return false, false
	}
	line := ref.match(v.numbers)
	if line == nil {
		return false, false
	}
	return ref.match(o.numbers) == line, true
}

func unknown(reason string) model.Support {
	return model.Support{Status: model.SupportUnknown, Reason: reason}
}

// status compares calendar days in UTC: the last day itself still has security fixes, and a
// month may end on any of its days.
func status(line Line, at time.Time) model.Support {
	if line.Until == "" {
		if line.Ended {
			return model.Support{Status: model.SupportEnded}
		}
		return unknown(model.SupportNoEndDate)
	}
	today := day(at)
	first, last, _ := parseEnd(line.Until)
	out := model.Support{Status: model.SupportSupported, Until: line.Until}
	switch {
	case today.After(last):
		out.Status = model.SupportEnded
	case !first.After(today.AddDate(1, 0, 0)):
		out.Status = model.SupportEnding
	}
	return out
}

// match returns the package's line whose numbers are the first numbers of the version; the
// longest wins. A version that is shorter than a line is filled with zeros, because 5 and 5.0
// are the same version.
func (r packageRef) match(version []int) *Line {
	var best *Line
	length := 0
	for i := range r.product.Lines {
		line := &r.product.Lines[i]
		numbers := lineNumbers(line.Line)
		if len(numbers) <= length || !r.covers(line.Line) {
			continue
		}
		matches := true
		for j, n := range numbers {
			have := 0
			if j < len(version) {
				have = version[j]
			}
			matches = matches && have == n
		}
		if matches {
			best, length = line, len(numbers)
		}
	}
	return best
}

func (r packageRef) covers(line string) bool {
	return r.lines == nil || slices.ContainsFunc(r.lines, func(span [2]string) bool {
		return compareLines(span[0], line) <= 0 && compareLines(line, span[1]) <= 0
	})
}

func lineNumbers(line string) []int {
	var out []int
	for part := range strings.SplitSeq(line, ".") {
		n, _ := strconv.Atoi(part)
		out = append(out, n)
	}
	return out
}

func compareLines(a, b string) int { return slices.Compare(lineNumbers(a), lineNumbers(b)) }

// packageKey is a package's type and name as its registry compares names.
func packageKey(kind, name string) string {
	switch kind {
	case "pypi":
		name = model.PythonPackage(name)
	case "composer":
		name = strings.ToLower(name)
	}
	if kind == "" || name == "" {
		return ""
	}
	return kind + "/" + name
}

type parsedVersion struct {
	numbers    []int
	prerelease bool
}

var (
	leadingNumbers     = regexp.MustCompile(`^[vV]?([0-9]{1,9}(?:\.[0-9]{1,9})*)`)
	composerPrerelease = regexp.MustCompile(`(?i)^-?(?:dev|(?:alpha|beta|a|b|rc)[.-]?[0-9]*(?:-dev)?)$`)
	composerPatch      = regexp.MustCompile(`(?i)^-?(?:stable|(?:patch|pl|p)[.-]?[0-9]*)?$`)
)

// parseVersion reads a version's numbers and whether it is a prerelease. A branch, a range or a
// Python version with an epoch, whose numbers start over, is not read.
func parseVersion(ecosystem, version string) (parsedVersion, bool) {
	version = strings.TrimSpace(version)
	m := leadingNumbers.FindStringSubmatch(version)
	if m == nil {
		return parsedVersion{}, false
	}
	v := parsedVersion{}
	for part := range strings.SplitSeq(m[1], ".") {
		n, _ := strconv.Atoi(part)
		v.numbers = append(v.numbers, n)
	}
	rest, _, _ := strings.Cut(version[len(m[0]):], "+")
	switch ecosystem {
	case "python":
		if strings.HasPrefix(rest, "!") || !model.IsPythonVersion(version) {
			return parsedVersion{}, false
		}
		public, _, _ := strings.Cut(version, "+")
		v.prerelease = !model.StablePythonVersion(public)
	case "php":
		switch {
		case composerPatch.MatchString(rest):
		case composerPrerelease.MatchString(rest):
			v.prerelease = true
		default:
			return parsedVersion{}, false
		}
	default:
		if !model.IsVersion(version) {
			return parsedVersion{}, false
		}
		v.prerelease = !model.IsStableVersion(version)
	}
	return v, true
}
