package judge

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// A call gets the request value, or the object that holds it, and the scanner did not
// follow what the call does with it: folder.mkdir() as well as check(name). Such a helper is
// a limit of the scanner, not a reason to keep the record from the model. The record is sent,
// the request names the calls, and one more question asks what they let through. An unsafe
// answer stands when they let an unsafe value through. Nothing is Protected, because the
// scanner did not verify what the helper does.
//
// For the reader of a new language (Java and Go are planned): this file and the gate need no
// change. The reader has to
//
//   - record the gap input_helper_unresolved in Completeness.Blockers, with At on the whole
//     call, for each call that gets the request value and that it could not follow;
//   - add the helpers that it did follow to the context, as helper_definition evidence, so
//     that the model sees their code;
//   - get a definition pattern in snapshot.definitions (followup.go) and its imports and
//     constructors in called_code.go, when the source of a helper that was not followed
//     should be sent too. Without them the limit stays.

// unreadHelperGap is the kind of the gap that every language reader records for such a call.
const unreadHelperGap = "input_helper_unresolved"

// The context evidence that attachUnreadHelpers adds to a record before it is sent.
const (
	unreadHelperCall       = "unread_helper_call"
	unreadHelperDefinition = "unread_helper_definition"
)

const maxUnreadHelpers = 6

// unreadHelpers returns the helper gaps that would fix the outcome of a record. A helper on
// the path of an operand is not one: the path families judge it already.
func unreadHelpers(u analysis.CandidateUse) []analysis.Gap {
	var out []analysis.Gap
	for _, g := range outcomeBlockers(u) {
		if g.Kind == unreadHelperGap {
			out = append(out, g)
		}
	}
	return out
}

// attachUnreadHelpers adds to each record that is sent with an unread helper the calls that
// were not read and, when the project defines what is called exactly once, its source. The
// evidence is saved with the record, so a replay builds the same request.
func attachUnreadHelpers(ctx context.Context, report *analysis.AnalysisReport, opts ScheduleOptions) {
	var snap *snapshot
	for i := range report.Uses {
		u := &report.Uses[i]
		gaps := unreadHelpers(*u)
		if len(gaps) == 0 || !AssessableUse(*u) || slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool { return e.Kind == unreadHelperCall }) {
			continue
		}
		if _, excluded := familyExclusion(*u, opts); excluded {
			continue
		}
		if _, fixed := sendGate(*u, opts); fixed {
			continue
		}
		if snap == nil {
			snap = newSnapshot(report, analysis.InputRecorderFromContext(ctx))
		}
		// A new slice: records of one entry can share the array of their context.
		u.Context = slices.Clone(u.Context)
		for _, g := range gaps[:min(len(gaps), maxUnreadHelpers)] {
			call, ok := snap.at(g.At)
			if !ok {
				continue
			}
			u.Context = append(u.Context, call)
			def, ok := snap.calledCode(calleeOf(call.Text), g.At.File)
			if !ok || shows(u.Context, def.Span) {
				continue
			}
			def.Kind, def.ModelText = unreadHelperDefinition, analysis.MaskComments(def.Span.File, def.Text)
			u.Context = append(u.Context, def)
		}
	}
}

// lookedUp reports a helper whose source was already looked up for this request, so that a
// follow-up does not ask for it again.
func lookedUp(u analysis.CandidateUse, g analysis.Gap) bool {
	return slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool { return e.Kind == unreadHelperCall && e.Span == g.At })
}

// calleeOf returns what a call calls: the text before its last argument list.
func calleeOf(call string) string {
	call = strings.TrimSpace(call)
	depth := 0
	for i := len(call) - 1; i >= 0; i-- {
		switch call[i] {
		case ')':
			depth++
		case '(':
			if depth--; depth == 0 {
				return strings.Join(strings.Fields(call[:i]), " ")
			}
		}
	}
	name, _, _ := strings.Cut(call, "(")
	return strings.Join(strings.Fields(name), " ")
}

// shows reports that evidence other than a gap or a call shows these lines already.
func shows(items []analysis.Evidence, at analysis.Span) bool {
	return slices.ContainsFunc(items, func(e analysis.Evidence) bool {
		return e.Span.File == at.File && e.Span.StartByte <= at.StartByte+len(" ") && e.Span.EndByte >= at.EndByte ||
			e.Span.File == at.File && e.Kind == "helper_definition" && e.Span.StartLine == at.StartLine
	})
}

// at returns the source of a span of a scanned file, as evidence of an unread call.
func (s *snapshot) at(span analysis.Span) (analysis.Evidence, bool) {
	for _, f := range s.files {
		if f.path == span.File && span.StartByte >= 0 && span.StartByte < span.EndByte && span.EndByte <= len(f.src) {
			text := string(f.src[span.StartByte:span.EndByte])
			return analysis.Evidence{Kind: unreadHelperCall, Text: text, ModelText: analysis.MaskComments(span.File, text), Span: span, SHA256: f.sha}, true
		}
	}
	return analysis.Evidence{}, false
}

const unreadHelpersNote = "Calls of this code that receive the request value, or an object that holds it, and that the scanner did not follow. source names the lines that define the called function, or its class, when the request shows them."

const unreadQuestion = analysispacks.UnreadCallsQuestion

// unreadUnresolved is the gap of a finding whose unread calls were not shown to let an
// unsafe value through.
const unreadUnresolved = "unread_call_unresolved"

// asksUnreadCalls reports a record whose request names unread calls.
func asksUnreadCalls(use analysis.CandidateUse) bool {
	return len(unreadHelpers(use)) > 0 && slices.ContainsFunc(use.Context, func(e analysis.Evidence) bool { return e.Kind == unreadHelperCall })
}

// withUnreadQuestion names the calls in a finished request and asks what they let through.
// Other requests keep their bytes.
func (c *Client) withUnreadQuestion(payload []byte, use analysis.CandidateUse) ([]byte, error) {
	if !asksUnreadCalls(use) {
		return payload, nil
	}
	calls := []map[string]string{}
	for i, e := range use.Context {
		if e.Kind != unreadHelperCall {
			continue
		}
		call := map[string]string{"calls": calleeOf(e.ModelText), "at": fmt.Sprintf("%s:%d", e.Span.File, e.Span.StartLine)}
		if i+1 < len(use.Context) && use.Context[i+1].Kind == unreadHelperDefinition {
			d := use.Context[i+1].Span
			call["source"] = fmt.Sprintf("%s:%d", d.File, d.StartLine)
		}
		calls = append(calls, call)
	}
	facts := map[string]any{"note": unreadHelpersNote, "calls": calls}
	return c.withQuestion(payload, "unread_helpers", facts, unreadQuestion, analysispacks.UnreadCallsInstructions, analysispacks.UnreadCallsChoices())
}

// unreadResolution records the answer. It cites nothing.
func (c *Client) unreadResolution(use analysis.CandidateUse, data []byte, answers map[string]string, model string) []analysis.Resolution {
	if !asksUnreadCalls(use) {
		return nil
	}
	return c.plainResolution(unreadQuestion, analysispacks.UnreadCallsVersion, data, answers, model)
}

// applyUnreadCalls runs after the policy of the family and only lowers its result. A finding
// stands when the calls leave the value alone, or when their shown code still lets an unsafe one
// through. Every other
// answer, and none, gives Review with the calls named: nothing is Protected or closed.
func applyUnreadCalls(use analysis.CandidateUse, a *analysis.Assessment) {
	helpers := unreadHelpers(use)
	if a.FindingStatus != "confirmed_vulnerability" || len(helpers) == 0 {
		return
	}
	detail := "It is not known what a call that receives the request value lets through"
	for _, r := range a.Resolutions {
		if r.Question != unreadQuestion {
			continue
		}
		switch r.Answer {
		case analysispacks.CallsLeaveValue:
			return
		case analysispacks.CallsStillUnsafe:
			// The answer says that shown code establishes it. Without code it is a guess about a
			// function that does check the value.
			if slices.ContainsFunc(use.Context, func(e analysis.Evidence) bool { return e.Kind == unreadHelperDefinition }) {
				return
			}
			detail = "The model answered that a call checks the request value but lets unsafe ones through, and the code of the call was not in the request"
		case analysispacks.CallsMakeSafe:
			detail = "The model answered that a call which receives the request value lets only safe values through; the scanner did not verify it"
		}
	}
	a.FindingStatus, a.Protection, a.Reason = "needs_evidence", "uncertain", detail+"."
	for _, g := range helpers {
		a.BlockingGaps = append(a.BlockingGaps, analysis.Gap{Kind: unreadUnresolved, Detail: detail, At: g.At})
	}
}
