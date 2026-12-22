package codescan

import (
	"reflect"

	"github.com/zazzcode/zazzles/internal/sensitivefields"
)

// Required members of the native structures consumed by this reader. The
// remaining Scan fields and unknown extensions retain their existing decoding.
var nativeRequiredFields = map[reflect.Type][]string{
	reflect.TypeFor[loggingWitness]():                             {"selector", "fields", "approved_sha256", "outcome", "limits"},
	reflect.TypeFor[loggingOperation]():                           {"call", "binding", "arguments", "direct"},
	reflect.TypeFor[loggingArgument]():                            {"at"},
	reflect.TypeFor[loggingInput]():                               {"source", "field"},
	reflect.TypeFor[loggingSelector]():                            {"kind", "method", "path", "registration_file"},
	reflect.TypeFor[report]():                                     {"schema_version", "presentation_version", "uses"},
	reflect.TypeFor[savedSettingScope]():                          {"kind"},
	reflect.TypeFor[savedApplication]():                           {"id", "root", "entry_ids"},
	reflect.TypeFor[savedEnclosingFunction]():                     {"id", "name", "span", "sha256"},
	reflect.TypeFor[savedSharedCode]():                            {"version", "places", "registrations", "objects", "untied_left_out", "untied_without_object"},
	reflect.TypeFor[savedRegistration]():                          {"id", "site", "entry_ids", "limits", "lines_left_out"},
	reflect.TypeFor[savedRegistrationSite]():                      {"kind", "sha256", "span"},
	reflect.TypeFor[savedRegisteredDef]():                         {"result_handed", "sha256", "span"},
	reflect.TypeFor[savedPlacement]():                             {"source", "runs", "reach"},
	reflect.TypeFor[savedPlacementGroup]():                        {"by", "kind"},
	reflect.TypeFor[savedObject]():                                {"id", "sha256", "span", "entry_ids", "entries_left_out", "entries_outside_selection", "handed_to", "package_values", "unresolved_values"},
	reflect.TypeFor[savedHandedTo]():                              {"object_id", "span", "sha256"},
	reflect.TypeFor[savedPackageValues]():                         {"total", "lines"},
	reflect.TypeFor[savedSourceLine]():                            {"span", "sha256"},
	reflect.TypeFor[savedSharedPlace]():                           {"id", "role", "evidence_kind", "location", "sha256", "title", "counts", "entries", "siblings_without"},
	reflect.TypeFor[savedSharedCounts]():                          {"entries", "entries_to_repair", "vulnerable", "exposed", "poor_practice", "review", "protected", "not_applicable"},
	reflect.TypeFor[savedSharedEntry]():                           {"entry_id", "use_ids", "statuses"},
	reflect.TypeFor[savedCard]():                                  {"id", "place_ids"},
	reflect.TypeFor[savedIncludedPage]():                          {"place_id", "owner_entry_id", "direct_entry_id"},
	reflect.TypeFor[sensitivefields.Summary]():                    {"source", "entries", "sha256"},
	reflect.TypeFor[scanFinding]():                                {"id", "use_id", "entry_id", "invocation_context_id", "record_type", "status", "assessment_state"},
	reflect.TypeFor[scanUse]():                                    {"id", "entry_id", "invocation_context_id", "kind", "sink", "assessment"},
	reflect.TypeFor[assessment]():                                 {"status"},
	reflect.TypeFor[entry]():                                      {"id", "kind", "instance_id", "location"},
	reflect.TypeFor[savedFunction]():                              {"name"},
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
}

func nativeListElement(t reflect.Type, name string) reflect.Type {
	field, _ := t.FieldByName(name)
	return field.Type.Elem()
}

func nativeNonNullIfPresent(t reflect.Type, key string) bool {
	switch t {
	case reflect.TypeFor[checkMatch]():
		return key == "logging_privacy"
	case reflect.TypeFor[loggingWitness](), reflect.TypeFor[loggingArgument](), reflect.TypeFor[loggingInput]():
		return true
	case reflect.TypeFor[report]():
		return oneOf(key, "findings", "shared_code", "sensitive_fields", "applications", "functions")
	case reflect.TypeFor[scanUse]():
		return oneOf(key, "sensitive_field_entries", "setting_scope", "function_id")
	case reflect.TypeFor[savedSharedCode]():
		return oneOf(key, "cards", "included_pages")
	case reflect.TypeFor[savedCard]():
		return key == "function_id"
	case reflect.TypeFor[savedSettingScope]():
		return key == "entry_ids" || key == "application_id" || key == "qualifier"
	case reflect.TypeFor[scanFinding]():
		return oneOf(key, "grouped_into", "grouped_use_ids", "linked_use_ids", "related_findings", "strategy")
	case reflect.TypeFor[assessment]():
		return oneOf(key, "deduplicated_from", "request_digest", "finding_status", "protection_answer")
	case reflect.TypeFor[savedHTTP]():
		return key == "prefix_unread"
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
