package judge

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// A dangerous call can stand in a function that the project itself never calls. Then
// only the source can say whether its parameters come from outside, and the model reads
// that from the code and from the place where the function is handed over.

// FunctionOriginQuestionVersion versions the wording and the answers of this question.
const FunctionOriginQuestionVersion = "function-origin-v1"

const originQuestion = analysis.FunctionOriginQuestion

// originFloor is the least probability with which an answer counts. Below it the model
// saw no clear answer.
const originFloor = .5

// maxOriginText bounds the source of the function that goes with the question. The
// request shows the code on the way to the call already.
const maxOriginText = 3000

const originInstructions = "Who can set the values that the parameters of this function receive, when the application runs? use.function_origin names the function, with its source, the lines that hand it over or mark it, and project_calls. project_calls is a fact established by the scanner: every line in which code of the project calls this function itself. An empty project_calls means that no code of the project calls it, so a framework, library, platform or command line runner does. Look at where the function is handed over, declared or called, and at what the language, framework, library or platform that calls it passes in. Judge only who sets the values, not whether the operation is safe."

// FunctionOriginChoices is the answer protocol of the question.
func FunctionOriginChoices() []map[string]string {
	return []map[string]string{
		{"value": "outside", "description": "Someone outside the process can: the function receives a request, a message, a job, a tool call or an event whose content comes from a client, another user or another system, directly or through the project's code. A job or task that receives its values from a queue belongs here unless the source shows that only fixed values are queued. The arguments of a command that a person types in a terminal do not belong here."},
		{"value": "operator", "description": "Only the person who installs, configures, builds or starts the program can: arguments of a command line tool or console command, configuration, environment, start-up, build, migration or maintenance scripts."},
		{"value": "project_code_only", "description": "Only code of the project sets them: the source shows the project code that supplies the values, and it fixes or computes them itself."},
		{"value": "cannot_tell", "description": "The source and the uses do not show who supplies the values."},
	}
}

// functionEntry returns the function of a record whose entry is a function.
func functionEntry(use analysis.CandidateUse) *analysis.EntryPoint {
	if e := use.EntryFacts; e != nil && e.Kind == analysis.FunctionEntryKind && e.Function != nil {
		return e
	}
	return nil
}

// withOriginQuestion adds the question and its lines to a finished request. It is the
// same for every family, whatever form its request has. Other requests keep their bytes.
func (c *Client) withOriginQuestion(payload []byte, use analysis.CandidateUse) ([]byte, error) {
	e := functionEntry(use)
	if e == nil {
		return payload, nil
	}
	field := "state"
	if c.provider == "openai" || c.provider == "gemini" {
		field = "input"
	}
	var body map[string]json.RawMessage
	var input string
	if json.Unmarshal(payload, &body) != nil || json.Unmarshal(body[field], &input) != nil || !strings.HasSuffix(input, "}") {
		return nil, errors.New("could not add the question about the function")
	}
	facts, err := json.Marshal(originFacts(e))
	if err != nil {
		return nil, errors.New("could not encode the function")
	}
	input = strings.TrimSuffix(input, "}") + `,"function_origin":` + string(facts) + "}"
	if body[field], err = json.Marshal(input); err != nil {
		return nil, errors.New("could not encode evidence")
	}
	if body["questions"], err = c.addQuestion(body["questions"]); err != nil {
		return nil, err
	}
	return json.Marshal(body)
}

func (c *Client) addQuestion(questions json.RawMessage) (json.RawMessage, error) {
	if c.provider == "openai" {
		var list []json.RawMessage
		if err := json.Unmarshal(questions, &list); err != nil {
			return nil, errors.New("could not read the questions")
		}
		q, err := json.Marshal(map[string]any{"type": "choice", "name": originQuestion, "instructions": originInstructions, "choices": FunctionOriginChoices()})
		if err != nil {
			return nil, err
		}
		return json.Marshal(append(list, q))
	}
	var byName map[string]json.RawMessage
	if err := json.Unmarshal(questions, &byName); err != nil {
		return nil, errors.New("could not read the questions")
	}
	criteria := map[string]string{}
	for _, choice := range FunctionOriginChoices() {
		criteria[choice["value"]] = choice["description"]
	}
	q, err := json.Marshal(map[string]any{"type": "choice", "instructions": originInstructions, "criteria": criteria})
	if err != nil {
		return nil, err
	}
	byName[originQuestion] = q
	return json.Marshal(byName)
}

func originFacts(e *analysis.EntryPoint) map[string]any {
	lines := func(items []analysis.Evidence) []map[string]string {
		out := []map[string]string{}
		for _, item := range items {
			out = append(out, map[string]string{"at": fmt.Sprintf("%s:%d", item.Span.File, item.Span.StartLine), "text": shortText(item.Text)})
		}
		return out
	}
	return map[string]any{
		"function": e.Function.Name, "at": fmt.Sprintf("%s:%d", e.Location.Span.File, e.Location.Span.StartLine), "source": shortText(e.Location.Text),
		"handed_over": lines(e.Function.HandedOver), "project_calls": lines(e.Function.ProjectCalls),
	}
}

func shortText(text string) string {
	if len(text) > maxOriginText {
		return strings.ToValidUTF8(text[:maxOriginText], "") + " ..."
	}
	return text
}

// originResolution records the answer. It cites nothing: it says who calls the function,
// and no line of the request proves that.
func (c *Client) originResolution(use analysis.CandidateUse, data []byte, answers map[string]string, model string) []analysis.Resolution {
	e, choice := functionEntry(use), answers[originQuestion]
	if e == nil || choice == "" {
		return nil
	}
	gap := analysis.FunctionOrigin(e.Location.Span)
	r := analysis.Resolution{Question: originQuestion, QuestionVersion: FunctionOriginQuestionVersion, Blocker: &gap, Answer: choice, Provider: c.provider, Model: model}
	if p, ok := c.choiceProbability(data, originQuestion, choice); ok && p < originFloor {
		r.Answer, r.Rejection = "cannot_tell", fmt.Sprintf("the answer %s has a probability of %.2f, and below %.2f it does not count", choice, p, originFloor)
	}
	return []analysis.Resolution{r}
}

// choiceProbability reads the probability of one answer, when the provider sends it.
func (c *Client) choiceProbability(data []byte, question, choice string) (float64, bool) {
	if c.provider == "gemini" {
		var err error
		if data, err = c.geminiResponse(data); err != nil {
			return 0, false
		}
	}
	type scored struct {
		Name string `json:"name"`
		analysis.AnswerDetail
	}
	var envelope struct {
		Answers json.RawMessage `json:"answers"`
	}
	if json.Unmarshal(data, &envelope) != nil {
		return 0, false
	}
	var list []scored
	var byName map[string]analysis.AnswerDetail
	if json.Unmarshal(envelope.Answers, &list) != nil && json.Unmarshal(envelope.Answers, &byName) == nil {
		list = append(list, scored{question, byName[question]})
	}
	for _, a := range list {
		for _, p := range a.Probabilities {
			if a.Name == question && p.Value == choice {
				return p.Probability, true
			}
		}
	}
	return 0, false
}

// applyFunctionOrigin runs after the policy of the family, which judged the operation.
// This says whose values reach it. Values of an operator or of the project itself are no
// attack; when it is not clear, an unsafe operation stays for a person to review.
func applyFunctionOrigin(use analysis.CandidateUse, a *analysis.Assessment) {
	e := functionEntry(use)
	if e == nil {
		return
	}
	switch analysis.FunctionOriginAnswer(*a) {
	case "outside":
	case "operator":
		a.FindingStatus, a.Reason, a.BlockingGaps = "not_applicable", "Not reachable from outside: only the person who builds, configures or starts the program sets the values of this function.", nil
	case "project_code_only":
		a.FindingStatus, a.Reason, a.BlockingGaps = "not_applicable", "Not reachable from outside: only code of the project sets the values of this function.", nil
	default:
		if a.FindingStatus == "confirmed_vulnerability" || a.FindingStatus == "poor_practice" || a.FindingStatus == "supported_potential" {
			a.FindingStatus = "needs_evidence"
			a.Reason = "The operation is unsafe, but it is not established who can set the values of this function. " + a.Reason
			if limit := analysis.FunctionOrigin(e.Location.Span); !slices.Contains(a.BlockingGaps, limit) {
				a.BlockingGaps = append(a.BlockingGaps, limit)
			}
		}
	}
}
