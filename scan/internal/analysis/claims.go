package analysis

import (
	"cmp"
	"crypto/sha256"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
)

const ClaimDescriptorVersion = "claim/v1"

// RunClaim projects one saved finding and preserves its use and coverage
// associations. References remain scoped to the same report.
type RunClaim struct {
	FindingID         string          `json:"finding_id"`
	UseID             string          `json:"use_id"`
	Kind              string          `json:"kind"`
	CoverageRowIDs    []string        `json:"coverage_row_ids"`
	Descriptor        ClaimDescriptor `json:"descriptor"`
	Blockers          []ClaimGapRef   `json:"blockers"`
	ResolvedGaps      []ClaimGapRef   `json:"resolved_gaps"`
	CoverageGaps      []ClaimGapRef   `json:"coverage_gaps"`
	UnclassifiedGaps  []ClaimGapRef   `json:"unclassified_gaps"`
	ResolutionIndices []int           `json:"resolution_indices"`
	OmissionIndices   []int           `json:"omission_indices"`
	LinkedFindingIDs  []string        `json:"linked_finding_ids"`
}

// ClaimDescriptor holds the facts needed to compare candidate occurrences.
// It neither assigns a permanent identity nor resolves an ambiguous match.
type ClaimDescriptor struct {
	Version         string         `json:"version"`
	Entry           ClaimEntry     `json:"entry"`
	Caller          ClaimCaller    `json:"caller"`
	ClaimKind       *string        `json:"claim_kind"`
	CheckID         *string        `json:"check_id"`
	ComponentPack   *ComponentRef  `json:"component_pack"`
	Components      []ComponentRef `json:"components"`
	ComponentSHA256 *string        `json:"component_sha256"`
	Operation       ClaimOperation `json:"operation"`
	Operands        []ClaimOperand `json:"operands"`
	Unknowns        []string       `json:"unknowns"`
}

// ClaimEntry records only the typed ingress coordinates relevant to its kind.
type ClaimEntry struct {
	ID             string  `json:"id"`
	Kind           *string `json:"kind"`
	InstanceSHA256 *string `json:"instance_sha256"`
	SourcePath     *string `json:"source_path"`
	Framework      *string `json:"framework"`
	Surface        *string `json:"surface"`
	Package        *string `json:"package"`
	Method         *string `json:"method"`
	Path           *string `json:"path"`
	Operation      *string `json:"operation"`
	Type           *string `json:"type"`
	Field          *string `json:"field"`
	Service        *string `json:"service"`
	Category       *string `json:"category"`
	Target         *string `json:"target"`
	TargetSHA256   *string `json:"target_sha256"`
	Event          *string `json:"event"`
}

// ClaimCaller ties logical facts to the exact saved dispatch and registration.
type ClaimCaller struct {
	InvocationContextID string  `json:"invocation_context_id"`
	DispatchBindingID   *string `json:"dispatch_binding_id"`
	RegistrationID      *string `json:"registration_id"`
	Registration        *Span   `json:"registration"`
	CallableID          *string `json:"callable_id"`
	CallableName        *string `json:"callable_name"`
	CallableDefinition  *Span   `json:"callable_definition"`
	Mechanism           *string `json:"mechanism"`
	Resolution          *string `json:"resolution"`
}

// ClaimOperation records the observed sink without source text.
type ClaimOperation struct {
	Kind       *string `json:"kind"`
	APIModelID *string `json:"api_model_id"`
	Name       *string `json:"name"`
	ContractID *string `json:"contract_id"`
	Context    *string `json:"context"`
	Location   *Span   `json:"location"`
	SHA256     *string `json:"sha256"`
}

// ClaimOperand keeps dependency order and all explicitly recorded operand roles.
type ClaimOperand struct {
	DependencyIndex int      `json:"dependency_index"`
	Roles           []string `json:"roles"`
}

// ClaimGapRef addresses one item of an existing ledger in the owning use or finding.
type ClaimGapRef struct {
	Ledger string `json:"ledger"`
	Index  int    `json:"index"`
}

type claimIndex struct {
	uses          map[string]CandidateUse
	findingByUse  map[string]string
	coverageByUse map[string][]string
	entries       map[string]EntryPoint
	invocations   map[string]InvocationContext
	dispatch      map[string]DispatchBinding
	registrations map[string]EntryRegistration
	callables     map[string]Callable
}

// DescribeClaims derives the same projection from a fresh final report or an
// independently decoded report. It joins persisted IDs even when rows are
// reordered and does not rely on the runtime-only CandidateUse pointers.
func DescribeClaims(r *AnalysisReport, rows []CoverageRow) []RunClaim {
	idx := claimIndex{
		uses: map[string]CandidateUse{}, findingByUse: map[string]string{}, coverageByUse: map[string][]string{},
		entries: map[string]EntryPoint{}, invocations: map[string]InvocationContext{}, dispatch: map[string]DispatchBinding{},
		registrations: map[string]EntryRegistration{}, callables: map[string]Callable{},
	}
	for _, u := range r.Uses {
		idx.uses[u.ID] = u
	}
	for _, f := range r.Findings {
		idx.findingByUse[f.UseID] = f.ID
	}
	for _, row := range rows {
		for _, useID := range row.UseIDs {
			idx.coverageByUse[useID] = append(idx.coverageByUse[useID], row.ID)
		}
	}
	for _, e := range r.Entries {
		idx.entries[e.ID] = e
	}
	for _, v := range r.InvocationContexts {
		idx.invocations[v.ID] = v
	}
	for _, b := range r.DispatchBindings {
		idx.dispatch[b.ID] = b
	}
	for _, v := range r.Registrations {
		idx.registrations[v.ID] = v
	}
	for _, v := range r.Callables {
		idx.callables[v.ID] = v
	}
	claims := make([]RunClaim, 0, len(r.Findings))
	for _, f := range r.Findings {
		u := idx.uses[f.UseID]
		claim := RunClaim{
			FindingID: f.ID, UseID: f.UseID, Kind: u.Kind, Descriptor: idx.describe(u),
			CoverageRowIDs: sortedClaimSet(idx.coverageByUse[f.UseID]),
		}
		linked := make([]string, 0, len(f.LinkedUseIDs))
		for _, id := range f.LinkedUseIDs {
			if findingID, ok := idx.findingByUse[id]; ok {
				linked = append(linked, findingID)
			}
		}
		claim.LinkedFindingIDs = sortedClaimSet(linked)
		claim.recordGaps(u, f)
		claims = append(claims, claim)
	}
	slices.SortFunc(claims, func(a, b RunClaim) int { return cmp.Compare(a.FindingID, b.FindingID) })
	return claims
}

// ValidateRunClaims compares the exact recorded descriptors and reciprocal row
// and claim references with the projection of independently checked saved data.
func ValidateRunClaims(r *AnalysisReport, rows []CoverageRow, claims []RunClaim) error {
	for i, u := range r.Uses {
		if invalid := claimDischarges(u, nil); invalid >= 0 {
			return fmt.Errorf("claims: uses[%d].assessment.resolutions[%d]: discharge lacks consistent evidence from its use", i, invalid)
		}
	}
	want := DescribeClaims(r, rows)
	if claims == nil || len(claims) != len(want) {
		return errors.New("claims: expected one descriptor per saved finding")
	}
	for i, claim := range claims {
		if len(claim.CoverageRowIDs) == 0 || !reflect.DeepEqual(claim, want[i]) {
			return fmt.Errorf("claims[%d]: descriptor or references disagree with saved evidence", i)
		}
	}
	return nil
}

func (idx claimIndex) describe(u CandidateUse) ClaimDescriptor {
	entry := claimEntry(idx.entries[u.EntryID], u.EntryID)
	invocation := idx.invocations[u.InvocationContextID]
	binding := idx.dispatch[invocation.DispatchBindingID]
	registration := idx.registrations[binding.RegistrationID]
	callable := idx.callables[binding.CallableID]
	call := ClaimCaller{
		InvocationContextID: u.InvocationContextID, DispatchBindingID: claimRef(binding.ID),
		RegistrationID: claimRef(registration.ID), Registration: claimLocation(registration.Origin.Span),
		CallableID: claimRef(callable.ID), CallableName: claimLabel(callable.Name),
		CallableDefinition: claimLocation(callable.Definition.Span), Mechanism: claimLabel(binding.Mechanism),
		Resolution: claimLabel(binding.Resolution),
	}
	d := ClaimDescriptor{
		Version: ClaimDescriptorVersion, Entry: entry, Caller: call, Operation: claimOperation(u),
		Components: []ComponentRef{}, Operands: claimOperands(u), Unknowns: []string{},
	}
	if u.Check != nil {
		d.CheckID = claimLabel(u.Check.ID)
	}
	if u.Completeness != nil {
		d.ClaimKind = claimLabel(u.Completeness.ClaimKind)
	}
	if u.Components != nil {
		pack := u.Components.Pack
		if validClaimComponent(pack) {
			d.ComponentPack = &pack
		}
		for _, c := range u.Components.Components {
			if validClaimComponent(c) {
				d.Components = append(d.Components, c)
			}
		}
		slices.SortFunc(d.Components, compareClaimComponents)
		d.Components = slices.Compact(d.Components)
		if validSavedDigest(u.Components.Digest) {
			d.ComponentSHA256 = claimRef(u.Components.Digest)
		}
	}
	for _, item := range []struct {
		missing bool
		reason  string
	}{
		{!completeClaimEntry(entry), "entry_identity_unrecorded"},
		{call.DispatchBindingID == nil || call.RegistrationID == nil || call.Registration == nil ||
			call.CallableID == nil || call.CallableDefinition == nil || inputString(call.Resolution) != "resolved", "caller_unrecorded"},
		{d.ClaimKind == nil, "claim_kind_unrecorded"},
		{u.Check != nil && d.CheckID == nil, "check_identity_unrecorded"},
		{d.ComponentPack == nil || d.ComponentSHA256 == nil ||
			(u.Components != nil && len(d.Components) != len(u.Components.Components)), "component_unrecorded"},
		{d.Operation.Kind == nil || d.Operation.Location == nil || d.Operation.SHA256 == nil ||
			(d.Operation.Name == nil && d.Operation.ContractID == nil && d.Operation.APIModelID == nil), "operation_unrecorded"},
		{len(d.Operands) == 0 || slices.ContainsFunc(d.Operands, func(o ClaimOperand) bool { return len(o.Roles) == 0 }), "operand_unrecorded"},
	} {
		if item.missing {
			d.Unknowns = append(d.Unknowns, item.reason)
		}
	}
	slices.Sort(d.Unknowns)
	return d
}

func claimEntry(e EntryPoint, id string) ClaimEntry {
	v := ClaimEntry{ID: id, Kind: claimLabel(e.Kind), InstanceSHA256: claimCoordinate("instance", e.InstanceID)}
	switch e.Kind {
	case "http":
		if e.HTTP != nil {
			v.Method = claimLabel(strings.ToUpper(e.HTTP.Method))
			v.Framework, v.Surface = claimLabel(e.HTTP.Framework), claimLabel(e.HTTP.Surface)
			if SafeInputPath(e.HTTP.SourcePath) {
				v.SourcePath = claimRef(e.HTTP.SourcePath)
			}
			if SafeInputRoute(e.HTTP.Path) {
				v.Path = claimRef(e.HTTP.Path)
			}
		}
	case "graphql":
		if e.GraphQL != nil {
			v.Operation = claimLabel(e.GraphQL.Operation)
			v.Type, v.Field = claimLabel(e.GraphQL.Type), claimLabel(e.GraphQL.Field)
		}
	case "grpc":
		if e.GRPC != nil {
			v.Service, v.Method = claimLabel(e.GRPC.Service), claimLabel(e.GRPC.Method)
			v.Package = claimLabel(e.GRPC.Package)
		}
	case "browser":
		if e.Browser != nil {
			v.Category, v.Target, v.Event = claimLabel(e.Browser.Category), claimLabel(e.Browser.Target), claimLabel(e.Browser.Event)
			v.Framework = claimLabel(e.Browser.Framework)
			v.TargetSHA256 = claimCoordinate("browser_target", e.Browser.Target)
			if SafeInputPath(e.Location.Span.File) {
				v.SourcePath = claimRef(e.Location.Span.File)
			}
		}
	}
	return v
}

func completeClaimEntry(e ClaimEntry) bool {
	if e.InstanceSHA256 == nil {
		return false
	}
	switch inputString(e.Kind) {
	case "http":
		return (e.Method != nil && e.Path != nil) ||
			(inputString(e.Framework) == "php" && e.Method == nil && e.SourcePath != nil && e.Path != nil)
	case "graphql":
		return e.Operation != nil && e.Type != nil && e.Field != nil
	case "grpc":
		return e.Service != nil && e.Method != nil
	case "browser":
		switch inputString(e.Category) {
		case "event":
			return e.TargetSHA256 != nil && e.Event != nil
		case "script", "component":
			return e.SourcePath != nil
		default:
			return false
		}
	default:
		return false
	}
}

func claimOperation(u CandidateUse) ClaimOperation {
	v := ClaimOperation{Kind: claimLabel(u.Sink.Kind), Location: claimLocation(u.Sink.Span)}
	if validSavedDigest(u.Sink.SHA256) {
		v.SHA256 = claimRef(u.Sink.SHA256)
	}
	if u.APIModel != nil {
		v.APIModelID = claimLabel(u.APIModel.ID)
	}
	var name, contract string
	switch {
	case u.Command != nil:
		name, contract = u.Command.Operation, u.Command.ContractID
	case u.Path != nil:
		name, contract = u.Path.Operation, u.Path.ContractID
	case u.Code != nil:
		name, contract = u.Code.Operation, u.Code.ContractID
	case u.Redirect != nil:
		name, contract = u.Redirect.Operation, u.Redirect.ContractID
	case u.Outbound != nil:
		name, contract = u.Outbound.Operation, u.Outbound.ContractID
	case u.Pollution != nil:
		name, contract = u.Pollution.Operation, u.Pollution.ContractID
	case u.Upload != nil:
		name, contract = u.Upload.Operation, u.Upload.ContractID
	case u.Deserialization != nil:
		name, contract = u.Deserialization.Operation, u.Deserialization.ContractID
	case u.XSS != nil:
		name = u.XSS.Type
		v.Context = claimLabel(u.XSS.OutputContext)
	case u.InputFacts != nil:
		name = u.InputFacts.Acquisition
	case u.Configuration != nil:
		name = u.Configuration.Check
	}
	v.Name = claimLabel(name)
	v.ContractID = claimLabel(contract)
	return v
}

func claimOperands(u CandidateUse) []ClaimOperand {
	base := baseClaimRoles(u)
	slots := operandSlotRoles(u)
	operands := make([]ClaimOperand, len(u.Dependencies))
	for i := range operands {
		roles := base[i]
		for _, slot := range slots[i] {
			if SafeInputLabel(slot, 128) {
				roles = append(roles, slot)
			}
		}
		operands[i] = ClaimOperand{DependencyIndex: i, Roles: sortedClaimSet(roles)}
	}
	return operands
}

// baseClaimRoles is the role derivation that predates saved operand
// positions: per dependency, the sorted labels its family facts record.
func baseClaimRoles(u CandidateUse) [][]string {
	roles := make([][]string, len(u.Dependencies))
	add := func(index int, value string) {
		if index >= 0 && index < len(roles) && SafeInputLabel(value, 128) {
			roles[index] = append(roles[index], value)
		}
	}
	for i, d := range u.Dependencies {
		add(i, d.SinkSlot)
	}
	addPaths := func(paths []CommandPath) {
		for _, path := range paths {
			add(path.Dependency, path.Operand)
		}
	}
	if u.Command != nil {
		addPaths(u.Command.Paths)
	}
	if u.Path != nil {
		for _, path := range u.Path.Paths {
			add(path.Dependency, path.Operand)
		}
	}
	if u.Outbound != nil {
		addPaths(u.Outbound.Paths)
	}
	if u.Pollution != nil {
		addPaths(u.Pollution.Paths)
	}
	if u.XSS != nil {
		for _, path := range u.XSS.Paths {
			add(path.Dependency, path.OutputContext)
		}
	}
	addPaths(u.CodePaths())
	for i := range roles {
		roles[i] = sortedClaimSet(roles[i])
	}
	return roles
}

func (c *RunClaim) recordGaps(u CandidateUse, f Finding) {
	c.Blockers, c.ResolvedGaps, c.CoverageGaps, c.UnclassifiedGaps =
		[]ClaimGapRef{}, []ClaimGapRef{}, []ClaimGapRef{}, []ClaimGapRef{}
	c.ResolutionIndices, c.OmissionIndices = []int{}, []int{}
	resolved, classified := map[Gap]bool{}, map[Gap]bool{}
	if complete := u.Completeness; complete != nil {
		for i, g := range complete.Resolved {
			c.ResolvedGaps = append(c.ResolvedGaps, ClaimGapRef{"completeness_resolved_gaps", i})
			resolved[g] = true
		}
	}
	claimDischarges(u, func(i int, blocker *Gap) {
		c.ResolutionIndices = append(c.ResolutionIndices, i)
		if blocker != nil {
			resolved[*blocker] = true
		}
	})
	for i := range u.Assessment.EvidenceOmissions {
		c.OmissionIndices = append(c.OmissionIndices, i)
	}
	blockers := func(source string, gaps []Gap) {
		for i, gap := range gaps {
			classified[gap] = true
			ref := ClaimGapRef{source, i}
			if source != "assessment_blocking_gaps" && resolved[gap] {
				c.ResolvedGaps = append(c.ResolvedGaps, ref)
			} else {
				c.Blockers = append(c.Blockers, ref)
			}
		}
	}
	for _, gap := range u.Assessment.BlockingGaps {
		delete(resolved, gap)
	}
	blockers("assessment_blocking_gaps", u.Assessment.BlockingGaps)
	if complete := u.Completeness; complete != nil {
		blockers("completeness_blockers", complete.Blockers)
		for i, gap := range complete.Coverage {
			classified[gap] = true
			c.CoverageGaps = append(c.CoverageGaps, ClaimGapRef{"completeness_coverage", i})
		}
		for i, gap := range complete.Judged {
			classified[gap] = true
			c.CoverageGaps = append(c.CoverageGaps, ClaimGapRef{"completeness_judged_limits", i})
		}
	}
	for i, gap := range u.Gaps {
		if resolved[gap] {
			c.ResolvedGaps = append(c.ResolvedGaps, ClaimGapRef{"use_gaps", i})
		} else if !classified[gap] {
			c.UnclassifiedGaps = append(c.UnclassifiedGaps, ClaimGapRef{"use_gaps", i})
		}
		classified[gap] = true
	}
	for i, reason := range f.BlockingEvidence {
		var at Span
		if reason.At != nil {
			at = *reason.At
		}
		gap := Gap{Kind: reason.Kind, Detail: reason.Detail, At: at}
		ref := ClaimGapRef{"finding_blocking_evidence", i}
		if resolved[gap] {
			c.ResolvedGaps = append(c.ResolvedGaps, ref)
		} else if !classified[gap] {
			c.Blockers = append(c.Blockers, ref)
		}
	}
}

// claimDischarges returns the first invalid discharge index. The callback
// sees only citations corroborated by saved evidence from this use.
func claimDischarges(u CandidateUse, accept func(int, *Gap)) int {
	if !u.Assessment.ModelResolved() {
		return -1
	}
	active := make(map[Gap]bool, len(u.Assessment.BlockingGaps))
	for _, gap := range u.Assessment.BlockingGaps {
		active[gap] = true
	}
	blockers := savedDischargeBlockers(u)
	index := claimCitationIndex{dependencies: map[int]map[Span]bool{}}
	firstInvalid := -1
	for i, res := range u.Assessment.Resolutions {
		if !res.Discharged {
			continue
		}
		if !res.Verified || res.Rejection != "" || len(res.Citation) == 0 || len(res.CitedSpans) == 0 ||
			res.Blocker != nil && (!blockers[*res.Blocker] || active[*res.Blocker]) ||
			!index.matches(u, res) {
			if firstInvalid < 0 {
				firstInvalid = i
			}
			continue
		}
		if accept != nil {
			accept(i, res.Blocker)
		}
	}
	return firstInvalid
}

type claimCitationIndex struct {
	dependencies map[int]map[Span]bool
	context      map[Span]bool
	writes       map[Span]bool
}

func (c *claimCitationIndex) matches(u CandidateUse, res Resolution) bool {
	spans := res.CitedSpans
	if res.Dependency == nil {
		if res.Blocker == nil || res.Blocker.Kind != "storage_origin_unresolved" ||
			res.QuestionVersion != "stored-origin-v2" || res.Answer != "request_write_cited" ||
			len(res.Citation) != 1 || !claimCitationID(res.Citation[0], 'e') || len(spans) != 1 || u.StoredOrigin == nil {
			return false
		}
		if c.writes == nil {
			c.writes = map[Span]bool{}
			for _, store := range u.StoredOrigin.Stores {
				for _, write := range store.Writes {
					if !write.Literal {
						indexClaimCitationSpan(c.writes, write.Evidence.Span)
					}
				}
			}
		}
		return c.writes[spans[0]]
	}
	dependency := *res.Dependency
	if dependency < 0 || dependency >= len(u.Dependencies) || len(spans) < 2 {
		return false
	}
	chain := u.Dependencies[dependency]
	if !claimCitationSpanMatches(spans[0], chain.Source.Span) ||
		!claimCitationSpanMatches(spans[len(spans)-1], u.Sink.Span) {
		return false
	}
	if res.Verifier == "scanner" {
		return u.Command != nil && res.QuestionVersion == "bypass-citation-v2" &&
			res.Blocker == nil && len(res.Citation) == 1 && res.Citation[0] == "implied_single_path" &&
			spans[0] == chain.Source.Span && spans[len(spans)-1] == u.Sink.Span &&
			slices.EqualFunc(spans[1:len(spans)-1], chain.Transfers,
				func(cited Span, actual Evidence) bool {
					return claimLocation(actual.Span) != nil && cited == actual.Span
				})
	}
	if len(res.Citation) != len(spans) || !claimCitationID(res.Citation[0], 'e') ||
		!claimCitationID(res.Citation[len(res.Citation)-1], 'e') {
		return false
	}
	known := c.dependencies[dependency]
	if known == nil {
		known = map[Span]bool{}
		for _, transfer := range chain.Transfers {
			indexClaimCitationSpan(known, transfer.Span)
		}
		c.dependencies[dependency] = known
	}
	if res.Blocker == nil && c.context == nil {
		c.context = map[Span]bool{}
		for _, item := range u.Context {
			indexClaimCitationSpan(c.context, item.Span)
		}
	}
	citesBlocker := false
	seen := map[string]bool{}
	for i, id := range res.Citation {
		if seen[id] {
			return false
		}
		seen[id] = true
		if i == 0 || i == len(spans)-1 {
			continue
		}
		span := spans[i]
		switch {
		case claimCitationID(id, 'g'):
			if citesBlocker || res.Blocker == nil || !claimCitationSpanMatches(span, res.Blocker.At) {
				return false
			}
			citesBlocker = true
		case claimCitationID(id, 'e'):
			if !known[span] && !(res.Blocker == nil && c.context[span]) {
				return false
			}
		default:
			return false
		}
	}
	return res.Blocker == nil || citesBlocker
}

func claimCitationID(id string, kind byte) bool {
	if len(id) < 2 || id[0] != kind {
		return false
	}
	for _, b := range []byte(id[1:]) {
		if b < '0' || b > '9' {
			return false
		}
	}
	return true
}

func indexClaimCitationSpan(index map[Span]bool, span Span) {
	if claimLocation(span) != nil {
		index[span] = true
		span.StartByte, span.EndByte = 0, 0
		index[span] = true
	}
}

// Model wire evidence carries line ranges. Scanner-implied evidence also
// carries byte offsets, which must agree when present.
func claimCitationSpanMatches(cited, actual Span) bool {
	if claimLocation(actual) == nil {
		return false
	}
	if cited.StartByte == 0 && cited.EndByte == 0 {
		actual.StartByte, actual.EndByte = 0, 0
	}
	return cited == actual
}

func sortedClaimSet(input []string) []string {
	out := append([]string{}, input...)
	slices.Sort(out)
	return slices.Compact(out)
}

func compareClaimComponents(a, b ComponentRef) int {
	return cmp.Or(cmp.Compare(a.ID, b.ID), cmp.Compare(a.Version, b.Version), cmp.Compare(a.Digest, b.Digest))
}

func validClaimComponent(c ComponentRef) bool {
	return SafeInputLabel(c.ID, 128) && SafeInputLabel(c.Version, 128) && validSavedDigest(c.Digest)
}

func claimLocation(span Span) *Span {
	if !SafeInputPath(span.File) || span.StartByte < 0 || span.EndByte < span.StartByte ||
		span.StartLine < 1 || span.EndLine < span.StartLine {
		return nil
	}
	return &span
}

func claimLabel(value string) *string {
	if !SafeInputLabel(value, 128) {
		return nil
	}
	return &value
}

func claimRef(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

// Domain framing distinguishes these saved coordinates from content digests.
func claimCoordinate(domain, value string) *string {
	if value == "" {
		return nil
	}
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(ClaimDescriptorVersion+":"+domain+"\x00"+value)))
	return &digest
}
