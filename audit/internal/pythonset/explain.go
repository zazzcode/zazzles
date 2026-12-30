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
		for _, name := range slices.Sorted(maps.Keys(s.chosen)) {
			pin, to := s.pins[name], s.chosen[name]
			if !s.moves(name, to) || (pin.Fix != "") != (why == model.PinFix) {
				continue
			}
			change := model.PinChange{Package: name, From: pin.Version, To: to, Why: why, Clear: true, At: pin.At}
			if to == pin.Fix {
				_, change.Reason = s.facts.Affected(name, to)
				change.Clear = change.Reason == ""
			}
			if first := s.first(name)[0]; to != first {
				change.By, _ = s.against(name, first)
			}
			out.Changes = append(out.Changes, change)
		}
	}
}

// notChecked lists the releases that stay or come new without Audit knowing all of them, and the lines
// whose package was not looked up.
func (s *search) notChecked() []model.PinNotChecked {
	out := []model.PinNotChecked{}
	for _, name := range slices.Sorted(maps.Keys(s.chosen)) {
		version := s.chosen[name]
		if s.moves(name, version) {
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
			out = append(out, model.PinNotChecked{Package: name, Version: version, Reason: reason, Source: release.Source})
		}
	}
	for _, line := range s.Lines {
		_, pinned := s.pins[line.Name]
		if _, known := s.chosen[line.Name]; !known && !pinned && !line.Constraint {
			out = append(out, model.PinNotChecked{Package: line.Name, File: line.File, Line: line.Number, Reason: model.MoveNoExactVersion})
		}
	}
	return out
}

// against puts a version in the place of the chosen one for a moment and lists what then does not hold.
func (s *search) against(name, version string) ([]model.PinBlock, *unknown) {
	demands, err := s.demands()
	if err != nil {
		return nil, err
	}
	var blocks []model.PinBlock
	for _, d := range demands {
		if d.name == name && !slices.Contains(d.sources, name) && !s.accepts(d, version) && !slices.Contains(blocks, d.block) {
			blocks = append(blocks, d.block)
		}
	}
	if len(blocks) > 0 {
		return about(name, blocks), nil
	}
	problem, err := s.problem(name, version)
	if err != nil {
		return nil, err
	}
	if problem != nil {
		return []model.PinBlock{*problem}, nil
	}
	defer func(had string) { s.chosen[name] = had }(s.chosen[name])
	s.chosen[name] = version
	broken, err := s.broken()
	if err != nil {
		return nil, err
	}
	if demands, err = s.demands(); err != nil {
		return nil, err
	}
	for _, d := range demands {
		// A package that is not in the set was tried and has no release that fits.
		if _, chosen := s.chosen[d.name]; !chosen && !d.weak && !slices.Contains(s.Elsewhere, d.name) {
			broken = append(broken, d)
		}
	}
	for _, d := range broken {
		if !slices.Contains(blocks, d.block) {
			blocks = append(blocks, d.block)
		}
	}
	return about(name, blocks), nil
}
