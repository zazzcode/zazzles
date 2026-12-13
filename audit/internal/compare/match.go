package compare

import (
	"maps"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func (b *builder) affectedSets() {
	for i, s := range []*state{b.pp.Before, b.pp.After} {
		for _, u := range s.units {
			b.affectedFor(s, i, u)
		}
	}
}

func (b *builder) affectedFor(s *state, side int, u *unit) {
	u.affected = map[string]bool{}
	u.unknown = u.version == "" || s.p.Status != "audited" ||
		s.side.Scope == "prod" && u.scope != "prod" && u.precision == PrecisionCopy
	if u.unknown || u.record == nil {
		return
	}
	for _, a := range u.record.Advisories {
		key := ""
		if b.cat != nil {
			key = b.cat.keyOf(side, u.name, a)
		}
		if key == "" {
			key = advisoryKey(s.p.Ecosystem, u.name, model.PrimaryAdvisoryID(a.IDs))
		}
		u.affected[key] = true
	}
}

func entryIDs(e *entry) []string {
	var ids []string
	for _, a := range []*Advisory{e.before, e.after} {
		if a != nil {
			ids = append(ids, a.IDs...)
		}
	}
	return sortedUnique(ids)
}

// transitions matches units package by package and writes advisory rows.
func (b *builder) transitions() {
	pp := b.pp
	byName := func(units []*unit) map[string][]*unit {
		out := map[string][]*unit{}
		for _, u := range units {
			out[u.name] = append(out[u.name], u)
		}
		return out
	}
	bn, an := byName(pp.Before.units), byName(pp.After.units)
	names := map[string]bool{}
	for n := range bn {
		names[n] = true
	}
	for n := range an {
		names[n] = true
	}
	for _, name := range slices.Sorted(maps.Keys(names)) {
		var groups []group
		if pp.Before.p.Graph != nil && copyPrecision(pp.Before.p) && copyPrecision(pp.After.p) {
			groups = reparent(matchCopies(bn[name], an[name], pp.After.complete), b.atRisk)
		} else {
			groups = b.matchRecords(name, bn[name], an[name])
		}
		for _, g := range groups {
			b.groupRows(g)
		}
	}
}

// matchCopies pairs the copies of one package: a matching non-fallback anchor corroborated by
// peer and bundle context first, then unique reciprocal declaring-edge lineage. Everything
// else is a removal, a new installation or an ambiguous group; nothing is paired by position,
// nearest version or count.
func matchCopies(before, after []*unit, afterComplete bool) []group {
	groups, rb, ra := matchAnchors(before, after)
	for _, g := range lineageComponents(rb, ra) {
		groups = append(groups, classifyComponent(g, afterComplete)...)
	}
	return groups
}

// matchAnchors pairs units by a corroborated anchor and returns those groups plus the units left unpaired.
func matchAnchors(before, after []*unit) (groups []group, rb, ra []*unit) {
	usedB, usedA := map[*unit]bool{}, map[*unit]bool{}
	anchors := map[string]*unit{}
	for _, a := range after {
		if !a.fallback {
			anchors[a.anchor] = a
		}
	}
	for _, b := range before {
		if b.fallback {
			continue
		}
		if a := anchors[b.anchor]; a != nil && a.peers == b.peers && a.bundled == b.bundled {
			groups = append(groups, group{before: []*unit{b}, after: []*unit{a}, basis: BasisAnchor})
			usedB[b], usedA[a] = true, true
		}
	}
	for _, u := range before {
		if !usedB[u] {
			rb = append(rb, u)
		}
	}
	for _, u := range after {
		if !usedA[u] {
			ra = append(ra, u)
		}
	}
	return groups, rb, ra
}

// lineageComponents joins unpaired units that share a declaring parent into groups, in first-seen order.
func lineageComponents(rb, ra []*unit) []*group {
	supported := func(x, y *unit) bool {
		if x.peers != y.peers || x.bundled != y.bundled {
			return false
		}
		for _, p := range x.parents {
			if slices.Contains(y.parents, p) {
				return true
			}
		}
		return false
	}
	n := len(rb) + len(ra)
	parent := make([]int, n)
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(i int) int {
		for parent[i] != i {
			parent[i] = parent[parent[i]]
			i = parent[i]
		}
		return i
	}
	for i, x := range rb {
		for j, y := range ra {
			if supported(x, y) {
				parent[find(i)] = find(len(rb) + j)
			}
		}
	}
	components := map[int]*group{}
	var order []int
	for i := 0; i < n; i++ {
		root := find(i)
		g := components[root]
		if g == nil {
			g = &group{}
			components[root] = g
			order = append(order, root)
		}
		if i < len(rb) {
			g.before = append(g.before, rb[i])
		} else {
			g.after = append(g.after, ra[i-len(rb)])
		}
	}
	out := make([]*group, 0, len(order))
	for _, root := range order {
		out = append(out, components[root])
	}
	return out
}

// classifyComponent sets a lineage component's basis, or splits unrelated copies into one group each.
func classifyComponent(g *group, afterComplete bool) []group {
	switch {
	case len(g.before) == 1 && len(g.after) == 1:
		g.basis = BasisLineage
	case len(g.before) == 1 && len(g.after) == 0 && afterComplete:
		g.basis = BasisRouteRemoved
	case len(g.before) >= 1 && len(g.after) == 0:
		g.basis = BasisUnmatched
	case len(g.before) == 0 && len(g.after) == 1:
		g.basis = BasisNewInstall
	case len(g.before) == 0:
		g.basis = BasisNewInstall
	default:
		g.basis = BasisAmbiguous
	}
	if g.basis == BasisUnmatched && len(g.before) > 1 || g.basis == BasisNewInstall && len(g.after) > 1 {
		// Unrelated copies of one package share no lineage: report them one by one.
		var groups []group
		for _, u := range g.before {
			groups = append(groups, group{before: []*unit{u}, basis: map[bool]string{true: BasisRouteRemoved, false: BasisUnmatched}[afterComplete]})
		}
		for _, u := range g.after {
			groups = append(groups, group{after: []*unit{u}, basis: BasisNewInstall})
		}
		return groups
	}
	return []group{*g}
}

// reparent folds removed routes and unmatched new copies of one package into one ambiguous
// group when a new copy is not proved outside a removed copy's advisories: a copy that lost its
// route while a still-vulnerable copy of the package appeared elsewhere may simply have moved,
// so neither a clear nor a new install is proved. New copies proved clean stay new installs and
// the removals beside them keep their clears.
func reparent(groups []group, atRisk func(removed, added *unit) bool) []group {
	var removed, added []group
	var kept []group
	for _, g := range groups {
		switch g.basis {
		case BasisRouteRemoved:
			removed = append(removed, g)
		case BasisNewInstall:
			added = append(added, g)
		default:
			kept = append(kept, g)
		}
	}
	merged := group{basis: BasisAmbiguous, reparented: true}
	risky := map[int]bool{}
	for i, a := range added {
		for _, r := range removed {
			if atRisk(r.before[0], a.after[0]) {
				risky[i] = true
			}
		}
	}
	if len(risky) == 0 {
		return groups
	}
	for _, r := range removed {
		merged.before = append(merged.before, r.before...)
	}
	for i, a := range added {
		if risky[i] {
			merged.after = append(merged.after, a.after...)
		} else {
			kept = append(kept, a)
		}
	}
	return append(kept, merged)
}

// atRisk reports whether a new copy could carry an advisory of a removed copy: it is reported
// affected, has the removed copy's version, or is not proved outside one of its predicates.
func (b *builder) atRisk(removed, added *unit) bool {
	if added.unknown || len(added.affected) != 0 || added.version == removed.version {
		return true
	}
	match := matcherFor(b.pp.Ecosystem)
	for k := range removed.affected {
		e := b.cat.entries[k]
		if e == nil || e.before == nil {
			return true
		}
		if affected, supported := evaluate(match, b.pp.Ecosystem, e.before, removed.version, added.version); affected || !supported {
			return true
		}
	}
	return false
}

// matchRecords pairs records of one package by version through the full inventory: an
// unchanged pin, a single replacement version or a proved removal.
func (b *builder) matchRecords(name string, before, after []*unit) []group {
	bs, as := b.pp.Before, b.pp.After
	var groups []group
	usedA := map[*unit]bool{}
	afterVersions := as.versions[name]
	for _, u := range before {
		var counterpart *unit
		for _, a := range after {
			if a.version == u.version {
				counterpart = a
			}
		}
		switch {
		case counterpart != nil:
			groups = append(groups, group{before: []*unit{u}, after: []*unit{counterpart}, basis: BasisSameVersion})
			usedA[counterpart] = true
		case as.versions == nil:
			groups = append(groups, group{before: []*unit{u}, basis: BasisInventoryUnavailable})
		case slices.Contains(afterVersions, u.version):
			// The same pin is installed but the after detector reported nothing for it.
			ghost := &unit{key: "record:" + name + "@" + u.version, precision: PrecisionRecord, name: name, version: u.version,
				scope: u.scope, affected: map[string]bool{}, members: u.members}
			groups = append(groups, group{before: []*unit{u}, after: []*unit{ghost}, basis: BasisSameVersion})
		case len(afterVersions) == 0 && as.complete:
			groups = append(groups, group{before: []*unit{u}, basis: BasisRecordRemoved})
		case len(afterVersions) == 0:
			groups = append(groups, group{before: []*unit{u}, basis: BasisUnmatched})
		case len(afterVersions) == 1:
			var counterpartA *unit
			for _, a := range after {
				if a.version == afterVersions[0] && !usedA[a] {
					counterpartA = a
				}
			}
			if counterpartA == nil {
				counterpartA = &unit{key: "record:" + name + "@" + afterVersions[0], precision: PrecisionRecord, name: name,
					version: afterVersions[0], scope: u.scope, affected: map[string]bool{}, members: u.members}
			} else {
				usedA[counterpartA] = true
			}
			groups = append(groups, group{before: []*unit{u}, after: []*unit{counterpartA}, basis: BasisReplacement})
		default:
			groups = append(groups, group{before: []*unit{u}, basis: BasisRecordAmbiguous})
		}
	}
	for _, a := range after {
		if usedA[a] {
			continue
		}
		basis := BasisNewInstall
		if bs.versions != nil && slices.Contains(bs.versions[name], a.version) {
			basis = BasisSameVersionNewReport
		}
		groups = append(groups, group{after: []*unit{a}, basis: basis})
	}
	return groups
}
