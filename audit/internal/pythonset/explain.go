package pythonset

import (
	"maps"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// explain writes the set. Each change says what the version that comes first for the package does not
// meet. A change without such a reason is taken back.
func (s *search) explain(out *model.PinSet) *unknown {
	reasons := map[string][]model.PinBlock{}
	for again := true; again; {
		again = false
		for _, name := range slices.Sorted(maps.Keys(s.chosen)) {
			_, pinned := s.pins[name]
			if !pinned || s.chosen[name] == s.first(name)[0] {
				continue
			}
			blocks, err := s.against(name, s.first(name)[0])
			if err != nil {
				return err
			}
			if again = len(blocks) == 0; again {
				break
			}
			reasons[name] = blocks
		}
	}
	for _, why := range []string{model.PinFix, model.PinNeeded} {
		for _, name := range slices.Sorted(maps.Keys(s.chosen)) {
			pin, pinned := s.pins[name]
			to := s.chosen[name]
			if !pinned || to == pin.Version || (pin.Fix != "") != (why == model.PinFix) {
				continue
			}
			change := model.PinChange{Package: name, From: pin.Version, To: to, Why: why}
			if to != s.first(name)[0] {
				change.By = reasons[name]
			}
			out.Changes = append(out.Changes, change)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(s.chosen)) {
		version := s.chosen[name]
		if s.moves(name, version) {
			continue
		}
		release := s.facts.Release(name, version)
		reason := release.Reason
		if reason == "" && !s.serves(release) {
			reason = model.PinNoWheelForPython
		}
		if reason != "" {
			out.NotChecked = append(out.NotChecked, model.PinNotChecked{Package: name, Version: version, Reason: reason})
		}
	}
	return nil
}

// against puts a version in the place of the chosen one and lists what then does not hold. When
// everything holds, the version stays.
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
	had := s.chosen[name]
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
	if len(blocks) > 0 {
		s.chosen[name] = had
	}
	return about(name, blocks), nil
}
