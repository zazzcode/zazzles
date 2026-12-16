package review

import (
	"errors"
	"fmt"
)

func record(s *store, st *state, file string) (any, error) {
	var req struct {
		items
		Application string   `json:"application"`
		Outcome     *outcome `json:"outcome"`
		Note        *note    `json:"note"`
		Verified    *verdict `json:"verified"`
		By          *by      `json:"by"`
	}
	if err := readRequest(file, &req); err != nil {
		return nil, err
	}
	n := 0
	for _, set := range []bool{req.Outcome != nil, req.Note != nil, req.Verified != nil} {
		if set {
			n++
		}
	}
	if n != 1 {
		return nil, errors.New("record takes exactly one of outcome, note or verified")
	}
	ps, err := packetItems(req.items)
	if err != nil {
		return nil, err
	}
	ts, err := targets(st, ps, req.Verified == nil)
	if err != nil {
		return nil, err
	}
	app, err := openApplication(req.Application)
	if err != nil {
		return nil, err
	}
	defer app.close()
	l := line{Items: entries(st, ts, app), By: req.By}
	switch {
	case req.Outcome != nil:
		if err := req.Outcome.valid(); err != nil {
			return nil, err
		}
		for _, t := range ts {
			if err := st.mayRecord(t, req.Outcome.Outcome); err != nil {
				return nil, err
			}
		}
		l.Event, l.Outcome = eventOutcome, req.Outcome
	case req.Note != nil:
		l.Event, l.Note = eventNote, req.Note
	default:
		v, err := verification(ts, req.Verified, req.By)
		if err != nil {
			return nil, err
		}
		l.Event, l.Verified = eventVerified, v
	}
	if err := commit(s, st, l); err != nil {
		return nil, err
	}
	var out []map[string]any
	for _, e := range l.Items {
		it := itemOf(st, e)
		out = append(out, map[string]any{"work_id": e.WorkID, "item": e.Item, "failed": it.Failed, "attempts_left": st.remaining(it)})
	}
	return map[string]any{"recorded": len(s.lines), "items": out}, nil
}

// verification checks a verifier's request against the outcome that stands.
// A verifier with the engineer's name is refused; without both names the
// report says that they cannot be told apart.
func verification(ts []target, v *verdict, b *by) (*verdict, error) {
	if v.OutcomeSeq != 0 {
		return nil, errors.New("outcome_seq is set by the log")
	}
	seq := 0
	for _, t := range ts {
		o := t.it.live()
		if o == nil || seq != 0 && o.Seq != seq {
			return nil, fmt.Errorf("%s: a verification names items whose outcome stands and is shared", t.p.WorkID)
		}
		if b != nil && b.Name != "" && b.Name == o.By.Name {
			return nil, fmt.Errorf("%s: the verifier %q recorded this outcome as the engineer; another verifier checks it", t.p.WorkID, b.Name)
		}
		seq = o.Seq
	}
	out := *v
	out.OutcomeSeq = seq
	return &out, nil
}

// mayRecord applies the rules of an outcome to one item. An open attempt
// must end first; repaired needs a passed attempt; after the third failure
// only the owner's answer reopens repaired and no_change.
func (st *state) mayRecord(t target, outcome string) error {
	it := t.it
	if it != nil && it.open() != nil {
		return fmt.Errorf("%s: finish the open attempt first", t.p.WorkID)
	}
	switch outcome {
	case "repaired", "no_change":
		if it == nil && st.lost() && !st.logAllows() || it != nil && st.remaining(it) == 0 {
			return fmt.Errorf("%s: no attempts are left or earlier attempts are unknown; record attempts_used or needs_owner, and the owner decides", t.p.WorkID)
		}
		if outcome == "repaired" && (it == nil || len(it.Attempts) == 0 || it.Attempts[len(it.Attempts)-1].Result != "passed") {
			return fmt.Errorf("%s: repaired needs a passed attempt that was started with start", t.p.WorkID)
		}
	case "attempts_used":
		if it == nil || it.Failed < limit {
			return fmt.Errorf("%s: attempts_used needs three failed attempts", t.p.WorkID)
		}
	}
	return nil
}

func answerCmd(s *store, st *state, file string) (any, error) {
	var req struct {
		items
		Scope     string `json:"scope"`
		Decision  string `json:"decision"`
		Words     string `json:"words"`
		EnteredBy string `json:"entered_by"`
		By        *by    `json:"by"`
	}
	if err := readRequest(file, &req); err != nil {
		return nil, err
	}
	ans := &answer{Decision: req.Decision, Words: req.Words, EnteredBy: req.EnteredBy}
	if req.Scope != "" {
		if req.Packet != "" || req.WorkIDs != nil || req.Scope != "log" || !st.lost() || st.logAnswer != nil {
			return nil, errors.New("scope log answers the lost-log question once, for every item, without a packet")
		}
		if err := commit(s, st, line{Event: eventAnswer, Scope: "log", Answer: ans, By: req.By}); err != nil {
			return nil, err
		}
		return map[string]any{"recorded": len(s.lines), "scope": "log"}, nil
	}
	ps, err := packetItems(req.items)
	if err != nil {
		return nil, err
	}
	ts, err := targets(st, ps, true)
	if err != nil {
		return nil, err
	}
	for _, t := range ts {
		if t.it != nil && t.it.open() != nil {
			return nil, fmt.Errorf("%s: finish the open attempt first", t.p.WorkID)
		}
		if req.Decision != "leave" && !st.waitsForOwner(t.it) {
			return nil, fmt.Errorf("%s: change and more_attempts are accepted only while the item waits for the owner", t.p.WorkID)
		}
	}
	l := line{Event: eventAnswer, Items: entries(st, ts, nil), By: req.By, Answer: ans}
	if err := commit(s, st, l); err != nil {
		return nil, err
	}
	var out []map[string]any
	for _, e := range l.Items {
		out = append(out, map[string]any{"work_id": e.WorkID, "item": e.Item, "attempts_left": st.remaining(itemOf(st, e))})
	}
	return map[string]any{"recorded": len(s.lines), "items": out}, nil
}
