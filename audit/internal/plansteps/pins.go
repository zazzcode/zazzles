package plansteps

import (
	"cmp"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// pinTexts says why a pinned package has no release that is known to fix all of it.
var pinTexts = map[string]string{
	remediationplan.PinFixTooYoung:     "a release that fixes more is younger than the minimum age",
	remediationplan.PinNoFixFound:      "no release with a fix was found",
	remediationplan.PinFixIncomplete:   "the release is not known to fix every advisory",
	remediationplan.PinFixNotConfirmed: "the fix is not confirmed",
}

// sameVersion compares two versions of one package.
func (s Source) sameVersion(a, b string) bool {
	return a == b || s.SameVersion != nil && s.SameVersion(a, b)
}

// withoutOrder says whether the project has releases for single pins and no order for them.
func (b *shown) withoutOrder() bool {
	return b.plan.NoPlan != nil && b.plan.NoPlan.Reason == remediationplan.NoPlanPinsWithoutOrder
}

// pins has equal versions of a package once, in the first spelling, as the findings have one package for them.
func (b *shown) pins() []remediationplan.Pin {
	out := []remediationplan.Pin{}
	if !b.withoutOrder() {
		return out
	}
	for _, g := range b.Candidates.Groups {
		pin := remediationplan.Pin{Package: model.CleanTextUnbounded(g.Package), Today: model.CleanTextUnbounded(g.Current), Fixed: model.CleanTextUnbounded(g.Target)}
		if !slices.ContainsFunc(out, func(o remediationplan.Pin) bool {
			return o.Package == pin.Package && b.sameVersion(o.Today, pin.Today) && b.sameVersion(o.Fixed, pin.Fixed)
		}) {
			out = append(out, pin)
		}
	}
	return out
}

// pinsOpen are the affected packages that have no entry in pins, so that each one is named once.
func (b *shown) pinsOpen() []remediationplan.PinOpen {
	if !b.withoutOrder() {
		return nil
	}
	pins := b.pins()
	var out []remediationplan.PinOpen
	for _, p := range b.Packages {
		if !slices.ContainsFunc(pins, func(pin remediationplan.Pin) bool {
			return pin.Package == model.CleanTextUnbounded(p.Name) && b.sameVersion(pin.Today, model.CleanTextUnbounded(p.Version))
		}) {
			out = append(out, b.pinOpen(p))
		}
	}
	return out
}

// pinOpen says what is known of an affected package without a release that is known to fix all of it.
func (b *shown) pinOpen(p FoundPackage) remediationplan.PinOpen {
	o := remediationplan.PinOpen{Package: model.CleanTextUnbounded(p.Name), Today: model.CleanTextUnbounded(p.Version), Advisories: []remediationplan.Advisory{}}
	fix := FoundFix{}
	if p.Fix != nil {
		fix = *p.Fix
	}
	if o.Release = known(model.CleanTextUnbounded(fix.Target)); o.Release == nil {
		o.Advisories = withAdvisories(o.Advisories, &p)
	} else {
		o.Advisories = append(o.Advisories, fix.Open...)
	}
	o.Reason.Code = remediationplan.PinFixNotConfirmed
	switch {
	case fix.TooYoung:
		o.Reason.Code = remediationplan.PinFixTooYoung
	case o.Release == nil:
		o.Reason.Code = remediationplan.PinNoFixFound
	case len(fix.Open) > 0:
		o.Reason.Code = remediationplan.PinFixIncomplete
	}
	o.Reason.Text = pinTexts[o.Reason.Code]
	return o
}

// pinNeeds has one entry for each package, version and release that Audit asked about. The answers for
// several input files are put together: every move and every reason once, in an order that does not depend
// on the files.
func (b *shown) pinNeeds() []remediationplan.PinNeeds {
	if !b.withoutOrder() {
		return nil
	}
	var out []remediationplan.PinNeeds
	for _, n := range b.RequiresMoves {
		entry := remediationplan.PinNeeds{Package: model.CleanTextUnbounded(n.Package), Today: model.CleanTextUnbounded(n.Version),
			Release: model.CleanTextUnbounded(n.Target), Moves: []remediationplan.PinMove{}, Open: []remediationplan.Note{}}
		at := slices.IndexFunc(out, func(o remediationplan.PinNeeds) bool {
			return o.Package == entry.Package && b.sameVersion(o.Today, entry.Today) && b.sameVersion(o.Release, entry.Release)
		})
		if at < 0 {
			out, at = append(out, entry), len(out)
		}
		into := &out[at]
		if why := needsNote(n.Reason); why != nil && !slices.Contains(into.Open, *why) {
			into.Open = append(into.Open, *why)
		}
		for _, m := range n.Moves {
			move := remediationplan.PinMove{Package: model.CleanTextUnbounded(m.Package), Today: known(model.CleanTextUnbounded(m.Pinned)),
				Range: model.CleanTextUnbounded(m.Range), Open: needsNote(m.Reason)}
			if !slices.ContainsFunc(into.Moves, func(o remediationplan.PinMove) bool { return sameMove(o, move) }) {
				into.Moves = append(into.Moves, move)
			}
		}
	}
	for _, n := range out {
		slices.SortFunc(n.Moves, func(a, b remediationplan.PinMove) int { return slices.Compare(moveKey(a), moveKey(b)) })
		slices.SortFunc(n.Open, func(a, b remediationplan.Note) int { return cmp.Compare(a.Code, b.Code) })
	}
	return out
}

func sameMove(a, b remediationplan.PinMove) bool {
	return a.Package == b.Package && a.Range == b.Range && equal(a.Today, b.Today) && equal(a.Open, b.Open)
}

// moveKey puts a move that is decided before the same one that is not.
func moveKey(m remediationplan.PinMove) []string {
	today, open := "", ""
	if m.Today != nil {
		today = *m.Today
	}
	if m.Open != nil {
		open = m.Open.Code
	}
	return []string{m.Package, m.Range, today, open}
}

// equal compares two values that can both be missing.
func equal[T comparable](a, b *T) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// needsNote gives nil where the answer has no reason, because it is whole.
func needsNote(reason string) *remediationplan.Note {
	if reason == "" {
		return nil
	}
	return &remediationplan.Note{Code: model.CleanTextUnbounded(reason), Text: model.NeedsReasonText(reason)}
}

// movesKnown says whether it is known for every release that is named for a pin what must move with it.
func (b *shown) movesKnown() bool {
	needs := b.pinNeeds()
	whole := func(name, today, release string) bool {
		return slices.ContainsFunc(needs, func(n remediationplan.PinNeeds) bool {
			return n.Package == name && b.sameVersion(n.Today, today) && b.sameVersion(n.Release, release) && len(n.Open) == 0 &&
				!slices.ContainsFunc(n.Moves, func(m remediationplan.PinMove) bool { return m.Open != nil })
		})
	}
	return len(needs) > 0 &&
		!slices.ContainsFunc(b.pins(), func(p remediationplan.Pin) bool { return !whole(p.Package, p.Today, p.Fixed) }) &&
		!slices.ContainsFunc(b.pinsOpen(), func(o remediationplan.PinOpen) bool {
			return o.Release != nil && !whole(o.Package, o.Today, *o.Release)
		})
}
