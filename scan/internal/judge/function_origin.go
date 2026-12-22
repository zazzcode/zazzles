package judge

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// A dangerous call can stand in a function that the project itself never calls. Then
// only the source can say whether the values it works with come from outside, and the model
// reads that from the code and from the place where the function is handed over.

// FunctionOriginQuestionVersion versions the wording and the answers of this question.
const FunctionOriginQuestionVersion = "function-origin-v4"

const originQuestion = analysis.FunctionOriginQuestion

// originFloor is the least probability with which an answer counts. Below it the model
// saw no clear answer. A closing answer also needs "outside" at or below
// originOutsideCeiling: operator at 0.50 beside outside at 0.50 is no clear answer either.
const (
	originFloor          = analysis.OriginFloor
	originOutsideCeiling = analysis.OriginOutsideCeiling
)

// These bound the source of the function and each other line that goes with the question.
// The request shows the code on the way to the call already.
const (
	maxOriginSource = 3000
	maxOriginLine   = 400
	maxOriginValues = 8
)

const originInstructions = "Who can set the values that the dangerous call of this record receives, when the application runs? function_origin names the function that holds the call, with its source, and the lines that hand the function over or mark it. function_origin.values are the places where values from outside this function come in: a parameter of the function, or something that the function reads itself, such as a request, a file or the answer of another service. Judge these values and no other parameter. function_origin.project_calls are calls of this function in the project's own code that the scanner found; there can be others that it did not recognize, and calls_left_out counts found calls that are not listed. function_origin.mentions are other lines of the project that name this function, its class or its file, found by a plain text search; a mention can be unrelated, and one that starts the function with values from a request, a message or another system counts like a call. When no call is listed, a framework, library, platform or command line runner calls the function, or code that the scanner did not recognize. Look at where the function is handed over, declared or called, and at what the language, framework, library or platform that calls it passes in. Judge only who sets the values, not whether the operation is safe."

// FunctionOriginChoices is the answer protocol of the question.
func FunctionOriginChoices() []map[string]string {
	return []map[string]string{
		{"value": "outside", "description": "Someone outside the process can: the function receives a request, a message, a job, a tool call or an event whose content comes from a client, another user or another system, directly or through the project's code. A job or task that receives its values from a queue belongs here unless the source shows that only fixed values are queued. The arguments of a command that a person types in a terminal do not belong here."},
		{"value": "operator", "description": "Only the person who installs, configures, builds or starts the program can: arguments of a command line tool or console command, configuration, environment, start-up, build, migration or maintenance scripts."},
		{"value": "project_code_only", "description": "Only code of the project sets them: the source shows the project code that supplies the values, and it fixes or computes them itself."},
		{"value": "cannot_tell", "description": "The source and the uses do not show who supplies the values."},
	}
}

// functionEntry returns the function of a record whose entry is a function, or of a route
// that is known only by its form (analysis.FormRoute). The function of such a route is its
// handler, with its name and its source, and its registration is the line that hands it
// over (review 1 of pull request 309). A route whose handler is not known keeps the
// registration as its source.
func functionEntry(use analysis.CandidateUse) *analysis.EntryPoint {
	e := use.EntryFacts
	if e != nil && e.Kind == analysis.FunctionEntryKind && e.Function != nil {
		return e
	}
	if !analysis.FormRoute(e) {
		return nil
	}
	route := *e
	name := e.Name
	if h := use.CallableFacts; h != nil && h.Definition.Span.File != "" {
		route.Location, name = h.Definition, handlerName(h)
	}
	route.Function = &analysis.FunctionEntryMetadata{Name: name, HandedOver: []analysis.Evidence{e.Location}}
	return &route
}

// formRouteNote says how the scanner came to a route that it knows only by its form.
const formRouteNote = "The scanner took this function for an HTTP route of a framework that it does not know, only by the form of the line in handed_over: a path beside a function. Nothing else about that registration was read."

// handlerName is the name of a handler: the name that the scanner saved, else the last word
// before the first parenthesis of its definition, as in def show(, async def get(,
// function show( and class Ping(. A definition without one, as (req, res) => and
// function ($request), has no name.
func handlerName(h *analysis.Callable) string {
	if h.Name != "" {
		return h.Name
	}
	head, _, found := strings.Cut(h.Definition.Text, "(")
	words := strings.Fields(head)
	if !found || len(words) == 0 || strings.ContainsFunc(head, func(r rune) bool {
		return !unicode.IsSpace(r) && r != '_' && r != '$' && r != '*' && !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		return noHandlerName // (req, res) =>, lambda r: os.system(, @app.get(
	}
	last := words[len(words)-1]
	if slices.Contains([]string{"def", "function", "function*", "async", "fn", "lambda", "new"}, last) {
		return noHandlerName
	}
	return last
}

// noHandlerName names a handler whose definition shows no name. It identifies nothing.
const noHandlerName = "(no name)"

// withOriginQuestion adds the question and its lines to a finished request. It is the
// same for every family, whatever form its request has. Other requests keep their bytes.
func (c *Client) withOriginQuestion(payload []byte, use analysis.CandidateUse) ([]byte, error) {
	e := functionEntry(use)
	if e == nil {
		return payload, nil
	}
	return c.withQuestion(payload, "function_origin", originFacts(use, e), originQuestion, originInstructions, FunctionOriginChoices())
}

// withQuestion adds one question to a finished request, and the facts that it names to
// its input under field. It is the same for every family, whatever form its request has.
func (c *Client) withQuestion(payload []byte, field string, facts any, name, instructions string, choices []map[string]string) ([]byte, error) {
	payload, err := c.withInput(payload, field, facts)
	if err != nil {
		return nil, err
	}
	var body map[string]json.RawMessage
	if json.Unmarshal(payload, &body) != nil {
		return nil, errors.New("could not add the question " + name)
	}
	if body["questions"], err = c.addQuestion(body["questions"], name, instructions, choices); err != nil {
		return nil, err
	}
	return json.Marshal(body)
}

// withInput adds facts to the input of a finished request under field.
func (c *Client) withInput(payload []byte, field string, facts any) ([]byte, error) {
	input := "state"
	if c.provider == "openai" || c.provider == "gemini" {
		input = "input"
	}
	var body map[string]json.RawMessage
	var text string
	if json.Unmarshal(payload, &body) != nil || json.Unmarshal(body[input], &text) != nil || !strings.HasSuffix(text, "}") {
		return nil, errors.New("could not add " + field + " to the request")
	}
	encoded, err := json.Marshal(facts)
	if err != nil {
		return nil, errors.New("could not encode " + field)
	}
	text = strings.TrimSuffix(text, "}") + `,"` + field + `":` + string(encoded) + "}"
	if body[input], err = json.Marshal(text); err != nil {
		return nil, errors.New("could not encode evidence")
	}
	return json.Marshal(body)
}

func (c *Client) addQuestion(questions json.RawMessage, name, instructions string, choices []map[string]string) (json.RawMessage, error) {
	if c.provider == "openai" {
		var list []json.RawMessage
		if err := json.Unmarshal(questions, &list); err != nil {
			return nil, errors.New("could not read the questions")
		}
		q, err := json.Marshal(map[string]any{"type": "choice", "name": name, "instructions": instructions, "choices": choices})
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
	for _, choice := range choices {
		criteria[choice["value"]] = choice["description"]
	}
	q, err := json.Marshal(map[string]any{"type": "choice", "instructions": instructions, "criteria": criteria})
	if err != nil {
		return nil, err
	}
	byName[name] = q
	return json.Marshal(byName)
}

func originFacts(use analysis.CandidateUse, e *analysis.EntryPoint) map[string]any {
	lines := func(items []analysis.Evidence) []map[string]string {
		out := []map[string]string{}
		for _, item := range items {
			out = append(out, map[string]string{"at": fmt.Sprintf("%s:%d", item.Span.File, item.Span.StartLine), "text": shortText(item, maxOriginLine)})
		}
		return out
	}
	facts := map[string]any{
		"function": e.Function.Name, "at": fmt.Sprintf("%s:%d", e.Location.Span.File, e.Location.Span.StartLine), "source": shortText(e.Location, maxOriginSource),
		"values": lines(originValues(use)), "handed_over": lines(e.Function.HandedOver), "project_calls": lines(e.Function.ProjectCalls), "calls_left_out": e.Function.CallsLeftOut,
		"mentions": lines(e.Function.Mentions),
	}
	if e.Kind != analysis.FunctionEntryKind {
		facts["registered_by_form"] = formRouteNote
	}
	return facts
}

// originValues are the places where the values of the call come into the function.
func originValues(use analysis.CandidateUse) []analysis.Evidence {
	var out []analysis.Evidence
	for _, d := range use.Dependencies {
		if d.Source.Text != "" && len(out) < maxOriginValues && !slices.ContainsFunc(out, func(e analysis.Evidence) bool { return e.Span == d.Source.Span }) {
			out = append(out, d.Source)
		}
	}
	return out
}

// shortText is the text for the model, in which comments are masked: they prove nothing,
// and could tell the model what to answer. The scanner masks them in ModelText when it
// parsed the code; every other line is masked here from its text.
func shortText(e analysis.Evidence, limit int) string {
	text := e.ModelText
	if text == "" {
		text = analysis.MaskComments(e.Span.File, e.Text)
	}
	if len(text) > limit {
		return strings.ToValidUTF8(text[:limit], "") + " ..."
	}
	return text
}

// originResolution records the answer. It cites nothing: it says who calls the function,
// and no line of the request proves that. A closing answer counts as cannot_tell when it is
// not clear: below the floor, or with "outside" above its ceiling. It does too when it would
// close the record (originCloses) and the record does not show every use of the function
// (analysis.UsesShown): calls were left out, or the record of a route known only by its form
// shows its registration only. The model could not see what those other uses pass (issue
// 328). A use that was not read can only make the answer outside, which keeps the status of
// a weakness that needs no value from outside, so there the answer is saved as given.
func (c *Client) originResolution(use analysis.CandidateUse, data []byte, answers map[string]string, model string) []analysis.Resolution {
	e, choice := functionEntry(use), answers[originQuestion]
	if e == nil || choice == "" {
		return nil
	}
	gap := analysis.OriginLimit(e)
	r := analysis.Resolution{Question: originQuestion, QuestionVersion: FunctionOriginQuestionVersion, Blocker: &gap, Answer: choice, Provider: c.provider, Model: model}
	if p, ok := c.choiceProbability(data, originQuestion, choice); ok {
		r.Probability = &p
		// The probabilities add up to one, so an answer that the provider did not score has none.
		outside, _ := c.choiceProbability(data, originQuestion, "outside")
		if analysis.ClosingOriginAnswer(choice) {
			r.OutsideProbability = &outside
		}
		switch {
		case p < originFloor && choice != "cannot_tell":
			r.Answer, r.Rejection = "cannot_tell", fmt.Sprintf("the answer %s has a probability of %.2f, and below %.2f it does not count", choice, p, originFloor)
		case analysis.ClosingOriginAnswer(choice) && outside > originOutsideCeiling:
			r.Answer, r.Rejection = "cannot_tell", fmt.Sprintf("the answer %s does not count, because the model gave outside a probability of %.2f, above %.2f", choice, outside, originOutsideCeiling)
		}
	}
	if uses := analysis.OriginUses(e); analysis.ClosingOriginAnswer(r.Answer) && originCloses(use) && !analysis.UsesShown(uses) {
		why := "the model did not see every call of the function"
		if uses == nil {
			why = "the other uses of this function were not read: the record shows its registration only"
		}
		r.Answer, r.Rejection = "cannot_tell", fmt.Sprintf("the answer %s does not count, because %s", choice, why)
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
// This says whose values reach it. When nobody outside sets them, a weakness whose harm
// needs such a value is no attack (originCloses); the family's reason and gaps stay behind
// the closing sentence, so that a reopened record has them again. Any other weakness keeps
// its status, as with outside. When it is not clear, an unsafe operation stays for a person
// to review. Nothing is Protected, because the code around the function was not read.
func applyFunctionOrigin(use analysis.CandidateUse, a *analysis.Assessment) {
	if functionEntry(use) == nil {
		return
	}
	answer := analysis.FunctionOriginAnswer(*a)
	switch {
	case analysis.ClosingOriginAnswer(answer) && originCloses(use):
		if a.FindingStatus != "not_applicable" {
			a.FindingStatus, a.Reason = "not_applicable", strings.TrimSpace(closingReason(answer)+" "+a.Reason)
		}
	case answer == "outside" || analysis.ClosingOriginAnswer(answer):
		if a.FindingStatus == "protected_for_claim" {
			reviewFunction(use, a, "The operation looks protected, but what runs around this function was not read. ")
		}
	default:
		if slices.Contains([]string{"confirmed_vulnerability", "poor_practice", "supported_potential"}, a.FindingStatus) {
			reviewFunction(use, a, "The operation is unsafe, but it is not established who can set the values of this function. ")
		} else if a.FindingStatus == "protected_for_claim" {
			reviewFunction(use, a, "The operation looks protected, but what runs around this function was not read. ")
		}
	}
}

// originCloses says whether an answer that nobody outside sets the values can close the
// record: its harm needs such a value, and the request showed the values. Without values
// the model judged values that it did not see, such as none for phpinfo().
func originCloses(use analysis.CandidateUse) bool {
	return analysispacks.HarmNeedsOutsideValues(use.Kind) && len(originValues(use)) > 0
}

// closingReason is the sentence that starts the reason of a closed record.
func closingReason(answer string) string {
	return analysis.NotFromOutside + ": " + map[string]string{
		"operator":          "only the person who builds, configures or starts the program sets the values of this function.",
		"project_code_only": "only code of the project sets the values of this function.",
	}[answer]
}

func reviewFunction(use analysis.CandidateUse, a *analysis.Assessment, reason string) {
	a.FindingStatus, a.Reason = "needs_evidence", strings.TrimSpace(reason+a.Reason)
	if limit := analysis.OriginLimit(use.EntryFacts); !slices.Contains(a.BlockingGaps, limit) {
		a.BlockingGaps = append(a.BlockingGaps, limit)
	}
}

// reopenFunctionRecords runs when every record is judged. One value has one origin: when
// another record of the same function says that the same value comes from outside, or the
// model saw no clear answer there, no record is closed because of that value. The value is
// known by its place, whatever entry the record has: two routes known only by their form
// that register one handler, as app.get('/a', show) and app.post('/b', show) do, have two
// records with the same values (review 2 of pull request 315).
func reopenFunctionRecords(uses []analysis.CandidateUse) {
	open := map[analysis.Span]bool{}
	for _, u := range uses {
		if answer := analysis.FunctionOriginAnswer(u.Assessment); answer != "outside" && answer != "cannot_tell" {
			continue
		}
		for _, v := range originValues(u) {
			open[v.Span] = true
		}
	}
	for i := range uses {
		u := &uses[i]
		if a := &u.Assessment; strings.HasPrefix(a.Reason, analysis.NotFromOutside) && functionEntry(*u) != nil &&
			slices.ContainsFunc(originValues(*u), func(v analysis.Evidence) bool { return open[v.Span] }) {
			a.Reason = strings.TrimSpace(strings.TrimPrefix(a.Reason, closingReason(analysis.FunctionOriginAnswer(*a))))
			reviewFunction(*u, a, "The answers about this function do not agree: for another record of it, the same value can come from outside. ")
		}
	}
}
