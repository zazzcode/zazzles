package nativecandidate

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
)

// WorkflowProposal reports inspected native alternatives for one staged request.
type WorkflowProposal struct {
	RequestID      string                      `json:"request_id"`
	Parent         string                      `json:"parent"`
	EvidenceSHA256 string                      `json:"evidence_sha256"`
	Attempts       []AttemptResult             `json:"attempts"`
	Ranked         []WorkflowProposalCandidate `json:"ranked_candidates"`
}

// WorkflowProposalCandidate describes an eligible trial in native rank order.
type WorkflowProposalCandidate struct {
	ID                  string   `json:"candidate_id"`
	ComparisonID        string   `json:"comparison_id"`
	Precision           string   `json:"precision"`
	QualificationSHA256 string   `json:"qualification_sha256"`
	ExecutionSHA256     string   `json:"execution_sha256"`
	Rows                []string `json:"rows"`
	Changes             []Change `json:"changes"`
}

// VerifyWorkflowProposal replays retained proposal evidence against the
// workflow's request, Git parent and operator-selected Audit executable. Trial
// replay also requires the existing operator pin for the retained manifest.
func VerifyWorkflowProposal(ctx context.Context, client AuditClient, dir, expectedRequestID, expectedParent, expectedAuditDigest string) (WorkflowProposal, error) {
	if err := ctx.Err(); err != nil {
		return WorkflowProposal{}, err
	}
	if dir == "" || !hasDigest(expectedRequestID, "q-") || !parentID.MatchString(expectedParent) ||
		!hasDigest(expectedAuditDigest, "") {
		return WorkflowProposal{}, errors.New("proposal directory, request, parent and Audit pin are required")
	}
	dir, err := outputPath(dir)
	if err != nil {
		return WorkflowProposal{}, err
	}
	req, saved, err := readResult(dir)
	if err != nil {
		return WorkflowProposal{}, err
	}
	request, err := json.Marshal(req)
	if err != nil {
		return WorkflowProposal{}, err
	}
	if expectedRequestID != "q-"+digest(request) || saved.RequestID != expectedRequestID || req.Parent != expectedParent {
		return WorkflowProposal{}, errors.New("retained proposal differs from the staged request or Git parent")
	}
	if saved.AuditSHA256 != expectedAuditDigest {
		return WorkflowProposal{}, errors.New("retained proposal differs from the operator-pinned Audit executable")
	}
	client, err = client.VerifyBinary(expectedAuditDigest, dir)
	if err != nil {
		return WorkflowProposal{}, err
	}
	var packets []candidatePacket
	verified, err := inspectProposal(ctx, client, dir, &packets)
	if err != nil {
		return WorkflowProposal{}, err
	}
	if !reflect.DeepEqual(saved, verified) {
		return WorkflowProposal{}, errors.New("retained proposal changed during inspection")
	}
	if _, err := client.VerifyBinary(expectedAuditDigest, dir); err != nil {
		return WorkflowProposal{}, err
	}
	if err := ctx.Err(); err != nil {
		return WorkflowProposal{}, err
	}
	return summarizeWorkflowProposal(verified, req.Parent, packets)
}

func summarizeWorkflowProposal(result Result, parent string, packets []candidatePacket) (WorkflowProposal, error) {
	proposal := WorkflowProposal{
		RequestID: result.RequestID,
		Parent:    parent,
		Attempts:  result.Attempts,
		Ranked:    make([]WorkflowProposalCandidate, 0, len(packets)),
	}
	for _, packet := range packets {
		proposal.Ranked = append(proposal.Ranked, WorkflowProposalCandidate{
			ID: packet.ID, ComparisonID: packet.ComparisonID, Precision: packet.Precision,
			QualificationSHA256: packet.Qualification.SHA256, ExecutionSHA256: packet.ExecutionSHA,
			Rows: packet.Rows, Changes: packet.Changes,
		})
	}
	// The index binds request, command and trial manifests, and baseline
	// comparison. Candidate digests also identify the deciding receipts.
	evidence, err := json.Marshal(struct {
		Index  Result                      `json:"index"`
		Ranked []WorkflowProposalCandidate `json:"ranked_candidates"`
	}{result, proposal.Ranked})
	if err != nil {
		return WorkflowProposal{}, err
	}
	proposal.EvidenceSHA256 = digest(evidence)
	return proposal, nil
}
