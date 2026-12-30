package analysispacks

import (
	"github.com/zazzcode/zazzles/internal/scanreceipt"
	"github.com/zazzcode/zazzles/scan/internal/lang"
)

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
