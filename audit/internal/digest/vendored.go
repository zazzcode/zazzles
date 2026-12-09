package digest

import (
	"cmp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

// Note codes of vendored groups (specification 08), on the record of the controller a group's
// route names.
const (
	NoteVendoredNoLater = "vendored_owner_no_later_release"
	NoteVendoredKept    = "vendored_owner_kept"
)

// Group outcomes the vendored ladder form and its notes read, and the step and reason of an
// owner override.
const (
	vendoredNoLater       = "no_later_release"
	vendoredKept          = "owner_kept"
	stepOwnerOverride     = "owner-override"
	reasonVerifiedArchive = "verified_archive"
)

// VendoredOwnerCount is one entry of a dependency record's ecosystem_detail.vendored_owners: an
// owner that vendors left copies reachable from the dependency, its version and the copies.
type VendoredOwnerCount struct {
	Owner   string `json:"owner"`
	Version string `json:"version"`
	Copies  int    `json:"copies"`
}

func vendoredCopy(c *copyInfo) bool {
	return c.c.Bundled != nil && *c.c.Bundled && c.c.BundleOwner != ""
}

// indexVendored indexes the companion's vendored groups by owner location.
func (b *projectBuilder) indexVendored() {
	if b.cand == nil {
		return
	}
	for i := range b.cand.Vendored {
		g := &b.cand.Vendored[i]
		b.vendored[g.Owner.Location] = g
	}
}

// vendoredRoute is the route a left vendored copy takes from its group: replace at the
// controller for a group no release or override settles, none for an unknown group, else the
// route its step gives.
func (b *projectBuilder) vendoredRoute(c *copyInfo) Route {
	g := b.vendored[c.c.BundleOwner]
	switch {
	case g == nil:
		return c.route
	case g.Route.Kind == "replace-controller":
		return Route{Class: ClassReplace, Package: g.Route.Controller, Change: changeNone}
	case g.Route.Kind == "none":
		return Route{Class: ClassNone, Package: g.Owner.Name, Change: changeNone}
	}
	return c.route
}

// vendoredRank orders group outcomes by the combining rule: an owner override first, then the
// controller order owner_kept, no_later_release, owner_updated_unverified, the others, unknown
// and shared_owner.
var vendoredRank = []string{"owner_overridden", vendoredKept, vendoredNoLater, "owner_updated_unverified", "owner_removed",
	"owner_updated_verified", "unknown", "shared_owner"}

// mergeOwners settles a vendored record whose copies sit under more than one locked location of
// the owner's name (its ID holds no version): the owner's versions are listed in version order,
// and every copy takes the route of the location whose group comes first in the combining order.
func (b *projectBuilder) mergeOwners(g *group) {
	var locations []string
	for _, c := range g.copies {
		if !slices.Contains(locations, c.c.BundleOwner) {
			locations = append(locations, c.c.BundleOwner)
		}
	}
	if len(locations) < 2 {
		return
	}
	var versions []string
	for _, location := range locations {
		if v := b.versionAt(location); v != "" && !slices.Contains(versions, v) {
			versions = append(versions, v)
		}
	}
	slices.SortFunc(versions, b.compare)
	g.ownerVersion = strings.Join(versions, ", ")
	rank := func(location string) int {
		if v := b.vendored[location]; v != nil {
			if i := slices.Index(vendoredRank, v.Outcome); i >= 0 {
				return i
			}
		}
		return len(vendoredRank)
	}
	slices.SortFunc(locations, func(x, y string) int { return cmp.Or(cmp.Compare(rank(x), rank(y)), cmp.Compare(x, y)) })
	route := g.copies[slices.IndexFunc(g.copies, func(c *copyInfo) bool { return c.c.BundleOwner == locations[0] })].route
	for _, c := range g.copies {
		c.route = route
	}
}

// ownOutcome is a dependency's own outcome for the vendored group of an owner, "" when it is
// not one of the group's controllers.
func (b *projectBuilder) ownOutcome(r *row, owner string) string {
	g := b.vendored[owner]
	if g == nil {
		return ""
	}
	for _, c := range g.Controllers {
		if c.Manifest == r.subject.manifest && c.Name == r.subject.name {
			return c.Outcome
		}
	}
	return ""
}

// vendoredReplace is ladder rule 2 form (c): applies when a left copy the dependency alone
// reaches is vendored in a known group; replace when every such copy is in a group whose outcome
// is no_later_release or owner_kept (or has a replace step for the dependency's own package),
// and neither a release of the dependency nor a set row clears a copy it reaches. When one does,
// the class comes from what clears it and the record carries partial_replace; a copy another
// dependency's own row clears does not block replace.
func (b *projectBuilder) vendoredReplace(r *row) (applies, replace bool) {
	var sole []*copyInfo
	for _, c := range b.leftCopies(r) {
		if len(c.subjects) == 1 && c.subjects[0] == r.id {
			sole = append(sole, c)
			applies = applies || vendoredCopy(c) && b.vendored[c.c.BundleOwner] != nil
		}
	}
	if !applies || r.subject.rec != nil && r.subject.rec.Status == "unknown" {
		return applies, false
	}
	if b.clearedByOwnOrSet(r) {
		return true, false
	}
	for _, c := range sole {
		g := b.vendored[c.c.BundleOwner]
		switch {
		case vendoredCopy(c) && g != nil && (g.Outcome == vendoredNoLater || g.Outcome == vendoredKept):
		case c.route.Class == ClassReplace && c.route.Package == r.subject.name:
		default:
			return true, false
		}
	}
	return true, true
}

// clearedByOwnOrSet reports whether a copy the dependency reaches is cleared by its own row or by
// a set row (rules 3 to 7).
func (b *projectBuilder) clearedByOwnOrSet(r *row) bool {
	return slices.ContainsFunc(b.reachable(r.id), func(c *copyInfo) bool {
		return c.cleared != nil && (c.cleared == r || c.cleared.kind == KindPackage || c.cleared.kind == KindSet)
	})
}

// openGroups lists the vendored groups left open with a copy reachable from the dependency, in
// owner order.
func (b *projectBuilder) openGroups(r *row) []*facts.VendoredGroup {
	var out []*facts.VendoredGroup
	for _, c := range b.leftCopies(r) {
		if g := b.vendored[c.c.BundleOwner]; vendoredCopy(c) && g != nil && !slices.Contains(out, g) {
			out = append(out, g)
		}
	}
	slices.SortFunc(out, func(x, y *facts.VendoredGroup) int { return cmp.Compare(x.Owner.Location, y.Owner.Location) })
	return out
}

// vendoredFields sets a dependency record's vendored note codes, partial_replace and
// ecosystem_detail.vendored_owners. Rule: the route's controller of a group left open with
// outcome no_later_release or owner_kept carries that group's note; a dependency whose own
// outcome for such a group is one of those, and some of whose copies a row clears, carries
// partial_replace.
func (b *projectBuilder) vendoredFields(r *row, rec *Record) {
	groups := b.openGroups(r)
	if len(groups) == 0 {
		return
	}
	cleared := b.clearedByOwnOrSet(r)
	var owners []VendoredOwnerCount
	for _, g := range groups {
		copies := 0
		for _, c := range b.groups[vendoredGroupID(b.dir(), g.Owner.Name)].copies {
			if c.c.BundleOwner == g.Owner.Location {
				copies++
			}
		}
		owners = append(owners, VendoredOwnerCount{Owner: g.Owner.Name, Version: g.Owner.Version, Copies: copies})
		if g.Route.Controller == r.subject.name && slices.ContainsFunc(g.Controllers, func(c facts.VendoredController) bool {
			return c.Name == r.subject.name && c.Manifest == r.subject.manifest
		}) {
			switch g.Outcome {
			case vendoredNoLater:
				rec.Notes = appendUnique(rec.Notes, NoteVendoredNoLater)
			case vendoredKept:
				rec.Notes = appendUnique(rec.Notes, NoteVendoredKept)
			}
		}
		if own := b.ownOutcome(r, g.Owner.Location); cleared && (own == vendoredNoLater || own == vendoredKept) {
			rec.Notes = appendUnique(rec.Notes, NotePartialReplace)
		}
	}
	if rec.EcosystemDetail == nil {
		rec.EcosystemDetail = map[string]any{}
	}
	rec.EcosystemDetail["vendored_owners"] = owners
	if len(owners) > capDetail {
		rec.EcosystemDetail["vendored_owners"] = slices.Clone(owners[:capDetail])
		rec.EcosystemDetail["vendored_owners_more"] = len(owners) - capDetail
	}
}

// fitVendoredOwners cuts the last entry of a dependency record's vendored_owners into
// vendored_owners_more; it reports whether it cut one.
func fitVendoredOwners(r *Record) bool {
	owners, ok := r.EcosystemDetail["vendored_owners"].([]VendoredOwnerCount)
	if !ok || len(owners) == 0 {
		return false
	}
	more, _ := r.EcosystemDetail["vendored_owners_more"].(int)
	r.EcosystemDetail["vendored_owners"] = slices.Clone(owners[:len(owners)-1])
	r.EcosystemDetail["vendored_owners_more"] = more + 1
	return true
}
