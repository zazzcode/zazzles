package scanreceipt

const xstream = "java-xstream-string-v1"
const xstreamLibrary = "com.thoughtworks.xstream.XStream"

// Decoder projects the data path and unresolved receiver configuration
// independently from each reader's native representation.
type Decoder struct {
	Sink, Source, Transfer                    Site
	Kind, Operation, Contract, API, Library   string
	Capability, OptionGap, Version, Option    string
	Paths, Dependencies, Dependency, Controls int
	Operand, SinkSlot, Protection             string
	TypePolicyGap                             bool
	FindingStatus, AssessmentProtection       string
}

// CheckDecoder validates the only supported Java overload. Its input
// can be resolved even though its type permissions remain unknown.
func CheckDecoder[E any](d Decoder, context []E, roles map[string][]E, site func(E) Site) string {
	if !d.Sink.java() {
		if d.API == xstream || d.Contract == xstream || d.Library == xstreamLibrary {
			return "Java decoder requires a Java source"
		}
		return ""
	}
	if d.Kind != "deserialization_candidate" || d.Operation != "XStream.fromXML" || d.Contract != xstream || d.API != xstream || d.Library != xstreamLibrary {
		return "Java decoder operation and API disagree"
	}
	if d.Capability != "unresolved" || d.OptionGap != "version_unknown" || d.Option != "" || d.Version != "" || !d.TypePolicyGap {
		return "Java decoder requires unresolved version and type permissions"
	}
	if d.FindingStatus != "" && d.FindingStatus != "needs_evidence" || d.AssessmentProtection != "" && d.AssessmentProtection != "uncertain" {
		return "Java decoder requires review"
	}
	if d.Paths != 1 || d.Dependencies != 1 || d.Dependency != 0 || d.Operand != "data" || d.SinkSlot != d.Operand || d.Controls != 0 || d.Protection != "raw" && d.Protection != "unknown" {
		return "invalid Java decoder data path"
	}
	if !fieldEvidence(d.Sink, d.Source, d.Transfer, "deserialization_operand", context, roles, site) {
		return "Java decoder citations disagree with the input, receiver or data"
	}
	return ""
}
