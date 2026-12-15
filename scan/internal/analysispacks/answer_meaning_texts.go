package analysispacks

// Display text for the answer-meaning catalog. None of it is sent to the
// model: requests keep the question and choice definitions beside each
// family. Each text restates its question's own instruction or choice list
// and names no language, framework, package, driver or sample unless the
// definition does.

// declaredRequirement is why the questions of the declared-requirement
// protocols are general forms.
const declaredRequirement = "a record with a declared requirement adds that requirement and its fields to the question"

// generalFormQuestions lists, by "version question", the questions whose
// request text the scanner extends per record, with what it adds.
var generalFormQuestions = map[string]string{
	SQLProtocol + " validation":                  declaredRequirement,
	SQLProtocol + " protection":                  declaredRequirement,
	SQLProtocol + " injection_protection":        declaredRequirement,
	NoSQLProtocol + " validation":                declaredRequirement,
	NoSQLProtocol + " protection":                declaredRequirement,
	NoSQLProtocol + " injection_protection":      declaredRequirement,
	NoSQLProtocol + " all_paths_protected":       declaredRequirement,
	NoSQLProtocol + " source_coverage":           declaredRequirement,
	NoSQLProtocol + " library_coverage":          declaredRequirement,
	NoSQLProtocol + " guard_coverage":            declaredRequirement,
	NoSQLProtocol + " path_coverage":             declaredRequirement,
	ValidationProtocol + " field_requirement":    declaredRequirement,
	ValidationProtocol + " validation":           declaredRequirement,
	ValidationProtocol + " enforcement_coverage": declaredRequirement,
	CommandProtocol + " guard_bypass":            "the request adds the values each recognised guard accepts",
}

// writtenQuestionAsks holds each question in one short sentence, keyed by
// question name, or by "version question" where a name asks something else
// under one version.
var writtenQuestionAsks = map[string]string{
	// Account security.
	"response_difference":  "Can a caller tell the found response of an account lookup from the not-found response?",
	"existence_disclosure": "Does that difference tell a caller with no login whether an account exists for the value sent?",
	"recipient_control":    "Does the request choose who receives the recovery secret?",
	"validation_coverage":  "Does a check tie every recipient to the account the secret is for?",
	"secret_quality":       "Is the recovery secret unpredictable?",
	"password_input":       "Is the digest's input a user password?",
	"hash_strength":        "Is the stored form a single fast digest or an adaptive password hash?",

	// Authorization.
	"subject_control":         "Does the request choose which record the operation acts on, or which records are returned?",
	"guard_adequacy":          "Do the recorded guards limit the operation to a caller who should be allowed to perform it on this record?",
	"access_adequacy":         "Is the entry's recorded access enough for the operation and the security fields it touches?",
	"operation_applicability": "Does this update only record the signed-in actor's own participation, or does it need authorization on the record?",
	ResponseDisclosureProtocol + " subject_control": "Does request data select the returned records?",
	ResponseDisclosureProtocol + " guard_adequacy":  "Do the conditions in the code keep the credential fields from callers who do not need them?",
	ResponseDisclosureProtocol + " access_adequacy": "Does the entry's recorded access limit this credential-bearing response to the audience that needs every listed field?",

	// Code evaluation and redirects.
	"code_control":                                   "Where does request text sit in the interpreter's code operand?",
	"code_restriction":                               "Which enforced restriction applies to the code operand?",
	CodeProtocol + " protection_coverage":            "Is protection enforced on every relevant operand and path?",
	RedirectProtocol + " destination_control":        "Which part of the redirect destination does request text control?",
	RedirectProtocol + " destination_restriction":    "Which enforced check applies to the redirect destination?",
	RedirectProtocol + " protection_coverage":        "Is protection enforced on every relevant destination path?",
	DeserializationProtocol + " protection_coverage": "Is the protection enforced on every path?",
	UploadProtocol + " protection_coverage":          "Is the type restriction enforced before the write on every relevant path?",
	"deserialization_exposure":                       "Do request-controlled bytes reach the verified deserializer's data operand?",
	"integrity_control":                              "Does a keyed check verify the same bytes before the deserializer runs?",
	"class_restriction":                              "Does an allow-list limit the classes the data can name to classes with no dangerous behavior?",
	"type_restriction":                               "Which server-side restriction applies to the stored file's type?",
	"execution_exposure":                             "Can the stored file be requested and run?",

	// Commands, paths and outbound requests.
	"shell_syntax_protection":                  "Can outside text change the effective shell syntax of this process call?",
	"executable_control":                       "Is the program or interpreter that runs fixed, or limited to a finite choice in the code?",
	"argument_control":                         "Can a request value in a separate argument supply an option or interpreter input, or is it limited to data?",
	"guard_bypass":                             "Does a value pass every guard on a guarded path and still add a command, substitution, redirection or option?",
	CommandProtocol + " protection_coverage":   "Do the other answers cover every relevant request-derived operand and path?",
	"path_traversal":                           "Can outside text select a file outside the intended location through the path operand?",
	"containment_control":                      "Which enforced containment, if any, protects the path operand?",
	PathProtocol + " protection_coverage":      "Do the other answers cover every request-derived path to the path operand and every feasible branch?",
	SSRFProtocol + " destination_control":      "Which part of the outbound destination does request-derived text control?",
	SSRFProtocol + " destination_restriction":  "Which enforced restriction, if any, limits the destination before the call?",
	SSRFProtocol + " protection_coverage":      "Do the other answers cover every request-derived path to the destination and every feasible branch?",
	"prototype_key_control":                    "Can the key operand select a prototype lookup followed by a write on the shared object prototype?",
	"key_guard_bypass":                         "Does a recorded key guard leave an inherited route to the prototype open?",
	PollutionProtocol + " protection_coverage": "Do the recorded controls protect every relevant key-bearing path and lookup level?",

	// Configuration and information exposure.
	"setting_effect": "Is the recorded setting applied to the deployed application?",
	"weakness":       "Does the setting weaken this application, given the application facts joined to it?",
	"mitigation":     "Do the recorded mitigations remove the weakness?",
	DirectoryDisclosureProtocol + " weakness":     "Does indexing this directory disclose names, metadata or content meant for a narrower audience than this entry?",
	"exposure_output":                             "Does the recorded operation emit server configuration, environment, runtime state or a stack?",
	"exposure_reach":                              "Can a caller reach the operation through the recorded entry?",
	RenderedDocumentProtocol + " exposure_output": "Does the document this renderer sends serialize sensitive material or internal server state?",

	// Logging.
	"data_class":       "Is the logged request value a credential, personal data or neither?",
	"content_exposure": "Does this log call write the value's content, wholly or in part?",
	"redaction":        "Is the value redacted or masked before this log call on every relevant path?",
	"log_exposure":     "Does this log call expose credential or personal-data content to the log?",
	ConfiguredLoggingProtocol + " data_class":       "Is the configured value a secret used to authenticate, authorize, sign or connect as a privileged user?",
	ConfiguredLoggingProtocol + " content_exposure": "Does any supported path write secret content into the log?",
	ConfiguredLoggingProtocol + " redaction":        "Does a supported transform or logger setting remove or mask the secret before logging on every relevant path?",
	ConfiguredLoggingProtocol + " log_exposure":     "Does this log call write the configured secret's revealing content without effective redaction?",

	// Field writes.
	"key_control":     "Does the request choose which properties are written?",
	"key_restriction": "Do the recorded key guards limit the names to a set that excludes fields the request should not choose?",
	"field_impact":    "Does the target have a field the request should not choose?",

	// Database queries and validation.
	"validation":                                   "Is the request input validated enough for this use, under the analysis guidelines and any declared requirement?",
	"protection":                                   "Is the query, update or insert at this sink built so request values cannot change its structure, under the analysis guidelines?",
	"injection_protection":                         "Can request-controlled input change executable database query syntax?",
	NoSQLProtocol + " injection_protection":        "Can request-controlled input change executable database query syntax or selector operators?",
	"all_paths_protected":                          "Is injection protection established on every relevant feasible branch?",
	"source_coverage":                              "Are a request source and its transfer into the query slot established?",
	"library_coverage":                             "Do the import evidence and the API contract establish the actual collection and query behavior?",
	"guard_coverage":                               "Are the relevant middleware and value checks described well enough to judge their effect?",
	"path_coverage":                                "Is at least one relevant path from the request to the operation established as feasible?",
	DocumentOperationProtocol + " operation":       "What is the call, judged from how its receiver is defined and from the call itself?",
	DocumentOperationProtocol + " request_control": "Can an attacker send an input that changes this database operation beyond the choices the code lists?",
	SQLTextOperationProtocol + " operation":        "What does the call do with SQL text?",
	SQLTextOperationProtocol + " request_control":  "Can an attacker send an input that changes the SQL statement beyond the choices the code lists?",
	"field_requirement":                            "Does the source or an explicit requirement establish a concrete policy for this field?",
	ValidationProtocol + " validation":             "Does server-side enforcement on the supplied path meet the declared policy for this field?",
	"enforcement_coverage":                         "Is enough server code present and linked to judge how the field policy is enforced?",

	// Browser output.
	"output_context":          "In which browser output context is this value written?",
	"encoding_adequacy":       "Does the encoding before this sink protect this output context on every relevant source path?",
	"sanitizer_effectiveness": "Is effective sanitization applied before this sink on every relevant path?",
	"xss_all_paths_protected": "Is every relevant source-to-sink path protected for its output context?",
	"xss_exposure":            "Can untrusted input reach active browser markup or code in this rendering?",
}

// writtenAnswerMeanings holds a meaning for each answer whose description
// only repeats its name, keyed by "question answer", or by "version question
// answer" where one name means something else under one version. These
// questions list their answers without describing them, so each text
// restates the answer from its question's instruction.
var writtenAnswerMeanings = map[string]string{
	// Browser output.
	"output_context html_text":          "The value is written as text between HTML tags.",
	"output_context html_attribute":     "The value is written inside a quoted attribute that is not active.",
	"output_context url":                "The value is written where the browser reads a URL.",
	"output_context script":             "The value is written inside script code.",
	"output_context style":              "The value is written inside style text.",
	"output_context unquoted_attribute": "The value is written into an attribute without quotes.",
	"output_context active_attribute":   "The value is written into an active attribute, such as an event handler.",
	"output_context html_tag":           "The value takes part in building an HTML tag itself.",
	"output_context template_code":      "The value is written into template code.",
	"output_context unknown":            "The output context is unresolved or mixed in the supplied evidence.",

	"encoding_adequacy adequate":          "A verified encoder, or escaped output, that fits this exact output context is applied before the sink on every relevant source path.",
	"encoding_adequacy inadequate":        "Encoding is applied, but it does not fit this output context on some relevant source path.",
	"encoding_adequacy not_present":       "No encoder is on the path.",
	"encoding_adequacy unknown":           "The supplied code does not establish what the encoding does.",
	"sanitizer_effectiveness effective":   "A verified sanitizer that applies here runs before this sink on every relevant path.",
	"sanitizer_effectiveness ineffective": "A sanitizer is applied, but its supplied semantics establish a bypass or a context it does not fit.",
	"sanitizer_effectiveness absent":      "No sanitizer is shown.",
	"sanitizer_effectiveness unknown":     "A helper, its body, its configuration or its version is missing, so the sanitizer's effect is not established.",
	"xss_all_paths_protected yes":         "Every modeled source-to-sink path is protected for its output context.",
	"xss_all_paths_protected no":          "At least one established path is unsafe for its output context.",
	"xss_all_paths_protected unknown":     "Source, storage, API, guard or transformation evidence is missing for some path.",
	"xss_exposure vulnerable":             "Untrusted input reaches active browser markup or code: a verified source, binding, transfer path and output context with inadequate protection on a supported path.",
	"xss_exposure protected":              "Protection that fits the output context is applied on every relevant path.",
	"xss_exposure unknown":                "The evidence is missing or contradictory.",
	"xss_exposure not_applicable":         "There is no rendering claim, as for data returned only as JSON.",

	// Code evaluation.
	"code_control whole_program":                     "Request text is program code in the interpreter's code operand, outside any string literal.",
	"code_control inside_string_literal":             "Request text is inside a string literal of the code the interpreter runs.",
	"code_control data_only":                         "The code is fixed; request data reaches the interpreter only as context data.",
	"code_control none":                              "No request text reaches the interpreter's code operand.",
	"code_control unknown":                           "The supplied evidence does not establish where request text sits in the code operand.",
	"code_restriction allowlist_grammar":             "An enforced allow-list or grammar limits what the code operand can contain.",
	"code_restriction type_conversion":               "An enforced type conversion limits the code operand.",
	"code_restriction blacklist_only":                "Only a blacklist is applied to the code operand; quoting and blacklist replacement do not constrain code.",
	"code_restriction sandbox_library":               "A sandbox library evaluates the code operand.",
	"code_restriction none":                          "No enforced restriction on the code operand is established.",
	"code_restriction unknown":                       "The supplied evidence does not establish which restriction applies to the code operand.",
	CodeProtocol + " protection_coverage complete":   "Protection is enforced on every relevant operand and path.",
	CodeProtocol + " protection_coverage incomplete": "Protection is missing on at least one relevant operand or path.",
	CodeProtocol + " protection_coverage unknown":    "The supplied evidence does not establish coverage; a missing flow counts as unknown.",

	// Redirects.
	RedirectProtocol + " destination_control full_url":                "Request text controls the whole redirect URL.",
	RedirectProtocol + " destination_control host":                    "Request text controls the host of the redirect destination.",
	RedirectProtocol + " destination_control path_only":               "Request text controls only the path of the redirect destination; a path that starts with one slash can still form //host or /\\host.",
	RedirectProtocol + " destination_control fixed_origin":            "The code fixes the origin of the redirect destination.",
	RedirectProtocol + " destination_control none":                    "No request text reaches the redirect destination.",
	RedirectProtocol + " destination_control unknown":                 "The supplied evidence does not establish which part of the destination request text controls.",
	RedirectProtocol + " destination_restriction same_site_relative":  "An enforced check allows only relative destinations on this site and excludes // and backslash.",
	RedirectProtocol + " destination_restriction parsed_origin_check": "An enforced check parses the destination and checks its origin.",
	RedirectProtocol + " destination_restriction host_allowlist":      "An enforced check compares the destination's host with an allow-list.",
	RedirectProtocol + " destination_restriction prefix_or_substring": "Only a prefix or substring test of the destination text is applied.",
	RedirectProtocol + " destination_restriction none":                "No enforced check on the destination is established.",
	RedirectProtocol + " destination_restriction unknown":             "The supplied evidence does not establish which check is applied.",
	RedirectProtocol + " protection_coverage complete":                "Protection is enforced on every relevant destination path.",
	RedirectProtocol + " protection_coverage incomplete":              "Protection is missing on at least one relevant destination path.",
	RedirectProtocol + " protection_coverage unknown":                 "The supplied evidence does not establish coverage; a missing flow counts as unknown.",

	// Deserialization.
	"deserialization_exposure vulnerable":                       "Request-controlled bytes reach the verified deserializer's data operand.",
	"deserialization_exposure protected":                        "A control protects the deserializer's data operand from request-controlled bytes.",
	"deserialization_exposure not_applicable":                   "The question does not apply: no request-controlled bytes reach this data operand.",
	"deserialization_exposure unknown":                          "The supplied evidence does not establish whether request-controlled bytes reach the data operand.",
	"integrity_control none":                                    "No keyed check of the bytes is established before the call.",
	"integrity_control verified_before_decode":                  "A keyed check verifies the same bytes before the deserializer runs.",
	"integrity_control present_inadequate":                      "A check is present, but it is not a keyed verification of the same bytes before the call; unkeyed hashes, encodings and format checks give no integrity.",
	"integrity_control unknown":                                 "The supplied evidence does not establish what the integrity check does.",
	"class_restriction none":                                    "No class allow-list is present.",
	"class_restriction adequate":                                "An allow-list limits the classes the data can name to classes with no dangerous behavior.",
	"class_restriction inadequate":                              "An allow-list is present, but it does not limit the classes to ones with no dangerous behavior.",
	"class_restriction unknown":                                 "The supplied evidence does not establish what the class allow-list does.",
	DeserializationProtocol + " protection_coverage complete":   "The protection is enforced on every path.",
	DeserializationProtocol + " protection_coverage incomplete": "The protection is missing on at least one path.",
	DeserializationProtocol + " protection_coverage unknown":    "The supplied evidence does not establish coverage; a missing flow counts as unknown.",

	// Uploads.
	"type_restriction none":                            "No server-side restriction applies to the stored file's type.",
	"type_restriction client_declared_only":            "Only a client-supplied type or name is checked, and the client can choose it.",
	"type_restriction extension_allow_list":            "The file's extension is checked against an allow-list.",
	"type_restriction content_check":                   "The file's content is checked, such as its leading bytes.",
	"type_restriction re_encoded":                      "The content is re-encoded and the file name is generated.",
	"type_restriction unknown":                         "The supplied evidence does not establish the restriction on the file's type.",
	"execution_exposure served_executable":             "The file is stored in a served directory where a client-chosen extension can run.",
	"execution_exposure served_static":                 "The file is served, but no client-chosen executable extension can reach it.",
	"execution_exposure not_served":                    "The stored file is not served.",
	"execution_exposure unknown":                       "The supplied evidence does not establish whether the stored file is served or can run.",
	UploadProtocol + " protection_coverage complete":   "The type restriction is enforced before the write on every relevant path.",
	UploadProtocol + " protection_coverage incomplete": "The type restriction is missing before the write on at least one relevant path.",
	UploadProtocol + " protection_coverage unknown":    "The supplied evidence does not establish coverage; a missing flow counts as unknown.",
}
