package review

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/agent/internal/codescan"
)

// Categories of the totals. Every selected item is in exactly one.
const (
	catRepaired  = "repaired"
	catUnchanged = "unchanged"
	catWaiting   = "waiting"
	catGaveUp    = "gave_up"
	catLeft      = "left"
	catNoResult  = "no_result"
)

var categoryWords = []struct{ key, words string }{
	{catRepaired, "Repaired"},
	{catUnchanged, "Left unchanged because the code was found safe"},
	{catWaiting, "Waiting for your answer"},
	{catGaveUp, "Gave up after three failed attempts"},
	{catLeft, "Left as it is by your decision"},
	{catNoResult, "No result yet (not started or still in progress)"},
}

var statusOrder = []string{"confirmed_vulnerability", "poor_practice", "needs_review", "needs_evidence",
	"supported_potential", "protected_for_claim", "not_applicable"}

type selected struct {
	p   codescan.SavedItem
	it  *itemState
	cat string
}

func report(s *store, st *state, file string) (any, error) {
	var req struct {
		Schema  string `json:"schema"`
		Packets []struct {
			Packet  string   `json:"packet"`
			WorkIDs []string `json:"work_ids"`
		} `json:"packets"`
	}
	if err := readRequest(file, &req); err != nil {
		return nil, err
	}
	if len(req.Packets) == 0 || len(req.Packets) > 256 {
		return nil, errors.New("report names 1 to 256 packets")
	}
	var sel []selected
	seen := map[string]bool{}
	for _, ref := range req.Packets {
		ps, err := codescan.ReadSavedPacket(ref.Packet, ref.WorkIDs)
		if err != nil {
			return nil, err
		}
		for _, p := range ps {
			if seen[p.FindingID] {
				continue
			}
			seen[p.FindingID] = true
			m, it, _ := st.resolve(p)
			if m != matchSame {
				it = nil
			}
			sel = append(sel, selected{p, it, st.category(it)})
		}
	}
	body := st.render(sel, s.now())
	if err := s.replace(reportFile, []byte(body)); err != nil {
		return nil, err
	}
	n := len(sel)
	if err := commit(s, st, line{Event: eventReported, Selected: &n}); err != nil {
		return nil, err
	}
	totals := map[string]int{}
	for _, x := range sel {
		totals[x.cat]++
	}
	return map[string]any{"report": filepath.Join(s.dir, reportFile), "selected": n, "totals": totals}, nil
}

func answerLater(it *itemState) bool {
	return it.Answer != nil && (it.Outcome == nil || it.Answer.Seq > it.Outcome.Seq)
}

func (st *state) category(it *itemState) string {
	if it == nil {
		if st.started.Reason == "previous_log_lost" {
			return catWaiting
		}
		return catNoResult
	}
	if answerLater(it) {
		if it.Answer.Answer.Decision == "leave" {
			return catLeft
		}
		if st.remaining(it) == 0 && it.open() == nil {
			return catGaveUp
		}
		return catNoResult
	}
	if it.Outcome == nil {
		switch {
		case it.open() != nil || st.remaining(it) > 0:
			return catNoResult
		case it.Unknown && it.Granted == 0:
			return catWaiting
		}
		return catGaveUp
	}
	return map[string]string{"repaired": catRepaired, "no_change": catUnchanged, "needs_owner": catWaiting, "attempts_used": catGaveUp}[it.Outcome.Rec.Outcome]
}

// code renders untrusted text as one code span, which Markdown shows as
// plain characters: no markup, link, image or HTML can start inside it.
func code(s string) string {
	s = strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ").Replace(s)
	if s == "" {
		return "(none)"
	}
	run, longest := 0, 0
	for _, r := range s {
		if r == '`' {
			run++
			longest = max(longest, run)
		} else {
			run = 0
		}
	}
	fence := strings.Repeat("`", longest+1)
	if strings.HasPrefix(s, "`") || strings.HasSuffix(s, "`") || strings.HasPrefix(s, " ") || strings.HasSuffix(s, " ") {
		s = " " + s + " "
	}
	return fence + s + fence
}

func orNone(s *string) string {
	if s == nil {
		return "unknown"
	}
	return *s
}

func statusRank(status string) int {
	if i := slices.Index(statusOrder, status); i >= 0 {
		return i
	}
	return len(statusOrder)
}

func itemNumber(id string) int {
	n, _ := strconv.Atoi(strings.TrimPrefix(id, "item-"))
	return n
}

// entryOfSelected is the item's latest entry, or the packet's fields for an
// item that is not in the log.
func entryOfSelected(x selected) entry {
	if x.it != nil {
		e := x.it.Last
		e.Status, e.WorkID = x.p.Status, x.p.WorkID
		return e
	}
	return entryOf("", x.p, nil)
}

type writer struct{ b strings.Builder }

func (w *writer) line(format string, args ...any) { fmt.Fprintf(&w.b, format+"\n", args...) }

// item writes the facts every item shows.
func (w *writer) item(st *state, e entry, it *itemState) {
	name := "not in the log yet"
	if it != nil {
		name = it.ID
	}
	w.line("- **%s**: %s, scanner status %s", name, code(e.Kind), code(e.Status))
	where := "unknown file"
	if e.Operation.File != nil {
		where = fmt.Sprintf("%s line %d", code(*e.Operation.File), e.Operation.StartLine)
	}
	w.line("  - Where: entry %s, %s", code(entryText(e)), where)
	w.line("  - Scanner build %s, work ID %s", code(orNone(e.Build)), code(e.WorkID))
	if it == nil {
		if st.started.Reason == "previous_log_lost" {
			w.line("  - Attempts: none in this log; attempts before this log are unknown")
		}
		return
	}
	if o := it.Outcome; o != nil {
		w.line("  - What an attacker can still do: %s", code(o.Rec.Reachable))
		w.line("  - Recorded by the %s on branch %s at commit %s", o.By.Role, code(o.By.Branch), code(o.By.Commit))
	}
	attempts := fmt.Sprintf("%d failed of %d allowed", it.Failed, limit)
	if it.Granted > 0 {
		attempts += fmt.Sprintf(", after %d answer(s) of yours that allowed new attempts", it.Granted)
	}
	if it.Unknown {
		attempts += "; attempts before this log are unknown"
	}
	w.line("  - Attempts: %s", attempts)
}

func (st *state) sorted(xs []selected) []selected {
	out := slices.Clone(xs)
	slices.SortStableFunc(out, func(a, b selected) int {
		return cmp.Compare(statusRank(a.p.Status), statusRank(b.p.Status))
	})
	return out
}

func (st *state) render(sel []selected, now time.Time) string {
	w := &writer{}
	w.line("# Security repair report")
	w.line("")
	w.line("Written %s. This report covers %d items that the scanner reported. Nothing here closes an item: each stays open in the scanner until an independent verifier accepts the repair or the reason it was left unchanged.", now.UTC().Format(time.RFC3339), len(sel))
	w.line("")
	start := st.started
	why := "no log existed before"
	if start.Reason == "previous_log_lost" {
		why = "an earlier log existed and was lost"
	}
	w.line("The log began %s because %s. It was started by the %s on branch %s at commit %s.", start.Time, why, start.By.Role, code(start.By.Branch), code(start.By.Commit))
	if start.Reason == "previous_log_lost" {
		w.line("")
		w.line("**The earlier log was lost.** Attempts made before %s are unknown. No item gets a new attempt until you allow it.", start.Time)
	}
	st.renderTotals(w, sel)
	st.renderQuestions(w, sel)
	st.renderGaveUp(w, sel)
	st.renderSafe(w, sel)
	st.renderLeft(w, sel)
	st.renderAnswers(w)
	st.renderEarlier(w, sel)
	st.renderGuidance(w)
	return w.b.String()
}

func (st *state) renderTotals(w *writer, sel []selected) {
	counts, accepted := map[string]int{}, map[string]int{}
	for _, x := range sel {
		counts[x.cat]++
		if x.it != nil {
			if ok, _ := x.it.latestVerified(); ok {
				accepted[x.cat]++
			}
		}
	}
	w.line("")
	w.line("## 1. Totals")
	w.line("")
	w.line("| Result | Items | Accepted by an independent verifier |")
	w.line("| --- | --- | --- |")
	for _, c := range categoryWords {
		verified := ""
		if c.key == catRepaired || c.key == catUnchanged {
			verified = strconv.Itoa(accepted[c.key])
		}
		w.line("| %s | %d | %s |", c.words, counts[c.key], verified)
	}
	w.line("| Total | %d | |", len(sel))
}

func (st *state) section(w *writer, title, empty string, xs []selected, extra func(selected)) {
	w.line("")
	w.line("## %s", title)
	w.line("")
	if len(xs) == 0 {
		w.line("%s", empty)
		return
	}
	for _, x := range st.sorted(xs) {
		w.item(st, entryOfSelected(x), x.it)
		extra(x)
	}
}

func filter(sel []selected, cats ...string) []selected {
	var out []selected
	for _, x := range sel {
		if slices.Contains(cats, x.cat) {
			out = append(out, x)
		}
	}
	return out
}

func (st *state) renderQuestions(w *writer, sel []selected) {
	st.section(w, "2. Questions for you", "No question is waiting.", filter(sel, catWaiting), func(x selected) {
		if x.it == nil || x.it.Outcome == nil || x.it.Outcome.Rec.Outcome != "needs_owner" {
			w.line("  - Question: earlier attempts on this item are unknown because the log was lost. May agents try again?")
			w.line("  - Now: agents leave this item alone until you answer.")
			return
		}
		o := x.it.Outcome.Rec
		w.line("  - Question: %s", code(o.Question))
		for _, opt := range o.Options {
			w.line("  - Option: %s", code(opt))
		}
		w.line("  - Recommended: %s", code(o.Recommendation))
		w.line("  - Now: agents leave this item alone until you answer. The protection that was proven stays in place.")
	})
}

func (st *state) renderGaveUp(w *writer, sel []selected) {
	st.section(w, "3. Gave up after three attempts", "No item reached the limit.", filter(sel, catGaveUp), func(x selected) {
		for n, a := range x.it.Attempts {
			d := a.Detail
			if d == nil {
				w.line("  - Attempt %d (log line %d): %s, approach %s", n+1, a.ID, a.Result, code(a.Approach))
				continue
			}
			disputed := ""
			if a.Disputed {
				disputed = " (the verifier disagreed with its pass)"
			}
			w.line("  - Attempt %d (log line %d): %s%s. Approach %s; changed %s; test %s", n+1, a.ID, a.Result, disputed, code(d.Approach), code(d.Changed), code(d.Test))
		}
	})
}

func (st *state) renderSafe(w *writer, sel []selected) {
	var verified, claimed []selected
	for _, x := range filter(sel, catRepaired, catUnchanged) {
		if ok, _ := x.it.latestVerified(); ok {
			verified = append(verified, x)
		} else {
			claimed = append(claimed, x)
		}
	}
	extra := func(x selected) {
		o := x.it.Outcome.Rec
		label := "Left unchanged: the code was found safe"
		if o.Outcome == "repaired" {
			label = "Repaired"
			if *o.StillReported {
				label += "; the scanner still reports it"
			}
		}
		w.line("  - %s", label)
		for _, l := range o.Evidence.Lines {
			w.line("  - Protective line in %s: %s", code(l.File), code(l.Text))
		}
		for _, test := range o.Evidence.Tests {
			w.line("  - Test that shows it: %s", code(test))
		}
		for _, c := range o.Callers {
			w.line("  - Caller %s: can a plain value reach more than it should? %s, because %s", code(c.Caller), c.Reach, code(c.Evidence))
		}
	}
	st.section(w, "4. Safe according to the verifier", "No item has an accepted verification.", verified, extra)
	st.section(w, "4b. Safe according to the agent, not yet verified", "No unverified claim.", claimed, extra)
}

func (st *state) renderLeft(w *writer, sel []selected) {
	st.section(w, "5. Left by your decision", "You left no item as it is.", filter(sel, catLeft), func(x selected) {
		a := x.it.Answer.Answer
		w.line("  - Your words: %s (entered by %s)", code(a.Words), code(a.EnteredBy))
	})
}

func (st *state) renderAnswers(w *writer) {
	w.line("")
	w.line("## 6. Answers since the last report, and items called different")
	w.line("")
	n := 0
	for _, l := range st.answers {
		if l.Seq <= st.reported {
			continue
		}
		var ids []string
		for _, e := range l.Items {
			ids = append(ids, e.Item)
		}
		w.line("- Answer %s for %s: %s, entered by %s", code(l.Answer.Decision), strings.Join(ids, ", "), code(l.Answer.Words), code(l.Answer.EnteredBy))
		n++
	}
	for _, id := range st.order {
		for _, l := range st.items[id].Different {
			w.line("- %s was called a different item from %s: %s", id, strings.Join(l.Match.Declined, ", "), code(l.Match.Reason))
			n++
		}
	}
	if n == 0 {
		w.line("No new answer, and no item was called different from an earlier one.")
	}
}

func (st *state) renderEarlier(w *writer, sel []selected) {
	in := map[string]bool{}
	for _, x := range sel {
		if x.it != nil {
			in[x.it.ID] = true
		}
	}
	var rest []*itemState
	for _, id := range st.order {
		if !in[id] {
			rest = append(rest, st.items[id])
		}
	}
	slices.SortStableFunc(rest, func(a, b *itemState) int {
		va, _ := a.latestVerified()
		vb, _ := b.latestVerified()
		return cmp.Or(cmp.Compare(boolInt(va), boolInt(vb)), cmp.Compare(statusRank(a.Last.Status), statusRank(b.Last.Status)))
	})
	w.line("")
	w.line("## 7. Earlier items not in this report")
	w.line("")
	if len(rest) == 0 {
		w.line("Every item of the log is in this report.")
		return
	}
	w.line("No selected scan result matches these items. A weakness the scanner stopped reporting after an incomplete repair stays visible here. Items without an accepted verification come first.")
	w.line("")
	for _, it := range rest {
		w.item(st, it.Last, it)
		last := "none"
		if it.Outcome != nil {
			last = it.Outcome.Rec.Outcome
		}
		ok, _ := it.latestVerified()
		w.line("  - Last outcome %s; verified: %v", last, ok)
	}
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func (st *state) renderGuidance(w *writer) {
	w.line("")
	w.line("## 8. Guidance that did not help")
	w.line("")
	w.line("For the Zazzles maintainers. Sending this section anywhere is your choice.")
	w.line("")
	n := 0
	for _, id := range st.order {
		for _, l := range st.items[id].Notes {
			w.line("- Strategy gap on %s (%s): %s", id, code(l.Items[0].Kind), code(l.Note.Text))
			n++
		}
	}
	for _, id := range st.order {
		it := st.items[id]
		if it.Outcome == nil || it.Outcome.Rec.Outcome != "no_change" {
			continue
		}
		w.line("- Found safe: %s %s, strategy %s, model answers %s", id, code(it.Last.Kind), code(compact(it.Last.Strategy)), code(compact(it.Last.ModelAnswers)))
		n++
	}
	if n == 0 {
		w.line("No strategy gap was noted and no item was found safe.")
	}
}

func compact(raw json.RawMessage) string {
	var v any
	if json.Unmarshal(raw, &v) != nil || v == nil {
		return "none"
	}
	out, _ := json.Marshal(v)
	return string(out)
}
