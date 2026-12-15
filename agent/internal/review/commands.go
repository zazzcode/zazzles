package review

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/zazzcode/zazzles/agent/internal/codescan"
)

type candidate struct {
	Item        string  `json:"item"`
	Kind        string  `json:"kind"`
	Status      string  `json:"status"`
	Entry       string  `json:"entry"`
	File        *string `json:"file"`
	Failed      int     `json:"failed"`
	Attempts    int     `json:"attempts"`
	LastOutcome *string `json:"last_outcome"`
}

type itemReport struct {
	WorkID        string      `json:"work_id"`
	FindingID     string      `json:"finding_id"`
	Match         string      `json:"match"`
	Item          *string     `json:"item"`
	Candidates    []candidate `json:"candidates,omitempty"`
	Failed        int         `json:"failed"`
	Limit         int         `json:"limit"`
	AttemptsLeft  int         `json:"attempts_left"`
	PriorAttempts string      `json:"prior_attempts"`
	OpenAttempt   *int        `json:"open_attempt"`
	LastOutcome   *string     `json:"last_outcome"`
	Answer        *string     `json:"answer"`
	Next          *string     `json:"next"`
	Reasons       []string    `json:"reasons"`
}

func (st *state) describe(t target, app *application, failing []string) itemReport {
	r := itemReport{WorkID: t.p.WorkID, FindingID: t.p.FindingID, Match: t.match, Limit: limit, PriorAttempts: "recorded", Reasons: []string{}}
	if st.started.Reason == "previous_log_lost" {
		r.PriorAttempts = "unknown"
	}
	switch t.match {
	case matchPossible:
		for _, c := range t.cands {
			r.Candidates = append(r.Candidates, st.candidate(c))
		}
		r.Reasons = append(r.Reasons, "compare the code, then repeat check with continues or with different and a reason")
		return r
	case matchNew:
		r.AttemptsLeft = limit
		next := "work"
		if r.PriorAttempts == "unknown" {
			r.AttemptsLeft, next = 0, "skip"
			r.Reasons = append(r.Reasons, "earlier attempts are unknown because the log was lost; only the owner's answer allows an attempt")
		}
		r.Next = &next
		return r
	}
	it := t.it
	r.Item, r.Failed, r.AttemptsLeft = &it.ID, it.Failed, st.remaining(it)
	if a := it.open(); a != nil {
		r.OpenAttempt = &a.ID
	}
	if it.Outcome != nil {
		r.LastOutcome = &it.Outcome.Rec.Outcome
	}
	if it.Answer != nil {
		r.Answer = &it.Answer.Answer.Decision
	}
	next, reasons := st.next(it, t.p.Status, app, failing)
	r.Next, r.Reasons = &next, reasons
	return r
}

func (st *state) candidate(it *itemState) candidate {
	c := candidate{Item: it.ID, Kind: it.Last.Kind, Status: it.Last.Status, Entry: entryText(it.Last), File: it.Last.Operation.File,
		Failed: it.Failed, Attempts: len(it.Attempts)}
	if it.Outcome != nil {
		c.LastOutcome = &it.Outcome.Rec.Outcome
	}
	return c
}

// next is the table of spec 04, 4.4. An open attempt or an unanswered stop is
// skip; a doubt about a protection is recheck, never skip.
func (st *state) next(it *itemState, status string, app *application, failing []string) (string, []string) {
	if a := it.open(); a != nil {
		return "skip", []string{"attempt " + strconv.Itoa(a.ID) + " is open; the lead ends an abandoned one with finish and failed"}
	}
	answerLater := it.Answer != nil && (it.Outcome == nil || it.Answer.Seq > it.Outcome.Seq)
	if answerLater && it.Answer.Answer.Decision != "leave" {
		if st.remaining(it) > 0 {
			return "work", []string{"the owner's answer asks for a change"}
		}
		return "skip", []string{"the attempts the owner allowed are used; record attempts_used"}
	}
	if !answerLater && it.Outcome == nil {
		if st.remaining(it) > 0 {
			return "work", []string{}
		}
		if it.Unknown && it.Granted == 0 {
			return "skip", []string{"earlier attempts are unknown because the log was lost; only the owner's answer allows an attempt"}
		}
		return "skip", []string{"three failed attempts; record attempts_used"}
	}
	if !answerLater {
		switch it.Outcome.Rec.Outcome {
		case "attempts_used", "needs_owner":
			return "skip", []string{"waiting for the owner's answer"}
		}
	}
	since := it.Outcome
	if answerLater {
		since = &outcomeView{Seq: it.Answer.Seq, Status: it.Answer.Items[0].Status}
		for _, e := range it.Answer.Items {
			if e.Item == it.ID {
				since.Status = e.Status
			}
		}
	}
	reasons := st.recheck(it, since, status, app, failing)
	if len(reasons) > 0 {
		return "recheck", reasons
	}
	if answerLater {
		return "skip", []string{"the owner said to leave it"}
	}
	return "skip", []string{}
}

// recheck lists why a settled item must be proven again.
func (st *state) recheck(it *itemState, since *outcomeView, status string, app *application, failing []string) []string {
	var why []string
	if status == "confirmed_vulnerability" && since.Status != "confirmed_vulnerability" {
		why = append(why, "the status rose to confirmed_vulnerability")
	}
	if _, disputed := it.latestVerified(); disputed {
		why = append(why, "the verifier disagreed with the latest outcome")
	}
	o := it.Outcome
	if o == nil || o.Rec.Evidence == nil {
		return why
	}
	if app == nil {
		return append(why, "no application was given, so the protective lines were not compared")
	}
	for _, l := range o.Rec.Evidence.Lines {
		if !app.contains(l.File, l.Text) {
			why = append(why, "a protective line is no longer in "+l.File)
		}
	}
	if op := o.Entry.Operation; op.File != nil && op.Text != nil && !app.contains(*op.File, *op.Text) {
		why = append(why, "the operation's text is no longer in "+*op.File)
	}
	for _, test := range o.Rec.Evidence.Tests {
		if slices.Contains(failing, test) {
			why = append(why, "the pinning test "+test+" fails")
		}
	}
	return why
}

func check(s *store, st *state, file string) (any, error) {
	var req struct {
		items
		Application  string   `json:"application"`
		FailingTests []string `json:"failing_tests"`
		Continues    string   `json:"continues"`
		Different    bool     `json:"different"`
		Reason       string   `json:"reason"`
		By           *by      `json:"by"`
	}
	if err := readRequest(file, &req); err != nil {
		return nil, err
	}
	ps, err := packetItems(req.items)
	if err != nil {
		return nil, err
	}
	app, err := openApplication(req.Application)
	if err != nil {
		return nil, err
	}
	defer app.close()
	if req.Continues != "" || req.Different || req.Reason != "" {
		if err := decide(s, st, ps, req.Continues, req.Different, req.Reason, req.By, app); err != nil {
			return nil, err
		}
	} else if req.By != nil {
		return nil, errors.New("by belongs to a check that decides a possible match")
	}
	var out []itemReport
	for _, p := range ps {
		m, it, cands := st.resolve(p)
		out = append(out, st.describe(target{p, m, it, cands}, app, req.FailingTests))
	}
	return map[string]any{"items": out}, nil
}

// decide records the agent's comparison of a possible match.
func decide(s *store, st *state, ps []codescan.SavedItem, continues string, different bool, reason string, b *by, app *application) error {
	if len(ps) != 1 || (continues != "") == different {
		return errors.New("a decision names one work ID and either continues or different")
	}
	if err := b.valid("engineer"); err != nil {
		return err
	}
	m, _, cands := st.resolve(ps[0])
	if m != matchPossible {
		return fmt.Errorf("%s is %s, not a possible match", ps[0].WorkID, m)
	}
	l := line{Event: eventMatched, By: b, Match: &match{}}
	if different {
		for _, c := range cands {
			l.Match.Declined = append(l.Match.Declined, c.ID)
		}
		l.Match.Different, l.Match.Reason = true, reason
		l.Items = []entry{entryOf(fmt.Sprintf("item-%d", len(st.order)+1), ps[0], app)}
	} else {
		if !slices.ContainsFunc(cands, func(c *itemState) bool { return c.ID == continues }) {
			return fmt.Errorf("%s is not one of the possible items", continues)
		}
		l.Match.Continues = continues
		l.Items = []entry{entryOf(continues, ps[0], app)}
	}
	return commit(s, st, l)
}

func start(s *store, st *state, file string) (any, error) {
	var req struct {
		items
		Application string   `json:"application"`
		Files       []string `json:"files"`
		Approach    string   `json:"approach"`
		By          *by      `json:"by"`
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
		if err := st.mayStart(t); err != nil {
			return nil, err
		}
	}
	app, err := openApplication(req.Application)
	if err != nil {
		return nil, err
	}
	defer app.close()
	seq := len(s.lines) + 1
	copies, err := copyFiles(app, s.dir, seq, req.Files)
	if err != nil {
		return nil, err
	}
	l := line{Event: eventAttemptStarted, Items: entries(st, ts, app), Attempt: &attemptDetail{Approach: req.Approach}, Copies: copies, By: req.By}
	if err := commit(s, st, l); err != nil {
		return nil, err
	}
	var out []map[string]any
	for _, e := range l.Items {
		it := itemOf(st, e)
		out = append(out, map[string]any{"work_id": e.WorkID, "item": e.Item, "attempt": it.Failed + 1, "limit": limit})
	}
	return map[string]any{"attempt_id": seq, "copies": filepath.Join(s.dir, copiesDir, strconv.Itoa(seq)), "items": out}, nil
}

// mayStart refuses an attempt the limit, an open attempt or the owner forbids.
func (st *state) mayStart(t target) error {
	if t.it == nil {
		if st.started.Reason == "previous_log_lost" {
			return fmt.Errorf("%s: earlier attempts are unknown because the log was lost; only the owner's answer allows an attempt", t.p.WorkID)
		}
		return nil
	}
	it := t.it
	if a := it.open(); a != nil {
		return fmt.Errorf("%s: attempt %d is open", t.p.WorkID, a.ID)
	}
	if st.remaining(it) == 0 {
		if it.Unknown && it.Granted == 0 {
			return fmt.Errorf("%s: earlier attempts are unknown because the log was lost; only the owner's answer allows an attempt", t.p.WorkID)
		}
		return fmt.Errorf("%s: three failed attempts; only the owner's answer allows more", t.p.WorkID)
	}
	answerLater := it.Answer != nil && (it.Outcome == nil || it.Answer.Seq > it.Outcome.Seq)
	if answerLater && it.Answer.Answer.Decision == "leave" {
		return fmt.Errorf("%s: the owner said to leave it", t.p.WorkID)
	}
	if !answerLater && it.Outcome != nil && (it.Outcome.Rec.Outcome == "needs_owner" || it.Outcome.Rec.Outcome == "attempts_used") {
		return fmt.Errorf("%s: waiting for the owner's answer", t.p.WorkID)
	}
	return nil
}

func finish(s *store, st *state, file string) (any, error) {
	var req struct {
		items
		Result  string        `json:"result"`
		Attempt attemptDetail `json:"attempt"`
		By      *by           `json:"by"`
	}
	if err := readRequest(file, &req); err != nil {
		return nil, err
	}
	ps, err := packetItems(req.items)
	if err != nil {
		return nil, err
	}
	ts, err := targets(st, ps, false)
	if err != nil {
		return nil, err
	}
	id := 0
	for _, t := range ts {
		a := t.it.open()
		if a == nil {
			return nil, fmt.Errorf("%s has no open attempt", t.p.WorkID)
		}
		if id != 0 && a.ID != id || len(a.Items) != len(ts) {
			return nil, fmt.Errorf("finish names exactly the items of the open attempt %d", a.ID)
		}
		id = a.ID
	}
	l := line{Event: eventAttemptFinished, Items: entries(st, ts, nil), AttemptID: id, Result: req.Result, Attempt: &req.Attempt, By: req.By}
	if err := commit(s, st, l); err != nil {
		return nil, err
	}
	var out []map[string]any
	for _, t := range ts {
		out = append(out, map[string]any{"work_id": t.p.WorkID, "item": t.it.ID, "failed": t.it.Failed, "limit": limit, "stop": st.remaining(t.it) == 0})
	}
	return map[string]any{"items": out}, nil
}

// entryText names an item's entry in plain words, such as "http GET /users".
func entryText(e entry) string {
	var parts []string
	for _, p := range []*string{e.Entry.Kind, e.Entry.Method, e.Entry.Path} {
		if p != nil && *p != "" {
			parts = append(parts, *p)
		}
	}
	if len(parts) == 0 {
		return "unknown entry"
	}
	return strings.Join(parts, " ")
}
