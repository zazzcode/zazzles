package scanplan

import (
	"slices"

	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// Computed finding settlement values (derived, never stored).
const (
	SettledRepaired = "repaired"
	SettledCleared  = "cleared"
	SettledNotReal  = "not_real"
	SettledNoRepair = "no_repair"
)

// Computed item state values (derived, never stored).
const (
	StateDone               = "done"
	StateLeftOpen           = "left_open"
	StateLook               = "look"
	StateMerged             = "merged"
	StateNextFix            = "next_fix"
	StateFixReady           = "fix_ready"
	StateFixOpen            = "fix_open"
	StateSpecificationReady = "specification_ready"
	StateApproved           = "approved"
	StateSpecification      = "specification"
	StateNotStarted         = "not_started"
)

// PlanState holds derived per-finding and per-item state computed from Plan,
// optional Phases, and Work.
type PlanState struct {
	Gone              map[string]bool
	FindingSettlement map[string]string
	ItemState         map[string]string
	NeedsLook         map[string][]string // item ID -> sorted findings awaiting a look in last whole scan
	ClearedBy         map[string][]string // item ID -> sorted items whose merged+scanned fix cleared findings
}

// ComputeState derives gone findings, finding settlements, pending looks, and
// item states from plan, optional phases, and work.
func ComputeState(plan Plan, phases *Phases, work Work) PlanState {
	findingOwner := map[string]string{}
	for _, it := range plan.Items {
		for _, f := range it.Findings {
			findingOwner[f.ID] = it.ID
		}
	}
	workByItem := map[string]*WorkItem{}
	for i := range work.Items {
		wi := &work.Items[i]
		workByItem[wi.Item] = wi
	}
	activeProtections := ActiveProtections(plan, phases)

	gone, needsLook := replayScans(work.Scans, findingOwner)

	// Collect merged fixes named by any whole scan.
	scannedMergedByItem := map[string]map[string]bool{}
	for _, s := range work.Scans {
		if !s.Whole {
			continue
		}
		for _, m := range s.Merged {
			if scannedMergedByItem[m.Item] == nil {
				scannedMergedByItem[m.Item] = map[string]bool{}
			}
			scannedMergedByItem[m.Item][m.Unit] = true
		}
	}

	settlement := map[string]string{}
	clearedBy := map[string][]string{}
	for _, it := range plan.Items {
		wi := workByItem[it.ID]
		ansByFinding := map[string]FindingAnswer{}
		if wi != nil {
			for _, a := range wi.Answers {
				ansByFinding[a.Finding] = a
			}
		}
		deps := append(slices.Clone(it.StandsOn), activeProtections[it.ID]...)
		clearedSet := map[string]bool{}
		for _, f := range it.Findings {
			ans, hasAns := ansByFinding[f.ID]
			s, via := settleFinding(it.ID, f.ID, wi, ans, hasAns, deps, gone[f.ID], scannedMergedByItem)
			if s != "" {
				settlement[f.ID] = s
			}
			if via != "" {
				clearedSet[via] = true
			}
		}
		if len(clearedSet) > 0 {
			clearedBy[it.ID] = sortedKeys(clearedSet)
		}
	}

	itemState := make(map[string]string, len(plan.Items))
	for _, it := range plan.Items {
		itemState[it.ID] = computeItemState(it, workByItem[it.ID], workByItem, settlement, scannedMergedByItem)
	}

	return PlanState{
		Gone:              gone,
		FindingSettlement: settlement,
		ItemState:         itemState,
		NeedsLook:         needsLook,
		ClearedBy:         clearedBy,
	}
}

func replayScans(scans []ScanRecord, findingOwner map[string]string) (map[string]bool, map[string][]string) {
	gone := map[string]bool{}
	lastWholeIdx := -1
	for i, s := range scans {
		if s.Whole {
			lastWholeIdx = i
		}
	}
	needsLook := map[string][]string{}

	for i, s := range scans {
		advanceScanReopen(s, gone)
		if !s.Whole {
			continue
		}
		applyWholeScanLooks(s, findingOwner, gone, needsLook, i == lastWholeIdx)
	}

	pruneFoundAfterLastWhole(scans, lastWholeIdx, needsLook)
	return gone, needsLook
}

// advanceScanReopen updates gone for findings explicitly found again or equal-line
// fewer groups where the scan observed more occurrences than were previously not gone.
func advanceScanReopen(s ScanRecord, gone map[string]bool) {
	for _, fid := range s.Found {
		gone[fid] = false
	}
	for _, fg := range s.Fewer {
		notGone := 0
		for _, fid := range fg.Findings {
			if !gone[fid] {
				notGone++
			}
		}
		if fg.Found > notGone {
			for _, fid := range fg.Findings {
				gone[fid] = false
			}
		}
	}
}

// pendingFindingsForWholeScan returns the findings that need a look in whole
// scan s, grouped by owning item ID. A fewer group needs a look only when the
// scan saw strictly fewer occurrences than were not already gone.
func pendingFindingsForWholeScan(s ScanRecord, gone map[string]bool, findingOwner map[string]string) map[string][]string {
	pendingByItem := map[string][]string{}
	pendingSet := map[string]bool{}
	addPending := func(fid string) {
		if !gone[fid] && !pendingSet[fid] {
			pendingSet[fid] = true
			owner := findingOwner[fid]
			pendingByItem[owner] = append(pendingByItem[owner], fid)
		}
	}
	for _, fid := range s.Missing {
		addPending(fid)
	}
	for _, fg := range s.Fewer {
		notGone := 0
		for _, fid := range fg.Findings {
			if !gone[fid] {
				notGone++
			}
		}
		if fg.Found >= notGone {
			continue
		}
		for _, fid := range fg.Findings {
			addPending(fid)
		}
	}
	return pendingByItem
}

func applyWholeScanLooks(s ScanRecord, findingOwner map[string]string, gone map[string]bool, needsLook map[string][]string, isLastWhole bool) {
	pendingByItem := pendingFindingsForWholeScan(s, gone, findingOwner)

	lookedByItem := map[string]LookRecord{}
	for _, lr := range s.Looked {
		lookedByItem[lr.Item] = lr
	}
	for itemID, fids := range pendingByItem {
		lr, looked := lookedByItem[itemID]
		if !looked {
			if isLastWhole {
				slices.Sort(fids)
				needsLook[itemID] = fids
			}
			continue
		}
		still := map[string]bool{}
		for _, fid := range lr.StillThere {
			still[fid] = true
		}
		for _, fid := range fids {
			gone[fid] = !still[fid]
		}
	}
}

func pruneFoundAfterLastWhole(scans []ScanRecord, lastWholeIdx int, needsLook map[string][]string) {
	if lastWholeIdx < 0 || lastWholeIdx >= len(scans)-1 {
		return
	}
	foundAfter := map[string]bool{}
	for _, s := range scans[lastWholeIdx+1:] {
		for _, fid := range s.Found {
			foundAfter[fid] = true
		}
	}
	for itemID, fids := range needsLook {
		var kept []string
		for _, fid := range fids {
			if !foundAfter[fid] {
				kept = append(kept, fid)
			}
		}
		if len(kept) == 0 {
			delete(needsLook, itemID)
		} else {
			needsLook[itemID] = kept
		}
	}
}

func settleFinding(
	itemID, findingID string,
	wi *WorkItem,
	ans FindingAnswer,
	hasAns bool,
	deps []string,
	isGone bool,
	scannedMergedByItem map[string]map[string]bool,
) (string, string) {
	if hasAns {
		switch ans.Answer {
		case AnswerRepair:
			repairer := itemID
			if ans.By != "" {
				repairer = ans.By
			}
			if isGone && len(scannedMergedByItem[repairer]) > 0 {
				return SettledRepaired, ""
			}
		case AnswerNoChange:
			if wi != nil && wi.Approved.IsValid() &&
				(wi.Spec.State == remediationplan.WorkMerged || wi.Spec.State == remediationplan.WorkNotMade) {
				return SettledNotReal, ""
			}
		case AnswerNoRepair:
			return SettledNoRepair, ""
		}
		return "", ""
	}

	if isGone {
		for _, dep := range deps {
			if len(scannedMergedByItem[dep]) > 0 {
				return SettledCleared, dep
			}
		}
	}
	return "", ""
}

type trackedFix struct {
	itemID string
	req    remediationplan.Request
}

func computeItemState(
	it PlanItem,
	wi *WorkItem,
	workByItem map[string]*WorkItem,
	settlement map[string]string,
	scannedMergedByItem map[string]map[string]bool,
) string {
	if isItemDone(it, wi, settlement, scannedMergedByItem) {
		return StateDone
	}
	if isItemLeftOpen(it, wi, settlement) {
		return StateLeftOpen
	}

	effFixes := effectiveActiveFixes(it.ID, wi, workByItem)
	if len(effFixes) > 0 && allFixesMerged(effFixes) {
		if allFixesScanned(effFixes, scannedMergedByItem) {
			return StateLook
		}
		return StateMerged
	}

	if wi != nil {
		ownActive := activeFixesOf(wi.Fixes)
		if hasMergedThenOpen(ownActive) {
			return StateNextFix
		}
		if hasFixState(ownActive, remediationplan.WorkReady) {
			return StateFixReady
		}
		if hasFixState(ownActive, remediationplan.WorkOpen) {
			return StateFixOpen
		}
		if wi.Spec.State == remediationplan.WorkReady && wi.Approved.IsValid() {
			return StateSpecificationReady
		}
		if wi.Approved.IsValid() {
			return StateApproved
		}
		return StateSpecification
	}
	return StateNotStarted
}

func isItemDone(it PlanItem, wi *WorkItem, settlement map[string]string, scannedMergedByItem map[string]map[string]bool) bool {
	if hasOpenOwnPR(wi) {
		return false
	}
	if !allOwnMergedFixesScanned(it.ID, wi, scannedMergedByItem) {
		return false
	}
	if it.Kind == KindProtection {
		return hasAnyOwnMergedFix(wi)
	}
	for _, f := range it.Findings {
		if settlement[f.ID] == "" {
			return false
		}
	}
	return true
}

func isItemLeftOpen(it PlanItem, wi *WorkItem, settlement map[string]string) bool {
	if wi == nil || it.Kind == KindProtection || hasOpenOwnPR(wi) {
		return false
	}
	ansByFinding := map[string]string{}
	for _, a := range wi.Answers {
		ansByFinding[a.Finding] = a.Answer
	}
	hasLeftOpen := false
	for _, f := range it.Findings {
		if settlement[f.ID] != "" {
			continue
		}
		if ansByFinding[f.ID] != AnswerLeftOpen {
			return false
		}
		hasLeftOpen = true
	}
	return hasLeftOpen
}

func hasOpenOwnPR(wi *WorkItem) bool {
	if wi == nil {
		return false
	}
	if isPendingState(wi.Spec.State) {
		return true
	}
	for _, fx := range wi.Fixes {
		if isPendingState(fx.State) {
			return true
		}
	}
	return false
}

func isPendingState(state string) bool {
	return state == remediationplan.WorkPlanned ||
		state == remediationplan.WorkOpen ||
		state == remediationplan.WorkReady
}

func allOwnMergedFixesScanned(itemID string, wi *WorkItem, scannedMergedByItem map[string]map[string]bool) bool {
	if wi == nil {
		return true
	}
	scanned := scannedMergedByItem[itemID]
	for _, fx := range wi.Fixes {
		if fx.State == remediationplan.WorkMerged && !scanned[fx.Unit] {
			return false
		}
	}
	return true
}

func hasAnyOwnMergedFix(wi *WorkItem) bool {
	if wi == nil {
		return false
	}
	for _, fx := range wi.Fixes {
		if fx.State == remediationplan.WorkMerged {
			return true
		}
	}
	return false
}

func effectiveActiveFixes(itemID string, wi *WorkItem, workByItem map[string]*WorkItem) []trackedFix {
	var out []trackedFix
	if wi == nil {
		return out
	}
	for _, fx := range activeFixesOf(wi.Fixes) {
		out = append(out, trackedFix{itemID: itemID, req: fx})
	}
	seenDep := map[string]bool{}
	for _, a := range wi.Answers {
		if a.Answer != AnswerRepair || a.By == "" || seenDep[a.By] {
			continue
		}
		seenDep[a.By] = true
		if depWI := workByItem[a.By]; depWI != nil {
			for _, fx := range activeFixesOf(depWI.Fixes) {
				out = append(out, trackedFix{itemID: a.By, req: fx})
			}
		}
	}
	return out
}

func activeFixesOf(fixes []remediationplan.Request) []remediationplan.Request {
	var out []remediationplan.Request
	for _, fx := range fixes {
		if !fx.Gone() {
			out = append(out, fx)
		}
	}
	return out
}

func allFixesMerged(fixes []trackedFix) bool {
	for _, fx := range fixes {
		if fx.req.State != remediationplan.WorkMerged {
			return false
		}
	}
	return true
}

func allFixesScanned(fixes []trackedFix, scannedMergedByItem map[string]map[string]bool) bool {
	for _, fx := range fixes {
		if !scannedMergedByItem[fx.itemID][fx.req.Unit] {
			return false
		}
	}
	return true
}

func hasMergedThenOpen(active []remediationplan.Request) bool {
	seenMerged := false
	for _, fx := range active {
		if fx.State == remediationplan.WorkMerged {
			seenMerged = true
		} else if seenMerged && isPendingState(fx.State) {
			return true
		}
	}
	return false
}

func hasFixState(active []remediationplan.Request, state string) bool {
	for _, fx := range active {
		if fx.State == state {
			return true
		}
	}
	return false
}
