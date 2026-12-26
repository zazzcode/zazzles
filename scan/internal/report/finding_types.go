package report

import "github.com/zazzcode/zazzles/scan/internal/analysis"

// Extend only this report's copy. Changing the shared description would
// rewrite the glossary of every report, even for other languages.
func includeJavaOperation(types []analysis.FindingType, id, detail string) {
	for i := range types {
		if types[i].ID == id {
			types[i].Coverage += detail
			return
		}
	}
}

// With a Java decoder selected, an operation-wide impact statement
// would assign capabilities to a receiver with unknown permissions.
func describeJavaDecoder(types []analysis.FindingType) {
	for i := range types {
		if types[i].ID != "unsafe-deserialization" {
			continue
		}
		types[i].Description = "Request data reaches a verified deserializer. Check the capability recorded for each operation."
		types[i].Interpretation = "Java XStream.fromXML leaves the installed version and type permissions unresolved. Keep that call in Review. For other operations, use the recorded format, class restrictions and configuration to assess impact. Format checks and unkeyed hashes cannot establish integrity."
		return
	}
}

// findingTypes is the shared terminology registry, independent of detector verdicts.
var findingTypes = []analysis.FindingType{
	{ID: "dom-xss", Label: "Client-side XSS", Coverage: "bounded browser DOM and Angular/React/Vue analysis",
		Description:    "Browser or API data reaches a DOM or framework rendering operation in an active output context.",
		Interpretation: "Client entries identify browser sources and verified sinks. Raw flows are construction findings; unknown origin, trust-to-template linkage or API response mapping remains Review. Framework defaults can protect a specific output.",
		Remediation:    "Prefer text APIs and default framework escaping/sanitization. Sanitize rich HTML before rendering, remove unnecessary trust bypasses and verify API origins."},
	{ID: "rendering-flow-review", Label: "Rendering Flow Review", Coverage: "bounded API response evidence",
		Description:    "Data returned by an API needs its browser consumer linked before a rendering claim can be assessed.",
		Interpretation: "JSON output alone is not an XSS sink or a vulnerability. This record is incomplete flow context for further analysis.",
		Remediation:    "Locate the browser consumer, establish its output context and protections, and assess that rendering flow before changing API data handling."},
	{ID: "sql-injection", Label: "SQL Injection", Coverage: "bounded analysis",
		Description:    "Input changes executable SQL structure instead of remaining a data value, potentially changing what the database reads or writes.",
		Interpretation: "An SQL Injection pill identifies the risk family being reviewed. String-built executable SQL is poor practice to remediate even without a proven exploit; a library-managed search value may remain unresolved. The finding status and evidence determine the actual claim. The pill alone does not confirm injection.",
		Remediation:    "Use the verified driver's parameter-binding API for values. Review dynamic identifiers separately. Keep business-field validation independent of query-structure protection."},
	{ID: "nosql-injection", Label: "NoSQL Injection", Coverage: "bounded analysis",
		Description:    "Untrusted input changes a NoSQL query's operators, selector structure, or executable expression rather than remaining an allowed data value.",
		Interpretation: "Executable $where string construction is poor practice to refactor even without a proven exploit. An unmodeled document constraint alone is Review, not an established defect. Inspect actual value types, keys, transformations, library behavior, and the named status.",
		Remediation:    "Prefer data-only query APIs, constrain scalar slots and permitted keys/operators, and avoid building executable $where strings from input."},
	{ID: "command-injection", Label: "Command Injection", Coverage: "bounded Node child_process and Python os/subprocess analysis",
		Description:    "Request-controlled values reach an operating-system process: shell command text, the executable, a separate argument or process shell configuration.",
		Interpretation: "One record per process use, with separate shell-syntax, executable-selection and argument facets under a declared POSIX assumption. A Confirmed vulnerability record is a static source judgment, not runtime exploitation or independent Findings Review. Shell-disabled argument arrays do not by themselves establish protection; an unknown utility's options and unmodeled platform behavior remain Review.",
		Remediation:    "Prefer eliminating process execution. Otherwise use a fixed trusted absolute executable, pass values as separate arguments with the shell disabled, and enforce utility-specific constraints such as a finite set of permitted values. Do not rely on stripping punctuation or on `--` as a universal option terminator."},
	{ID: "path-traversal", Label: "Path Traversal", Coverage: "bounded Node fs and Python open/io.open/pathlib read and write analysis",
		Description:    "A request-controlled value selects the file a read or write operation opens, so '..' segments, an absolute path or an unconstrained name can reach files outside the intended directory.",
		Interpretation: "One record per filesystem use, with separate traversal, containment-control and coverage assessments under a declared POSIX assumption. A Confirmed vulnerability record is a static source judgment (CWE-22), not runtime exploitation or independent Findings Review. Normalization, join or resolve calls, a '..' blacklist, a prefix check without a separator and error handling do not establish containment. Framework file-serving wrappers, uploads, deletes, archives and symbolic-link or race behavior are not modeled and stay Review or uncovered.",
		Remediation:    "Select files by a trusted identifier or a finite allow-list. Otherwise resolve the final path and enforce a path-component-boundary containment check against the trusted directory before the operation, and decide deliberately how symbolic links are treated."},
	{ID: "input-validation", Label: "Input Validation", Coverage: "bounded analysis",
		Description:    "Server-side checks enforce the business requirements for a field, such as required presence, runtime type, permitted format, range, or length.",
		Interpretation: "Poor input validation means an applicable requirement is not adequately enforced. This neutral family label also covers unresolved checks and supported protection: no validator identified in an analyzed slice is not proof that every execution path lacks validation. Free-text punctuation is not itself a defect.",
		Remediation:    "Define field-specific requirements and enforce them before use on all applicable paths. Verify guard behavior and middleware. Apply destination-specific protection separately."},
	{ID: "account-creation-validation", Label: "Account Creation Validation", Coverage: "bounded analysis",
		Description:    "Required account fields and enforcing guards must be checked before an account is persisted.",
		Interpretation: "Review field requirements, conditional bypasses, and generated persistence behavior. A modeled create operation alone does not prove a registration bypass.",
		Remediation:    "Enforce required fields before persistence, terminate rejected paths, add appropriate database constraints, and test the persisted result."},
	{ID: "server-side-request-forgery", Label: "Server-Side Request Forgery", Coverage: "bounded global fetch, axios and Python requests/httpx/urllib destination analysis",
		Description:    "A request-controlled value chooses the destination of an outbound HTTP request the server makes, so it can reach hosts the requester cannot reach directly.",
		Interpretation: "One record per outbound call whose destination operand a request value reaches through a verified client, with separate destination-control, restriction and coverage assessments. A Confirmed vulnerability record is a static source judgment (CWE-918), not network reachability, DNS, redirect or deployment-policy analysis. A string prefix test is poor practice, not a restriction. Second-order destinations and unverified clients stay outbound observations.",
		Remediation:    "Select destinations from a fixed table of trusted URLs. Otherwise parse the URL, allow-list scheme and host before the request, and disable or re-check redirects."},
	{ID: "outbound-request-safety", Label: "Outbound Request Safety", Coverage: "bounded analysis",
		Description:    "Input used in an outbound request may affect its destination, headers, or other request values. Unrestricted destination control can lead to server-side request forgery (SSRF).",
		Interpretation: "The current scanner records bounded outbound-use evidence. A pill does not establish SSRF, destination reachability, or complete response-flow analysis.",
		Remediation:    "Verify allowed destinations and protocols, redirect handling, network boundaries, and sensitive request values for the specific HTTP client."},
	{ID: "reflected-xss", Label: "Reflected XSS", Coverage: "bounded server response and template analysis",
		Description:    "Request-controlled content is reflected into a browser response in a context that allows it to execute as script.",
		Interpretation: "Request input reaches an HTML response or template output. Raw output is a construction finding; unknown context or sanitizers remain Review. Escaping protects only its modeled output context. Runtime exploitation is not implied.",
		Remediation:    "Use context-appropriate output encoding and safe template or DOM APIs. Input validation alone does not replace correct output handling."},
	{ID: "stored-xss", Label: "Stored XSS", Coverage: "bounded model-field write/read and server template analysis",
		Description:    "Untrusted data is persisted and later rendered in an active browser context.",
		Interpretation: "A matching model and field link source writes to rendering reads. Unresolved write origins remain Review; a verified raw path is a construction finding. A dependency version alone does not establish a reachable XSS flow.",
		Remediation:    "Preserve the intended stored data; apply context-appropriate escaping or maintained sanitization at every rendering sink, and review existing stored content."},
	{ID: "sensitive-data-logging", Label: "Sensitive Data Logging", Coverage: "bounded analysis",
		Description:    "Logs expose credentials, tokens, personal information, or other sensitive values to readers or storage that should not receive them.",
		Interpretation: "Covers verified console and winston calls in analyzed route handlers that receive request values with credential or personal-data evidence. A field name is a hint for review, not proof; Authorization and Cookie headers are credentials by HTTP semantics. Morgan request logging that records URLs is checked against credentials read from the query string. Constant messages are not leaks. Non-request secrets and logger redaction configuration are not yet analyzed.",
		Remediation:    "Avoid logging secrets; minimize sensitive fields and apply verified redaction before emission. Review log access and retention."},
	{ID: "sensitive-operation-review", Label: "Sensitive Operation Review", Coverage: "bounded analysis",
		Description:    "A possible sensitive use was recorded but does not yet map to a more specific supported risk family.",
		Interpretation: "This is an analysis category. Inspect the evidence and missing operation semantics before making a security claim.",
		Remediation:    "Resolve the source, operation, API behavior, and required protection before selecting a fix."},
}

var interpreterFindingTypes = []analysis.FindingType{
	{ID: "code-injection", Label: "Code Injection", Coverage: "bounded interpreter operand analysis", Description: "Request text reaches an interpreter code operand.", Interpretation: "A verified code operand path is judged separately from data passed to fixed code.", Remediation: "Use a data parser or a restricted grammar instead of evaluating request text."},
	{ID: "template-injection", Label: "Server-Side Template Injection", Coverage: "bounded template-engine source analysis", Description: "Request text is compiled as template source by a server-side template engine.", Interpretation: "Template source and render variables are separate operands; only source compiled by a verified engine is this claim. A shared construction also has its XSS record.", Remediation: "Keep the template constant and pass request values as render variables."},
	{ID: "unsafe-deserialization", Label: "Unsafe deserialization", Coverage: "verified deserializer and request data paths", Description: "Request-controlled bytes reach a deserializer that supports code execution or object injection.", Interpretation: "What the format can do is a fact of the verified operation and its options, not a judgment. Code execution is by format design; for object injection the effect depends on the classes available, and no gadget chain is claimed. Decoding, format checks and unkeyed hashes are not protection.", Remediation: "Use a data-only format or loader for untrusted bytes."},
	{ID: "unrestricted-upload", Label: "Unrestricted File Upload", Coverage: "bounded upload write analysis", Description: "A client upload is stored with a client-chosen type where it can be served.", Interpretation: "The stored name, server-side type controls and destination are source facts; path containment is a separate claim.", Remediation: "Generate the stored name, derive or allow-list the extension on the server, check or re-encode content, and store uploads outside the served tree."},
	{ID: "open-redirect", Label: "Open Redirect", Coverage: "bounded redirect destination analysis", Description: "Request text chooses an off-site navigation destination.", Interpretation: "Destination control and enforcing same-origin restrictions are assessed independently.", Remediation: "Select a destination from trusted constants or enforce parsed same-origin and host restrictions."},
}

// applicationFindingTypes are listed in a report only when a record of their
// kind is present, so reports without them keep their bytes.
var applicationFindingTypes = []analysis.FindingType{
	{ID: "information-exposure", Label: "Information Exposure", Coverage: "bounded PHP diagnostic-output analysis",
		Description:    "A diagnostic operation whose output reveals server configuration, environment, runtime state or a stack is reachable from an entry (CWE-200, CWE-215).",
		Interpretation: "The operation and what it reveals are facts of the verified diagnostic contract. Conditions that dominate the operation are recorded as evidence, and whether they restrict the caller is judged. Dumping an ordinary local value is not this claim. Framework dump() output depends on the debug environment and stays Review.",
		Remediation:    "Remove the diagnostic operation from served code, or restrict it to an authenticated administrator and a non-production environment."},
	{ID: "credential-response-disclosure", Label: "Credential Response Disclosure", Coverage: "bounded JavaScript and TypeScript ORM association and HTTP response analysis",
		Description:    "An HTTP response emits a related model field with a verified credential role (CWE-201).",
		Interpretation: "The trace links the field through the association and supported projections to the response. Entry access and guard adequacy are judged for those fields.",
		Remediation:    "Allow-list response fields and limit recipients of any credential data the endpoint must return."},
	{ID: "mass-assignment", Label: "Mass Assignment", Coverage: "bounded PHP key-controlled write analysis",
		Description:    "A request chooses the names of the properties written on an object that has a field the request should not choose (CWE-915).",
		Interpretation: "The record establishes that the property names come from the request, how they are written and which fields of the target carry a credential, login identifier or role source by framework contract. A field-name hint is weighed, not trusted. A key allow-list is a control whose adequacy is judged. Form, serializer and payload mapping are recorded in Review. Whether a named write is authorized is a separate claim.",
		Remediation:    "Write each permitted field through a named setter from a named request field, or intersect the request keys with a literal allow-list that excludes privilege, credential and identity fields."},
	{ID: "missing-authorization", Label: "Missing Authorization", Coverage: "bounded PHP authorization analysis",
		Description:    "An operation changes or reveals a record the request selects without a guard or an entry rule that covers it (CWE-862, CWE-639).",
		Interpretation: "The record lists the subject, the operation, the entry's access and the guards that dominate the operation. A guard is evidence. Whether it is enough is judged. A role name is a string.",
		Remediation:    "Authorize the operation on the selected record, and require the same access on every entry that writes the field."},
	{ID: "address-based-access", Label: "Address-Based Access", Coverage: "bounded PHP address-check analysis",
		Description:    "An operation is limited by the caller's network address (CWE-291).",
		Interpretation: "An address check is a property of the connection, not of the user. A framework client address depends on trusted-proxy configuration, which is recorded as unread until that configuration is read.",
		Remediation:    "Do not authorize a state change from the peer address alone. Require an authenticated caller and authorize the operation on the selected record."},
}

var findingTypesByID = func() map[string]analysis.FindingType {
	index := make(map[string]analysis.FindingType, len(findingTypes))
	for _, t := range append(append(append(append(append([]analysis.FindingType{}, findingTypes...), interpreterFindingTypes...), applicationFindingTypes...), accountFindingTypes...), configurationFindingTypes...) {
		index[t.ID] = t
	}
	index[pollutionFindingType.ID] = pollutionFindingType
	return index
}()

func findingTypeIDs(u analysis.CandidateUse) []string {
	kind := u.Kind
	if u.Check != nil {
		kind = u.Check.Kind
	}
	ids := []string{}
	switch kind {
	case "xss_data_candidate":
		return append(ids, "rendering-flow-review")
	case "sql_query", "sql_query_candidate":
		ids = append(ids, "sql-injection")
	case "nosql_query", "nosql_query_candidate":
		ids = append(ids, "nosql-injection")
	case "command_execution_candidate":
		return append(ids, "command-injection")
	case "path_traversal_candidate":
		return append(ids, "path-traversal")
	case "input_validation", "input_validation_candidate":
		ids = append(ids, "input-validation")
	case "account_creation", "account_creation_candidate":
		ids = append(ids, "account-creation-validation", "input-validation")
	case "outbound_http", "outbound_http_candidate":
		ids = append(ids, "outbound-request-safety")
	case analysis.PollutionKind:
		return []string{analysis.PollutionFinding}
	case "code", "code_execution_candidate":
		return []string{"code-injection"}
	case "template_injection_candidate":
		return []string{"template-injection"}
	case "redirect", "open_redirect_candidate":
		return []string{"open-redirect"}
	case analysis.DeserializationKind:
		return []string{"unsafe-deserialization"}
	case analysis.ExposureKind:
		return []string{"information-exposure"}
	case analysis.MassAssignmentKind:
		return []string{"mass-assignment"}
	case analysis.AuthorizationKind:
		if u.Authorization != nil && len(u.Authorization.ResponseFields) > 0 {
			return []string{"credential-response-disclosure"}
		}
		if authorizationAddressOnly(u) {
			return []string{"address-based-access"}
		}
		return []string{"missing-authorization"}
	case analysis.AccountEnumerationKind, analysis.RecoveryDeliveryKind, analysis.PasswordHashKind:
		return []string{accountFindingType(u)}
	case analysis.ConfigurationKind:
		return []string{"insecure-configuration"}
	case "upload", "file_upload_candidate":
		return []string{"unrestricted-upload"}
	case "ssrf_candidate":
		return append(ids, "server-side-request-forgery")
	case "log_sink", "log_sink_candidate":
		// Field validation does not change what a log line contains; it is reported on its own record.
		return append(ids, "sensitive-data-logging")
	case "xss_candidate":
		if u.XSS != nil && u.XSS.EntryKind == "client" {
			return append(ids, "dom-xss")
		}
		if u.XSS != nil && u.XSS.Type == "stored" {
			return append(ids, "stored-xss")
		}
		return append(ids, "reflected-xss")
	default:
		ids = append(ids, "sensitive-operation-review")
	}
	if kind != "input_validation" && kind != "input_validation_candidate" && kind != "account_creation" && kind != "account_creation_candidate" {
		for _, g := range u.Gaps {
			switch g.Kind {
			case "input_validation_absent", "input_validation_unresolved", "input_validation_middleware", "validation_insufficient_for_sink", "validation_type_only", "sink_must_bind_free_text", "validation_free_text_bound":
				return append(ids, "input-validation")
			}
		}
		if u.Check != nil && u.Check.Validation != "" {
			ids = append(ids, "input-validation")
		}
	}
	return ids
}
