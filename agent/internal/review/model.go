package review

import (
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const requestSchema = "zazzles.agent.review/v1"

// Events of a log line. log_started is always and only the first line.
const (
	eventStarted         = "log_started"
	eventMatched         = "matched"
	eventAttemptStarted  = "attempt_started"
	eventAttemptFinished = "attempt_finished"
	eventOutcome         = "outcome"
	eventNote            = "note"
	eventVerified        = "verified"
	eventAnswer          = "answer"
	eventReported        = "reported"
	eventTestFailed      = "test_failed"
	eventMoved           = "moved"
	eventUnfinished      = "unfinished_removed"
)

const (
	limit        = 3
	maxText      = 2000
	maxWords     = 8000
	maxItemsLine = 64
	maxList      = 32
)

// by names who wrote a line. Name is optional; without it a verifier and an
// engineer cannot be told apart.
type by struct {
	Role   string `json:"role"`
	Name   string `json:"name,omitempty"`
	Branch string `json:"branch"`
	Commit string `json:"commit"`
}

// entry is an item's packet fields at the time of a line. Operation text is
// read from the application only while its file still has the scanned digest.
type entry struct {
	Item           string          `json:"item"`
	Title          *string         `json:"title"`
	FindingID      string          `json:"finding_id"`
	WorkID         string          `json:"work_id"`
	FindingsSHA256 string          `json:"findings_sha256"`
	Build          *string         `json:"build"`
	Status         string          `json:"status"`
	Kind           string          `json:"kind"`
	Entry          entryRef        `json:"entry"`
	Operation      operationRef    `json:"operation"`
	Strategy       json.RawMessage `json:"strategy"`
	ModelAnswers   json.RawMessage `json:"model_answers"`
}

type entryRef struct {
	Kind   *string `json:"kind"`
	Method *string `json:"method"`
	Path   *string `json:"path"`
	Source *string `json:"source"`
}

type operationRef struct {
	Name      *string `json:"name"`
	File      *string `json:"file"`
	StartLine int     `json:"start_line"`
	EndLine   int     `json:"end_line"`
	Text      *string `json:"text"`
}

type attemptDetail struct {
	Changed  string `json:"changed,omitempty"`
	Approach string `json:"approach"`
	Test     string `json:"test,omitempty"`
}

type copyRef struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Bytes  int64  `json:"bytes"`
}

type protectiveLine struct {
	File string `json:"file"`
	Text string `json:"text"`
}

type evidence struct {
	Lines  []protectiveLine `json:"lines"`
	Tests  []string         `json:"tests"`
	Inputs []string         `json:"inputs"`
}

type callerAnswer struct {
	Caller   string `json:"caller"`
	Reach    string `json:"reach"`
	Evidence string `json:"evidence"`
}

type outcome struct {
	Outcome        string         `json:"outcome"`
	StillReported  *bool          `json:"still_reported,omitempty"`
	Evidence       *evidence      `json:"evidence,omitempty"`
	Reachable      string         `json:"reachable"`
	Callers        []callerAnswer `json:"callers,omitempty"`
	Question       string         `json:"question,omitempty"`
	Options        []string       `json:"options,omitempty"`
	Recommendation string         `json:"recommendation,omitempty"`
}

type note struct {
	Kind string `json:"kind"`
	Text string `json:"text"`
}

type verdict struct {
	Agrees     *bool  `json:"agrees"`
	Reason     string `json:"reason"`
	OutcomeSeq int    `json:"outcome_seq"`
	// UnlistedFiles are files the branch changed that no attempt of the item names.
	UnlistedFiles []string `json:"unlisted_files,omitempty"`
}

type answer struct {
	Decision  string `json:"decision"`
	Words     string `json:"words"`
	EnteredBy string `json:"entered_by"`
}

type match struct {
	Corrects  string   `json:"corrects,omitempty"`
	Continues string   `json:"continues,omitempty"`
	Different bool     `json:"different,omitempty"`
	Declined  []string `json:"declined,omitempty"`
	Reason    string   `json:"reason,omitempty"`
	// Auto marks a decision the tool made by the first-entry rule.
	Auto bool `json:"auto,omitempty"`
}

type line struct {
	Seq       int            `json:"seq"`
	Prev      string         `json:"prev"`
	Time      string         `json:"time"`
	Event     string         `json:"event"`
	Reason    string         `json:"reason,omitempty"`
	LogID     string         `json:"log_id,omitempty"`
	Dir       string         `json:"dir,omitempty"`
	From      string         `json:"from,omitempty"`
	Bytes     int            `json:"bytes,omitempty"`
	Scan      string         `json:"scan,omitempty"`
	Scope     string         `json:"scope,omitempty"`
	Items     []entry        `json:"items,omitempty"`
	Tests     []string       `json:"tests,omitempty"`
	AttemptID int            `json:"attempt_id,omitempty"`
	Result    string         `json:"result,omitempty"`
	Attempt   *attemptDetail `json:"attempt,omitempty"`
	Copies    []copyRef      `json:"copies,omitempty"`
	Outcome   *outcome       `json:"outcome,omitempty"`
	Note      *note          `json:"note,omitempty"`
	Verified  *verdict       `json:"verified,omitempty"`
	Answer    *answer        `json:"answer,omitempty"`
	Match     *match         `json:"match,omitempty"`
	Selected  *int           `json:"selected,omitempty"`
	By        *by            `json:"by,omitempty"`
}

var (
	hexDigest = regexp.MustCompile(`^[0-9a-f]{64}$`)
	commitID  = regexp.MustCompile(`^(?:[0-9a-f]{40}|[0-9a-f]{64})$`)
	itemID    = regexp.MustCompile(`^item-[1-9][0-9]{0,8}$`)
	logID     = regexp.MustCompile(`^[0-9a-f]{32}$`)
)

// text accepts one line of at most max characters: no control or
// direction-changing characters, so stored text stays plain data.
func text(s string, max int, multiline bool) error {
	if strings.TrimSpace(s) == "" || !utf8.ValidString(s) || utf8.RuneCountInString(s) > max {
		return fmt.Errorf("text must be 1 to %d characters", max)
	}
	for n, r := range []rune(s) {
		if r == '\n' && multiline {
			continue
		}
		if hidden(r) {
			return fmt.Errorf("text holds the hidden or direction character U+%04X at character %d", r, n+1)
		}
	}
	return nil
}

// hidden reports control, invisible and direction-changing characters, which
// are refused in requests and escaped from packets before the log and report.
// The joiners U+200C and U+200D are part of words in many scripts and emoji,
// so they are allowed.
func hidden(r rune) bool {
	return r < 0x20 || r == 0x7f || r >= 0x80 && r < 0xa0 || r == 0x061c || r == 0x180e || r == 0x200b || r == 0x200e || r == 0x200f ||
		r >= 0x2028 && r <= 0x202e || r >= 0x2060 && r <= 0x206f || r == 0xfeff || r >= 0xfff9 && r <= 0xfffb
}

// visible replaces hidden characters by a written escape such as \u{061C}.
func visible(s string) string {
	var b strings.Builder
	for _, r := range s {
		if hidden(r) && r != '\n' {
			fmt.Fprintf(&b, "\\u{%04X}", r)
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// relPath accepts a clean relative slash path inside the application.
func relPath(p string) error {
	if err := text(p, 1024, false); err != nil {
		return err
	}
	if path.IsAbs(p) || path.Clean(p) != p || p == "." || p == ".." || strings.HasPrefix(p, "../") || strings.ContainsAny(p, "\\:") {
		return fmt.Errorf("path %q must be a clean relative path inside the application", p)
	}
	return nil
}

func (b *by) valid(roles ...string) error {
	if b == nil {
		return errors.New("by is required")
	}
	if !slices.Contains(roles, b.Role) {
		return fmt.Errorf("by.role must be one of %v here", roles)
	}
	if err := text(b.Branch, 255, false); err != nil {
		return fmt.Errorf("by.branch: %v", err)
	}
	if b.Name != "" && text(b.Name, 255, false) != nil {
		return errors.New("by.name is invalid")
	}
	if !commitID.MatchString(b.Commit) {
		return errors.New("by.commit must be a full lowercase commit ID")
	}
	return nil
}

func (e entry) valid() error {
	if !itemID.MatchString(e.Item) || e.FindingID == "" || e.WorkID == "" || e.Status == "" || e.Kind == "" ||
		!hexDigest.MatchString(e.FindingsSHA256) {
		return errors.New("item entry lacks its IDs, kind or status")
	}
	for _, s := range []string{e.FindingID, e.WorkID, e.Status, e.Kind} {
		if err := text(s, 512, false); err != nil {
			return err
		}
	}
	if e.Operation.Text != nil && text(*e.Operation.Text, 20000, true) != nil {
		return errors.New("operation text is invalid")
	}
	if !json.Valid(e.Strategy) || !json.Valid(e.ModelAnswers) {
		return errors.New("strategy and model answers must be JSON")
	}
	return nil
}

func (o *outcome) valid() error {
	if o == nil {
		return errors.New("outcome is required")
	}
	if err := text(o.Reachable, maxText, false); err != nil {
		return fmt.Errorf("reachable: %v", err)
	}
	safe := o.Outcome == "repaired" || o.Outcome == "no_change"
	if !safe && o.Outcome != "needs_owner" && o.Outcome != "attempts_used" {
		return errors.New("outcome must be repaired, no_change, needs_owner or attempts_used")
	}
	if (o.Outcome == "repaired") != (o.StillReported != nil) {
		return errors.New("still_reported is given with repaired and only then")
	}
	if safe && o.Evidence == nil {
		return errors.New("repaired and no_change need evidence")
	}
	if e := o.Evidence; e != nil {
		if safe && (len(e.Lines) == 0 || len(e.Tests) == 0) {
			return errors.New("evidence needs the protective lines and the tests that pin them")
		}
		if len(e.Lines) > maxList || len(e.Tests) > maxList || len(e.Inputs) > maxList {
			return errors.New("evidence lists are too long")
		}
		for _, l := range e.Lines {
			if relPath(l.File) != nil || text(l.Text, maxText, true) != nil {
				return errors.New("a protective line needs a relative file and its text")
			}
		}
		for _, s := range append(slices.Clone(e.Tests), e.Inputs...) {
			if err := text(s, maxText, false); err != nil {
				return err
			}
		}
	}
	if len(o.Callers) > maxList {
		return errors.New("too many callers")
	}
	for _, c := range o.Callers {
		if text(c.Caller, maxText, false) != nil || !slices.Contains([]string{"no", "yes", "open"}, c.Reach) {
			return errors.New("each caller needs a name and a reach answer of no, yes or open")
		}
		if c.Evidence != "" && text(c.Evidence, maxText, false) != nil {
			return errors.New("caller evidence is invalid")
		}
	}
	if safe {
		if err := reachAnswered(o.Callers); err != nil {
			return err
		}
	}
	if (o.Outcome == "needs_owner") != (o.Question != "") {
		return errors.New("needs_owner needs a question, and only it has one")
	}
	if o.Question != "" {
		if text(o.Question, maxText, false) != nil || len(o.Options) < 1 || len(o.Options) > 3 || !slices.Contains(o.Options, o.Recommendation) {
			return errors.New("a question needs one to three options and a recommendation that is one of them")
		}
		for _, opt := range o.Options {
			if err := text(opt, maxText, false); err != nil {
				return err
			}
		}
	} else if len(o.Options) != 0 || o.Recommendation != "" {
		return errors.New("options belong to a question")
	}
	return nil
}

// valid checks one line: the members its event needs and no others.
func (l line) valid() error {
	if _, err := time.Parse(time.RFC3339, l.Time); err != nil || l.Seq < 1 || !hexDigest.MatchString(l.Prev) || len(l.Time) > 40 {
		return errors.New("sequence, digest or time missing")
	}
	has := map[string]bool{"reason": l.Reason != "", "items": len(l.Items) > 0, "attempt_id": l.AttemptID != 0,
		"result": l.Result != "", "attempt": l.Attempt != nil, "copies": len(l.Copies) > 0, "outcome": l.Outcome != nil,
		"note": l.Note != nil, "verified": l.Verified != nil, "answer": l.Answer != nil, "match": l.Match != nil,
		"selected": l.Selected != nil, "by": l.By != nil, "log_id": l.LogID != "", "dir": l.Dir != "", "scope": l.Scope != "",
		"tests": len(l.Tests) > 0, "from": l.From != "", "bytes": l.Bytes != 0, "scan": l.Scan != ""}
	need := map[string][]string{
		eventStarted:         {"reason", "log_id", "dir", "by"},
		eventMatched:         {"items", "match", "by"},
		eventAttemptStarted:  {"items", "attempt", "copies", "by"},
		eventAttemptFinished: {"items", "attempt_id", "result", "attempt", "by"},
		eventOutcome:         {"items", "outcome", "by"},
		eventNote:            {"items", "note", "by"},
		eventVerified:        {"items", "verified", "by"},
		eventAnswer:          {"items", "answer", "by"},
		eventReported:        {"selected"},
		eventTestFailed:      {"items", "tests", "by"},
		eventMoved:           {"dir", "from", "reason", "by"},
		eventUnfinished:      {"bytes"},
	}
	want, ok := need[l.Event]
	if !ok {
		return errors.New("unknown event")
	}
	if l.Event == eventAnswer && l.Scope != "" {
		want = []string{"scope", "scan", "answer", "by"}
	}
	for k, v := range has {
		if v != slices.Contains(want, k) {
			return fmt.Errorf("member %s does not belong to %s", k, l.Event)
		}
	}
	if len(l.Items) > maxItemsLine || len(l.Copies) > 64 {
		return errors.New("too many items or copies")
	}
	seen := map[string]bool{}
	for _, e := range l.Items {
		if err := e.valid(); err != nil {
			return err
		}
		if seen[e.Item] {
			return errors.New("an item appears twice in one line")
		}
		seen[e.Item] = true
	}
	return l.validParts()
}

func (l line) validParts() error {
	switch l.Event {
	case eventStarted:
		if l.Reason != "first_log" && l.Reason != "previous_log_lost" {
			return errors.New("reason must be first_log or previous_log_lost")
		}
		if !logID.MatchString(l.LogID) || !filepath.IsAbs(l.Dir) || filepath.Clean(l.Dir) != l.Dir || text(l.Dir, 4096, false) != nil {
			return errors.New("the first line needs the log ID and the log's directory")
		}
		return l.By.valid("engineer", "owner")
	case eventMatched:
		m := l.Match
		if len(l.Items) != 1 || (m.Continues != "") == m.Different {
			return errors.New("a match names one item and either continues or different")
		}
		if m.Different && (text(m.Reason, maxText, false) != nil || len(m.Declined) == 0) {
			return errors.New("different needs a reason and the declined items")
		}
		if m.Corrects != "" && (!m.Different || !slices.Equal(m.Declined, []string{m.Corrects})) {
			return errors.New("a correction declines exactly the item it corrects")
		}
		if m.Continues != "" && (m.Continues != l.Items[0].Item || m.Reason != "" || len(m.Declined) != 0) {
			return errors.New("continues names the item of the line")
		}
		if m.Auto {
			if !m.Different || m.Corrects != "" {
				return errors.New("an automatic decision only calls an item different")
			}
			return l.By.valid("engineer", "verifier", "owner")
		}
		return l.By.valid("engineer")
	case eventAttemptStarted, eventAttemptFinished:
		if text(l.Attempt.Approach, maxText, false) != nil {
			return errors.New("an attempt needs its approach on one line")
		}
		if l.Event == eventAttemptFinished {
			if l.Result != "passed" && l.Result != "failed" || l.AttemptID >= l.Seq ||
				text(l.Attempt.Changed, maxText, false) != nil || text(l.Attempt.Test, maxText, false) != nil {
				return errors.New("a finished attempt needs passed or failed, what changed and the test")
			}
		} else if l.Attempt.Changed != "" || l.Attempt.Test != "" {
			return errors.New("a started attempt holds only its approach")
		}
		for _, c := range l.Copies {
			if relPath(c.Path) != nil || !hexDigest.MatchString(c.SHA256) || c.Bytes < 0 {
				return errors.New("a copy needs its path, digest and size")
			}
		}
		return l.By.valid("engineer")
	case eventOutcome:
		if err := l.Outcome.valid(); err != nil {
			return err
		}
		return l.By.valid("engineer")
	case eventNote:
		if l.Note.Kind != "strategy_gap" || text(l.Note.Text, maxText, false) != nil {
			return errors.New("a note is a strategy_gap with one line of text")
		}
		return l.By.valid("engineer", "verifier")
	case eventVerified:
		v := l.Verified
		if v.Agrees == nil || text(v.Reason, maxText, false) != nil || v.OutcomeSeq < 1 || v.OutcomeSeq >= l.Seq {
			return errors.New("a verification needs agrees, a reason and the outcome_seq that check returned")
		}
		for _, f := range v.UnlistedFiles {
			if err := relPath(f); err != nil {
				return fmt.Errorf("unlisted_files: %v", err)
			}
		}
		return l.By.valid("verifier")
	case eventAnswer:
		a := l.Answer
		if !slices.Contains([]string{"change", "leave", "more_attempts"}, a.Decision) {
			return errors.New("an answer's decision is change, leave or more_attempts")
		}
		if err := text(a.Words, maxWords, true); err != nil {
			return fmt.Errorf("words: %v", err)
		}
		if err := text(a.EnteredBy, 255, false); err != nil {
			return fmt.Errorf("entered_by: %v", err)
		}
		if l.Scope != "" && !hexDigest.MatchString(l.Scan) {
			return errors.New("an answer for the whole log names the scan it was asked about")
		}
		if l.Scope != "" && (l.Scope != "log" || a.Decision == "change") {
			return errors.New("an answer for the whole log is more_attempts or leave, for the lost-log question only")
		}
		return l.By.valid("owner")
	case eventMoved:
		if !filepath.IsAbs(l.Dir) || !filepath.IsAbs(l.From) || l.Dir == l.From || text(l.Reason, maxText, false) != nil {
			return errors.New("a move names the old and new directory and why")
		}
		return l.By.valid("engineer", "owner")
	case eventUnfinished:
		if l.Bytes < 1 {
			return errors.New("bytes must be positive")
		}
	case eventTestFailed:
		for _, test := range l.Tests {
			if err := text(test, maxText, false); err != nil {
				return err
			}
		}
		return l.By.valid("engineer", "verifier")
	case eventReported:
		if *l.Selected < 0 {
			return errors.New("selected must not be negative")
		}
	}
	return nil
}

// reachAnswered is decision D-8: every listed caller has the answer "no" to
// the reach question with its evidence. Otherwise the item needs the owner.
func reachAnswered(callers []callerAnswer) error {
	if len(callers) == 0 {
		return errors.New("repaired and no_change need the reach answer for each caller; with none listed, record needs_owner")
	}
	for _, c := range callers {
		if c.Reach != "no" || strings.TrimSpace(c.Evidence) == "" {
			return fmt.Errorf("the reach question for caller %q is %s or has no evidence; record needs_owner with the question", c.Caller, c.Reach)
		}
	}
	return nil
}
