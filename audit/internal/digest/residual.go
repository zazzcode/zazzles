package digest

import (
	"cmp"
	"maps"
	"slices"
)

// group is a residual group: left copies no single dependency record owns.
type group struct {
	id, by, owner, ownerVersion string
	copies                      []*copyInfo
}

// placeResiduals puts each left copy in exactly one residual line: a vendored owner's group,
// the residual list of the one dependency that reaches it, a shared package's group, or the
// project's unattributed group.
func (b *projectBuilder) placeResiduals() {
	for _, c := range b.ordered {
		if c.cleared != nil {
			continue
		}
		switch {
		case len(c.subjects) == 0:
			b.addToGroup(c, unattributedID(b.dir()), groupUnattributed, "", "")
		case c.c.Bundled != nil && *c.c.Bundled && c.c.BundleOwner != "":
			owner := b.nameAt(c.c.BundleOwner)
			b.addToGroup(c, vendoredGroupID(b.dir(), owner), groupVendored, owner, b.versionAt(c.c.BundleOwner))
			c.route = b.vendoredRoute(c)
		case len(c.subjects) == 1:
			c.line = c.subjects[0] + "#" + c.reason
		default:
			b.addToGroup(c, sharedGroupID(b.dir(), c.c.Name), groupShared, "", "")
		}
	}
	for _, id := range slices.Sorted(maps.Keys(b.groups)) {
		if g := b.groups[id]; g.by == groupVendored {
			b.mergeOwners(g)
		}
	}
}

func (b *projectBuilder) addToGroup(c *copyInfo, id, by, owner, version string) {
	g := b.groups[id]
	if g == nil {
		g = &group{id: id, by: by, owner: owner, ownerVersion: version}
		b.groups[id] = g
	}
	g.copies = append(g.copies, c)
	c.line, c.group = id, id
}

// residualCauses groups the left copies only this dependency reaches by reason; at most eight
// entries, worst band then copies descending, the rest summed into one entry of reason other.
func (b *projectBuilder) residualCauses(r *row) []ResidualCause {
	byReason := map[string][]*copyInfo{}
	for _, c := range b.ordered {
		if c.cleared == nil && c.group == "" && len(c.subjects) == 1 && c.subjects[0] == r.id {
			byReason[c.reason] = append(byReason[c.reason], c)
		}
	}
	var causes []ResidualCause
	members := map[string][]*copyInfo{}
	for _, reason := range slices.Sorted(maps.Keys(byReason)) {
		cause := b.cause(r.id+"#"+reason, reason, byReason[reason])
		members[cause.ID] = byReason[reason]
		causes = append(causes, cause)
	}
	slices.SortFunc(causes, func(x, y ResidualCause) int {
		return cmp.Or(cmp.Compare(bandRank(x.WorstBand), bandRank(y.WorstBand)), cmp.Compare(y.Copies, x.Copies), cmp.Compare(x.ID, y.ID))
	})
	if len(causes) <= capResidual {
		return causes
	}
	var rest []*copyInfo
	for _, cause := range causes[capResidual:] {
		rest = append(rest, members[cause.ID]...)
	}
	slices.SortFunc(rest, func(x, y *copyInfo) int { return cmp.Compare(x.id, y.id) })
	other := b.cause(r.id+"#"+ReasonOther, ReasonOther, rest)
	other.Route = Route{Class: ClassNone, Change: changeNone}
	return append(causes[:capResidual], other)
}

func (b *projectBuilder) cause(id, reason string, copies []*copyInfo) ResidualCause {
	packages, more := packageCounts(copies)
	refs, refsMore := copyRefs(copies)
	return ResidualCause{ID: id, Reason: reason, Copies: len(copies), Scope: scopeOf(copies), WorstBand: worstOf(copies),
		Packages: packages, PackagesMore: more, Route: routeOf(copies), Refs: refs, More: refsMore}
}

// routeOf is the route of the group's worst copy, the first by copy ID among equals.
func routeOf(copies []*copyInfo) Route {
	var best *copyInfo
	for _, c := range copies {
		if best == nil || bandRank(c.band) < bandRank(best.band) {
			best = c
		}
	}
	if best == nil {
		return Route{Class: ClassNone, Change: changeNone}
	}
	return best.route
}

func worstOf(copies []*copyInfo) string {
	worst := ""
	for _, c := range copies {
		worst = worse(worst, c.band)
	}
	if worst == "" {
		return "unknown"
	}
	return worst
}

// packageCounts lists name, version and copies, worst band first, then name and version, at
// most 20.
func packageCounts(copies []*copyInfo) ([]PackageCount, int) {
	type key struct{ name, version string }
	counts := map[key]int{}
	bands := map[key]string{}
	for _, c := range copies {
		k := key{c.c.Name, c.c.Version}
		counts[k]++
		bands[k] = worse(bands[k], c.band)
	}
	keys := slices.Collect(maps.Keys(counts))
	slices.SortFunc(keys, func(x, y key) int {
		return cmp.Or(cmp.Compare(bandRank(bands[x]), bandRank(bands[y])), cmp.Compare(x.name, y.name), cmp.Compare(x.version, y.version))
	})
	out := []PackageCount{}
	for i, k := range keys {
		if i == capPackages {
			return out, len(keys) - capPackages
		}
		out = append(out, PackageCount{Name: k.name, Version: k.version, Copies: counts[k]})
	}
	return out, 0
}

func copyRefs(copies []*copyInfo) ([]string, int) {
	var ids []string
	for _, c := range copies {
		ids = append(ids, c.id)
	}
	slices.Sort(ids)
	return capList(ids, capRefs)
}

func reasonCounts(copies []*copyInfo) map[string]int {
	out := map[string]int{}
	for _, c := range copies {
		out[c.reason]++
	}
	return out
}

// groupRecord builds a residual-group record.
func (b *projectBuilder) groupRecord(g *group) Record {
	copies := slices.Clone(g.copies)
	slices.SortFunc(copies, func(x, y *copyInfo) int { return cmp.Compare(x.id, y.id) })
	var controllers []string
	for _, c := range copies {
		controllers = appendUnique(controllers, c.subjects...)
	}
	slices.Sort(controllers)
	controllers, controllersMore := capList(controllers, capControllers)
	if controllers == nil {
		controllers = []string{}
	}
	packages, packagesMore := packageCounts(copies)
	refs, more := copyRefs(copies)
	info := &GroupInfo{Members: copyMembers(copies), By: g.by, Controllers: controllers, ControllersMore: controllersMore, Packages: packages,
		PackagesMore: packagesMore, ByReason: reasonCounts(copies), WorstBand: worstOf(copies), Route: routeOf(copies),
		Refs: refs, More: more}
	if g.by == groupVendored {
		info.Owner = &OwnerRef{Name: g.owner, Version: g.ownerVersion}
	}
	return Record{Schema: Schema, Kind: KindResidual, ID: g.id, Project: b.projectRef(""), Scope: scopeOf(copies),
		Affected: counts(copies, nil), Advisories: b.advisories(copies), Group: info}
}
