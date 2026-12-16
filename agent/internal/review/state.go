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
	Files    []string // the files its start copied
}

type outcomeView struct {
	Seq    int
	Status string
	Entry  entry
	Rec    *outcome
	By     by
}

// Reasons why the latest outcome no longer stands.
const (
	supersededAttempt  = "a new attempt started after it"
	supersededRejected = "the verifier rejected it"
	supersededTest     = "a test that pins it failed"
	supersededAnswer   = "your answer reopened the item"
)

type itemState struct {
	ID           string
	FirstScan    string // findings digest of the item's first entry
	FirstFinding string
	FirstOp      string // file and lines of the first entry's operation
	Findings     []string
	Keys         map[string]bool
	Last         entry
	Attempts     []*attemptView
	Failed       int // failed attempts since the last answer that allowed more
	TotalFailed  int // failed attempts over the whole log
	Granted      int // owner's answers that allowed new attempts
	Unknown      bool
	Outcome      *outcomeView // the latest outcome, which may be superseded
	Live         bool         // the latest outcome still stands
	Superseded   string
	Verified     *line  // the verifier's acceptance of the live outcome
	Rejection    *line  // the verifier's rejection of the latest outcome
	Rejections   []line // every rejection of the item
	Reclaimed    bool   // the standing outcome repeats a rejected claim without a new attempt, or is no_change again
	TestFailure  *line
	Answer       *line // the latest answer
	Answers      []line
	Reopened     bool // an answer allowed new attempts after the owner was asked
	Notes        []line
	Matches      []line
}

// state is the replay of a log. Lines are applied in sequence order only, so
// the writers' clocks never matter.
type state struct {
	started    line
	items      map[string]*itemState
	order      []string
	byFind     map[string]string
	reported   int // sequence of the last reported line
	answers    []line
	logAnswers map[string]*line // the owner's latest log-wide answer per scan of a lost log
	events     []line           // moves and removed unfinished writes, shown in the report
}

// remaining is the attempts an item has left. After a lost log no item has
// any until the owner allows them, for the item or for the whole log.
func (s *state) remaining(it *itemState) int {
	if it.Unknown && it.Granted == 0 && !s.logAllows(it.FirstScan) {
		return 0
	}
	return max(0, limit-it.Failed)
}

func (s *state) lost() bool { return s.started.Reason == "previous_log_lost" }

// logAllows reports whether a log-wide more_attempts covers a scan: its own
// scan and later findings, never a scan the owner said to leave.
func (s *state) logAllows(scan string) bool {
	if s.logLeaves(scan) {
		return false
	}
	for _, l := range s.logAnswers {
		if l.Answer.Decision == "more_attempts" {
			return true
		}
	}
	return false
}

// logLeaves reports whether the owner's log-wide answer leaves the results of
// a scan: only the scan the question was asked about, never later findings.
func (s *state) logLeaves(scan string) bool {
	l := s.logAnswers[scan]
	return l != nil && l.Answer.Decision == "leave"
}

// files lists the files that the item's attempts named, in order.
func (it *itemState) files() []string {
	var out []string
	for _, a := range it.Attempts {
		for _, f := range a.Files {
			if !slices.Contains(out, f) {
				out = append(out, f)
			}
		}
	}
	return out
}

func (it *itemState) open() *attemptView {
	for _, a := range it.Attempts {
		if a.Result == "open" {
			return a
		}
	}
	return nil
}

// live returns the outcome that still stands, or nil.
func (it *itemState) live() *outcomeView {
	if it.Live {
		return it.Outcome
	}
	return nil
}

// waitsForOwner holds while only the owner's answer can move the item: the
// limit is used, earlier attempts are unknown, or the agent asked or gave up.
func (s *state) waitsForOwner(it *itemState, scan string) bool {
	if it == nil {
		return s.lost() && !s.logAllows(scan)
	}
	if it.open() != nil {
		return false
	}
	if s.remaining(it) == 0 {
		return true
	}
	o := it.live()
	return o != nil && (o.Rec.Outcome == "needs_owner" || o.Rec.Outcome == "attempts_used")
}

func replay(lines []line) (*state, error) {
	s := &state{items: map[string]*itemState{}, byFind: map[string]string{}, logAnswers: map[string]*line{}}
	for _, l := range lines {
		if err := s.apply(l); err != nil {
			return nil, fmt.Errorf("damaged log: line %d: %v", l.Seq, err)
		}
	}
	return s, nil
}

// item returns the state of an entry's item, creating it when the entry
// names the next new item number.
func (s *state) item(e entry, create, move bool) (*itemState, error) {
	if it, ok := s.items[e.Item]; ok {
		if owner, bound := s.byFind[e.FindingID]; bound && owner != e.Item {
			return nil, errors.New("finding belongs to another item")
		}
		return it, nil
	}
	if !create || e.Item != fmt.Sprintf("item-%d", len(s.order)+1) {
		return nil, errors.New("unknown item")
	}
	if _, bound := s.byFind[e.FindingID]; bound && !move {
		return nil, errors.New("finding already belongs to an item")
	}
	it := &itemState{ID: e.Item, FirstScan: e.FindingsSHA256, FirstFinding: e.FindingID, FirstOp: opKey(e.Operation.File, e.Operation.StartLine, e.Operation.EndLine),
		Keys: map[string]bool{}, Unknown: s.lost()}
	s.items[e.Item] = it
	s.order = append(s.order, e.Item)
	return it, nil
}

func (s *state) apply(l line) error {
	switch l.Event {
	case eventStarted:
		s.started = l
		return nil
	case eventReported:
		s.reported = l.Seq
		return nil
	case eventMoved, eventUnfinished:
		s.events = append(s.events, l)
		return nil
	}
	if l.Event == eventAnswer && l.Scope == "log" {
		if !s.lost() {
			return errors.New("an answer for the whole log needs a lost log")
		}
		s.logAnswers[l.Scan] = &l
		s.answers = append(s.answers, l)
		return nil
	}
	var touched []*itemState
	for _, e := range l.Items {
		create := l.Event != eventAttemptFinished && l.Event != eventVerified && l.Event != eventTestFailed &&
			(l.Event != eventMatched || l.Match.Different)
		var from *itemState
		if l.Event == eventMatched && l.Match.Corrects != "" {
			from = s.items[l.Match.Corrects]
			if from == nil || s.byFind[e.FindingID] != from.ID || from.FirstFinding == e.FindingID {
				return errors.New("a correction moves a finding that continues joined to an item")
			}
		}
		it, err := s.item(e, create, from != nil)
		if err != nil {
			return err
		}
		if from != nil {
			from.Findings = slices.DeleteFunc(from.Findings, func(f string) bool { return f == e.FindingID })
			it.Failed, it.TotalFailed, it.Unknown, it.Granted = from.Failed, from.TotalFailed, from.Unknown, from.Granted
		}
		if !slices.Contains(it.Findings, e.FindingID) {
			it.Findings = append(it.Findings, e.FindingID)
		}
		s.byFind[e.FindingID] = it.ID
		for _, k := range keys(e) {
			it.Keys[k] = true
		}
		it.Last = e
		touched = append(touched, it)
	}
	return s.applyEvent(l, touched)
}

func (s *state) applyEvent(l line, touched []*itemState) error {
	switch l.Event {
	case eventMatched:
		touched[0].Matches = append(touched[0].Matches, l)
	case eventAttemptStarted:
		a := &attemptView{ID: l.Seq, Approach: l.Attempt.Approach, Result: "open"}
		for _, c := range l.Copies {
			a.Files = append(a.Files, c.Path)
		}
		for _, it := range touched {
			if it.open() != nil {
				return errors.New("an attempt starts while another is open")
			}
			a.Items = append(a.Items, it.ID)
		}
		for _, it := range touched {
			own := *a
			it.Attempts = append(it.Attempts, &own)
			it.supersede(supersededAttempt)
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
				it.TotalFailed++
			}
		}
	case eventOutcome:
		for n, it := range touched {
			it.Outcome = &outcomeView{Seq: l.Seq, Status: l.Items[n].Status, Entry: l.Items[n], Rec: l.Outcome, By: *l.By}
			it.Reclaimed = false
			if k := len(it.Rejections); k > 0 && (l.Outcome.Outcome == "repaired" || l.Outcome.Outcome == "no_change") {
				since := slices.ContainsFunc(it.Attempts, func(a *attemptView) bool { return a.ID > it.Rejections[k-1].Seq })
				it.Reclaimed = !since || l.Outcome.Outcome == "no_change"
			}
			it.Live, it.Superseded, it.Verified, it.Rejection, it.TestFailure = true, "", nil, nil, nil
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
	case eventTestFailed:
		for _, it := range touched {
			if it.live() == nil {
				return errors.New("a failed test reopens only an outcome that stands")
			}
			it.TestFailure = &l
			it.supersede(supersededTest)
		}
	case eventAnswer:
		for _, it := range touched {
			if l.Answer.Decision != "leave" {
				it.Failed, it.Granted, it.Reopened = 0, it.Granted+1, true
				it.Live, it.Superseded, it.Verified = false, supersededAnswer, nil
			}
			it.Answer = &l
			it.Answers = append(it.Answers, l)
		}
		s.answers = append(s.answers, l)
	}
	return nil
}

func (it *itemState) supersede(why string) {
	if it.Live {
		it.Live, it.Superseded, it.Verified = false, why, nil
	}
}

// verify applies a verifier's result to the outcome that stands. Rejecting
// repaired fails the last passed attempt; rejecting no_change adds a failed
// one. Either way the outcome no longer stands.
func (it *itemState) verify(l line) error {
	o := it.live()
	if o == nil || o.Seq != l.Verified.OutcomeSeq || o.Rec.Outcome != "repaired" && o.Rec.Outcome != "no_change" || it.Verified != nil {
		return errors.New("a verification checks the item's repaired or no_change outcome that stands and is not yet accepted")
	}
	if *l.Verified.Agrees {
		it.Verified = &l
		return nil
	}
	it.Failed++
	it.TotalFailed++
	it.Rejection = &l
	it.Rejections = append(it.Rejections, l)
	it.supersede(supersededRejected)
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

// accepted reports whether a verifier accepted the outcome that stands.
func (it *itemState) accepted() bool { return it.live() != nil && it.Verified != nil }

func opKey(file *string, start, end int) string {
	if file == nil {
		return ""
	}
	return fmt.Sprintf("%s\x00%d\x00%d", *file, start, end)
}
