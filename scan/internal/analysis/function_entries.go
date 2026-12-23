package analysis

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

// FunctionEntryKind is the entry of a function that the project itself never calls:
// something outside the project calls it, in a way that was not read.
const FunctionEntryKind = "function"

// FunctionOriginGap is the limit of such an entry and of each of its records.
const FunctionOriginGap = "function_origin_unread"

// FunctionOriginQuestion asks the model who can set the values of such a function.
const FunctionOriginQuestion = "resolve_function_origin"

const (
	MaxFunctionEntries = 2000
	maxFunctionLines   = 8
	// noFunctionName is the name of a function that has none. It identifies nothing.
	noFunctionName = "(no name)"
)

// FunctionEntryMetadata says which function it is and where the project names it.
type FunctionEntryMetadata struct {
	Name string `json:"name"`
	// HandedOver are the lines that hand the function over or mark it, at most 8.
	HandedOver []Evidence `json:"handed_over,omitempty"`
	// ProjectCalls are the calls in the project's own code that the scanner resolved to
	// this function, at most 8. There can be others.
	ProjectCalls []Evidence `json:"project_calls,omitempty"`
	// CallsLeftOut is the number of resolved calls above that limit.
	CallsLeftOut int `json:"calls_left_out,omitempty"`
	// Mentions are other lines of the project that name the function, its class or its
	// file, at most 8, found by a text search (function_mentions.go). A call that the
	// scanner did not resolve, such as a command started by its name, shows here.
	Mentions []Evidence `json:"mentions,omitempty"`
}

// NewFunctionEntry makes the entry of a function. location is its definition.
func NewFunctionEntry(id, instance, name string, location Evidence, handedOver, calls []Evidence) EntryPoint {
	if name == "" {
		name = noFunctionName
	}
	return EntryPoint{ID: id, Kind: FunctionEntryKind, InstanceID: instance, Location: location,
		Name:     functionAt(name, location.Span),
		Function: &FunctionEntryMetadata{Name: name, HandedOver: firstLines(handedOver), ProjectCalls: firstLines(calls), CallsLeftOut: max(0, len(calls)-maxFunctionLines)},
		Gaps:     []Gap{FunctionOrigin(location.Span)}}
}

// functionAt is the line label of a function: its name, or that it has none, with its file
// and its first line. An entry of a function and a row of the functions table for one
// without a name (UnnamedFunctionLabel) have the same.
func functionAt(name string, at Span) string {
	return fmt.Sprintf("function %s (%s:%d)", name, at.File, at.StartLine)
}

// FormRoute reports a route that is known only by the form of its registration, in a
// framework that no reader knows: a path beside a function. Who calls the function is as
// open as for a function entry: pool.submit(process, '/data/in.csv') has that form too. So
// its records get the same question, with the registration as the line that hands the
// function over.
func FormRoute(e *EntryPoint) bool {
	return e != nil && e.Kind == "http" && e.HTTP != nil && e.HTTP.Framework == "unknown" &&
		slices.ContainsFunc(e.Gaps, func(g Gap) bool { return g.Kind == "framework_unknown" })
}

// OriginChecked reports a record of a route known only by its form that is checked like a
// record of a function: it has an answer about who can set its values, or the reason that
// such an answer closed it. A record of such a route that was never asked, as an older one,
// stays as it was saved; one that is closed without an answer is refused. The reader of the
// Agent has the same condition (codescan.originChecked).
func OriginChecked(a Assessment) bool {
	return slices.ContainsFunc(a.Resolutions, func(r Resolution) bool { return r.Question == FunctionOriginQuestion }) ||
		strings.HasPrefix(a.Reason, NotFromOutside)
}

// OriginLimit is the limit around the function of a record that gets the question: the
// gap of a function entry, or framework_unknown of a route known by its form.
func OriginLimit(e *EntryPoint) Gap {
	if e.Kind != FunctionEntryKind {
		for _, g := range e.Gaps {
			if g.Kind == "framework_unknown" {
				return g
			}
		}
	}
	return FunctionOrigin(e.Location.Span)
}

// FunctionOrigin is the limit at a function.
func FunctionOrigin(at Span) Gap {
	return Gap{Kind: FunctionOriginGap, Detail: "the project does not call this function itself: how it is called, and what runs before it, was not read", At: at}
}

// FunctionOriginAnswer returns the answer saved with a record, or "".
func FunctionOriginAnswer(a Assessment) string {
	for _, r := range a.Resolutions {
		if r.Question == FunctionOriginQuestion {
			return r.Answer
		}
	}
	return ""
}

// NotFromOutside starts the reason of a record that the answer of this question closed.
const NotFromOutside = "Not reachable from outside"

// A closing answer (operator, project_code_only) counts only with a probability of at least
// OriginFloor, while the provider gives "outside" at most OriginOutsideCeiling. A provider
// that sends no probabilities keeps its answer.
const (
	OriginFloor          = .5
	OriginOutsideCeiling = .25
)

// ClosingOriginAnswer says whether an answer says that nobody outside sets the values.
func ClosingOriginAnswer(answer string) bool {
	return answer == "operator" || answer == "project_code_only"
}

// OriginUses returns the uses of the function of a record that gets the question, as the
// record carries them: the metadata of a function entry. A route known only by its form
// carries none yet: its record shows the registration, and the other uses of its handler
// were not read (issue 328).
func OriginUses(e *EntryPoint) *FunctionEntryMetadata {
	if e != nil && e.Kind == FunctionEntryKind {
		return e.Function
	}
	return nil
}

// UsesShown says whether a record shows every use of its function that the scanner found:
// the uses were collected and no call was left out. Only then can an answer that nobody
// outside sets the values close the record, since a use that the model did not see can
// pass a request value. The reader of the Agent has the same rule (codescan.usesShown).
func UsesShown(m *FunctionEntryMetadata) bool {
	return m != nil && m.CallsLeftOut == 0
}

// validateFunctionResult checks a saved result below a function entry. It is never
// Protected. A confirmed one, and an exposure that its assessment established, has one answer
// about the origin of its values: outside, operator or project_code_only, and no other word. A
// closing answer leaves the status of a weakness whose harm does not depend on who sets a
// value. An exposure that a scanner rule established was not asked. A record that the origin
// closed has the closing answer, at or above the floor, with "outside" at or below its
// ceiling, every use of the function shown (UsesShown: m is nil when the record carries no
// uses), and at least one value.
func validateFunctionResult(u CandidateUse, f Finding, m *FunctionEntryMetadata) error {
	var answers []Resolution
	for _, r := range u.Assessment.Resolutions {
		if r.Question == FunctionOriginQuestion {
			answers = append(answers, r)
			if !probabilityInRange(r.Probability) || !probabilityInRange(r.OutsideProbability) {
				return errors.New("status: a probability about who can set the values of the function is out of range")
			}
		}
	}
	a := u.Assessment
	o, _, _ := scanmeaning.FinalStatus(f.Status)
	judgedExposure := o == scanmeaning.OutcomeExposed && scanmeaning.StatusFromAssessment(f.Status, a.Status, a.FindingStatus, len(a.BlockingGaps) > 0)
	closed := o == scanmeaning.OutcomeNotApplicable && strings.HasPrefix(u.Assessment.Reason, NotFromOutside)
	valid := true
	switch {
	case o == scanmeaning.OutcomeProtected:
		valid = false
	case o == scanmeaning.OutcomeConfirmed || judgedExposure:
		valid = len(answers) == 1 && (answers[0].Answer == "outside" || ClosingOriginAnswer(answers[0].Answer))
	case closed:
		valid = len(answers) == 1 && ClosingOriginAnswer(answers[0].Answer) && UsesShown(m) &&
			(answers[0].Probability == nil || *answers[0].Probability >= OriginFloor) &&
			(answers[0].OutsideProbability == nil || *answers[0].OutsideProbability <= OriginOutsideCeiling) &&
			slices.ContainsFunc(u.Dependencies, func(d Dependency) bool { return d.Source.Text != "" })
	}
	if !valid {
		return errors.New("status: not supported by the answer about who can set the values of the function")
	}
	return nil
}

func probabilityInRange(p *float64) bool {
	return p == nil || *p >= 0 && *p <= 1
}

func firstLines(items []Evidence) []Evidence {
	if len(items) > maxFunctionLines {
		return items[:maxFunctionLines]
	}
	return items
}
