package report

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// modelAnswerView is the line under a finding that shows the decision model's
// saved answers and how sure it was. The Agent packet derives the same rows by
// the same rules (agent/internal/codescan/packet_answers.go); a test over one
// saved report holds the two together. Nothing here filters, ranks or changes
// a finding.
type modelAnswerView struct {
	FindingID            string
	Completed            bool
	Rows                 []modelAnswerRow
	PathGroup            bool
	GroupKey             string
	StatusFromAssessment bool
}

// modelAnswerRow holds two independent saved figures: Probability is the
// probability the provider reported for this answer, and Confidence is the
// provider's separate figure for how sure it was. Asks, Meaning and
// NextMeaning come from the answer-meaning catalog and are empty when it has
// no entry; they are never saved.
type modelAnswerRow struct {
	Question, Answer        string
	Probability, Confidence *float64
	RunnerUp                *analysis.ChoiceProbability
	Asks                    string
	GeneralForm             bool
	Meaning, NextMeaning    string
}

// scannerWrittenAnswers lists, by question-version prefix, the answers that
// scanner policy writes itself. They are not answers of the model.
var scannerWrittenAnswers = map[string]string{
	"document-operation-": "injection_protection",
	"sql-text-operation-": "injection_protection",
}

func modelAnswers(f *analysis.Finding, u *analysis.CandidateUse) modelAnswerView {
	a := u.Assessment
	v := modelAnswerView{FindingID: f.ID}
	if a.Status != "completed" {
		return v
	}
	v.Completed, v.StatusFromAssessment = true, scanmeaning.StatusFromAssessment(f.Status, a.Status, a.FindingStatus, len(a.BlockingGaps) > 0)
	if len(a.PathGroups) > 0 {
		v.PathGroup, v.GroupKey = true, answeredPathGroup(a.PathGroups)
	}
	for question, answer := range a.Answers {
		if scannerWrote(a.QuestionVersion, question) {
			continue
		}
		row := modelAnswerRow{Question: question, Answer: answer}
		if q, ok := analysispacks.QuestionMeaningOf(a.QuestionVersion, question); ok {
			row.Asks, row.GeneralForm, row.Meaning = q.Asks, q.GeneralForm, q.Answers[answer]
		}
		if detail, ok := a.AnswerDetails[question]; ok {
			row.Probability, row.Confidence, row.RunnerUp = ownProbability(detail, answer), detail.Confidence, runnerUp(detail, answer)
			if row.RunnerUp != nil {
				row.NextMeaning, _ = analysispacks.AnswerMeaning(a.QuestionVersion, question, row.RunnerUp.Value)
			}
		}
		v.Rows = append(v.Rows, row)
	}
	slices.SortFunc(v.Rows, func(x, y modelAnswerRow) int { return cmp.Compare(x.Question, y.Question) })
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

// answeredPathGroup names the group whose answers the judge kept
// (scanmeaning.AnsweredPathGroup), empty when there is none.
func answeredPathGroup(groups []analysis.PathGroupResult) string {
	read := make([]scanmeaning.PathGroup, len(groups))
	for i, g := range groups {
		read[i] = scanmeaning.PathGroup{SavedStatus: g.Status, SavedFindingStatus: g.FindingStatus}
	}
	if i := scanmeaning.AnsweredPathGroup(read); i >= 0 {
		return groups[i].Key
	}
	return ""
}

// ownProbability is the saved probability of the chosen answer, if any.
func ownProbability(detail analysis.AnswerDetail, answer string) *float64 {
	for _, p := range detail.Probabilities {
		if p.Value == answer {
			return &p.Probability
		}
	}
	return nil
}

// runnerUp is the most probable choice other than the answer, ties broken by
// choice name.
func runnerUp(detail analysis.AnswerDetail, answer string) *analysis.ChoiceProbability {
	var best *analysis.ChoiceProbability
	for _, p := range detail.Probabilities {
		if p.Value == answer {
			continue
		}
		if best == nil || p.Probability > best.Probability || p.Probability == best.Probability && p.Value < best.Value {
			best = &analysis.ChoiceProbability{Value: p.Value, Probability: p.Probability}
		}
	}
	return best
}

// score shows a saved score to two decimals, as saved and not rescaled.
func score(v any) string {
	switch x := v.(type) {
	case *float64:
		if x != nil {
			return fmt.Sprintf("%.2f", *x)
		}
	case float64:
		return fmt.Sprintf("%.2f", x)
	}
	return ""
}
