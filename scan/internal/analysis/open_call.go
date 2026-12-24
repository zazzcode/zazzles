package analysis

// OpenCall marks a possible use found independently of the precise value trace.
// The operation and the transfer both need to be established from the source.
const OpenCall = "open_call"

func (u CandidateUse) OpenCall() bool {
	return u.Completeness != nil && u.Completeness.ClaimKind == OpenCall
}

const OpenCallProtocol = "open-call-v1"
