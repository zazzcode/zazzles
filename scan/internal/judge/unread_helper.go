package judge

import (
	"context"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// A call gets the request value, or the object that holds it, and the scanner did not
// follow what the call does with it: folder.mkdir() as well as check(name). Such a helper is
// a limit of the scanner, not a reason to keep the record from the model. The record is sent,
// the request names the calls, and an unsafe answer stands. Nothing is Protected, because
// what the helper does was not read.
//
// For the reader of a new language (Java and Go are planned): this file and the gate need no
// change. The reader has to
//
//   - record the gap input_helper_unresolved in Completeness.Blockers, with At on the whole
//     call, for each call that gets the request value and that it could not follow;
//   - add the helpers that it did follow to the context, as helper_definition evidence, so
//     that the model sees their code;
//   - get a definition pattern in snapshot.resolve (followup.go), when the source of a
//     helper that was not followed should be sent too. Without one the limit stays.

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
// were not read and, when the project has exactly one function of that name, its source. The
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
			// Only a bare name names a function of the project. folder.mkdir() must not
			// get the source of an unrelated function mkdir.
			name := calleeOf(call.Text)
			if !bareName.MatchString(name) {
				continue
			}
			def, ok := snap.resolve("helper_body", name, filepath.Ext(g.At.File))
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

var bareName = regexp.MustCompile(`^[A-Za-z_$][\w$]*$`)

// calleeOf returns what a call calls: the text before its first parenthesis.
func calleeOf(call string) string {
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

const unreadHelpersNote = "Calls of this code that receive the request value, or an object that holds it, and that the scanner did not follow. source names the lines that define the called function when the request shows them."

// withUnreadHelpers names the calls in a finished request. Other requests keep their bytes.
func (c *Client) withUnreadHelpers(payload []byte, use analysis.CandidateUse) ([]byte, error) {
	if len(unreadHelpers(use)) == 0 {
		return payload, nil
	}
	calls := []map[string]string{}
	for i, e := range use.Context {
		if e.Kind != unreadHelperCall {
			continue
		}
		call := map[string]string{"calls": calleeOf(e.Text), "at": fmt.Sprintf("%s:%d", e.Span.File, e.Span.StartLine)}
		if i+1 < len(use.Context) && use.Context[i+1].Kind == unreadHelperDefinition {
			d := use.Context[i+1].Span
			call["source"] = fmt.Sprintf("%s:%d", d.File, d.StartLine)
		}
		calls = append(calls, call)
	}
	if len(calls) == 0 {
		return payload, nil
	}
	return c.withInput(payload, "unread_helpers", map[string]any{"note": unreadHelpersNote, "calls": calls})
}
