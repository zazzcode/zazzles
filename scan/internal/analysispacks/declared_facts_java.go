package analysispacks

import "github.com/zazzcode/zazzles/scan/internal/lang"

const (
	// JavaHeadForHeaders is the client method in the outbound observation.
	JavaHeadForHeaders = "headForHeaders"
	// JavaFromXML is the method named by the Java decoder contract.
	JavaFromXML = "fromXML"
	// JavaSendRedirect is the response method in the servlet redirect contract.
	JavaSendRedirect = "sendRedirect"
	// JavaServletResponse is the qualified name used for the Jakarta receiver.
	JavaServletResponse = "jakarta.servlet.http." + javaResponseClass

	// javaResponseClass is the simple class name common to both servlet namespaces.
	javaResponseClass = "HttpServletResponse"
	// javaDecoder is the receiver class used by the reader and decoder catalog.
	javaDecoder = "com.thoughtworks.xstream.XStream"
	// javaDecoderOperation is the report spelling checked against the decoder contract.
	javaDecoderOperation = "XStream." + JavaFromXML
)

// JavaOutboundMethod describes a method of the client in the observation catalog.
type JavaOutboundMethod struct {
	// Receiver is the fully qualified client interface.
	Receiver string
	// Operation is the short name in the report.
	Operation string
}

// JavaOutboundMethods uses the existing client name from the observation catalog.
var JavaOutboundMethods = declare(lang.Java, tagOutbound, map[string]JavaOutboundMethod{
	JavaHeadForHeaders: {Receiver: springClient, Operation: "RestOperations." + JavaHeadForHeaders},
})

// JavaDeserializationMethod pairs the decoder class with its report spelling.
type JavaDeserializationMethod struct {
	// Receiver is the fully qualified decoder class.
	Receiver string
	// Operation is the short name used in evidence and reports.
	Operation string
}

// JavaDeserializationMethods lists the Java decoder methods by exact name.
var JavaDeserializationMethods = declare(lang.Java, tagDeserialization, map[string]JavaDeserializationMethod{
	JavaFromXML: {Receiver: javaDecoder, Operation: javaDecoderOperation},
})

// JavaRedirectMethod holds the simple name used with a resolved servlet namespace.
type JavaRedirectMethod struct {
	// SimpleReceiver is the name checked against imports and servlet parameters.
	SimpleReceiver string
	// Operation is the name in the redirect record.
	Operation string
}

// JavaRedirectMethods keeps the servlet method separate from the broader suffix check.
var JavaRedirectMethods = declare(lang.Java, tagRedirect, map[string]JavaRedirectMethod{
	JavaSendRedirect: {SimpleReceiver: javaResponseClass, Operation: javaResponseClass + "." + JavaSendRedirect},
})
