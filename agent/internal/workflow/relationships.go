package workflow

import (
	"cmp"
	"slices"
)

type unitID struct{ ecosystem, dir, kind, id string }

func (t auditTarget) unitID() unitID { return unitID{t.Ecosystem, t.Dir, t.Unit, t.ID} }

// A declaration is local to a manifest. Several declarations may reach one copy.
type declaration struct {
	Ecosystem string `json:"ecosystem"`
	Dir       string `json:"dir"`
	Manifest  string `json:"manifest"`
	Name      string `json:"name"`
}

// ParentOpportunity separates candidate-wide results from the predicted copy set.
type ParentOpportunity struct {
	Recommendation string `json:"recommendation_id,omitempty"`
	Verified       int    `json:"verified_target_count,omitempty"`
	Outside        int    `json:"verified_outside_projection,omitempty"`
	declaration
	Reachable []string `json:"reachable_copies"`
	Release   string   `json:"suggested_release,omitempty"`
	Projected []string `json:"projected_copies,omitempty"`
}

type relationshipIndex map[declaration]*ParentOpportunity

func (g relationshipIndex) link(u unitID, d declaration) {
	if g[d] == nil {
		g[d] = &ParentOpportunity{declaration: d}
	}
	g[d].Reachable = append(g[d].Reachable, u.id)
}

// Project only the intersection. Audit can predict an effect for a sibling
// outside the selected objective, or reach a copy the change cannot clear.
func (g relationshipIndex) project(d declaration, release string, refs []string) {
	p := g[d]
	if p == nil {
		return
	}
	selected := map[string]bool{}
	for _, id := range p.Reachable {
		selected[id] = true
	}
	for _, id := range refs {
		if selected[id] {
			p.Projected = append(p.Projected, id)
		}
	}
	if len(p.Projected) > 0 {
		p.Release = release
	}
}

func (g relationshipIndex) report() []ParentOpportunity {
	rows := make([]ParentOpportunity, 0, len(g))
	for _, p := range g {
		slices.Sort(p.Reachable)
		p.Reachable = slices.Compact(p.Reachable)
		slices.Sort(p.Projected)
		p.Projected = slices.Compact(p.Projected)
		rows = append(rows, *p)
	}
	slices.SortFunc(rows, func(a, b ParentOpportunity) int {
		return cmp.Or(cmp.Compare(len(b.Projected), len(a.Projected)), cmp.Compare(len(b.Reachable), len(a.Reachable)),
			cmp.Compare(a.Ecosystem, b.Ecosystem), cmp.Compare(a.Dir, b.Dir), cmp.Compare(a.Manifest, b.Manifest), cmp.Compare(a.Name, b.Name))
	})
	return rows
}

// divide runs only on a set that exceeded the public summary size. At each
// level connect units sharing a boundary, including overlapping parent paths.
// If the whole set is connected, try finer boundaries before splitting a unit.
func (g relationshipIndex) divide(targets []auditTarget) [2][]auditTarget {
	units := map[unitID][]auditTarget{}
	for _, t := range targets {
		u := t.unitID()
		units[u] = append(units[u], t)
	}
	for level := 0; level < 5; level++ {
		components := map[unitID]unitID{}
		for u := range units {
			components[u] = u
		}
		root := func(u unitID) unitID {
			for components[u] != u {
				components[u] = components[components[u]]
				u = components[u]
			}
			return u
		}
		first := map[declaration]unitID{}
		join := func(key declaration, u unitID) {
			if _, ok := units[u]; !ok {
				return
			}
			if prev, ok := first[key]; ok {
				components[root(u)] = root(prev)
			} else {
				first[key] = u
			}
		}
		switch level {
		case 0: // project
			for u := range units {
				join(declaration{Ecosystem: u.ecosystem, Dir: u.dir}, u)
			}
		case 1, 2, 3: // workspace, declaring package, projected candidate
			for d, p := range g {
				ids := p.Reachable
				if level == 1 {
					d.Name = ""
				}
				if level == 3 {
					ids = p.Projected
				}
				for _, id := range ids {
					join(d, unitID{d.Ecosystem, d.Dir, "copy", id})
				}
			}
		case 4: // installed copy or record
		}
		grouped := map[unitID][]auditTarget{}
		for u, list := range units {
			r := root(u)
			grouped[r] = append(grouped[r], list...)
		}
		if len(grouped) > 1 {
			blocks := make([][]auditTarget, 0, len(grouped))
			for _, list := range grouped {
				blocks = append(blocks, list)
			}
			return packTargets(blocks)
		}
	}
	blocks := make([][]auditTarget, 0, len(targets))
	for _, t := range targets {
		blocks = append(blocks, []auditTarget{t})
	}
	return packTargets(blocks)
}

func sortTargets(ts []auditTarget) {
	slices.SortFunc(ts, func(a, b auditTarget) int { return cmp.Compare(a.key(), b.key()) })
}

// Largest first, with a stable tie break. The estimate affects packing only.
// Audit decides whether a child actually fits the output format.
func packTargets(blocks [][]auditTarget) [2][]auditTarget {
	type block struct {
		targets []auditTarget
		size    int
	}
	queue := make([]block, 0, len(blocks))
	for _, list := range blocks {
		sortTargets(list)
		size := 0
		for _, t := range list {
			size += 110 + len(t.key())
		}
		queue = append(queue, block{list, size})
	}
	slices.SortFunc(queue, func(a, b block) int {
		return cmp.Or(cmp.Compare(b.size, a.size), cmp.Compare(a.targets[0].key(), b.targets[0].key()))
	})
	var result [2][]auditTarget
	var sizes [2]int
	for _, b := range queue {
		i := 0
		if sizes[0] > sizes[1] {
			i = 1
		}
		result[i] = append(result[i], b.targets...)
		sizes[i] += b.size
	}
	for _, list := range result {
		sortTargets(list)
	}
	return result
}

// evaluate counts verified associations per declaration. Shared copies can
// appear in several rows. Only the receipt target set is a global count.
func (r *RelationshipReport) evaluate(o boundedObjective, verified []string) {
	if r == nil {
		return
	}
	counts := map[unitID]int{}
	for _, t := range o.Targets {
		if _, ok := slices.BinarySearch(verified, t.key()); ok {
			counts[t.unitID()]++
		}
	}
	for i := range r.Parents {
		p := &r.Parents[i]
		for _, id := range p.Reachable {
			n := counts[unitID{p.Ecosystem, p.Dir, "copy", id}]
			p.Verified += n
			if _, ok := slices.BinarySearch(p.Projected, id); !ok && p.Release != "" {
				p.Outside += n
			}
		}
	}
}
