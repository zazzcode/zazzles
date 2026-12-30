package analysispacks

import "github.com/zazzcode/zazzles/scan/internal/lang"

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
