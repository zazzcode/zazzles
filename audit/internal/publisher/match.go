// Package publisher reads the advisories a package's publisher lists in its own repository and
// decides which versions they affect. Publishers write ranges and fixes by hand; a version is
// clear only when the text gives a reason, and undecided when it does not settle the question.
package publisher

import (
	"regexp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// Entry is one package entry of a publisher's advisory, as written.
type Entry = model.PublisherEntry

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

// Limits of one advisory's text for one package. Real ones hold up to about 100 characters and
// a dozen versions; more is not read, and the advisory is undecided.
const (
	textLimit    = 1000
	versionLimit = 200
)

// Match reads the entries of one advisory for a package of its repository. It returns false when
// they name other packages only. An advisory without entries settles nothing, and neither does one
// for an ecosystem without a feed.
func Match(ecosystem, name string, entries []Entry) (Line, bool) {
	l := Line{ecosystem: ecosystem, order: orderOf(ecosystem)}
	if len(entries) == 0 || feedName(ecosystem) == "" {
		l.parts = []part{{state: Undecided}}
		return l, true
	}
	named := entriesFor(ecosystem, name, entries)
	if len(named) == 0 {
		return l, false
	}
	var read []readEntry
	count := len(named)
	for _, n := range named {
		if count > versionLimit || len(n.Range) > textLimit || len(n.Patched) > textLimit {
			count = versionLimit + 1
			break
		}
		e := readEntry{near: n.near}
		e.alternatives, e.readable = l.order.alternatives(n.Range)
		// With as many ranges as names, or ranges that overlap, a range can be for one of the names.
		if listed := len(listedNames(n.Package)); listed > 1 && (listed == len(e.alternatives) || l.order.overlap(e.alternatives)) {
			e.shared, e.readable = e.readable, false
		}
		e.fixes, e.fixesKnown = l.order.fixes(n.Patched)
		count += len(e.alternatives) + len(e.fixes)
		read = append(read, e)
	}
	if count > versionLimit {
		l.parts = []part{{state: Undecided}}
		return l, true
	}
	for _, e := range read {
		for _, f := range e.fixes {
			if f.from == "" && e.fixesKnown {
				l.fixes = append(l.fixes, f.at)
			}
		}
	}
	slices.SortFunc(l.fixes, l.order.compare)
	l.fixes = slices.CompactFunc(l.fixes, func(x, y string) bool { return l.order.compare(x, y) == 0 })
	l.parts = l.order.decide(read)
	return l, true
}

type namedEntry struct {
	Entry
	near bool
}

// entriesFor selects the entries that name a package. A near miss counts only without an exact
// entry: another or no ecosystem, a name written differently or no name at all.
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
		names := listedNames(e.Package)
		if len(names) == 0 {
			near = append(near, namedEntry{e, true})
			continue
		}
		if kind == feed && slices.ContainsFunc(names, func(name string) bool { return normalName(ecosystem, name) == want }) {
			exact = append(exact, namedEntry{e, false})
		} else if slices.ContainsFunc(names, func(name string) bool { return nearName(ecosystem, want, name) }) {
			near = append(near, namedEntry{e, true})
		}
	}
	if len(exact) > 0 {
		return exact
	}
	return near
}

var nameList = regexp.MustCompile(`[,;&]|\s(?i:and)\s`)

// listedNames returns the names in one field, which can list several packages. Two separators in a
// row, such as a comma and a line break, hold no name between them.
func listedNames(written string) (names []string) {
	for _, name := range nameList.Split(written, -1) {
		if name = strings.TrimSpace(name); name != "" {
			names = append(names, name)
		}
	}
	return names
}

// nearName reports that a name, or a word of it, is the package's after removing a trailing slash,
// an owner prefix and a .js suffix. npm names are lower case; a display name such as Next.js is not.
func nearName(ecosystem, want, written string) bool {
	return slices.ContainsFunc(strings.Fields(written), func(word string) bool {
		word = strings.TrimSuffix(strings.Trim(word, "()"), "/")
		short := word
		if _, rest, found := strings.Cut(word, "/"); found && ecosystem != "php" && !strings.HasPrefix(word, "@") {
			short = rest
		}
		return slices.ContainsFunc([]string{word, short, strings.TrimSuffix(short, ".js")}, func(name string) bool {
			return strings.EqualFold(normalName(ecosystem, name), want)
		})
	})
}

// feedName is GitHub's name of an ecosystem, or "" for one that Audit does not ask GitHub about.
func feedName(ecosystem string) string {
	return model.EcosystemOf(model.ProjectEcosystem(ecosystem)).Feed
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

// Endless reports that the advisory leaves a version undecided and every later one too. No upgrade ends
// that doubt, so it says nothing against one.
func (l Line) Endless(version string) bool {
	if !l.order.valid(version) {
		return false
	}
	for _, p := range slices.Backward(l.parts) {
		if p.state != Undecided {
			return false
		}
		if p.from.version == "" || l.order.places(place{version: version}, p.from) >= 0 {
			return true
		}
	}
	return false
}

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
		if from := l.shown(p.from.version); from != "" && from == l.shown(p.to.version) {
			// Without the release itself only its pre-releases are left, which the text cannot say.
			if p.to.after {
				out = append(out, equal+p.to.version)
			}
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

// Blocked returns the versions that are not clear as intervals, for the check of a release, or only those
// of the states given. An exclusive lower bound includes its version. An advisory that decides nothing
// gives none, since it would block every release.
func (l Line) Blocked(name string, only ...State) []model.OSVAffected {
	if l.Unsettled() {
		return nil
	}
	out := func(p part) bool { return p.state == Clear || len(only) > 0 && !slices.Contains(only, p.state) }
	var ranges []model.OSVRange
	for i := 0; i < len(l.parts); i++ {
		if out(l.parts[i]) {
			continue
		}
		from, to := l.parts[i].from, l.parts[i].to
		for i+1 < len(l.parts) && !out(l.parts[i+1]) {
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
	return []model.OSVAffected{{Ecosystem: model.OSVEcosystem(model.ProjectEcosystem(l.ecosystem)), Package: name, Ranges: ranges}}
}
