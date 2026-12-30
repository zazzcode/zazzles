package pythonset

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// choice is what gets one version in the search: lines that change together, or without a version of today a
// package that a file does not pin. Several files can have a package more than once, and group tells these
// choices apart.
type choice struct {
	name, version string
	group         int
}

func (c choice) compare(o choice) int {
	return cmp.Or(cmp.Compare(c.name, o.name), cmp.Compare(c.version, o.version), cmp.Compare(c.group, o.group))
}

func (c choice) pinned() bool { return c.version != "" }

// moves reports whether a version is another one than the pin has today.
func (c choice) moves(version string) bool { return c.pinned() && c.version != version }

// file is one environment: a file with what it includes, or all files of a project together.
type file struct {
	Problem
	pins    map[string]Pin
	choices map[string]choice
}

// read finds the choices. Two pins are one choice when they share a line, because a line has one text. All pins
// of a version with an advisory are one too: the advisory counts once for the project, so it is closed in every
// file or in none. The order in which the files are given plays no part.
func (s *search) read(files []Problem) {
	files = slices.Clone(files)
	slices.SortFunc(files, func(a, b Problem) int {
		return cmp.Or(strings.Compare(a.content(), b.content()), strings.Compare(fmt.Sprint(a.Pins, a.Lines), fmt.Sprint(b.Pins, b.Lines)))
	})
	owner := map[string]string{} // Each mark of a pin leads to the first mark of its choice.
	var first func(string) string
	first = func(mark string) string {
		if up, ok := owner[mark]; ok && up != mark {
			return first(up)
		}
		return mark
	}
	affected := map[string]bool{}
	for _, p := range files {
		for _, pin := range p.Pins {
			key := pin.Name + " " + model.PythonVersionKey(pin.Version)
			affected[key] = affected[key] || pin.Affected || pin.Fix != ""
		}
	}
	marks := func(i int, pin Pin) []string {
		out := []string{fmt.Sprintf("pin %d %s", i, pin.Name)}
		for _, at := range pin.At {
			out = append(out, fmt.Sprintf("line %d %s %s", at.Line, at.File, pin.Name))
		}
		if key := pin.Name + " " + model.PythonVersionKey(pin.Version); affected[key] {
			out = append(out, "affected "+key)
		}
		return out
	}
	for i, p := range files {
		for _, pin := range p.Pins {
			all := marks(i, pin)
			for _, mark := range all[1:] {
				if a, b := first(all[0]), first(mark); a != b {
					owner[b] = a
				}
			}
		}
	}
	named, count := map[string]choice{}, map[string]int{}
	for i, p := range files {
		f := file{Problem: p, pins: map[string]Pin{}, choices: map[string]choice{}}
		for _, pin := range p.Pins {
			mark := first(marks(i, pin)[0])
			c, known := named[mark]
			if !known {
				key := pin.Name + "@" + pin.Version
				c = choice{pin.Name, pin.Version, count[key]}
				named[mark], count[key] = c, count[key]+1
			}
			f.pins[pin.Name], f.choices[pin.Name] = pin, c
			s.join(c, pin)
		}
		s.files = append(s.files, f)
	}
}

// content is what a file says, without its name.
func (p Problem) content() string {
	pins, lines := slices.Clone(p.Pins), slices.Clone(p.Lines)
	for i := range pins {
		pins[i].At = nil
	}
	for i := range lines {
		lines[i].File, lines[i].Number = "", 0
	}
	return fmt.Sprint(pins, lines, p.Elsewhere)
}

// join adds what one file says of a choice to what the others say.
func (s *search) join(c choice, pin Pin) {
	all, known := s.pins[c]
	if !known {
		all = Pin{Name: pin.Name, Version: c.version, Rank: pin.Rank}
	}
	if pin.Fix != "" {
		all.Fix, all.Rank = pin.Fix, pin.Rank
	}
	for _, at := range pin.At {
		if !slices.Contains(all.At, at) {
			all.At = append(all.At, at)
		}
	}
	s.pins[c] = all
	s.uses[c]++
}

// of gives the choice for a package in a file.
func (s *search) of(i int, name string) choice {
	if c, pinned := s.files[i].choices[name]; pinned {
		return c
	}
	return choice{name: name, group: i}
}

// has says whether a choice is one of a file.
func (s *search) has(i int, c choice) bool { return s.of(i, c.name) == c }

// counts says whether the versions of a file have to fit together: when it has a required fix, or when one of
// its pins moves. Without the first, movers are the choices because of which it counts. Of a file in which
// nothing changes nobody asks whether it fits.
func (s *search) counts(i int) (movers []choice, counts bool) {
	for c := range s.required {
		if s.has(i, c) {
			return nil, true
		}
	}
	for c, version := range s.chosen {
		if c.moves(version) && s.has(i, c) {
			movers = append(movers, c)
		}
	}
	slices.SortFunc(movers, choice.compare)
	return movers, len(movers) > 0
}

// present reports whether the pin's own line installs the package in a file.
func (s *search) present(i int, p Pin) bool {
	return !p.Constraint && (p.Condition == "" || !s.relaxed || s.required[s.of(i, p.Name)])
}

// onlyElsewhere says that a version was chosen for a pin because of another file, and that this file installs
// the package only when something here asks for it.
func (s *search) onlyElsewhere(i int, c choice) bool {
	pin, pinned := s.files[i].pins[c.name]
	return pinned && s.uses[c] > 1 && !s.present(i, pin)
}

func (s *search) fromAddress(i int, name string) bool {
	return slices.Contains(s.files[i].Elsewhere, name)
}
