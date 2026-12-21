package evidence

import (
	"maps"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/compare"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// Graph delta categories. Copy precision has moved; record precision has changed.
const (
	deltaAdded         = "added"
	deltaRemoved       = "removed"
	deltaReplaced      = "replaced"
	deltaChanged       = "changed"
	deltaUnchanged     = "unchanged"
	deltaMoved         = "moved"
	deltaParentChanged = "parent_changed"
	// deltaAmbiguous counts correspondences the comparator could not resolve to one lineage.
	deltaAmbiguous = "ambiguous"
	// exampleKeys bounds the example keys of one category.
	exampleKeys = 8
)

var (
	copyCategories      = []string{deltaAdded, deltaReplaced, deltaRemoved, deltaUnchanged, deltaMoved, deltaAmbiguous}
	recordCategories    = []string{deltaAdded, deltaRemoved, deltaChanged, deltaUnchanged, deltaAmbiguous}
	placementCategories = []string{deltaAdded, deltaRemoved, deltaReplaced, deltaUnchanged, deltaMoved, deltaParentChanged}
)

// graphDelta builds each project's two tables: the comparator's correspondences (lineage) and
// both saved lock inventories keyed by placement. Neither is added to the other.
func graphDelta(pair *compare.Pair, d *compare.Delta) []ProjectDelta {
	byProject := map[string][]compare.Correspondence{}
	for _, c := range d.Correspondences() {
		byProject[c.Project] = append(byProject[c.Project], c)
	}
	sides := map[string][2]*compare.Project{}
	for i, side := range []*compare.Side{pair.Before, pair.After} {
		for j := range side.Projects {
			p := &side.Projects[j]
			key := compare.ProjectKey(p.Dir, p.Ecosystem)
			entry := sides[key]
			entry[i] = p
			sides[key] = entry
		}
	}
	out := []ProjectDelta{}
	for _, key := range slices.Sorted(maps.Keys(sides)) {
		pd := ProjectDelta{Project: key}
		projects := sides[key]
		switch {
		case projects[0] == nil:
			pd.AdvisoryUnitsReason = optional(compare.ReasonProjectAbsentBefore)
		case projects[1] == nil:
			pd.AdvisoryUnitsReason = optional(compare.ReasonProjectAbsentAfter)
		default:
			pd.AdvisoryUnits = advisoryUnits(projects, byProject[key])
		}
		pd.WholeLock, pd.WholeLockReason = wholeLock(projects)
		out = append(out, pd)
	}
	return out
}

func newCategories(names []string) map[string]Category {
	out := map[string]Category{}
	for _, n := range names {
		out[n] = Category{Examples: []string{}}
	}
	return out
}

func addExample(categories map[string]Category, name, key string) {
	c := categories[name]
	c.Count++
	if len(c.Examples) < exampleKeys {
		c.Examples = append(c.Examples, key)
	}
	categories[name] = c
}

// advisoryUnits counts the comparator's correspondences of one project, one per group.
func advisoryUnits(projects [2]*compare.Project, groups []compare.Correspondence) *AdvisoryUnits {
	precision := compare.PrecisionRecord
	if copyUnits(projects[0]) && copyUnits(projects[1]) {
		precision = compare.PrecisionCopy
	}
	names := recordCategories
	if precision == compare.PrecisionCopy {
		names = copyCategories
	}
	a := &AdvisoryUnits{Basis: basisLineage, Precision: precision, Categories: newCategories(names)}
	for _, g := range groups {
		name, key := correspondenceCategory(g, precision)
		addExample(a.Categories, name, key)
	}
	return a
}

// copyUnits mirrors the comparator: Node projects with a saved graph count copies.
func copyUnits(p *compare.Project) bool {
	return model.NodeEcosystem(p.Ecosystem) && p.Graph != nil
}

// correspondenceCategory names a group's category and its example key.
func correspondenceCategory(g compare.Correspondence, precision string) (string, string) {
	key := func(u compare.UnitView) string {
		if u.Location != "" {
			return u.Location
		}
		return u.Name + "@" + u.Version
	}
	switch {
	case len(g.Before) == 1 && len(g.After) == 1:
		b, a := g.Before[0], g.After[0]
		switch {
		case b.Version != a.Version && precision == compare.PrecisionCopy:
			return deltaReplaced, key(b)
		case b.Version != a.Version:
			return deltaChanged, key(b)
		case precision == compare.PrecisionCopy && b.Location != a.Location:
			return deltaMoved, key(b)
		default:
			return deltaUnchanged, key(b)
		}
	case len(g.Before) == 1 && len(g.After) == 0:
		return deltaRemoved, key(g.Before[0])
	case len(g.Before) == 0 && len(g.After) == 1:
		return deltaAdded, key(g.After[0])
	case len(g.Before) > 0:
		return deltaAmbiguous, key(g.Before[0])
	default:
		return deltaAmbiguous, key(g.After[0])
	}
}

// placed is one locked package at one placement with its incoming edges.
type placed struct {
	name, version string
	incoming      []string
}

func placements(g *facts.Graph) map[string]placed {
	out := map[string]placed{}
	for location, n := range g.Nodes {
		if n.Name == "" {
			continue
		}
		out[location] = placed{name: n.Name, version: n.Version}
	}
	for _, e := range g.Edges {
		p, ok := out[e.To]
		if !ok {
			continue
		}
		from := e.From
		if from == "" {
			from = "manifest:" + e.Manifest
		}
		p.incoming = append(p.incoming, from+">"+e.Name)
		out[e.To] = p
	}
	for location, p := range out {
		slices.Sort(p.incoming)
		p.incoming = slices.Compact(p.incoming)
		out[location] = p
	}
	return out
}

// wholeLock counts every locked package of both saved inventories by placement. It describes
// movement only and is never lineage evidence.
func wholeLock(projects [2]*compare.Project) (*WholeLock, *string) {
	var graphs [2]map[string]placed
	for i, p := range projects {
		switch {
		case p == nil:
			graphs[i] = map[string]placed{}
		case p.Graph == nil:
			return nil, optional("graph_unavailable_" + []string{"before", "after"}[i])
		default:
			graphs[i] = placements(p.Graph)
		}
	}
	w := &WholeLock{Basis: basisPlacement, Categories: newCategories(placementCategories)}
	before, after := graphs[0], graphs[1]
	removed, added := map[string][]string{}, map[string][]string{}
	locations := map[string]bool{}
	for l := range before {
		locations[l] = true
	}
	for l := range after {
		locations[l] = true
	}
	for _, l := range slices.Sorted(maps.Keys(locations)) {
		b, inB := before[l]
		a, inA := after[l]
		switch {
		case inB && !inA:
			removed[b.name+"@"+b.version] = append(removed[b.name+"@"+b.version], l)
		case !inB && inA:
			added[a.name+"@"+a.version] = append(added[a.name+"@"+a.version], l)
		case b.name != a.name:
			removed[b.name+"@"+b.version] = append(removed[b.name+"@"+b.version], l)
			added[a.name+"@"+a.version] = append(added[a.name+"@"+a.version], l)
		case b.version != a.version:
			addExample(w.Categories, deltaReplaced, l)
		case !slices.Equal(b.incoming, a.incoming):
			addExample(w.Categories, deltaParentChanged, l)
		default:
			addExample(w.Categories, deltaUnchanged, l)
		}
	}
	// A move is exactly one removed and one added copy of one name and version.
	for _, nv := range slices.Sorted(maps.Keys(removed)) {
		if len(removed[nv]) == 1 && len(added[nv]) == 1 {
			addExample(w.Categories, deltaMoved, removed[nv][0]+" -> "+added[nv][0])
			delete(added, nv)
			continue
		}
		for _, l := range removed[nv] {
			addExample(w.Categories, deltaRemoved, l)
		}
	}
	var rest []string
	for _, ls := range added {
		rest = append(rest, ls...)
	}
	slices.Sort(rest)
	for _, l := range rest {
		addExample(w.Categories, deltaAdded, l)
	}
	return w, nil
}

// graphChanged reports whether either table of any project records a change.
func graphChanged(deltas []ProjectDelta, m compare.MovementCounts) bool {
	for _, pd := range deltas {
		for _, cats := range []map[string]Category{advisoryCategories(pd), wholeCategories(pd)} {
			for name, c := range cats {
				if name != deltaUnchanged && c.Count > 0 {
					return true
				}
			}
		}
	}
	return m.PackagesAdded+m.PackagesRemoved+m.VersionsChanged+m.PlacementsMoved+m.ByteOnlyChanges+m.InputsChanged > 0
}

func advisoryCategories(pd ProjectDelta) map[string]Category {
	if pd.AdvisoryUnits == nil {
		return nil
	}
	return pd.AdvisoryUnits.Categories
}

func wholeCategories(pd ProjectDelta) map[string]Category {
	if pd.WholeLock == nil {
		return nil
	}
	return pd.WholeLock.Categories
}
