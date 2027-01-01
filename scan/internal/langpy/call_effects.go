package langpy

import (
	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// containerWrite applies the container_write effect: a local, module-stable list
// receiver gains the stored argument's dependencies, and the call returns None.
func (f *pythonFlow) containerWrite(call, object *sitter.Node, method string, receiver pythonValue, values []pythonValue) (pythonValue, bool) {
	arg, ok := analysispacks.PythonStoredArguments.Get(method)
	if !ok || object == nil || object.Kind() != "identifier" || len(values) != arg.Index+1 {
		return pythonValue{}, false
	}
	name := pyText(f.module, object)
	if _, local := f.env[name]; !local || !f.module.bindingIndex().list(name) {
		return pythonValue{}, false
	}
	f.env[name] = pyCombine(receiver, f.keepLate(values[arg.Index]))
	return pythonValue{}, true
}
