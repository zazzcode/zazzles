package analysis

import "strings"

// OpenCall marks a possible use found independently of the precise value trace.
// The operation and the transfer both need to be established from the source.
const OpenCall = "open_call"

func (u CandidateUse) OpenCall() bool {
	return u.Completeness != nil && len(u.Completeness.Evidence[OpenCall]) > 0
}

// CanAskOperation reports whether this question can resolve all of the
// blockers, with the complete code of each one and the operation in view.
// A missing page, stored origin or analysis limit needs different evidence.
func (u CandidateUse) CanAskOperation(code []Evidence) bool {
	if u.Completeness == nil || len(u.Completeness.Blockers) == 0 || u.Check != nil && !strings.HasPrefix(u.Check.ID, "automatic-") || u.Sink.Kind == TemplateRender {
		return false
	}
	contains := func(s Span) bool {
		for _, e := range code {
			if e.Kind == "operation_source" && e.SHA256 == u.Sink.SHA256 && e.Text != "" && s.File == e.Span.File && s.StartByte >= e.Span.StartByte && s.EndByte <= e.Span.EndByte && s.StartByte < s.EndByte {
				return true
			}
		}
		return false
	}
	if !contains(u.Sink.Span) {
		return false
	}
	issue := false
	for _, g := range u.Completeness.Blockers {
		if !contains(g.At) {
			return false
		}
		switch g.Kind {
		case "input_helper_unresolved", "unknown_transfer":
		// These already have their own questions when they are the sole limit.
		case OpenCall, "callee_by_name", "sink_binding_unverified", "query_structure_unresolved", "unsupported_binding", "unsupported_callback", "unsupported_control_flow", "control_flow_unresolved", "path_spread_unresolved", "php_value_unresolved", "python_comprehension_unresolved", "python_call_unresolved":
			issue = true
		case "render_protection_unresolved":
			issue = true
			if u.XSS == nil || u.XSS.ContentType != "" && u.XSS.ContentType != "unknown" {
				return false
			}
		default:
			return false
		}
	}
	return issue
}
