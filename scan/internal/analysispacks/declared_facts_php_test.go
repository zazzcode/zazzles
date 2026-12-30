package analysispacks

import "testing"

// The reader dispatches each name through the call index or a switch.
// A duplicate could hide the facts of an earlier row or switch arm.
func TestPHPBuiltinNames(t *testing.T) {
	seen := map[string]bool{}
	for _, names := range [][]string{
		PHPCommandCalls.Names(), PHPOutputTransforms.Names(), PHPShellQuotes.Names(), PHPValidators.Names(),
		PHPFileCalls.Names(),
	} {
		for _, name := range names {
			if seen[name] {
				t.Errorf("two call rows for %q", name)
			}
			seen[name] = true
		}
	}
	if _, ok := PHPCommandCalls.Get(PHPShellExec); !ok {
		t.Error("the operation for backticks has no process row")
	}
}

func TestPHPLookupAllocatesNothing(t *testing.T) {
	names := []string{"exec", "strip_tags", "escapeshellarg", "is_array", "unknown", ""}
	found := 0
	allocations := testing.AllocsPerRun(1000, func() {
		found = 0
		for _, name := range names {
			if _, ok := PHPCommandCalls.Get(name); ok {
				found++
			}
			if _, ok := PHPOutputTransforms.Get(name); ok {
				found++
			}
			if _, ok := PHPShellQuotes.Get(name); ok {
				found++
			}
			if _, ok := PHPValidators.Get(name); ok {
				found++
			}
		}
	})
	if allocations != 0 || found != 4 {
		t.Fatalf("got %g allocations and %d hits, want zero allocations and four hits", allocations, found)
	}
}

func TestPHPFileLookupAllocatesNothing(t *testing.T) {
	names := []string{"file_get_contents", "fopen", "readfile", "file", "file_put_contents", "unlink", "FILE", "read_file", "copy", ""}
	found := 0
	allocations := testing.AllocsPerRun(1000, func() {
		found = 0
		for _, name := range names {
			if _, ok := PHPFileCalls.Get(name); ok {
				found++
			}
		}
	})
	if allocations != 0 || found != 6 {
		t.Fatalf("got %g allocations and %d hits, want zero allocations and six hits", allocations, found)
	}
}
