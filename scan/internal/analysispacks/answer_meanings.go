package analysispacks

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"unicode"
)

// QuestionMeaning says, for a reader of a finding, what one question of the
// decision model asks and what each of its closed answers claims. It is
// display text only: it is never part of a request and never saved in a
// report.
type QuestionMeaning struct {
	// Asks is the question in one short sentence.
	Asks string `json:"asks"`
	// GeneralForm is true when the scanner can add record-specific text to
	// this question, such as a declared requirement; Asks is its general form.
	// It never says that one record got such text.
	GeneralForm bool `json:"general_form"`
	// Answers maps each closed answer to what the model claimed by choosing it.
	Answers map[string]string `json:"answers"`
}

// AnswerMeaningsNote is shown with every meaning. A meaning is what the
// model claimed, never proof and never a reason to close an item.
const AnswerMeaningsNote = "A meaning says what the decision model claimed when it chose an answer. It is a reading of the evidence the model was sent, not proof, and it never closes an item."

// meaningSource is one question version with the questions and closed
// choices the scanner sends to the model under it.
type meaningSource struct {
	version   string
	questions []Question
	choices   func(question string) []map[string]string
}

// meaningSources lists every question version the scanner sends. Family
// protocols read the embedded claim material that requests carry; protocols
// chosen per record read the same functions that replace that material.
func meaningSources() ([]meaningSource, error) {
	if embedded == nil {
		return nil, embeddedErr
	}
	var out []meaningSource
	claims := map[string]meaningSource{}
	for _, f := range Families() {
		if f.ObservationOnly {
			continue
		}
		questions, choices, err := embedded.claimQuestions(&f)
		if err != nil {
			return nil, err
		}
		s := meaningSource{version: familyProtocol(f.Name), questions: questions, choices: func(q string) []map[string]string { return choices[q] }}
		claims[f.Name] = s
		out = append(out, s)
	}
	with := func(version string, base meaningSource, questions []Question, choices func(string) []map[string]string) meaningSource {
		if choices == nil {
			choices = base.choices
		}
		return meaningSource{version: version, questions: questions, choices: choices}
	}
	authorization := claims["authorization"]
	participation := ParticipationAuthorizationQuestion()
	out = append(out,
		with(ConfiguredLoggingProtocol, claims["logging"], ConfiguredLoggingQuestions(), ConfiguredLoggingChoices),
		with(OpenCallProtocol, meaningSource{}, []Question{OpenQuestionDefinition()}, OpenChoices),
		with(DocumentOperationProtocol, claims["nosql"], DocumentOperationQuestions(), DocumentOperationChoices),
		with(SQLTextOperationProtocol, claims["sql"], SQLTextOperationQuestions(), SQLTextOperationChoices),
		with(MassAssignmentProtocolV2, claims["mass-assignment"], MassAssignmentQuestionsV2(), nil),
		with(ResponseDisclosureProtocol, authorization, ResponseDisclosureQuestions(), nil),
		with(ParticipationAuthorizationProtocol, authorization, append(AuthorizationQuestions(), participation), func(q string) []map[string]string {
			if q == participation.Name {
				return ParticipationAuthorizationChoices()
			}
			return authorization.choices(q)
		}),
		with(RenderedDocumentProtocol, claims["exposure"], renderedDocumentQuestions(), nil),
		with(DirectoryDisclosureProtocol, claims["configuration"], directoryListingQuestions(), nil),
	)
	sort.Slice(out, func(i, j int) bool { return out[i].version < out[j].version })
	for i := 1; i < len(out); i++ {
		if out[i-1].version == out[i].version {
			return nil, fmt.Errorf("question version %s registered twice", out[i].version)
		}
	}
	return out, nil
}

// QuestionDefinition is one question as the scanner sends it under a
// question version: its instructions and its closed choices.
type QuestionDefinition struct {
	Instructions string
	Choices      []map[string]string
}

// QuestionDefinitions returns, by question version and question, the
// definitions the catalog is built from. Each call returns a new copy.
func QuestionDefinitions() (map[string]map[string]QuestionDefinition, error) {
	sources, err := meaningSources()
	if err != nil {
		return nil, err
	}
	out := make(map[string]map[string]QuestionDefinition, len(sources))
	for _, s := range sources {
		questions := make(map[string]QuestionDefinition, len(s.questions))
		for _, q := range s.questions {
			var choices []map[string]string
			for _, c := range s.choices(q.Name) {
				choices = append(choices, map[string]string{"value": c["value"], "description": c["description"]})
			}
			questions[q.Name] = QuestionDefinition{Instructions: q.Instructions, Choices: choices}
		}
		out[s.version] = questions
	}
	return out, nil
}

// AnswerMeanings returns, by question version and question, what each
// question asks and what each answer claims. Each call returns a new copy.
func AnswerMeanings() (map[string]map[string]QuestionMeaning, error) {
	defs, err := QuestionDefinitions()
	if err != nil {
		return nil, err
	}
	out := make(map[string]map[string]QuestionMeaning, len(defs))
	for version, questions := range defs {
		out[version] = make(map[string]QuestionMeaning, len(questions))
		for question, def := range questions {
			m := QuestionMeaning{Asks: writtenQuestionAsks[writtenKey(writtenQuestionAsks, version, question)],
				GeneralForm: generalFormQuestions[version+" "+question] != "", Answers: make(map[string]string, len(def.Choices))}
			for _, c := range def.Choices {
				m.Answers[c["value"]] = answerMeaning(version, question, c["value"], c["description"])
			}
			out[version][question] = m
		}
	}
	return out, nil
}

var meaningCatalog, meaningCatalogErr = AnswerMeanings()

// AnswerMeaning is what the model claimed by one answer, or false when the
// catalog has no entry for that version, question or answer.
func AnswerMeaning(version, question, answer string) (string, bool) {
	text, ok := meaningCatalog[version][question].Answers[answer]
	return text, ok
}

// QuestionMeaningOf is one question's text and answers, or false when unknown.
func QuestionMeaningOf(version, question string) (QuestionMeaning, bool) {
	m, ok := meaningCatalog[version][question]
	return m, ok
}

// AnswerMeaningsJSON is the catalog as the Agent embeds it: the note and the
// meanings by version, indented, with a final newline.
func AnswerMeaningsJSON() ([]byte, error) {
	if meaningCatalogErr != nil {
		return nil, meaningCatalogErr
	}
	b, err := json.MarshalIndent(struct {
		Note     string                                `json:"note"`
		Versions map[string]map[string]QuestionMeaning `json:"versions"`
	}{AnswerMeaningsNote, meaningCatalog}, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// answerMeaning is the written meaning of an answer where one exists, and
// otherwise the description the request sends.
func answerMeaning(version, question, answer, description string) string {
	if key := writtenKey(writtenAnswerMeanings, version, question, answer); key != "" {
		return writtenAnswerMeanings[key]
	}
	return strings.TrimSpace(description)
}

// writtenKey is the key of a written text: the one for this version first,
// then the one for the question under every version, or "" when none exists.
func writtenKey(texts map[string]string, version string, parts ...string) string {
	key := strings.Join(parts, " ")
	if _, ok := texts[version+" "+key]; ok {
		return version + " " + key
	}
	if _, ok := texts[key]; ok {
		return key
	}
	return ""
}

// interpreterChoiceSentence is the sentence the code, redirect,
// deserialization and upload choices share after the answer's name.
const interpreterChoiceSentence = "establish this from the supplied source, verified operand and independent paths; unknown when necessary evidence is absent."

// onlyRepeatsName reports whether a text says nothing beyond the answer's
// name: nothing but the name, in any spelling, and the shared interpreter
// sentence is left.
func onlyRepeatsName(answer, text string) bool {
	rest := strings.ToLower(text)
	rest = strings.ReplaceAll(rest, interpreterChoiceSentence, " ")
	for _, form := range []string{answer, strings.ReplaceAll(answer, "_", " "), strings.ReplaceAll(answer, "_", "-"), strings.ReplaceAll(answer, "_", "")} {
		rest = strings.ReplaceAll(rest, strings.ToLower(form), " ")
	}
	return !strings.ContainsFunc(rest, unicode.IsLetter)
}

// definitionDigest identifies the definition a person read when writing or
// checking the display text of one question: its instructions and its
// choices with their descriptions, in request order.
func definitionDigest(def QuestionDefinition) string {
	raw, _ := json.Marshal(struct {
		Instructions string              `json:"instructions"`
		Choices      []map[string]string `json:"choices"`
	}{def.Instructions, def.Choices})
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:8])
}
