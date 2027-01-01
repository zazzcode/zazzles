package scanplan

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// StepSchema is the schema identifier of a remediate scan-plan set request.
const StepSchema = "zazzles.scan.plan-step/v1"

// Step names accepted by remediate scan-plan set.
const (
	StepSpecification = "specification"
	StepAnswers       = "answers"
	StepDecision      = "decision"
	StepApprove       = "approve"
	StepFix           = "fix"
	StepLooked        = "looked"
)

// RefusalError indicates one or more business-rule or validation violations
// that cause the CLI to print one line per violation, change nothing, and exit 3.
type RefusalError struct {
	Lines []string
}

func (e *RefusalError) Error() string {
	return strings.Join(e.Lines, "\n")
}

// StepRequest is the JSON input passed to remediate scan-plan set.
type StepRequest struct {
	Schema     string          `json:"schema"`
	Item       string          `json:"item"`
	WorkSHA256 string          `json:"work_sha256"`
	Step       string          `json:"step"`
	SpecFile   string          `json:"spec_file,omitempty"`
	SpecPath   string          `json:"spec_path,omitempty"`
	Unit       string          `json:"unit,omitempty"`
	State      string          `json:"state,omitempty"`
	Number     int             `json:"number,omitempty"`
	URL        string          `json:"url,omitempty"`
	Tests      string          `json:"tests,omitempty"`
	Note       string          `json:"note,omitempty"`
	Answers    []FindingAnswer `json:"answers,omitempty"`
	Question   string          `json:"question,omitempty"`
	Answer     string          `json:"answer,omitempty"`
	Date       string          `json:"date,omitempty"`
	For        string          `json:"for,omitempty"`
	StillThere []string        `json:"still_there,omitempty"`
}

// SetOptions configures Set.
type SetOptions struct {
	RequestPath string
	TargetDir   string
	PlansDir    string
	Now         func() time.Time
}

// SetResult summarizes a successful remediate scan-plan set operation.
type SetResult struct {
	Kind       string `json:"kind"`
	Path       string `json:"path"`
	WorkSHA256 string `json:"work_sha256"`
	Item       string `json:"item"`
	Step       string `json:"step"`
	State      string `json:"state"`
}

// Set validates and applies one step request to remediation-work.json atomically.
func Set(opts SetOptions) (SetResult, error) {
	if opts.RequestPath == "" {
		return SetResult{}, errors.New("REQUEST.json path is required")
	}
	reqBytes, err := readRegularFile(opts.RequestPath)
	if err != nil {
		return SetResult{}, err
	}
	var req StepRequest
	if err := decodeStrictJSON(reqBytes, &req); err != nil {
		return SetResult{}, &RefusalError{Lines: []string{fmt.Sprintf("invalid step request: %v", err)}}
	}

	plansDir, err := ResolvePlansFolder(opts.TargetDir, opts.PlansDir)
	if err != nil {
		return SetResult{}, err
	}
	plan, planBytes, err := LoadPlan(plansDir)
	if err != nil {
		return SetResult{}, err
	}
	var phasesPtr *Phases
	if ph, _, hasPhases, err := LoadOptionalPhases(plansDir); err != nil {
		return SetResult{}, &RefusalError{Lines: []string{err.Error()}}
	} else if hasPhases {
		if errs := CheckPhases(plan, planBytes, ph); len(errs) > 0 {
			return SetResult{}, &RefusalError{Lines: errs}
		}
		phasesPtr = &ph
	}

	work, workBytes, hasWork, err := LoadOptionalWork(plansDir)
	if err != nil {
		return SetResult{}, &RefusalError{Lines: []string{err.Error()}}
	}
	currentSHA := ""
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	if !hasWork {
		work = EmptyWork(planBytes, nowFn())
	} else {
		if errs := ValidateWork(plan, planBytes, phasesPtr, work); len(errs) > 0 {
			return SetResult{}, &RefusalError{Lines: errs}
		}
		currentSHA = SHA256(workBytes)
	}

	updated, err := ApplyStep(plan, planBytes, phasesPtr, work, currentSHA, req, nowFn())
	if err != nil {
		return SetResult{}, err
	}
	outBytes, err := MarshalWork(updated)
	if err != nil {
		return SetResult{}, err
	}
	workPath := filepath.Join(plansDir, WorkFileName)
	if err := writeAtomicReplace(workPath, outBytes); err != nil {
		return SetResult{}, err
	}
	st := ComputeState(plan, phasesPtr, updated)
	return SetResult{
		Kind:       "work",
		Path:       workPath,
		WorkSHA256: SHA256(outBytes),
		Item:       req.Item,
		Step:       req.Step,
		State:      st.ItemState[req.Item],
	}, nil
}

// ApplyStep validates req against plan, phases, work, and currentWorkSHA, and
// returns the updated Work without mutating work on failure.
func ApplyStep(plan Plan, planBytes []byte, phases *Phases, work Work, currentWorkSHA string, req StepRequest, now time.Time) (Work, error) {
	var errs []string
	if req.Schema != StepSchema {
		errs = append(errs, fmt.Sprintf("step schema is %q, want %q", req.Schema, StepSchema))
	}
	if req.WorkSHA256 != currentWorkSHA {
		errs = append(errs, fmt.Sprintf("work_sha256 %q does not match current remediation-work.json (%q); run show again", req.WorkSHA256, currentWorkSHA))
	}
	planItem, ok := findPlanItem(plan, req.Item)
	if !ok {
		errs = append(errs, fmt.Sprintf("unknown item %q", req.Item))
	}
	if len(errs) > 0 {
		return Work{}, &RefusalError{Lines: errs}
	}

	next := cloneWork(work)
	next.ReadAt = now.UTC().Format(time.RFC3339)

	var stepErrs []string
	switch req.Step {
	case StepSpecification:
		stepErrs = applySpecification(&next, req)
	case StepAnswers:
		stepErrs = applyAnswers(&next, req)
	case StepDecision:
		stepErrs = applyDecision(&next, req)
	case StepApprove:
		stepErrs = applyApprove(plan, phases, &next, planItem, req)
	case StepFix:
		stepErrs = applyFix(&next, req)
	case StepLooked:
		stepErrs = applyLooked(plan, &next, planItem, req)
	default:
		stepErrs = []string{fmt.Sprintf("unknown step %q", req.Step)}
	}
	if len(stepErrs) > 0 {
		return Work{}, &RefusalError{Lines: stepErrs}
	}

	if vErrs := ValidateWork(plan, planBytes, phases, next); len(vErrs) > 0 {
		return Work{}, &RefusalError{Lines: vErrs}
	}
	return next, nil
}

func applySpecification(w *Work, req StepRequest) []string {
	wi := getOrCreateWorkItem(w, req.Item)
	if req.SpecFile != "" {
		wi.SpecFile = req.SpecFile
	}
	nextReq := remediationplan.Request{
		Unit:   "spec",
		State:  req.State,
		Number: req.Number,
		URL:    req.URL,
		Tests:  req.Tests,
		Note:   req.Note,
	}
	if err := checkImmutableAddress(wi.Spec, nextReq); err != "" {
		return []string{fmt.Sprintf("item %q, unit \"spec\": %s", req.Item, err)}
	}
	if nextReq.State == remediationplan.WorkReady {
		if !wi.Approved.IsValid() {
			return []string{fmt.Sprintf("item %q: specification cannot become ready without owner approval", req.Item)}
		}
		if req.SpecPath != "" {
			if err := verifySpecDigest(req.SpecPath, wi.Approved.SpecSHA256); err != "" {
				return []string{fmt.Sprintf("item %q: %s", req.Item, err)}
			}
		}
	}
	wi.Spec = nextReq
	return nil
}

func applyAnswers(w *Work, req StepRequest) []string {
	if len(req.Answers) == 0 {
		return []string{fmt.Sprintf("item %q: answers step requires at least one answer", req.Item)}
	}
	seenReq := map[string]bool{}
	for _, incoming := range req.Answers {
		if seenReq[incoming.Finding] {
			return []string{fmt.Sprintf("item %q: finding %q is given twice in answers", req.Item, incoming.Finding)}
		}
		seenReq[incoming.Finding] = true
	}
	wi := getOrCreateWorkItem(w, req.Item)
	changed := false
	for _, incoming := range req.Answers {
		idx := slices.IndexFunc(wi.Answers, func(a FindingAnswer) bool { return a.Finding == incoming.Finding })
		if idx < 0 {
			wi.Answers = append(wi.Answers, incoming)
			changed = true
		} else if wi.Answers[idx] != incoming {
			wi.Answers[idx] = incoming
			changed = true
		}
	}
	// Changing an answer after owner approval invalidates the approval so the owner must re-approve.
	if changed && wi.Approved.IsValid() {
		wi.Approved = Approval{}
	}
	return nil
}

func applyDecision(w *Work, req StepRequest) []string {
	if !remediationplan.HasVisibleText(req.Question) {
		return []string{fmt.Sprintf("item %q: decision question cannot be empty", req.Item)}
	}
	wi := getOrCreateWorkItem(w, req.Item)
	d := Decision{
		Question: req.Question,
		Answer:   req.Answer,
		Date:     req.Date,
		For:      req.For,
	}
	idx := slices.IndexFunc(wi.Decisions, func(existing Decision) bool { return existing.Question == req.Question })
	if idx < 0 {
		wi.Decisions = append(wi.Decisions, d)
	} else {
		wi.Decisions[idx] = d
	}
	return nil
}

func applyApprove(plan Plan, phases *Phases, w *Work, planItem PlanItem, req StepRequest) []string {
	var errs []string
	if !validDate(req.Date) {
		errs = append(errs, fmt.Sprintf("item %q: approve date %q must be YYYY-MM-DD", req.Item, req.Date))
	}
	if req.SpecPath == "" {
		errs = append(errs, fmt.Sprintf("item %q: approve requires spec_path", req.Item))
	}
	wi := findWorkItem(w, req.Item)
	if wi == nil {
		return append(errs, fmt.Sprintf("item %q: cannot approve before a specification exists", req.Item))
	}
	for _, d := range wi.Decisions {
		if !remediationplan.HasVisibleText(d.Answer) {
			errs = append(errs, fmt.Sprintf("item %q: cannot approve while decision %q has no answer", req.Item, d.Question))
		}
	}
	if planItem.Kind != KindProtection {
		st := ComputeState(plan, phases, *w)
		answered := map[string]bool{}
		for _, a := range wi.Answers {
			answered[a.Finding] = true
		}
		for _, f := range planItem.Findings {
			if !answered[f.ID] && st.FindingSettlement[f.ID] == "" {
				errs = append(errs, fmt.Sprintf("item %q: cannot approve while finding %q has no answer and is not settled", req.Item, f.ID))
			}
		}
	}
	if len(errs) > 0 {
		return errs
	}
	specBytes, err := readRegularFile(req.SpecPath)
	if err != nil {
		return []string{fmt.Sprintf("item %q: cannot read spec_path: %v", req.Item, err)}
	}
	wi.Approved = Approval{
		Date:       req.Date,
		SpecSHA256: SHA256(specBytes),
	}
	return nil
}

func applyFix(w *Work, req StepRequest) []string {
	wi := getOrCreateWorkItem(w, req.Item)
	unit := req.Unit
	if !strings.HasPrefix(unit, "fix-") {
		return []string{fmt.Sprintf("item %q: fix unit %q must be fix-1, fix-2, ...", req.Item, unit)}
	}
	n, err := strconv.Atoi(strings.TrimPrefix(unit, "fix-"))
	if err != nil || n < 1 {
		return []string{fmt.Sprintf("item %q: fix unit %q must be fix-1, fix-2, ...", req.Item, unit)}
	}
	nextReq := remediationplan.Request{
		Unit:   unit,
		State:  req.State,
		Number: req.Number,
		URL:    req.URL,
		Tests:  req.Tests,
		Note:   req.Note,
	}
	if nextReq.State == remediationplan.WorkOpen || nextReq.State == remediationplan.WorkReady || nextReq.State == remediationplan.WorkMerged {
		if !wi.Approved.IsValid() {
			return []string{fmt.Sprintf("item %q, unit %q: fix cannot be %s without owner approval", req.Item, unit, nextReq.State)}
		}
	}
	if nextReq.State == remediationplan.WorkOpen || nextReq.State == remediationplan.WorkReady {
		if req.SpecPath == "" {
			return []string{fmt.Sprintf("item %q, unit %q: spec_path is required when fix state is %s", req.Item, unit, nextReq.State)}
		}
		if msg := verifySpecDigest(req.SpecPath, wi.Approved.SpecSHA256); msg != "" {
			return []string{fmt.Sprintf("item %q, unit %q: %s", req.Item, unit, msg)}
		}
	}

	idx := slices.IndexFunc(wi.Fixes, func(fx remediationplan.Request) bool { return fx.Unit == unit })
	if idx >= 0 {
		if msg := checkImmutableAddress(wi.Fixes[idx], nextReq); msg != "" {
			return []string{fmt.Sprintf("item %q, unit %q: %s", req.Item, unit, msg)}
		}
		wi.Fixes[idx] = nextReq
		return nil
	}
	if n != len(wi.Fixes)+1 {
		return []string{fmt.Sprintf("item %q: next fix unit must be fix-%d, got %q", req.Item, len(wi.Fixes)+1, unit)}
	}
	wi.Fixes = append(wi.Fixes, nextReq)
	return nil
}

func applyLooked(plan Plan, w *Work, planItem PlanItem, req StepRequest) []string {
	lastWholeIdx := -1
	for i, s := range w.Scans {
		if s.Whole {
			lastWholeIdx = i
		}
	}
	if lastWholeIdx < 0 {
		return []string{fmt.Sprintf("item %q: no whole scan exists to look at", req.Item)}
	}

	findingOwner := map[string]string{}
	for _, it := range plan.Items {
		for _, f := range it.Findings {
			findingOwner[f.ID] = it.ID
		}
	}

	// Compute gone state through the last whole scan's Found/Fewer reopening
	// (using the exact same transition helper as ComputeState).
	goneBefore, _ := replayScans(w.Scans[:lastWholeIdx], findingOwner)
	s := &w.Scans[lastWholeIdx]
	advanceScanReopen(*s, goneBefore)

	pendingByItem := pendingFindingsForWholeScan(*s, goneBefore, findingOwner)
	missingList := pendingByItem[req.Item]
	if len(missingList) == 0 {
		return []string{fmt.Sprintf("item %q: nothing is missing in the last whole scan", req.Item)}
	}
	missingForItem := make(map[string]bool, len(missingList))
	for _, fid := range missingList {
		missingForItem[fid] = true
	}

	// Check if a later scan (after lastWholeIdx) found any finding of this item again.
	foundSince := map[string]bool{}
	for _, later := range w.Scans[lastWholeIdx+1:] {
		for _, fid := range later.Found {
			if findingOwner[fid] == req.Item {
				foundSince[fid] = true
			}
		}
	}

	var errs []string
	stillSet := map[string]bool{}
	for _, fid := range req.StillThere {
		if stillSet[fid] {
			errs = append(errs, fmt.Sprintf("item %q: finding %q is given twice in still_there", req.Item, fid))
			continue
		}
		if findingOwner[fid] != req.Item {
			errs = append(errs, fmt.Sprintf("item %q: still_there names finding %q that does not belong to it", req.Item, fid))
			continue
		}
		if !missingForItem[fid] {
			errs = append(errs, fmt.Sprintf("item %q: still_there names finding %q that is not missing in the last whole scan", req.Item, fid))
			continue
		}
		stillSet[fid] = true
	}
	for _, fid := range sortedKeys(missingForItem) {
		if foundSince[fid] && !stillSet[fid] {
			errs = append(errs, fmt.Sprintf("item %q: finding %q was found by a later scan and cannot be marked gone", req.Item, fid))
		}
	}
	if len(errs) > 0 {
		return errs
	}

	// Update/replace this item's LookRecord on the last whole scan, then verify every fewer group.
	lr := LookRecord{
		Item:       req.Item,
		StillThere: sortedKeys(stillSet),
		Note:       req.Note,
	}
	idx := slices.IndexFunc(s.Looked, func(existing LookRecord) bool { return existing.Item == req.Item })
	if idx < 0 {
		s.Looked = append(s.Looked, lr)
	} else {
		s.Looked[idx] = lr
	}
	return validateFewerLooks(req.Item, s, findingOwner, goneBefore)
}

func validateFewerLooks(itemID string, s *ScanRecord, findingOwner map[string]string, goneBefore map[string]bool) []string {
	lookedItems := map[string]map[string]bool{}
	for _, rec := range s.Looked {
		m := map[string]bool{}
		for _, fid := range rec.StillThere {
			m[fid] = true
		}
		lookedItems[rec.Item] = m
	}
	for _, fg := range s.Fewer {
		remaining := 0
		for _, fid := range fg.Findings {
			if goneBefore[fid] {
				continue
			}
			owner := findingOwner[fid]
			if stillMap, looked := lookedItems[owner]; !looked || stillMap[fid] {
				remaining++
			}
		}
		if remaining < fg.Found {
			return []string{fmt.Sprintf("item %q: fewer group %v requires at least %d still_there, leaving only %d", itemID, fg.Findings, fg.Found, remaining)}
		}
	}
	return nil
}

func checkImmutableAddress(prev, next remediationplan.Request) string {
	if prev.State != remediationplan.WorkMerged && prev.State != remediationplan.WorkClosed {
		return ""
	}
	if prev.URL != next.URL || prev.PR() != next.PR() {
		return fmt.Sprintf("cannot change pull request address or number once %s", prev.State)
	}
	return ""
}

func verifySpecDigest(specPath, wantSHA string) string {
	data, err := readRegularFile(specPath)
	if err != nil {
		return fmt.Sprintf("cannot read spec_path: %v", err)
	}
	got := SHA256(data)
	if got != wantSHA {
		return fmt.Sprintf("specification changed since owner approval (%s != %s)", got[:12], wantSHA[:12])
	}
	return ""
}

func findPlanItem(plan Plan, itemID string) (PlanItem, bool) {
	for _, it := range plan.Items {
		if it.ID == itemID {
			return it, true
		}
	}
	return PlanItem{}, false
}

func findWorkItem(w *Work, itemID string) *WorkItem {
	for i := range w.Items {
		if w.Items[i].Item == itemID {
			return &w.Items[i]
		}
	}
	return nil
}

func getOrCreateWorkItem(w *Work, itemID string) *WorkItem {
	if wi := findWorkItem(w, itemID); wi != nil {
		return wi
	}
	w.Items = append(w.Items, WorkItem{
		Item:      itemID,
		Spec:      remediationplan.Untouched("spec"),
		Fixes:     []remediationplan.Request{},
		Answers:   []FindingAnswer{},
		Decisions: []Decision{},
	})
	return &w.Items[len(w.Items)-1]
}

func cloneWork(w Work) Work {
	out := w
	out.Items = make([]WorkItem, len(w.Items))
	for i, wi := range w.Items {
		cp := wi
		cp.Fixes = slices.Clone(wi.Fixes)
		cp.Answers = slices.Clone(wi.Answers)
		cp.Decisions = slices.Clone(wi.Decisions)
		out.Items[i] = cp
	}
	out.Scans = make([]ScanRecord, len(w.Scans))
	for i, s := range w.Scans {
		cp := s
		cp.Files = slices.Clone(s.Files)
		cp.Merged = slices.Clone(s.Merged)
		cp.Found = slices.Clone(s.Found)
		cp.Missing = slices.Clone(s.Missing)
		cp.Fewer = make([]FewerGroup, len(s.Fewer))
		for j, fg := range s.Fewer {
			cp.Fewer[j] = FewerGroup{Findings: slices.Clone(fg.Findings), Found: fg.Found}
		}
		cp.Looked = make([]LookRecord, len(s.Looked))
		for j, lr := range s.Looked {
			cp.Looked[j] = LookRecord{Item: lr.Item, StillThere: slices.Clone(lr.StillThere), Note: lr.Note}
		}
		cp.New = slices.Clone(s.New)
		out.Scans[i] = cp
	}
	return out
}
