package analysis

import (
	"errors"
	"fmt"
	"slices"
	"strings"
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
}

// NewFunctionEntry makes the entry of a function. location is its definition.
func NewFunctionEntry(id, instance, name string, location Evidence, handedOver, calls []Evidence) EntryPoint {
	if name == "" {
		name = noFunctionName
	}
	return EntryPoint{ID: id, Kind: FunctionEntryKind, InstanceID: instance, Location: location,
		Name:     fmt.Sprintf("function %s (%s:%d)", name, location.Span.File, location.Span.StartLine),
		Function: &FunctionEntryMetadata{Name: name, HandedOver: firstLines(handedOver), ProjectCalls: firstLines(calls), CallsLeftOut: max(0, len(calls)-maxFunctionLines)},
		Gaps:     []Gap{FunctionOrigin(location.Span)}}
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

// validateFunctionResult checks a saved result below a function entry: it is never
// Protected, only values from outside make a vulnerability, and a record that the origin
// closed has the answer that closes it.
func validateFunctionResult(u CandidateUse, f Finding) error {
	var answers []string
	for _, r := range u.Assessment.Resolutions {
		if r.Question == FunctionOriginQuestion {
			answers = append(answers, r.Answer)
		}
	}
	only := func(want ...string) bool { return len(answers) == 1 && slices.Contains(want, answers[0]) }
	closed := f.Status == "not_applicable" && strings.HasPrefix(u.Assessment.Reason, NotFromOutside)
	if f.Status == "protected_for_claim" || f.Status == "confirmed_vulnerability" && !only("outside") || closed && !only("operator", "project_code_only") {
		return errors.New("status: not supported by the answer about who can set the values of the function")
	}
	return nil
}

func firstLines(items []Evidence) []Evidence {
	if len(items) > maxFunctionLines {
		return items[:maxFunctionLines]
	}
	return items
}
