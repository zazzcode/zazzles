package plansteps

import (
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// PeersOf gives the packages that a release names as its peers, with the range of each. known is false
// for a release that the run did not save.
type PeersOf func(name, version string) (peers map[string]string, known bool)

// link adds the needs that no recommendation names: two steps write one value, one release accepts
// another package only at the version that its step brings, or a version is forced on copies that the
// project's own declaration covers until a step writes it anew. Where a release or a range was not read for
// two major upgrades, nobody knows their order, and the later one says so.
func (p *planner) link() {
	for j := range p.steps {
		for i := range j {
			a, b := &p.steps[i], &p.steps[j]
			if a.Forced != remediationplan.ForcedNo || b.Forced != remediationplan.ForcedNo {
				if p.redeclares(a, b) {
					b.Needs = union(b.Needs, []string{a.ID})
				}
				if p.redeclares(b, a) {
					a.Needs = union(a.Needs, []string{b.ID})
				}
				continue
			}
			if slices.ContainsFunc(a.Edits, func(e remediationplan.Edit) bool { return writesToo(e, b.Edits) }) {
				a.Needs, b.Needs = union(a.Needs, []string{b.ID}), union(b.Needs, []string{a.ID})
			}
			ab, ba := p.asksFor(a, b), p.asksFor(b, a)
			if ab == asks {
				a.Needs = union(a.Needs, []string{b.ID})
			}
			if ba == asks {
				b.Needs = union(b.Needs, []string{a.ID})
			}
			joined := slices.Contains(a.Needs, b.ID) || slices.Contains(b.Needs, a.ID)
			if !joined && (ab == notRead || ba == notRead) && p.leavesOption(a.Line) && p.leavesOption(b.Line) {
				b.OrderUnknown = append(b.OrderUnknown, a.ID)
			}
		}
	}
}

// redeclares says whether a step writes a declaration of the package that another one forces, and today's
// text covers a copy that is forced. A project cannot ask for one release and force another one on it, so
// the forced version comes after such a step. A text that nobody can read counts as one that covers it: to
// stand on that step costs little, and without it the forced version may not install.
func (p *planner) redeclares(s, forced *made) bool {
	if s.Forced != remediationplan.ForcedNo || forced.Forced == remediationplan.ForcedNo {
		return false
	}
	return slices.ContainsFunc(s.Edits, func(e remediationplan.Edit) bool {
		return e.File != p.Lockfile && e.Value == forced.Name && slices.ContainsFunc(forced.Moves, func(m remediationplan.Move) bool {
			return e.Before == "" || p.matches(e.Value, e.Before, m.From) != no
		})
	})
}

// writesToo says whether one of the edits writes the value that e writes. A lockfile can have one name in
// several versions, and an edit of another version than e starts from is one of another value.
func writesToo(e remediationplan.Edit, edits []remediationplan.Edit) bool {
	return e.File != "" && slices.ContainsFunc(edits, func(o remediationplan.Edit) bool {
		return e.File == o.File && e.Value == o.Value && e.Forces == o.Forces && (e.Before == "" || o.Before == "" || e.Before == o.Before)
	})
}

// asked is what the saved releases say about one step beside another.
type asked int

const (
	asksNothing asked = iota
	notRead
	asks
)

// asksFor says whether a step asks for another one. It does when its release needs the other package at
// the planned version and does not accept today's, and when today's release of the other package does not
// accept what the step brings, and the planned one does.
func (p *planner) asksFor(s, other *made) asked {
	if p.Peers == nil {
		return asksNothing
	}
	found := asksNothing
	for _, m := range s.own() {
		for _, o := range other.own() {
			found = max(found,
				change(p.accepts(m.Name, m.To, o.Name, o.From), p.accepts(m.Name, m.To, o.Name, o.To)),
				change(p.accepts(o.Name, o.From, m.Name, m.To), p.accepts(o.Name, o.To, m.Name, m.To)))
		}
	}
	return found
}

// change reads one question before and after a step: only a no that becomes a yes asks for the step.
func change(before, after answer) asked {
	switch {
	case before == no && after == yes:
		return asks
	case before == yes || after == no:
		return asksNothing // Whatever the other answer is, the step does not turn a no into a yes.
	}
	return notRead
}

// own are the moves of the package that the step is named after, where a manifest declares it.
func (s *made) own() []remediationplan.Move {
	if s.Line == remediationplan.LineNoValue {
		return nil
	}
	return slices.DeleteFunc(slices.Clone(s.Moves), func(m remediationplan.Move) bool { return m.Name != s.Name })
}

type answer int

const (
	notKnown answer = iota
	no
	yes
)

// accepts says whether a release can stand beside a version of another package.
func (p *planner) accepts(name, release, other, version string) answer {
	peers, known := p.Peers(name, release)
	if !known {
		return notKnown
	}
	text, asks := peers[other]
	if !asks {
		return yes
	}
	return p.matches(other, text, version)
}

// matches says whether the range that a text states for a package holds a version of it.
func (p *planner) matches(name, text, version string) answer {
	if p.Ranges == nil || version == "" {
		return notKnown
	}
	actual, constraint := facts.SelectorRange(name, text)
	matches, understood := p.Ranges(version, constraint)
	switch {
	case !understood || actual != name:
		return notKnown
	case matches:
		return yes
	}
	return no
}
