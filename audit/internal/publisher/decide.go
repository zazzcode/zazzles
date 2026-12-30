package publisher

import (
	"math"
	"slices"
)

type readEntry struct {
	alternatives []alternative
	fixes        []fix
	readable     bool // the range
	shared       bool // the ranges are read, and not which of the names each one is for
	fixesKnown   bool // the fixes hold no other text
	near         bool // the entry names the package only nearly
}

// The rules work on ranks: every version an advisory names, and the ends of its fixes' release
// lines, sorted. A version has an even rank, and what lies between it and the next has the odd
// rank after it. Everything before the first version is -1.
type (
	rankedRange struct {
		low, high          int // the first rank inside, and the first one past it
		lowVersion         int
		highVersion        int
		open               bool // no upper bound
		exact              bool
		doubtful, doubtEnd int
	}
	rankedFix struct {
		at, from           int // from is the start of a placeholder's line, else at
		entry              int
		minorEnd           int
		majorStart         int
		majorEnd           int
		nextInMinor        bool // a higher fix lies in the same minor version
		highest, supported bool // highest of its major version; a range ends at it or below it there
	}
	rankedEntry struct {
		readEntry
		ranges []rankedRange
		fixes  []rankedFix
	}
	advisory struct {
		entries []rankedEntry
		fixes   []rankedFix // of the entries whose fixes hold no other text
		known   bool
	}
)

// decide evaluates the rules for the whole version line.
func (o order) decide(read []readEntry) []part {
	var named []string
	for _, e := range read {
		for _, alt := range e.alternatives {
			named = append(named, alt.low, alt.high, alt.doubtful.version, alt.doubtEnd)
		}
		for _, f := range e.fixes {
			line := f.line()
			named = append(named, f.at, f.from, o.minorEnd(line), o.majorStart(line), o.majorEnd(line))
		}
	}
	named = slices.DeleteFunc(named, func(v string) bool { return v == "" })
	slices.SortFunc(named, o.compare)
	named = slices.CompactFunc(named, func(x, y string) bool { return o.compare(x, y) == 0 })
	rank := func(version string) int {
		i, _ := slices.BinarySearchFunc(named, version, o.compare)
		return 2 * i
	}

	a := advisory{known: true}
	for i, e := range read {
		ranked := rankedEntry{readEntry: e}
		for _, alt := range e.alternatives {
			ranked.ranges = append(ranked.ranges, rankRange(alt, rank))
		}
		for _, f := range e.fixes {
			line := f.line()
			ranked.fixes = append(ranked.fixes, rankedFix{at: rank(f.at), from: rank(line), entry: i,
				minorEnd: rank(o.minorEnd(line)), majorStart: rank(o.majorStart(line)), majorEnd: rank(o.majorEnd(line))})
		}
		a.known = a.known && e.fixesKnown
		a.entries = append(a.entries, ranked)
	}
	a.linkFixes()

	places := []place{{}}
	for _, v := range named {
		places = append(places, place{version: v}, place{version: v, after: true})
	}
	var out []part
	for i, p := range places {
		state := a.state(i - 1)
		if last := len(out) - 1; last >= 0 {
			if out[last].state == state {
				continue
			}
			out[last].to = p
		}
		out = append(out, part{from: p, state: state})
	}
	return out
}

func rankRange(alt alternative, rank func(string) int) rankedRange {
	r := rankedRange{low: -1, lowVersion: -1, high: math.MaxInt, highVersion: math.MaxInt, open: alt.high == "", exact: alt.exact}
	if alt.low != "" {
		r.lowVersion = rank(alt.low)
		r.low = r.lowVersion
		if alt.lowOut {
			r.low++
		}
	}
	if !r.open {
		r.highVersion = rank(alt.high)
		r.high = r.highVersion
		if alt.highIn {
			r.high++
		}
	}
	if alt.doubtEnd != "" {
		r.doubtful, r.doubtEnd = rank(alt.doubtful.version), rank(alt.doubtEnd)
		if alt.doubtful.after {
			r.doubtful++
		}
	}
	return r
}

// linkFixes relates the readable fixes of all entries to one another and to the ranges.
func (a *advisory) linkFixes() {
	for _, e := range a.entries {
		if !e.fixesKnown {
			continue
		}
		a.fixes = append(a.fixes, e.fixes...)
	}
	for i := range a.fixes {
		f := &a.fixes[i]
		f.highest = true
		for _, other := range a.fixes {
			f.nextInMinor = f.nextInMinor || other.at > f.at && other.at < f.minorEnd
			f.highest = f.highest && (other.at <= f.at || other.at >= f.majorEnd)
		}
		for _, e := range a.entries {
			if e.shared {
				continue
			}
			for _, r := range e.ranges {
				f.supported = f.supported || r.highVersion <= f.at && r.highVersion >= f.majorStart
			}
		}
	}
}

// state gives the state at a rank. Affected wins over undecided, and undecided over clear.
func (a advisory) state(at int) State {
	result := Clear
	for i, e := range a.entries {
		state := Clear
		switch {
		case e.shared && a.outside(at, e):
		case !e.readable:
			state = a.unreadable(at, e)
		default:
			for _, r := range e.ranges {
				state = max(state, a.inRange(at, r, i))
			}
		}
		if e.near {
			state = min(state, Undecided)
		}
		result = max(result, state)
	}
	return result
}

// unreadable gives the state when an entry's range cannot be read: only from the advisory's highest
// fix on, and only in a major version that the entry itself names a fix for, is it settled.
func (a advisory) unreadable(at int, e rankedEntry) State {
	if a.known && !slices.ContainsFunc(a.fixes, func(f rankedFix) bool { return at < f.at }) &&
		slices.ContainsFunc(e.fixes, func(f rankedFix) bool { return at < f.majorEnd }) {
		return Clear
	}
	return Undecided
}

// outside says whether a place is past every range of an entry and past the fix that follows each one. No
// name of the entry is affected there, whichever range is for it.
func (a advisory) outside(at int, e rankedEntry) bool {
	return !slices.ContainsFunc(e.ranges, func(r rankedRange) bool {
		return at >= r.low && (at < r.high || a.inGap(at, r, rankedEntry{fixes: e.fixes}))
	})
}

func (a advisory) inRange(at int, r rankedRange, entry int) State {
	e := a.entries[entry]
	switch {
	case at < r.low:
		return Clear
	case at >= r.high:
		if a.inGap(at, r, e) && a.fixed(at, r, entry) != Clear {
			return Undecided
		}
		return Clear
	case r.exact:
		return Affected
	}
	reached := slices.ContainsFunc(e.fixes, func(f rankedFix) bool { return f.at > r.lowVersion && at >= f.at })
	if !e.fixesKnown && (reached || r.open && len(e.fixes) == 0) {
		return Undecided
	}
	if r.open && reached && !slices.ContainsFunc(e.fixes, func(f rankedFix) bool { return at < f.at }) {
		return Clear
	}
	state := a.fixed(at, r, entry)
	if state == Affected && at >= r.doubtful && at < r.doubtEnd {
		return Undecided
	}
	return state
}

// inGap reports a place past a range and below the entry's next fix, which the publisher left
// open. A later range that starts before that fix shows that there is no gap.
func (a advisory) inGap(at int, r rankedRange, e rankedEntry) bool {
	next := math.MaxInt
	for _, f := range e.fixes {
		if f.at >= r.highVersion {
			next = min(next, f.at)
		}
	}
	return next != math.MaxInt && at < next && !slices.ContainsFunc(e.ranges, func(other rankedRange) bool {
		return other.lowVersion >= r.highVersion && other != r && other.lowVersion < next
	})
}

// fixed applies the advisory's fixes to a place inside a range or in its gap. A fix at or below
// the start of the range never clears it. When the range starts in the fix's own major version,
// it says something about that line, and only the fixes of its own entry count. A range that ends
// later in a release line than the fix keeps the rest of that line open.
func (a advisory) fixed(at int, r rankedRange, entry int) State {
	usable := func(f rankedFix) bool {
		return f.at > r.lowVersion && (f.entry == entry || r.lowVersion < f.majorStart)
	}
	settles := func(f rankedFix, lineEnd int) bool { return r.highVersion <= f.at || r.highVersion >= lineEnd }
	result := Affected
	for _, f := range a.fixes {
		if !usable(f) {
			continue
		}
		switch {
		case at >= f.from && at < f.at:
			return Undecided // the line of a placeholder
		case at < f.at || at >= f.majorEnd:
		case at == f.at && r.highVersion == f.at && at < r.high:
			return Undecided // the range ends with the fix itself
		case at < f.minorEnd && !f.nextInMinor && settles(f, f.minorEnd),
			f.highest && f.supported && settles(f, f.majorEnd):
			result = Clear
		case at < f.minorEnd || f.highest:
			result = min(result, Undecided)
		}
	}
	return result
}
