package scanreceipt

import (
	"path"
	"strings"
)

// Both readers validate the same source, operation and API association,
// including standalone reports without a manifest.
const (
	JavaRuntimeVector  = "java-runtime-vector-v1"
	JavaRuntimeLibrary = "java.lang.Runtime"
)

// CommandBinding checks Java-specific provenance. Other bindings retain
// their existing validation rules.
func CommandBinding(file, operation, contract, api, library string) bool {
	java := strings.EqualFold(path.Ext(file), ".java")
	if !java {
		return contract != JavaRuntimeVector && api != JavaRuntimeVector && library != JavaRuntimeLibrary
	}
	return operation == "Runtime.exec" && contract == JavaRuntimeVector && api == JavaRuntimeVector && library == JavaRuntimeLibrary
}

// JavaCommandOperands pairs each vector position with its source inside the
// launch. Prior calls and fixed helper actuals can separate adjacent items.
func JavaCommandOperands(sink Site, contextCount, operandCount int, site func(int) Site, references func(int) []int) bool {
	position, end := 0, sink.Start
	for i := range contextCount {
		item := site(i)
		if item.Kind != "command_operand" {
			continue
		}
		if position >= operandCount || !sink.contains(item) || item.Start < end {
			return false
		}
		refs := references(position)
		if len(refs) == 0 || refs[0] != i {
			return false
		}
		if len(refs) > 1 && (len(refs) != 2 || refs[1] != i+1 || refs[1] >= contextCount || site(refs[1]).Kind != "argument") {
			return false
		}
		position++
		end = item.End
	}
	return position > 0 && position == operandCount
}
