package review

import (
	"errors"
	"fmt"
	"slices"
	"strconv"

	"github.com/zazzcode/zazzles/agent/internal/codescan"
	"github.com/zazzcode/zazzles/internal/scanmeaning"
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
	// SameOperation: a finding of the same scan with the same operation, which
	// may be one weakness in shared code.
	SameOperation bool `json:"same_operation,omitempty"`
}

type itemReport struct {
	WorkID        string      `json:"work_id"`
	FindingID     string      `json:"finding_id"`
	Match         string      `json:"match"`
	DecidedBy     *string     `json:"decided_by"`
	Item          *string     `json:"item"`
	Candidates    []candidate `json:"candidates,omitempty"`
	Excluded      []candidate `json:"excluded,omitempty"`
	Failed        int         `json:"failed"`
	Limit         int         `json:"limit"`
	AttemptsLeft  int         `json:"attempts_left"`
	PriorAttempts string      `json:"prior_attempts"`
	OpenAttempt   *int        `json:"open_attempt"`
	LastOutcome   *string     `json:"last_outcome"`
	OutcomeSeq    *int        `json:"outcome_seq"`
	AttemptFiles  []string    `json:"attempt_files"`
	Answer        *string     `json:"answer"`
	Next          *string     `json:"next"`
	Reasons       []string    `json:"reasons"`
}

const (
	lostReason     = "earlier attempts are unknown because the log was lost; only the owner's answer allows an attempt"
	leftReason     = "the owner said to leave the results of the scan checked after the log was lost"
	allowedReason  = "the owner's answer for the lost log allows attempts"
	firstEntryRule = "earlier items whose first entry is another finding of this same scan are other items"
)

func (st *state) describe(t target, app *application, failing []string) itemReport {
	r := itemReport{WorkID: t.p.WorkID, FindingID: t.p.FindingID, Match: t.match, Limit: limit, PriorAttempts: "recorded", Reasons: []string{}}
	if st.lost() {
		r.PriorAttempts = "unknown"
	}
	for _, c := range t.excluded {
		r.Excluded = append(r.Excluded, st.candidate(c))
	}
	if len(t.excluded) > 0 {
		rule := firstEntryRule
		r.DecidedBy = &rule
	}
	switch t.match {
	case matchPossible:
		for _, c := range t.cands {
			cand := st.candidate(c)
			cand.SameOperation = c.FirstScan == t.p.FindingsSHA256 && sameOperation(c, t.p)
			if cand.SameOperation {
				r.Reasons = append(r.Reasons, c.ID+" is a finding of this scan with the same operation; they may be one weakness in shared code")
			}
			r.Candidates = append(r.Candidates, cand)
		}
		r.Reasons = append(r.Reasons, "compare the code, then repeat check with continues or with different and a reason")
		return r
	case matchNew:
		r.AttemptsLeft = limit
		next := "work"
		switch {
		case st.lost() && st.logLeaves(t.p.FindingsSHA256):
			r.AttemptsLeft, next = 0, "skip"
			r.Reasons = append(r.Reasons, leftReason)
		case st.lost() && !st.logAllows(t.p.FindingsSHA256):
			r.AttemptsLeft, next = 0, "skip"
			r.Reasons = append(r.Reasons, lostReason)
		case st.lost() && st.logAllows(t.p.FindingsSHA256):
			r.Reasons = append(r.Reasons, allowedReason)
		}
		r.Next = &next
		return r
	}
	it := t.it
	r.Item, r.Failed, r.AttemptsLeft, r.AttemptFiles = &it.ID, it.Failed, st.remaining(it), it.files()
	if o := it.live(); o != nil {
		r.OutcomeSeq = &o.Seq
	}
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

// left reports whether the owner's latest answer, given after the latest
// outcome, says to leave the item.
func (it *itemState) left() bool {
	return it.Answer != nil && it.Answer.Answer.Decision == "leave" && (it.Outcome == nil || it.Answer.Seq > it.Outcome.Seq)
}

// next is the table of spec 04, 4.4. An open attempt or an unanswered stop is
// skip; a doubt about a protection is recheck, never skip.
func (st *state) next(it *itemState, status string, app *application, failing []string) (string, []string) {
	if a := it.open(); a != nil {
		return "skip", []string{"attempt " + strconv.Itoa(a.ID) + " is open; the lead ends an abandoned one with finish and failed"}
	}
	if it.Unknown && it.Granted == 0 && st.logLeaves(it.FirstScan) {
		return "skip", []string{leftReason}
	}
	o := it.live()
	if it.left() {
		if why := st.recheck(it, it.Answer, status, app, failing); len(why) > 0 {
			return "recheck", why
		}
		return "skip", []string{"the owner said to leave it"}
	}
	if o != nil {
		switch o.Rec.Outcome {
		case "attempts_used", "needs_owner":
			return "skip", []string{"waiting for the owner's answer"}
		}
		if why := st.recheck(it, nil, status, app, failing); len(why) > 0 {
			return "recheck", why
		}
		return "skip", []string{}
	}
	if st.remaining(it) == 0 {
		if it.Unknown && it.Granted == 0 {
			return "skip", []string{lostReason}
		}
		return "skip", []string{"three failed attempts; record attempts_used"}
	}
	switch it.Superseded {
	case supersededRejected:
		return "recheck", []string{"the verifier rejected the latest outcome: " + it.Rejection.Verified.Reason}
	case supersededTest:
		return "recheck", []string{"a test that pins the latest outcome failed"}
	case supersededAnswer:
		return "work", []string{"the owner's answer asks for a change"}
	}
	return "work", []string{}
}

// recheck lists why a settled item must be proven again. since is the
// owner's answer to leave it, or nil for the outcome that stands.
func (st *state) recheck(it *itemState, since *line, status string, app *application, failing []string) []string {
	var why []string
	before := ""
	if o := it.Outcome; o != nil {
		before = o.Status
	}
	if since != nil {
		for _, e := range since.Items {
			if e.Item == it.ID {
				before = e.Status
			}
		}
	}
	if topStatus(status) && status != before {
		reason := "the status rose to " + status
		if topStatus(before) {
			reason = "the claim changed from " + before + " to " + status
		}
		why = append(why, reason)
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
	for _, test := range failingPins(it, failing) {
		why = append(why, "the pinning test "+test+" fails")
	}
	return why
}

// topStatus says whether a status has the highest repair priority. A word
// that this build does not know, in an older log, has none.
func topStatus(status string) bool {
	o, _, ok := scanmeaning.FinalStatus(status)
	return ok && o.Priority() == 0
}

// failingPins are the tests that pin the item's latest outcome and fail now.
func failingPins(it *itemState, failing []string) []string {
	var out []string
	if o := it.Outcome; o != nil && o.Rec.Evidence != nil {
		for _, test := range o.Rec.Evidence.Tests {
			if slices.Contains(failing, test) {
				out = append(out, test)
			}
		}
	}
	return out
}

func check(s *store, st *state, file string) (any, error) {
	var req struct {
		items
		Application  string   `json:"application"`
		FailingTests []string `json:"failing_tests"`
		Continues    string   `json:"continues"`
		Different    bool     `json:"different"`
		Corrects     string   `json:"corrects"`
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
	deciding := req.Continues != "" || req.Different || req.Reason != "" || req.Corrects != ""
	if deciding {
		if err := decide(s, st, ps, req.Continues, req.Different, req.Corrects, req.Reason, req.By, app); err != nil {
			return nil, err
		}
	} else if req.By == nil && len(req.FailingTests) > 0 {
		return nil, errors.New("failing_tests needs by, because a failing pinning test is logged")
	} else if req.By != nil && len(req.FailingTests) == 0 {
		return nil, errors.New("by belongs to a check that decides a match or reports failing tests")
	}
	var out []itemReport
	for _, p := range ps {
		m, it, cands, excluded := st.resolve(p)
		if it != nil && it.live() != nil && len(failingPins(it, req.FailingTests)) > 0 && !deciding {
			l := line{Event: eventTestFailed, Items: []entry{entryOf(it.ID, p, app)}, Tests: failingPins(it, req.FailingTests), By: req.By}
			if err := commit(s, st, l); err != nil {
				return nil, err
			}
		}
		out = append(out, st.describe(target{p, m, it, cands, excluded}, app, req.FailingTests))
	}
	return map[string]any{"items": out}, nil
}

// decide records the agent's comparison of a possible match, or corrects a
// continues that joined a finding to the wrong item. A corrected finding
// becomes its own item with the failed attempts of the item it leaves.
func decide(s *store, st *state, ps []codescan.SavedItem, continues string, different bool, corrects, reason string, b *by, app *application) error {
	if len(ps) != 1 || (continues != "") == different {
		return errors.New("a decision names one work ID and either continues or different")
	}
	if err := b.valid("engineer"); err != nil {
		return err
	}
	m, it, cands, _ := st.resolve(ps[0])
	l := line{Event: eventMatched, By: b, Match: &match{}}
	next := fmt.Sprintf("item-%d", len(st.order)+1)
	switch {
	case corrects != "":
		if m != matchSame || it.ID != corrects || !different || it.FirstFinding == ps[0].FindingID {
			return fmt.Errorf("%s: corrects names the item that continues joined this finding to, with different and a reason", ps[0].WorkID)
		}
		if it.open() != nil {
			return fmt.Errorf("%s: finish the open attempt first", ps[0].WorkID)
		}
		l.Match = &match{Corrects: corrects, Different: true, Declined: []string{corrects}, Reason: reason}
		l.Items = []entry{entryOf(next, ps[0], app)}
	case m != matchPossible:
		return fmt.Errorf("%s is %s, not a possible match", ps[0].WorkID, m)
	case different:
		for _, c := range cands {
			l.Match.Declined = append(l.Match.Declined, c.ID)
		}
		l.Match.Different, l.Match.Reason = true, reason
		l.Items = []entry{entryOf(next, ps[0], app)}
	default:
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
	copies, err := copyFiles(app, s.dir, req.Files)
	if err != nil {
		return nil, err
	}
	if err := req.By.valid("engineer"); err != nil {
		return nil, err
	}
	if err := autoDecide(s, st, ts, app, req.By); err != nil {
		return nil, err
	}
	seq := len(s.lines) + 1
	l := line{Event: eventAttemptStarted, Items: entries(st, ts, app), Attempt: &attemptDetail{Approach: req.Approach}, Copies: copies, By: req.By}
	if err := commit(s, st, l); err != nil {
		return nil, err
	}
	var out []map[string]any
	for _, e := range l.Items {
		it := itemOf(st, e)
		out = append(out, map[string]any{"work_id": e.WorkID, "item": e.Item, "attempt": it.Failed + 1, "limit": limit})
	}
	var files []map[string]any
	for _, c := range copies {
		files = append(files, map[string]any{"path": c.Path, "copy": copyPath(s.dir, c.SHA256)})
	}
	return map[string]any{"attempt_id": seq, "copies": files, "items": out}, nil
}

// mayStart refuses an attempt the limit, an open attempt or the owner forbids.
func (st *state) mayStart(t target) error {
	if t.it == nil {
		if st.lost() && !st.logAllows(t.p.FindingsSHA256) {
			return fmt.Errorf("%s: %s", t.p.WorkID, lostReason)
		}
		return nil
	}
	it := t.it
	if a := it.open(); a != nil {
		return fmt.Errorf("%s: attempt %d is open", t.p.WorkID, a.ID)
	}
	if st.remaining(it) == 0 {
		if it.Unknown && it.Granted == 0 {
			return fmt.Errorf("%s: %s", t.p.WorkID, lostReason)
		}
		return fmt.Errorf("%s: three failed attempts; only the owner's answer allows more", t.p.WorkID)
	}
	if it.left() {
		return fmt.Errorf("%s: the owner said to leave it", t.p.WorkID)
	}
	if o := it.live(); o != nil && (o.Rec.Outcome == "needs_owner" || o.Rec.Outcome == "attempts_used") {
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
