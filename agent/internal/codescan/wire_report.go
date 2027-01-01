package codescan

import (
	"encoding/json"
	"errors"
	"path"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
	"github.com/zazzcode/zazzles/internal/sensitivefields"
)

type reportIndex struct {
	entries       map[string]entry
	registrations map[string]registration
	dispatch      map[string]dispatch
	callables     map[string]callable
	invocations   map[string]invocation
	uses          map[string]scanUse
	findings      map[string]scanFinding
	byUse         map[string]scanFinding
	// cards is the saved card index of the report.
	cards cardIndex
}

func indexRecords[T any](records []T, key func(T) string) (map[string]T, error) {
	indexed := make(map[string]T, len(records))
	for _, record := range records {
		id := key(record)
		if !safeLabel(id, 512) {
			return nil, referenceError("invalid record ID")
		}
		if _, ok := indexed[id]; ok {
			return nil, referenceError("duplicate record ID")
		}
		indexed[id] = record
	}
	return indexed, nil
}

func index(r report) (i reportIndex, err error) {
	if i.entries, err = indexRecords(r.Entries, func(x entry) string { return x.ID }); err != nil {
		return
	}
	if i.registrations, err = indexRecords(r.Registrations, func(x registration) string { return x.ID }); err != nil {
		return
	}
	if i.dispatch, err = indexRecords(r.Dispatch, func(x dispatch) string { return x.ID }); err != nil {
		return
	}
	if i.callables, err = indexRecords(r.Callables, func(x callable) string { return x.ID }); err != nil {
		return
	}
	if i.invocations, err = indexRecords(r.Invocations, func(x invocation) string { return x.ID }); err != nil {
		return
	}
	if i.uses, err = indexRecords(r.Uses, func(x scanUse) string { return x.ID }); err != nil {
		return
	}
	if i.findings, err = indexRecords(r.Findings, func(x scanFinding) string { return x.ID }); err != nil {
		return
	}
	if i.byUse, err = indexRecords(r.Findings, func(x scanFinding) string { return x.UseID }); err != nil {
		return
	}
	if err := validateNativeCatalog(r, i); err != nil {
		return i, err
	}
	if len(i.uses) != len(i.byUse) {
		return i, referenceError("findings and uses must join once")
	}
	if err := validateNativeEvidence(r); err != nil {
		return i, err
	}
	if r.SensitiveFields.Validate() != nil {
		return i, errors.New("invalid_schema: invalid summary of the list of sensitive fields")
	}
	if err := validateSettingScopes(r, i); err != nil {
		return i, err
	}
	if err := validateFunctions(r); err != nil {
		return i, err
	}
	if err := validatePackageFolders(r.PackageFolders); err != nil {
		return i, err
	}
	matches := map[[2]string]int{}
	for _, m := range r.CheckMatches {
		k := [2]string{m.InvocationID, m.CheckID}
		if _, exists := matches[k]; exists || m.CheckID == "" || i.invocations[m.InvocationID].EntryID != m.EntryID || m.EntryID == "" || m.UseCount < 0 {
			return i, referenceError("invalid check match")
		}
		matches[k] = m.UseCount
		if m.Logging != nil && m.Logging.UseID != "" {
			matches[k]--
		}
	}
	tagged := map[[2]string]int{}
	for _, u := range r.Uses {
		f := i.byUse[u.ID]
		_, _, known := scanmeaning.FinalStatus(f.Status)
		if f.ID == "" || f.EntryID != u.EntryID || f.InvocationID != u.InvocationID || i.invocations[u.InvocationID].EntryID != u.EntryID || u.EntryID == "" ||
			!safeLabel(u.Kind, 128) || !known {
			return i, referenceError("final finding/use join is inconsistent")
		}
		if u.Kind == "outbound_http_candidate" || u.Outbound != nil {
			binding := i.dispatch[i.invocations[u.InvocationID].DispatchID]
			if problem := checkSavedObservation(u, i.callables[binding.CallableID].Definition); problem != "" {
				return i, referenceError(problem)
			}
		}
		if u.Check != nil {
			if strings.HasPrefix(u.Check.ID, loggingPrefix) {
				return i, referenceError("reserved logging check on generic use")
			}
			tagged[[2]string{u.InvocationID, u.Check.ID}]++
		}
		if sensitivefields.ValidateEntries(u.SensitiveFieldEntries) != nil {
			return i, errors.New("invalid_schema: invalid entries of the list of sensitive fields")
		}
		if f.AssessmentState != u.Assessment.Status {
			return i, referenceError("assessment state is inconsistent")
		}
		if err := validateNativeAssessment(u, i.uses); err != nil {
			return i, err
		}

		if !validSavedResult(u, f, i.entries[u.EntryID].Access) || i.entries[u.EntryID].Kind == "function" && !validFunctionResult(u, f, i.entries[u.EntryID].Function) ||
			formRoute(i.entries[u.EntryID]) && originChecked(u) && !validFunctionResult(u, f, nil) {
			return i, referenceError("presented finding status lacks saved support; if an earlier version wrote this report, scan the project again")
		}
		if a := u.Assessment; a.ProtectionAnswer != nil {
			// Optional; when saved, it is the answer that the function gives
			// for this assessment and the outcome of the use's own finding.
			if want, _ := scanmeaning.ProtectionAnswer(a.Status, a.Protection, scanmeaning.OutcomeOf(f.RecordType, f.Status)); *a.ProtectionAnswer != want {
				return i, errors.New("invalid_schema: a saved protection_answer differs from its assessment; scan the project again")
			}
		}
		if !validSavedStrategy(f.Strategy, u, f.Status) {
			return i, errors.New("invalid_schema: finding strategy does not fit its status, answers and kind; if another build wrote this report, scan the project again")
		}
	}
	for k, count := range matches {
		if tagged[k] != count {
			return i, referenceError("check match count is inconsistent")
		}
	}
	if err := validateFolds(r, i); err != nil {
		return i, err
	}
	if err := validateSharedCode(r.SharedCode, i); err != nil {
		return i, err
	}
	if err := validateRegistrations(r, i); err != nil {
		return i, err
	}
	cards, err := validateCardIndex(r, i)
	i.cards = cards
	return i, err
}

func oneOf(v string, options ...string) bool { return slices.Contains(options, v) }

// validAssessmentStatus accepts the words of a raw assessment
// (scanmeaning.AssessmentStatus). They are not the final statuses: an
// assessment never says confirmed_data_exposure.
func validAssessmentStatus(v string) bool { return scanmeaning.AssessmentStatus(v) }
func validSpan(s span) bool {
	return safePath(s.File) && s.StartLine >= 0 && s.EndLine >= s.StartLine && s.StartByte >= 0 && s.EndByte >= s.StartByte
}

func validateFolds(r report, i reportIndex) error {
	owner := map[string]string{}
	linkedPairs := map[[2]string]bool{}
	relatedPairs := map[[2]string]bool{}
	for _, u := range r.Uses {
		if u.Authorization == nil {
			continue
		}
		for _, v := range u.Authorization.ServerSideRequests {
			if u.Kind != "authorization_candidate" || i.uses[v].Kind != "ssrf_candidate" || !validClaimEndpoint(i.uses[v]) || !validClaimEndpoint(u) || relatedPairs[[2]string{u.ID, v}] {
				return referenceError("invalid related authorization use")
			}
			relatedPairs[[2]string{u.ID, v}] = true
			relatedPairs[[2]string{v, u.ID}] = true
		}
	}
	for _, f := range r.Findings {
		if f.GroupedInto != "" && len(f.GroupedUseIDs) > 0 {
			return referenceError("nested finding group")
		}
		var representativeProof foldProof
		representative := i.uses[f.UseID]
		for _, member := range f.GroupedUseIDs {
			m := i.byUse[member]
			if owner[member] != "" || m.ID == "" || m.ID == f.ID || m.GroupedInto != f.ID ||
				!eligibleFold(representative, i.uses[member], f.Status, m.Status, &representativeProof) {
				return referenceError("incompatible finding group")
			}
			owner[member] = f.ID
		}
		linked := map[string]bool{}
		for _, u := range f.LinkedUseIDs {
			if i.byUse[u].ID == "" || u == f.UseID || linked[u] {
				return referenceError("invalid linked finding")
			}
			linked[u] = true
			a, b := i.uses[f.UseID], i.uses[u]
			if !compatibleNativeClaims(a, b) {
				return referenceError("incompatible linked claim")
			}
			linkedPairs[[2]string{f.UseID, u}] = true
		}
		related := map[string]bool{}
		for _, id := range f.RelatedFindings {
			if i.findings[id].ID == "" || id == f.ID || related[id] || !relatedPairs[[2]string{f.UseID, i.findings[id].UseID}] {
				return referenceError("invalid related finding")
			}
			related[id] = true
		}
	}
	for pair := range linkedPairs {
		if !linkedPairs[[2]string{pair[1], pair[0]}] {
			return referenceError("linked claim is not reciprocal")
		}
	}
	for _, f := range r.Findings {
		if (owner[f.UseID] == "") != (f.GroupedInto == "") {
			return referenceError("finding group is not reciprocal")
		}
	}
	return nil
}

func compatibleClaimSpans(a, b scanUse) bool {
	x, y := a.Sink.Span, b.Sink.Span
	if x.File == "" {
		return false
	}
	if x.StartByte == y.StartByte && x.EndByte == y.EndByte {
		return true
	}
	if b.Kind == "template_injection_candidate" {
		a, b = b, a
		x, y = y, x
	}
	return a.Kind == "template_injection_candidate" && b.Kind == "xss_candidate" &&
		(x.StartByte <= y.StartByte && y.EndByte <= x.EndByte || y.StartByte <= x.StartByte && x.EndByte <= y.EndByte)
}

type foldProof struct {
	checked    bool
	configured bool
	outbound   string
}

func eligibleFold(a, b scanUse, as, bs string, representative *foldProof) bool {
	if a.Kind != b.Kind || as != bs || a.Sink.Span.File == "" || a.Sink.Span.File != b.Sink.Span.File ||
		a.Sink.Span.StartByte != b.Sink.Span.StartByte || a.Sink.Span.EndByte != b.Sink.Span.EndByte {
		return false
	}
	// Each member is visited at most once by the ownership check in
	// validateFolds. Only the representative's proof needs to be retained.
	switch a.Kind {
	case "outbound_http_candidate":
		if !representative.checked {
			representative.outbound = outboundKey(a)
			representative.checked = true
		}
		return representative.outbound != "" && representative.outbound == outboundKey(b)
	case "log_sink_candidate":
		if !representative.checked {
			representative.configured = configuredLog(a)
			representative.checked = true
		}
		return representative.configured == configuredLog(b)
	default:
		return true
	}
}

func configuredLog(u scanUse) bool {
	if u.Kind != "log_sink_candidate" {
		return false
	}
	for _, dep := range u.Dependencies {
		if dep.Source.Kind == "configuration_source" {
			return true
		}
	}
	return false
}

func outboundKey(u scanUse) string {
	o := u.Outbound
	if o == nil || !oneOf(o.Origin, "configuration", "external_data", "constant", "environment", "mixed") || len(o.Paths) > 0 {
		return ""
	}
	contract := o.Contract

	var paths []outboundPath
	var binding, controls []evidence
	var gaps []gap
	operand := u.Sink
	if p := o.Provenance; p != nil {
		operand = p.Operand
		paths, binding, gaps = p.Origins, slices.Clone(p.Binding), p.Gaps
	} else if u.APIModel != nil && o.Origin == "external_data" {
		contract = u.APIModel.ID + "/" + u.APIModel.Library
		for _, d := range u.Dependencies {
			paths = append(paths, outboundPath{o.Origin, d.Source, d.StorageKey, d.Transfers})
		}
		for _, g := range u.Gaps {
			if !oneOf(g.Kind, "async_response_unresolved", "external_response_unresolved") {
				gaps = append(gaps, g)
			}
		}
	}
	for _, e := range u.Context {
		if e.Kind == "sink_binding" {
			binding = append(binding, e)
		} else if o.Provenance == nil && oneOf(e.Kind, "branch_precondition", "branch_false_precondition", "branch_true_precondition", "guard_test", "enclosing_guard", "destination_operand") {
			controls = append(controls, e)
		}
	}
	if len(binding) == 0 || len(paths) == 0 || operand.Span.File == "" || contract == "" {
		return ""
	}
	var keys []string
	for _, p := range paths {
		if p.Source.Span.File == "" || !oneOf(p.Origin, "configuration", "external_data", "constant", "environment", "mixed", "request", "unestablished") {
			return ""
		}
		if p.Origin != "external_data" {
			p.Transfers = slices.DeleteFunc(slices.Clone(p.Transfers), func(e evidence) bool {
				return oneOf(e.Kind, "assignment", "parameter_binding", "argument_to_parameter", "value_reference", "constant_binding", "configuration_alias", "return_value", "helper_return")
			})
		}
		raw, _ := json.Marshal(p)
		keys = append(keys, string(raw))
	}
	for _, g := range gaps {
		if oneOf(g.Kind, "destination_origin_unestablished", "destination_transform_unresolved") {
			return ""
		}
	}
	blockers := append(slices.Clone(gaps), u.Assessment.Blocking...)
	signatures := func(records []evidence) []string {
		var out []string
		for _, e := range records {
			raw, _ := json.Marshal(e)
			out = append(out, string(raw))
		}
		return canonicalSet(out)
	}
	var bs []string
	for _, g := range blockers {
		raw, _ := json.Marshal(g)
		bs = append(bs, string(raw))
	}
	raw, _ := json.Marshal([]any{o.Origin, o.Operation, contract, o.Transport, o.Slot, u.Sink, operand, signatures(binding), signatures(controls), canonicalSet(keys), canonicalSet(bs)})
	return digest(raw)
}

type outboundPath struct {
	Origin     string     `json:"origin"`
	Source     evidence   `json:"source"`
	StorageKey string     `json:"storage_key"`
	Transfers  []evidence `json:"transfers"`
}

func requireNonempty(v string, limit int) error {
	if !safeLabel(v, limit) || strings.TrimSpace(v) != v {
		return errors.New("invalid_schema: invalid identifier")
	}
	return nil
}

func validProducerLabel(s string) bool {
	if len(s) == 0 || len(s) > 128 {
		return false
	}
	for i, c := range []byte(s) {
		if c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' {
			continue
		}
		if i == 0 || !strings.ContainsRune("._+-", rune(c)) {
			return false
		}
	}
	return true
}

// formRoute is a route that is known only by the form of its registration. Its records get
// the question about who can set the values, as those of a function do, and are checked the
// same way once that question was asked (analysis.FormRoute).
func formRoute(e entry) bool {
	return e.Kind == "http" && e.HTTP != nil && e.HTTP.Framework == "unknown" && slices.ContainsFunc(e.Gaps, func(g gap) bool { return g.Kind == "framework_unknown" })
}

// originChecked reports a record of such a route that has an answer about who can set its
// values, or the reason that such an answer closed it. A record that is closed without an
// answer is refused; one that was never asked stays as it was saved. The scanner's reader
// has the same condition (analysis.OriginChecked).
func originChecked(u scanUse) bool {
	return slices.ContainsFunc(u.Assessment.Resolutions, func(r savedResolution) bool { return r.Question == "resolve_function_origin" }) ||
		strings.HasPrefix(u.Assessment.Reason, "Not reachable from outside")
}

func validatePackageFolders(folders []string) error {
	for i, folder := range folders {
		if !(folder == "." || safePath(folder) && path.Clean(folder) == folder) {
			return errors.New("invalid_schema: package_folders must contain clean relative paths or \".\"")
		}
		if i > 0 && folders[i-1] >= folder {
			return errors.New("invalid_schema: package_folders must be unique and sorted")
		}
	}
	return nil
}
