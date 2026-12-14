package codescan

import (
	"errors"
	"io"
)

// Verification reports independently bound evidence for review.
type Verification struct {
	CarryForward           []VerificationCarry   `json:"carry_forward"`
	DependencyBaselineOpen []string              `json:"dependency_baseline_open"`
	Kind                   string                `json:"kind"`
	Schema                 string                `json:"schema"`
	Mode                   string                `json:"mode"`
	Workflow               string                `json:"workflow"`
	Baseline               *Pins                 `json:"baseline"`
	Candidate              *Pins                 `json:"candidate"`
	ComparisonIDs          []string              `json:"comparison_ids"`
	History                []WorkHistory         `json:"history"`
	HistoryHead            string                `json:"history_head"`
	HistoryRecords         []HistoryRecord       `json:"history_records"`
	New                    []string              `json:"new"`
	Regressed              []string              `json:"regressed"`
	Investigations         []string              `json:"investigations"`
	Debt                   []string              `json:"debt"`
	NextActions            []Hold                `json:"next_actions"`
	Source                 VerificationReadiness `json:"source"`
	Combined               VerificationReadiness `json:"combined"`
	Holds                  []Hold                `json:"holds"`
	DependencyOpen         []string              `json:"dependency_open"`
	DependencyRefs         []string              `json:"dependency_refs"`
	RepairsAccepted        int                   `json:"repairs_accepted"`
}

// VerificationCarry retains origin information for earlier work supplied by the operator.
type VerificationCarry struct {
	Origin    Pins    `json:"origin"`
	WorkID    string  `json:"work_id"`
	FindingID string  `json:"finding_id"`
	TicketRef *string `json:"ticket_ref"`
	State     string  `json:"state"`
}

// VerificationReadiness is a review outcome and the reasons affecting it.
type VerificationReadiness struct {
	State   string `json:"state"`
	Reasons []Hold `json:"reasons"`
}

// WorkHistory retains the original identity and chronological observations.
type WorkHistory struct {
	WorkID         string               `json:"work_id"`
	FindingID      string               `json:"finding_id"`
	Origin         Pins                 `json:"origin"`
	FirstSeen      string               `json:"first_seen"`
	TicketRef      string               `json:"ticket_ref"`
	Classification string               `json:"classification"`
	State          string               `json:"state"`
	Continuous     bool                 `json:"continuous"`
	Observations   []HistoryObservation `json:"observations"`
}

// HistoryObservation binds an original to a retained execution.
type HistoryObservation struct {
	CaptureRef      string               `json:"capture_ref"`
	Pins            Pins                 `json:"pins"`
	CandidateIDs    []string             `json:"candidate_ids"`
	ComparisonIDs   []string             `json:"comparison_ids"`
	Relationship    string               `json:"relationship"`
	State           string               `json:"state"`
	Holds           []Hold               `json:"holds"`
	BehaviorRefs    []string             `json:"behavior_refs"`
	DispositionRefs []string             `json:"disposition_refs"`
	ReverseLinks    []HistoryReverseLink `json:"reverse_links"`
	Residuals       []HistoryResidual    `json:"residuals"`
}

type HistoryReverseLink struct {
	FindingID string `json:"finding_id"`
	WorkID    string `json:"work_id"`
	Basis     string `json:"basis"`
}

// HistoryResidual keeps the independent terms of a residual-risk disposition visible.
type HistoryResidual struct {
	Ref              string `json:"ref"`
	Owner            string `json:"owner"`
	Reason           string `json:"reason"`
	Scope            string `json:"scope"`
	ReviewTrigger    string `json:"review_trigger"`
	ExpiresAt        string `json:"expires_at"`
	TriggerCheckedAt string `json:"trigger_checked_at"`
}

// HistoryRecord commits the recomputed observations of one retained execution.
type HistoryRecord struct {
	Kind               string `json:"kind"`
	PriorRef           string `json:"prior_ref"`
	ObjectiveSHA256    string `json:"objective_sha256"`
	CaptureRef         string `json:"capture_ref"`
	ObservationsSHA256 string `json:"observations_sha256"`
}

func newVerification(mode string) Verification {
	return Verification{Kind: "verification", Schema: VerificationSchema, Mode: mode,
		CarryForward: []VerificationCarry{}, ComparisonIDs: []string{}, History: []WorkHistory{}, HistoryRecords: []HistoryRecord{}, New: []string{}, Regressed: []string{},
		Investigations: []string{}, Debt: []string{}, NextActions: []Hold{}, Holds: []Hold{}, DependencyOpen: []string{}, DependencyBaselineOpen: []string{}, DependencyRefs: []string{},
		Source: VerificationReadiness{"held", []Hold{}}, Combined: VerificationReadiness{"held", []Hold{}}}
}

// RunVerification reads a local request and writes a complete canonical receipt.
func RunVerification(path string, out io.Writer) (int, error) {
	b := new(budget)
	req, err := readVerificationRequest(path, b)
	if err != nil {
		return 1, err
	}
	result, err := verify(req, b)
	if err != nil {
		return 1, err
	}
	raw, err := encodeVerification(result, maxResponse)
	if err != nil {
		return 1, err
	}
	n, err := out.Write(raw)
	if err != nil || n != len(raw) {
		return 1, errors.New("cannot write verification response")
	}
	if result.Source.State == "held" || result.Combined.State == "held" {
		return 2, nil
	}
	return 0, nil
}

func encodeVerification(r Verification, limit int) ([]byte, error) {
	b := &responseBuffer{limit: limit}
	b.add(`{"baseline":`)
	b.value(r.Baseline)
	b.add(`,"candidate":`)
	b.value(r.Candidate)
	b.add(`,"carry_forward":`)
	responseRows(b, r.CarryForward)
	b.add(`,"combined":`)
	encodeVerificationReadiness(b, r.Combined)
	b.add(`,"comparison_ids":`)
	responseRows(b, r.ComparisonIDs)
	b.add(`,"debt":`)
	responseRows(b, r.Debt)
	b.add(`,"dependency_baseline_open":`)
	responseRows(b, r.DependencyBaselineOpen)
	b.add(`,"dependency_open":`)
	responseRows(b, r.DependencyOpen)
	b.add(`,"dependency_refs":`)
	responseRows(b, r.DependencyRefs)
	b.add(`,"history":`)
	comparisonArray(b, r.History, encodeWorkHistory)
	b.add(`,"history_head":`)
	b.value(r.HistoryHead)
	b.add(`,"history_records":`)
	responseRows(b, r.HistoryRecords)
	b.add(`,"holds":`)
	responseRows(b, r.Holds)
	b.add(`,"investigations":`)
	responseRows(b, r.Investigations)
	b.add(`,"kind":`)
	b.value(r.Kind)
	b.add(`,"mode":`)
	b.value(r.Mode)
	b.add(`,"new":`)
	responseRows(b, r.New)
	b.add(`,"next_actions":`)
	responseRows(b, r.NextActions)
	b.add(`,"regressed":`)
	responseRows(b, r.Regressed)
	b.add(`,"repairs_accepted":`)
	b.value(r.RepairsAccepted)
	b.add(`,"schema":`)
	b.value(r.Schema)
	b.add(`,"source":`)
	encodeVerificationReadiness(b, r.Source)
	b.add(`,"workflow":`)
	b.value(r.Workflow)
	b.add("}\n")
	if b.err != nil {
		return nil, errors.New("size_limit: verification response exceeds limit")
	}
	return b.body.Bytes(), nil
}

func encodeWorkHistory(b *responseBuffer, r WorkHistory) {
	b.add(`{"classification":`)
	b.value(r.Classification)
	b.add(`,"continuous":`)
	b.value(r.Continuous)
	b.add(`,"finding_id":`)
	b.value(r.FindingID)
	b.add(`,"first_seen":`)
	b.value(r.FirstSeen)
	b.add(`,"observations":`)
	comparisonArray(b, r.Observations, encodeHistoryObservation)
	b.add(`,"origin":`)
	b.value(r.Origin)
	b.add(`,"state":`)
	b.value(r.State)
	b.add(`,"ticket_ref":`)
	b.value(r.TicketRef)
	b.add(`,"work_id":`)
	b.value(r.WorkID)
	b.add("}")
}

func encodeVerificationReadiness(b *responseBuffer, r VerificationReadiness) {
	b.add(`{"reasons":`)
	responseRows(b, r.Reasons)
	b.add(`,"state":`)
	b.value(r.State)
	b.add("}")
}

func encodeHistoryObservation(b *responseBuffer, r HistoryObservation) {
	b.add(`{"behavior_refs":`)
	responseRows(b, r.BehaviorRefs)
	b.add(`,"candidate_ids":`)
	responseRows(b, r.CandidateIDs)
	b.add(`,"capture_ref":`)
	b.value(r.CaptureRef)
	b.add(`,"comparison_ids":`)
	responseRows(b, r.ComparisonIDs)
	b.add(`,"disposition_refs":`)
	responseRows(b, r.DispositionRefs)
	b.add(`,"holds":`)
	responseRows(b, r.Holds)
	b.add(`,"pins":`)
	b.value(r.Pins)
	b.add(`,"relationship":`)
	b.value(r.Relationship)
	b.add(`,"residuals":`)
	responseRows(b, r.Residuals)
	b.add(`,"reverse_links":`)
	responseRows(b, r.ReverseLinks)
	b.add(`,"state":`)
	b.value(r.State)
	b.add("}")
}
