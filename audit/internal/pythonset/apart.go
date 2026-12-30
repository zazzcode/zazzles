package pythonset

import (
	"cmp"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// FindApart searches for files that nobody installs together. Each problem has the pins of one of them, with
// what it includes, and gets a set of its own. A version that several of them state for a package gets one new
// version for all, because its advisories count once for the project. So each round starts from the changes of
// the one before, until none is new. A change only goes to a later release, so the rounds end. A fix that one of
// the sets cannot take is taken by none. A problem without a fix and without a change of another set is not
// searched, and nothing in it changes.
func FindApart(problems []Problem, facts Facts, share Limits) model.PinSet {
	out := model.PinSet{Changes: []model.PinChange{}, LeftOut: []model.PinLeftOut{}, NotChecked: []model.PinNotChecked{}}
	var missing model.PinSet
	for more := true; more; {
		var changes []model.PinChange
		left := len(out.LeftOut)
		more, out.NotChecked = false, []model.PinNotChecked{}
		for _, p := range problems {
			next, moved := p.with(out)
			if !moved && !slices.ContainsFunc(next.Pins, func(pin Pin) bool { return pin.Fix != "" }) {
				continue
			}
			set := Find(next, facts, share)
			if missing.Reason == "" && set.Status == model.PinSetNotKnown {
				missing = set
			}
			if set.Status != model.PinSetFound && len(set.LeftOut) == 0 {
				// The versions that the other sets give do not fit here.
				return model.PinSet{Status: model.PinSetNotKnown, Reason: cmp.Or(missing.Reason, model.PinFilesDisagree), Package: missing.Package, Release: missing.Release,
					Changes: []model.PinChange{}, LeftOut: []model.PinLeftOut{}, NotChecked: []model.PinNotChecked{}}
			}
			out.LeftOut = append(out.LeftOut, set.LeftOut...)
			for _, c := range set.Changes {
				c.From = p.pin(c.Package).Version // Not the version that another set gave it.
				changes = append(changes, c)
			}
			for _, n := range set.NotChecked {
				if !slices.Contains(out.NotChecked, n) {
					out.NotChecked = append(out.NotChecked, n)
				}
			}
		}
		if len(out.LeftOut) > left {
			more, out.Changes = true, []model.PinChange{}
			continue
		}
		for _, c := range changes {
			more = take(&out, c) || more
		}
	}
	// Two sets can leave out one fix in the same round.
	seen := map[string]bool{}
	out.LeftOut = slices.DeleteFunc(out.LeftOut, func(l model.PinLeftOut) bool {
		key := l.Package + "@" + l.From
		defer func() { seen[key] = true }()
		return seen[key]
	})
	out.Status = model.PinSetFound
	if len(out.Changes) == 0 {
		out.Status, out.Reason = model.PinSetNone, model.PinNoFixFits
		if missing.Reason != "" {
			out.Status, out.Reason, out.Package, out.Release = missing.Status, missing.Reason, missing.Package, missing.Release
		}
	}
	for i := range out.Changes {
		c := &out.Changes[i]
		c.At = nil
		for _, p := range problems {
			if pin := p.pin(c.Package); pin.Version == c.From {
				for _, at := range pin.At {
					if !slices.Contains(c.At, at) {
						c.At = append(c.At, at)
					}
				}
			}
		}
	}
	slices.SortFunc(out.Changes, func(a, b model.PinChange) int {
		return cmp.Or(cmp.Compare(a.Why, b.Why), cmp.Compare(a.Package, b.Package), cmp.Compare(a.From, b.From)) // "fix" is before "needed"
	})
	return out
}

func (p Problem) pin(name string) Pin {
	if i := slices.IndexFunc(p.Pins, func(pin Pin) bool { return pin.Name == name }); i >= 0 {
		return p.Pins[i]
	}
	return Pin{}
}

// with is the problem after the changes so far, and without the fixes that are left out. moved says that a
// change is one of its pins.
func (p Problem) with(set model.PinSet) (next Problem, moved bool) {
	next = p
	next.Pins = slices.Clone(p.Pins)
	for i, pin := range next.Pins {
		k := slices.IndexFunc(set.Changes, func(c model.PinChange) bool { return c.Package == pin.Name && c.From == pin.Version })
		if k >= 0 {
			next.Pins[i].Version, next.Pins[i].Fix, moved = set.Changes[k].To, "", true
		} else if slices.ContainsFunc(set.LeftOut, func(l model.PinLeftOut) bool { return l.Package == pin.Name && l.From == pin.Version }) {
			next.Pins[i].Fix = ""
		}
	}
	return next, moved
}

// take adds a change to the set, or raises the version of the one that is there. It says whether that is new.
func take(set *model.PinSet, c model.PinChange) bool {
	i := slices.IndexFunc(set.Changes, func(o model.PinChange) bool { return o.Package == c.Package && o.From == c.From })
	if i < 0 {
		set.Changes = append(set.Changes, c)
		return true
	}
	if order, known := model.ComparePythonVersions(c.To, set.Changes[i].To); !known || order <= 0 {
		return false
	}
	c.Why = min(c.Why, set.Changes[i].Why) // A fix stays one.
	set.Changes[i] = c
	return true
}
