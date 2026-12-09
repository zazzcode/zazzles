package digest

import (
	"maps"
	"slices"
	"strconv"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

// Note codes of a joint recommendation's member rows.
const (
	// NoteJointClearsHere marks the member last in canonical order, whose clears count the
	// copies only the combination clears.
	NoteJointClearsHere = "joint_clears_counted_here"
	// NoteJointClearsAtLast marks an earlier member: the combination's copies are counted on
	// the last member's row.
	NoteJointClearsAtLast = "joint_clears_counted_at_last"
)

// jointGroup is a joint recommendation the plan picked: its members' controller locations and
// rows, and the member last in canonical order once the rows are ordered.
type jointGroup struct {
	id        string
	locations []string
	members   []*row
	last      *row
	// suppressed marks a joint recommendation with a member whose usage is not-found: it is not
	// shown as joint, and the removal row claims what removal clears.
	suppressed bool
}

// indexJoints records the picked joint recommendations and the copies only each combination
// clears.
func (b *projectBuilder) indexJoints(plan *facts.ConsolidatedPlan) {
	covered := map[string]bool{}
	for _, location := range plan.Covered {
		covered[location] = true
	}
	for _, id := range plan.Joint {
		i := slices.IndexFunc(b.cand.Joint, func(j facts.JointRecommendation) bool { return j.ID == id })
		if i < 0 {
			continue
		}
		j := b.cand.Joint[i]
		g := &jointGroup{id: id}
		for _, c := range j.Controllers {
			g.locations = append(g.locations, c.Location)
		}
		b.joints[id] = g
		for _, c := range j.Covered {
			if covered[c.Location] && b.jointCopy[c.Location] == nil {
				b.jointCopy[c.Location] = g
			}
		}
	}
}

// noteJointMember records a plan action's row as a member of its joint recommendation when
// the action moves a member controller.
func (b *projectBuilder) noteJointMember(a facts.PlanAction, r *row) {
	g := b.joints[a.Joint]
	if g == nil || r.kind != KindDependency || !slices.Contains(g.locations, a.Location) || slices.Contains(g.members, r) {
		return
	}
	g.members = append(g.members, r)
}

// placeJointCopy marks a copy only a picked combination clears: it is cleared by the member
// last in canonical order, which order decides, and counts in no member's standalone_clears.
func (b *projectBuilder) placeJointCopy(c *copyInfo) bool {
	g := b.jointCopy[c.c.Location]
	if g == nil || len(g.members) == 0 {
		return false
	}
	c.cleared = g.members[0]
	return true
}

// jointRow is the member row of a joint recommendation that a location's copy is reached from,
// else its first member.
func (b *projectBuilder) jointRow(id, location string) *row {
	g := b.joints[id]
	if g == nil || len(g.members) == 0 {
		return nil
	}
	if c := b.affected[location]; c != nil {
		for _, m := range g.members {
			if slices.Contains(c.subjects, m.id) {
				return m
			}
		}
	}
	return g.members[0]
}

// settleJoints decides, once every row exists, which picked joint recommendations are shown as
// joint. Rule: a joint recommendation with a member whose usage is not-found is not shown as
// joint: the removal row claims what removal clears, and the other members keep their rows as
// single routes, each copy only the combination clears going to a member it is reached from
// (suppressedRow). A joint recommendation with no member row leaves its copies to the ordinary
// placement.
func (b *projectBuilder) settleJoints() {
	for _, id := range slices.Sorted(maps.Keys(b.joints)) {
		g := b.joints[id]
		removed := slices.IndexFunc(g.members, func(m *row) bool { return b.notFound(m.subject) })
		if removed < 0 && len(g.members) > 1 {
			for _, m := range g.members {
				m.joint = g
			}
			continue
		}
		g.suppressed = true
		for _, c := range b.ordered {
			if b.jointCopy[c.c.Location] != g {
				continue
			}
			delete(b.jointCopy, c.c.Location)
			if len(g.members) == 0 {
				continue
			}
			if r := b.suppressedRow(g, removed, c); r != nil {
				b.clear(c, r)
			} else {
				c.cleared = nil
				b.leave(c, ReasonOwnActionRemoved, Route{Class: ClassNone, Package: c.c.Name, Change: changeNone})
			}
		}
	}
}

// suppressedRow is the row a copy of a joint recommendation not shown as joint is cleared by:
// the first other member the copy is reached from, whose single route clears it once the
// removed member's pin is gone; else the removed member when the copy is reached from it,
// whose removal claims the copy when every path to it starts at a removed declaration. It is
// nil when no member reaches the copy: the combination that cleared it no longer applies, and
// the copy is left with own_action_removed.
func (b *projectBuilder) suppressedRow(g *jointGroup, removed int, c *copyInfo) *row {
	for i, m := range g.members {
		if i != removed && slices.Contains(c.subjects, m.id) {
			return m
		}
	}
	if removed >= 0 && slices.Contains(c.subjects, g.members[removed].id) {
		return g.members[removed]
	}
	return nil
}

// lastMembers sets each shown joint recommendation's member last in canonical order.
func (b *projectBuilder) lastMembers(rows []*row) {
	for _, g := range b.joints {
		if g.suppressed {
			continue
		}
		for _, r := range rows {
			if r.joint == g {
				g.last = r
			}
		}
	}
}

// jointClaims reports whether a row claims a copy only a combination clears: the copy's
// combination is shown and this row is its member last in canonical order.
func (b *projectBuilder) jointClaims(r *row, c *copyInfo) bool {
	g := b.jointCopy[c.c.Location]
	return g != nil && !g.suppressed && g.last == r
}

// jointFields adds a member row's coupling to its record: action.with naming the other members
// in canonical order, the note saying where the combination's copies are counted, and on the
// last member joint_clears with those copies.
func (b *projectBuilder) jointFields(r *row, rec *Record) {
	g := r.joint
	if g == nil || g.suppressed || rec.Action == nil {
		return
	}
	others := slices.Clone(g.members)
	slices.SortFunc(others, func(x, y *row) int { return x.position - y.position })
	for _, m := range others {
		if m != r {
			rec.Action.With = append(rec.Action.With, m.id)
		}
	}
	if g.last != r {
		rec.Notes = append(rec.Notes, NoteJointClearsAtLast)
		return
	}
	rec.Notes = append(rec.Notes, NoteJointClearsHere)
	var copies []*copyInfo
	for _, c := range r.claimed {
		if b.jointCopy[c.c.Location] == g {
			copies = append(copies, c)
		}
	}
	refs, more := copyRefs(copies)
	rec.JointClears = &JointCleared{Copies: len(copies), ByBand: byBand(copies), Refs: refs, More: more}
}

// jointFlag is the flag joint:#n of a member row: an earlier member names the row of the member
// last in canonical order, and that member names the first member's row.
func jointFlag(r Record, orders map[string]int) string {
	if r.Action == nil || len(r.Action.With) == 0 || r.Order == nil {
		return ""
	}
	first, last := *r.Order, *r.Order
	for _, id := range r.Action.With {
		n, ok := orders[id]
		if !ok {
			return ""
		}
		first, last = min(first, n), max(last, n)
	}
	if last == *r.Order {
		return "joint:#" + strconv.Itoa(first)
	}
	return "joint:#" + strconv.Itoa(last)
}
