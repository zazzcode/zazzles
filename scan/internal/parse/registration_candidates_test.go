package parse

import "testing"

// TestSupportFiles is 06c.5, the rule alone: a file of tests is test support, and so is a
// file that files of tests import and no other file does. A file that no file imports, or
// that one file of the application imports, is not.
func TestSupportFiles(t *testing.T) {
	tests := map[string]bool{"tests/a.test.js": true, "tests/b.test.js": true}
	importers := map[string][]string{
		"support/fake.js": {"tests/a.test.js", "tests/b.test.js"},
		"lib/live.js":     {"tests/a.test.js", "main.js"},
	}
	s := supportFiles{test: func(f string) bool { return tests[f] }, importers: func(f string) []string { return importers[f] }}
	for file, want := range map[string]bool{"tests/a.test.js": true, "support/fake.js": true, "lib/live.js": false, "main.js": false} {
		if got := s.of(file); got != want {
			t.Errorf("%s: %v, want %v", file, got, want)
		}
	}
	none := supportFiles{test: func(f string) bool { return tests[f] }}
	if none.of("support/fake.js") {
		t.Error("without importers a file is test support")
	}
}
