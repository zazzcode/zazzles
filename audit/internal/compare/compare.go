package compare

import (
	"cmp"
	"fmt"
	"slices"
)

// Delta is the unprojected comparison: every detail row and the unit ledger counts reconcile.
type Delta struct {
	Pair     *Pair
	Rows     []*Row
	meta     map[*Row]*rowMeta
	ledger   []*ledgerUnit
	movement MovementCounts
	coverage []Coverage
	reasons  []string
	// groups and catalogs record each project's correspondences and advisory catalog for the
	// read-only accessors; no decision reads them.
	groups   []recorded
	catalogs map[*ProjectPair]*catalog
}

// recorded is one correspondence as transitions matched it, with the advisory rows it wrote.
type recorded struct {
	pp   *ProjectPair
	g    group
	rows []*Row
}

// rowMeta keeps what projection needs about a row without putting it on the wire.
type rowMeta struct {
	pp     *ProjectPair
	before []*unit
	after  []*unit
	entry  *entry
	// nodes holds the moved locations of a movement row on each side.
	nodes [2][]string
	// owner is the member directory whose manifest holds a declaration or manifest movement, and
	// ownerDev marks a development declaration; owned is false for other rows.
	owner    string
	ownerDev bool
	owned    bool
}

// ledgerUnit is one distinct affected or unknown unit of one side and its classification.
type ledgerUnit struct {
	pp        *ProjectPair
	side      int
	u         *unit
	affected  bool
	unknown   bool
	class     string
	ambiguous bool
	rows      []*Row
	band      string
}

// group is a set of before and after units of one package that correspond.
type group struct {
	before, after []*unit
	basis         string
	// reparented marks an ambiguous group built from a removed route and an unmatched new copy
	// of the same package: the package may simply have moved under another parent.
	reparented bool
}

type builder struct {
	d   *Delta
	pp  *ProjectPair
	cat *catalog
	// comparable is true when both sides' detection is complete with one detector.
	comparable bool
	// sameDetector is true when both sides ran the same detector version; the weaker
	// before_predicate basis needs it, since a new detector can stop reporting an advisory.
	sameDetector bool
	why          []string
	// first and second are the two steps of a chain when this is its whole stack, else nil.
	first, second *Delta
}

// Compare computes the delta of a bound pair. It is deterministic and reads no file.
func Compare(pair *Pair) (*Delta, error) { return compareWith(pair, nil, nil) }

func compareWith(pair *Pair, first, second *Delta) (*Delta, error) {
	d := &Delta{Pair: pair, meta: map[*Row]*rowMeta{}, catalogs: map[*ProjectPair]*catalog{}}
	edgesAdded, edgesRemoved, edgesKnown := 0, 0, true
	d.policyRows()
	both := 0
	for _, pp := range pair.Projects {
		b := &builder{d: d, pp: pp, first: first, second: second}
		if pp.Before == nil || pp.After == nil {
			b.absentProject()
			continue
		}
		both++
		b.cat = newCatalog(pp.Ecosystem, pp.Before, pp.After)
		d.catalogs[pp] = b.cat
		b.coverageRows()
		b.affectedSets()
		b.projectPolicyRows()
		b.sourceRows()
		added, removed, known := b.movementRows()
		edgesAdded += added
		edgesRemoved += removed
		edgesKnown = edgesKnown && known
		b.transitions()
	}
	if edgesKnown {
		d.movement.EdgesAdded, d.movement.EdgesRemoved = &edgesAdded, &edgesRemoved
	}
	if both == 0 {
		d.reasons = append(d.reasons, ReasonNoProjectOnBothSides)
	}
	slices.SortStableFunc(d.Rows, compareRows)
	for i := 1; i < len(d.Rows); i++ {
		if d.Rows[i].ID == d.Rows[i-1].ID {
			return nil, fmt.Errorf("duplicate comparison row %s", d.Rows[i].ID)
		}
	}
	return d, nil
}

func compareRows(a, b *Row) int {
	return cmp.Or(cmp.Compare(ProjectKey(a.Project.Dir, a.Project.Ecosystem), ProjectKey(b.Project.Dir, b.Project.Ecosystem)),
		cmp.Compare(a.Kind, b.Kind), cmp.Compare(a.ID, b.ID))
}

func (d *Delta) addRow(pp *ProjectPair, kind, subject string, keys []string, row Row, meta *rowMeta) *Row {
	row.Schema, row.Kind, row.Subject = Schema, kind, subject
	project := ""
	if pp != nil {
		row.Project = RowProject{Dir: pp.Dir, Ecosystem: pp.Ecosystem}
		project = pp.Key
	}
	row.ID = RowID(kind, project, append(keys, "subject:"+subject))
	row.Reasons = sortedUnique(row.Reasons)
	if row.ObjectiveKeys == nil {
		row.ObjectiveKeys = []string{}
	}
	for _, s := range []*RowSide{&row.Before, &row.After} {
		if s.Units == nil {
			s.Units = []RowUnit{}
		}
		s.Affected = sortedUnique(s.Affected)
	}
	if row.Refs == nil {
		row.Refs = []Ref{}
	}
	if row.Precision == "" {
		row.Precision = PrecisionInconclusive
	}
	r := &row
	if meta == nil {
		meta = &rowMeta{}
	}
	meta.pp = pp
	d.meta[r] = meta
	d.Rows = append(d.Rows, r)
	return r
}
