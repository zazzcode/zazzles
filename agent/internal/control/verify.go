package control

import (
	"encoding/json"
	"errors"
	"maps"
	"slices"
)

func (s *State) verify(a Action) error {
	p := a.Proof
	if p == nil || !commit(p.Commit) || !commit(p.Tree) || !hash(p.Comparison) || !slices.Equal(a.IDs, p.Cleared) || len(p.Behavior) != len(a.IDs) {
		return errors.New("incomplete comparison or behavior evidence")
	}
	var receipt struct {
		Qualified bool
		Cleared   []string
	}
	if sum(p.Receipt) != p.Comparison || json.Unmarshal(p.Receipt, &receipt) != nil || !receipt.Qualified || !slices.Equal(receipt.Cleared, p.Cleared) {
		return errors.New("missing or inconsistent verification receipt")
	}
	for _, id := range a.IDs {
		w := s.Items[id]
		if w == nil || w.Plan == nil {
			return errors.New("missing original plan")
		}
		if err := p.Behavior[id].validate(w.Plan.Checks, s.Genesis.Base, p.Commit); err != nil {
			return err
		}
	}
	return nil
}
func (s *State) finish(a Action) error {
	if !slices.Equal(a.IDs, slices.Sorted(maps.Keys(s.Items))) {
		return errors.New("combined proof must cover every original finding")
	}
	for _, w := range s.Items {
		if w.Next != "verified" {
			return errors.New("pending work")
		}
	}
	if err := s.verify(a); err != nil {
		return err
	}
	s.Final, s.Complete = a.Proof, true
	return nil
}
