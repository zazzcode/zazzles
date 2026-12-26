package analysispacks

import (
	"fmt"
	"reflect"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/lang"
)

// OutboundNotAssessed explains the bounded observation eligibility boundary.
const OutboundNotAssessed = "Outbound security assessment is not implemented; this is an observation only."

// ObservationOnly reports whether a registered kind has no security questionnaire.
func ObservationOnly(kind string) bool {
	f := FamFamily(kind)
	return f != nil && f.ObservationOnly
}

// JavaHeadObservation identifies only the fixed string overload.
const JavaHeadObservation = "java-spring-head-observation-v1"
const springClient = "org.springframework.web.client.RestOperations"

// OutboundContract returns the verified client and destination roles.
// The compiled adapter must establish module binding and operand roles first.
func OutboundContract(library string) *analysis.APIModel {
	switch library {
	case springClient:
		return &analysis.APIModel{ID: JavaHeadObservation, Library: library,
			Reference: "https://docs.spring.io/spring-framework/docs/6.2.x/javadoc-api/org/springframework/web/client/RestOperations.html#headForHeaders(java.lang.String,java.lang.Object...)",
			Semantics: "RestOperations.headForHeaders with one string takes the URI template in position zero. A literal is a fixed destination expression. The response headers are separate from the destination."}
	case "requests", "httpx", "urllib":
		return &analysis.APIModel{ID: "python-http-destination-v1", Library: library, Semantics: "The URL/destination operand is separate from request body and response; response data is an independent external source."}
	}
	return nil
}

func outboundRoots(u analysis.CandidateUse, language lang.Language) ([]string, error) {
	if err := u.ValidateObservation(); err != nil {
		return nil, err
	}
	if language == lang.Java {
		if u.EntryKind != "http" || u.EntryFacts != nil && u.EntryFacts.Kind != "http" || !reflect.DeepEqual(u.APIModel, OutboundContract(springClient)) {
			return nil, fmt.Errorf("Java outbound observation requires a fixed HTTP destination and verified receiver")
		}
		return []string{"api." + JavaHeadObservation}, nil
	}
	if language == lang.PHP {
		if u.APIModel == nil || (u.APIModel.ID != PHPURLOpenContract && u.APIModel.ID != SymfonyHTTPClientContract) ||
			!reflect.DeepEqual(u.APIModel, SSRFContract(u.APIModel.ID)) || u.Outbound == nil ||
			u.Outbound.ContractID != u.APIModel.ID || u.Outbound.DestinationOrigin != analysis.DestinationExternalData {
			return nil, fmt.Errorf("PHP outbound observation needs its demonstrated destination contract")
		}
		for _, e := range u.Context {
			if e.Kind == "sink_binding" {
				return []string{"api." + u.APIModel.ID}, nil
			}
		}
		return nil, fmt.Errorf("PHP outbound destination binding missing")
	}
	if language != lang.Python {
		if u.APIModel != nil {
			return nil, fmt.Errorf("JS/TS outbound shapes have no verified API contract")
		}
		return nil, nil
	}
	if u.APIModel == nil || !reflect.DeepEqual(u.APIModel, OutboundContract(u.APIModel.Library)) {
		return nil, fmt.Errorf("Python outbound observation needs its demonstrated destination contract")
	}
	bound := false
	for _, e := range u.Context {
		bound = bound || e.Kind == "sink_binding"
	}
	if !bound {
		return nil, fmt.Errorf("Python outbound destination binding missing")
	}
	return []string{"api.python-http-destination-v1"}, nil
}

func outboundDescriptors() []Component {
	f := FamFamily("outbound_http_candidate")
	makeItem := func(id, kind, text string, app []string) Component {
		return Component{ID: id, Version: "1", Kind: kind, Domains: []string{"outbound_observation"}, Applicability: app, Compatibility: []string{familyProtocol(f.Name)}, Owner: "internal/analysispacks/outbound.go", Limits: []string{
			OutboundNotAssessed,
			"No SSRF, exfiltration, CORS or CSRF verdict; no target requests, DNS, redirect or deployment-policy analysis",
			"Runtime context follows supported entry/binding evidence; browser HTTP does not establish a server request",
		}, Tests: []string{"TestOutboundComponentSelection", "TestOutboundComponentEvidenceParity"}, Material: text}
	}
	pack := makeItem(f.Pack, "pack", "", f.Kinds)
	pack.Dependencies = []Requirement{{f.Claim, "1"}, {f.Evidence, "1"}}
	evidence := makeItem(f.Evidence, "evidence_obligations", "", f.Kinds)
	evidence.Dependencies = []Requirement{{"flow.outbound", "1"}}
	flow := makeItem("flow.outbound", "compiled_capability", "", f.Kinds)
	flow.CompiledOwner = "internal/parse/flow.go + internal/parse/python_frameworks.go"
	items := []Component{pack, evidence, flow, makeItem(f.Claim, "observation", "Destination, request data and response are separate operands; no security questionnaire.", f.Kinds)}
	js := makeItem("language.outbound.javascript", "language_guidance", "Verified Node HTTP operations record the destination operand and its origin separately from other arguments. Same-name, shadowed calls and package declarations confer no trusted API. Unverified bindings and unresolved response flow remain visible in the observation.", []string{"javascript", "typescript"})
	js.Limits = append(js.Limits, js.Material)
	py := makeItem("language.outbound.python", "language_guidance", "Only existing bound requests/httpx function subsets and urllib.request.urlopen; positional/keyword URL and method-first request retain their demonstrated roles. Fixed URL plus body-only data is not destination control. Arbitrary HTTP libraries, sessions, aliases and response continuations are not added.", []string{"python"})
	py.Limits = append(py.Limits, py.Material)
	contract := makeItem("api.python-http-destination-v1", "api_contract", "", []string{"requests", "httpx", "urllib"})
	// Library is source metadata. One component owns shared semantics, not three
	// competing contracts with different receivers.
	contract.Material = encoded(analysis.APIModel{ID: "python-http-destination-v1", Semantics: OutboundContract("requests").Semantics})
	php := makeItem("language.outbound.php", "language_guidance", "Only verified PHP stream URL, cURL URL settings, and typed Symfony HTTP client destination operands are in scope. A stored or remote-response destination is an observation with independent provenance.", []string{"php"})
	java := makeItem("language.outbound.java", "language_guidance", "A literal supplies the URI template to the declared client. The HTTP handler may pass it to one helper. No execution, response or actual network destination is inferred.", []string{"java"})
	api := makeItem("api."+JavaHeadObservation, "api_contract", encoded(OutboundContract(springClient)), []string{springClient})
	api.CompiledOwner = "internal/langjava/outbound.go"
	api.Tests = []string{"TestJavaOutboundArguments", "TestJavaOutboundDestination", "TestJavaOutboundSelection"}
	return append(items, js, py, php, contract, java, api)
}

func (c *catalog) validateObservation(f *Family) error {
	if c.components[f.Claim].Kind != "observation" || len(f.QuestionNames) != 0 || c.components[f.Claim].Material == "" {
		return fmt.Errorf("observation family %s must declare observation material without claim questions", f.Name)
	}
	for _, l := range f.Languages {
		if c.components[languageID(f, l)].Material == "" {
			return fmt.Errorf("observation language material missing: %s", l)
		}
	}
	var contract analysis.APIModel
	v := c.components["api.python-http-destination-v1"]
	if err := decode(v.Material, &contract); err != nil {
		return fmt.Errorf("outbound contract: %w", err)
	}
	expected := OutboundContract("requests")
	expected.Library = ""
	if v.Kind != "api_contract" || !reflect.DeepEqual(&contract, expected) {
		return fmt.Errorf("outbound destination contract conflicts with compiled adapter")
	}
	return nil
}
