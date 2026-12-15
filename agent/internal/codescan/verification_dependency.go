package codescan

import "slices"

type verificationDependency struct {
	Kind             string   `json:"kind"`
	Phase            string   `json:"phase"`
	RepositoryID     string   `json:"repository_id"`
	CaptureRef       string   `json:"capture_ref"`
	Revision         string   `json:"revision"`
	Tree             string   `json:"tree"`
	AuditSHA256      string   `json:"audit_sha256"`
	AcceptanceSHA256 string   `json:"acceptance_sha256"`
	Reviewer         string   `json:"reviewer"`
	Scopes           []string `json:"scopes"`
	OpenWorkIDs      []string `json:"open_work_ids"`
}

type verificationAuditResult struct {
	Kind         string   `json:"kind"`
	RunID        string   `json:"run_id"`
	CaptureRef   string   `json:"capture_ref"`
	RepositoryID string   `json:"repository_id"`
	Revision     string   `json:"revision"`
	Tree         string   `json:"tree"`
	Scopes       []string `json:"scopes"`
	OpenWorkIDs  []string `json:"open_work_ids"`
	ResultSHA256 string   `json:"result_sha256"`
}

type verificationAuditAcceptance struct {
	Kind        string `json:"kind"`
	AuditSHA256 string `json:"audit_sha256"`
	CaptureRef  string `json:"capture_ref"`
	Phase       string `json:"phase"`
	Reviewer    string `json:"reviewer"`
}

type verificationDependencyResult struct {
	Holds               []Hold
	Refs                []string
	BaselineOpenWorkIDs []string
	OpenWorkIDs         []string
}

type verificationAuditProof struct {
	ref  string
	open []string
}

type verificationAuditPhase struct {
	captureRef string
	phase      string
}

type verificationDependencyEvidence struct {
	proofs   map[verificationAuditPhase]verificationAuditProof
	replayed map[verificationAuditPhase]bool
}

type verificationAuditIdentity struct {
	position int
	phase    string
	auditRef string
}

type verificationAuditUse struct {
	identity verificationAuditIdentity
	runID    string
	key      verificationAuditPhase
	proof    verificationAuditProof
}

// Resolve each wrapper and its Audit evidence once. Use the earliest verified
// capture for each Audit run, including proof from retained objectives.
func loadVerificationDependencyEvidence(c *verificationCatalog, req VerificationRequest, objective verificationObjective, captures []boundCapture) (verificationDependencyEvidence, error) {
	if objective.Workflow == "source_only" {
		return verificationDependencyEvidence{}, nil
	}
	positions := make(map[string]int, len(req.CaptureRefs))
	for i, ref := range req.CaptureRefs {
		positions[ref] = i
	}
	type firstAuditUse struct {
		identity      verificationAuditIdentity
		contradiction bool
	}
	firstUses := map[string]firstAuditUse{}
	var uses []verificationAuditUse
	for _, ref := range req.DependencyRefs {
		var d verificationDependency
		ok, err := c.read(ref, "dependency", &d)
		if err != nil {
			return verificationDependencyEvidence{}, err
		}
		i, inChain := positions[d.CaptureRef]
		if !ok || !inChain || !oneOf(d.Phase, "integrated", "final") ||
			!d.matches(objective.RepositoryID, captures[i].pin) {
			continue
		}
		audit, ok, err := d.verifyAudit(c)
		if err != nil {
			return verificationDependencyEvidence{}, err
		}
		if !ok {
			continue
		}
		identity := verificationAuditIdentity{i, d.Phase, d.AuditSHA256}
		first, known := firstUses[audit.RunID]
		switch {
		case !known || i < first.identity.position:
			firstUses[audit.RunID] = firstAuditUse{identity: identity}
		case i == first.identity.position && identity != first.identity:
			first.contradiction = true
			firstUses[audit.RunID] = first
		}
		uses = append(uses, verificationAuditUse{identity, audit.RunID,
			verificationAuditPhase{d.CaptureRef, d.Phase}, verificationAuditProof{ref, d.OpenWorkIDs}})
	}
	evidence := verificationDependencyEvidence{
		proofs:   map[verificationAuditPhase]verificationAuditProof{},
		replayed: map[verificationAuditPhase]bool{},
	}
	for _, use := range uses {
		first := firstUses[use.runID]
		if first.contradiction || use.identity != first.identity {
			evidence.replayed[use.key] = true
			continue
		}
		proof := use.proof
		if prior, exists := evidence.proofs[use.key]; exists && prior.ref != proof.ref {
			proof = verificationAuditProof{}
		}
		evidence.proofs[use.key] = proof
	}
	return evidence, nil
}

func (e verificationDependencyEvidence) result(workflow, mode, beforeRef, afterRef string) verificationDependencyResult {
	result := verificationDependencyResult{Holds: []Hold{}, Refs: []string{}, BaselineOpenWorkIDs: []string{}, OpenWorkIDs: []string{}}
	if workflow == "source_only" {
		return result
	}
	beforeKey, afterKey := verificationAuditPhase{beforeRef, "integrated"}, verificationAuditPhase{afterRef, "final"}
	if e.replayed[beforeKey] || mode == "final" && e.replayed[afterKey] {
		result.Holds = append(result.Holds, Hold{"dependency", "fresh_dependency_execution_required"})
	}
	integrated, final := e.proofs[beforeKey], e.proofs[afterKey]
	if integrated.ref == "" {
		result.Holds = append(result.Holds, Hold{"dependency", "integrated_dependency_handoff_required"})
	} else {
		result.Refs = append(result.Refs, integrated.ref)
		result.BaselineOpenWorkIDs = integrated.open
		result.OpenWorkIDs = integrated.open
	}
	if mode == "final" {
		if final.ref == "" {
			result.Holds = append(result.Holds, Hold{"dependency", "final_dependency_proof_required"})
		} else {
			result.Refs = append(result.Refs, final.ref)
			result.OpenWorkIDs = final.open
			if len(final.open) != 0 {
				result.Holds = append(result.Holds, Hold{"dependency", "dependency_work_open"})
			}
		}
	}
	slices.Sort(result.Refs)
	result.Holds = orderedCoverageHolds(result.Holds)
	return result
}

func (d verificationDependency) matches(repository string, pin Pins) bool {
	if d.RepositoryID != repository || d.RepositoryID != str(pin.RepositoryID) ||
		d.Revision != str(pin.Revision) || d.Tree != str(pin.Tree) || !safeLabel(d.Reviewer, 256) ||
		!isHex(d.AuditSHA256, 64) || !isHex(d.AcceptanceSHA256, 64) ||
		!slices.Equal(d.Scopes, []string{"all_dependencies", "production"}) || !sortedSet(d.OpenWorkIDs) {
		return false
	}
	for _, id := range d.OpenWorkIDs {
		if !safeLabel(id, 512) {
			return false
		}
	}
	return true
}

func (d verificationDependency) verifyAudit(c *verificationCatalog) (verificationAuditResult, bool, error) {
	var audit verificationAuditResult
	ok, err := c.read(d.AuditSHA256, "audit_result", &audit)
	if !ok || err != nil {
		return audit, false, err
	}
	if !safeLabel(audit.RunID, 256) || !isHex(audit.ResultSHA256, 64) || audit.RepositoryID != d.RepositoryID ||
		audit.CaptureRef != d.CaptureRef || audit.Revision != d.Revision || audit.Tree != d.Tree || !slices.Equal(audit.Scopes, d.Scopes) ||
		!slices.Equal(audit.OpenWorkIDs, d.OpenWorkIDs) {
		return audit, false, nil
	}
	var acceptance verificationAuditAcceptance
	ok, err = c.read(d.AcceptanceSHA256, "audit_acceptance", &acceptance)
	if !ok || err != nil {
		return audit, false, err
	}
	if acceptance.CaptureRef != d.CaptureRef || acceptance.AuditSHA256 != d.AuditSHA256 || acceptance.Phase != d.Phase || acceptance.Reviewer != d.Reviewer {
		return audit, false, nil
	}
	ok, err = c.artifact(audit.ResultSHA256)
	return audit, ok, err
}
