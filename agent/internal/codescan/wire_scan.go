package codescan

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/internal/reportversion"
	"github.com/zazzcode/zazzles/internal/sensitivefields"
)

type span struct {
	File      string `json:"file"`
	StartLine int    `json:"start_line"`
	EndLine   int    `json:"end_line"`
	StartByte int    `json:"start_byte"`
	EndByte   int    `json:"end_byte"`
}

type evidence struct {
	Text   string `json:"text"`
	Kind   string `json:"kind"`
	Span   span   `json:"span"`
	SHA256 string `json:"sha256"`
}

type gap struct {
	Kind   string `json:"kind"`
	Detail string `json:"detail"`
	At     span   `json:"at"`
}

type entryAccess struct {
	Authentication string     `json:"authentication"`
	Sources        []evidence `json:"sources"`
}
type componentRef struct {
	ID      string `json:"id"`
	Version string `json:"version"`
	Digest  string `json:"digest"`
}
type entry struct {
	Transports      []savedTransport `json:"transports"`
	UnknownMetadata json.RawMessage  `json:"unknown_metadata"`
	Browser         *savedBrowser    `json:"browser"`
	GraphQL         *savedGraphQL    `json:"graphql"`
	GRPC            *savedGRPC       `json:"grpc"`
	Function        *savedFunction   `json:"function"`
	Gaps            []gap            `json:"gaps"`
	Access          *entryAccess     `json:"access"`
	ID              string           `json:"id"`
	Kind            string           `json:"kind"`
	Name            string           `json:"name"`
	InstanceID      string           `json:"instance_id"`
	Location        evidence         `json:"location"`
	HTTP            *savedHTTP       `json:"http"`
}

// savedHTTP is the delivery of a route.
type savedHTTP struct {
	Method     string   `json:"method"`
	Path       string   `json:"path"`
	SourcePath string   `json:"source_path"`
	Surface    string   `json:"surface"`
	Framework  string   `json:"framework"`
	Aliases    []string `json:"aliases"`
	// PrefixUnread is the call that hands the route's router to code that was not
	// read: the path can lack a prefix.
	PrefixUnread *evidence `json:"prefix_unread"`
}

type registration struct {
	Framework   string     `json:"framework"`
	DerivedFrom []evidence `json:"derived_from"`
	Gaps        []gap      `json:"gaps"`
	ID          string     `json:"id"`
	EntryID     string     `json:"entry_id"`
	Origin      evidence   `json:"origin"`
}

type dispatch struct {
	Stage          *int       `json:"stage"`
	Conditions     []evidence `json:"conditions"`
	ID             string     `json:"id"`
	EntryID        string     `json:"entry_id"`
	RegistrationID string     `json:"registration_id"`
	CallableID     string     `json:"callable_id"`
	Mechanism      string     `json:"mechanism"`
	Resolution     string     `json:"resolution"`
	Gaps           []gap      `json:"gaps"`
}

type callable struct {
	Name       string   `json:"name"`
	Language   string   `json:"language"`
	ID         string   `json:"id"`
	Definition evidence `json:"definition"`
}

type invocation struct {
	Receiver   *coverageInput           `json:"receiver"`
	Closures   []coverageInput          `json:"closures"`
	Controls   []savedInvocationControl `json:"controls"`
	Inputs     []coverageInput          `json:"inputs"`
	Gaps       []gap                    `json:"gaps"`
	ID         string                   `json:"id"`
	EntryID    string                   `json:"entry_id"`
	DispatchID string                   `json:"dispatch_binding_id"`
}

type checkMatch struct {
	Logging      *loggingWitness `json:"logging_privacy"`
	CheckID      string          `json:"check_id"`
	EntryID      string          `json:"entry_id"`
	InvocationID string          `json:"invocation_context_id"`
	UseCount     int             `json:"use_count"`
}

type scanFinding struct {
	ID               string   `json:"id"`
	UseID            string   `json:"use_id"`
	EntryID          string   `json:"entry_id"`
	InvocationID     string   `json:"invocation_context_id"`
	Status           string   `json:"status"`
	RecordType       string   `json:"record_type"`
	AssessmentState  string   `json:"assessment_state"`
	GroupedInto      string   `json:"grouped_into"`
	GroupedUseIDs    []string `json:"grouped_use_ids"`
	LinkedUseIDs     []string `json:"linked_use_ids"`
	RelatedFindings  []string `json:"related_findings"`
	BlockingEvidence []gap    `json:"blocking_evidence"`
	// Strategy is absent in a report from a build before strategies.
	Strategy *savedStrategy `json:"strategy"`
}

type scanUse struct {
	ControlEdges []savedControlEdge `json:"control_edges"`
	InputFacts   *savedInputFacts   `json:"input_facts"`
	StoredOrigin *struct {
		Stores []struct {
			Writes []struct {
				Literal  bool     `json:"literal"`
				Evidence evidence `json:"evidence"`
			} `json:"writes"`
		} `json:"stores"`
	} `json:"stored_origin"`
	ID           string   `json:"id"`
	EntryID      string   `json:"entry_id"`
	InvocationID string   `json:"invocation_context_id"`
	Kind         string   `json:"kind"`
	Sink         evidence `json:"sink"`
	APIModel     *struct {
		ID      string `json:"id"`
		Library string `json:"library"`
	} `json:"api_model"`
	Dependencies []struct {
		Source     evidence   `json:"source"`
		SinkSlot   string     `json:"sink_slot"`
		StorageKey string     `json:"storage_key"`
		Transfers  []evidence `json:"transfers"`
	} `json:"dependencies"`
	Gaps    []gap      `json:"gaps"`
	Context []evidence `json:"context"`
	Check   *struct {
		ID       string            `json:"id"`
		Kind     string            `json:"kind"`
		Fields   []string          `json:"fields"`
		Method   string            `json:"method"`
		Path     string            `json:"path"`
		Selector *coverageSelector `json:"selector"`
	} `json:"check"`
	Assessment assessment `json:"assessment"`
	Components *struct {
		Digest     string         `json:"digest"`
		Required   []string       `json:"required"`
		Pack       componentRef   `json:"pack"`
		Components []componentRef `json:"components"`
	} `json:"analysis_components"`
	Completeness *struct {
		ClaimKind  string                `json:"claim_kind"`
		Blockers   []gap                 `json:"blockers"`
		Coverage   []gap                 `json:"coverage"`
		Judged     []gap                 `json:"judged_limits"`
		Resolved   []gap                 `json:"resolved_gaps"`
		Required   []string              `json:"required"`
		Evidence   map[string][]evidence `json:"evidence"`
		ModelFacts []string              `json:"model_facts"`
	} `json:"completeness"`
	Authorization *struct {
		Guards []struct {
			Evidence evidence `json:"evidence"`
		} `json:"guards"`
		Facets             []string          `json:"facets"`
		ServerSideRequests []string          `json:"server_side_requests"`
		ResponseFields     []json.RawMessage `json:"response_fields"`
	} `json:"authorization"`

	Path            *savedPathFacts            `json:"path"`
	XSS             *savedXSSFacts             `json:"xss"`
	Redirect        *controlFacts              `json:"redirect"`
	Command         *savedCommandFacts         `json:"command"`
	Code            *controlFacts              `json:"code"`
	Upload          *savedUploadFacts          `json:"upload"`
	Pollution       *controlFacts              `json:"pollution"`
	Deserialization *savedDeserializationFacts `json:"deserialization"`
	Outbound        *savedOutbound             `json:"outbound"`
	Configuration   *savedConfiguration        `json:"configuration"`
	// SettingScope is absent in a report from a build before setting scopes.
	SettingScope *savedSettingScope `json:"setting_scope"`
	Exposure     *struct {
		Guards []evidence `json:"guards"`
	} `json:"exposure"`
	Enumeration    *savedEnumeration    `json:"enumeration"`
	Recovery       *savedRecovery       `json:"recovery"`
	PasswordHash   *savedPasswordHash   `json:"password_hash"`
	MassAssignment *savedMassAssignment `json:"mass_assignment"`

	SensitiveFieldEntries []string `json:"sensitive_field_entries"`

	// FunctionID names the row of functions around the operation. It is
	// absent when there is none and in a report from a build before the table.
	FunctionID *string `json:"function_id"`
}

type assessment struct {
	FollowUp *struct {
		Kind     string    `json:"kind"`
		Symbol   string    `json:"symbol"`
		Status   string    `json:"status"`
		Evidence *evidence `json:"evidence"`
		Reason   string    `json:"reason"`
	} `json:"follow_up"`
	Status           string                       `json:"status"`
	FindingStatus    string                       `json:"finding_status"`
	DeduplicatedFrom string                       `json:"deduplicated_from"`
	RequestDigest    string                       `json:"request_digest"`
	QuestionVersion  string                       `json:"question_version"`
	Provider         string                       `json:"provider"`
	Model            string                       `json:"model"`
	Protection       string                       `json:"protection"`
	ProtectionAnswer *string                      `json:"protection_answer"`
	Reason           string                       `json:"reason"`
	Answers          map[string]string            `json:"answers"`
	AnswerDetails    map[string]savedAnswerDetail `json:"answer_details"`
	Usage            map[string]int64             `json:"usage"`
	Blocking         []gap                        `json:"blocking_gaps"`
	Omissions        []savedOmission              `json:"evidence_omissions"`
	Resolutions      []savedResolution            `json:"resolutions"`
	PathGroups       []savedPathGroup             `json:"path_groups"`
}

type judgmentGuideline struct {
	ID        string   `json:"id"`
	Version   string   `json:"version"`
	Languages []string `json:"languages"`
}

type report struct {
	AnalysisGuidelines []judgmentGuideline `json:"analysis_guidelines"`
	Schema             int                 `json:"schema_version"`
	Presentation       int                 `json:"presentation_version"`
	Root               string              `json:"root"`
	Findings           []scanFinding       `json:"findings"`
	Uses               []scanUse           `json:"uses"`
	Entries            []entry             `json:"entries"`
	Registrations      []registration      `json:"registrations"`
	Dispatch           []dispatch          `json:"dispatch_bindings"`
	Callables          []callable          `json:"callables"`
	Invocations        []invocation        `json:"invocation_contexts"`
	Files              []evidence          `json:"files"`
	Gaps               []gap               `json:"gaps"`
	Practice           []json.RawMessage   `json:"practice_observations"`
	CheckMatches       []checkMatch        `json:"check_matches"`
	SelectedRoute      string              `json:"selected_route"`
	SelectedScope      *struct {
		File  string `json:"registration_file"`
		Route string `json:"route"`
		Kind  string `json:"kind"`
		ID    string `json:"id"`
	} `json:"selected_scope"`
	Only    []string `json:"only_families"`
	Skipped []string `json:"skipped_families"`
	// SharedCode is absent in a report from a build before shared code.
	SharedCode *savedSharedCode `json:"shared_code"`
	// Applications is absent in a report from a build before setting scopes
	// and in a report with no setting of a proven project root.
	Applications []savedApplication `json:"applications"`
	// Functions is absent in a report from a build before the table.
	Functions []savedEnclosingFunction `json:"functions"`
	// SensitiveFields is absent in a report from a build before the project list.
	SensitiveFields *sensitivefields.Summary `json:"sensitive_fields"`
	// PackageFolders is absent in a report from a build before package folder recording.
	PackageFolders []string `json:"package_folders"`
	Discovery      []struct {
		Provider      string `json:"provider"`
		Protocol      string `json:"protocol"`
		RequestDigest string `json:"request_digest"`
		Status        string `json:"model_status"`
	} `json:"discovery_proposals"`
}

type manifest struct {
	Schema   string        `json:"schema"`
	Profile  string        `json:"profile"`
	Producer producer      `json:"producer"`
	Artifact artifact      `json:"artifact"`
	Target   *target       `json:"target"`
	Scope    *scanScope    `json:"scope"`
	Coverage *scanCoverage `json:"coverage"`
	Judgment *scanJudgment `json:"judgment"`
	Claims   []scanClaim   `json:"claims"`
	Limits   []string      `json:"limits"`
}

type producer struct {
	ScannerVersion *string `json:"scanner_version"`
	BuildRevision  *string `json:"build_revision"`
	Binary         *string `json:"binary_sha256"`
}
type artifact struct {
	Path         string `json:"path"`
	Bytes        int64  `json:"bytes"`
	Digest       string `json:"sha256"`
	Schema       int    `json:"schema_version"`
	Presentation int    `json:"presentation_version"`
}
type targetState struct {
	Revision     *string `json:"revision"`
	Tree         *string `json:"tree"`
	ObjectFormat *string `json:"object_format"`
	Worktree     string  `json:"worktree"`
}
type target struct {
	targetState
	RepositoryID *string            `json:"repository_id"`
	Before       targetState        `json:"before"`
	After        targetState        `json:"after"`
	InputsSHA256 string             `json:"inputs_sha256"`
	Inputs       []inputObservation `json:"inputs"`
	RootChildren []directoryChild   `json:"root_children"`
}
type inputObservation struct {
	Path     string           `json:"path"`
	State    string           `json:"state"`
	Roles    []string         `json:"roles"`
	Digest   *string          `json:"sha256"`
	Size     *int64           `json:"bytes"`
	Reason   *string          `json:"reason"`
	Children []directoryChild `json:"children"`
}
type directoryChild struct {
	Name string `json:"name"`
	Type string `json:"type"`
}
type scanScope struct {
	Requested ScopePolicy  `json:"requested"`
	Applied   AppliedScope `json:"applied"`
	Digest    string       `json:"requested_sha256"`
}

type scanCoverage struct {
	Events []coverageEvent            `json:"events"`
	Rows   []coverageRow              `json:"rows"`
	Counts map[string]json.RawMessage `json:"counts"`
}
type coverageEvent struct {
	Surface      string  `json:"surface"`
	EntryID      *string `json:"entry_id"`
	InvocationID *string `json:"invocation_context_id"`
	CheckID      *string `json:"check_id"`
	State        string  `json:"state"`
}
type coverageRow struct {
	coverageEvent
	ID          string  `json:"id"`
	ComponentID *string `json:"component_id"`
	Selector    *struct {
		Kind string `json:"kind"`
		ID   string `json:"id"`
	} `json:"selector_ref"`
	Complete bool             `json:"complete"`
	UseIDs   []string         `json:"use_ids"`
	Reasons  []string         `json:"reasons"`
	GapRefs  []coverageGapRef `json:"gap_refs"`
}
type coverageGapRef struct {
	Ledger     string  `json:"ledger"`
	Index      int     `json:"index"`
	UseID      *string `json:"use_id"`
	DispatchID *string `json:"dispatch_binding_id"`
}

type claimRef struct {
	Ledger string `json:"ledger"`
	Index  int    `json:"index"`
}
type scanClaim struct {
	FindingID         string         `json:"finding_id"`
	UseID             string         `json:"use_id"`
	Kind              string         `json:"kind"`
	Rows              []string       `json:"coverage_row_ids"`
	Blockers          []claimRef     `json:"blockers"`
	Resolved          []claimRef     `json:"resolved_gaps"`
	Coverage          []claimRef     `json:"coverage_gaps"`
	Unclassified      []claimRef     `json:"unclassified_gaps"`
	ResolutionIndices []int          `json:"resolution_indices"`
	OmissionIndices   []int          `json:"omission_indices"`
	LinkedFindingIDs  []string       `json:"linked_finding_ids"`
	Descriptor        scanDescriptor `json:"descriptor"`
}
type scanJudgment struct {
	Provider         *string             `json:"provider"`
	Model            *string             `json:"model"`
	WireVersion      *string             `json:"wire_version"`
	FollowUpBase     *int                `json:"follow_up_base_requests"`
	ReusePolicy      string              `json:"reuse_policy"`
	QuestionVersions []string            `json:"question_versions"`
	Guidelines       []judgmentGuideline `json:"guidelines"`
	Caps             map[string]int      `json:"caps"`
	Stop             struct {
		State  string  `json:"state"`
		Reason *string `json:"reason"`
	} `json:"stop"`
	Discovery struct {
		Enabled bool `json:"enabled"`
		Limit   int  `json:"limit"`
	} `json:"discovery"`
	Uses     []judgmentUse     `json:"uses"`
	Attempts []judgmentAttempt `json:"attempts"`
	Counts   map[string]int    `json:"counts"`
	Reasons  []string          `json:"reasons"`
}
type judgmentPathGroup struct {
	Group  int     `json:"group"`
	Digest *string `json:"request_sha256"`
	Status string  `json:"status"`
}
type judgmentFollowUp struct {
	Status string              `json:"status"`
	Digest *string             `json:"request_sha256"`
	Groups []judgmentPathGroup `json:"path_groups"`
}
type judgmentGate struct {
	Code      string  `json:"code"`
	Basis     *string `json:"basis"`
	Available *int64  `json:"available"`
	Required  *int64  `json:"required"`
}
type judgmentUse struct {
	PrimaryGroups    []judgmentPathGroup `json:"primary_path_groups"`
	FollowUp         *judgmentFollowUp   `json:"follow_up"`
	Gate             *judgmentGate       `json:"gate"`
	UseID            string              `json:"use_id"`
	Outcome          string              `json:"outcome"`
	Reason           *string             `json:"reason"`
	ReusedFrom       *string             `json:"reused_from"`
	InheritedOutcome *string             `json:"inherited_outcome"`
	RequestDigest    *string             `json:"request_sha256"`
	PrimaryDigest    *string             `json:"primary_request_sha256"`
	OriginDigest     *string             `json:"origin_request_sha256"`
	QuestionVersion  *string             `json:"question_version"`
	ComponentDigest  *string             `json:"component_sha256"`
}
type judgmentAttempt struct {
	UseID          *string `json:"use_id"`
	Group          int     `json:"group"`
	Phase          string  `json:"phase"`
	RequestIndex   int     `json:"request_index"`
	AttemptIndex   int     `json:"attempt_index"`
	Digest         string  `json:"request_sha256"`
	RequestedModel *string `json:"requested_model"`
}

// reportHeaderError reads the version marks of saved findings, the shared
// code rule included, with the scanner's rule. It returns the one rescan
// message for a report of another version or rule, an error for marks that
// cannot be read, and nil otherwise.
func reportHeaderError(raw []byte) error {
	h, err := reportversion.ReadHeader(raw)
	if err != nil {
		return err
	}
	return reportversion.Check(h)
}

// decodeCheckedReport decodes findings whose header was read once. A report
// of another version or another shared code rule gets the scanner's message
// under invalid_schema before any check of its records; it is not read.
// Any other header error is kept and returned after the key check.
func decodeCheckedReport(raw []byte, header error, b *budget) (report, error) {
	var r report
	if err := uniqueJSON(raw, b); err != nil {
		return r, err
	}
	if reportversion.IsRescan(header) {
		return r, fmt.Errorf("invalid_schema: %w", header)
	}
	if err := json.Unmarshal(raw, &r); err != nil {
		return r, errors.New("invalid_schema: findings fields are malformed")
	}
	if err := checkExactKeys(raw, reflect.TypeFor[report](), false); err != nil {
		return r, err
	}
	if header != nil {
		return r, fmt.Errorf("invalid_schema: %w", header)
	}
	if r.Uses == nil {
		return r, errors.New("invalid_schema: findings need a uses array")
	}
	return r, nil
}

func decodeManifest(raw []byte, b *budget) (manifest, error) {
	var m manifest
	if err := uniqueJSON(raw, b); err != nil {
		return m, err
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		return m, errors.New("invalid_schema: run manifest fields are malformed")
	}
	if err := checkExactKeys(raw, reflect.TypeFor[manifest](), false); err != nil {
		return m, err
	}
	if err := validateClosedManifestShape(raw); err != nil {
		return m, err
	}
	var object map[string]json.RawMessage
	if json.Unmarshal(raw, &object) != nil || !exactKeys(object, "schema", "profile", "producer", "artifact", "target", "scope", "coverage", "judgment", "claims", "limits") {
		return m, errors.New("invalid_schema: wrong manifest keys")
	}
	for _, key := range []string{"producer", "artifact"} {
		var nested map[string]json.RawMessage
		if json.Unmarshal(object[key], &nested) != nil ||
			key == "producer" && !exactKeys(nested, "scanner_version", "build_revision", "binary_sha256") ||
			key == "artifact" && !exactKeys(nested, "path", "bytes", "sha256", "schema_version", "presentation_version") {
			return m, errors.New("invalid_schema: invalid manifest metadata")
		}
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	var generic any
	if err := d.Decode(&generic); err != nil {
		return m, errors.New("invalid_json: invalid manifest")
	}
	var compact bytes.Buffer
	enc := json.NewEncoder(&compact)
	enc.SetEscapeHTML(false)
	if enc.Encode(generic) != nil || !bytes.Equal(raw, compact.Bytes()) {
		return m, errors.New("invalid_schema: noncanonical manifest")
	}
	if err := reportversion.Check(reportversion.Header{SchemaVersion: &m.Artifact.Schema, PresentationVersion: &m.Artifact.Presentation}); err != nil {
		return m, fmt.Errorf("invalid_schema: %w", err)
	}
	if m.Schema != "zazzles.scan.run/v1" || m.Artifact.Path != "findings.json" ||
		m.Artifact.Bytes < 0 || !isHex(m.Artifact.Digest, 64) || !sortedSet(m.Limits) {
		return m, errors.New("invalid_schema: invalid run profile or artifact")
	}
	if m.Artifact.Bytes > maxFindings {
		return m, errors.New("size_limit: recorded artifact size exceeds limit")
	}
	if m.Producer.Binary != nil && !isHex(*m.Producer.Binary, 64) {
		return m, errors.New("invalid_schema: invalid producer digest")
	}
	for _, fact := range []struct {
		v      *string
		reason string
	}{
		{m.Producer.Binary, "binary_sha256_unknown"}, {m.Producer.ScannerVersion, "scanner_version_unknown"}, {m.Producer.BuildRevision, "build_revision_unknown"},
	} {
		if (fact.v == nil) != slices.Contains(m.Limits, fact.reason) ||
			fact.v != nil && !validProducerLabel(*fact.v) {
			return m, errors.New("invalid_schema: invalid producer metadata")
		}
	}
	switch m.Profile {
	case "report":
		if m.Target != nil || m.Scope != nil || len(m.Limits) > 5 || !slices.Contains(m.Limits, "inputs_unrecorded") {
			return m, errors.New("invalid_schema: invalid report profile")
		}
		for _, code := range m.Limits {
			switch code {
			case "inputs_unrecorded", "coverage_unrecorded", "binary_sha256_unknown", "build_revision_unknown", "scanner_version_unknown":
			default:
				return m, errors.New("invalid_schema: report limits invalid")
			}
		}
	case "inputs", "coverage":
		if m.Target == nil || m.Scope == nil || slices.Contains(m.Limits, "inputs_unrecorded") {
			return m, errors.New("invalid_schema: missing observed inputs or scope")
		}
	default:
		return m, errors.New("invalid_schema: unknown manifest profile")
	}
	if m.Profile == "coverage" {
		if m.Coverage == nil || m.Judgment == nil || m.Claims == nil || slices.Contains(m.Limits, "coverage_unrecorded") {
			return m, errors.New("invalid_schema: missing coverage sections")
		}
	} else if m.Coverage != nil || m.Judgment != nil || m.Claims != nil || !slices.Contains(m.Limits, "coverage_unrecorded") {
		return m, errors.New("invalid_schema: earlier profile contains coverage sections")
	}
	return m, nil
}

func exactKeys(m map[string]json.RawMessage, keys ...string) bool {
	if len(m) != len(keys) {
		return false
	}
	for _, key := range keys {
		if _, ok := m[key]; !ok {
			return false
		}
	}
	return true
}

func checkExactKeys(raw []byte, t reflect.Type, closed bool) error {
	fields := map[reflect.Type]map[string]wireField{}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	return checkKeyValue(d, t, closed, fields, t == reflect.TypeFor[report](), true)
}

type wireField struct {
	name     string
	kind     reflect.Type
	required bool
}

func checkKeyValue(d *json.Decoder, t reflect.Type, closed bool, cache map[reflect.Type]map[string]wireField, native, nonnull bool) error {
	token, err := d.Token()
	if err != nil {
		return errors.New("invalid_json: malformed field")
	}
	if token == nil && nonnull {
		return errors.New("invalid_schema: null required member")
	}
	for t != nil && t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	switch token {
	case json.Delim('{'):
		fields := wireFields(t, cache)
		var nativeRequired []string
		if native {
			nativeRequired = nativeRequiredFields[t]
		}
		seen := map[string]bool{}
		requestMode := ""
		for d.More() {
			token, err := d.Token()
			if err != nil {
				return errors.New("invalid_json: malformed field")
			}
			key := token.(string)
			f, known := fields[foldedKey(key)]
			if known && key != f.name {
				return errors.New("invalid_json: aliased contract field")
			}
			if !known && (closed || t == reflect.TypeFor[scanDescriptor]() || closedLoggingType(t)) && fields != nil {
				return errors.New("invalid_schema: unknown request field")
			}
			if !known && registrationClosedType(t) {
				return errors.New("invalid_schema: unknown member of a registered function")
			}
			if !known && t == reflect.TypeFor[savedSharedCounts]() {
				// The counts are a closed list: a rule 3 report never holds
				// the combined numbers of an earlier rule beside its own.
				return errors.New("invalid_schema: unknown member of a shared place's counts")
			}
			if t != nil && t.Kind() == reflect.Map {
				f.kind = t.Elem()
			}
			if known && (closed || t == reflect.TypeFor[judgmentUse]() || len(nativeRequired) > 0) {
				seen[f.name] = true
			}
			if t == reflect.TypeFor[Request]() && oneOf(key, "mode", "repository_id") {
				if err := readRequestKey(d, key, &requestMode); err != nil {
					return err
				}
				continue
			}
			required := known && closed && (f.kind.Kind() != reflect.Pointer || t == reflect.TypeFor[Request]())
			if native {
				required = required || slices.Contains(nativeRequired, key) || nativeNonNullIfPresent(t, key)
			}
			// The report projection uses gap for both Scan gaps and finding blockers.
			// Finding blockers have a distinct shape, with optional detail and span.
			childNative := native && !(t == reflect.TypeFor[scanFinding]() && key == "blocking_evidence")
			if err := checkKeyValue(d, f.kind, closed, cache, childNative, required); err != nil {
				return err
			}
		}
		if err := validateRequestKeys(requestMode, seen); err != nil {
			return err
		}
		for _, name := range nativeRequired {
			if !seen[name] {
				return errors.New("invalid_schema: missing native findings member")
			}
		}
		if native {
			for _, name := range registrationNullable[t] {
				if !seen[name] {
					return errors.New("invalid_schema: missing member of a registered function")
				}
			}
		}
		if closed || t == reflect.TypeFor[judgmentUse]() {
			for _, f := range fields {
				if f.required && !seen[f.name] {
					return errors.New("invalid_schema: missing request member")
				}
			}
		}
	case json.Delim('['):
		var item reflect.Type
		if t != nil && t.Kind() == reflect.Slice && t != reflect.TypeFor[json.RawMessage]() {
			item = t.Elem()
		}
		for d.More() {
			if err := checkKeyValue(d, item, closed, cache, native, native && item != nil); err != nil {
				return err
			}
		}
	default:
		return nil
	}
	_, err = d.Token()
	return err
}

func wireFields(t reflect.Type, cache map[reflect.Type]map[string]wireField) map[string]wireField {
	if t == nil || t.Kind() != reflect.Struct {
		return nil
	}
	if prior, ok := cache[t]; ok {
		return prior
	}
	out := map[string]wireField{}
	for i := range t.NumField() {
		f := t.Field(i)
		name, option, _ := strings.Cut(f.Tag.Get("json"), ",")
		if f.Anonymous && name == "" {
			for k, v := range wireFields(f.Type, cache) {
				out[k] = v
			}
		} else if name != "" && name != "-" {
			out[foldedKey(name)] = wireField{name, f.Type, option != "omitempty"}
		}
	}
	cache[t] = out
	return out
}

func referenceError(reason string) error { return fmt.Errorf("invalid_reference: %s", reason) }
