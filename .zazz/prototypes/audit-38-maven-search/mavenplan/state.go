package mavenplan

import (
	"cmp"
	"context"
	"maps"
	"slices"

	"example.test/resolver/mavenversion"
)

// state is the project after some changes, with what is known about its copies.
type state struct {
	look    int
	copies  map[Copy]held
	open    map[Copy][]string // the affected copies, with their advisories
	aims    map[Copy][]string // those of open that the plan is for
	unknown map[Copy]bool     // no advisory is known to hold, and one could
	sources map[Copy]Sources  // of the open copies, when the search went on from here
}

func compareCopies(a, b Copy) int {
	return cmp.Or(cmp.Compare(a.Module, b.Module), cmp.Compare(a.Package, b.Package))
}

func sortedCopies[V any](m map[Copy]V) []Copy { return slices.SortedFunc(maps.Keys(m), compareCopies) }

// after lays moves over the copies of an earlier look.
func after(start map[Copy]held, moves []Move) map[Copy]held {
	copies := maps.Clone(start)
	if copies == nil {
		copies = map[Copy]held{}
	}
	for _, m := range moves {
		if len(m.To) == 0 {
			delete(copies, m.Copy)
		} else {
			copies[m.Copy] = held{m.To, m.ToScope}
		}
	}
	return copies
}

// classify asks for the advisories of every copy that differs from a state before, or of all.
func (p *planner) classify(ctx context.Context, s *state, before *state) error {
	s.open, s.unknown = map[Copy][]string{}, map[Copy]bool{}
	versions := map[string][]string{}
	for c, h := range s.copies {
		versions[c.Package] = append(versions[c.Package], h.versions...)
	}
	p.ask.prepare(ctx, versions)
	for _, c := range sortedCopies(s.copies) {
		if before != nil && slices.Equal(before.copies[c].versions, s.copies[c].versions) {
			if ids, ok := before.open[c]; ok {
				s.open[c] = ids
			} else if before.unknown[c] {
				s.unknown[c] = true
			}
			continue
		}
		ids, unknown, err := p.affecting(ctx, c.Package, s.copies[c].versions)
		switch {
		case err != nil:
			return err
		case len(ids) > 0:
			s.open[c] = ids
		case unknown:
			s.unknown[c] = true
		}
	}
	s.aims = s.open
	if p.aimed != nil {
		s.aims = map[Copy][]string{}
		for c, ids := range s.open {
			if p.aimed[c] {
				s.aims[c] = ids
			}
		}
	}
	return nil
}

// newOnes returns the advisories that a copy has now and had not before.
func newOnes(before, now []string) []string {
	var more []string
	for _, id := range now {
		if !slices.Contains(before, id) {
			more = append(more, id)
		}
	}
	return more
}

// affecting returns the advisories of all versions of a copy, and whether one is not known.
func (p *planner) affecting(ctx context.Context, name string, versions []string) (ids []string, unknown bool, err error) {
	for _, version := range versions {
		answer, err := p.ask.affecting(ctx, name, version)
		if err != nil {
			return nil, false, err
		}
		ids, unknown = append(ids, answer.IDs...), unknown || !answer.Known
	}
	slices.Sort(ids)
	return slices.Compact(ids), unknown, nil
}

// clears reports whether an open copy is clear in a later state: it is gone, or no advisory holds
// for it. A trial that leads to a version whose advisories are not known is refused before.
func (s *state) clears(c Copy) bool {
	_, open := s.aims[c]
	return !open
}

// differences lists the copies that are not the same.
func differences(before, after map[Copy]held) []Move {
	all := maps.Clone(after)
	maps.Copy(all, before)
	found := []Move{}
	for _, c := range sortedCopies(all) {
		from, to := before[c], after[c]
		if !slices.Equal(from.versions, to.versions) || from.scope != to.scope {
			found = append(found, Move{c, orEmpty(from.versions), orEmpty(to.versions), from.scope, to.scope})
		}
	}
	return found
}

func orEmpty(texts []string) []string {
	if texts == nil {
		return []string{}
	}
	return texts
}

// highest returns the last version of a sorted list, or "".
func highest(versions []string) string {
	if len(versions) == 0 {
		return ""
	}
	return versions[len(versions)-1]
}

// versionOf returns the version that the package of a value has in the project: the highest of
// its modules or, for a parent or a BOM, which no module holds, what the text means.
func (s *state) versionOf(v Value) string {
	version := ""
	for c, h := range s.copies {
		if c.Package == v.Artifact {
			version = later(version, highest(h.versions))
		}
	}
	return cmp.Or(version, v.InUse)
}

// goesDown and breaks read a move of a copy that is there before and after.
func (m Move) stays() bool { return len(m.From) > 0 && len(m.To) > 0 }

func (m Move) goesDown() bool {
	return m.stays() && mavenversion.Compare(highest(m.From), highest(m.To)) > 0
}

func (m Move) breaks() bool {
	return m.stays() && mavenversion.Compare(highest(m.From), highest(m.To)) < 0 && breaking(highest(m.From), highest(m.To))
}

// breaking reports whether a step leaves the major version. A step whose size cannot be told may.
func breaking(from, to string) bool {
	size := mavenversion.Change(from, to)
	return size == "major" || size == "unknown"
}
