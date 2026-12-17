package codescan

import (
	"cmp"
	"reflect"
	"slices"
	"strings"
	"unicode/utf8"
)

type savedBrowser struct {
	Category  string `json:"category"`
	Event     string `json:"event"`
	Target    string `json:"target"`
	Framework string `json:"framework"`
}
type savedGraphQL struct {
	Operation string `json:"operation"`
	Type      string `json:"type"`
	Field     string `json:"field"`
}
type savedGRPC struct {
	Package string `json:"package"`
	Service string `json:"service"`
	Method  string `json:"method"`
}

// savedFunction is a function that the project does not call itself.
type savedFunction struct {
	Name         string     `json:"name"`
	HandedOver   []evidence `json:"handed_over"`
	ProjectCalls []evidence `json:"project_calls"`
	CallsLeftOut int        `json:"calls_left_out"`
	Mentions     []evidence `json:"mentions"`
}

// noFunctionName is how the scanner names a function without a name. It identifies nothing.
const noFunctionName = "(no name)"

type savedInputFacts struct {
	Acquisition string            `json:"acquisition"`
	Binding     evidence          `json:"binding"`
	Controls    []evidence        `json:"controls"`
	Gaps        []gap             `json:"gaps"`
	Values      []savedInputValue `json:"values"`
}
type savedConfiguration struct {
	Check string `json:"check"`
	// Scope is the raw scope the setting was read in. A setting scope's
	// qualifier must differ from it.
	Scope       string     `json:"scope"`
	Setting     evidence   `json:"setting"`
	Joined      []evidence `json:"joined"`
	Mitigations []evidence `json:"mitigations"`
}

type scanDescriptor struct {
	Version         string              `json:"version"`
	Entry           descriptorEntry     `json:"entry"`
	Caller          descriptorCaller    `json:"caller"`
	Kind            *string             `json:"claim_kind"`
	CheckID         *string             `json:"check_id"`
	ComponentSHA256 *string             `json:"component_sha256"`
	ComponentPack   *componentRef       `json:"component_pack"`
	Components      []componentRef      `json:"components"`
	Operation       descriptorOperation `json:"operation"`
	Operands        []descriptorOperand `json:"operands"`
	Unknowns        []string            `json:"unknowns"`
}

type descriptorEntry struct {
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

type descriptorCaller struct {
	InvocationID       string  `json:"invocation_context_id"`
	DispatchID         *string `json:"dispatch_binding_id"`
	RegistrationID     *string `json:"registration_id"`
	Registration       *span   `json:"registration"`
	CallableID         *string `json:"callable_id"`
	CallableName       *string `json:"callable_name"`
	CallableDefinition *span   `json:"callable_definition"`
	Mechanism          *string `json:"mechanism"`
	Resolution         *string `json:"resolution"`
}

type descriptorOperation struct {
	Kind       *string `json:"kind"`
	APIModelID *string `json:"api_model_id"`
	Name       *string `json:"name"`
	ContractID *string `json:"contract_id"`
	Context    *string `json:"context"`
	Location   *span   `json:"location"`
	SHA256     *string `json:"sha256"`
}

type descriptorOperand struct {
	DependencyIndex int      `json:"dependency_index"`
	Roles           []string `json:"roles"`
}

const descriptorVersion = "claim/v1"

// Build the entire saved descriptor before comparing it, so null, empty, and
// absent evidence cannot be substituted for an observed coordinate.
func matchesClaimDescriptor(recorded scanDescriptor, u scanUse, i reportIndex) bool {
	b := i.dispatch[i.invocations[u.InvocationID].DispatchID]
	reg, call := i.registrations[b.RegistrationID], i.callables[b.CallableID]
	caller := descriptorCaller{
		InvocationID: u.InvocationID, DispatchID: nonempty(b.ID),
		RegistrationID: nonempty(reg.ID), Registration: descriptorLocation(reg.Origin.Span),
		CallableID: nonempty(call.ID), CallableName: descriptorLabel(call.Name), CallableDefinition: descriptorLocation(call.Definition.Span),
		Mechanism: descriptorLabel(b.Mechanism), Resolution: descriptorLabel(b.Resolution),
	}
	expected := scanDescriptor{
		Version: descriptorVersion, Entry: deriveDescriptorEntry(i.entries[u.EntryID], u.EntryID),
		Caller: caller, Operation: deriveDescriptorOperation(u), Operands: deriveDescriptorOperands(u),
		Components: []componentRef{}, Unknowns: []string{},
	}
	if u.Check != nil {
		expected.CheckID = descriptorLabel(u.Check.ID)
	}
	if u.Completeness != nil {
		expected.Kind = descriptorLabel(u.Completeness.ClaimKind)
	}
	if parts := u.Components; parts != nil {
		if validDescriptorComponent(parts.Pack) {
			expected.ComponentPack = &parts.Pack
		}
		if isHex(parts.Digest, 64) {
			expected.ComponentSHA256 = nonempty(parts.Digest)
		}
		for _, ref := range parts.Components {
			if validDescriptorComponent(ref) {
				expected.Components = append(expected.Components, ref)
			}
		}
		slices.SortFunc(expected.Components, func(a, b componentRef) int {
			return cmp.Or(cmp.Compare(a.ID, b.ID), cmp.Compare(a.Version, b.Version), cmp.Compare(a.Digest, b.Digest))
		})
		expected.Components = slices.Compact(expected.Components)
	}
	for _, test := range []struct {
		missing bool
		label   string
	}{
		{!completeDescriptorEntry(expected.Entry), "entry_identity_unrecorded"},
		{caller.DispatchID == nil || caller.RegistrationID == nil || caller.Registration == nil || caller.CallableID == nil ||
			caller.CallableDefinition == nil || str(caller.Resolution) != "resolved", "caller_unrecorded"},
		{expected.Kind == nil, "claim_kind_unrecorded"},
		{u.Check != nil && expected.CheckID == nil, "check_identity_unrecorded"},
		{expected.ComponentPack == nil || expected.ComponentSHA256 == nil ||
			u.Components != nil && len(expected.Components) != len(u.Components.Components), "component_unrecorded"},
		{expected.Operation.Kind == nil || expected.Operation.Location == nil || expected.Operation.SHA256 == nil ||
			expected.Operation.Name == nil && expected.Operation.ContractID == nil && expected.Operation.APIModelID == nil, "operation_unrecorded"},
		{len(expected.Operands) == 0 || slices.ContainsFunc(expected.Operands, func(op descriptorOperand) bool { return len(op.Roles) == 0 }), "operand_unrecorded"},
	} {
		if test.missing {
			expected.Unknowns = append(expected.Unknowns, test.label)
		}
	}
	slices.Sort(expected.Unknowns)
	return reflect.DeepEqual(recorded, expected)
}

func deriveDescriptorEntry(e entry, id string) descriptorEntry {
	d := descriptorEntry{ID: id, Kind: descriptorLabel(e.Kind), InstanceSHA256: descriptorCoordinate("instance", e.InstanceID)}
	switch e.Kind {
	case "http":
		if h := e.HTTP; h != nil {
			d.Method, d.Framework, d.Surface = descriptorLabel(strings.ToUpper(h.Method)), descriptorLabel(h.Framework), descriptorLabel(h.Surface)
			if descriptorRoute(h.Path) {
				d.Path = nonempty(h.Path)
			}
			if safePath(h.SourcePath) {
				d.SourcePath = nonempty(h.SourcePath)
			}
		}
	case "graphql":
		if g := e.GraphQL; g != nil {
			d.Operation, d.Type, d.Field = descriptorLabel(g.Operation), descriptorLabel(g.Type), descriptorLabel(g.Field)
		}
	case "grpc":
		if g := e.GRPC; g != nil {
			d.Package, d.Service, d.Method = descriptorLabel(g.Package), descriptorLabel(g.Service), descriptorLabel(g.Method)
		}
	case "browser":
		if b := e.Browser; b != nil {
			d.Category, d.Target, d.Event, d.Framework = descriptorLabel(b.Category), descriptorLabel(b.Target), descriptorLabel(b.Event), descriptorLabel(b.Framework)
			d.TargetSHA256 = descriptorCoordinate("browser_target", b.Target)
			if safePath(e.Location.Span.File) {
				d.SourcePath = nonempty(e.Location.Span.File)
			}
		}
	case "function":
		if f := e.Function; f != nil && f.Name != noFunctionName {
			d.Operation = descriptorLabel(f.Name)
		}
		if safePath(e.Location.Span.File) {
			d.SourcePath = nonempty(e.Location.Span.File)
		}
	}
	return d
}

func completeDescriptorEntry(e descriptorEntry) bool {
	if e.InstanceSHA256 == nil {
		return false
	}
	switch str(e.Kind) {
	case "http":
		return e.Path != nil && (e.Method != nil || str(e.Framework) == "php" && e.SourcePath != nil)
	case "graphql":
		return e.Operation != nil && e.Type != nil && e.Field != nil
	case "grpc":
		return e.Service != nil && e.Method != nil
	case "function":
		return e.SourcePath != nil && e.Operation != nil
	case "browser":
		switch str(e.Category) {
		case "event":
			return e.TargetSHA256 != nil && e.Event != nil
		case "script", "component":
			return e.SourcePath != nil
		}
	}
	return false
}

func deriveDescriptorOperation(u scanUse) descriptorOperation {
	d := descriptorOperation{Kind: descriptorLabel(u.Sink.Kind), Location: descriptorLocation(u.Sink.Span)}
	if isHex(u.Sink.SHA256, 64) {
		d.SHA256 = nonempty(u.Sink.SHA256)
	}
	if u.APIModel != nil {
		d.APIModelID = descriptorLabel(u.APIModel.ID)
	}
	for _, facts := range []controlPayload{u.commandPayload(), u.pathPayload(), u.Code.payload(), u.Redirect.payload(), u.outboundPayload(), u.Pollution.payload(), u.uploadPayload(), u.deserializationPayload()} {
		if facts.present {
			d.Name, d.ContractID = descriptorLabel(facts.operation), descriptorLabel(facts.contract)
			return d
		}
	}

	switch {
	case u.XSS != nil:
		d.Name, d.Context = descriptorLabel(u.XSS.Type), descriptorLabel(u.XSS.OutputContext)
	case u.InputFacts != nil:
		d.Name = descriptorLabel(u.InputFacts.Acquisition)
	case u.Configuration != nil:
		d.Name = descriptorLabel(u.Configuration.Check)
	}
	return d
}

func deriveDescriptorOperands(u scanUse) []descriptorOperand {
	operands := make([]descriptorOperand, len(u.Dependencies))
	add := func(n int, role string) {
		if n >= 0 && n < len(operands) && safeLabel(role, 128) {
			operands[n].Roles = append(operands[n].Roles, role)
		}
	}
	for n, d := range u.Dependencies {
		operands[n] = descriptorOperand{DependencyIndex: n, Roles: []string{}}
		add(n, d.SinkSlot)
	}
	addPaths := func(payload controlPayload) {
		for _, p := range payload.paths {
			if p.Dependency != nil {
				add(*p.Dependency, p.Operand)
			}
		}
	}
	for _, facts := range []controlPayload{u.commandPayload(), u.pathPayload(), u.outboundPayload(), u.Pollution.payload()} {
		addPaths(facts)
	}
	for _, facts := range []controlPayload{u.Code.payload(), u.Redirect.payload(), u.uploadPayload(), u.deserializationPayload()} {
		if facts.present {
			addPaths(facts)
			break
		}
	}

	if u.XSS != nil {
		for _, p := range u.XSS.Paths {
			if p.Dependency != nil {
				add(*p.Dependency, p.OutputContext)
			}
		}
	}
	for n := range operands {
		operands[n].Roles = canonicalSet(operands[n].Roles)
	}
	return operands
}

func validDescriptorComponent(ref componentRef) bool {
	return safeLabel(ref.ID, 128) && safeLabel(ref.Version, 128) && isHex(ref.Digest, 64)
}
func descriptorCoordinate(domain, value string) *string {
	if value == "" {
		return nil
	}
	return nonempty(digest([]byte(descriptorVersion + ":" + domain + "\x00" + value)))
}
func descriptorLocation(s span) *span {
	if !validSpan(s) || s.StartLine < 1 {
		return nil
	}
	return &s
}
func descriptorLabel(s string) *string {
	if !safeLabel(s, 128) {
		return nil
	}
	return &s
}
func descriptorRoute(s string) bool {
	return len(s) <= 256 && utf8.ValidString(s) && strings.HasPrefix(s, "/") && !strings.HasPrefix(s, "//") &&
		!strings.ContainsAny(s, "\\?#") && !strings.ContainsFunc(s, func(c rune) bool { return c < ' ' || c == 127 })
}
