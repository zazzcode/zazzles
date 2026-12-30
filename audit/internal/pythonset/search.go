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
	// Affected says that the version has a known advisory, with or without a fix.
	Affected bool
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

// demand is one requirement that counts in a file with the versions chosen so far.
type demand struct {
	file  int
	on    choice
	spec  string
	block model.PinBlock
	// sources are the choices without which the demand would not exist, and movers those because of which the
	// file counts.
	sources, movers []choice
	// weak marks a constraint, or a line for a package without a pin: it limits the package and does
	// not bring it in.
	weak bool
}

// because are the choices without which the demand would not count.
func (d demand) because() []choice { return slices.Concat(d.sources, d.movers) }

type search struct {
	Problem // the Python version and the minimum age, which are the same for all files
	files   []file
	facts   *counted
	share   Limits
	tries   int // what is left of the step's tries
	pins    map[choice]Pin
	uses    map[choice]int // how many files have the pin
	// required are the pins whose fix has to be in the set.
	required map[choice]bool
	// relaxed drops each requirement whose condition cannot be decided, and accepts what cannot be
	// compared. unsure says that the search met one of them while it was not relaxed.
	relaxed, unsure bool
	chosen          map[choice]string
	edges           map[string][]edge
	lists           map[choice][]string
	matches         map[[2]string][2]bool
}

// Find searches for the set of files that are installed together.
func Find(p Problem, facts Facts, share Limits) model.PinSet {
	return FindApart([]Problem{p}, facts, share)
}

// FindApart searches for one set of versions for files that nobody installs together. Each problem has what one
// of them says, for the same Python. It is one search: a line has one version in all files that have it, and
// each file with a change has to fit by itself. So a fix is left out because of what is in the set, and not
// because of the order of the files.
func FindApart(files []Problem, facts Facts, share Limits) model.PinSet {
	s := &search{Problem: files[0], facts: &counted{Facts: facts, asked: map[string]bool{}}, share: share, pins: map[choice]Pin{}, uses: map[choice]int{}, matches: map[[2]string][2]bool{}}
	s.read(files)
	var fixes []choice
	for c, pin := range s.pins {
		if pin.Fix != "" {
			fixes = append(fixes, c)
		}
	}
	slices.SortFunc(fixes, func(a, b choice) int { return cmp.Or(cmp.Compare(s.pins[a].Rank, s.pins[b].Rank), a.compare(b)) })
	out := model.PinSet{Status: model.PinSetFound, Changes: []model.PinChange{}, LeftOut: []model.PinLeftOut{}}
	if missing := s.collect(fixes, &out); len(out.LeftOut) == len(fixes) {
		out.Status, out.Reason = model.PinSetNone, model.PinNoFixFits
		if missing != nil {
			out.Status, out.Reason, out.Package, out.Release = model.PinSetNotKnown, missing.reason, missing.name, missing.version
		}
	}
	s.explain(&out)
	out.NotChecked = s.notChecked()
	return out
}

// collect takes all fixes when they fit together. Otherwise it adds them one by one, the most severe
// first, and leaves out each one that has no set with those before it. A step that does not know its
// answer costs only its own fix. missing is what the first of them did not know.
func (s *search) collect(fixes []choice, out *model.PinSet) (missing *unknown) {
	kept := map[choice]bool{}
	for _, c := range fixes {
		kept[c] = true
	}
	if found, _, _ := s.run(kept, false); found {
		return nil
	}
	clear(kept)
	last, left := map[choice]string{}, map[choice]model.PinLeftOut{}
	for _, c := range fixes {
		kept[c] = true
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
		one := model.PinLeftOut{Package: c.name, From: c.version, To: s.pins[c].Fix, By: about(c.name, why)}
		if err != nil {
			one.Reason, missing = err.reason, cmp.Or(missing, err)
		}
		delete(kept, c)
		left[c] = one
	}
	s.start(kept, false)
	s.chosen = last
	// A step that did not end leaves open whether the fix fits. A later set can have it all the same.
	for _, c := range fixes {
		one, without := left[c]
		if version, in := last[c]; without && !(in && c.moves(version)) {
			out.LeftOut = append(out.LeftOut, one)
		}
	}
	return missing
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

func (s *search) start(required map[choice]bool, relaxed bool) {
	s.required, s.relaxed, s.unsure = required, relaxed, false
	s.tries, s.facts.left = s.share.Tries, s.share.Reads
	s.chosen, s.edges, s.lists = map[choice]string{}, map[string][]edge{}, map[choice][]string{}
}

// run looks for a set with the required fixes, and names what stands in the way when there is none.
func (s *search) run(required map[choice]bool, relaxed bool) (bool, []model.PinBlock, *unknown) {
	s.start(required, relaxed)
	for i, f := range s.files {
		for _, name := range f.Elsewhere {
			if required[s.of(i, name)] {
				return false, nil, &unknown{reason: model.PinAddress, name: name}
			}
		}
	}
	r, err := s.fill()
	return r.found, r.why, err
}

// result is the end of one part of the search. Without a set, blame has the choices because of
// which there is none, and why says what stands in the way.
type result struct {
	found bool
	blame map[choice]bool
	why   []model.PinBlock
	// asked marks a version that a requirement of another package excludes.
	asked bool
	// apart marks a failure in which the package that was tried plays no part.
	apart bool
}

func rejected(block model.PinBlock, blame ...choice) result {
	r := result{blame: map[choice]bool{}, why: []model.PinBlock{block}}
	for _, c := range blame {
		r.blame[c] = true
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
	c, because, open := s.next(demands)
	if !open {
		return result{found: true}, nil
	}
	own := slices.DeleteFunc(demands, func(d demand) bool { return d.on != c })
	all := result{blame: map[choice]bool{}}
	for _, source := range because {
		all.blame[source] = true
	}
	var other []model.PinBlock
	list, extended := s.first(c), false
	for i := 0; ; i++ {
		if i == len(list) && !extended {
			later, err := s.later(c)
			if err != nil {
				return result{}, err
			}
			list, extended = append(list, later...), true
		}
		if i == len(list) {
			break
		}
		r, err := s.try(c, list[i], own)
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
	delete(all.blame, c)
	for _, block := range other {
		if !slices.Contains(all.why, block) {
			all.why = append(all.why, block)
		}
	}
	if len(all.why) == 0 {
		all.why = []model.PinBlock{{Package: c.name, Problem: model.PinNoRelease}}
	}
	return all, nil
}

// try takes one version of a package and goes on with the others. own are the requirements that the
// choice so far has for the package.
func (s *search) try(c choice, version string, own []demand) (result, *unknown) {
	for _, d := range own {
		if !s.accepts(d, version) {
			r := rejected(d.block, d.because()...)
			r.asked = true
			return r, nil
		}
	}
	problem, err := s.problem(c, version)
	if err != nil {
		return result{}, err
	}
	if problem != nil {
		return rejected(*problem), nil
	}
	s.chosen[c] = version
	r, err := s.follow(c)
	if err == nil && !r.found {
		delete(s.chosen, c)
	}
	return r, err
}

// follow checks the version just chosen against the others and chooses the rest.
func (s *search) follow(c choice) (result, *unknown) {
	if s.tries--; s.tries < 0 {
		return result{}, &unknown{reason: model.PinTries}
	}
	broken, err := s.broken()
	if err != nil {
		return result{}, err
	}
	if len(broken) > 0 {
		return rejected(broken[0].block, append(broken[0].because(), broken[0].on)...), nil
	}
	r, err := s.fill()
	r.apart = !r.found && !r.blame[c]
	r.asked = false
	return r, err
}

// next gives the choice to make now: the required fixes, then the other pins, then what no file pins, each by
// name. because are the choices without which nobody would ask for it.
func (s *search) next(demands []demand) (best choice, because []choice, open bool) {
	wanted := map[choice][]choice{}
	want := func(i int, c choice, because []choice) {
		_, done := s.chosen[c]
		if _, held := wanted[c]; !held && !done && !s.fromAddress(i, c.name) {
			wanted[c] = because
		}
	}
	for i, f := range s.files {
		movers, counts := s.counts(i)
		for _, pin := range f.pins {
			if counts && s.present(i, pin) {
				want(i, s.of(i, pin.Name), movers)
			}
		}
	}
	for _, d := range demands {
		if !d.weak {
			want(d.file, d.on, d.because())
		}
	}
	group := func(c choice) int {
		switch {
		case s.required[c]:
			return 0
		case c.pinned():
			return 1
		}
		return 2
	}
	for c := range wanted {
		if !open || cmp.Or(cmp.Compare(group(c), group(best)), c.compare(best)) < 0 {
			best, open = c, true
		}
	}
	return best, wanted[best], open
}
