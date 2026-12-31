package digest

import (
	"cmp"
	"slices"
	"strconv"

	"github.com/zazzcode/zazzles/audit/internal/schema"
)

// List caps: every list in a record is cut and carries a sibling count of what was cut.
const (
	capRefs         = 20
	capAdvisories   = 20
	capPackages     = 20
	capControllers  = 20
	capMembers      = 50
	capGroups       = 20
	capImpact       = 20
	capResidual     = 8
	capAlternatives = 3
	capDetail       = 20
	capMoves        = 20
	capEdits        = 20
	// RecordLimit is the base allowance for record data other than workspace member lists.
	RecordLimit = schema.RecordLimit
)

// capList keeps the first n entries and returns the count of the rest.
func capList[T any](list []T, n int) ([]T, int) {
	if len(list) <= n {
		return list, 0
	}
	return slices.Clone(list[:n]), len(list) - n
}

// counts sums copies by band and scope; shared counts copies reachable from another declared
// dependency than the given one.
func counts(copies []*copyInfo, owner *subject) Counts {
	out := Counts{ByBand: map[string]int{}}
	for _, c := range copies {
		out.Copies++
		out.ByBand[c.band]++
		switch c.scope {
		case "prod":
			out.Prod++
		case "dev":
			out.Dev++
		default:
			out.Unknown++
		}
		if owner != nil && slices.ContainsFunc(c.subjects, func(id string) bool { return id != owner.id }) {
			out.Shared++
		}
	}
	return out
}

func byBand(copies []*copyInfo) map[string]int {
	out := map[string]int{}
	for _, c := range copies {
		out[c.band]++
	}
	return out
}

// scopeOf is prod when any copy is prod, else dev when any is dev, else unknown.
func scopeOf(copies []*copyInfo) string {
	scope := "unknown"
	for _, c := range copies {
		if c.scope == "prod" {
			return "prod"
		}
		if c.scope == "dev" {
			scope = "dev"
		}
	}
	return scope
}

func scopeRank(scope string) int {
	switch scope {
	case "prod":
		return 0
	case "dev":
		return 1
	}
	return 2
}

// advisories lists the primary advisory IDs on the copies, worst band first, at most 20, with
// the known-exploited count when the catalogue was fetched and the highest EPSS score.
func (b *projectBuilder) advisories(copies []*copyInfo) *AdvisoryRefs {
	bands := map[string]string{}
	kev := map[string]bool{}
	epss, known := 0.0, false
	for _, c := range copies {
		for _, id := range c.advisories {
			bands[id] = worse(bands[id], c.band)
		}
		for _, id := range c.kev {
			kev[id] = true
		}
		if c.epssKnown && (!known || c.epss > epss) {
			epss, known = c.epss, true
		}
	}
	if len(bands) == 0 {
		return nil
	}
	ids := make([]string, 0, len(bands))
	for id := range bands {
		ids = append(ids, id)
	}
	slices.SortFunc(ids, func(x, y string) int {
		return cmp.Or(cmp.Compare(bandRank(bands[x]), bandRank(bands[y])), cmp.Compare(x, y))
	})
	refs := &AdvisoryRefs{}
	refs.IDs, refs.More = capList(ids, capAdvisories)
	if b.kevKnown {
		refs.KEV = len(kev)
	}
	if known {
		value, _ := strconv.ParseFloat(strconv.FormatFloat(epss, 'g', 3, 64), 64)
		refs.EPSSMax = &value
	}
	return refs
}

func recordFits(r Record) bool {
	line, err := EncodeRecord(r)
	return err == nil && !schema.DependencyRecordOverCap(line)
}

// fitRecord is the last encode step. Only for a record still over RecordLimit after the list
// caps and the set command cut, one item at a time while the record is over:
//   - a dependency record drops the last entry of ecosystem_detail.vendored_owners into
//     vendored_owners_more; then the last package of the residual[] entry listing the most (the
//     later entry on a tie) into its packages_more; then the last ref of the entry listing the
//     most refs into its more, then of leaves.refs, joint_clears.refs and clears.refs; then folds the last entry
//     other than other into the other entry, as the eight-entry cap does; then the last of
//     usage.mentions, then the last usage location of the last surface in the Used order that
//     still lists one (the surface's count and files keep the total); then the last of
//     action.edits and of fallback.edits into edits_more;
//   - a package record is cut as fitPackage says;
//   - a residual group drops the last of group.packages, then of group.controllers, into their
//     sibling counts.
//
// Every copy stays counted. It reports whether the record now fits.
func fitRecord(r *Record) bool {
	for !recordFits(*r) {
		if !fitStep(r) {
			return false
		}
	}
	return true
}

func fitStep(r *Record) bool {
	switch {
	case r.Kind == KindDependency:
		if fitVendoredOwners(r) {
			return true
		}
		if i := most(r.Residual, func(c ResidualCause) int { return len(c.Packages) }); i >= 0 {
			c := &r.Residual[i]
			c.Packages, c.PackagesMore = slices.Clone(c.Packages[:len(c.Packages)-1]), c.PackagesMore+1
			return true
		}
		if i := most(r.Residual, func(c ResidualCause) int { return len(c.Refs) }); i >= 0 {
			c := &r.Residual[i]
			c.Refs, c.More = trimLast(c.Refs), c.More+1
			return true
		}
		if r.Leaves != nil && len(r.Leaves.Refs) > 0 {
			r.Leaves.Refs, r.Leaves.More = trimLast(r.Leaves.Refs), r.Leaves.More+1
			return true
		}
		if r.JointClears != nil && len(r.JointClears.Refs) > 0 {
			r.JointClears.Refs, r.JointClears.More = trimLast(r.JointClears.Refs), r.JointClears.More+1
			return true
		}
		if r.Clears != nil && len(r.Clears.Refs) > 0 {
			r.Clears.Refs, r.Clears.More = trimLast(r.Clears.Refs), r.Clears.More+1
			return true
		}
		return foldResidual(r) || fitUsage(r) || fitEdits(r)
	case r.Kind == KindPackage:
		return fitPackage(r)
	case r.Kind == KindSet:
		if r.Clears != nil && len(r.Clears.Refs) > 0 {
			r.Clears.Refs, r.Clears.More = trimLast(r.Clears.Refs), r.Clears.More+1
			return true
		}
		if r.Set != nil && len(r.Set.Members) > 0 {
			r.Set.Members, r.Set.MembersMore = trimLast(r.Set.Members), r.Set.MembersMore+1
			if r.Set.Members == nil {
				r.Set.Members = []string{}
			}
			return true
		}
	case r.Kind == KindRuntime && r.Runtime != nil && len(r.Runtime.Impact) > 0:
		r.Runtime.Impact, r.Runtime.ImpactMore = trimLast(r.Runtime.Impact), r.Runtime.ImpactMore+1
		return true
	case r.Kind == KindResidual && r.Group != nil && len(r.Group.Packages) > 0:
		r.Group.Packages, r.Group.PackagesMore = slices.Clone(r.Group.Packages[:len(r.Group.Packages)-1]), r.Group.PackagesMore+1
		return true
	case r.Kind == KindResidual && r.Group != nil && len(r.Group.Controllers) > 0:
		r.Group.Controllers, r.Group.ControllersMore = trimLast(r.Group.Controllers), r.Group.ControllersMore+1
		return true
	}
	return false
}

// fitEdits drops the last of action.edits, then of fallback.edits, into edits_more.
func fitEdits(r *Record) bool {
	for _, a := range []*Action{r.Action, r.Fallback} {
		if a != nil && len(a.Edits) > 0 {
			a.Edits, a.EditsMore = trimLast(a.Edits), a.EditsMore+1
			return true
		}
	}
	return false
}

// fitPackage cuts a package record: package.releases as a whole, then clears.refs, then
// ecosystem_detail.locations, then package.controllers, then package.moves, each from the end into
// its sibling count.
func fitPackage(r *Record) bool {
	if p := r.Package; p != nil && p.Releases != nil {
		p.Releases = nil
		return true
	}
	if r.Clears != nil && len(r.Clears.Refs) > 0 {
		r.Clears.Refs, r.Clears.More = trimLast(r.Clears.Refs), r.Clears.More+1
		return true
	}
	if locations, ok := r.EcosystemDetail["locations"].([]string); ok && len(locations) > 0 {
		more, _ := r.EcosystemDetail["locations_more"].(int)
		r.EcosystemDetail["locations"] = slices.Clone(locations[:len(locations)-1])
		r.EcosystemDetail["locations_more"] = more + 1
		return true
	}
	if p := r.Package; p != nil && len(p.Controllers) > 0 {
		p.Controllers, p.ControllersMore = trimLast(p.Controllers), p.ControllersMore+1
		if p.Controllers == nil {
			p.Controllers = []string{}
		}
		return true
	}
	if p := r.Package; p != nil && len(p.Moves) > 0 {
		p.Moves, p.MovesMore = slices.Clone(p.Moves[:len(p.Moves)-1]), p.MovesMore+1
		return true
	}
	return false
}

// most is the index of the entry with the largest positive count, the later on a tie, or -1.
func most(causes []ResidualCause, count func(ResidualCause) int) int {
	best := -1
	for i, c := range causes {
		if count(c) > 0 && (best < 0 || count(c) >= count(causes[best])) {
			best = i
		}
	}
	return best
}

func trimLast(list []string) []string {
	if len(list) == 1 {
		return nil
	}
	return slices.Clone(list[:len(list)-1])
}

// foldResidual folds the last residual[] entry other than other into the other entry, created
// when there is none: copies summed, worst band kept, route none, listed packages and refs
// counted in its sibling counts. The copies keep their own reasons in leaves.by_reason, as with
// the eight-entry cap.
func foldResidual(r *Record) bool {
	last := -1
	for i, c := range r.Residual {
		if c.Reason != ReasonOther {
			last = i
		}
	}
	if last < 0 {
		return false
	}
	folded := r.Residual[last]
	r.Residual = slices.Delete(slices.Clone(r.Residual), last, last+1)
	other := slices.IndexFunc(r.Residual, func(c ResidualCause) bool { return c.Reason == ReasonOther })
	if other < 0 {
		r.Residual = append(r.Residual, ResidualCause{ID: r.ID + "#" + ReasonOther, Reason: ReasonOther,
			Scope: folded.Scope, WorstBand: folded.WorstBand, Packages: []PackageCount{}, Route: Route{Class: ClassNone, Change: changeNone}})
		other = len(r.Residual) - 1
	}
	o := &r.Residual[other]
	o.Copies += folded.Copies
	o.WorstBand = worse(o.WorstBand, folded.WorstBand)
	if scopeRank(folded.Scope) < scopeRank(o.Scope) {
		o.Scope = folded.Scope
	}
	o.PackagesMore += len(folded.Packages) + folded.PackagesMore
	o.More += len(folded.Refs) + folded.More
	o.Route = Route{Class: ClassNone, Change: changeNone}
	return true
}

// fitUsage drops the last usage mention, else the last location of the last surface in the
// Used order that lists one; count and files keep the totals.
func fitUsage(r *Record) bool {
	u := r.Usage
	if u == nil {
		return false
	}
	if len(u.Mentions) > 0 {
		u.Mentions = trimLast(u.Mentions)
		return true
	}
	order := []string{"code", "scripts", "ci", "config", "markup", "other"}
	for i := len(order) - 1; i >= 0; i-- {
		if s, ok := u.Surfaces[order[i]]; ok && len(s.Where) > 0 {
			s.Where = trimLast(s.Where)
			u.Surfaces[order[i]] = s
			return true
		}
	}
	return false
}
