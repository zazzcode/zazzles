package analysis

const DocumentScalarOperands = "document_scalar_operands"

// DocumentOperandFacts holds syntax facts about the checks, conversions and
// positions a request value meets on its way to a database package operation.
// Each item cites the code; its ModelText is the sentence the judge receives.
const DocumentOperandFacts = "document_operand_facts"

const StoredDocumentOperand = "stored_document_operand"
const ParticipationCheck = "participation_check"
const ParticipationWrite = "participation_write"

// StoredDocumentOnly identifies an insert whose verified API accepts only stored data.
func StoredDocumentOnly(u CandidateUse) bool {
	return u.Kind == "nosql_query_candidate" && u.APIModel != nil && u.APIModel.ID == "marsdb-collection-v1" &&
		u.Completeness != nil && len(u.Completeness.Evidence["sink_binding"]) > 0 &&
		len(u.Completeness.Evidence[StoredDocumentOperand]) > 0
}

// ParticipationAuthorization identifies evidence for an update that may be a
// participant's interaction with a shared record. The effect is still judged.
func ParticipationAuthorization(u CandidateUse) bool {
	return u.Kind == AuthorizationKind && u.Authorization != nil && u.Completeness != nil &&
		len(u.Completeness.Evidence[ParticipationCheck]) > 0 &&
		len(u.Completeness.Evidence[ParticipationWrite]) > 0
}
