package mavenplan

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"example.test/resolver/mavenversion"
)

// A candidate is completed before it is judged. The look names what would restore the fit, and
// each such thing is a companion: one more change of the same two kinds.
//
//   - A declaration of the project has no version any more: it gets the version that it had.
//   - A package is held below what a library now asks for, inside the major line: it is set to the
//     version that is asked for.
//   - Two packages that go together are apart: the one that stayed behind follows the other.
//
// No rule names a package. A misfit across a major line has no companion: restoring it is a move
// across the line of another package, which has to be chosen for itself. In the first part of a
// plan no companion leaves its major line either: two packages that are apart by a major line stay
// apart there, and the candidate does not fit.

// The bounds of a completion.
const (
	maxRounds     = 3
	maxCompanions = 16
)

// complete tries a candidate again with the companions that its look names, round by round. It
// returns the last look and its changes: the candidate first, then the companions. A round whose
// look reads less than the one before it did not complete anything: a companion named a release
// that does not exist, or one that does not resolve. The look before that round is then the
// candidate's, with the misfit that the round was for.
//
// A round costs one look, however many companions it has, so the bound on them saves nothing. It
// keeps a step readable. A candidate with more of them is completed all the same and is no step:
// the copy that it clears names all of them. They are counted as the step would be written,
// without the rows that change nothing.
func (p *planner) complete(ctx context.Context, look int, changes []Setting) (int, []Setting, error) {
	for range maxRounds {
		more, err := p.companions(ctx, look, changes)
		if err != nil {
			return 0, nil, err
		}
		next := with(changes, more...)
		if len(more) == 0 || sameSettings(next, changes) {
			break
		}
		completed, err := p.ask.look(ctx, p.now.look, next, false)
		if err != nil {
			return 0, nil, err
		}
		before, after := p.ask.record.Looks[look], p.ask.record.Looks[completed]
		if after.Failed != "" || len(after.Gaps) > len(before.Gaps) {
			break
		}
		look, changes = completed, next
	}
	return look, changes, nil
}

// wish is a package of a module that should be at a version.
type wish struct {
	Copy
	version string
	why     string
}

// companions reads off a look which changes would complete it. A companion never changes the
// value of the candidate itself, and never moves a version down.
func (p *planner) companions(ctx context.Context, look int, changes []Setting) ([]Setting, error) {
	found := p.ask.record.Looks[look]
	if found.Failed != "" {
		return nil, nil
	}
	var more []Setting
	add := func(v Value, to, why string) {
		if v.key() == changes[0].Value.key() {
			return
		}
		for i, c := range more {
			if c.Value.key() == v.key() {
				more[i].To = later(c.To, to)
				return
			}
		}
		more = append(more, Setting{v, to, why})
	}
	for _, lost := range p.lostIn(found) {
		// The version that the declaration had, when every module that reads it had the same one.
		if had := p.hadBefore(found, lost.Value); had != "" {
			add(lost.Value, had, CompanionLostVersion)
		}
	}
	var wishes []wish
	for _, m := range added(p.ask.record.Looks[p.now.look].Misfits, found.Misfits) {
		from, _, _ := strings.Cut(m.From, "@")
		switch {
		case !p.crossing && m.rank() == 3:
		case m.Kind == MisfitBelow && (m.Size == "patch" || m.Size == "minor"):
			wishes = append(wishes, wish{Copy{m.Module, m.To}, m.Asked, CompanionHeldBelow})
		case m.Kind == MisfitApart && mavenversion.Compare(m.Gets, m.Asked) < 0:
			wishes = append(wishes, wish{Copy{m.Module, m.To}, m.Asked, CompanionApart})
		case m.Kind == MisfitApart && from != "":
			wishes = append(wishes, wish{Copy{m.Module, from}, m.Gets, CompanionApart})
		}
	}
	if len(wishes) == 0 {
		return more, nil
	}
	slices.SortFunc(wishes, func(a, b wish) int {
		return cmp.Or(compareCopies(a.Copy, b.Copy), mavenversion.Compare(a.version, b.version))
	})
	var copies []Copy
	for _, w := range wishes {
		copies = append(copies, w.Copy)
	}
	sources, err := p.ask.sources(ctx, look, slices.Compact(copies))
	if err != nil {
		return nil, err
	}
	for _, w := range wishes {
		if v, ok := sources[w.Copy].own(); ok {
			add(v, w.version, w.why)
		}
	}
	return more, nil
}

// own returns the value that sets the version of the copy itself: the value to raise, when it is
// the copy's own, else its first pin.
func (s Sources) own() (Value, bool) {
	switch {
	case s.Raise != nil && s.Raise.Own:
		return *s.Raise, true
	case len(s.Pins) > 0:
		return s.Pins[0], true
	}
	return Value{}, false
}

// lostIn returns the declarations of a look that have no version and had one in the look that the
// search stands on.
func (p *planner) lostIn(found *Look) []Lost {
	before := p.ask.record.Looks[p.now.look].Lost
	var lost []Lost
	for _, l := range found.Lost {
		if !slices.ContainsFunc(before, func(b Lost) bool { return b.Module == l.Module && b.Value.key() == l.Value.key() }) {
			lost = append(lost, l)
		}
	}
	return lost
}

// hadBefore returns the one version that a declaration without a version had in the look that the
// search stands on, in every module that lost it, or "".
func (p *planner) hadBefore(found *Look, v Value) string {
	had := ""
	for _, l := range found.Lost {
		if l.Value.key() != v.key() {
			continue
		}
		versions := p.now.copies[Copy{l.Module, v.Artifact}].versions
		if len(versions) != 1 || had != "" && had != versions[0] {
			return ""
		}
		had = versions[0]
	}
	return had
}
