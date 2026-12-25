package codescan

import (
	"encoding/json"
	"reflect"

	"github.com/zazzcode/zazzles/internal/scanreceipt"
)

type savedTransport struct {
	Kind     string     `json:"kind"`
	EntryID  string     `json:"entry_id"`
	Evidence []evidence `json:"evidence"`
}

type savedInvocationControl struct {
	DispatchID   string   `json:"dispatch_binding_id"`
	InvocationID string   `json:"invocation_context_id"`
	Evidence     evidence `json:"evidence"`
}

func validateNativeCatalog(r report, i reportIndex) error {
	ids := map[string]bool{}
	put := func(id string) bool {
		if ids[id] {
			return false
		}
		ids[id] = true
		return true
	}
	java := make(scanreceipt.JavaCatalog)
	for _, e := range r.Entries {
		if !java.Entry(e.ID, javaSite(e.Location), e.Kind == "http" && e.HTTP != nil && e.HTTP.Framework == "java-annotation" && (e.HTTP.Method == "GET" || e.HTTP.Method == "POST") && e.HTTP.Path != "") {
			return referenceError("invalid Java HTTP provenance")
		}

		if !put(e.ID) || e.Kind == "" || e.InstanceID == "" || !nativeSource(e.Location) ||
			!nativeEntryKind(e) {
			return referenceError("invalid entry source or metadata")
		}
		for _, t := range e.Transports {
			if t.Kind == "" || len(t.Evidence) == 0 || t.EntryID != "" &&
				(t.EntryID == e.ID || i.entries[t.EntryID].Kind != t.Kind) || !nativeSources(t.Evidence) {
				return referenceError("invalid entry transport")
			}
		}
	}
	for _, x := range r.Registrations {
		if !java.Registration(x.EntryID, javaSite(x.Origin), x.Framework) {
			return referenceError("invalid Java HTTP provenance")
		}

		if !put(x.ID) || i.entries[x.EntryID].ID == "" || !nativeSource(x.Origin) || !nativeSources(x.DerivedFrom) {
			return referenceError("invalid registration origin")
		}
	}
	for _, x := range r.Callables {
		if !put(x.ID) || x.Language == "" || !nativeSource(x.Definition) {
			return referenceError("invalid callable definition")
		}
	}
	for _, b := range r.Dispatch {
		target := i.callables[b.CallableID]
		if !java.Dispatch(b.EntryID, b.Mechanism, b.Resolution, target.Language, javaSite(target.Definition)) {
			return referenceError("invalid Java HTTP provenance")
		}

		if !put(b.ID) || i.entries[b.EntryID].ID == "" || i.registrations[b.RegistrationID].EntryID != b.EntryID ||
			b.Mechanism == "" || b.Stage != nil && *b.Stage < 0 || !nativeSources(b.Conditions) ||
			b.CallableID != "" && target.ID == "" {
			return referenceError("invalid dispatch ownership or provenance")
		}
		switch b.Resolution {
		case "resolved":
			if b.CallableID != "" {
				continue
			}
		case "partial":
			if b.CallableID != "" && len(b.Gaps) > 0 {
				continue
			}
		case "unresolved":
			if b.CallableID == "" && len(b.Gaps) > 0 {
				continue
			}
		}
		return referenceError("dispatch resolution contradicts its callable or gaps")
	}
	for _, v := range r.Invocations {
		if !java.Invocation(v.EntryID) {
			return referenceError("invalid Java HTTP provenance")
		}
		if java[v.EntryID] != nil {
			if v.Receiver != nil || len(v.Closures) > 0 || len(v.Inputs) > 16 {
				return referenceError("invalid Java handler bindings")
			}
			for _, in := range v.Inputs {
				if len(in.Origin.Evidence) != 1 || in.Constant != nil || !java.Input(v.EntryID, in.Parameter, in.Role, in.Origin.Kind, in.Projection, javaSite(in.Origin.Evidence[0])) {
					return referenceError("invalid Java HTTP provenance")
				}
			}
		}
		b := i.dispatch[v.DispatchID]
		if !put(v.ID) || i.entries[v.EntryID].ID == "" || b.ID == "" || b.EntryID != v.EntryID ||
			b.CallableID == "" && (len(v.Inputs) > 0 || len(v.Closures) > 0 || v.Receiver != nil) {
			return referenceError("invalid invocation ownership or parameter binding")
		}
		for _, c := range v.Controls {
			if c.DispatchID != v.DispatchID || c.InvocationID != v.ID || !nativeSource(c.Evidence) {
				return referenceError("invalid invocation control ownership")
			}
		}
		for _, inputs := range [][]coverageInput{v.Inputs, v.Closures} {
			for _, input := range inputs {
				if !validNativeInputBinding(input, i) {
					return referenceError("invalid invocation input binding")
				}
			}
		}
		if v.Receiver != nil && !validNativeInputBinding(*v.Receiver, i) {
			return referenceError("invalid invocation receiver binding")
		}
	}
	if !java.Complete() {
		return referenceError("invalid Java HTTP provenance")
	}
	return nil
}

func nativeEntryKind(e entry) bool {
	flags := map[string]bool{"http": e.HTTP != nil, "browser": e.Browser != nil, "graphql": e.GraphQL != nil, "grpc": e.GRPC != nil, "function": e.Function != nil}
	has := 0
	for _, v := range flags {
		if v {
			has++
		}
	}
	if f := e.Function; f != nil && (f.Name == "" || f.CallsLeftOut < 0 || len(f.HandedOver) > maxFunctionLines || len(f.ProjectCalls) > maxFunctionLines ||
		len(f.Mentions) > maxFunctionLines || !nativeSources(f.HandedOver) || !nativeSources(f.ProjectCalls) || !nativeSources(f.Mentions)) {
		return false
	}
	if h := e.HTTP; h != nil && h.PrefixUnread != nil && (h.PrefixUnread.Kind != routerHandover || !nativeSource(*h.PrefixUnread)) {
		return false
	}
	if flag, known := flags[e.Kind]; known {
		return flag && has == 1 && len(e.UnknownMetadata) == 0
	}
	return has == 0
}

// routerHandover is the kind of the evidence of http.prefix_unread, and prefixUnreadText
// what a reader shows for it (the scanner's analysis.RouterHandoverEvidence and
// analysis.PrefixUnreadText).
const (
	routerHandover   = "router_handover"
	prefixUnreadText = "The path can lack a prefix: the router is handed to code that was not read."
)

func nativeSource(e evidence) bool {
	return e.Span.File != "" && validSpan(e.Span) && e.Span.StartLine > 0 && isHex(e.SHA256, 64)
}

func nativeSources(items []evidence) bool {
	for _, e := range items {
		if !nativeSource(e) {
			return false
		}
	}
	return true
}

func validNativeInputBinding(in coverageInput, i reportIndex) bool {
	origin := in.Origin
	return in.Role != "" && in.Parameter != "" && (in.Constant == nil || origin.Kind == "constant") &&
		(origin.Kind == "unknown" || oneOf(origin.Kind, "external", "derived", "constant") && len(origin.Evidence) > 0) &&
		(origin.RelatedEntryID == "" || i.entries[origin.RelatedEntryID].ID != "") && nativeSources(origin.Evidence)
}

type evidenceLedger struct {
	inventory map[string]span
	hashes    map[string]string
}

func validateNativeEvidence(r report) error {
	idx := evidenceLedger{inventory: make(map[string]span, len(r.Files)), hashes: make(map[string]string, len(r.Files))}
	for _, f := range r.Files {
		if f.Span.File == "" || !isHex(f.SHA256, 64) || idx.inventory[f.Span.File].File != "" {
			return referenceError("invalid or duplicate saved file inventory")
		}
		idx.inventory[f.Span.File] = f.Span
		idx.hashes[f.Span.File] = f.SHA256
	}
	for _, u := range r.Uses {
		if u.Sink.Span.File == "" {
			return referenceError("saved operation lacks sink coordinates")
		}
		if err := validateNativeUseIndices(u); err != nil {
			return err
		}
	}
	if !idx.walk(reflect.ValueOf(r)) {
		return referenceError("saved source evidence disagrees with file inventory")
	}
	return nil
}

func (l evidenceLedger) walk(v reflect.Value) bool {
	if v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return true
		}
		v = v.Elem()
	}
	switch v.Type() {
	case reflect.TypeFor[evidence]():
		return l.checkEvidence(v.Interface().(evidence))
	case reflect.TypeFor[span]():
		return l.checkSpan(v.Interface().(span))
	case reflect.TypeFor[gap]():
		g := v.Interface().(gap)
		s := g.At
		if s.File != "" && s.StartLine == 1 && s.EndLine == 0 && s.StartByte == 0 && s.EndByte == 0 &&
			oneOf(g.Kind, "symfony_config_unread", "config_file_unread", "work_limit") {
			s.StartLine = 0
		}
		return l.checkSpan(s)
	}
	switch v.Kind() {
	case reflect.Struct:
		for n := 0; n < v.NumField(); n++ {
			if !l.walk(v.Field(n)) {
				return false
			}
		}
	case reflect.Slice, reflect.Array:
		switch v.Type().Elem().Kind() {
		case reflect.Struct, reflect.Pointer, reflect.Slice:
			for n := 0; n < v.Len(); n++ {
				if !l.walk(v.Index(n)) {
					return false
				}
			}
		}
	case reflect.Map:
		if v.Type().Elem().Kind() != reflect.Slice {
			return true
		}
		it := v.MapRange()
		for it.Next() {
			if !l.walk(it.Value()) {
				return false
			}
		}
	}
	return true
}

func (l evidenceLedger) checkSpan(s span) bool {
	if s == (span{}) {
		return true
	}
	if !validSpan(s) || s.StartLine == 0 && (s.EndLine != 0 || s.EndByte != 0) {
		return false
	}
	f := l.inventory[s.File]
	return (f.EndByte == 0 || s.EndByte <= f.EndByte) && (f.EndLine == 0 || s.EndLine <= f.EndLine)
}

func (l evidenceLedger) checkEvidence(e evidence) bool {
	if !l.checkSpan(e.Span) {
		return false
	}
	if e.SHA256 == "" {
		return true
	}
	if !isHex(e.SHA256, 64) || e.Span.File == "" {
		return false
	}
	if hash := l.hashes[e.Span.File]; hash != "" && hash != e.SHA256 {
		return false
	}
	l.hashes[e.Span.File] = e.SHA256
	return true
}

func compatibleNativeClaims(a, b scanUse) bool {
	if !validClaimEndpoint(a) || !validClaimEndpoint(b) || a.InvocationID != b.InvocationID ||
		a.Sink.Span.File != b.Sink.Span.File || nativeClaimFamily(a) == nativeClaimFamily(b) {
		return false
	}
	if a.Redirect != nil && a.Redirect.RelatedUse != "" && b.Kind == "xss_candidate" && a.Redirect.RelatedUse != b.ID ||
		b.Redirect != nil && b.Redirect.RelatedUse != "" && a.Kind == "xss_candidate" && b.Redirect.RelatedUse != a.ID {
		return false
	}
	return compatibleClaimSpans(a, b)
}

func nativeClaimFamily(u scanUse) string {
	switch u.Kind {
	case "ssrf_candidate", "outbound_http_candidate":
		return "outbound"
	case "xss_candidate", "xss_data_candidate":
		return u.Kind
	case "code_execution_candidate":
		return "code"
	case "template_injection_candidate":
		return "template"
	case "open_redirect_candidate":
		return "redirect"
	}
	return u.Kind
}

func validClaimEndpoint(u scanUse) bool {
	present := map[string]bool{
		"command_execution_candidate": u.Command != nil, "path_traversal_candidate": u.Path != nil,
		"prototype_write_candidate": u.Pollution != nil, "code_execution_candidate": u.Code != nil,
		"open_redirect_candidate": u.Redirect != nil, "deserialization_candidate": u.Deserialization != nil,
		"file_upload_candidate": u.Upload != nil, "outbound_http_candidate": u.Outbound != nil,
		"info_exposure_candidate": u.Exposure != nil, "mass_assignment_candidate": u.MassAssignment != nil,
		"authorization_candidate": u.Authorization != nil, "account_enumeration_candidate": u.Enumeration != nil,
		"recovery_delivery_candidate": u.Recovery != nil, "password_hash_candidate": u.PasswordHash != nil,
		"configuration_candidate": u.Configuration != nil, "xss_candidate": u.XSS != nil,
	}
	count := 0
	for _, v := range present {
		if v {
			count++
		}
	}
	if u.Completeness != nil && u.Completeness.ClaimKind != "" && u.Completeness.ClaimKind != expectedClaim(u.Kind) {
		return false
	}
	switch u.Kind {
	case "sql_query_candidate", "nosql_query_candidate", "input_validation_candidate", "log_sink_candidate", "account_creation_candidate":
		return count == 0
	case "template_injection_candidate":
		return count == 1 && u.Code != nil
	case "ssrf_candidate":
		return count == 1 && u.Outbound != nil
	case "xss_data_candidate":
		return count == 1 && u.XSS != nil
	}
	return count == 1 && present[u.Kind]
}

type savedSecurityField struct {
	Evidence []evidence `json:"evidence"`
}
type savedResponse struct {
	Evidence evidence `json:"evidence"`
}
type savedEnumeration struct {
	Lookup struct {
		Evidence evidence `json:"evidence"`
		Branch   evidence `json:"branch"`
	} `json:"lookup"`
	Found          []savedResponse      `json:"found"`
	NotFound       []savedResponse      `json:"not_found"`
	SecurityFields []savedSecurityField `json:"security_fields"`
}
type savedPasswordHash struct {
	BasisEvidence  []evidence           `json:"basis_evidence"`
	SecurityFields []savedSecurityField `json:"security_fields"`
}
type savedRecovery struct {
	SecretSource    evidence             `json:"secret_source"`
	SecretBits      json.RawMessage      `json:"secret_bits"`
	StoredAt        *evidence            `json:"stored_at"`
	Recipient       evidence             `json:"recipient"`
	RecipientOrigin string               `json:"recipient_origin"`
	ShapeUses       []evidence           `json:"shape_uses"`
	Content         evidence             `json:"content"`
	SecurityFields  []savedSecurityField `json:"security_fields"`
}
type savedMassAssignment struct {
	KeyGuards      []evidence           `json:"key_guards"`
	SecurityFields []savedSecurityField `json:"security_fields"`
}

func javaSite(e evidence) scanreceipt.Site {
	return scanreceipt.Site{Kind: e.Kind, File: e.Span.File, Digest: e.SHA256, Start: e.Span.StartByte, End: e.Span.EndByte}
}
