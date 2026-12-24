package analysispacks

import (
	"fmt"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// OpenCallProtocol applies to a possible operation whose binding or input
// path is still a question. It makes no claim to a verified API contract.
const OpenCallProtocol = "open-call-v1"
const OpenQuestion = "input_effect"

var openEffects = map[string]string{
	"command_execution_candidate": "change shell syntax or choose an executable beyond the commands intended by the program",
	"code_execution_candidate":    "supply executable source code to an interpreter",
	"path_traversal_candidate":    "choose a file path outside the intended files or directory",
	"ssrf_candidate":              "choose the server or network destination of an outbound request",
	"sql_query_candidate":         "change SQL syntax, as opposed to supplying a bound data value",
	"open_redirect_candidate":     "direct the browser to an external destination not restricted by the application",
	"xss_candidate":               "insert active markup or script into a browser response in a context where it can execute",
}

func OpenEffect(kind string) string { return openEffects[kind] }

func OpenQuestionDefinition() Question {
	return Question{OpenQuestion, "Can an external request cause the specified effect at the indicated operation? Check the binding, the path from request input to the relevant operand, and any controls on that path."}
}

func OpenChoices(string) []map[string]string {
	return []map[string]string{
		{"value": "unsafe_flow", "description": "The code shows this operation, the input reaching the relevant operand and the stated effect possible on a reachable path despite any checks, conversions or escaping."},
		{"value": "no_flow", "description": "This is another operation, the input does not reach that operand, or the effect is prevented."},
		{"value": "unclear", "description": "The supplied source does not settle the operation, input path, checks or effect."},
	}
}

// A separate selection keeps the actual question and effect versioned
// without inventing a verified binding, operand layout or flow.
func openSelection(u analysis.CandidateUse) (*analysis.ComponentSelection, error) {
	effect := OpenEffect(u.Kind)
	if effect == "" || len(u.Completeness.Evidence[analysis.OpenCall]) == 0 {
		return nil, fmt.Errorf("incomplete open operation")
	}
	ref := analysis.ComponentRef{ID: "claim.input_effect", Version: OpenCallProtocol, Digest: digest([]any{OpenQuestionDefinition(), OpenChoices(OpenQuestion), effect})}
	s := &analysis.ComponentSelection{Pack: ref, Components: []analysis.ComponentRef{ref}, Required: []string{analysis.OpenCall}, Limits: []string{analysis.OpenCall}}
	s.Digest = digest(s)
	return s, nil
}
