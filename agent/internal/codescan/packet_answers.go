package codescan

import (
	"cmp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

// packetModelAnswer is one saved answer of the decision model with the
// scores the provider reported for it. Probability is the probability the
// provider reported for this answer; confidence is the provider's separate
// figure for how sure it was. They are independent and shown as saved: not rescaled,
// not calibrated and not comparable across providers or models. Meaning is
// what the model claimed by the answer, or nil when this build has no text
// for it.
type packetModelAnswer struct {
	Question    string          `json:"question"`
	Answer      string          `json:"answer"`
	Meaning     *string         `json:"meaning"`
	Probability *float64        `json:"probability"`
	Confidence  *float64        `json:"confidence"`
	RunnerUp    *packetRunnerUp `json:"runner_up"`
}

type packetRunnerUp struct {
	Answer      string  `json:"answer"`
	Meaning     *string `json:"meaning"`
	Probability float64 `json:"probability"`
}

// packetAnswersFrom names where the saved answers came from: the record's own
// request, or the one path group whose answers the scanner kept.
type packetAnswersFrom struct {
	Source   string  `json:"source"`
	GroupKey *string `json:"group_key"`
}

type packetAnswerView struct {
	Version              *string
	Rows                 []packetModelAnswer
	From                 packetAnswersFrom
	StatusFromAssessment bool
}

// scannerWrittenAnswers lists, by question-version prefix, the answers that
// Go policy writes itself. They are not answers of the model.
var scannerWrittenAnswers = map[string]string{
	"document-operation-": "injection_protection",
	"sql-text-operation-": "injection_protection",
}

// packetAnswers derives the model's saved answers for one item. Confidence
// informs the reader only: nothing here filters, ranks or changes an item.
func packetAnswers(a assessment, status string) packetAnswerView {
	v := packetAnswerView{Rows: []packetModelAnswer{}, From: packetAnswersFrom{Source: "record"}}
	if a.Status != "completed" {
		return v
	}
	v.StatusFromAssessment = scanmeaning.StatusFromAssessment(status, a.Status, a.FindingStatus, len(a.Blocking) > 0)
	v.Version = nonempty(a.QuestionVersion)
	if len(a.PathGroups) > 0 {
		v.From.Source = "path_group"
		v.From.GroupKey = answeredPathGroup(a.PathGroups)
	}
	for question, answer := range a.Answers {
		if scannerWrote(a.QuestionVersion, question) {
			continue
		}
		row := packetModelAnswer{Question: question, Answer: answer, Meaning: answerMeaning(a.QuestionVersion, question, answer)}
		if detail, ok := a.AnswerDetails[question]; ok {
			row.Probability, row.Confidence = ownProbability(detail, answer), detail.Confidence
			row.RunnerUp = runnerUp(detail, answer)
			if row.RunnerUp != nil {
				row.RunnerUp.Meaning = answerMeaning(a.QuestionVersion, question, row.RunnerUp.Answer)
			}
		}
		v.Rows = append(v.Rows, row)
	}
	slices.SortFunc(v.Rows, func(x, y packetModelAnswer) int { return cmp.Compare(x.Question, y.Question) })
	return v
}

func scannerWrote(version, question string) bool {
	for prefix, name := range scannerWrittenAnswers {
		if strings.HasPrefix(version, prefix) && question == name {
			return true
		}
	}
	return false
}

// answeredPathGroup is the key of the group whose answers the scanner saved
// (scanmeaning.AnsweredPathGroup), nil when there is none.
func answeredPathGroup(groups []savedPathGroup) *string {
	read := make([]scanmeaning.PathGroup, len(groups))
	for i, g := range groups {
		read[i] = scanmeaning.PathGroup{SavedStatus: g.Status, SavedFindingStatus: g.FindingStatus}
	}
	if i := scanmeaning.AnsweredPathGroup(read); i >= 0 {
		return &groups[i].Key
	}
	return nil
}

// ownProbability is the saved probability of the chosen answer, if any.
func ownProbability(detail savedAnswerDetail, answer string) *float64 {
	for _, p := range detail.Probabilities {
		if p.Value == answer {
			return &p.Probability
		}
	}
	return nil
}

// runnerUp is the most probable choice other than the answer, ties broken by
// choice name.
func runnerUp(detail savedAnswerDetail, answer string) *packetRunnerUp {
	var best *packetRunnerUp
	for _, p := range detail.Probabilities {
		if p.Value == answer {
			continue
		}
		if best == nil || p.Probability > best.Probability || p.Probability == best.Probability && p.Value < best.Answer {
			best = &packetRunnerUp{Answer: p.Value, Probability: p.Probability}
		}
	}
	return best
}
