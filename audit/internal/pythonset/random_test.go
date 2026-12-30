package pythonset

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// The random test compares the search with trying every combination. This file decides what fits by
// itself, on whole numbers as versions, so that it shares no rule with the search.

type madeNeed struct {
	on       string
	low, end int // on accepts low <= version < end
	// asks requests the extra x of the package; when is the condition: "", extra, platform or old.
	asks bool
	when string
}

type madeRelease struct {
	needs                    []madeNeed
	newPython, noWheel, gone bool
	affected                 bool
	// source marks a release without any wheel, whose needs nobody knows.
	source bool
}

type madeWorld struct {
	releases map[string]map[int]madeRelease
	pins     map[string]madePin
	lines    []madeNeed // when is constraint, platform or empty
}

type madePin struct {
	today, fix, rank int
	constraint, asks bool
	platform         bool
}

const madeVersions = 4

var madeConditions = map[string]string{"extra": `extra == "x"`, "platform": `sys_platform == "win32"`, "old": `python_version < "3.10"`}

func (n madeNeed) spec() string {
	return strings.Trim(fmt.Sprintf(">=%d,<%d", n.low, n.end), ",")
}

func makeWorld(r *rand.Rand) madeWorld {
	names := []string{"a", "b", "c", "d"}
	w := madeWorld{releases: map[string]map[int]madeRelease{}, pins: map[string]madePin{}}
	need := func() madeNeed {
		n := madeNeed{on: names[r.IntN(len(names))], low: 1 + r.IntN(3), asks: r.IntN(4) == 0}
		n.end = n.low + 1 + r.IntN(madeVersions)
		return n
	}
	for _, name := range names {
		w.releases[name] = map[int]madeRelease{}
		for v := 1; v <= madeVersions; v++ {
			release := madeRelease{newPython: r.IntN(12) == 0, noWheel: r.IntN(14) == 0, gone: r.IntN(14) == 0, affected: r.IntN(10) == 0, source: r.IntN(10) == 0}
			for range r.IntN(4) {
				if n := need(); n.on != name {
					n.when = []string{"", "", "", "", "extra", "platform", "old"}[r.IntN(7)]
					release.needs = append(release.needs, n)
				}
			}
			w.releases[name][v] = release
		}
	}
	for i, name := range names[:2+r.IntN(2)] {
		pin := madePin{today: 1 + r.IntN(2), rank: r.IntN(2), constraint: r.IntN(6) == 0, asks: r.IntN(4) == 0, platform: r.IntN(12) == 0}
		if i > 0 && pin.constraint {
			// The audit tool does not see a constraint, so it has no fix, and pip ignores its extras.
			pin.asks = false
		} else if pin.constraint = false; i == 0 || r.IntN(2) == 0 {
			pin.fix = pin.today + 1 + r.IntN(2)
		}
		w.pins[name] = pin
		// Today's files can be installed, some of them only by building a release.
		today := w.releases[name][pin.today]
		today.newPython, today.source = false, r.IntN(5) == 0
		w.releases[name][pin.today] = today
	}
	if r.IntN(4) == 0 {
		line := need()
		line.when = []string{"", "constraint", "platform"}[r.IntN(3)]
		w.lines = append(w.lines, line)
	}
	return w
}

func (w madeWorld) problem() Problem {
	p := Problem{Python: "3.12", Environment: map[string]string{"python_version": "3.12", "python_full_version": model.LinePrefix + "3.12"}}
	extras := func(asks bool) []string {
		if asks {
			return []string{"x"}
		}
		return nil
	}
	for _, name := range slices.Sorted(maps.Keys(w.pins)) {
		made := w.pins[name]
		pin := Pin{Name: name, Version: fmt.Sprint(made.today), Rank: made.rank, Constraint: made.constraint, Extras: extras(made.asks)}
		if made.fix != 0 {
			pin.Fix = fmt.Sprint(made.fix)
		}
		if made.platform {
			pin.Condition = madeConditions["platform"]
		}
		p.Pins = append(p.Pins, pin)
	}
	for i, l := range w.lines {
		p.Lines = append(p.Lines, Line{Name: l.on, Range: l.spec(), Extras: extras(l.asks), Constraint: l.when == "constraint", Condition: map[bool]string{true: madeConditions["platform"]}[l.when == "platform"],
			File: "requirements.txt", Number: i + 1})
	}
	return p
}

func (w madeWorld) Release(name, version string) model.PythonRelease {
	var v int
	_, _ = fmt.Sscan(version, &v)
	made := w.releases[name][v]
	needs := []string{}
	for _, n := range made.needs {
		text := n.on
		if n.asks {
			text += "[x]"
		}
		text += n.spec()
		if n.when != "" {
			text += "; " + madeConditions[n.when]
		}
		needs = append(needs, text)
	}
	release := made.facts()
	if release.Needs = &needs; made.source {
		release.Needs, release.Reason = nil, model.PinNoWheel
	}
	return release
}

func (r madeRelease) facts() model.PythonRelease {
	out := model.PythonRelease{Wheels: []string{"py3-none"}, Withdrawn: r.gone}
	if r.noWheel {
		out.Wheels = []string{"cp38-cp38"}
	}
	if r.source {
		out.Wheels = nil
	}
	if r.newPython {
		out.Python = ">=3.13"
	}
	return out
}

func (w madeWorld) Index(name string, _ bool) Index {
	index := Index{Releases: map[string]model.PythonRelease{}, Affected: func(version string) (bool, bool) {
		var v int
		_, _ = fmt.Sscan(version, &v)
		return w.releases[name][v].affected, true
	}}
	for v, release := range w.releases[name] {
		index.Releases[fmt.Sprint(v)] = release.facts()
	}
	return index
}

func (w madeWorld) Affected(name, version string) (bool, string) {
	affected, _ := w.Index(name, true).Affected(version)
	return affected, ""
}

// allowed says whether a version of a package can be in a set that has to take the given fixes.
func (w madeWorld) allowed(name string, v int, required map[string]bool, relaxed bool) bool {
	pin, pinned := w.pins[name]
	if v == 0 {
		return !required[name] && (!pinned || pin.constraint || pin.platform && relaxed)
	}
	release := w.releases[name][v]
	if pinned && v == pin.today && !required[name] {
		return !release.newPython
	}
	if release.newPython || release.gone {
		return false
	}
	switch {
	case !pinned:
		return true // pip builds a release without a wheel.
	case release.noWheel || release.source:
		return false
	case pin.fix != 0:
		return v >= pin.fix && !release.affected
	}
	return v > pin.today && !release.affected
}

// fits says whether every requirement that counts holds in one combination. 0 stands for "not in it".
func (w madeWorld) fits(set map[string]int, relaxed bool) bool {
	asked := map[string]bool{}
	for name, pin := range w.pins {
		asked[name] = pin.asks && !pin.constraint && !(pin.platform && relaxed)
	}
	for range set { // Each round can add the extra of one more package.
		for _, l := range w.lines {
			// A line without an exact version brings in only a package that another file pins.
			_, pinned := w.pins[l.on]
			if l.when == "platform" && relaxed || set[l.on] == 0 && (l.when == "constraint" || !pinned) {
				continue
			}
			if v := set[l.on]; v < l.low || v >= l.end {
				return false
			}
			asked[l.on] = asked[l.on] || l.asks && l.when != "constraint"
		}
		for name, chosen := range set {
			release := w.releases[name][chosen]
			for _, n := range release.needs {
				if release.source || n.when == "old" || n.when == "extra" && !asked[name] || n.when == "platform" && relaxed {
					continue
				}
				if v := set[n.on]; v < n.low || v >= n.end {
					return false
				}
				asked[n.on] = asked[n.on] || n.asks
			}
		}
	}
	return true
}

// any tries every combination that has the given fixes and the fixed versions.
func (w madeWorld) any(required map[string]bool, relaxed bool, fixed map[string][]int) bool {
	names := slices.Sorted(maps.Keys(w.releases))
	set := map[string]int{}
	var try func(int) bool
	try = func(i int) bool {
		if i == len(names) {
			return w.fits(set, relaxed)
		}
		for v := 0; v <= madeVersions; v++ {
			if only, ok := fixed[names[i]]; ok && !slices.Contains(only, v) || !w.allowed(names[i], v, required, relaxed) {
				continue
			}
			if set[names[i]] = v; try(i + 1) {
				return true
			}
		}
		return false
	}
	return try(0)
}

func TestFindAgainstAllCombinations(t *testing.T) {
	seen := map[string]int{}
	for seed := range uint64(20000) {
		w := makeWorld(rand.New(rand.NewPCG(seed, 13)))
		p := w.problem()
		got := Find(p, w, Share)
		if message := w.check(p, got, true); message != "" || slices.ContainsFunc(got.LeftOut, func(l model.PinLeftOut) bool { return slices.Contains(madeUnknown, l.Reason) }) {
			t.Fatalf("seed %d: %s\n%+v\n%+v", seed, message, got, w)
		}
		seen[got.Status]++
		if len(got.LeftOut) > 0 {
			seen["left out"]++
		}
		if slices.ContainsFunc(got.Changes, func(c model.PinChange) bool { return c.Why == model.PinNeeded }) {
			seen["needed"]++
		}
	}
	// A test that never meets a case says nothing about it.
	for _, kind := range []string{model.PinSetFound, model.PinSetNone, model.PinSetNotKnown, "left out", "needed"} {
		if seen[kind] < 50 {
			t.Errorf("%s: only %d of the made-up projects", kind, seen[kind])
		}
	}
}

// madeUnknown are the reasons of a step that did not end.
var madeUnknown = []string{model.PinTries, model.PinLookups, "metadata_unavailable"}

// check compares an answer with all combinations, and gives what is wrong. It takes over which steps did
// not end, and demands the right answer for each other one. all says that no fact was missing: only then
// each move must have its reason.
func (w madeWorld) check(p Problem, got model.PinSet, all bool) string {
	fixes := slices.DeleteFunc(slices.Clone(p.Pins), func(pin Pin) bool { return pin.Fix == "" })
	slices.SortStableFunc(fixes, func(a, b Pin) int { return a.Rank - b.Rank })
	gone := map[string]string{}
	for _, l := range got.LeftOut {
		if gone[l.Package] = l.Reason; len(l.By) == 0 && !slices.Contains(madeUnknown, l.Reason) {
			return l.Package + " is left out without a reason"
		}
	}
	kept, left, doubt := map[string]bool{}, map[string]string{}, false
	for _, pin := range fixes {
		kept[pin.Name] = true
		if reason := gone[pin.Name]; slices.Contains(madeUnknown, reason) {
			left[pin.Name], doubt = reason, true
		} else if w.any(kept, false, nil) {
			continue
		} else if left[pin.Name] = ""; w.any(kept, true, nil) {
			left[pin.Name], doubt = model.PinConditionUnknown, true
		}
		delete(kept, pin.Name)
	}
	want := model.PinSetFound
	if len(kept) == 0 {
		want = model.PinSetNone
		if doubt {
			want = model.PinSetNotKnown
		}
	}
	if got.Status != want {
		return "want " + want
	}
	if !maps.Equal(gone, left) {
		return fmt.Sprintf("want left out: %v", left)
	}
	if want != model.PinSetFound {
		return ""
	}
	versions := map[string][]int{}
	for name, pin := range w.pins {
		versions[name] = []int{pin.today}
		if pin.constraint || pin.platform {
			versions[name] = append(versions[name], 0)
		}
	}
	for _, c := range got.Changes {
		var to int
		_, _ = fmt.Sscan(c.To, &to)
		versions[c.Package] = []int{to}
		if c.Why == model.PinNeeded && len(c.By) == 0 && all || (c.Why == model.PinFix) != kept[c.Package] {
			return c.Package + " moves without a reason"
		}
	}
	if !w.any(kept, false, versions) {
		return "the versions do not fit together"
	}
	return ""
}
