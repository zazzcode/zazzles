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
			"a draft of its own", "\"option a\" and \"option b\"", "do not do the work when neither choice fits: own code is not allowed", "\"not fixed, and why\"", "[required follow-up]")
		assertPhrases(t, "substitution.md", read("substitution.md"), "[parent cannot be upgraded or removed]", "the package to replace is then the parent")
		for _, name := range []string{"strategy.md", "dependencies.md"} {
			assertPhrases(t, name, read(name), "(substitution.md#choose-the-replacement)")
		}
		followUp := guidanceSection(t, "behavior.md", read("behavior.md"), "Required follow-up")
		assertPhrases(t, "behavior.md", followUp, "[replacement that was not started](substitution.md#choose-the-replacement)", "does not start a replacement that was left out")
		assertPhrases(t, "sources.md", read("sources.md"), "do not start a [replacement that was left out]")
		assertPhrases(t, "stack.md", read("stack.md"), `"merge only one" in both`)
	})
}
