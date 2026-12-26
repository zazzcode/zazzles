package scanreceipt

// JavaServletRedirect identifies the single-string servlet redirect contract.
const JavaServletRedirect = "java-servlet-redirect-v1"

// RedirectBinding checks the Java source, operation and API as one identity.
// A Java contract cannot be attached to another language's sink.
func RedirectBinding(sink Site, operation, contract, api, library string) bool {
	const response = "jakarta.servlet.http.HttpServletResponse"
	if !sink.java() {
		return contract != JavaServletRedirect && api != JavaServletRedirect && library != response
	}
	return operation == "HttpServletResponse.sendRedirect" && contract == JavaServletRedirect && api == JavaServletRedirect && library == response
}

// JavaRedirectOperand joins the sole destination to the final transfer and
// the cited operand inside the same call.
func JavaRedirectOperand(sink Site, operand, slot string, transfer, citation Site) bool {
	return operand == "destination" && slot == operand && transfer.Kind == "redirect_operand" && transfer == citation && sink.contains(transfer)
}
