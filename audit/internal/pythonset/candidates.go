package pythonset

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// first are the candidates that need no index: the fix that Audit names for a required package, and
// today's version of any other pin. A fix that is not required stands after today's version.
func (s *search) first(name string) []string {
	pin, pinned := s.pins[name]
	switch {
	case !pinned:
		return nil
	case s.required[name]:
		return []string{pin.Fix}
	case pin.Fix != "":
		return []string{pin.Version, pin.Fix}
	}
	return []string{pin.Version}
}

// moves reports whether a version is another one than the pin has today.
func (s *search) moves(name, version string) bool {
	pin, pinned := s.pins[name]
	return pinned && pin.Version != version
}

// later reads the package's index and gives the later releases of a pin, the nearest first. A package
// that is not in the files gets all its releases as pip would take them, the newest first. Those that
// are not stable, or that pip has to build, come last.
func (s *search) later(name string) ([]string, *unknown) {
	if list, held := s.lists[name]; held {
		return list, nil
	}
	pin, pinned := s.pins[name]
	from := cmp.Or(pin.Fix, pin.Version)
	// The set does not name the version of a package that is not in the files: pip chooses it on the
	// day of the install. So its advisories play no part.
	index := s.facts.Index(name, pinned)
	if index.Releases == nil {
		return nil, &unknown{reason: index.Reason, name: name}
	}
	list, last := []string{}, map[string]bool{}
	for version, release := range index.Releases {
		if s.flaw(release, true, pinned) != "" || pinned && !s.follows(version, from, index) {
			continue
		}
		list = append(list, version)
		last[version] = !model.StablePythonVersion(version) || !s.serves(release)
	}
	slices.SortFunc(list, func(a, b string) int {
		order, _ := model.ComparePythonVersions(a, b)
		if order == 0 {
			order = strings.Compare(a, b)
		}
		switch {
		case pinned:
			return order
		case last[a] != last[b]:
			return map[bool]int{false: -1, true: 1}[last[a]]
		}
		return -order
	})
	s.lists[name] = list
	return list, nil
}

// follows reports whether a pin can move to a release: a later one without an advisory, and a stable
// one unless today's is not.
func (s *search) follows(version, today string, index Index) bool {
	if order, known := model.ComparePythonVersions(version, today); !known || order <= 0 || model.StablePythonVersion(today) && !model.StablePythonVersion(version) {
		return false
	}
	affected, known := index.Affected(version)
	return !affected && (known || s.doubt())
}

func (s *search) serves(release model.PythonRelease) bool {
	return model.PythonWheelServes(release.Wheels, line(s.Python))
}

// doubt decides what cannot be known: it counts against a release, unless the search is relaxed.
func (s *search) doubt() bool {
	s.unsure = true
	return s.relaxed
}

// problem says why the release itself cannot be taken. Today's version of a pin only has to allow the
// project's Python.
func (s *search) problem(name, version string) (*model.PinBlock, *unknown) {
	moves := s.moves(name, version)
	if moves && version == s.pins[name].Fix { // The later releases were compared when they were listed.
		if affected, _ := s.facts.Affected(name, version); affected {
			return &model.PinBlock{Package: name, Release: version, Problem: model.PinAffected}, nil
		}
	}
	if moves && s.facts.Release(name, version).Reason == model.PinNoWheel {
		return &model.PinBlock{Package: name, Release: version, Problem: model.PinNoWheel}, nil
	}
	release, err := s.release(name, version)
	if err != nil {
		return nil, err
	}
	switch flaw := s.flaw(release, version != s.pins[name].Version, moves); flaw {
	case "":
		return nil, nil
	case model.OfPython:
		return &model.PinBlock{Package: name, Release: version, Of: model.OfPython, Range: release.Python}, nil
	default:
		return &model.PinBlock{Package: name, Release: version, Problem: flaw}, nil
	}
}

// flaw checks one release: OfPython when it does not allow the project's Python, else a problem of
// model.PinBlock, or nothing. changed says that no file has the release today, and wheel that it needs one.
func (s *search) flaw(release model.PythonRelease, changed, wheel bool) string {
	allowed, known := s.allows(release.Python)
	switch {
	case known && !allowed, !known && changed && !s.doubt():
		return model.OfPython
	case !changed:
		return ""
	case release.Withdrawn:
		return model.PinWithdrawn
	case wheel && len(release.Wheels) == 0:
		return model.PinNoWheel
	case wheel && !s.serves(release):
		return model.PinNoWheelForPython
	case s.MinAge <= 0:
		return ""
	}
	published, err := time.Parse(time.RFC3339, release.Published)
	switch {
	case err != nil && !s.doubt():
		return model.PinAgeUnknown
	case err == nil && published.Add(s.MinAge).After(s.Now):
		return model.PinTooNew
	}
	return ""
}

// allows decides a range of Python versions on the project's Python. A line is allowed when all its
// releases are.
func (s *search) allows(spec string) (allowed, known bool) {
	if spec == "" {
		return true, true
	}
	if strings.Count(s.Python, ".") > 1 {
		return model.MatchPythonSpecifier(s.Python, spec)
	}
	match, _ := model.PythonSpecifierOnLine(spec, s.Python)
	return match == model.LineAll, match == model.LineAll || match == model.LineNone
}

// line is the X.Y of a Python version.
func line(version string) string {
	parts := strings.SplitN(version, ".", 3)
	return strings.Join(parts[:min(len(parts), 2)], ".")
}
