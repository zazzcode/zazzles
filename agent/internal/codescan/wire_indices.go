package codescan

import (
	"slices"

	"github.com/zazzcode/zazzles/internal/scanreceipt"
)

type savedControlEdge struct {
	From evidence `json:"from"`
	To   evidence `json:"to"`
	Kind string   `json:"kind"`
}

type savedInputValue struct {
	Dependency int        `json:"dependency"`
	Source     evidence   `json:"source"`
	Transfers  []evidence `json:"transfers"`
}

type savedControlOperand struct {
	Slot         string `json:"slot"`
	Dependencies []int  `json:"dependencies"`
	Context      []int  `json:"context"`
	Constant     string `json:"constant"`
	Dynamic      bool   `json:"dynamic"`
}
type savedPathGuard struct {
	Kind    string `json:"kind"`
	Context *int   `json:"context"`
}
type savedPathExtractor struct {
	Context int `json:"context"`
}
type savedUploadControl struct {
	Context          int  `json:"context"`
	ClientControlled bool `json:"client_controlled"`
}
type savedDeserializationControl struct {
	Context int `json:"context"`
}
type savedPathFacts struct {
	controlFacts
	Operands  []savedControlOperand `json:"operands"`
	Guards    []savedPathGuard      `json:"guards"`
	Extractor *savedPathExtractor   `json:"extractor"`
}
type savedCommandFacts struct {
	EffectiveShellMode string `json:"effective_shell_mode"`
	controlFacts
	Operands []savedControlOperand `json:"operands"`
}
type savedUploadFacts struct {
	controlFacts
	TypeControls []savedUploadControl `json:"type_controls"`
}
type savedDeserializationFacts struct {
	Capability string `json:"capability"`
	OptionGap  string `json:"option_gap"`
	Version    string `json:"version"`
	Option     string `json:"option"`
	controlFacts
	Controls []savedDeserializationControl `json:"controls"`
}
type savedXSSPath struct {
	Dependency    *int   `json:"dependency"`
	Protection    string `json:"protection"`
	OutputContext string `json:"output_context"`
}
type savedXSSFacts struct {
	Type           string         `json:"type"`
	OutputContext  string         `json:"output_context"`
	Protection     string         `json:"protection"`
	OriginResolved bool           `json:"origin_resolved"`
	Paths          []savedXSSPath `json:"paths"`
}
type savedOutbound struct {
	Origin     string        `json:"destination_origin"`
	Operation  string        `json:"operation"`
	Contract   string        `json:"contract_id"`
	Transport  string        `json:"transport"`
	Slot       string        `json:"operand"`
	Paths      []controlPath `json:"paths"`
	Provenance *struct {
		Operand evidence       `json:"operand"`
		Origins []outboundPath `json:"origins"`
		Binding []evidence     `json:"binding"`
		Gaps    []gap          `json:"gaps"`
	} `json:"destination_provenance"`
}

// The descriptor consumes only these operation attributes and operand paths.
// Keep native index fields on their owning payloads to leave opaque extensions inert.
type controlPayload struct {
	operation, contract string
	paths               []controlPath
	present             bool
}

func (f *controlFacts) payload() controlPayload {
	if f == nil {
		return controlPayload{}
	}
	return controlPayload{f.Operation, f.Contract, f.Paths, true}
}
func (u scanUse) pathPayload() controlPayload {
	if u.Path == nil {
		return controlPayload{}
	}
	return u.Path.controlFacts.payload()
}
func (u scanUse) commandPayload() controlPayload {
	if u.Command == nil {
		return controlPayload{}
	}
	return u.Command.controlFacts.payload()
}
func (u scanUse) uploadPayload() controlPayload {
	if u.Upload == nil {
		return controlPayload{}
	}
	return u.Upload.controlFacts.payload()
}
func (u scanUse) deserializationPayload() controlPayload {
	if u.Deserialization == nil {
		return controlPayload{}
	}
	return u.Deserialization.controlFacts.payload()
}
func (u scanUse) outboundPayload() controlPayload {
	if u.Outbound == nil {
		return controlPayload{}
	}
	f := u.Outbound
	return controlPayload{f.Operation, f.Contract, f.Paths, true}
}

func validateNativeUseIndices(u scanUse) error {
	dependencies, context := len(u.Dependencies), len(u.Context)
	check := func(paths []controlPath, witnessCount int) bool {
		for _, p := range paths {
			if p.Dependency == nil || !validIndex(*p.Dependency, dependencies) || !validIndices(p.Controls, witnessCount) {
				return false
			}
		}
		return true
	}
	if f := u.InputFacts; f != nil {
		for _, v := range f.Values {
			if !validIndex(v.Dependency, dependencies) {
				return referenceError("input fact dependency index out of bounds")
			}
		}
	}
	if f := u.XSS; f != nil {
		for _, p := range f.Paths {
			if p.Dependency == nil || !validIndex(*p.Dependency, dependencies) {
				return referenceError("rendering dependency index out of bounds")
			}
		}
	}
	if f := u.Path; f != nil {
		if !check(f.Paths, len(f.Guards)) || !validOperandIndices(f.Operands, dependencies, context) {
			return referenceError("invalid path operand or guard reference")
		}
		for _, g := range f.Guards {
			if g.Context == nil || !validIndex(*g.Context, context) {
				return referenceError("path guard evidence index out of bounds")
			}
		}
		if e := f.Extractor; e != nil && !validIndex(e.Context, context) {
			return referenceError("path extractor evidence index out of bounds")
		}
	}
	if f := u.Command; f != nil {
		var id, library string
		if u.APIModel != nil {
			id, library = u.APIModel.ID, u.APIModel.Library
		}
		if !scanreceipt.CommandBinding(u.Sink.Span.File, f.Operation, f.Contract, id, library) {
			return referenceError("command source, operation and API contract disagree")
		}
		if !validOperandIndices(f.Operands, dependencies, context) {
			return referenceError("command operand dependency or evidence index out of bounds")
		}
		if f.Contract == scanreceipt.JavaRuntimeVector && !validJavaCommandVector(u) {
			return referenceError("command.operands: Java vector evidence disagrees with position")
		}
	}
	if u.Code != nil {
		if problem := checkSavedCode(u); problem != "" {
			return referenceError(problem)
		}
	}
	if u.Redirect != nil {
		if problem := savedRedirect(u).Check(); problem != "" {
			return referenceError(problem)
		}
	}
	if f := u.Upload; f != nil {
		for _, c := range f.TypeControls {
			if !validIndex(c.Context, context) {
				return referenceError("upload control evidence index out of bounds")
			}
		}
	}
	if u.Deserialization != nil || u.Kind == "deserialization_candidate" {
		if problem := checkSavedDecoder(u); problem != "" {
			return referenceError(problem)
		}
	}
	if f := u.Deserialization; f != nil {
		for _, c := range f.Controls {
			if !validIndex(c.Context, context) {
				return referenceError("deserialization control evidence index out of bounds")
			}
		}
	}
	for _, f := range []controlPayload{u.commandPayload(), u.Code.payload(), u.Redirect.payload(), u.Pollution.payload(), u.uploadPayload(), u.deserializationPayload()} {
		if !check(f.paths, context) {
			return referenceError("operation path dependency or control index out of bounds")
		}
	}
	if f := u.Outbound; f != nil {
		if !oneOf(f.Origin, "request", "external_data", "constant", "environment", "configuration", "mixed", "unestablished") || !check(f.Paths, context) {
			return referenceError("invalid outbound origin or path reference")
		}
		for _, p := range f.Paths {
			if p.Operand != "destination" || !oneOf(p.Protection, "raw", "guarded", "unknown") {
				return referenceError("invalid outbound operand or protection")
			}
		}
		if p := f.Provenance; p != nil {
			if p.Operand.Span.File == "" {
				return referenceError("outbound provenance lacks operand evidence")
			}
			for _, origin := range p.Origins {
				if origin.Source.Span.File == "" || !oneOf(origin.Origin, "request", "external_data", "constant", "environment", "configuration") {
					return referenceError("invalid outbound provenance source")
				}
			}
		}
	}
	return nil
}
func validOperandIndices(operands []savedControlOperand, dependencies, context int) bool {
	for _, operand := range operands {
		if !validIndices(operand.Dependencies, dependencies) || !validIndices(operand.Context, context) {
			return false
		}
	}
	return true
}
func validIndex(index, limit int) bool { return index >= 0 && index < limit }
func validIndices(indices []int, limit int) bool {
	for _, i := range indices {
		if !validIndex(i, limit) {
			return false
		}
	}
	return true
}

func validJavaCommandVector(u scanUse) bool {
	f := u.Command
	v := scanreceipt.JavaCommandVector{
		Sink: javaSite(u.Sink), ShellCommand: f.EffectiveShellMode == "enabled", Context: len(u.Context), Positions: len(f.Operands),
		Paths: len(f.Paths), Dependencies: len(u.Dependencies),
		Evidence: func(i int) (scanreceipt.Site, string) { e := u.Context[i]; return javaSite(e), e.Text },
		Position: func(i int) scanreceipt.CommandPosition { return scanreceipt.CommandPosition(f.Operands[i]) },
		Link: func(i int) scanreceipt.CommandLink {
			p, d := f.Paths[i], u.Dependencies[i]
			if p.Dependency == nil || len(d.Transfers) == 0 {
				return scanreceipt.CommandLink{}
			}
			return scanreceipt.CommandLink{Dependency: *p.Dependency, Operand: p.Operand, SinkSlot: d.SinkSlot, Transfer: javaSite(d.Transfers[len(d.Transfers)-1])}
		},
	}
	return v.Valid()
}

func savedRedirect(u scanUse) scanreceipt.Redirect {
	f := u.Redirect
	r := scanreceipt.Redirect{Sink: javaSite(u.Sink), Operation: f.Operation, Contract: f.Contract, Paths: len(f.Paths), Dependencies: len(u.Dependencies)}
	if u.APIModel != nil {
		r.API, r.Library = u.APIModel.ID, u.APIModel.Library
	}
	if len(f.Paths) > 0 {
		r.Operand = f.Paths[0].Operand
	}
	if len(u.Dependencies) > 0 {
		d := u.Dependencies[0]
		r.SinkSlot = d.SinkSlot
		if len(d.Transfers) > 0 {
			r.Transfer = javaSite(d.Transfers[len(d.Transfers)-1])
		}
	}
	if u.Completeness != nil {
		sites := u.Completeness.Evidence["redirect_operand"]
		r.Citations = len(sites)
		if len(sites) > 0 {
			r.Citation = javaSite(sites[0])
		}
	}
	return r
}

// Keep conversion local. Both readers check the same native references.
func checkSavedCode(u scanUse) string {
	f := u.Code
	c := scanreceipt.Code{Sink: javaSite(u.Sink), Kind: u.Kind, Operation: f.Operation, Contract: f.Contract,
		ExecutionContext: f.ExecutionContext, Shape: f.Shape, Constraint: f.Constraint, Paths: len(f.Paths), Dependencies: len(u.Dependencies)}
	if u.APIModel != nil {
		c.API, c.Library = u.APIModel.ID, u.APIModel.Library
	}
	if len(f.Paths) > 0 {
		p := f.Paths[0]
		c.Dependency = -1
		if p.Dependency != nil {
			c.Dependency = *p.Dependency
		}
		c.Operand, c.Protection, c.Controls = p.Operand, p.Protection, len(p.Controls)
	}
	if len(u.Dependencies) > 0 {
		d := u.Dependencies[0]
		c.SinkSlot, c.Source = d.SinkSlot, javaSite(d.Source)
		if len(d.Transfers) > 0 {
			c.Transfer = javaSite(d.Transfers[len(d.Transfers)-1])
		}
	}
	if u.Completeness == nil {
		return scanreceipt.CheckCode(c, u.Context, nil, javaSite)
	}
	return scanreceipt.CheckCode(c, u.Context, u.Completeness.Evidence, javaSite)
}

func checkSavedDecoder(u scanUse) string {
	d := scanreceipt.Decoder{Sink: javaSite(u.Sink), Kind: u.Kind,
		FindingStatus: u.Assessment.FindingStatus, AssessmentProtection: u.Assessment.Protection,
		Dependencies: len(u.Dependencies)}
	if u.APIModel != nil {
		d.API, d.Library = u.APIModel.ID, u.APIModel.Library
	}
	if f := u.Deserialization; f != nil {
		d.Operation, d.Contract, d.Paths = f.Operation, f.Contract, len(f.Paths)
		d.Capability, d.OptionGap, d.Option, d.Version = f.Capability, f.OptionGap, f.Option, f.Version
		if len(f.Paths) > 0 {
			p := f.Paths[0]
			d.Dependency = -1
			if p.Dependency != nil {
				d.Dependency = *p.Dependency
			}
			d.Operand, d.Protection, d.Controls = p.Operand, p.Protection, len(p.Controls)+len(f.Controls)
		}
		if len(u.Dependencies) > 0 {
			dep := u.Dependencies[0]
			d.SinkSlot, d.Source = dep.SinkSlot, javaSite(dep.Source)
			if len(dep.Transfers) > 0 {
				d.Transfer = javaSite(dep.Transfers[len(dep.Transfers)-1])
			}
		}
	}
	var roles map[string][]evidence
	if c := u.Completeness; c != nil {
		roles = c.Evidence
		for _, g := range u.Gaps {
			if g.Kind == "java_deserialization_type_policy" && g.At == u.Sink.Span && g.Detail != "" {
				d.TypePolicyGap = slices.Contains(c.Blockers, g) && slices.Contains(c.Coverage, g)
				break
			}
		}
	}
	return scanreceipt.CheckDecoder(d, u.Context, roles, javaSite)
}

func checkSavedObservation(u scanUse, method evidence) string {
	a := u.Assessment
	o := scanreceipt.Observation[evidence]{Method: citationSite(method),
		Sink: citationSite(u.Sink), Kind: u.Kind, Invocation: u.InvocationID, Context: u.Context,
		Status: a.Status, Decision: a.QuestionVersion != "" || a.RequestDigest != "" || len(a.Answers) != 0 || a.FindingStatus != "" || a.Protection != "",
		Dependencies: len(u.Dependencies)}
	if u.APIModel != nil {
		o.API, o.Library = u.APIModel.ID, u.APIModel.Library
	}
	if f := u.Outbound; f != nil {
		o.Operation, o.Contract, o.Origin = f.Operation, f.Contract, f.Origin
		o.Transport, o.Slot, o.Paths = f.Transport, f.Slot, len(f.Paths)
		if p := f.Provenance; p != nil {
			o.Binding, o.Operand, o.Origins, o.Gaps = p.Binding, citationSite(p.Operand), len(p.Origins), len(p.Gaps)
			if len(p.Origins) == 1 {
				path := p.Origins[0]
				o.PathOrigin, o.Literal, o.Transfers, o.StorageKey = path.Origin, citationSite(path.Source), path.Transfers, path.StorageKey
			}
		}
	}
	return scanreceipt.CheckObservation(o, citationSite)
}

func citationSite(e evidence) scanreceipt.Site {
	s := javaSite(e)
	s.Text, s.FirstLine, s.LastLine = e.Text, e.Span.StartLine, e.Span.EndLine
	return s
}
