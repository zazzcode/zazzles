package analysispacks

import "testing"

// TestJavaRequestLookupAllocatesNothing checks the zero row as well as a read.
func TestJavaRequestLookupAllocatesNothing(t *testing.T) {
	n := testing.AllocsPerRun(1000, func() {
		read, hit := JavaRequestMethods.Get("getParameter")
		missing, known := JavaRequestMethods.Get("GetParameter")
		if !hit || !read.Read || read.Returns != JavaRequestObject || known || missing.Read || missing.Returns != JavaRequestObject {
			t.Fatal("unexpected servlet request membership or return kind")
		}
	})
	if n != 0 {
		t.Errorf("request method lookups allocated %v times, want zero", n)
	}
}

// TestJavaCodeMethods pins both original bindings and the catalog library names.
func TestJavaCodeMethods(t *testing.T) {
	want := map[string]JavaCodeMethod{
		"eval": {
			Receiver:  "javax.script.ScriptEngine",
			Operation: "ScriptEngine.eval",
			Contract:  JavaScriptEngineContract,
			Kind:      "code_execution_candidate",
			Context:   "server",
		},
		"compileInline": {
			Receiver:  "com.github.jknack.handlebars.Handlebars",
			Operation: "Handlebars.compileInline",
			Contract:  JavaTemplateContract,
			Kind:      TemplateKind,
			Context:   "template_engine",
		},
	}
	for name, binding := range want {
		if row, ok := JavaCodeMethods.Get(name); !ok || row != binding {
			t.Errorf("%q got %+v, present %v, want %+v", name, row, ok, binding)
		}
		model := CodeContract(binding.Contract)
		if model == nil || model.Library != binding.Receiver {
			t.Errorf("%q got catalog entry %+v, want library %q", name, model, binding.Receiver)
		}
	}
	for _, name := range []string{"", "Eval", "compileinline", "ScriptEngine.eval", "Handlebars.compileInline"} {
		if row, ok := JavaCodeMethods.Get(name); ok || row != (JavaCodeMethod{}) {
			t.Errorf("%q got %+v, present %v, want no row", name, row, ok)
		}
	}
}

// TestJavaCodeLookupAllocatesNothing checks both fixed keys and a miss.
func TestJavaCodeLookupAllocatesNothing(t *testing.T) {
	hits := 0
	allocations := testing.AllocsPerRun(1000, func() {
		hits = 0
		for _, name := range []string{JavaEval, JavaCompileInline, "absent"} {
			if row, ok := JavaCodeMethods.Get(name); ok && row.Contract != "" {
				hits++
			}
		}
	})
	if hits != 2 || allocations != 0 {
		t.Errorf("got %d hits and %v allocations, want two hits and no allocations", hits, allocations)
	}
}

// TestJavaInstanceMethodNames pins each original receiver and operation independently.
func TestJavaInstanceMethodNames(t *testing.T) {
	outbound, ok := JavaOutboundMethods.Get("headForHeaders")
	if !ok || outbound.Receiver != "org.springframework.web.client.RestOperations" || outbound.Operation != "RestOperations.headForHeaders" {
		t.Errorf("outbound row %+v, present %v", outbound, ok)
	}
	decoder, ok := JavaDeserializationMethods.Get("fromXML")
	if !ok || decoder.Receiver != "com.thoughtworks.xstream.XStream" || decoder.Operation != "XStream.fromXML" {
		t.Errorf("decoder row %+v, present %v", decoder, ok)
	}
	redirect, ok := JavaRedirectMethods.Get("sendRedirect")
	if !ok || redirect.SimpleReceiver != "HttpServletResponse" || redirect.Operation != "HttpServletResponse.sendRedirect" {
		t.Errorf("redirect row %+v, present %v", redirect, ok)
	}
	if JavaServletResponse != "jakarta.servlet.http.HttpServletResponse" {
		t.Errorf("qualified response name %q", JavaServletResponse)
	}
	for _, name := range []string{"", "HeadForHeaders", "fromXml", "SendRedirect", "Redirect"} {
		if row, ok := JavaOutboundMethods.Get(name); ok || row != (JavaOutboundMethod{}) {
			t.Errorf("%q got outbound row %+v, present %v", name, row, ok)
		}
		if row, ok := JavaDeserializationMethods.Get(name); ok || row != (JavaDeserializationMethod{}) {
			t.Errorf("%q got decoder row %+v, present %v", name, row, ok)
		}
		if row, ok := JavaRedirectMethods.Get(name); ok || row != (JavaRedirectMethod{}) {
			t.Errorf("%q got redirect row %+v, present %v", name, row, ok)
		}
	}
}

// TestJavaInstanceLookupAllocatesNothing checks one hit and one miss per table.
func TestJavaInstanceLookupAllocatesNothing(t *testing.T) {
	correct := true
	allocations := testing.AllocsPerRun(1000, func() {
		_, client := JavaOutboundMethods.Get(JavaHeadForHeaders)
		_, decoder := JavaDeserializationMethods.Get(JavaFromXML)
		_, redirect := JavaRedirectMethods.Get(JavaSendRedirect)
		_, a := JavaOutboundMethods.Get("absent")
		_, b := JavaDeserializationMethods.Get("absent")
		_, c := JavaRedirectMethods.Get("absent")
		correct = correct && client && decoder && redirect && !a && !b && !c
	})
	if allocations != 0 || !correct {
		t.Errorf("got %v allocations and correct=%v, want zero allocations and all lookups correct", allocations, correct)
	}
}

// TestJavaStaticBindingNames pins the original command and file names and their supporting methods.
func TestJavaStaticBindingNames(t *testing.T) {
	command, ok := JavaCommandMethods.Get("exec")
	wantCommand := JavaCommandMethod{
		Receiver: "java.lang.Runtime", Getter: "getRuntime", Operation: "Runtime.exec",
	}
	if !ok || command != wantCommand {
		t.Errorf("command row %+v, present %v, want %+v", command, ok, wantCommand)
	}
	file, ok := JavaPathMethods.Get("readString")
	wantFile := JavaPathMethod{
		Class: "Files", FactoryClass: "Path", Factory: "of", Operation: "Files.readString",
	}
	if !ok || file != wantFile {
		t.Errorf("file row %+v, present %v, want %+v", file, ok, wantFile)
	}
	if JavaFilePackage != "java.nio.file" {
		t.Errorf("package %q, want java.nio.file", JavaFilePackage)
	}
	for _, name := range []string{"", "Exec", "readstring", "getRuntime", "of", "Runtime.exec", "Files.readString"} {
		if row, ok := JavaCommandMethods.Get(name); ok || row != (JavaCommandMethod{}) {
			t.Errorf("%q got command row %+v, present %v", name, row, ok)
		}
		if row, ok := JavaPathMethods.Get(name); ok || row != (JavaPathMethod{}) {
			t.Errorf("%q got file row %+v, present %v", name, row, ok)
		}
	}
}

// TestJavaStaticLookupAllocatesNothing checks one hit and one miss per table.
func TestJavaStaticLookupAllocatesNothing(t *testing.T) {
	correct := true
	allocations := testing.AllocsPerRun(1000, func() {
		_, command := JavaCommandMethods.Get(JavaExec)
		_, file := JavaPathMethods.Get(JavaReadString)
		_, wrongCommand := JavaCommandMethods.Get("Exec")
		_, wrongFile := JavaPathMethods.Get("readstring")
		correct = correct && command && file && !wrongCommand && !wrongFile
	})
	if allocations != 0 || !correct {
		t.Errorf("got %v allocations and correct=%v, want zero allocations and all lookups correct", allocations, correct)
	}
}

// TestJavaObjectMethodLookupAllocatesNothing covers both outcomes because
// most names in a class will miss the inherited set.
func TestJavaObjectMethodLookupAllocatesNothing(t *testing.T) {
	n := testing.AllocsPerRun(1000, func() {
		_, hit := JavaObjectMethods.Get("equals")
		_, miss := JavaObjectMethods.Get("Equals")
		if !hit || miss {
			t.Fatal("incorrect inherited name membership")
		}
	})
	if n != 0 {
		t.Errorf("lookups allocated %g times", n)
	}
}

// TestJavaEntryLookup checks the payload and presence independently.
// A recognized but unsupported annotation must differ from a miss.
func TestJavaEntryLookup(t *testing.T) {
	for _, tc := range []struct {
		name, verb string
		known      bool
	}{
		{"Get", "GET", true}, {"GetMapping", "GET", true},
		{"Post", "POST", true}, {"PostMapping", "POST", true},
		{"Put", "", true}, {"PutMapping", "", true},
		{"Patch", "", true}, {"PatchMapping", "", true},
		{"Delete", "", true}, {"DeleteMapping", "", true},
		{"RequestMapping", "", true},
		{"RequestMarking", "", false}, {"get", "", false}, {"Pux", "", false},
		{"web.Get", "", false}, {"Controller", "", false}, {"", "", false},
	} {
		row, ok := JavaHandlerAnnotations.Get(tc.name)
		if row.Verb != tc.verb || ok != tc.known {
			t.Errorf("handler %q gave %q, %t", tc.name, row.Verb, ok)
		}
	}
	for name, expected := range map[string]JavaClassAnnotation{
		"Controller": JavaController, "RestController": JavaRestController,
		"WebServlet": JavaServletMapping, "RequestMapping": JavaClassPrefix,
		"controller": 0, "RequestMarking": 0, "Get": 0, "": 0,
	} {
		if got, ok := JavaClassAnnotations.Get(name); got != expected || ok != (expected != 0) {
			t.Errorf("class %q gave %d, %t", name, got, ok)
		}
	}
	for name, expected := range map[string]string{
		"doGet": "GET", "doPost": "POST", "doPut": "", "DoGet": "", "Get": "", "": "",
	} {
		if got, ok := JavaServletHandlers.Get(name); got.Verb != expected || ok != (expected != "") {
			t.Errorf("servlet %q gave %q, %t", name, got.Verb, ok)
		}
	}
	if JavaServletRequestClass != "HttpServletRequest" {
		t.Errorf("unexpected request %q", JavaServletRequestClass)
	}
	for name, expected := range map[string]string{
		"RequestParam": "http.query", "QueryValue": "http.query",
		"RequestHeader": "http.header", "Header": "http.header",
		"header": "", "RequestValue": "", "Get": "", "": "",
	} {
		if got, ok := JavaInputAnnotations.Get(name); got.Part != expected || ok != (expected != "") {
			t.Errorf("input %q gave %q, %t", name, got.Part, ok)
		}
	}
}

// TestJavaEntryLookupAllocatesNothing exercises the separate readers,
// including the recognized annotation without a verb.
func TestJavaEntryLookupAllocatesNothing(t *testing.T) {
	hits := 0
	n := testing.AllocsPerRun(1000, func() {
		hits = 0
		for _, key := range [...]string{"Get", "Put", "Controller", "doGet", "QueryValue", "Missing"} {
			if _, ok := JavaHandlerAnnotations.Get(key); ok {
				hits++
			}
			if _, ok := JavaClassAnnotations.Get(key); ok {
				hits++
			}
			if _, ok := JavaServletHandlers.Get(key); ok {
				hits++
			}
			if _, ok := JavaInputAnnotations.Get(key); ok {
				hits++
			}
		}
	})
	if n != 0 || hits != 5 {
		t.Errorf("entry lookups had %d hits and %g allocations", hits, n)
	}
}

// TestJavaLogLookupAllocatesNothing covers both roles on the same input.
// Their spelling constants also need a check outside the registry.
func TestJavaLogLookupAllocatesNothing(t *testing.T) {
	if JavaLoggerSuffix != ".Logger" || JavaLoggerFactorySuffix != ".LoggerFactory" || JavaLogManagerSuffix != ".LogManager" {
		t.Fatalf("unexpected suffixes %q %q %q", JavaLoggerSuffix, JavaLoggerFactorySuffix, JavaLogManagerSuffix)
	}
	for _, tc := range []struct {
		name            string
		method, factory bool
	}{
		{"debug", true, false}, {"error", true, false}, {"fine", true, false}, {"info", true, false},
		{"severe", true, false}, {"trace", true, false}, {"warn", true, false}, {"warning", true, false},
		{"getLogger", false, true}, {"GetLogger", false, false}, {"INFO", false, false},
		{"getLoggex", false, false}, {"infx", false, false}, {"", false, false},
	} {
		var method, factory bool
		n := testing.AllocsPerRun(1000, func() {
			_, method = JavaLogMethods.Get(tc.name)
			_, factory = JavaLoggerFactories.Get(tc.name)
		})
		if method != tc.method || factory != tc.factory || n != 0 {
			t.Errorf("%q method %t factory %t allocations %g", tc.name, method, factory, n)
		}
	}
}

// TestJavaAnnotationElements checks distinct meanings independently of
// the reader. Two aliases must never collapse into the same value.
func TestJavaAnnotationElements(t *testing.T) {
	if JavaServletAnnotationSuffix != ".annotation" || JavaServletHTTPSegment != ".http." {
		t.Fatalf("unexpected servlet fragments %q and %q", JavaServletAnnotationSuffix, JavaServletHTTPSegment)
	}
	distinct := map[JavaAnnotationElement]bool{0: true}
	for _, tc := range []struct {
		key  string
		want JavaAnnotationElement
	}{
		{"value", JavaDefaultElement}, {"name", JavaNameElement}, {"path", JavaPathElement}, {"urlPatterns", JavaServletElement},
		{"Value", 0}, {"Name", 0}, {"paths", 0}, {"urlPattern", 0}, {"", 0},
	} {
		var got JavaAnnotationElement
		var found bool
		n := testing.AllocsPerRun(1000, func() { got, found = JavaAnnotationElements.Get(tc.key) })
		if n != 0 || got != tc.want || found != (tc.want != 0) {
			t.Errorf("%q got %v %t allocations %g, want %v", tc.key, got, found, n, tc.want)
		}
		if found {
			if distinct[got] {
				t.Errorf("repeated or zero element for %q", tc.key)
			}
			distinct[got] = true
		}
	}
	if len(distinct) != 5 {
		t.Errorf("want four distinct nonzero elements, got %v", distinct)
	}
}

// TestJavaImplicitTypes distinguishes a simple key from a qualified
// answer. The dotted input is handled by the reader before this lookup.
func TestJavaImplicitTypes(t *testing.T) {
	if JavaSimpleString != "String" || JavaQualifiedString != "java.lang.String" {
		t.Fatal(JavaSimpleString, JavaQualifiedString)
	}
	for _, tc := range []struct{ key, expected string }{
		{"String", "java.lang.String"},
		{"java.lang.String", ""},
		{"Strung", ""},
		{"string", ""},
		{"StringBuilder", ""},
		{"", ""},
	} {
		var value JavaImplicitType
		var ok bool
		allocs := testing.AllocsPerRun(1000, func() { value, ok = JavaImplicitTypes.Get(tc.key) })
		if allocs != 0 || value.Qualified != tc.expected || ok != (tc.expected != "") {
			t.Errorf("lookup of %q got %q %t and %g allocations, want %q", tc.key, value.Qualified, ok, allocs, tc.expected)
		}
	}
}

// TestJavaInterpreters checks the six independent spellings, the option
// and the spelling changes that keep a lookup from matching.
func TestJavaInterpreters(t *testing.T) {
	if JavaInterpreterFlag != "-c" {
		t.Fatal(JavaInterpreterFlag)
	}
	for _, tc := range []struct {
		name string
		hit  bool
	}{
		{"sh", true}, {"bash", true}, {"/bin/sh", true}, {"/bin/bash", true}, {"/usr/bin/sh", true}, {"/usr/bin/bash", true},
		{"", false}, {"-c", false}, {"Sh", false}, {"base", false}, {"bin/sh", false}, {"/bin/basH", false}, {"/usr/bin/sh ", false}, {"/usr/bin/baSh", false},
	} {
		var row JavaInterpreter
		var ok bool
		allocs := testing.AllocsPerRun(1000, func() { row, ok = JavaInterpreters.Get(tc.name) })
		if allocs != 0 || ok != tc.hit || row != (JavaInterpreter{}) {
			t.Errorf("lookup %q returned %+v, %t, %g allocations, want hit %t", tc.name, row, ok, allocs, tc.hit)
		}
	}
}
