package analysispacks

import "testing"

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
