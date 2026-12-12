package compare

import (
	"cmp"
	"maps"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// Read-only views over a computed delta for the comparison evidence. They copy what the
// comparator already decided and never change a row, a unit or a tally.

// UnitView is one unit of one side as the comparator located and classified it.
type UnitView struct {
	// Project is the project key; Side is 0 for before and 1 for after.
	Project string
	Side    int
	// ID is the unit ID a detail row publishes.
	ID        string
	Precision string
	Name      string
	Version   string
	Scope     string
	Location  string
	// Affected lists the advisory keys affecting the unit on its side, sorted.
	Affected []string
	// Unknown is true when the unit's status or version is unknown, so it carries no key.
	Unknown bool
	// Class is an affected unit's distinct-unit class in the tallies, empty otherwise.
	Class string
}

// Correspondence is one matched group of before and after units of one package.
type Correspondence struct {
	Project    string
	Name       string
	Basis      string
	Reparented bool
	Before     []UnitView
	After      []UnitView
	// Rows are the advisory rows the group wrote, in key order.
	Rows []*Row
}

// Correspondences lists every unit correspondence of the projects present on both sides, in
// project, then package, then match order.
func (d *Delta) Correspondences() []Correspondence {
	classes := d.classes()
	out := make([]Correspondence, 0, len(d.groups))
	for _, r := range d.groups {
		c := Correspondence{Project: r.pp.Key, Name: r.g.subject(), Basis: r.g.basis, Reparented: r.g.reparented,
			Rows: slices.Clone(r.rows)}
		for _, u := range r.g.before {
			c.Before = append(c.Before, view(r.pp, 0, u, classes))
		}
		for _, u := range r.g.after {
			c.After = append(c.After, view(r.pp, 1, u, classes))
		}
		out = append(out, c)
	}
	return out
}

// Units lists every located unit of one side, absent-project units included, in project and
// unit key order. Record matches may add unreported counterparts that only Correspondences shows.
func (d *Delta) Units(side int) []UnitView {
	classes := d.classes()
	var out []UnitView
	for _, pp := range d.Pair.Projects {
		s := stateFor(pp, side)
		if s == nil {
			continue
		}
		units := slices.Clone(s.units)
		slices.SortFunc(units, func(a, b *unit) int { return cmp.Compare(a.key, b.key) })
		for _, u := range units {
			out = append(out, view(pp, side, u, classes))
		}
	}
	return out
}

// RowProject returns the project key of a row, "" for a target-wide row.
func (d *Delta) RowProject(r *Row) string {
	if m := d.meta[r]; m != nil && m.pp != nil {
		return m.pp.Key
	}
	return ""
}

// AdvisoryKey returns the comparator's joined key for an advisory one side reports for a
// package of a project, or "" when the project has no catalog or the advisory is unknown.
func (d *Delta) AdvisoryKey(project string, side int, pkg string, ids []string) string {
	for pp, c := range d.catalogs {
		if pp.Key == project {
			return c.keyOf(side, pkg, Advisory{IDs: ids})
		}
	}
	return ""
}

// TrackedAdvisory returns the package and each side's facts of an advisory key of a project.
// For a project on both sides they come from its catalog entry; for a project on one side,
// from that side's records, keyed as the comparator keys them. ok is false for an unknown key.
func (d *Delta) TrackedAdvisory(project, key string) (pkg string, before, after *AdvisoryFacts, ok bool) {
	for _, pp := range d.Pair.Projects {
		if pp.Key != project {
			continue
		}
		if c := d.catalogs[pp]; c != nil {
			e := c.entries[key]
			if e == nil {
				return "", nil, nil, false
			}
			return e.pkg, advisoryFacts(e.before), advisoryFacts(e.after), true
		}
		var facts [2]*AdvisoryFacts
		for side, s := range []*state{pp.Before, pp.After} {
			if s == nil {
				continue
			}
			for _, r := range s.p.Records {
				for _, a := range r.Advisories {
					if advisoryKey(s.p.Ecosystem, r.Name, model.PrimaryAdvisoryID(a.IDs)) != key {
						continue
					}
					pkg = r.Name
					if facts[side] == nil {
						facts[side] = advisoryFacts(&a)
					} else {
						facts[side].IDs = sortedUnique(append(facts[side].IDs, a.IDs...))
					}
				}
			}
		}
		return pkg, facts[0], facts[1], pkg != ""
	}
	return "", nil, nil, false
}

// FeedFixture returns the frozen feed fixture a side's saved capture names, the digest it
// declares and whether Audit observed that digest itself; empty without a capture or fixture.
func (s *Side) FeedFixture() (fixture, digest string, observed bool) {
	if s == nil || s.Capture == nil || s.Capture.Declared.EvidenceOrigin.FeedFixtureSHA == "" {
		return "", "", false
	}
	origin := s.Capture.Declared.EvidenceOrigin
	return origin.FeedFixture, origin.FeedFixtureSHA, s.Capture.Observed.FeedFixtureSHA256 == origin.FeedFixtureSHA
}

func (d *Delta) classes() map[*unit]string {
	out := map[*unit]string{}
	for _, lu := range d.ledger {
		if lu.affected {
			out[lu.u] = lu.class
		}
	}
	return out
}

func view(pp *ProjectPair, side int, u *unit, classes map[*unit]string) UnitView {
	ru := rowUnit(u)
	return UnitView{Project: pp.Key, Side: side, ID: ru.ID, Precision: u.precision, Name: u.name, Version: u.version,
		Scope: u.scope, Location: u.location, Affected: slices.Sorted(maps.Keys(u.affected)), Unknown: u.unknown,
		Class: classes[u]}
}
