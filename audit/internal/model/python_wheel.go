package model

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var pythonWheelTag = regexp.MustCompile(`^[a-z0-9_]{1,20}-[a-z0-9_]{1,20}$`)

// PythonWheelTag reports whether tag is one Python tag and one ABI tag, as PythonWheelTags
// writes them.
func PythonWheelTag(tag string) bool { return pythonWheelTag.MatchString(tag) }

// PythonWheelTags lists the Python and ABI tags of a release's wheels, such as cp311-cp311. It is
// py3-none alone when one wheel serves every Python 3 on every system, and empty without a wheel.
// The system is not kept: a tag says that a wheel exists for a Python, not for which systems.
func PythonWheelTags(files []string) []string {
	var tags []string
	for _, file := range files {
		name, wheel := strings.CutSuffix(strings.ToLower(file), ".whl")
		parts := strings.Split(name, "-")
		if !wheel || len(parts) < 5 {
			continue
		}
		pythons, abis, system := parts[len(parts)-3], parts[len(parts)-2], parts[len(parts)-1]
		for _, python := range strings.Split(pythons, ".") {
			for _, abi := range strings.Split(abis, ".") {
				if python == "py3" && abi == "none" && system == "any" {
					return []string{"py3-none"}
				}
				if tag := python + "-" + abi; PythonWheelTag(tag) {
					tags = append(tags, tag)
				}
			}
		}
	}
	slices.Sort(tags)
	return slices.Compact(tags)
}

// PythonWheelServes reports whether pip takes a wheel with one of the tags on a Python 3 line such
// as 3.15: one for every Python 3, one for this line, or one without an ABI (py310-none) or with
// the stable ABI (cp310-abi3) of this line or an earlier one. A wheel for the free-threaded build
// (cp315t) does not count.
func PythonWheelServes(tags []string, line string) bool {
	minor, ok := strings.CutPrefix(line, "3.")
	wanted, err := strconv.Atoi(minor)
	if !ok || err != nil {
		return false
	}
	return slices.ContainsFunc(tags, func(tag string) bool {
		python, abi, _ := strings.Cut(tag, "-")
		if python == "py3" {
			return abi == "none"
		}
		if from, ok := strings.CutPrefix(python, "py3"); ok {
			have, err := strconv.Atoi(from)
			return err == nil && abi == "none" && have <= wanted
		}
		from, _ := strings.CutPrefix(python, "cp3")
		have, err := strconv.Atoi(from)
		if err != nil {
			return false
		}
		// Python 3.7 and earlier marked their ABI with an m.
		return have == wanted && (abi == "none" || abi == "cp3"+from || abi == "cp3"+from+"m") || abi == "abi3" && have <= wanted
	})
}
