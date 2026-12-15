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
		if req.Verified.OutcomeSeq != 0 {
			return nil, errors.New("outcome_seq is set by the log")
		}
		seq := 0
		for _, t := range ts {
			o := t.it.Outcome
			if o == nil || seq != 0 && o.Seq != seq {
				return nil, errors.New("a verification names items that share their latest outcome")
			}
			seq = o.Seq
		}
		v := *req.Verified
		v.OutcomeSeq = seq
		l.Event, l.Verified = eventVerified, &v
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

// mayRecord applies the rules of an outcome to one item. An open attempt
// must end first; repaired needs a passed attempt; after the third failure
// only the owner's answer reopens repaired and no_change (D-8, lead decision 5).
func (st *state) mayRecord(t target, outcome string) error {
	it := t.it
	if it != nil && it.open() != nil {
		return fmt.Errorf("%s: finish the open attempt first", t.p.WorkID)
	}
	switch outcome {
	case "repaired", "no_change":
		if it == nil && st.started.Reason == "previous_log_lost" || it != nil && st.remaining(it) == 0 {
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
		Decision  string `json:"decision"`
		Words     string `json:"words"`
		EnteredBy string `json:"entered_by"`
		By        *by    `json:"by"`
	}
	if err := readRequest(file, &req); err != nil {
		return nil, err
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
	}
	l := line{Event: eventAnswer, Items: entries(st, ts, nil), By: req.By,
		Answer: &answer{Decision: req.Decision, Words: req.Words, EnteredBy: req.EnteredBy}}
	if err := commit(s, st, l); err != nil {
		return nil, err
	}
	var out []map[string]any
	for _, e := range l.Items {
		out = append(out, map[string]any{"work_id": e.WorkID, "item": e.Item, "attempts_left": st.remaining(itemOf(st, e))})
	}
	return map[string]any{"recorded": len(s.lines), "items": out}, nil
}
