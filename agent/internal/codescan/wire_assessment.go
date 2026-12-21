package codescan

import (
	"strings"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

type savedResolution struct {
	Question        string   `json:"question"`
	Blocker         *gap     `json:"blocker"`
	Verified        bool     `json:"verified"`
	Discharged      bool     `json:"discharged"`
	Rejection       string   `json:"rejection"`
	Dependency      *int     `json:"dependency"`
	Citation        []string `json:"citation"`
	CitedSpans      []span   `json:"cited_spans"`
	Verifier        string   `json:"verifier"`
	QuestionVersion string   `json:"question_version"`
	Answer          string   `json:"answer"`
	Provider        string   `json:"provider"`
	Model           string   `json:"model"`
	Probability     *float64 `json:"probability"`
	// OutsideProbability is saved with a closing answer about the origin of a function's values.
	OutsideProbability *float64 `json:"outside_probability"`
}

type savedOmission struct {
	Kind     string `json:"kind"`
	Span     span   `json:"span"`
	Bytes    int    `json:"bytes"`
	Lossless bool   `json:"lossless"`
}

type savedPathGroup struct {
	Group         int    `json:"group"`
	Key           string `json:"key"`
	RequestDigest string `json:"request_digest"`
	RequestBytes  int    `json:"request_bytes"`
	Reason        string `json:"reason"`
	Protection    string `json:"protection"`
	Status        string `json:"status"`
	FindingStatus string `json:"finding_status"`
	Dependencies  []int  `json:"dependencies"`
	Omitted       []int  `json:"omitted"`
}

type savedAnswerDetail struct {
	Choice        string   `json:"choice"`
	Confidence    *float64 `json:"confidence"`
	Probabilities []struct {
		Value       string  `json:"value"`
		Probability float64 `json:"probability"`
	} `json:"probabilities"`
}

// Apply native assessment requirements even without a manifest. The coverage
// profile additionally proves the cited chain and its claim partition.
func validateNativeAssessment(use scanUse, uses map[string]scanUse) error {
	a := use.Assessment
	if !validNativeAssessmentState(a.Status) || a.FindingStatus != "" && !validAssessmentStatus(a.FindingStatus) {
		return referenceError("invalid saved assessment status")
	}
	if a.DeduplicatedFrom != "" && !validAssessmentOrigin(use, uses[a.DeduplicatedFrom]) {
		return referenceError("invalid assessment reuse origin")
	}
	var blockers map[gap]bool
	for _, resolution := range a.Resolutions {
		if resolution.Dependency != nil && (*resolution.Dependency < 0 || *resolution.Dependency >= len(use.Dependencies)) {
			return referenceError("assessment resolution dependency is out of bounds")
		}
		if !resolution.Discharged {
			continue
		}
		if !resolution.Verified || len(resolution.Citation) == 0 || resolution.Dependency == nil && resolution.Blocker == nil {
			return referenceError("assessment discharge lacks verified saved support")
		}
		if resolution.Blocker != nil {
			if blockers == nil {
				blockers = assessmentDischargeBlockers(use)
			}
			if !blockers[*resolution.Blocker] {
				return referenceError("assessment discharge names an unrelated blocker")
			}
		}
	}
	for _, group := range a.PathGroups {
		if group.Group < 0 || group.Key == "" || group.RequestBytes < 0 || !validNativeAssessmentState(group.Status) ||
			group.FindingStatus != "" && !validAssessmentStatus(group.FindingStatus) ||
			!validAssessmentPaths(group, len(use.Dependencies)) {
			return referenceError("invalid assessment path group")
		}
	}
	for _, o := range a.Omissions {
		if o.Kind == "" || o.Bytes < 0 {
			return referenceError("invalid assessment evidence omission")
		}
	}
	return nil
}

// maxFunctionLines is how many lines of each kind the scanner saves with a function.
const maxFunctionLines = 8

// The limits of a closing answer about the origin of a function's values, as the scanner
// applies them (analysis.OriginFloor, analysis.OriginOutsideCeiling).
const (
	originFloor          = .5
	originOutsideCeiling = .25
)

// validFunctionResult checks a result below a function that the project does not call. It
// is never Protected. A confirmed one, and an exposure that its assessment established, has
// one answer about the origin of its values: outside, operator or project_code_only, and no
// other word. An exposure that a scanner rule established was not asked. A record that the
// origin closed has the closing answer at or above the floor, outside at or below its
// ceiling, every use of the function shown (usesShown: m is nil when the record carries no
// uses), and a value.
func validFunctionResult(u scanUse, f scanFinding, m *savedFunction) bool {
	var answers []savedResolution
	for _, r := range u.Assessment.Resolutions {
		if r.Question == "resolve_function_origin" {
			answers = append(answers, r)
			if !probability(r.Probability) || !probability(r.OutsideProbability) {
				return false
			}
		}
	}
	switch o, _, _ := scanmeaning.FinalStatus(f.Status); {
	case o == scanmeaning.OutcomeProtected:
		return false
	case o == scanmeaning.OutcomeConfirmed || o == scanmeaning.OutcomeExposed &&
		scanmeaning.StatusFromAssessment(f.Status, u.Assessment.Status, u.Assessment.FindingStatus, len(u.Assessment.Blocking) > 0):
		return len(answers) == 1 && oneOf(answers[0].Answer, "outside", "operator", "project_code_only")
	case o == scanmeaning.OutcomeNotApplicable && strings.HasPrefix(u.Assessment.Reason, "Not reachable from outside"):
		a := answers
		hasValue := false
		for _, d := range u.Dependencies {
			hasValue = hasValue || d.Source.Text != ""
		}
		return len(a) == 1 && oneOf(a[0].Answer, "operator", "project_code_only") && usesShown(m) && hasValue &&
			(a[0].Probability == nil || *a[0].Probability >= originFloor) && (a[0].OutsideProbability == nil || *a[0].OutsideProbability <= originOutsideCeiling)
	}
	return true
}

// usesShown says whether a record shows every use of its function that the scanner found:
// the uses were collected and no call was left out. A route known only by its form carries
// none yet (issue 328), so its record cannot be closed. The scanner's reader has the same
// rule (analysis.UsesShown).
func usesShown(m *savedFunction) bool {
	return m != nil && m.CallsLeftOut == 0
}

func probability(p *float64) bool {
	return p == nil || *p >= 0 && *p <= 1
}

func validNativeAssessmentState(state string) bool {
	return oneOf(state, "not_run", "failed", "completed")
}

func validAssessmentOrigin(member, origin scanUse) bool {
	a, b := member.Assessment, origin.Assessment
	return origin.ID != "" && origin.ID != member.ID && origin.Kind == member.Kind &&
		a.Status == "completed" && b.Status == "completed" && b.DeduplicatedFrom == "" &&
		isHex(a.RequestDigest, 64) && a.RequestDigest == b.RequestDigest &&
		a.QuestionVersion != "" && a.QuestionVersion == b.QuestionVersion &&
		a.Provider != "" && a.Provider == b.Provider && a.Model != "" && a.Model == b.Model
}

func assessmentDischargeBlockers(use scanUse) map[gap]bool {
	blockers := make(map[gap]bool, len(use.Gaps))
	add := func(gaps []gap) {
		for _, g := range gaps {
			blockers[g] = true
		}
	}
	add(use.Gaps)
	if complete := use.Completeness; complete != nil {
		add(complete.Blockers)
		add(complete.Coverage)
		add(complete.Judged)
		add(complete.Resolved)
	}
	return blockers
}

func validAssessmentPaths(group savedPathGroup, limit int) bool {
	seen := make(map[int]bool, len(group.Dependencies)+len(group.Omitted))
	for _, indices := range [][]int{group.Dependencies, group.Omitted} {
		for _, d := range indices {
			if d < 0 || d >= limit || seen[d] {
				return false
			}
			seen[d] = true
		}
	}
	return true
}
