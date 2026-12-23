// Package publisher reads the advisories a package's publisher lists in its own repository and
// decides which versions they affect. Publishers write ranges and fixes by hand; a version is
// clear only when the text gives a reason, and undecided when it does not settle the question.
package publisher

import (
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// Entry is one package entry of a publisher's advisory, as written.
type Entry struct {
	Ecosystem string `json:"ecosystem"`
	Package   string `json:"package"`
	Range     string `json:"range"`
	Patched   string `json:"patched,omitempty"`
}

// State is what an advisory says about a version.
type State int

const (
	Clear State = iota
	Undecided
	Affected
)

func (s State) String() string { return [...]string{"clear", "undecided", "affected"}[s] }

// part is a stretch of the version line with one state. A zero to means no end.
type part struct {
	from, to place
	state    State
}

// Line is the whole version line of one package under one advisory.
type Line struct {
	ecosystem string
	order     order
	parts     []part
	fixes     []string
}

type readEntry struct {
	alternatives []alternative
	fixes        []fix
	readable     bool // the range
	fixesKnown   bool // every fix
	near         bool // the entry names the package only nearly
}

type advisory struct {
	order
	entries []readEntry
	fixes   []fix
}

// Match reads the entries of one advisory for a package. It returns false when none names it.
func Match(ecosystem, name string, entries []Entry) (Line, bool) {
	a := advisory{order: orderOf(ecosystem)}
	named := entriesFor(ecosystem, name, entries)
	if len(named) == 0 {
		return Line{}, false
	}
	for _, n := range named {
		e := readEntry{near: n.near}
		e.alternatives, e.readable = a.alternatives(n.Range)
		e.fixes, e.fixesKnown = a.order.fixes(n.Patched)
		a.entries = append(a.entries, e)
		a.fixes = append(a.fixes, e.fixes...)
	}
	l := Line{ecosystem: ecosystem, order: a.order}
	for _, f := range a.fixes {
		if f.from == "" {
			l.fixes = append(l.fixes, f.at)
		}
	}
	slices.SortFunc(l.fixes, a.compare)
	l.fixes = slices.CompactFunc(l.fixes, func(x, y string) bool { return a.compare(x, y) == 0 })
	l.parts = a.parts()
	return l, true
}

type namedEntry struct {
	Entry
	near bool
}

// entriesFor selects the entries that name a package. A near miss counts only without an exact
// entry: another or no ecosystem, a trailing slash, an owner prefix or a .js suffix.
func entriesFor(ecosystem, name string, entries []Entry) []namedEntry {
	want, feed := normalName(ecosystem, name), feedName(ecosystem)
	if want == "" {
		return nil
	}
	var exact, near []namedEntry
	for _, e := range entries {
		kind := strings.ToLower(strings.TrimSpace(e.Ecosystem))
		if kind != feed && kind != "other" && kind != "" {
			continue
		}
		written := strings.TrimSpace(e.Package)
		if kind == feed && normalName(ecosystem, written) == want {
			exact = append(exact, namedEntry{e, false})
			continue
		}
		written = strings.TrimSuffix(written, "/")
		short := written
		if _, rest, found := strings.Cut(written, "/"); found && ecosystem != "php" && !strings.HasPrefix(written, "@") {
			short = rest
		}
		for _, candidate := range []string{written, short, strings.TrimSuffix(short, ".js")} {
			if normalName(ecosystem, candidate) == want {
				near = append(near, namedEntry{e, true})
				break
			}
		}
	}
	if len(exact) > 0 {
		return exact
	}
	return near
}

// feedName is GitHub's name of an ecosystem.
func feedName(ecosystem string) string {
	switch ecosystem {
	case "python":
		return "pip"
	case "php":
		return "composer"
	}
	return "npm"
}

func normalName(ecosystem, name string) string {
	switch ecosystem {
	case "python":
		return model.PythonPackage(name)
	case "php":
		return strings.ToLower(name)
	}
	return name
}

// parts evaluates the rules at every version the advisory names and between each two of them.
func (a advisory) parts() []part {
	var named []string
	add := func(versions ...string) {
		for _, v := range versions {
			if v != "" {
				named = append(named, v)
			}
		}
	}
	for _, e := range a.entries {
		for _, alt := range e.alternatives {
			add(alt.low, alt.high, alt.doubtful.version, alt.doubtEnd)
		}
	}
	for _, f := range a.fixes {
		add(f.at, f.from, a.minorEnd(f.at), a.majorEnd(f.at))
	}
	slices.SortFunc(named, a.compare)
	named = slices.CompactFunc(named, func(x, y string) bool { return a.compare(x, y) == 0 })
	probes := []place{{}}
	for _, v := range named {
		probes = append(probes, place{version: v}, place{version: v, after: true})
	}
	var out []part
	for _, p := range probes {
		state := a.decide(p)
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

// decide gives the state at a place. Affected wins over undecided, and undecided over clear.
func (a advisory) decide(p place) State {
	result := Clear
	for _, e := range a.entries {
		state := a.decideEntry(p, e)
		if e.near {
			state = min(state, Undecided)
		}
		result = max(result, state)
	}
	return result
}

func (a advisory) decideEntry(p place, e readEntry) State {
	if !e.readable {
		if len(a.fixes) == 0 {
			return Undecided
		}
		for _, other := range a.entries {
			if !other.fixesKnown {
				return Undecided
			}
		}
		for _, f := range a.fixes {
			if a.against(p, f.at) < 0 {
				return Undecided
			}
		}
		return Clear
	}
	result := Clear
	for _, alt := range e.alternatives {
		result = max(result, a.decideAlternative(p, alt, e))
	}
	return result
}

func (a advisory) decideAlternative(p place, alt alternative, e readEntry) State {
	if alt.low != "" {
		if n := a.against(p, alt.low); n < 0 || n == 0 && alt.lowOut {
			return Clear
		}
	}
	if a.past(p, alt) {
		if a.inGap(p, alt, e) && a.fixed(p, alt) != Clear {
			return Undecided
		}
		return Clear
	}
	if alt.exact {
		return Affected
	}
	state := a.fixed(p, alt)
	if alt.high == "" && len(e.fixes) > 0 {
		reached := !slices.ContainsFunc(e.fixes, func(f fix) bool { return a.against(p, f.at) < 0 })
		if reached && e.fixesKnown {
			return Clear
		}
	}
	if alt.high == "" && !e.fixesKnown && !slices.ContainsFunc(e.fixes, func(f fix) bool { return a.against(p, f.at) < 0 }) {
		state = min(state, Undecided)
	}
	if state == Affected && alt.doubtEnd != "" && a.places(p, alt.doubtful) >= 0 && a.against(p, alt.doubtEnd) < 0 {
		return Undecided
	}
	return state
}

func (a advisory) past(p place, alt alternative) bool {
	if alt.high == "" {
		return false
	}
	n := a.against(p, alt.high)
	return n > 0 || n == 0 && !alt.highIn
}

// inGap reports a place past an alternative and below the entry's next fix, which the publisher
// left open. A later alternative that starts before that fix shows that there is no gap.
func (a advisory) inGap(p place, alt alternative, e readEntry) bool {
	next := ""
	for _, f := range e.fixes {
		if a.compare(f.at, alt.high) >= 0 && (next == "" || a.compare(f.at, next) < 0) {
			next = f.at
		}
	}
	if next == "" || a.against(p, next) >= 0 {
		return false
	}
	return !slices.ContainsFunc(e.alternatives, func(other alternative) bool {
		return other.low != "" && a.compare(other.low, alt.high) >= 0 && other != alt && a.compare(other.low, next) < 0
	})
}

// fixed applies the advisory's fixes to a place inside an alternative, or in its gap. A fix below
// the alternative never clears it.
func (a advisory) fixed(p place, alt alternative) State {
	usable := func(f fix) bool { return alt.low == "" || a.compare(f.at, alt.low) >= 0 }
	for _, f := range a.fixes {
		if f.from != "" && a.against(p, f.from) >= 0 && a.against(p, f.at) < 0 {
			return Undecided
		}
	}
	for _, f := range a.fixes {
		if !usable(f) || a.against(p, f.at) < 0 || a.against(p, a.minorEnd(f.at)) >= 0 {
			continue
		}
		if !slices.ContainsFunc(a.fixes, func(o fix) bool {
			return a.against(p, o.at) < 0 && a.compare(o.at, a.minorEnd(f.at)) < 0
		}) {
			return Clear
		}
		return Affected
	}
	for _, f := range a.fixes {
		end := a.majorEnd(f.at)
		if !usable(f) || a.against(p, f.at) < 0 || a.against(p, end) >= 0 ||
			slices.ContainsFunc(a.fixes, func(o fix) bool { return a.compare(o.at, f.at) > 0 && a.compare(o.at, end) < 0 }) {
			continue
		}
		if a.endsAt(f) {
			return Clear
		}
		return Undecided
	}
	return Affected
}

// endsAt reports an alternative whose upper bound lies at a fix, or below it in its major version.
func (a advisory) endsAt(f fix) bool {
	epoch, major, _ := line(f.at)
	for _, e := range a.entries {
		for _, alt := range e.alternatives {
			if alt.high == "" || a.compare(alt.high, f.at) > 0 {
				continue
			}
			if otherEpoch, other, _ := line(alt.high); otherEpoch == epoch && other == major {
				return true
			}
		}
	}
	return false
}

// State returns what the advisory says about a version. A version the ecosystem cannot order is
// undecided.
func (l Line) State(version string) State {
	if !l.order.valid(version) {
		return Undecided
	}
	for _, p := range slices.Backward(l.parts) {
		if p.from.version == "" || l.order.places(place{version: version}, p.from) >= 0 {
			return p.state
		}
	}
	return Undecided
}

// Unsettled reports that the advisory decides no version at all.
func (l Line) Unsettled() bool { return len(l.parts) == 1 && l.parts[0].state == Undecided }

// Fix returns the fixed version named for an installed version: the lowest above it in its major
// version, else the lowest above it, that the advisory leaves clear.
func (l Line) Fix(version string) string {
	if !l.order.valid(version) {
		return ""
	}
	first := ""
	end := l.order.majorEnd(version)
	for _, f := range l.fixes {
		if l.order.compare(f, version) <= 0 || l.State(f) != Clear {
			continue
		}
		if l.order.compare(f, end) < 0 {
			return f
		}
		if first == "" {
			first = f
		}
	}
	return first
}

// Affected writes the affected versions in the ecosystem's own range syntax.
func (l Line) Affected() string {
	and, or := " ", " || "
	equal := "="
	switch l.ecosystem {
	case "python":
		and, equal = ",", "=="
	case "php":
		and, or = ",", "|"
	}
	var out []string
	for _, p := range l.parts {
		if p.state != Affected {
			continue
		}
		if p.from.version != "" && p.from.version == p.to.version {
			out = append(out, equal+p.from.version)
			continue
		}
		var bounds []string
		if p.from.version != "" {
			operator := ">="
			if p.from.after {
				operator = ">"
			}
			bounds = append(bounds, operator+l.shown(p.from.version))
		}
		if p.to.version != "" {
			operator := "<"
			if p.to.after {
				operator = "<="
			}
			bounds = append(bounds, operator+l.shown(p.to.version))
		}
		if len(bounds) == 0 {
			return "*"
		}
		out = append(out, strings.Join(bounds, and))
	}
	return strings.Join(out, or)
}

// shown writes the start of a release line as its first release.
func (l Line) shown(version string) string {
	if l.order.lowest == "" {
		return version
	}
	return strings.TrimSuffix(version, l.order.lowest)
}

// Blocked returns the versions that are not clear as intervals, for the check of a release. An
// exclusive lower bound includes its version. An advisory that decides nothing gives none, since
// it would block every release.
func (l Line) Blocked(name string) []model.OSVAffected {
	if l.Unsettled() {
		return nil
	}
	var ranges []model.OSVRange
	for i := 0; i < len(l.parts); i++ {
		if l.parts[i].state == Clear {
			continue
		}
		from, to := l.parts[i].from, l.parts[i].to
		for i+1 < len(l.parts) && l.parts[i+1].state != Clear {
			i++
			to = l.parts[i].to
		}
		start := from.version
		if start == "" {
			start = "0"
		}
		events := []model.OSVRangeEvent{{Introduced: start}}
		if to.version != "" && to.after {
			events = append(events, model.OSVRangeEvent{LastAffected: to.version})
		} else if to.version != "" {
			events = append(events, model.OSVRangeEvent{Fixed: to.version})
		}
		ranges = append(ranges, model.OSVRange{Type: "ECOSYSTEM", Events: events})
	}
	if len(ranges) == 0 {
		return nil
	}
	return []model.OSVAffected{{Ecosystem: osvName(l.ecosystem), Package: name, Ranges: ranges}}
}

func osvName(ecosystem string) string {
	switch ecosystem {
	case "python":
		return "PyPI"
	case "php":
		return "Packagist"
	}
	return "npm"
}
