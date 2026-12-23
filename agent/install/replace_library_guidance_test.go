package main

import "testing"

// TestInstallReplaceLibrary holds the order in which a package without a safe
// version is replaced, its limits and when the work is not started.
func TestInstallReplaceLibrary(t *testing.T) {
	eachInstalledCopy(t, func(t *testing.T, read func(string) string) {
		choice := guidanceSection(t, "substitution.md", read("substitution.md"), "Choose the replacement")
		assertOrder(t, "Choose the replacement", flat(choice), "list what the application really uses", "first choice: replace the used part in the application",
			"what the language or platform offers", "one file with some straightforward functions, under 500 lines",
			"second choice: another maintained package", "users notice no difference", "compare old and new on the same input", "hostile input",
			"never write own code for encryption, sign-in, sessions, cleaning html or parsing untrusted data", "never copy the package's source",
			"a draft of its own", "\"option a\" and \"option b\"", "do not do the work", "\"not fixed, and why\"", "[required follow-up]")
		assertPhrases(t, "substitution.md", read("substitution.md"), "[parent cannot be upgraded or removed]")
		for _, name := range []string{"strategy.md", "dependencies.md"} {
			assertPhrases(t, name, read(name), "(substitution.md#choose-the-replacement)")
		}
		assertPhrases(t, "stack.md", read("stack.md"), `"merge only one" in both`)
	})
}
