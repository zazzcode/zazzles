// Package pythonset looks for one set of versions for the pins of Python requirements files: every
// fix that fits, and as few other moves as the order of the candidates gives. It reads facts through
// Facts and calls nothing else, so a replay on saved facts gives the same answer.
package pythonset

import (
	"cmp"
	"maps"
	"slices"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// Limits are the share of each step: the step that takes all fixes, and each one that adds a fix. A
// step that needs more does not know its answer, and the next one starts with a new share. They count
// what the search does and no time, so a replay ends each step at the same place.
type Limits struct {
	Tries int // choices
	Reads int // releases and indexes that no step before asked for
}

// Share is the share of a step.
var Share = Limits{Tries: 5000, Reads: 400}

// Facts supplies what PyPI states. An unknown fact carries its reason.
type Facts interface {
	Release(name, version string) model.PythonRelease
	// Index lists the releases of a package. With advisories it also says which of them are affected.
	Index(name string, advisories bool) Index
	// Affected says whether a known advisory names a release, or gives the reason why that is not known.
	Affected(name, version string) (affected bool, reason string)
}

// Index lists the releases of a package that are not withdrawn, without what they need.
type Index struct {
	Releases map[string]model.PythonRelease
	// Affected reports whether a release has a known advisory, and whether that could be decided.
	Affected func(version string) (affected, known bool)
	Reason   string
}

// Problem is what the files of a project say, and for which Python.
type Problem struct {
	// Python is an exact version or a line such as 3.10, and Environment has the values it gives to
	// the conditions of requirements.
	Python      string
	Environment map[string]string
	Pins        []Pin
	Lines       []Line
	// Elsewhere names packages that a line installs from an address, whose version is not known.
	Elsewhere []string
	// NotChecked are the lines and files that the search cannot look at. It only passes them on.
	NotChecked []model.PinNotChecked
	// MinAge is the minimum age of a release at Now.
	MinAge time.Duration
	Now    time.Time
}

// Pin is a package with an exact version.
type Pin struct {
	Name, Version string
	Extras        []string
	// Fix is the release that Audit names for the package's advisories, empty for none. Rank orders
	// the fixes, the most severe first.
	Fix  string
	Rank int
	// Constraint marks a pin that counts only when something needs the package. It has no fix and no
	// extras.
	Constraint bool
	// Condition is the condition of the pin's line when it cannot be decided.
	Condition string
	// At are the lines that state the version.
	At []model.PinLine
}

// Line is a requirement of a file without an exact version. Its package is looked up only when it has
// a pin or a release needs it. Otherwise it is reported as not checked.
type Line struct {
	Name, Range string
	Extras      []string
	Constraint  bool
	Condition   string
	File        string
	Number      int
}

// unknown ends a step: a fact is missing, so neither "fits" nor "does not fit" can be said.
type unknown struct{ reason, name, version string }

func (u *unknown) Error() string { return u.reason }

// counted asks for facts within the share of a step. asked has what any step asked for.
type counted struct {
	Facts
	asked map[string]bool
	left  int
}

func (c *counted) take(key string) bool {
	if !c.asked[key] && c.left > 0 {
		c.left--
		c.asked[key] = true
	}
	return c.asked[key]
}

func (c *counted) Release(name, version string) model.PythonRelease {
	if !c.take(name + "@" + version) {
		return model.PythonRelease{Reason: model.PinLookups}
	}
	return c.Facts.Release(name, version)
}

func (c *counted) Index(name string, advisories bool) Index {
	if !c.take(name) {
		return Index{Reason: model.PinLookups}
	}
	return c.Facts.Index(name, advisories)
}

// demand is one requirement that counts in the current choice.
type demand struct {
	name, spec string
	block      model.PinBlock
	// sources are the chosen packages without which the demand would not exist.
	sources []string
	// weak marks a constraint, or a line for a package without a pin: it limits the package and does
	// not bring it in.
	weak bool
}

type search struct {
	Problem
	facts *counted
	share Limits
	tries int // what is left of the step's tries
	pins  map[string]Pin
	// required are the packages whose fix has to be in the set.
	required map[string]bool
	// relaxed drops each requirement whose condition cannot be decided, and accepts what cannot be
	// compared. unsure says that the search met one of them while it was not relaxed.
	relaxed, unsure bool
	chosen          map[string]string
	edges           map[string][]edge
	lists           map[string][]string
	matches         map[[2]string][2]bool
}

// Find searches for the set.
func Find(p Problem, facts Facts, share Limits) model.PinSet {
	s := &search{Problem: p, facts: &counted{Facts: facts, asked: map[string]bool{}}, share: share, pins: map[string]Pin{}, matches: map[[2]string][2]bool{}}
	var fixes []Pin
	for _, pin := range p.Pins {
		s.pins[pin.Name] = pin
		if pin.Fix != "" {
			fixes = append(fixes, pin)
		}
	}
	out := model.PinSet{Status: model.PinSetFound, Changes: []model.PinChange{}, LeftOut: []model.PinLeftOut{}}
	if found, missing := s.collect(fixes, &out); !found {
		out.Status, out.Reason = model.PinSetNone, model.PinNoFixFits
		if missing != nil {
			out.Status, out.Reason, out.Package, out.Release = model.PinSetNotKnown, missing.reason, missing.name, missing.version
		}
	}
	s.explain(&out)
	out.NotChecked = append(s.notChecked(), p.NotChecked...)
	return out
}

// collect takes all fixes when they fit together. Otherwise it adds them one by one, the most severe
// first, and leaves out each one that has no set with those before it. A step that does not know its
// answer costs only its own fix. found says that a set has a fix, or that there is none to take and the pins fit.
// missing is what the first of the steps did not know.
func (s *search) collect(fixes []Pin, out *model.PinSet) (found bool, missing *unknown) {
	kept := map[string]bool{}
	for _, pin := range fixes {
		kept[pin.Name] = true
	}
	if found, _, missing = s.run(kept, false); found || len(fixes) == 0 {
		return found, missing
	}
	missing = nil // The steps below tell more.
	slices.SortStableFunc(fixes, func(a, b Pin) int { return cmp.Or(cmp.Compare(a.Rank, b.Rank), cmp.Compare(a.Name, b.Name)) })
	clear(kept)
	last := map[string]string{}
	for _, pin := range fixes {
		kept[pin.Name] = true
		fits, why, err := s.run(kept, false)
		if fits {
			last = s.chosen
			continue
		}
		if err == nil && s.unsure {
			if fits, _, err = s.run(kept, true); fits {
				err = &unknown{reason: model.PinConditionUnknown}
			}
		}
		left := model.PinLeftOut{Package: pin.Name, From: pin.Version, To: pin.Fix, By: about(pin.Name, why)}
		if err != nil {
			left.Reason, missing = err.reason, cmp.Or(missing, err)
		}
		delete(kept, pin.Name)
		out.LeftOut = append(out.LeftOut, left)
	}
	s.start(kept, false)
	s.chosen = last
	// A step that did not end leaves open whether the fix fits. A later set can have it all the same.
	out.LeftOut = slices.DeleteFunc(out.LeftOut, func(l model.PinLeftOut) bool {
		version, in := last[l.Package]
		return in && s.moves(l.Package, version)
	})
	return len(out.LeftOut) < len(fixes), missing
}

// about leaves out the name of the package that an entry is about.
func about(name string, blocks []model.PinBlock) []model.PinBlock {
	blocks = append([]model.PinBlock{}, blocks...)
	for i := range blocks {
		if blocks[i].Of == name {
			blocks[i].Of = ""
		}
	}
	return blocks
}

func (s *search) start(required map[string]bool, relaxed bool) {
	s.required, s.relaxed, s.unsure = required, relaxed, false
	s.tries, s.facts.left = s.share.Tries, s.share.Reads
	s.chosen, s.edges, s.lists = map[string]string{}, map[string][]edge{}, map[string][]string{}
}

// run looks for a set with the required fixes, and names what stands in the way when there is none.
func (s *search) run(required map[string]bool, relaxed bool) (bool, []model.PinBlock, *unknown) {
	s.start(required, relaxed)
	for _, name := range s.Elsewhere {
		if required[name] {
			return false, nil, &unknown{reason: model.PinAddress, name: name}
		}
	}
	r, err := s.fill()
	return r.found, r.why, err
}

// result is the end of one part of the search. Without a set, blame has the chosen packages because of
// which there is none, and why says what stands in the way.
type result struct {
	found bool
	blame map[string]bool
	why   []model.PinBlock
	// asked marks a version that a requirement of another package excludes.
	asked bool
	// apart marks a failure in which the package that was tried plays no part.
	apart bool
}

func rejected(block model.PinBlock, blame ...string) result {
	r := result{blame: map[string]bool{}, why: []model.PinBlock{block}}
	for _, name := range blame {
		r.blame[name] = true
	}
	return r
}

// fill chooses a version for every package that is still open. Without a set the search goes back to
// the last of the packages to blame, because another choice for any other package cannot help.
func (s *search) fill() (result, *unknown) {
	demands, err := s.demands()
	if err != nil {
		return result{}, err
	}
	name := s.next(demands)
	if name == "" {
		return result{found: true}, nil
	}
	own := slices.DeleteFunc(demands, func(d demand) bool { return d.name != name })
	all := result{blame: map[string]bool{}}
	if pin, pinned := s.pins[name]; !pinned || !s.present(pin) {
		// Without the first requirement the package would not be in the set.
		for _, source := range own[slices.IndexFunc(own, func(d demand) bool { return !d.weak })].sources {
			all.blame[source] = true
		}
	}
	var other []model.PinBlock
	list, extended := s.first(name), false
	for i := 0; ; i++ {
		if i == len(list) && !extended {
			later, err := s.later(name)
			if err != nil {
				return result{}, err
			}
			list, extended = append(list, later...), true
		}
		if i == len(list) {
			break
		}
		r, err := s.try(name, list[i], own)
		if err != nil || r.found || r.apart {
			return r, err
		}
		maps.Copy(all.blame, r.blame)
		if r.asked && !slices.Contains(all.why, r.why[0]) {
			all.why = append(all.why, r.why[0])
		} else if !r.asked && (other == nil || i == 1 && other[0].Problem == model.PinAffected) {
			other = append(other, r.why...) // After an advisory, the next release says what is in the way.
		}
	}
	delete(all.blame, name)
	for _, block := range other {
		if !slices.Contains(all.why, block) {
			all.why = append(all.why, block)
		}
	}
	if len(all.why) == 0 {
		all.why = []model.PinBlock{{Package: name, Problem: model.PinNoRelease}}
	}
	return all, nil
}

// try takes one version of a package and goes on with the others. own are the requirements that the
// choice so far has for the package.
func (s *search) try(name, version string, own []demand) (result, *unknown) {
	for _, d := range own {
		if !s.accepts(d, version) {
			r := rejected(d.block, d.sources...)
			r.asked = true
			return r, nil
		}
	}
	problem, err := s.problem(name, version)
	if err != nil {
		return result{}, err
	}
	if problem != nil {
		return rejected(*problem), nil
	}
	s.chosen[name] = version
	r, err := s.follow(name)
	if err == nil && !r.found {
		delete(s.chosen, name)
	}
	return r, err
}

// follow checks the version just chosen against the others and chooses the rest.
func (s *search) follow(name string) (result, *unknown) {
	if s.tries--; s.tries < 0 {
		return result{}, &unknown{reason: model.PinTries}
	}
	broken, err := s.broken()
	if err != nil {
		return result{}, err
	}
	if len(broken) > 0 {
		return rejected(broken[0].block, append(broken[0].sources, broken[0].name)...), nil
	}
	r, err := s.fill()
	r.apart = !r.found && !r.blame[name]
	r.asked = false
	return r, err
}

// next gives the package to choose now: the required fixes, then the other pins, then what is not in
// the files, each by name.
func (s *search) next(demands []demand) string {
	wanted := map[string]bool{}
	for _, pin := range s.pins {
		wanted[pin.Name] = s.present(pin)
	}
	for _, d := range demands {
		wanted[d.name] = wanted[d.name] || !d.weak
	}
	group := func(name string) int {
		if s.required[name] {
			return 0
		} else if _, pinned := s.pins[name]; pinned {
			return 1
		}
		return 2
	}
	best := ""
	for _, name := range slices.Sorted(maps.Keys(wanted)) {
		_, done := s.chosen[name]
		if !wanted[name] || done || slices.Contains(s.Elsewhere, name) {
			continue
		}
		if best == "" || group(name) < group(best) {
			best = name
		}
	}
	return best
}

// present reports whether the pin's own line installs the package.
func (s *search) present(p Pin) bool {
	return !p.Constraint && (p.Condition == "" || !s.relaxed) || s.required[p.Name]
}
