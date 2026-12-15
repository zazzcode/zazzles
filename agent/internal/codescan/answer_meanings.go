package codescan

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"strings"
)

// answer_meanings.json is written from the scanner's catalog by
// go test ./scan/internal/analysispacks -run TestAnswerMeaningCatalogFile -update.
// It says what each model question asks and what each answer claims. It is
// display text: nothing here changes an item, its order or its status.
//
//go:embed answer_meanings.json
var answerMeaningsJSON []byte

type questionMeaning struct {
	Asks        string            `json:"asks"`
	GeneralForm bool              `json:"general_form"`
	Answers     map[string]string `json:"answers"`
}

type answerMeaningCatalog struct {
	Note     string                                `json:"note"`
	Versions map[string]map[string]questionMeaning `json:"versions"`
}

var answerMeanings = func() answerMeaningCatalog {
	var c answerMeaningCatalog
	d := json.NewDecoder(bytes.NewReader(answerMeaningsJSON))
	d.DisallowUnknownFields()
	if err := d.Decode(&c); err != nil || strings.TrimSpace(c.Note) == "" || len(c.Versions) == 0 {
		panic("codescan: invalid embedded answer_meanings.json")
	}
	return c
}()

// answerMeaning is what the model claimed by one answer under one question
// version, or nil when this build has no text for that version, question or
// answer. It never falls back to a similar entry.
func answerMeaning(version, question, answer string) *string {
	text, ok := answerMeanings.Versions[version][question].Answers[answer]
	if !ok {
		return nil
	}
	return &text
}

// modelAnswersNote is the fixed line on every packet item, so an item read on
// its own still says how to read its answers.
const modelAnswersNote = "The answers and their meanings are the model's claims, not proof; they never close an item."

// packetQuestion is one question as a response names it once.
type packetQuestion struct {
	Asks        string `json:"asks"`
	GeneralForm bool   `json:"general_form"`
}

// packetAnswerMeanings holds the fixed note and, by question version and
// question, each known question that has a row in the response.
type packetAnswerMeanings struct {
	Note      string                               `json:"note"`
	Questions map[string]map[string]packetQuestion `json:"questions"`
}

func responseAnswerMeanings(packets []packet) packetAnswerMeanings {
	out := packetAnswerMeanings{Note: answerMeanings.Note, Questions: map[string]map[string]packetQuestion{}}
	for _, p := range packets {
		if p.QuestionVersion == nil {
			continue
		}
		version := *p.QuestionVersion
		for _, row := range p.ModelAnswers {
			q, ok := answerMeanings.Versions[version][row.Question]
			if !ok {
				continue
			}
			if out.Questions[version] == nil {
				out.Questions[version] = map[string]packetQuestion{}
			}
			out.Questions[version][row.Question] = packetQuestion{Asks: q.Asks, GeneralForm: q.GeneralForm}
		}
	}
	return out
}
