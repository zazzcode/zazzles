package judge

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

const startQuestion = analysispacks.DestinationStartQuestion

// startUnresolved is the gap of a redirect whose start the sender was not shown to choose.
const startUnresolved = "redirect_start_unresolved"

// destinationStart reports a redirect whose destination can be the request's own path: its
// input origin says so or is not known. The destination is raw, or it is known to be a path and
// the scanner stopped only at code that a flow question asks about. A value from the query, the body, a header or a
// cookie is the sender's, so those records keep their request and their policy.
func destinationStart(use analysis.CandidateUse) bool {
	if use.Kind != "open_redirect_candidate" || use.Redirect == nil {
		return false
	}
	return slices.ContainsFunc(use.CodePaths(), func(p analysis.CommandPath) bool {
		if p.Dependency < 0 || p.Dependency >= len(use.Dependencies) || use.Dependencies[p.Dependency].Source.Kind != "input_source" {
			return false
		}
		origin := "unknown"
		if use.InputFacts != nil {
			for _, v := range use.InputFacts.Values {
				if v.Dependency == p.Dependency {
					origin = v.Origin
				}
			}
		}
		if p.Protection == "raw" {
			return analysispacks.CanHoldOwnPath(origin)
		}
		// Through code that is not followed, only a value that is known to be a path: an unknown
		// one is often the full address of the request, whose start is this site.
		return p.Protection == "unknown" && len(p.Controls) == 0 && analysispacks.IsPath(origin) && onlyFlowGaps(use, p.Dependency)
	})
}

const scriptNote = "No line registers this code. The server runs this file for a request whose path starts with the path of the file, and can be set up to run it for other paths too. A value that holds the path of the running script starts with the path of this file in both cases; a value that holds the path or URL as the sender wrote it does so only in the first case."

// startNeedsFlow reports such a redirect that no path reaches raw, so that a flow question has
// to say whether the value arrives. With a raw path the question would only distract.
func startNeedsFlow(use analysis.CandidateUse) bool {
	return destinationStart(use) && !slices.ContainsFunc(use.CodePaths(), func(p analysis.CommandPath) bool { return p.Protection == "raw" })
}

// onlyFlowGaps reports a dependency on which every blocker is a flow gap, and that has one.
func onlyFlowGaps(use analysis.CandidateUse, dependency int) bool {
	if use.Completeness == nil || dependency < 0 || dependency >= len(use.Dependencies) {
		return false
	}
	flow := false
	for _, g := range use.Completeness.Blockers {
		if !overlapsDependency(g, use.Dependencies[dependency], use.Sink) {
			continue
		}
		if !flowGapKinds[g.Kind] {
			return false
		}
		flow = true
	}
	return flow
}

// destinationValue is the evidence that shows what a name in the call of a redirect holds.
const destinationValue = "destination_value"

// attachDestinationValues shows the definition of each name in the call that its file
// defines exactly once, such as a constant that stands before the path of the request.
func (s *snapshot) attachDestinationValues(u *analysis.CandidateUse) {
	if !destinationStart(*u) || slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool { return e.Kind == destinationValue }) {
		return
	}
	file := u.Sink.Span.File
	names := bareNames(u.Sink.Text)
	u.Context = slices.Clone(u.Context)
	for _, name := range names[:min(len(names), maxDestinationNames)] {
		var here []analysis.Evidence
		for _, d := range s.definitions("value_definition", name, filepath.Ext(file)) {
			if d.Span.File == file {
				here = append(here, d)
			}
		}
		if d, ok := one(here); ok {
			first, _, _ := strings.Cut(d.Text, "\n")
			d.Kind, d.Text = destinationValue, first
			d.ModelText = analysis.MaskComments(file, first)
			d.Span.EndLine, d.Span.EndByte = d.Span.StartLine, d.Span.StartByte+len(first)
			u.Context = append(u.Context, d)
		}
	}
}

const maxDestinationNames = 6

// bareNames returns the names of a text that are no member of another one.
func bareNames(text string) []string {
	var out []string
	for _, at := range word.FindAllStringIndex(text, -1) {
		name := text[at[0]:at[1]]
		if before := strings.TrimRight(text[:at[0]], " "); strings.HasSuffix(before, ".") || strings.HasSuffix(before, "->") || !bareName.MatchString(name) || slices.Contains(out, name) {
			continue
		}
		out = append(out, name)
	}
	return out
}

const startNote = "Whether the request's own path stays on this site is judged by resolve_destination_start alone; destination_restriction is about checks in the shown code. Where a question named resolve_flow asks about a span, the other questions are answered as if the value passes that span unchanged."

// withStartQuestion adds the question with the call and its registration. Other requests
// keep their bytes.
func (c *Client) withStartQuestion(payload []byte, use analysis.CandidateUse) ([]byte, error) {
	if !destinationStart(use) {
		return payload, nil
	}
	line := func(e analysis.Evidence) map[string]string {
		return map[string]string{"at": fmt.Sprintf("%s:%d", e.Span.File, e.Span.StartLine), "text": shortText(e, maxOriginLine)}
	}
	registered, values := []map[string]string{}, []map[string]string{}
	for _, e := range use.Context {
		if e.Kind == destinationValue {
			values = append(values, line(e))
		}
	}
	facts := map[string]any{"call": line(use.Sink), "note": startNote}
	if e := use.EntryFacts; e != nil {
		switch {
		case e.HTTP == nil:
		case strings.TrimSpace(e.Location.Text) == "":
			// No line registers the code: the entry is a file that the server runs. Its path is
			// the path of the script, and not a route that every request must match.
			facts["script"] = map[string]string{"file": e.HTTP.Path, "note": scriptNote}
		default:
			facts["route"] = map[string]string{"method": e.HTTP.Method, "path": e.HTTP.Path, "mount": e.HTTP.Mount}
			registered = append(registered, line(e.Location))
		}
		if e.Function != nil {
			for _, h := range e.Function.HandedOver {
				registered = append(registered, line(h))
			}
		}
	}
	facts["registered"] = registered
	if len(values) > 0 {
		facts["values"] = values
	}
	return c.withQuestion(payload, "destination_start", facts, startQuestion, analysispacks.DestinationStartInstructions, analysispacks.DestinationStartChoices())
}

// startResolution records the answer. It cites nothing.
func (c *Client) startResolution(use analysis.CandidateUse, data []byte, answers map[string]string, model string) []analysis.Resolution {
	if !destinationStart(use) {
		return nil
	}
	return c.plainResolution(startQuestion, analysispacks.DestinationStartVersion, data, answers, model)
}

// plainResolution records the answer to a question that cites nothing.
func (c *Client) plainResolution(question, version string, data []byte, answers map[string]string, model string) []analysis.Resolution {
	choice := answers[question]
	if choice == "" {
		return nil
	}
	r := analysis.Resolution{Question: question, QuestionVersion: version, Answer: choice, Provider: c.provider, Model: model}
	if p, ok := c.choiceProbability(data, question, choice); ok {
		r.Probability = &p
	}
	return []analysis.Resolution{r}
}

// senderChoosesStart reports the answer that the sender chooses the start.
func senderChoosesStart(a *analysis.Assessment) bool {
	return slices.ContainsFunc(a.Resolutions, func(r analysis.Resolution) bool {
		return r.Question == startQuestion && r.Answer == analysispacks.SenderChoosesStart
	})
}

// applyDestinationStart runs after the policy of the family. The answers of the family say how
// much of the destination is request data; that is control of the site only when the sender
// chooses its start. Every other answer, and none, gives Review, whatever the family answered:
// a fixed start contradicts control of the whole URL. Nothing is Protected or closed.
func applyDestinationStart(use analysis.CandidateUse, a *analysis.Assessment) {
	if a.FindingStatus != "confirmed_vulnerability" || use.Kind != "open_redirect_candidate" || use.Redirect == nil {
		return
	}
	review := func(detail string) {
		a.FindingStatus, a.Protection, a.Reason = "needs_evidence", "uncertain", detail+"."
		a.BlockingGaps = append(a.BlockingGaps, analysis.Gap{Kind: startUnresolved, Detail: detail, At: use.Sink.Span})
	}
	// What the scanner computed about the start comes before what the model answered. It only
	// takes a Confirmed away: the record stays open, and nothing is Protected by it.
	if text, settles := literalStart(use); settles == analysispacks.StartKeepsHost {
		review("The code writes " + strconv.Quote(text) + " at the start of the destination, and no value after this text can name another host")
		return
	}
	if ownAddress(use) {
		review("The destination is the address of the request itself, which starts with its own scheme and host")
		return
	}
	if !destinationStart(use) {
		return
	}
	detail := "The model did not say whether the sender can choose the start of the destination"
	for _, r := range a.Resolutions {
		if r.Question != startQuestion {
			continue
		}
		switch r.Answer {
		case analysispacks.SenderChoosesStart:
			return
		case analysispacks.StartFixed:
			detail = "The model answered that the start of the destination is fixed, so this redirect was not shown to leave the site"
		}
	}
	review(detail)
}

// literalStart returns the fixed text that the reader recorded at the start of the
// destination, and what it settles (analysispacks.LiteralStart). Two recorded texts give none.
func literalStart(use analysis.CandidateUse) (string, string) {
	var found []analysis.Evidence
	for _, e := range use.Context {
		if e.Kind == analysispacks.DestinationLiteralStart {
			found = append(found, e)
		}
	}
	if e, ok := one(found); ok {
		return e.Text, analysispacks.LiteralStart(e.Text)
	}
	return "", ""
}

// ownAddress reports a destination that the reader recorded as the full address of the request.
func ownAddress(use analysis.CandidateUse) bool {
	return slices.ContainsFunc(use.Context, func(e analysis.Evidence) bool { return e.Kind == analysispacks.DestinationOwnAddress })
}

// slashBeforeValue reports a destination that the code starts with slashes only, directly
// before a request value: between the two stands no name, number or call. A value that starts
// with a slash or a backslash then names another host, so this text keeps nothing on the site.
func slashBeforeValue(use analysis.CandidateUse) bool {
	text, settles := literalStart(use)
	if settles != analysispacks.StartLeavesHost || strings.Trim(text, "/") != "" {
		return false
	}
	var start analysis.Evidence
	for _, e := range use.Context {
		if e.Kind == analysispacks.DestinationLiteralStart {
			start = e
		}
	}
	sink := use.Sink
	return slices.ContainsFunc(use.Dependencies, func(d analysis.Dependency) bool {
		from, to := start.Span.EndByte-sink.Span.StartByte, d.Source.Span.StartByte-sink.Span.StartByte
		end := d.Source.Span.EndByte - sink.Span.StartByte
		if d.Source.Kind != "input_source" || d.Source.Span.File != sink.Span.File || start.Span.File != sink.Span.File || from < 0 || to < from || end < to || end >= len(sink.Text) {
			return false
		}
		// The value is written as it is read: nothing is called on it or taken from it.
		if strings.ContainsRune(".[(-?", rune(sink.Text[end])) {
			return false
		}
		return !strings.ContainsFunc(sink.Text[from:to], func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '(' || r == '_' })
	})
}

// startFact reports the evidence of a fact that the scanner computed about the start of a
// destination. The policy reads it; the model is not asked about it.
func startFact(e analysis.Evidence) bool {
	return e.Kind == analysispacks.DestinationLiteralStart || e.Kind == analysispacks.DestinationOwnAddress
}

// withoutStartFacts copies a record without these facts, for the request. The model answers
// from the code that it is shown; a fact that only the policy reads would be one more line
// that it can misread, and a request without it has the same bytes as before the facts
// existed. The controls of the paths keep pointing at the same evidence.
func withoutStartFacts(use analysis.CandidateUse) analysis.CandidateUse {
	if use.Redirect == nil || !slices.ContainsFunc(use.Context, startFact) {
		return use
	}
	remap, context := make([]int, len(use.Context)), make([]analysis.Evidence, 0, len(use.Context))
	for i, e := range use.Context {
		if remap[i] = -1; !startFact(e) {
			remap[i] = len(context)
			context = append(context, e)
		}
	}
	facts := *use.Redirect
	facts.Paths = slices.Clone(facts.Paths)
	for i, p := range facts.Paths {
		facts.Paths[i].Controls = slices.Clone(p.Controls)
		for j, at := range p.Controls {
			if at >= 0 && at < len(remap) {
				facts.Paths[i].Controls[j] = remap[at]
			}
		}
	}
	use.Context, use.Redirect = context, &facts
	if c := use.Completeness; c != nil {
		// A reader also files the evidence of its context under the kind as a role.
		completeness := *c
		completeness.Evidence = maps.Clone(c.Evidence)
		for role, items := range completeness.Evidence {
			if kept := slices.DeleteFunc(slices.Clone(items), startFact); len(kept) == 0 && len(items) > 0 {
				delete(completeness.Evidence, role)
			} else {
				completeness.Evidence[role] = kept
			}
		}
		use.Completeness = &completeness
	}
	if f := use.InputFacts; f != nil && slices.ContainsFunc(f.Controls, startFact) {
		// So does the list of what stands around the input.
		facts := *f
		facts.Controls = slices.DeleteFunc(slices.Clone(f.Controls), startFact)
		use.InputFacts = &facts
	}
	return use
}
