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
// What a reader records about such a call, and what the reader of a new language (Java and Go
// are planned) has to fill in, is described at analysis.UnreadCall. This file and the gate need
// no change for it, and they guess nothing from the text of the code.
//
// A reader also adds the helpers that it did follow to the context, as helper_definition
// evidence, so that the model sees their code.

const unreadHelperGap = analysis.UnreadCallGap

// The context evidence that attachUnreadHelpers adds to a record before it is sent.
const (
	unreadHelperCall       = "unread_helper_call"
	unreadHelperStatement  = "unread_helper_statement"  // a call whose result is not used
	unreadHelperDefinition = "unread_helper_definition" // the code of the call before it
	unreadHelperAround     = "unread_helper_around"     // a call that only gets the result of the operation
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

// callsBefore returns the unread helpers that can matter to the operation. A call that only
// gets the result of the operation, as one that sends it, runs after it.
func callsBefore(u analysis.CandidateUse) []analysis.Gap {
	return slices.DeleteFunc(unreadHelpers(u), func(g analysis.Gap) bool {
		return slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool { return e.Kind == unreadHelperAround && e.Span == g.At })
	})
}

func isUnreadCall(e analysis.Evidence) bool {
	return e.Kind == unreadHelperCall || e.Kind == unreadHelperStatement
}

// judgedApart is the record as its request states it. A question of its own asks about the
// unread helpers, so they are no blockers there: the instructions say that nothing can fill
// a blocker, and the model would answer unknown to every other question.
func judgedApart(u analysis.CandidateUse) analysis.CandidateUse {
	helpers := unreadHelpers(u)
	if len(helpers) == 0 || len(callsBefore(u)) > 0 && !asksUnreadCalls(u) {
		return u
	}
	u.Context = slices.DeleteFunc(slices.Clone(u.Context), func(e analysis.Evidence) bool { return e.Kind == unreadHelperAround })
	c := *u.Completeness
	c.Blockers = slices.DeleteFunc(slices.Clone(c.Blockers), func(g analysis.Gap) bool { return slices.Contains(helpers, g) })
	c.Coverage = append(slices.Clone(c.Coverage), helpers...)
	u.Completeness = &c
	return u
}

// attachUnreadHelpers adds to each record that is sent with an unread helper the calls that were
// not read, with the code that the reader found for them. The evidence is saved with the
// record, so a replay builds the same request and applies the same policy.
func attachUnreadHelpers(ctx context.Context, report *analysis.AnalysisReport, opts ScheduleOptions) {
	var snap *snapshot
	for i := range report.Uses {
		u := &report.Uses[i]
		gaps := unreadHelpers(*u)
		if len(gaps) == 0 || !AssessableUse(*u) || slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool { return isUnreadCall(e) || e.Kind == unreadHelperAround }) {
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
		named, around := []analysis.Evidence{}, []analysis.Evidence{}
		calls := 0
		for _, g := range gaps {
			call, ok := snap.at(g.At)
			if !ok {
				continue
			}
			facts := report.UnreadCalls[g.At]
			if slices.Contains(facts.Receives, u.Sink.Span) {
				call.Kind = unreadHelperAround
				around = append(around, call)
				continue
			}
			if calls++; calls > maxUnreadHelpers {
				continue
			}
			if facts.ResultUnused {
				call.Kind = unreadHelperStatement
			}
			named = append(named, call)
			if facts.Definition != nil {
				def := *facts.Definition
				def.Kind = unreadHelperDefinition
				named = append(named, def)
			}
		}
		// A new slice: records of one entry can share the array of their context.
		u.Context = slices.Concat(u.Context, named, around)
	}
}

// lookedUp reports a helper whose source was already looked up for this request, so that a
// follow-up does not ask for it again.
func lookedUp(u analysis.CandidateUse, g analysis.Gap) bool {
	return slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool { return isUnreadCall(e) && e.Span == g.At })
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

const unreadHelpersNote = "Calls of this code that receive the request value, or an object that holds it, and that the scanner did not follow. source names the lines that define the called function, or its class, when the request shows them. result says not_used when nothing reads what the call returns. The other questions are answered as if these calls were absent: resolve_unread_calls alone judges them."

const unreadQuestion = analysispacks.UnreadCallsQuestion

// unreadUnresolved is the gap of a finding whose unread calls were not shown to let an
// unsafe value through.
const unreadUnresolved = "unread_call_unresolved"

// asksUnreadCalls reports a record whose request names unread calls.
func asksUnreadCalls(use analysis.CandidateUse) bool {
	return len(callsBefore(use)) > 0 && slices.ContainsFunc(use.Context, isUnreadCall)
}

// withUnreadQuestion names the calls in a finished request and asks what they let through.
// Other requests keep their bytes.
func (c *Client) withUnreadQuestion(payload []byte, use analysis.CandidateUse) ([]byte, error) {
	if !asksUnreadCalls(use) {
		return payload, nil
	}
	calls := []map[string]string{}
	for _, e := range use.Context {
		if !isUnreadCall(e) {
			continue
		}
		call := map[string]string{"calls": calleeOf(e.ModelText), "at": fmt.Sprintf("%s:%d", e.Span.File, e.Span.StartLine)}
		if e.Kind == unreadHelperStatement {
			call["result"] = "not_used"
		}
		if d, ok := unreadDefinition(use, e); ok {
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
// stands when the calls leave the value alone, or when the code of all of them is shown and still
// lets an unsafe one through. Every other answer, and none, gives Review with the calls named:
// nothing is Protected or closed.
func applyUnreadCalls(use analysis.CandidateUse, a *analysis.Assessment) {
	helpers := callsBefore(use)
	if a.FindingStatus != "confirmed_vulnerability" || len(helpers) == 0 {
		return
	}
	detail := "It is not known what a call that receives the request value lets through"
	// The request names at most maxUnreadHelpers calls. An answer is about the calls that it
	// names, so it settles nothing when one more call receives the value.
	unnamed := slices.ContainsFunc(helpers, func(g analysis.Gap) bool { return !lookedUp(use, g) })
	for _, r := range a.Resolutions {
		if r.Question != unreadQuestion {
			continue
		}
		if unnamed {
			detail = "The request did not name every call that receives the request value, so the answer about the named ones does not settle what the others let through"
			break
		}
		switch r.Answer {
		case analysispacks.CallsLeaveValue:
			return
		case analysispacks.CallsStillUnsafe:
			// The answer says that shown code establishes it. For a call without code it is a
			// guess: that one can be the call that stops every unsafe value.
			if !slices.ContainsFunc(use.Context, func(e analysis.Evidence) bool { return isUnreadCall(e) && !codeShown(use, a, e) }) {
				return
			}
			detail = "The model answered that a call checks the request value but lets unsafe ones through, and the code of a call that receives the value was not in the request"
		case analysispacks.CallsMakeSafe:
			detail = "The model answered that a call which receives the request value lets only safe values through; the scanner did not verify it"
		}
	}
	a.FindingStatus, a.Protection, a.Reason = "needs_evidence", "uncertain", detail+"."
	for _, g := range helpers {
		a.BlockingGaps = append(a.BlockingGaps, analysis.Gap{Kind: unreadUnresolved, Detail: detail, At: g.At})
	}
}

// codeShown reports a named call whose code was in the request: the reader found it, and a
// request over the size limit did not leave it out.
func codeShown(use analysis.CandidateUse, a *analysis.Assessment, call analysis.Evidence) bool {
	at, ok := unreadDefinition(use, call)
	return ok && !slices.ContainsFunc(a.EvidenceOmissions, func(o analysis.EvidenceOmission) bool { return o.Span == at && !o.Lossless })
}

// unreadDefinition returns the place of the code of a named call, which stands after the call.
func unreadDefinition(use analysis.CandidateUse, call analysis.Evidence) (analysis.Span, bool) {
	i := slices.Index(use.Context, call) + 1
	if i == 0 || i >= len(use.Context) || use.Context[i].Kind != unreadHelperDefinition {
		return analysis.Span{}, false
	}
	return use.Context[i].Span, true
}
