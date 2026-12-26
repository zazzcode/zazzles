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
