package review

import (
	"errors"
	"fmt"

	"github.com/zazzcode/zazzles/agent/internal/codescan"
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
	if req.Outcome != nil {
		if err := req.Outcome.valid(); err != nil {
			return nil, err
		}
		for _, t := range ts {
			if err := st.mayRecord(t, req.Outcome.Outcome); err != nil {
				return nil, err
			}
		}
	}
	if req.Verified == nil {
		if err := req.By.valid("engineer", "verifier"); err != nil {
			return nil, err
		}
		if err := autoDecide(s, st, ts, app, req.By); err != nil {
			return nil, err
		}
	}
	l := line{Items: entries(st, ts, app), By: req.By}
	switch {
	case req.Outcome != nil:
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
	if v.OutcomeSeq < 1 {
		return nil, errors.New("verified needs the outcome_seq that check returned for the outcome you checked")
	}
	for _, t := range ts {
		o := t.it.live()
		if o == nil || o.Seq != v.OutcomeSeq {
			return nil, fmt.Errorf("%s: outcome %d no longer stands; run check and verify the outcome that stands", t.p.WorkID, v.OutcomeSeq)
		}
		if t.it.Verified != nil {
			return nil, fmt.Errorf("%s: outcome %d is already accepted", t.p.WorkID, v.OutcomeSeq)
		}
		if b != nil && b.Name != "" && b.Name == o.By.Name {
			return nil, fmt.Errorf("%s: the verifier %q recorded this outcome as the engineer; another verifier checks it", t.p.WorkID, b.Name)
		}
	}
	out := *v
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
		if it == nil && st.lost() && !st.logAllows(t.p.FindingsSHA256) || it != nil && st.remaining(it) == 0 {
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
		if req.Packet == "" || req.WorkIDs != nil || req.Scope != "log" || !st.lost() {
			return nil, errors.New("scope log answers the lost-log question for the scan of the named packet, without work IDs, and only in a lost log")
		}
		ps, err := codescan.ReadSavedPacket(req.Packet, nil)
		if err != nil {
			return nil, err
		}
		if len(ps) == 0 {
			return nil, errors.New("the packet of a log-wide answer must hold the results the owner was asked about")
		}
		if err := commit(s, st, line{Event: eventAnswer, Scope: "log", Scan: ps[0].FindingsSHA256, Answer: ans, By: req.By}); err != nil {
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
		if req.Decision != "leave" && !st.waitsForOwner(t.it, t.p.FindingsSHA256) {
			return nil, fmt.Errorf("%s: change and more_attempts are accepted only while the item waits for the owner", t.p.WorkID)
		}
	}
	if err := req.By.valid("owner"); err != nil {
		return nil, err
	}
	if err := autoDecide(s, st, ts, nil, req.By); err != nil {
		return nil, err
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
