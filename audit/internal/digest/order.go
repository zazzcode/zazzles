package digest

import (
	"cmp"
	"maps"
	"slices"
)

// order computes standalone_clears for every row, sorts the rows canonically, and walks them
// once to compute clears and open_after.
func (b *projectBuilder) order() {
	for _, p := range b.packages {
		maps.Copy(p.clearSet, p.attributed)
	}
	var rows []*row
	if b.runtime != nil {
		rows = append(rows, b.runtime)
	}
	for _, id := range slices.Sorted(maps.Keys(b.sets)) {
		s := b.sets[id]
		for _, m := range s.members {
			maps.Copy(s.clearSet, m.clearSet)
		}
		rows = append(rows, s)
	}
	for _, id := range slices.Sorted(maps.Keys(b.deps)) {
		r := b.deps[id]
		if r.own != nil {
			maps.Copy(r.clearSet, r.attributed)
			for _, recID := range r.own.recommendations {
				if rec := b.recs[recID]; rec != nil {
					for _, c := range rec.Covered {
						if info := b.affected[c.Location]; info != nil && info.cleared != nil {
							r.clearSet[c.Location] = true
						}
					}
				}
			}
		}
		rows = append(rows, r)
	}
	for _, r := range rows {
		r.standalone = len(r.clearSet)
		for location := range r.clearSet {
			if c := b.affected[location]; c != nil && c.chained {
				r.standalone--
			}
		}
		subjectCopies := b.subjectCopies(r)
		r.worst, r.scope = worstOf(subjectCopies), scopeOf(subjectCopies)
		if len(subjectCopies) == 0 {
			r.worst, r.scope = "unknown", "prod"
		}
	}
	slices.SortFunc(rows, func(x, y *row) int {
		return cmp.Or(
			cmp.Compare(classRank(x.class), classRank(y.class)),
			cmp.Compare(y.standalone, x.standalone),
			cmp.Compare(bandRank(x.worst), bandRank(y.worst)),
			cmp.Compare(scopeRank(x.scope), scopeRank(y.scope)),
			cmp.Compare(x.name, y.name),
			cmp.Compare(x.id, y.id),
		)
	})
	b.lastMembers(rows)
	claimed := map[string]bool{}
	removed := map[string]bool{}
	total := len(b.ordered)
	for i, r := range rows {
		r.position = i + 1
		if r.removed {
			// A removal claims the copies whose every path starts at a declaration removed
			// by this row or a removal above it.
			removed[r.id] = true
			for _, c := range b.ordered {
				if c.removal && !claimed[c.c.Location] && !slices.ContainsFunc(c.subjects, func(id string) bool { return !removed[id] }) {
					claimed[c.c.Location] = true
					r.claimed = append(r.claimed, c)
					c.cleared = r
				}
			}
			r.openAfter = total - len(claimed)
			continue
		}
		for _, c := range b.ordered {
			// Rule: the copies only a joint recommendation clears are claimed by its member last
			// in canonical order, so open_after holds once every member is applied.
			joint := b.jointClaims(r, c)
			if (r.clearSet[c.c.Location] || joint) && !claimed[c.c.Location] {
				claimed[c.c.Location] = true
				r.claimed = append(r.claimed, c)
				if joint {
					c.cleared = r
				}
			}
		}
		r.openAfter = total - len(claimed)
	}
	b.rows = rows
	b.noneVia()
}

// subjectCopies are the affected copies the row's Affected column counts: those reachable
// from a dependency, or those a set or package clears.
func (b *projectBuilder) subjectCopies(r *row) []*copyInfo {
	switch r.kind {
	case KindDependency:
		return b.reachable(r.id)
	case KindRuntime:
		return nil
	}
	var out []*copyInfo
	for _, c := range b.ordered {
		if r.clearSet[c.c.Location] {
			out = append(out, c)
		}
	}
	return out
}

// leftCopies are the affected copies reachable from a dependency that no row clears.
func (b *projectBuilder) leftCopies(r *row) []*copyInfo {
	var out []*copyInfo
	for _, c := range b.reachable(r.id) {
		if c.cleared == nil {
			out = append(out, c)
		}
	}
	return out
}

// packageClaimed is the part of a set's claim that falls on one member package.
func (b *projectBuilder) packageClaimed(p *row) []*copyInfo {
	s := b.sets[p.set]
	if s == nil {
		return nil
	}
	var out []*copyInfo
	for _, c := range s.claimed {
		if p.clearSet[c.c.Location] {
			out = append(out, c)
		}
	}
	return out
}
