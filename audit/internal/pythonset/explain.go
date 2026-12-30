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
			// Lines of several files can change in the same way without being one choice.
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
	demands, err := s.demands()
	if err != nil {
		return nil, err
	}
	var blocks []model.PinBlock
	for _, d := range demands {
		if d.on == c && !slices.Contains(d.sources, c) && !s.accepts(d, version) && !slices.Contains(blocks, d.block) {
			blocks = append(blocks, d.block)
		}
	}
	if len(blocks) > 0 {
		return about(c.name, blocks), nil
	}
	problem, err := s.problem(c, version)
	if err != nil {
		return nil, err
	}
	if problem != nil {
		return []model.PinBlock{*problem}, nil
	}
	defer func(had string) { s.chosen[c] = had }(s.chosen[c])
	s.chosen[c] = version
	broken, err := s.broken()
	if err != nil {
		return nil, err
	}
	if demands, err = s.demands(); err != nil {
		return nil, err
	}
	for _, d := range demands {
		// A package that is not in the set was tried and has no release that fits.
		if _, chosen := s.chosen[d.on]; !chosen && !d.weak && !s.fromAddress(d.file, d.on.name) {
			broken = append(broken, d)
		}
	}
	for _, d := range broken {
		if !slices.Contains(blocks, d.block) {
			blocks = append(blocks, d.block)
		}
	}
	return about(c.name, blocks), nil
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
