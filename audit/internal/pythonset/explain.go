package pythonset

import (
	"maps"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// explain writes the changes, those with a fix first. A pin that does not have the version that comes
// first for it says what that version does not meet, as far as the facts say it.
func (s *search) explain(out *model.PinSet) {
	for _, why := range []string{model.PinFix, model.PinNeeded} {
		for _, c := range slices.SortedFunc(maps.Keys(s.chosen), choice.compare) {
			pin, to := s.pins[c], s.chosen[c]
			if !c.moves(to) || (pin.Fix != "") != (why == model.PinFix) {
				continue
			}
			change := model.PinChange{Package: c.name, From: c.version, To: to, Why: why, Clear: true, At: pin.At}
			if to == pin.Fix {
				_, change.Reason = s.facts.Affected(c.name, to)
				change.Clear = change.Reason == ""
			}
			if first := s.first(c)[0]; to != first {
				change.By, _ = s.against(c, first)
			}
			// Files without a common line can change in the same way.
			if k := slices.IndexFunc(out.Changes, func(o model.PinChange) bool {
				return o.Package == change.Package && o.From == change.From && o.To == change.To
			}); k >= 0 {
				same := &out.Changes[k]
				same.At, same.By = joined(same.At, change.At), joined(same.By, change.By)
				continue
			}
			out.Changes = append(out.Changes, change)
		}
	}
}

// leaveOut writes the fixes that are not in the set. With several files it says which lines keep the version, also
// for a version with an advisory that only other files change.
func (s *search) leaveOut(out *model.PinSet, fixes []choice, left map[choice]model.PinLeftOut) {
	add := func(c choice, one model.PinLeftOut) {
		if len(s.files) > 1 {
			one.At = slices.Clone(s.pins[c].At)
		}
		if k := slices.IndexFunc(out.LeftOut, func(o model.PinLeftOut) bool {
			return o.Package == one.Package && o.From == one.From && o.To == one.To && o.Reason == one.Reason && slices.Equal(o.By, one.By)
		}); k >= 0 {
			out.LeftOut[k].At = joined(out.LeftOut[k].At, one.At)
			return
		}
		out.LeftOut = append(out.LeftOut, one)
	}
	for _, c := range fixes { // A step that did not end leaves open whether the fix fits. A later set can have it.
		if !s.moved(c) {
			add(c, left[c])
		}
	}
	for _, c := range slices.SortedFunc(maps.Keys(s.pins), choice.compare) {
		elsewhere := func(o model.PinChange) bool {
			return o.Package == c.name && model.PythonVersionKey(o.From) == model.PythonVersionKey(c.version)
		}
		if s.pins[c].Fix == "" && s.pins[c].Affected && !s.moved(c) && slices.ContainsFunc(out.Changes, elsewhere) {
			add(c, model.PinLeftOut{Package: c.name, From: c.version, By: []model.PinBlock{}})
		}
	}
	if len(s.files) > 1 {
		for _, c := range out.Changes {
			slices.SortFunc(c.At, model.PinLine.Compare)
		}
		for _, l := range out.LeftOut {
			slices.SortFunc(l.At, model.PinLine.Compare)
		}
	}
}

// notChecked lists the releases that stay or come new without Audit knowing all of them, and the lines
// whose package was not looked up.
func (s *search) notChecked() []model.PinNotChecked {
	out := []model.PinNotChecked{}
	for _, c := range slices.SortedFunc(maps.Keys(s.chosen), choice.compare) {
		name, version := c.name, s.chosen[c]
		if c.moves(version) {
			continue
		}
		release := s.facts.Release(name, version)
		reason := release.Reason
		switch {
		case reason != "" || s.serves(release):
		case len(release.Wheels) == 0:
			reason = model.PinSourceNeeds
		default:
			reason = model.PinNoWheelForPython
		}
		if reason != "" {
			out = joined(out, []model.PinNotChecked{{Package: name, Version: version, Reason: reason, Source: release.Source}})
		}
	}
	for i, f := range s.files {
		if _, counts := s.counts(i); !counts && !slices.ContainsFunc(f.Pins, func(pin Pin) bool { return pin.Fix != "" }) {
			continue
		}
		for _, line := range f.Lines {
			c := s.of(i, line.Name)
			if _, known := s.chosen[c]; !known && !c.pinned() && !line.Constraint {
				out = joined(out, []model.PinNotChecked{{Package: line.Name, File: line.File, Line: line.Number, Reason: model.MoveNoExactVersion}})
			}
		}
		out = joined(out, f.NotChecked)
	}
	return out
}

// against puts a version in the place of the chosen one for a moment and lists what then does not hold.
func (s *search) against(c choice, version string) ([]model.PinBlock, *unknown) {
	blocks := func(demands []demand) (out []model.PinBlock) {
		for _, d := range demands {
			out = joined(out, []model.PinBlock{*d.block})
		}
		return about(c.name, out)
	}
	refused, err := s.demands(c, func(d demand) bool { return d.on == c && !slices.Contains(d.sources, c) && !s.accepts(d, version) })
	if err != nil || len(refused) > 0 {
		return blocks(refused), err
	}
	problem, err := s.problem(c, version)
	if err != nil {
		return nil, err
	}
	if problem != nil {
		return []model.PinBlock{*problem}, nil
	}
	defer s.set(c, s.chosen[c])
	s.set(c, version)
	broken, err := s.broken(c)
	if err != nil {
		return nil, err
	}
	// A package that is not in the set was tried and has no release that fits.
	without, err := s.demands(c, func(d demand) bool {
		_, chosen := s.chosen[d.on]
		return !chosen && !d.weak && !s.fromAddress(d.file, d.on.name)
	})
	return blocks(append(broken, without...)), err
}

// joined adds what is not there yet.
func joined[T comparable](all, more []T) []T {
	for _, one := range more {
		if !slices.Contains(all, one) {
			all = append(all, one)
		}
	}
	return all
}
