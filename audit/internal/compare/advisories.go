package compare

import (
	"maps"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// entry is one advisory of one package joined across the sides.
type entry struct {
	key       string
	pkg       string
	before    *Advisory
	after     *Advisory
	ambiguous string
}

// catalog joins each package's advisories across the sides by authority-qualified ID. Two
// differing primary IDs join only through an ID both sides report; a component with more than
// one advisory on a side is an alias conflict, and title or URL alone never joins.
type catalog struct {
	ecosystem string
	entries   map[string]*entry
	keys      [2]map[string]string
}

func advisoryKey(ecosystem, pkg, primary string) string {
	return primary + "@" + ecosystem + "/" + pkg
}

func newCatalog(ecosystem string, before, after *state) *catalog {
	c := &catalog{ecosystem: ecosystem, entries: map[string]*entry{}, keys: [2]map[string]string{{}, {}}}
	byPkg := advisoryNodesByPackage(before, after)
	for _, pkg := range slices.Sorted(maps.Keys(byPkg)) {
		c.addPackageEntries(pkg, byPkg[pkg])
	}
	c.markIdentityAmbiguous()
	return c
}

// advisoryNode is one merged advisory of one side, tagged with the side it came from.
type advisoryNode struct {
	side int
	adv  Advisory
}

// advisoryNodesByPackage merges each side's advisories per package and primary ID, in sorted order.
func advisoryNodesByPackage(before, after *state) map[string][]advisoryNode {
	byPkg := map[string][]advisoryNode{}
	for i, s := range []*state{before, after} {
		if s == nil {
			continue
		}
		merged := map[string]map[string]*Advisory{}
		for _, r := range s.p.Records {
			for _, a := range r.Advisories {
				primary := model.PrimaryAdvisoryID(a.IDs)
				if merged[r.Name] == nil {
					merged[r.Name] = map[string]*Advisory{}
				}
				if m := merged[r.Name][primary]; m != nil {
					m.IDs = sortedUnique(append(m.IDs, a.IDs...))
					continue
				}
				copied := a
				copied.IDs = sortedUnique(a.IDs)
				merged[r.Name][primary] = &copied
			}
		}
		for _, pkg := range slices.Sorted(maps.Keys(merged)) {
			for _, primary := range slices.Sorted(maps.Keys(merged[pkg])) {
				byPkg[pkg] = append(byPkg[pkg], advisoryNode{i, *merged[pkg][primary]})
			}
		}
	}
	return byPkg
}

// addPackageEntries groups one package's advisories by shared IDs and adds one entry per group,
// or one alias_conflict entry per advisory when a group holds several on one side.
func (c *catalog) addPackageEntries(pkg string, nodes []advisoryNode) {
	ecosystem := c.ecosystem
	parent := make([]int, len(nodes))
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
	owner := map[string]int{}
	for i, n := range nodes {
		for _, id := range n.adv.IDs {
			if j, ok := owner[id]; ok {
				parent[find(i)] = find(j)
			} else {
				owner[id] = i
			}
		}
	}
	components := map[int][]int{}
	for i := range nodes {
		components[find(i)] = append(components[find(i)], i)
	}
	roots := make([]int, 0, len(components))
	for r := range components {
		roots = append(roots, r)
	}
	slices.Sort(roots)
	for _, root := range roots {
		members := components[root]
		var sides [2][]int
		for _, i := range members {
			sides[nodes[i].side] = append(sides[nodes[i].side], i)
		}
		if len(sides[0]) <= 1 && len(sides[1]) <= 1 {
			e := &entry{pkg: pkg}
			if len(sides[0]) == 1 {
				a := nodes[sides[0][0]].adv
				e.before = &a
				e.key = advisoryKey(ecosystem, pkg, model.PrimaryAdvisoryID(a.IDs))
			}
			if len(sides[1]) == 1 {
				a := nodes[sides[1][0]].adv
				e.after = &a
				if e.key == "" {
					e.key = advisoryKey(ecosystem, pkg, model.PrimaryAdvisoryID(a.IDs))
				}
			}
			c.add(e)
			continue
		}
		for _, i := range members {
			a := nodes[i].adv
			e := &entry{pkg: pkg, ambiguous: ReasonAliasConflict,
				key: advisoryKey(ecosystem, pkg, model.PrimaryAdvisoryID(a.IDs)) + "#" + []string{"before", "after"}[nodes[i].side]}
			if nodes[i].side == 0 {
				e.before = &a
			} else {
				e.after = &a
			}
			c.add(e)
		}
	}
}

// markIdentityAmbiguous flags before-only and after-only advisories of one package that share a title or URL.
func (c *catalog) markIdentityAmbiguous() {
	// A before-only and an after-only advisory of one package sharing a title or URL cannot be
	// told apart from a renumbering without evidence: both are ambiguous.
	for _, e := range c.entries {
		if e.before == nil || e.after != nil || e.ambiguous != "" {
			continue
		}
		for _, other := range c.entries {
			if other.pkg != e.pkg || other.before != nil || other.after == nil || other.ambiguous != "" && other.ambiguous != ReasonIdentityAmbiguous {
				continue
			}
			if e.before.Title != "" && e.before.Title == other.after.Title || e.before.URL != "" && e.before.URL == other.after.URL {
				e.ambiguous, other.ambiguous = ReasonIdentityAmbiguous, ReasonIdentityAmbiguous
			}
		}
	}
}

func (c *catalog) add(e *entry) {
	c.entries[e.key] = e
	if e.before != nil {
		c.keys[0][e.pkg+"\x00"+model.PrimaryAdvisoryID(e.before.IDs)] = e.key
	}
	if e.after != nil {
		c.keys[1][e.pkg+"\x00"+model.PrimaryAdvisoryID(e.after.IDs)] = e.key
	}
}

// keyOf returns the joined key of an advisory reported on one side for a package.
func (c *catalog) keyOf(side int, pkg string, a Advisory) string {
	return c.keys[side][pkg+"\x00"+model.PrimaryAdvisoryID(a.IDs)]
}

// sourceReasons lists how an advisory's evidence differs between the sides: predicate drift
// is kept apart from enrichment-only changes.
func (e *entry) sourceReasons() []string {
	var reasons []string
	if e.ambiguous != "" {
		reasons = append(reasons, e.ambiguous)
	}
	if e.before == nil || e.after == nil {
		return reasons
	}
	if e.before.Affected != e.after.Affected || !slices.Equal(sortedUnique(e.before.FixVersions), sortedUnique(e.after.FixVersions)) {
		reasons = append(reasons, ReasonPredicateChanged)
	}
	if e.before.Severity != e.after.Severity {
		reasons = append(reasons, ReasonEnrichmentChanged)
	}
	for _, id := range e.after.IDs {
		if !slices.Contains(e.before.IDs, id) {
			reasons = append(reasons, ReasonAliasAdded)
			break
		}
	}
	for _, id := range e.before.IDs {
		if !slices.Contains(e.after.IDs, id) {
			reasons = append(reasons, ReasonAliasRemoved)
			break
		}
	}
	return reasons
}

// predicateEvidenced reports whether both sides report the advisory with one identical,
// non-empty applicable predicate.
func (e *entry) predicateEvidenced() bool {
	if e.before == nil || e.after == nil || e.ambiguous != "" {
		return false
	}
	if e.before.Affected != "" {
		return e.before.Affected == e.after.Affected
	}
	return len(e.before.FixVersions) != 0 &&
		slices.Equal(sortedUnique(e.before.FixVersions), sortedUnique(e.after.FixVersions))
}

func advisoryFacts(a *Advisory) *AdvisoryFacts {
	if a == nil {
		return nil
	}
	// The band follows Audit's own ordering, so a threshold objective agrees with the digest;
	// Audit's ordering writes "medium" where the tools write "moderate".
	band := strings.ToLower(a.Band)
	if band == "" {
		band = strings.ToLower(a.Severity)
	}
	if band == "medium" {
		band = "moderate"
	}
	if _, ok := severityRank[band]; !ok {
		band = "unknown"
	}
	return &AdvisoryFacts{IDs: sortedUnique(a.IDs), Severity: a.Severity, Band: band, Affected: a.Affected,
		FixVersions: sortedUnique(a.FixVersions), Source: a.Source}
}

// band is the stronger band of an entry's two sides.
func (e *entry) band() string {
	best := "unknown"
	for _, a := range []*Advisory{e.before, e.after} {
		if f := advisoryFacts(a); f != nil && severityRank[f.Band] > severityRank[best] {
			best = f.Band
		}
	}
	return best
}
