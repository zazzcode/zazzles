package langjava

import "github.com/zazzcode/zazzles/scan/internal/analysispacks"

// Only the inline compiler takes template source. Resource names and render
// data have different roles even when they come from the same request.
var templateBinding = codeBinding{
	receiver:  "com.github.jknack.handlebars.Handlebars",
	operation: "Handlebars.compileInline",
	contract:  analysispacks.JavaTemplateContract,
	kind:      analysispacks.TemplateKind,
	context:   "template_engine",
}
