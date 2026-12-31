package pythonset

import (
	"cmp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// edge is one requirement of a release that counts for the extras asked of it.
type edge struct {
	name, spec string
	extras     []string
	block      *model.PinBlock
}

// demands lists what the chosen releases require in the files that have a choice, as far as keep says so.
func (s *search) demands(c choice, keep func(demand) bool) (out []demand, err *unknown) {
	for _, i := range s.with(c) {
		now, err := s.state(i)
		if err != nil {
			return nil, err
		}
		for _, d := range now.demands {
			if keep(d) {
				out = append(out, d)
			}
		}
	}
	return out, nil
}

// state reads a file with the versions chosen so far. One that does not count asks for nothing.
func (s *search) state(i int) (*state, *unknown) {
	f := s.files[i]
	if f.now != nil {
		return f.now, nil
	}
	now := &state{}
	if movers, counts := s.counts(i); counts {
		var err *unknown
		if now.demands, err = s.fileDemands(i, movers); err != nil {
			return nil, err
		}
		s.next(i, movers, now)
	}
	f.now = now
	return now, nil
}

// next finds the choice that a file needs now: the required fixes, then the other pins, then what no file pins,
// each by name.
func (s *search) next(i int, movers []choice, now *state) {
	want := func(c choice, because []choice) {
		if _, done := s.chosen[c]; !done && !s.fromAddress(i, c.name) && (!now.open || s.before(c, now.next)) {
			now.next, now.because, now.open = c, because, true
		}
	}
	for _, pin := range s.files[i].pins {
		if s.present(i, pin) {
			want(s.of(i, pin.Name), movers)
		}
	}
	for _, d := range now.demands {
		if !d.weak {
			want(d.on, d.because())
		}
	}
}

// before says which choice comes first.
func (s *search) before(a, b choice) bool {
	group := func(c choice) int {
		switch {
		case s.required[c]:
			return 0
		case c.pinned():
			return 1
		}
		return 2
	}
	return cmp.Or(cmp.Compare(group(a), group(b)), a.compare(b)) < 0
}

// fileDemands lists the requirements in one file. A requirement can ask a package for extras, which adds
// requirements of that package, so the list grows until nothing is new.
func (s *search) fileDemands(i int, movers []choice) ([]demand, *unknown) {
	f := s.files[i]
	extras, givers := map[string][]string{}, map[string][]choice{}
	ask := func(name string, names []string, sources []choice) (grown bool) {
		for _, extra := range names {
			if !slices.Contains(extras[name], extra) {
				extras[name], grown = append(extras[name], extra), true
				givers[name] = append(givers[name], sources...)
			}
		}
		return grown
	}
	for _, pin := range f.pins {
		s.unsure = s.unsure || pin.Condition != ""
		if !pin.Constraint && (pin.Condition == "" || !s.relaxed) {
			ask(pin.Name, pin.Extras, nil)
		}
	}
	var fixed []demand
	for _, line := range f.Lines {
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
		_, pinned := f.pins[line.Name]
		fixed = append(fixed, demand{file: i, on: s.of(i, line.Name), spec: line.Range, movers: movers, weak: line.Constraint || !pinned,
			block: &model.PinBlock{File: line.File, Line: line.Number, Of: line.Name, Range: line.Range, Condition: line.Condition}})
	}
	asked := map[choice]bool{} // of the pins that this file installs only when something asks for them
	absent := func(c choice) bool { return s.onlyElsewhere(i, c) && !asked[c] }
	for {
		out, grown := append(make([]demand, 0, 4*len(f.chosen)), fixed...), false
		for _, c := range f.chosen {
			if absent(c) {
				continue
			}
			edges, err := s.needs(c, s.chosen[c], extras[c.name])
			if err != nil {
				return nil, err
			}
			sources := append([]choice{c}, givers[c.name]...)
			for _, e := range edges {
				grown = ask(e.name, e.extras, sources) || grown
				out = append(out, demand{file: i, on: s.of(i, e.name), spec: e.spec, sources: sources, movers: movers, block: e.block})
			}
		}
		for _, d := range out {
			if !d.weak && absent(d.on) {
				asked[d.on], grown = true, true
				givers[d.on.name] = append(givers[d.on.name], d.sources...)
			}
		}
		if grown {
			continue
		}
		for k, d := range out {
			if d.weak && asked[d.on] {
				out[k].sources = givers[d.on.name]
			}
		}
		return slices.DeleteFunc(out, func(d demand) bool { return absent(d.on) }), nil
	}
}

// needs gives the requirements of a release that count when its extras are asked. A condition that
// cannot be decided counts as true, unless the search is relaxed.
func (s *search) needs(c choice, version string, extras []string) ([]edge, *unknown) {
	extras = slices.Sorted(slices.Values(extras))
	key := c.name + "@" + version + "[" + strings.Join(extras, ",") + "]"
	if edges, held := s.edges[key]; held {
		return edges, nil
	}
	release, err := s.release(c, version)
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
			if r.Name == c.name {
				for _, extra := range r.ExtraNames {
					if !slices.Contains(extras, extra) {
						extras, grown = append(extras, extra), true
					}
				}
				continue
			}
			e := edge{name: r.Name, spec: r.Specifier, extras: r.ExtraNames, block: &model.PinBlock{Package: c.name, Release: version, Of: r.Name, Range: r.Specifier}}
			if !known {
				e.block.Condition = r.Marker
			}
			edges = append(edges, e)
		}
	}
	s.edges[key] = edges
	return edges, nil
}

// release reads one release. Without its needs the search ends, except for a release without any wheel
// that is not a move of a pin: what it needs is reported as not checked.
func (s *search) release(c choice, version string) (model.PythonRelease, *unknown) {
	release := s.facts.Release(c.name, version)
	if release.Needs == nil && (release.Reason != model.PinNoWheel || c.moves(version)) {
		return release, &unknown{release.Reason, c.name, version}
	}
	return release, nil
}

// broken lists the demands that the chosen releases do not meet in the files that have a choice.
func (s *search) broken(c choice) ([]demand, *unknown) {
	return s.demands(c, func(d demand) bool {
		version, chosen := s.chosen[d.on]
		if !chosen && s.fromAddress(d.file, d.on.name) {
			return !s.acceptsElsewhere(d)
		}
		return chosen && !s.accepts(d, version)
	})
}

// acceptsElsewhere decides a demand on a package whose version is not known. What asks for it today is
// met today; whether a changed release is met cannot be decided.
func (s *search) acceptsElsewhere(d demand) bool {
	if d.spec == "*" || d.block.Package == "" || s.of(d.file, d.block.Package).version == d.block.Release {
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
