package analysis

import "fmt"

// Destination origins of an outbound call's destination operand. They describe
// what the bounded flow established for that slot only, never request bodies.
const (
	// DestinationRequest: a request input reaches the destination operand.
	DestinationRequest = "request"
	// DestinationExternalData: only stored or remote-response data reaches it.
	DestinationExternalData = "external_data"
	// DestinationConstant: a string literal or a template with no substitution.
	DestinationConstant = "constant"
	// DestinationEnvironment: an unshadowed environment read, directly or through
	// one local value or parameter default.
	DestinationEnvironment = "environment"
	// DestinationConfiguration: a verified configuration library read.
	DestinationConfiguration = "configuration"
	// DestinationMixed: multiple non-request origins reach the destination.
	DestinationMixed = "mixed"
	// DestinationUnestablished: none of the above was established; not a verdict.
	DestinationUnestablished = "unestablished"
)

// OutboundSlotDestination labels dependencies that reach the destination operand.
const OutboundSlotDestination = "destination"

// OutboundFacts records an outbound HTTP call's verified operation and the
// origin of its destination operand. Paths are present only for a request-
// derived destination; each is one source-to-destination path with its own
// controls (use.Context indices) and never a global safe bit.
type OutboundFacts struct {
	Operation         string `json:"operation,omitempty"`
	ContractID        string `json:"contract_id,omitempty"`
	DestinationOrigin string `json:"destination_origin"`
	// Transport is shell_client when the destination is a curl or wget
	// argument. Empty for every earlier contract, so those records stay put.
	Transport string `json:"transport,omitempty"`
	// Operand is proxy or url when the shell token is a proxy or --url value.
	Operand    string                 `json:"operand,omitempty"`
	Paths      []CommandPath          `json:"paths,omitempty"`
	Provenance *DestinationProvenance `json:"destination_provenance,omitempty"`
}

// DestinationProvenance describes the operand separately from other arguments
// and from the response of this operation.
type DestinationProvenance struct {
	Operand Evidence          `json:"operand"`
	Binding []Evidence        `json:"binding,omitempty"`
	Origins []DestinationPath `json:"origins,omitempty"`
	Gaps    []Gap             `json:"gaps,omitempty"`
}

// DestinationPath records the origin, transfers and value-selecting controls
// known on one path to the destination operand.
type DestinationPath struct {
	Origin     string     `json:"origin"`
	Source     Evidence   `json:"source"`
	StorageKey string     `json:"storage_key,omitempty"`
	Transfers  []Evidence `json:"transfers,omitempty"`
}

// Validate checks every path index and enumerated value against the use.
func (o *OutboundFacts) Validate(deps, context int) error {
	if o == nil {
		return nil
	}
	switch o.DestinationOrigin {
	case DestinationRequest, DestinationExternalData, DestinationConstant, DestinationEnvironment, DestinationConfiguration, DestinationMixed, DestinationUnestablished:
	default:
		return fmt.Errorf("invalid destination origin %q", o.DestinationOrigin)
	}
	if o.Provenance != nil {
		if o.Provenance.Operand.Span.File == "" {
			return fmt.Errorf("outbound provenance needs a destination operand")
		}
		for _, path := range o.Provenance.Origins {
			switch path.Origin {
			case DestinationRequest, DestinationExternalData, DestinationConstant, DestinationEnvironment, DestinationConfiguration:
			default:
				return fmt.Errorf("invalid outbound provenance origin %q", path.Origin)
			}
			if path.Source.Span.File == "" {
				return fmt.Errorf("outbound provenance origin needs source evidence")
			}
		}
	}
	for _, p := range o.Paths {
		if p.Dependency < 0 || p.Dependency >= deps || p.Operand != OutboundSlotDestination {
			return fmt.Errorf("outbound path references a missing dependency or slot")
		}
		switch p.Protection {
		case "raw", "guarded", "unknown":
		default:
			return fmt.Errorf("invalid outbound path protection %q", p.Protection)
		}
		for _, i := range p.Controls {
			if i < 0 || i >= context {
				return fmt.Errorf("outbound path control %d out of range", i)
			}
		}
	}
	return nil
}
