package pythonset

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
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
	// chosen are the choices of this file that have a version, in order. now is what follows from their versions,
	// nil until somebody asks. It stays until one of them changes, so a try costs the files that it concerns.
	chosen []choice
	now    *state
}

// state is what a file requires with the versions chosen so far, and the choice that it needs next.
type state struct {
	demands []demand
	next    choice
	because []choice // the choices without which the file would not ask for next
	open    bool     // next is there
}

// read finds the choices. Two pins are one choice when they share a line, because a line has one text. The order
// in which the files are given plays no part.
func (s *search) read(files []Problem) {
	files = slices.Clone(files)
	slices.SortFunc(files, Problem.compare)
	owner := map[string]string{} // Each mark of a pin leads to the first mark of its choice.
	var first func(string) string
	first = func(mark string) string {
		if up, ok := owner[mark]; ok && up != mark {
			return first(up)
		}
		return mark
	}
	marks := func(i int, pin Pin) []string {
		out := []string{fmt.Sprintf("pin %d %s", i, pin.Name)}
		for _, at := range pin.At {
			out = append(out, fmt.Sprintf("line %d %s %s", at.Line, at.File, pin.Name))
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
			s.in[c] = append(s.in[c], i)
		}
		s.files = append(s.files, &f)
	}
}

// parts are the files that share a line, directly or through others. What one part gets does not concern the
// others.
func (s *search) parts() (out [][]int) {
	seen := map[int]bool{}
	var add func(i int)
	add = func(i int) {
		if seen[i] {
			return
		}
		seen[i] = true
		out[len(out)-1] = append(out[len(out)-1], i)
		for _, c := range s.files[i].choices {
			for _, k := range s.in[c] {
				add(k)
			}
		}
	}
	for i := range s.files {
		if !seen[i] {
			out = append(out, nil)
			add(i)
			slices.Sort(out[len(out)-1])
		}
	}
	return out
}

// compare orders files by what they say, and only equal ones by their names.
func (p Problem) compare(o Problem) int {
	return cmp.Or(strings.Compare(p.content(), o.content()), strings.Compare(fmt.Sprint(p.Pins, p.Lines), fmt.Sprint(o.Pins, o.Lines)))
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
	all.Affected = all.Affected || pin.Affected
	for _, at := range pin.At {
		if !slices.Contains(all.At, at) {
			all.At = append(all.At, at)
		}
	}
	s.pins[c] = all
}

// of gives the choice for a package in a file.
func (s *search) of(i int, name string) choice {
	if c, pinned := s.files[i].choices[name]; pinned {
		return c
	}
	return choice{name: name, group: i}
}

// with are the files that have a choice.
func (s *search) with(c choice) []int {
	if c.pinned() {
		return s.in[c]
	}
	return []int{c.group}
}

// set gives a choice its version, or takes it away with "". Only the files that have it can say something else then.
func (s *search) set(c choice, version string) {
	_, had := s.chosen[c]
	if s.chosen[c] = version; version == "" {
		delete(s.chosen, c)
	}
	for _, i := range s.with(c) {
		f := s.files[i]
		f.now = nil
		switch at, _ := slices.BinarySearchFunc(f.chosen, c, choice.compare); {
		case had && version == "":
			f.chosen = slices.Delete(f.chosen, at, at+1)
		case !had && version != "":
			f.chosen = slices.Insert(f.chosen, at, c)
		}
	}
}

// counts says whether the versions of a file have to fit together: when it has a required fix, or when one of
// its pins moves. Without the first, movers are the choices because of which it counts. Of a file in which
// nothing changes nobody asks whether it fits.
func (s *search) counts(i int) (movers []choice, counts bool) {
	for _, c := range s.files[i].choices {
		if s.required[c] {
			return nil, true
		}
	}
	for _, c := range s.files[i].chosen {
		if c.moves(s.chosen[c]) {
			movers = append(movers, c)
		}
	}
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
	return pinned && len(s.in[c]) > 1 && !s.present(i, pin)
}

func (s *search) fromAddress(i int, name string) bool {
	return slices.Contains(s.files[i].Elsewhere, name)
}
