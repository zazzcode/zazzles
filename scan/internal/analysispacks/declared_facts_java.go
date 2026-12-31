package analysispacks

import (
	"github.com/zazzcode/zazzles/internal/scanreceipt"
	"github.com/zazzcode/zazzles/scan/internal/lang"
)

// JavaRequestReturn distinguishes the declared results of servlet request methods.
type JavaRequestReturn uint8

const (
	// JavaRequestObject also describes the zero row returned for an unknown method.
	JavaRequestObject JavaRequestReturn = iota
	// JavaRequestPrimitive marks a number or boolean.
	JavaRequestPrimitive
	// JavaRequestVoid marks a method with no result.
	JavaRequestVoid
)

// JavaRequestMethod describes a method on a servlet request.
type JavaRequestMethod struct {
	// Returns is the declared kind of the result.
	Returns JavaRequestReturn
	// Read reports whether the result can hold text written by the sender.
	Read bool
}

// JavaRequestMethods lists the methods of ServletRequest and HttpServletRequest, in javax
// and jakarta, through Servlet 6. In doubt a method is a read: a wrong "no read" costs
// the source and leaves a gap, and a wrong read gives the model a record to judge.
var JavaRequestMethods = declare(lang.Java, tagInput, map[string]JavaRequestMethod{
	"getParameter": {JavaRequestObject, true}, "getParameterValues": {JavaRequestObject, true}, "getParameterMap": {JavaRequestObject, true},
	"getParameterNames": {JavaRequestObject, true}, "getHeader": {JavaRequestObject, true}, "getHeaders": {JavaRequestObject, true},
	"getHeaderNames": {JavaRequestObject, true}, "getTrailerFields": {JavaRequestObject, true}, "getContentType": {JavaRequestObject, true},
	"getCookies": {JavaRequestObject, true}, "getRequestedSessionId": {JavaRequestObject, true}, "getQueryString": {JavaRequestObject, true},
	"getRequestURI": {JavaRequestObject, true}, "getRequestURL": {JavaRequestObject, true}, "getPathInfo": {JavaRequestObject, true},
	"getPathTranslated": {JavaRequestObject, true}, "getServletPath": {JavaRequestObject, true}, "getServerName": {JavaRequestObject, true},
	"getInputStream": {JavaRequestObject, true}, "getReader": {JavaRequestObject, true}, "getPart": {JavaRequestObject, true},
	"getParts":              {JavaRequestObject, true},
	"getCharacterEncoding":  {JavaRequestObject, true}, // The charset of the Content-Type header, as written.
	"getLocale":             {JavaRequestObject, true}, // Built from Accept-Language. A variant is free text.
	"getLocales":            {JavaRequestObject, true},
	"getContextPath":        {JavaRequestObject, true}, // Not decoded: the start of the URL as the sender wrote it.
	"getHttpServletMapping": {JavaRequestObject, true}, // Its match value is a part of the URL.
	"getMethod":             {JavaRequestObject, true}, // A caller of doGet can pass any verb.
	"getProtocol":           {JavaRequestObject, true}, // A word of the request line.
	"getScheme":             {JavaRequestObject, true}, // Behind a proxy a container can take it from a header.
	"getRemoteAddr":         {JavaRequestObject, true}, // The same, from X-Forwarded-For.
	"getRemoteHost":         {JavaRequestObject, true}, // A name that the owner of the address chose in DNS.
	"getRemoteUser":         {JavaRequestObject, true}, // The name that the user logged in with.
	"getUserPrincipal":      {JavaRequestObject, true},
	"getAuthType":           {JavaRequestObject, true}, // A container can pass on the word of the header.
	"getRealPath":           {JavaRequestObject, true}, // Holds its argument, which can be a request value.
	"newPushBuilder":        {JavaRequestObject, true}, // Starts with the headers and query of the request.

	"getAttribute": {JavaRequestObject, false}, "getAttributeNames": {JavaRequestObject, false}, "getSession": {JavaRequestObject, false},
	"changeSessionId": {JavaRequestObject, false}, "getServletContext": {JavaRequestObject, false}, "getRequestDispatcher": {JavaRequestObject, false},
	"getDispatcherType": {JavaRequestObject, false}, "startAsync": {JavaRequestObject, false}, "getAsyncContext": {JavaRequestObject, false},
	"upgrade": {JavaRequestObject, false}, "getLocalAddr": {JavaRequestObject, false}, "getLocalName": {JavaRequestObject, false},
	"getRequestId": {JavaRequestObject, false}, "getProtocolRequestId": {JavaRequestObject, false}, "getServletConnection": {JavaRequestObject, false},

	"getContentLength": {JavaRequestPrimitive, false}, "getContentLengthLong": {JavaRequestPrimitive, false}, "getIntHeader": {JavaRequestPrimitive, false},
	"getDateHeader": {JavaRequestPrimitive, false}, "getServerPort": {JavaRequestPrimitive, false}, "getRemotePort": {JavaRequestPrimitive, false},
	"getLocalPort": {JavaRequestPrimitive, false}, "isSecure": {JavaRequestPrimitive, false}, "isAsyncStarted": {JavaRequestPrimitive, false},
	"isAsyncSupported": {JavaRequestPrimitive, false}, "isTrailerFieldsReady": {JavaRequestPrimitive, false}, "isUserInRole": {JavaRequestPrimitive, false},
	"isRequestedSessionIdValid": {JavaRequestPrimitive, false}, "isRequestedSessionIdFromCookie": {JavaRequestPrimitive, false}, "isRequestedSessionIdFromURL": {JavaRequestPrimitive, false},
	"isRequestedSessionIdFromUrl": {JavaRequestPrimitive, false}, "authenticate": {JavaRequestPrimitive, false},

	"setAttribute": {JavaRequestVoid, false}, "removeAttribute": {JavaRequestVoid, false}, "setCharacterEncoding": {JavaRequestVoid, false},
	"login": {JavaRequestVoid, false}, "logout": {JavaRequestVoid, false},
})

const (
	// JavaEval is the method name in ScriptEngine.eval.
	JavaEval = "eval"
	// javaScriptEngine is the receiver class or interface named by the catalog.
	javaScriptEngine = "javax.script.ScriptEngine"
	// javaScriptEval is the operation name shared with the catalog.
	javaScriptEval = "ScriptEngine.eval"

	// JavaCompileInline is the method name in Handlebars.compileInline.
	JavaCompileInline = "compileInline"
	// javaHandlebars is the receiver class or interface named by the catalog.
	javaHandlebars = "com.github.jknack.handlebars.Handlebars"
	// javaHandlebarsCompileInline is the operation name shared with the catalog.
	javaHandlebarsCompileInline = "Handlebars.compileInline"
)

// JavaCodeMethod holds the five strings shared by calls to one Java method.
// The reader checks the declared receiver and arguments separately.
type JavaCodeMethod struct {
	// Receiver is the fully qualified class or interface name.
	Receiver string
	// Operation is the short name shown in the report.
	Operation string
	// Contract identifies the catalog entry.
	Contract string
	// Kind is the record kind used by the reader.
	Kind string
	// Context names the execution context in the report.
	Context string
}

// JavaCodeMethods holds the two Java bindings by exact method name.
// The reader loads each row once at package initialization.
var JavaCodeMethods = declare(lang.Java, TagCode, map[string]JavaCodeMethod{
	JavaEval: {
		Receiver:  javaScriptEngine,
		Operation: javaScriptEval,
		Contract:  JavaScriptEngineContract,
		Kind:      "code_execution_candidate",
		Context:   "server",
	},
	JavaCompileInline: {
		Receiver:  javaHandlebars,
		Operation: javaHandlebarsCompileInline,
		Contract:  JavaTemplateContract,
		Kind:      TemplateKind,
		Context:   "template_engine",
	},
})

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

	// JavaServletRequestClass is the simple request type in either servlet namespace.
	JavaServletRequestClass = "HttpServletRequest"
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

const (
	// JavaExec is the runtime method used in both call comparisons and diagnostics.
	JavaExec = "exec"
	// JavaReadString is the file method used in both call comparisons and diagnostics.
	JavaReadString = "readString"
	// JavaFilePackage is the package shared by the file and path classes.
	JavaFilePackage = "java.nio.file"
	// javaFiles is the class name used in the binding and report.
	javaFiles = "Files"
)

// JavaCommandMethod names the receiver, its getter and the reported operation.
type JavaCommandMethod struct {
	// Receiver is the qualified name shared with the command catalog.
	Receiver string
	// Getter is the static method that returns the receiver.
	Getter string
	// Operation is the name in the report.
	Operation string
}

// JavaCommandMethods lists the Java runtime methods by exact name.
var JavaCommandMethods = declare(lang.Java, TagCommand, map[string]JavaCommandMethod{
	JavaExec: {Receiver: scanreceipt.JavaRuntimeLibrary, Getter: "getRuntime", Operation: "Runtime." + JavaExec},
})

// JavaPathMethod names the classes and method used together by the path reader.
type JavaPathMethod struct {
	// Class is the simple class name of the file method.
	Class string
	// FactoryClass is the simple class name of the path factory.
	FactoryClass string
	// Factory is the method on FactoryClass.
	Factory string
	// Operation is the name in the report.
	Operation string
}

// JavaPathMethods lists the Java file methods by exact name.
var JavaPathMethods = declare(lang.Java, TagPath, map[string]JavaPathMethod{
	JavaReadString: {Class: javaFiles, FactoryClass: "Path", Factory: "of", Operation: javaFiles + "." + JavaReadString},
})

// JavaObjectMethod marks a name where an inherited overload can make
// a method reference ambiguous to the reader.
type JavaObjectMethod struct{}

// JavaObjectMethods keeps the reader from attributing a reference to
// a private method solely because it is the only local candidate.
var JavaObjectMethods = declare(lang.Java, tagNameResolution, map[string]JavaObjectMethod{
	"clone":     {},
	"equals":    {},
	"finalize":  {},
	"getClass":  {},
	"hashCode":  {},
	"notify":    {},
	"notifyAll": {},
	"toString":  {},
	"wait":      {},
})

// JavaHandlerAnnotation distinguishes supported verbs from recognized
// annotations that rule out the entire method.
type JavaHandlerAnnotation struct {
	// Verb is empty for an unsupported mapping. A miss is ignored.
	Verb string
}

// The same spelling rejects a method mapping and supplies a class prefix.
const javaRequestMapping = "RequestMapping"

// JavaHandlerAnnotations preserves the method veto even beside a supported verb.
var JavaHandlerAnnotations = declare(lang.Java, tagEntry, map[string]JavaHandlerAnnotation{
	"GetMapping": {Verb: "GET"}, "Get": {Verb: "GET"},
	"PostMapping": {Verb: "POST"}, "Post": {Verb: "POST"},
	"PutMapping": {}, "Put": {}, "DeleteMapping": {}, "Delete": {},
	"PatchMapping": {}, "Patch": {}, javaRequestMapping: {},
})

// JavaClassAnnotation names the role of a class annotation. Each walk
// still decides whether to use its arguments and when to stop.
type JavaClassAnnotation uint8

const (
	// JavaController marks a controller whose argument can supply a prefix.
	JavaController JavaClassAnnotation = iota + 1
	// JavaRestController marks a controller without reading its arguments.
	JavaRestController
	// JavaClassPrefix supplies a mapping independently of the controller mark.
	JavaClassPrefix
	// JavaServletMapping supplies a servlet path unless a controller takes priority.
	JavaServletMapping
)

// JavaClassAnnotations lets both class walks recognize the same controller names.
var JavaClassAnnotations = declare(lang.Java, tagEntry, map[string]JavaClassAnnotation{
	"Controller": JavaController, "RestController": JavaRestController,
	javaRequestMapping: JavaClassPrefix, "WebServlet": JavaServletMapping,
})

// JavaServletHandler names a possible handler before the reader checks its signature.
type JavaServletHandler struct {
	// Verb is the HTTP method used in the route and report.
	Verb string
}

// JavaServletHandlers lists the verbs both readers of a saved report accept.
var JavaServletHandlers = declare(lang.Java, tagEntry, map[string]JavaServletHandler{
	"doGet": {Verb: "GET"}, "doPost": {Verb: "POST"},
})

// JavaInputAnnotation identifies a request field on a handler parameter.
type JavaInputAnnotation struct {
	// Part selects the source and the rule for an omitted key.
	Part string
}

// JavaInputAnnotations groups aliases that select the same part of the request.
var JavaInputAnnotations = declare(lang.Java, tagInput, map[string]JavaInputAnnotation{
	"RequestParam": {Part: "http.query"}, "QueryValue": {Part: "http.query"},
	"RequestHeader": {Part: "http.header"}, "Header": {Part: "http.header"},
})

const (
	// JavaLoggerSuffix keeps the package boundary for field types and owners.
	JavaLoggerSuffix = ".Logger"
	// JavaLoggerFactorySuffix joins a factory to the field's exact namespace.
	JavaLoggerFactorySuffix = ".LoggerFactory"
	// JavaLogManagerSuffix allows the manager in that same namespace.
	JavaLogManagerSuffix = ".LogManager"
)

// JavaLogMethod marks a method that needs a bound logger receiver.
type JavaLogMethod struct{}

// JavaLogMethods excludes the factory that establishes the receiver.
var JavaLogMethods = declare(lang.Java, tagLogging, map[string]JavaLogMethod{
	"debug": {}, "error": {}, "fine": {}, "info": {},
	"severe": {}, "trace": {}, "warn": {}, "warning": {},
})

// JavaLoggerFactory marks an initializer whose owner still needs to match.
type JavaLoggerFactory struct{}

// JavaLoggerFactories keeps the initializer separate from the later call.
var JavaLoggerFactories = declare(lang.Java, tagLogging, map[string]JavaLoggerFactory{
	"getLogger": {},
})

// JavaAnnotationElement identifies which caller can use a named argument.
// A key unknown to the reader has the zero value.
type JavaAnnotationElement uint8

const (
	// JavaDefaultElement supplies a value in all four annotation contexts.
	JavaDefaultElement JavaAnnotationElement = iota + 1
	// JavaPathElement supplies a method path or a class prefix.
	JavaPathElement
	// JavaNameElement supplies a request parameter or header key.
	JavaNameElement
	// JavaServletElement supplies the servlet path.
	JavaServletElement
)

// JavaAnnotationElements lets each caller accept its own alias alongside value.
var JavaAnnotationElements = declare(lang.Java, tagSetting, map[string]JavaAnnotationElement{
	"value": JavaDefaultElement, "path": JavaPathElement,
	"name": JavaNameElement, "urlPatterns": JavaServletElement,
})

const (
	// JavaServletAnnotationSuffix is removed from the resolved annotation package.
	JavaServletAnnotationSuffix = ".annotation"
	// JavaServletHTTPSegment joins the servlet namespace to a parameter type.
	JavaServletHTTPSegment = ".http."
)

const (
	// JavaSimpleString is the spelling that can name the implicitly available type.
	JavaSimpleString = "String"
	// JavaQualifiedString is the full type name used after resolution.
	JavaQualifiedString = "java.lang.String"
)

// JavaImplicitType supplies the qualified name for an unbound simple type.
type JavaImplicitType struct {
	// Qualified is empty when the reader has no implicit binding.
	Qualified string
}

// JavaImplicitTypes applies after the reader checks qualification, imports and shadows.
var JavaImplicitTypes = declare(lang.Java, tagNameResolution, map[string]JavaImplicitType{
	JavaSimpleString: {Qualified: JavaQualifiedString},
})

// JavaInterpreterFlag is the option shared by the comparison and the saved label.
const JavaInterpreterFlag = "-c"

// JavaInterpreter marks an exact first operand of the Java reader.
type JavaInterpreter struct{}

// JavaInterpreters lists the spellings the reader compares before looking at the option.
var JavaInterpreters = declare(lang.Java, TagCommand, map[string]JavaInterpreter{
	"sh": {}, "bash": {},
	"/bin/sh": {}, "/bin/bash": {},
	"/usr/bin/sh": {}, "/usr/bin/bash": {},
})
