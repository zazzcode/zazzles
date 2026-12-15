package codescan

import "reflect"

// Required members of the native structures consumed by this reader. The
// remaining Scan fields and unknown extensions retain their existing decoding.
var nativeRequiredFields = map[reflect.Type][]string{
	reflect.TypeFor[loggingWitness]():                             {"selector", "fields", "approved_sha256", "outcome", "limits"},
	reflect.TypeFor[loggingOperation]():                           {"call", "binding", "arguments", "direct"},
	reflect.TypeFor[loggingArgument]():                            {"at"},
	reflect.TypeFor[loggingInput]():                               {"source", "field"},
	reflect.TypeFor[loggingSelector]():                            {"kind", "method", "path", "registration_file"},
	reflect.TypeFor[report]():                                     {"schema_version", "presentation_version", "uses"},
	reflect.TypeFor[scanFinding]():                                {"id", "use_id", "entry_id", "invocation_context_id", "record_type", "status", "assessment_state"},
	reflect.TypeFor[scanUse]():                                    {"id", "entry_id", "invocation_context_id", "kind", "sink", "assessment"},
	reflect.TypeFor[assessment]():                                 {"status"},
	reflect.TypeFor[entry]():                                      {"id", "kind", "instance_id", "location"},
	reflect.TypeFor[registration]():                               {"id", "entry_id", "origin"},
	reflect.TypeFor[dispatch]():                                   {"id", "entry_id", "registration_id", "mechanism", "resolution"},
	reflect.TypeFor[invocation]():                                 {"id", "entry_id", "dispatch_binding_id"},
	reflect.TypeFor[callable]():                                   {"id", "language", "definition"},
	reflect.TypeFor[evidence]():                                   {"kind", "text", "span", "sha256"},
	reflect.TypeFor[span]():                                       {"file", "start_line", "end_line", "start_byte", "end_byte"},
	reflect.TypeFor[savedControlEdge]():                           {"from", "to", "kind"},
	reflect.TypeFor[savedPathGuard]():                             {"context"},
	reflect.TypeFor[savedPathExtractor]():                         {"context"},
	reflect.TypeFor[savedUploadControl]():                         {"context"},
	reflect.TypeFor[savedDeserializationControl]():                {"context"},
	reflect.TypeFor[savedXSSPath]():                               {"dependency"},
	reflect.TypeFor[controlPath]():                                {"dependency"},
	reflect.TypeFor[savedInputValue]():                            {"dependency"},
	reflect.TypeFor[gap]():                                        {"kind", "detail", "at"},
	nativeListElement(reflect.TypeFor[scanUse](), "Dependencies"): {"source"},
	reflect.TypeFor[savedPathGroup]():                             {"group", "key", "dependencies", "status"},
	reflect.TypeFor[savedResolution]():                            {"question", "question_version", "answer", "verified"},
	reflect.TypeFor[savedOmission]():                              {"kind", "span", "bytes"},
	reflect.TypeFor[savedProtectionForms]():                       {"language", "contexts", "context_source", "recognized", "judged", "not_recognized"},
	reflect.TypeFor[savedProtectionCatalog]():                     {"sha256", "rows"},
	reflect.TypeFor[savedProtectionRow](): {"id", "summary", "kinds", "languages", "basis", "library", "methods", "form", "example",
		"environment", "contexts", "effect", "needs_model", "limit", "recognizer"},
}

func nativeListElement(t reflect.Type, name string) reflect.Type {
	field, _ := t.FieldByName(name)
	return field.Type.Elem()
}

func nativeLegacyField(t reflect.Type, key string) bool {
	return t == reflect.TypeFor[report]() && oneOf(key, "source_schema_version", "practice", "client_entries") ||
		t == reflect.TypeFor[scanUse]() && oneOf(key, "route_id", "client_id")
}

func nativeNonNullIfPresent(t reflect.Type, key string) bool {
	switch t {
	case reflect.TypeFor[checkMatch]():
		return key == "logging_privacy"
	case reflect.TypeFor[loggingWitness](), reflect.TypeFor[loggingArgument](), reflect.TypeFor[loggingInput]():
		return true
	case reflect.TypeFor[report]():
		return oneOf(key, "findings", "protection_form_catalog")
	case reflect.TypeFor[scanUse]():
		return key == "protection_forms"
	case reflect.TypeFor[scanFinding]():
		return oneOf(key, "grouped_into", "grouped_use_ids", "linked_use_ids", "related_findings")
	case reflect.TypeFor[assessment]():
		return oneOf(key, "deduplicated_from", "request_digest", "finding_status")
	case reflect.TypeFor[map[string]string](), reflect.TypeFor[map[string]int64]():
		return true
	}
	return false
}

func closedLoggingType(t reflect.Type) bool {
	switch t {
	case reflect.TypeFor[loggingWitness](), reflect.TypeFor[loggingOperation](), reflect.TypeFor[loggingArgument](), reflect.TypeFor[loggingInput](), reflect.TypeFor[loggingSelector]():
		return true
	}
	return false
}
