package pythonset

import (
	"maps"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// edge is one requirement of a release that counts for the extras asked of it.
type edge struct {
	name, spec, condition string
	extras                []string
}

// demands lists what the files and the chosen releases require. A requirement can ask a package for
// extras, which adds requirements of that package, so the list grows until nothing is new.
func (s *search) demands() ([]demand, *unknown) {
	extras, givers := map[string][]string{}, map[string][]string{}
	ask := func(name string, names, sources []string) (grown bool) {
		for _, extra := range names {
			if !slices.Contains(extras[name], extra) {
				extras[name], grown = append(extras[name], extra), true
				givers[name] = append(givers[name], sources...)
			}
		}
		return grown
	}
	for _, pin := range s.pins {
		s.unsure = s.unsure || pin.Condition != ""
		if !pin.Constraint && (pin.Condition == "" || !s.relaxed) {
			ask(pin.Name, pin.Extras, nil)
		}
	}
	var fixed []demand
	for _, line := range s.Lines {
		if line.Condition != "" {
			s.unsure = true
			if s.relaxed {
				continue
			}
		}
		if !line.Constraint {
			ask(line.Name, line.Extras, nil)
		}
		// The name on such a line is not proven public. Only a pin or a release makes it known.
		_, pinned := s.pins[line.Name]
		fixed = append(fixed, demand{name: line.Name, spec: line.Range, weak: line.Constraint || !pinned,
			block: model.PinBlock{File: line.File, Line: line.Number, Of: line.Name, Range: line.Range, Condition: line.Condition}})
	}
	for {
		out, grown := slices.Clone(fixed), false
		for _, name := range slices.Sorted(maps.Keys(s.chosen)) {
			edges, err := s.needs(name, s.chosen[name], extras[name])
			if err != nil {
				return nil, err
			}
			sources := append([]string{name}, givers[name]...)
			for _, e := range edges {
				grown = ask(e.name, e.extras, sources) || grown
				out = append(out, demand{name: e.name, spec: e.spec, sources: sources,
					block: model.PinBlock{Package: name, Release: s.chosen[name], Of: e.name, Range: e.spec, Condition: e.condition}})
			}
		}
		if !grown {
			return out, nil
		}
	}
}

// needs gives the requirements of a release that count when its extras are asked. A condition that
// cannot be decided counts as true, unless the search is relaxed.
func (s *search) needs(name, version string, extras []string) ([]edge, *unknown) {
	extras = slices.Sorted(slices.Values(extras))
	key := name + "@" + version + "[" + strings.Join(extras, ",") + "]"
	if edges, held := s.edges[key]; held {
		return edges, nil
	}
	release, err := s.release(name, version)
	if err != nil {
		return nil, err
	}
	edges := []edge{}
	if release.Needs == nil {
		s.edges[key] = edges
		return edges, nil
	}
	// An extra can bundle others by naming its own package: all = ["app[redis]"].
	for grown := true; grown; {
		grown, edges = false, edges[:0]
		for _, text := range *release.Needs {
			r, _ := model.ParsePythonRequirement(text)
			active, known := model.PythonRequirementActive(r.Marker, s.Environment, extras)
			if !known {
				s.unsure = true
				active = !s.relaxed
			}
			if !active {
				continue
			}
			if r.Name == name {
				for _, extra := range r.ExtraNames {
					if !slices.Contains(extras, extra) {
						extras, grown = append(extras, extra), true
					}
				}
				continue
			}
			e := edge{name: r.Name, spec: r.Specifier, extras: r.ExtraNames}
			if !known {
				e.condition = r.Marker
			}
			edges = append(edges, e)
		}
	}
	s.edges[key] = edges
	return edges, nil
}

// release reads one release. Without its needs the search ends, except for a release without any wheel
// that is not a move of a pin: what it needs is reported as not checked.
func (s *search) release(name, version string) (model.PythonRelease, *unknown) {
	release := s.facts.Release(name, version)
	if release.Needs == nil && (release.Reason != model.PinNoWheel || s.moves(name, version)) {
		return release, &unknown{release.Reason, name, version}
	}
	return release, nil
}

// broken lists the demands that the chosen releases do not meet.
func (s *search) broken() ([]demand, *unknown) {
	demands, err := s.demands()
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(demands, func(d demand) bool {
		version, chosen := s.chosen[d.name]
		if !chosen && slices.Contains(s.Elsewhere, d.name) {
			return s.acceptsElsewhere(d)
		}
		return !chosen || s.accepts(d, version)
	}), nil
}

// acceptsElsewhere decides a demand on a package whose version is not known. What asks for it today is
// met today; whether a changed release is met cannot be decided.
func (s *search) acceptsElsewhere(d demand) bool {
	if d.spec == "*" || d.block.Package == "" || s.pins[d.block.Package].Version == d.block.Release {
		return true
	}
	s.unsure = true
	return s.relaxed
}

func (s *search) accepts(d demand, version string) bool {
	if d.spec == "*" {
		return true
	}
	key := [2]string{version, d.spec}
	match, held := s.matches[key]
	if !held {
		fits, known := model.MatchPythonSpecifier(version, d.spec)
		match = [2]bool{fits, known}
		s.matches[key] = match
	}
	if !match[1] {
		s.unsure = true
		return s.relaxed
	}
	return match[0]
}
