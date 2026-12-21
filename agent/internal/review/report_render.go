package review

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

type writer struct{ b strings.Builder }

func (w *writer) line(format string, args ...any) { fmt.Fprintf(&w.b, format+"\n", args...) }

var decisionWords = map[string]string{"change": "change it", "leave": "leave it as it is", "more_attempts": "allow three more attempts"}

func whoText(b by) string {
	who := "the " + b.Role
	if b.Name != "" {
		who += " " + code(b.Name)
	}
	return fmt.Sprintf("%s on branch %s at commit %s", who, code(b.Branch), code(b.Commit))
}

// item writes the facts every row shows, from its own scan result and the log.
func (st *state) block(w *writer, x selected) {
	e := entryOf("", x.p, nil)
	name := "not in the log yet"
	if x.it != nil {
		name = x.it.ID
	}
	w.line("- **%s**: %s. Scanner status: %s.", name, title(e), statusText(e.Status))
	where := "file unknown"
	if e.Operation.File != nil {
		where = fmt.Sprintf("file %s line %d", code(*e.Operation.File), e.Operation.StartLine)
	}
	w.line("  - Where: %s, %s", code(entryText(e)), where)
	if x.it != nil && !x.matched {
		w.line("  - Not matched to a result of this scan; the facts are from the item's last log entry (section 10).")
	}
	if it := x.it; it != nil {
		// The history keeps the status that an outcome was recorded under.
		if o := it.Outcome; o != nil && o.Status != e.Status {
			w.line("  - Scanner status when its latest outcome was recorded: %s.", statusText(o.Status))
		}
		left := st.remaining(it)
		w.line("  - Failed attempts: %d in total, %d more allowed now", it.TotalFailed, left)
		if it.Unknown {
			w.line("  - Attempts made before this log began are unknown.")
		}
		for _, a := range it.Answers {
			w.line("  - Your answer of %s: %s (%s), entered by %s", a.Time, code(a.Answer.Words), decisionWords[a.Answer.Decision], code(a.Answer.EnteredBy))
		}
		for _, r := range it.Rejections {
			w.line("  - Rejected on %s by %s: %s", r.Time, whoText(*r.By), code(r.Verified.Reason))
			if files := unlisted(&r); files != "" {
				w.line("  - **Changed files that no attempt names:** %s", files)
			}
		}
		if files := it.files(); len(files) > 0 {
			var names []string
			for _, f := range files {
				names = append(names, code(f))
			}
			w.line("  - Files its attempts named: %s", strings.Join(names, ", "))
		}
	} else if st.lost() {
		w.line("  - Attempts made before this log began are unknown.")
	}
	ref := fmt.Sprintf("  - Reference: kind %s, status %s, work ID %s", code(e.Kind), code(e.Status), code(e.WorkID))
	if e.Build != nil {
		ref += ", scanner " + code(*e.Build)
	}
	w.line("%s", ref)
}

func (st *state) section(w *writer, title, empty string, xs []selected, extra func(selected)) {
	w.line("")
	w.line("## %s", title)
	w.line("")
	if len(xs) == 0 {
		w.line("%s", empty)
		return
	}
	xs = slices.Clone(xs)
	slices.SortStableFunc(xs, func(a, b selected) int { return cmp.Compare(statusRank(a.p.Status), statusRank(b.p.Status)) })
	for _, x := range xs {
		st.block(w, x)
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

func count(sel []selected, cats ...string) int { return len(filter(sel, cats...)) }

func (st *state) render(sel []selected, now time.Time) string {
	w := &writer{}
	w.line("# Security repair report")
	w.line("")
	st.renderOpening(w, sel)
	w.line("")
	start := st.started
	why := "no log existed before"
	if st.lost() {
		why = "an earlier log existed and was lost"
	}
	w.line("Written %s. The log %s began %s in %s because %s; %s started it.", now.UTC().Format(time.RFC3339), code(start.LogID), start.Time, code(start.Dir), why, whoText(*start.By))
	for _, l := range st.events {
		switch l.Event {
		case eventMoved:
			w.line("")
			w.line("On %s the log was moved from %s to %s by %s: %s", l.Time, code(l.From), code(l.Dir), whoText(*l.By), code(l.Reason))
		case eventUnfinished:
			w.line("")
			w.line("On %s a write that a crash left unfinished (%d bytes) was removed. No command had reported it, so nothing that was counted was lost.", l.Time, l.Bytes)
		}
	}
	if st.lost() {
		w.line("")
		w.line("**The earlier log was lost.** Attempts made before %s are unknown. No item gets a new attempt until you allow it.", start.Time)
	}
	st.renderTotals(w, sel)
	st.renderQuestions(w, sel)
	st.renderGaveUp(w, sel)
	st.renderRejected(w, sel)
	st.renderSafe(w, sel)
	st.section(w, "7. Left by your decision", "You left no item as it is.", filter(sel, catLeft), func(selected) {})
	st.renderNoResult(w, sel)
	st.renderDecisions(w)
	st.renderEarlier(w, sel)
	st.renderGuidance(w)
	return w.b.String()
}

func (st *state) renderTotals(w *writer, sel []selected) {
	w.line("")
	w.line("## 1. Totals")
	w.line("")
	w.line("| Result | Items | Accepted by an independent verifier |")
	w.line("| --- | --- | --- |")
	for _, c := range categoryWords {
		verified := "-"
		if c.key == catRepaired || c.key == catUnchanged {
			n := 0
			for _, x := range filter(sel, c.key) {
				if x.it.accepted() {
					n++
				}
			}
			verified = strconv.Itoa(n)
		}
		w.line("| %s | %d | %s |", c.words, count(sel, c.key), verified)
	}
	w.line("| Total | %d | - |", len(sel))
}

func (st *state) renderQuestions(w *writer, sel []selected) {
	lost := filter(sel, catLost)
	questions := filter(sel, catQuestion)
	w.line("")
	w.line("## 2. Questions for you")
	w.line("")
	if len(lost)+len(questions) == 0 {
		w.line("No question is waiting.")
	}
	if len(lost) > 0 {
		var names []string
		for _, x := range lost {
			if x.it != nil {
				names = append(names, x.it.ID)
			} else {
				names = append(names, "work ID "+code(x.p.WorkID))
			}
		}
		w.line("- **The earlier log was lost.** Attempts on %d items before %s are unknown: %s. May agents try again on them? One answer covers every item of this log, also items found later.", len(lost), st.started.Time, strings.Join(names, ", "))
		w.line("  - Now: agents leave these items alone until you answer.")
	}
	for _, x := range questions {
		st.block(w, x)
		o := x.it.live().Rec
		w.line("  - Question: %s", code(o.Question))
		for _, opt := range o.Options {
			w.line("  - Option: %s", code(opt))
		}
		w.line("  - Recommended: %s", code(o.Recommendation))
		w.line("  - What an attacker can still do: %s", code(o.Reachable))
		w.line("  - Now: agents leave this item alone until you answer. What was proven stays in place.")
	}
}

func (st *state) renderGaveUp(w *writer, sel []selected) {
	st.section(w, "3. Gave up after three failed attempts: waiting for your answer", "No item reached the limit.", filter(sel, catGaveUp), func(x selected) {
		for n, a := range x.it.Attempts {
			if d := a.Detail; d != nil {
				disputed := ""
				if a.Disputed {
					disputed = ", rejected by the verifier after it passed"
				}
				w.line("  - Attempt %d: %s%s. Approach %s; changed %s; test %s", n+1, a.Result, disputed, code(d.Approach), code(d.Changed), code(d.Test))
			}
		}
		if o := x.it.live(); o != nil {
			w.line("  - What an attacker can still do: %s", code(o.Rec.Reachable))
		}
		w.line("  - Now: agents leave this item alone. Answer to allow three more attempts, to have it changed another way, or to leave it.")
	})
}

func (st *state) renderRejected(w *writer, sel []selected) {
	st.section(w, "4. Rejected by the verifier", "The verifier rejected no item.", filter(sel, catRejected, catReclaimed), func(x selected) {
		it := x.it
		if x.cat == catReclaimed {
			o := it.live()
			w.line("  - Claimed again: %s recorded by %s after the rejection, without a new attempt or as no_change again. It is not done until a verifier accepts it.", code(o.Rec.Outcome), whoText(o.By))
			return
		}
		w.line("  - Now: an agent proves the item again; a code change starts a new attempt.")
	})
}

func (st *state) renderSafe(w *writer, sel []selected) {
	var verified, claimed []selected
	for _, x := range filter(sel, catRepaired, catUnchanged) {
		if x.it.accepted() {
			verified = append(verified, x)
		} else {
			claimed = append(claimed, x)
		}
	}
	extra := func(x selected) {
		it := x.it
		o := it.live()
		label := "Left unchanged: the code was found safe"
		if o.Rec.Outcome == "repaired" {
			label = "Repaired"
			if *o.Rec.StillReported {
				label += "; the scanner still reports it"
			}
		}
		w.line("  - %s, recorded by %s", label, whoText(o.By))
		w.line("  - What an attacker can still do: %s", code(o.Rec.Reachable))
		for _, l := range o.Rec.Evidence.Lines {
			w.line("  - Protective line in %s: %s", code(l.File), code(l.Text))
		}
		for _, test := range o.Rec.Evidence.Tests {
			w.line("  - Test that shows it: %s", code(test))
		}
		for _, c := range o.Rec.Callers {
			w.line("  - Caller %s: can a plain value reach more than it should? %s, because %s", code(c.Caller), c.Reach, code(c.Evidence))
		}
		if o.Rec.Outcome == "no_change" {
			changed := 0
			for _, a := range it.Attempts {
				if a.ID < o.Seq && a.Detail != nil {
					changed++
				}
			}
			if changed > 0 {
				w.line("  - **Note:** earlier attempts on this item changed code (%d). Check that those changes were undone or are intended.", changed)
			}
		}
		if it.accepted() {
			v := it.Verified
			w.line("  - Accepted by %s: %s", whoText(*v.By), code(v.Verified.Reason))
			if files := unlisted(v); files != "" {
				w.line("  - **Changed files that no attempt names:** %s", files)
			}
			if v.By.Name == "" || o.By.Name == "" {
				w.line("  - The names of the verifier and the engineer were not both given, so this does not show that someone else checked it.")
			}
		}
	}
	st.section(w, "5. Safe according to the verifier", "No item has an accepted verification.", verified, extra)
	st.section(w, "6. Safe according to the agent, not yet verified", "No unverified claim.", claimed, extra)
}

func (st *state) renderNoResult(w *writer, sel []selected) {
	st.section(w, "8. No result yet", "Every item has a result.", filter(sel, catNoResult, catPossible), func(x selected) {
		it := x.it
		switch {
		case it == nil && len(x.possible) > 0:
			var ids []string
			for _, c := range x.possible {
				ids = append(ids, c.ID)
			}
			w.line("  - May be the same weakness as %s; an agent has not decided yet. It is counted in its own row, not as a new weakness; the person who runs the repairs settles this before the report.", strings.Join(ids, ", "))
		case it == nil:
			w.line("  - Not started.")
		case it.open() != nil:
			w.line("  - Attempt open since log line %d. If no one works on it, the person who runs the repairs ends it as failed.", it.open().ID)
		case it.Superseded == supersededAnswer:
			w.line("  - Reopened by your answer.")
		case it.Superseded != "":
			w.line("  - Its earlier result no longer stands: %s.", it.Superseded)
		case len(it.Attempts) == 0:
			w.line("  - Not started.")
		default:
			w.line("  - Not finished.")
		}
	})
}

func (st *state) renderDecisions(w *writer) {
	w.line("")
	w.line("## 9. Answers since the last report, and decisions about earlier items")
	w.line("")
	n := 0
	for _, l := range st.answers {
		if l.Seq <= st.reported {
			continue
		}
		target := ""
		if l.Scope == "log" {
			target = "the lost-log question about the scan whose results file has digest " + code(l.Scan[:12])
			if l.Answer.Decision == "more_attempts" {
				target += ", and findings that appear later"
			}
		}
		if l.Scope == "" {
			var ids []string
			for _, e := range l.Items {
				ids = append(ids, e.Item)
			}
			target = strings.Join(ids, ", ")
		}
		w.line("- Your answer of %s for %s: %s (%s), entered by %s", l.Time, target, code(l.Answer.Words), decisionWords[l.Answer.Decision], code(l.Answer.EnteredBy))
		n++
	}
	for _, id := range st.order {
		for _, l := range st.items[id].Matches {
			m := l.Match
			switch {
			case m.Corrects != "":
				w.line("- %s was first joined to %s and is its own item now, by %s: %s", id, m.Corrects, whoText(*l.By), code(m.Reason))
			case m.Auto:
				w.line("- %s was taken as another item than %s by the tool, when %s used it: %s", id, strings.Join(m.Declined, ", "), whoText(*l.By), plain(m.Reason))
			case m.Different:
				w.line("- %s was called a different item from %s by %s: %s", id, strings.Join(m.Declined, ", "), whoText(*l.By), code(m.Reason))
			default:
				w.line("- A later scan result, work ID %s, was called the same item as %s by %s.", code(l.Items[0].WorkID), id, whoText(*l.By))
			}
			n++
		}
	}
	if n == 0 {
		w.line("No new answer and no decision about an earlier item.")
	}
}

func (st *state) renderEarlier(w *writer, sel []selected) {
	var ids []string
	for _, x := range sel {
		if x.it != nil && !x.matched {
			ids = append(ids, x.it.ID)
		}
	}
	w.line("")
	w.line("## 10. Items not matched to a result of this scan")
	w.line("")
	if len(ids) == 0 {
		w.line("Every item of the log matched a selected scan result.")
		return
	}
	w.line("%s are shown in their sections from the log alone. The scanner may no longer report them, for example after a repair that is complete or one that only hides the weakness; their result may not have been selected; or a scan result of section 8 may be one of them. Only an independent verifier closes an item.", strings.Join(ids, ", "))
}

func unlisted(v *line) string {
	var names []string
	for _, f := range v.Verified.UnlistedFiles {
		names = append(names, code(f))
	}
	return strings.Join(names, ", ")
}

func (st *state) renderGuidance(w *writer) {
	w.line("")
	w.line("## 11. Guidance that did not help")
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
		if o := it.live(); o == nil || o.Rec.Outcome != "no_change" {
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

// many writes a count with the singular or plural noun.
func many(n int, one, more string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, more)
}

// joinParts joins parts as "a", "a and b" or "a, b and c".
func joinParts(parts []string) string {
	if len(parts) < 2 {
		return strings.Join(parts, "")
	}
	return strings.Join(parts[:len(parts)-1], ", ") + " and " + parts[len(parts)-1]
}

// resultText counts the repaired and the safe rows that keep holds for, such
// as "2 repaired and 1 found safe", or "" when there are none.
func resultText(repaired, safe []selected, keep func(selected) bool) string {
	n := func(rows []selected) (n int) {
		for _, x := range rows {
			if keep(x) {
				n++
			}
		}
		return n
	}
	var parts []string
	if c := n(repaired); c > 0 {
		parts = append(parts, fmt.Sprintf("%d repaired", c))
	}
	if c := n(safe); c > 0 {
		parts = append(parts, fmt.Sprintf("%d found safe", c))
	}
	return joinParts(parts)
}

// renderOpening writes the four plain lines for an owner who reads nothing
// else: what needs them, what is open, what is done and how to answer.
func (st *state) renderOpening(w *writer, sel []selected) {
	asked, gaveUp := count(sel, catQuestion, catLost), count(sel, catGaveUp)
	if waiting := asked + gaveUp; waiting == 0 {
		w.line("- **Needs you:** Nothing waits for you.")
	} else {
		where := "section 2"
		switch {
		case asked == 0:
			where = "section 3"
		case gaveUp > 0:
			where = "sections 2 and 3"
		}
		verb := " waits"
		if waiting != 1 {
			verb = " wait"
		}
		w.line("- **Needs you:** %s%s for your answer (%s).", many(waiting, "item", "items"), verb, where)
	}
	var open []string
	if n := count(sel, catRejected); n > 0 {
		open = append(open, many(n, "item was rejected by the verifier and is to be done again", "items were rejected by the verifier and are to be done again"))
	}
	if n := count(sel, catReclaimed); n > 0 {
		open = append(open, many(n, "item was rejected and claimed again, not yet verified", "items were rejected and claimed again, not yet verified"))
	}
	if n := count(sel, catNoResult); n > 0 {
		open = append(open, many(n, "item has no result yet", "items have no result yet"))
	}
	if n := count(sel, catPossible); n > 0 {
		open = append(open, many(n, "scan result is still to be matched to an earlier item", "scan results are still to be matched to earlier items"))
	}
	// Only a verifier's acceptance or the owner's decision ends an item, so an
	// agent's own claim is open and never done.
	claimed := func(x selected) bool { return !x.it.accepted() }
	if text := resultText(filter(sel, catRepaired), filter(sel, catUnchanged), claimed); text != "" {
		open = append(open, text+" by an agent, waiting for an independent verifier")
	}
	if len(open) == 0 {
		w.line("- **Still open:** Nothing else is open.")
	} else {
		w.line("- **Still open:** %s.", strings.Join(open, "; "))
	}
	var done []string
	accepted := func(x selected) bool { return x.it.accepted() }
	if text := resultText(filter(sel, catRepaired), filter(sel, catUnchanged), accepted); text != "" {
		done = append(done, text+", accepted by an independent verifier")
	}
	if n := count(sel, catLeft); n > 0 {
		done = append(done, many(n, "item left as it is by your decision", "items left as they are by your decision"))
	}
	if len(done) == 0 {
		w.line("- **Done:** Nothing is done yet.")
	} else {
		w.line("- **Done:** %s.", strings.Join(done, "; "))
	}
	if asked+gaveUp > 0 {
		w.line("- **How to answer:** reply to the person or agent who runs the repairs, with the item number and your decision: change it, leave it as it is, or allow three more attempts.")
	}
	w.line("")
	w.line("The scanner keeps reporting every item until an independent verifier accepts it.")
}
