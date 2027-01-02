package scanplanpage

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/agent/internal/scanplan"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

type progressView struct {
	ReadAt        string
	WorkJSON      string
	ToLookAt      []lookAtView
	OpenDecisions []openDecisionView
	StillRelease  []laterFixView
	NewFindings   []newFindingView
}

type partProgressView struct {
	HasProgress bool
	SharedDone  int
	SharedTotal int
	EntryDone   int
	EntryTotal  int
	ReviewDone  int
	ReviewTotal int
}

type lookAtView struct {
	ItemNumber int
	ItemName   string
	Findings   []string
}

type openDecisionView struct {
	ItemNumber int
	ItemName   string
	Question   string
	ScopeLabel string
}

type laterFixView struct {
	ItemNumber int
	ItemName   string
	Unit       string
	PRLabel    string
	PRURL      string
	State      string
	StateLabel string
	Tests      string
	TestsLabel string
	Note       string
}

type newFindingView struct {
	Type     string
	File     string
	Line     int
	ItemName string
}

type clientPR struct {
	Unit       string `json:"unit"`
	Label      string `json:"label"`
	URL        string `json:"url,omitempty"`
	State      string `json:"state"`
	StateLabel string `json:"state_label"`
	Tests      string `json:"tests,omitempty"`
	TestsLabel string `json:"tests_label,omitempty"`
	Note       string `json:"note,omitempty"`
}

type clientAnswer struct {
	Finding    string   `json:"finding"`
	Type       string   `json:"type"`
	Where      string   `json:"where,omitempty"`
	Answer     string   `json:"answer,omitempty"`
	AnswerText string   `json:"answer_text,omitempty"`
	By         string   `json:"by,omitempty"`
	Note       string   `json:"note,omitempty"`
	Settled    string   `json:"settled,omitempty"`
	EntryPts   []string `json:"entry_points,omitempty"`
}

type clientDecision struct {
	Question   string `json:"question"`
	Answer     string `json:"answer,omitempty"`
	Date       string `json:"date,omitempty"`
	For        string `json:"for"`
	ScopeLabel string `json:"scope_label"`
}

type clientWorkItem struct {
	State        string           `json:"state"`
	StateLabel   string           `json:"state_label"`
	LockedPhase  int              `json:"locked_phase,omitempty"`
	OrigPhase    int              `json:"orig_phase,omitempty"`
	HasWork      bool             `json:"has_work"`
	SpecFile     string           `json:"spec_file,omitempty"`
	ApprovedDate string           `json:"approved_date,omitempty"`
	Spec         *clientPR        `json:"spec,omitempty"`
	Fixes        []clientPR       `json:"fixes,omitempty"`
	Answers      []clientAnswer   `json:"answers,omitempty"`
	Decisions    []clientDecision `json:"decisions,omitempty"`
	ClearedBy    []string         `json:"cleared_by,omitempty"`
}

func buildProgress(plan scanplan.Plan, phases *scanplan.Phases, work *scanplan.Work) (*progressView, map[string]partProgressView, map[string]*clientWorkItem, error) {
	if work == nil {
		return nil, nil, nil, nil
	}
	st := scanplan.ComputeState(plan, phases, *work)
	phaseByItem := scanplan.PhaseByItem(phases)
	lastPhase := maxOccupiedPhase(phaseByItem)
	workByItem := make(map[string]scanplan.WorkItem, len(work.Items))
	for _, wi := range work.Items {
		workByItem[wi.Item] = wi
	}
	itemByID := make(map[string]scanplan.PlanItem, len(plan.Items))
	for _, it := range plan.Items {
		itemByID[it.ID] = it
	}
	rawWork, err := json.MarshalIndent(work, "", "  ")
	if err != nil {
		return nil, nil, nil, fmt.Errorf("marshal work copy: %w", err)
	}

	pv := &progressView{ReadAt: work.ReadAt, WorkJSON: string(rawWork)}
	partProg := make(map[string]partProgressView, len(plan.Parts))
	for _, p := range plan.Parts {
		partProg[p.ID] = partProgressView{HasProgress: true}
	}
	itemWork := make(map[string]*clientWorkItem, len(plan.Items))

	for _, it := range plan.Items {
		wi, hasWI := workByItem[it.ID]
		cwi := buildItemProgress(it, wi, hasWI, phaseByItem[it.ID], lastPhase, st, itemByID, pv)
		itemWork[it.ID] = cwi
		partProg[it.Part] = tallyItemProgress(partProg[it.Part], it, wi, cwi.State, st)
	}
	tallyEntryPointProgress(plan.EntryPoints, st, partProg)
	pv.NewFindings = collectNewFindings(*work, itemByID)
	return pv, partProg, itemWork, nil
}

func maxOccupiedPhase(phaseByItem map[string]int) int {
	top := 0
	for _, ph := range phaseByItem {
		if ph > top {
			top = ph
		}
	}
	return top
}

func tallyItemProgress(pp partProgressView, it scanplan.PlanItem, wi scanplan.WorkItem, state string, st scanplan.PlanState) partProgressView {
	isDone := state == scanplan.StateDone
	if (it.Kind == scanplan.KindFunction && it.Shared) || it.Kind == scanplan.KindSetting {
		pp.SharedTotal++
		if isDone {
			pp.SharedDone++
		}
	}
	answered := map[string]bool{}
	for _, a := range wi.Answers {
		answered[a.Finding] = true
	}
	for _, f := range it.Findings {
		if strings.HasPrefix(f.ID, "R-") {
			pp.ReviewTotal++
			if answered[f.ID] || st.FindingSettlement[f.ID] != "" {
				pp.ReviewDone++
			}
		}
	}
	return pp
}

func tallyEntryPointProgress(entries []scanplan.PlanEntryPoint, st scanplan.PlanState, partProg map[string]partProgressView) {
	for _, ep := range entries {
		if len(ep.Items) == 0 {
			continue
		}
		pp := partProg[ep.Part]
		pp.EntryTotal++
		allDone := true
		for _, id := range ep.Items {
			if st.ItemState[id] != scanplan.StateDone {
				allDone = false
				break
			}
		}
		if allDone {
			pp.EntryDone++
		}
		partProg[ep.Part] = pp
	}
}

func buildItemProgress(it scanplan.PlanItem, wi scanplan.WorkItem, hasWI bool, ph, lastPhase int, st scanplan.PlanState, itemByID map[string]scanplan.PlanItem, pv *progressView) *clientWorkItem {
	state := st.ItemState[it.ID]
	if state == "" {
		state = scanplan.StateNotStarted
	}
	cwi := &clientWorkItem{
		State:      state,
		StateLabel: itemStateLabel(state),
		HasWork:    hasWI,
	}
	if hasWI && ph > 0 {
		cwi.OrigPhase = ph
	}
	if hasMergedFix(wi) && ph > 0 {
		cwi.LockedPhase = ph
	}
	if hasWI {
		populateWorkRequestsAndDecisions(it, wi, ph, lastPhase, cwi, pv)
	}
	populateFindingAnswers(it, wi, hasWI, st, itemByID, cwi, pv)
	return cwi
}

func populateWorkRequestsAndDecisions(it scanplan.PlanItem, wi scanplan.WorkItem, ph, lastPhase int, cwi *clientWorkItem, pv *progressView) {
	cwi.SpecFile = wi.SpecFile
	if wi.Approved.IsValid() {
		cwi.ApprovedDate = wi.Approved.Date
	}
	if wi.Spec.State != "" {
		pr := toClientPR(wi.Spec, "spec")
		cwi.Spec = &pr
	}
	for i, fx := range wi.Fixes {
		pr := toClientPR(fx, fmt.Sprintf("fix-%d", i+1))
		cwi.Fixes = append(cwi.Fixes, pr)
		if i >= 1 && fx.State != "merged" && fx.State != "closed" && fx.State != "not_made" {
			if ph == 0 || ph+i > lastPhase {
				testsState, testsLabel := "", ""
				if pr.Tests != "" && pr.Tests != "not_run" {
					testsState = pr.Tests
					testsLabel = pr.TestsLabel
				}
				pv.StillRelease = append(pv.StillRelease, laterFixView{
					ItemNumber: it.Number,
					ItemName:   it.Name,
					Unit:       pr.Unit,
					PRLabel:    pr.Label,
					PRURL:      pr.URL,
					State:      pr.State,
					StateLabel: pr.StateLabel,
					Tests:      testsState,
					TestsLabel: testsLabel,
					Note:       pr.Note,
				})
			}
		}
	}
	for _, d := range wi.Decisions {
		scope := decisionScopeLabel(d.For)
		ans := strings.TrimSpace(d.Answer)
		cwi.Decisions = append(cwi.Decisions, clientDecision{
			Question:   d.Question,
			Answer:     ans,
			Date:       d.Date,
			For:        d.For,
			ScopeLabel: scope,
		})
		if ans == "" {
			pv.OpenDecisions = append(pv.OpenDecisions, openDecisionView{
				ItemNumber: it.Number,
				ItemName:   it.Name,
				Question:   d.Question,
				ScopeLabel: scope,
			})
		}
	}
}

func populateFindingAnswers(it scanplan.PlanItem, wi scanplan.WorkItem, hasWI bool, st scanplan.PlanState, itemByID map[string]scanplan.PlanItem, cwi *clientWorkItem, pv *progressView) {
	ansByFinding := make(map[string]scanplan.FindingAnswer, len(wi.Answers))
	for _, a := range wi.Answers {
		ansByFinding[a.Finding] = a
	}
	for _, f := range it.Findings {
		a, hasAns := ansByFinding[f.ID]
		settled := st.FindingSettlement[f.ID]
		if !hasAns && settled == "" && !hasWI {
			continue
		}
		where := f.File
		if f.Line > 0 {
			where = fmt.Sprintf("%s:%d", f.File, f.Line)
		}
		var epNames []string
		if it.Shared || it.Kind == scanplan.KindSetting {
			for _, ep := range f.EntryPoints {
				epNames = append(epNames, ep.Name)
			}
			slices.Sort(epNames)
			epNames = slices.Compact(epNames)
		}
		cwi.Answers = append(cwi.Answers, clientAnswer{
			Finding:    f.ID,
			Type:       f.Type,
			Where:      where,
			Answer:     a.Answer,
			AnswerText: answerLabel(a.Answer, a.By, itemByID),
			By:         a.By,
			Note:       a.Note,
			Settled:    settled,
			EntryPts:   epNames,
		})
	}
	for _, id := range st.ClearedBy[it.ID] {
		if target, ok := itemByID[id]; ok {
			cwi.ClearedBy = append(cwi.ClearedBy, fmt.Sprintf("%d. %s", target.Number, target.Name))
		} else {
			cwi.ClearedBy = append(cwi.ClearedBy, id)
		}
	}
	if missingIDs := st.NeedsLook[it.ID]; len(missingIDs) > 0 {
		pv.ToLookAt = append(pv.ToLookAt, lookAtView{
			ItemNumber: it.Number,
			ItemName:   it.Name,
			Findings:   slices.Clone(missingIDs),
		})
	}
}

func collectNewFindings(work scanplan.Work, itemByID map[string]scanplan.PlanItem) []newFindingView {
	if len(work.Scans) == 0 {
		return nil
	}
	last := work.Scans[len(work.Scans)-1]
	out := make([]newFindingView, 0, len(last.New))
	for _, nf := range last.New {
		name := nf.Item
		if it, ok := itemByID[nf.Item]; ok {
			name = fmt.Sprintf("%d. %s", it.Number, it.Name)
		}
		out = append(out, newFindingView{
			Type:     nf.Type,
			File:     nf.File,
			Line:     nf.Line,
			ItemName: name,
		})
	}
	return out
}

func hasMergedFix(wi scanplan.WorkItem) bool {
	for _, fx := range wi.Fixes {
		if fx.State == "merged" {
			return true
		}
	}
	return false
}

func toClientPR(req remediationplan.Request, fallbackUnit string) clientPR {
	unit := req.Unit
	if unit == "" {
		unit = fallbackUnit
	}
	label := ""
	if n := req.PR(); n > 0 {
		label = fmt.Sprintf("PR #%d", n)
	}
	url := ""
	if strings.HasPrefix(req.URL, "https://") {
		url = req.URL
		if label == "" {
			label = "Pull request"
		}
	}
	if label == "" && req.State != "planned" && req.State != "not_made" && req.URL != "" && req.URL != "not created yet" {
		label = req.URL
	}
	return clientPR{
		Unit:       unit,
		Label:      label,
		URL:        url,
		State:      req.State,
		StateLabel: prStateLabel(req.State),
		Tests:      req.Tests,
		TestsLabel: prTestsLabel(req.Tests),
		Note:       req.Note,
	}
}

func prStateLabel(state string) string {
	switch state {
	case "planned":
		return "planned"
	case "open":
		return "open"
	case "ready":
		return "ready for your decision"
	case "merged":
		return "merged"
	case "closed":
		return "closed"
	case "not_made":
		return "not made"
	default:
		return state
	}
}

func prTestsLabel(tests string) string {
	switch tests {
	case "passed":
		return "tests passed"
	case "failed":
		return "tests failed"
	case "not_run":
		return "tests not run"
	default:
		return ""
	}
}

func itemStateLabel(state string) string {
	switch state {
	case scanplan.StateDone:
		return "Done"
	case scanplan.StateLeftOpen:
		return "Left open"
	case scanplan.StateLook:
		return "To look at"
	case scanplan.StateMerged:
		return "Merged, not scanned again"
	case scanplan.StateNextFix:
		return "Next fix planned"
	case scanplan.StateFixReady:
		return "Fix ready for your decision"
	case scanplan.StateFixOpen:
		return "Fix open"
	case scanplan.StateSpecificationReady:
		return "Specification ready"
	case scanplan.StateApproved:
		return "Approved"
	case scanplan.StateSpecification:
		return "Specification open"
	default:
		return "Not started"
	}
}

func answerLabel(answer, by string, itemByID map[string]scanplan.PlanItem) string {
	switch answer {
	case scanplan.AnswerRepair:
		if by != "" {
			if target, ok := itemByID[by]; ok {
				return fmt.Sprintf("Repair via %d. %s", target.Number, target.Name)
			}
			return "Repair via " + by
		}
		return "Repair"
	case scanplan.AnswerNoChange:
		return "No change (not real)"
	case scanplan.AnswerNoRepair:
		return "No repair"
	case scanplan.AnswerLeftOpen:
		return "Left open"
	default:
		return ""
	}
}

func decisionScopeLabel(scope string) string {
	if scope == scanplan.DecisionForProject {
		return "project-preferences.md"
	}
	return "This item"
}
