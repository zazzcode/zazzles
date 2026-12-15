package codescan

import (
	"cmp"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
)

type verificationCompared struct {
	Comparison
	rows       map[string]ComparisonRow
	candidates map[string]ComparisonCandidate
}

type verificationChain struct {
	req             VerificationRequest
	objective       verificationObjective
	steps           []verificationObjective
	baseline        int
	transitionHolds []Hold
	bridgeMeasured  bool
	bridgePriorUses map[string]int
	captures        []boundCapture
	reviewed        map[verificationPairKey]RequestPair
	computed        map[verificationPairKey]*verificationCompared
	budget          *budget
	proofs          verificationProofs
	result          *Verification
	inventory       map[string]verificationWork
	work            []trackedScanWork
	byFinding       []map[string]Item
	lineageHolds    []Hold
	final           *verificationCompared
	adjacent        *verificationCompared
}

type trackedScanWork struct {
	history                 WorkHistory
	original                Item
	start                   int
	accepted                bool
	acceptedRemoval         bool
	removalReview           *verificationDisposition
	seenRegression          bool
	changeProtectionLoss    bool
	measuredProtectionLoss  bool
	changeContinuous        bool
	changeBaselineWorkID    string
	affectedActionable      bool
	seenActionable          bool
	unresolvedInvestigation bool
	actionableAnchor        int
	policyActionableAnchor  int
	policyActionMeasured    bool
	policyControlProved     bool
	actionableSplit         map[string]splitContinuation
	protectedOrigins        []protectedOrigin
	protectedBranchHeld     bool
	actionableSplitHolds    []Hold
	actionableSplitPending  map[string]string
	splitContinuations      map[string]splitContinuation
	branchBehavior          map[branchBehaviorKey]branchBehaviorResult
	protectionNeedsProof    bool
	contractHolds           []Hold
	policyAnchor            int
	policyWorkID            string
	contract                verificationWork
}

func (h *verificationChain) comparison(before, after int) (*verificationCompared, error) {
	key := verificationPairKey{before, after}
	if prev, ok := h.computed[key]; ok {
		return prev, nil
	}
	pair, ok := h.reviewed[key]
	if !ok {
		pair = verificationPair(h.req.Captures[before], h.req.Captures[after])
		if err := validateComparisonRequest(pair); err != nil {
			return nil, err
		}
	}
	compared, err := compareBound(pair, h.captures[before], h.captures[after], h.budget)
	if err != nil {
		return nil, err
	}
	if compared.diagnostic {
		for _, hold := range compared.Holds {
			h.lineageHolds = append(h.lineageHolds, Hold{h.req.CaptureRefs[after], hold.Reason})
		}
	}
	if err := h.budget.add(len(compared.Rows) + len(compared.Candidates)); err != nil {
		return nil, err
	}
	result := &verificationCompared{Comparison: compared, rows: make(map[string]ComparisonRow, len(compared.Rows)),
		candidates: make(map[string]ComparisonCandidate, len(compared.Candidates))}
	for _, row := range compared.Rows {
		result.rows[row.WorkID] = row
	}
	for _, row := range compared.Candidates {
		result.candidates[row.FindingID] = row
	}
	h.computed[key] = result
	if result.ComparisonID != "" {
		h.result.ComparisonIDs = append(h.result.ComparisonIDs, result.ComparisonID)
	}
	return result, nil
}

func (h *verificationChain) build() error {
	if err := h.setInventory(h.steps[0].Work); err != nil {
		return err
	}
	h.byFinding = make([]map[string]Item, len(h.captures))
	for n, capture := range h.captures {
		if err := h.budget.add(len(capture.items)); err != nil {
			return err
		}
		h.byFinding[n] = make(map[string]Item, len(capture.items))
		for _, item := range capture.items {
			h.byFinding[n][item.FindingID] = item
		}
	}
	for _, item := range h.captures[0].items {
		if err := h.addWork(0, item, "baseline"); err != nil {
			return err
		}
	}
	if err := h.record(0); err != nil {
		return err
	}
	for n := 1; n < len(h.captures); n++ {
		h.computed = map[verificationPairKey]*verificationCompared{}
		prior, err := h.comparison(n-1, n)
		if err != nil {
			return err
		}
		if len(h.lineageHolds) > 0 {
			reversed, err := verifyLineage(h.captures[n], h.captures[n-1], h.budget)
			if err != nil {
				return err
			}
			if reversed && h.captures[n].request.Revision != h.captures[n-1].request.Revision {
				return errors.New("invalid_reference: reversed verification repository history")
			}
			return nil
		}
		direct, err := h.comparison(0, n)
		if err != nil {
			return err
		}
		if len(h.lineageHolds) > 0 {
			return nil
		}
		h.final, h.adjacent = direct, prior
		if n > h.baseline && h.baseline > 0 {
			h.final, err = h.comparison(h.baseline, n)
			if err != nil {
				return err
			}
			if len(h.lineageHolds) > 0 {
				return nil
			}
		}
		h.bridgeMeasured = false
		if h.steps[n].BaselineRef != h.steps[n-1].BaselineRef {
			if prior.EvaluationOnly {
				h.bridgeMeasured, err = h.measurePolicyBridge(n)
				if err != nil {
					return err
				}
			}
			if err := h.setInventory(h.steps[n].Work); err != nil {
				return err
			}
		}
		for i := 0; i < n; i++ {
			if _, reviewed := h.reviewed[verificationPairKey{i, n}]; reviewed {
				if _, err := h.comparison(i, n); err != nil {
					return err
				}
			}
		}
		if len(h.lineageHolds) > 0 {
			return nil
		}
		if err := h.step(n, prior); err != nil {
			return err
		}
		if len(h.lineageHolds) > 0 {
			return nil
		}
		if err := h.record(n); err != nil {
			return err
		}
	}
	return nil
}

func (h *verificationChain) record(n int) error {
	if err := h.budget.add(len(h.work)); err != nil {
		return err
	}
	order := make([]int, len(h.work))
	for i := range order {
		order[i] = i
	}
	slices.SortFunc(order, func(a, b int) int {
		return cmp.Or(cmp.Compare(h.work[a].history.WorkID, h.work[b].history.WorkID), cmp.Compare(h.work[a].start, h.work[b].start))
	})
	hash := sha256.New()
	for _, i := range order {
		history := h.work[i].history
		history.Observations = history.Observations[len(history.Observations)-1:]
		encoded := &responseBuffer{limit: maxResponse}
		encodeWorkHistory(encoded, history)
		if encoded.err != nil {
			return encoded.err
		}
		raw := encoded.body.Bytes()
		var size [8]byte
		binary.BigEndian.PutUint64(size[:], uint64(len(raw)))
		hash.Write(size[:])
		hash.Write(raw)
	}
	record := HistoryRecord{"history", h.result.HistoryHead, h.captures[n].request.ObjectiveSHA256, h.req.CaptureRefs[n], fmt.Sprintf("%x", hash.Sum(nil))}
	raw, err := canonical(record)
	if err != nil {
		return err
	}
	h.result.HistoryHead = digest(raw)
	h.result.HistoryRecords = append(h.result.HistoryRecords, record)
	return nil
}

func (h *verificationChain) checkHistory(c *verificationCatalog) ([]Hold, error) {
	if len(h.req.HistoryRefs) >= len(h.result.HistoryRecords) {
		return nil, errors.New("invalid_reference: retained history must precede the candidate")
	}
	var holds []Hold
	expectedHead := h.objective.ExpectedHistoryHead
	switch {
	case len(h.req.HistoryRefs) == 0 && expectedHead != "", len(h.req.HistoryRefs) > 0 && expectedHead == "":
		holds = append(holds, Hold{"history", "history_head_unavailable"})
	case len(h.req.HistoryRefs) > 0 && h.req.HistoryRefs[len(h.req.HistoryRefs)-1] != expectedHead:
		return nil, errors.New("invalid_reference: retained history head differs from objective")
	}
	for n, ref := range h.req.HistoryRefs {
		var record HistoryRecord
		ok, err := c.read(ref, "history", &record)
		if err != nil {
			return nil, err
		}
		expected, err := canonical(h.result.HistoryRecords[n])
		if err != nil {
			return nil, err
		}
		if !ok || record != h.result.HistoryRecords[n] || digest(expected) != ref {
			holds = append(holds, Hold{ref, "history_continuity_unproved"})
		}
		prior := ""
		if n > 0 {
			prior = h.req.HistoryRefs[n-1]
		}
		if ok && (record.CaptureRef != h.req.CaptureRefs[n] || record.PriorRef != prior) {
			return nil, errors.New("invalid_reference: retained history sequence is inconsistent")
		}
	}
	checkpointHolds, err := h.checkObjectiveCheckpoints()
	return append(holds, checkpointHolds...), err
}

func (h *verificationChain) checkObjectiveCheckpoints() ([]Hold, error) {
	if err := h.budget.add(len(h.req.HistoryRefs) + len(h.steps)); err != nil {
		return nil, err
	}
	index := make(map[string]int, len(h.req.HistoryRefs))
	for n, ref := range h.req.HistoryRefs {
		index[ref] = n
	}
	var holds []Hold
	for start := 0; start < len(h.steps); {
		step := h.steps[start]
		end := start + 1
		for end < len(h.steps) && h.steps[end].BaselineRef == step.BaselineRef {
			end++
		}
		pin := step.ExpectedHistoryHead
		if end == len(h.steps) {
			pin = h.objective.ExpectedHistoryHead
		}
		if pin != "" {
			if checkpoint, ok := index[pin]; ok {
				if checkpoint < start-1 || checkpoint >= end-1 {
					return nil, errors.New("invalid_reference: linked history head is outside its objective prefix")
				}
			} else if len(h.req.HistoryRefs) >= end-1 {
				return nil, errors.New("invalid_reference: linked history head differs from retained objective prefix")
			} else if end < len(h.steps) {
				holds = append(holds, Hold{h.req.CaptureRefs[start], "predecessor_history_required"})
			}
		} else if start > 0 {
			holds = append(holds, Hold{h.req.CaptureRefs[start], "predecessor_history_required"})
		}
		start = end
	}
	return holds, nil
}

// History under a missing trusted checkpoint remains diagnostic evidence.
func (h *verificationChain) unqualifyHistory() {
	h.result.HistoryHead = ""
	h.result.HistoryRecords = []HistoryRecord{}
	for i := range h.work {
		work := &h.work[i]
		work.seenRegression = false
		for j := range work.history.Observations {
			obs := &work.history.Observations[j]
			if oneOf(obs.State, "accepted", "regressed") {
				obs.State = "held"
				obs.Holds = orderedCoverageHolds(append(obs.Holds, Hold{work.history.WorkID, "history_continuity_unproved"}))
			}
		}
		work.history.State = work.history.Observations[len(work.history.Observations)-1].State
	}
}
