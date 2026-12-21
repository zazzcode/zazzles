package analysis

// LogEvidenceMissing returns the blockers of a log claim whose own evidence is
// incomplete: no verified logger binding, or no request, literal personal-data
// or storage source among the dependencies. The log policy saves them as
// blocking gaps after the gaps of the record that it repeats, and the rule
// that proves a disclosure without an answer requires none. Both read them
// here, so a record cannot differ with and without a model by this evidence.
func LogEvidenceMissing(u CandidateUse) []Gap {
	var missing []Gap
	binding := false
	for _, e := range u.Context {
		binding = binding || e.Kind == "logger_binding"
	}
	if !binding {
		missing = append(missing, Gap{Kind: "logger_binding_missing", Detail: "verified logger or request-logging binding is required"})
	}
	source := false
	for _, d := range u.Dependencies {
		source = source || d.Source.Kind == "input_source" || d.Source.Kind == "literal_sensitive_source" || d.Source.Kind == "storage_source"
	}
	if !source {
		missing = append(missing, Gap{Kind: "log_source_missing", Detail: "request, literal personal-data or verified storage source evidence is required"})
	}
	return missing
}
