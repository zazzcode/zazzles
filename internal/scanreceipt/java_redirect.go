package scanreceipt

// JavaServletRedirect identifies the single-string servlet redirect contract.
const JavaServletRedirect = "java-servlet-redirect-v1"

// Redirect contains the native reader's source references. Only a
// verified Java redirect has a single, direct destination association.
type Redirect struct {
	Sink                              Site
	Operation, Contract, API, Library string
	Paths, Dependencies, Citations    int
	Operand, SinkSlot                 string
	Transfer, Citation                Site
}

// Check the source identity first. Foreign redirect contracts retain
// their own cardinality and evidence rules.
func (r Redirect) Check() string {
	const response = "jakarta.servlet.http.HttpServletResponse"
	if !r.Sink.java() {
		if r.Contract == JavaServletRedirect || r.API == JavaServletRedirect || r.Library == response {
			return "Java servlet redirect requires a Java source"
		}
		return ""
	}
	if r.Operation != "HttpServletResponse.sendRedirect" || r.Contract != JavaServletRedirect || r.API != JavaServletRedirect || r.Library != response {
		return "redirect source, operation and API contract disagree"
	}
	if r.Paths != 1 || r.Dependencies != 1 || r.Citations != 1 {
		return "expected one Java redirect destination and citation"
	}
	if r.Operand != "destination" || r.SinkSlot != r.Operand || r.Transfer.Kind != "redirect_operand" || r.Transfer != r.Citation || !r.Sink.contains(r.Transfer) {
		return "Java redirect destination evidence disagrees with dependency"
	}
	return ""
}
