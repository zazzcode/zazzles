package report

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"
	"sort"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// outboundObservationKey describes the destination claim of a verified call
// independently of its invocation. A missing proof keeps observations separate.
func outboundObservationKey(u analysis.CandidateUse, status string) string {
	o := u.Outbound
	if o == nil || o.DestinationOrigin == analysis.DestinationRequest || o.DestinationOrigin == analysis.DestinationUnestablished || len(o.Paths) > 0 {
		return ""
	}
	var binding, controls []string
	if o.Provenance != nil {
		for _, e := range o.Provenance.Binding {
			binding = append(binding, outboundSignatureItem(e))
		}
	}
	for _, e := range u.Context {
		switch e.Kind {
		case "sink_binding":
			binding = append(binding, outboundSignatureItem(e))
		case "branch_precondition", "branch_false_precondition", "branch_true_precondition",
			"guard_test", "enclosing_guard", "destination_operand":
			if o.Provenance == nil {
				controls = append(controls, outboundSignatureItem(e))
			}
		}
	}
	if len(binding) == 0 {
		return ""
	}

	p, contract := o.Provenance, o.ContractID
	if p == nil && u.APIModel != nil && o.DestinationOrigin == analysis.DestinationExternalData {
		// The bound Python and PHP observation producers already supply
		// destination-only dependencies. Older name-shaped calls do not.
		contract = u.APIModel.ID + "/" + u.APIModel.Library
		p = &analysis.DestinationProvenance{Operand: u.Sink}
		for _, d := range u.Dependencies {
			p.Origins = append(p.Origins, analysis.DestinationPath{Origin: o.DestinationOrigin, Source: d.Source, StorageKey: d.StorageKey, Transfers: d.Transfers})
		}
		// Legacy records lack an operand-gap ledger. Retain local gaps unless
		// they only describe the response of this call.
		for _, gap := range u.Gaps {
			switch gap.Kind {
			case "async_response_unresolved", "external_response_unresolved":
			default:
				p.Gaps = append(p.Gaps, gap)
			}
		}
	}
	if p == nil || p.Operand.Span.File == "" || contract == "" || len(p.Origins) == 0 {
		return ""
	}
	var paths, blockers []string
	for _, path := range p.Origins {
		if path.Source.Span.File == "" {
			return ""
		}
		if path.Origin != analysis.DestinationExternalData {
			// A rename preserves a demonstrated configuration read or literal.
			// Keep construction, defaults, transforms and selection evidence.
			transfers := make([]analysis.Evidence, 0, len(path.Transfers))
			for _, e := range path.Transfers {
				switch e.Kind {
				case "assignment", "parameter_binding", "argument_to_parameter", "value_reference",
					"constant_binding", "configuration_alias", "return_value", "helper_return":
				default:
					transfers = append(transfers, e)
				}
			}
			path.Transfers = transfers
		}
		paths = append(paths, outboundSignatureItem(path))
	}
	for _, gap := range p.Gaps {
		switch gap.Kind {
		case "destination_origin_unestablished", "destination_transform_unresolved":
			return ""
		}
		blockers = append(blockers, outboundSignatureItem(gap))
	}
	for _, gap := range u.Assessment.BlockingGaps {
		blockers = append(blockers, outboundSignatureItem(gap))
	}
	proof := struct {
		Origin, Operation, Contract, Transport, Slot, Status string
		Sink, Operand                                        analysis.Evidence
		Bindings, Controls, Paths, Blockers                  []string
	}{
		o.DestinationOrigin, o.Operation, contract, o.Transport, o.Operand, status,
		u.Sink, p.Operand, sortedOutboundFacts(binding), sortedOutboundFacts(controls),
		sortedOutboundFacts(paths), sortedOutboundFacts(blockers),
	}
	sum := sha256.Sum256([]byte(outboundSignatureItem(proof)))
	return hex.EncodeToString(sum[:16])
}

func outboundObservationFingerprint(u analysis.CandidateUse, status string) string {
	if u.Kind != "outbound_http_candidate" {
		return ""
	}
	return outboundObservationKey(u, status)
}

func outboundSignatureItem(v any) string {
	// The signature contains only scanner facts with concrete JSON shapes.
	raw, _ := json.Marshal(v)
	return string(raw)
}

func sortedOutboundFacts(values []string) []string {
	sort.Strings(values)
	return slices.Compact(values)
}
