package review

import (
	"errors"
	"fmt"
	"slices"
)

// attemptView is one attempt of an item. A verifier's disagreement turns a
// passed attempt into a failed one.
type attemptView struct {
	ID       int
	Items    []string
	Approach string
	Detail   *attemptDetail
	Result   string // open, passed, failed
	Disputed bool
}

type outcomeView struct {
	Seq    int
	Status string
	Entry  entry
	Rec    *outcome
	By     by
}

type itemState struct {
	ID        string
	Findings  []string
	Keys      map[string]bool
	Scans     map[string]string // findings digest of each finding ID
	Last      entry
	Attempts  []*attemptView
	Failed    int // failed attempts since the last grant
	Granted   int // owner's answers that gave new attempts
	Unknown   bool
	Outcome   *outcomeView
	Verified  *line
	Answer    *line
	Notes     []line
	Different []line
}

// state is the replay of a log. Lines are applied in sequence order only, so
// the writers' clocks never matter.
type state struct {
	started  line
	items    map[string]*itemState
	order    []string
	byFind   map[string]string
	reported int // sequence of the last reported line
	answers  []line
}

func (s *state) remaining(it *itemState) int {
	if it.Unknown && it.Granted == 0 {
		return 0
	}
	return max(0, limit-it.Failed)
}

func (it *itemState) open() *attemptView {
	for _, a := range it.Attempts {
		if a.Result == "open" {
			return a
		}
	}
	return nil
}

func replay(lines []line) (*state, error) {
	s := &state{items: map[string]*itemState{}, byFind: map[string]string{}}
	for _, l := range lines {
		if err := s.apply(l); err != nil {
			return nil, fmt.Errorf("damaged log: line %d: %v", l.Seq, err)
		}
	}
	return s, nil
}

// item returns the state of an entry's item, creating it when the entry
// names the next new item number.
func (s *state) item(e entry, create bool) (*itemState, error) {
	if it, ok := s.items[e.Item]; ok {
		if owner, bound := s.byFind[e.FindingID]; bound && owner != e.Item {
			return nil, errors.New("finding belongs to another item")
		}
		return it, nil
	}
	if !create || e.Item != fmt.Sprintf("item-%d", len(s.order)+1) {
		return nil, errors.New("unknown item")
	}
	if _, bound := s.byFind[e.FindingID]; bound {
		return nil, errors.New("finding already belongs to an item")
	}
	it := &itemState{ID: e.Item, Keys: map[string]bool{}, Scans: map[string]string{}, Unknown: s.started.Reason == "previous_log_lost"}
	s.items[e.Item] = it
	s.order = append(s.order, e.Item)
	return it, nil
}

func (s *state) apply(l line) error {
	if l.Event == eventStarted {
		s.started = l
		return nil
	}
	if l.Event == eventReported {
		s.reported = l.Seq
		return nil
	}
	var touched []*itemState
	for _, e := range l.Items {
		create := l.Event != eventAttemptFinished && l.Event != eventVerified && (l.Event != eventMatched || l.Match.Different)
		it, err := s.item(e, create)
		if err != nil {
			return err
		}
		if !slices.Contains(it.Findings, e.FindingID) {
			it.Findings = append(it.Findings, e.FindingID)
		}
		s.byFind[e.FindingID] = it.ID
		it.Scans[e.FindingID] = e.FindingsSHA256
		for _, k := range keys(e) {
			it.Keys[k] = true
		}
		it.Last = e
		touched = append(touched, it)
	}
	switch l.Event {
	case eventMatched:
		if l.Match.Different {
			touched[0].Different = append(touched[0].Different, l)
		}
	case eventAttemptStarted:
		a := &attemptView{ID: l.Seq, Approach: l.Attempt.Approach, Result: "open"}
		for _, it := range touched {
			if it.open() != nil {
				return errors.New("an attempt starts while another is open")
			}
			a.Items = append(a.Items, it.ID)
		}
		for _, it := range touched {
			own := *a
			it.Attempts = append(it.Attempts, &own)
		}
	case eventAttemptFinished:
		for _, it := range touched {
			a := it.open()
			if a == nil || a.ID != l.AttemptID || len(a.Items) != len(touched) {
				return errors.New("finish does not match the open attempt")
			}
			a.Result, a.Detail = l.Result, l.Attempt
			if l.Result == "failed" {
				it.Failed++
			}
		}
	case eventOutcome:
		for n, it := range touched {
			it.Outcome = &outcomeView{Seq: l.Seq, Status: l.Items[n].Status, Entry: l.Items[n], Rec: l.Outcome, By: *l.By}
		}
	case eventNote:
		for _, it := range touched {
			it.Notes = append(it.Notes, l)
		}
	case eventVerified:
		for _, it := range touched {
			if err := it.verify(l); err != nil {
				return err
			}
		}
	case eventAnswer:
		for _, it := range touched {
			it.Answer = &l
			if l.Answer.Decision != "leave" {
				it.Failed, it.Granted = 0, it.Granted+1
			}
		}
		s.answers = append(s.answers, l)
	}
	return nil
}

// verify applies a verifier's result to the latest outcome. Disagreeing with
// repaired fails the last passed attempt; with no_change it adds a failed one.
func (it *itemState) verify(l line) error {
	o := it.Outcome
	if o == nil || o.Seq != l.Verified.OutcomeSeq || o.Rec.Outcome != "repaired" && o.Rec.Outcome != "no_change" {
		return errors.New("a verification checks the item's latest repaired or no_change outcome")
	}
	it.Verified = &l
	if *l.Verified.Agrees {
		return nil
	}
	it.Failed++
	if o.Rec.Outcome == "repaired" {
		for i := len(it.Attempts) - 1; i >= 0; i-- {
			if a := it.Attempts[i]; a.Result == "passed" {
				a.Result, a.Disputed = "failed", true
				break
			}
		}
	}
	return nil
}

// latestVerified reports whether a verifier accepted the latest outcome.
func (it *itemState) latestVerified() (accepted, disputed bool) {
	if it.Outcome == nil || it.Verified == nil || it.Verified.Verified.OutcomeSeq != it.Outcome.Seq {
		return false, false
	}
	return *it.Verified.Verified.Agrees, !*it.Verified.Verified.Agrees
}
