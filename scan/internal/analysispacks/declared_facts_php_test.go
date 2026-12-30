package analysispacks

import "testing"

func TestPHPContentLookupAllocatesNothing(t *testing.T) {
	names := []string{"array_shift", "json_decode", "base64_decode", "base64_encode", "addslashes", "strrpos", "JSON_DECODE", "other", ""}
	hits := 0
	allocations := testing.AllocsPerRun(1000, func() {
		hits = 0
		for _, name := range names {
			if _, ok := PHPContentEffects.Get(name); ok {
				hits++
			}
		}
	})
	if allocations != 0 || hits != 6 {
		t.Fatalf("got %g allocations and %d hits, want zero allocations and six hits", allocations, hits)
	}
}

// The reader combines these tables into a single call index. A duplicate
// would silently replace the facts of the previous row.
func TestPHPBuiltinNames(t *testing.T) {
	seen := map[string]bool{}
	for _, names := range [][]string{
		PHPDigestCalls.Names(), PHPNumberResults.Names(),
		PHPCommandCalls.Names(), PHPContentEffects.Names(), PHPOutputTransforms.Names(),
		PHPShellQuotes.Names(), PHPValidators.Names(), PHPStringTransforms.Names(),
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

func TestPHPNumberLookupAllocatesNothing(t *testing.T) {
	names := []string{"intval", "strlen", "count", "COUNT", "unknown", ""}
	found := 0
	allocations := testing.AllocsPerRun(1000, func() {
		found = 0
		for _, name := range names {
			if _, ok := PHPNumberResults.Get(name); ok {
				found++
			}
		}
	})
	if allocations != 0 || found != 3 {
		t.Fatalf("got %g allocations and %d hits, want zero allocations and three hits", allocations, found)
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

func TestPHPDigestLookupAllocatesNothing(t *testing.T) {
	names := []string{"md5", "sha1", "hash", "hash_hmac", "crc32", "password_hash", "MD5", "other_hash", ""}
	hits := 0
	allocations := testing.AllocsPerRun(1000, func() {
		hits = 0
		for _, name := range names {
			if _, ok := PHPDigestCalls.Get(name); ok {
				hits++
			}
		}
	})
	if allocations != 0 || hits != 6 {
		t.Fatalf("got %g allocations and %d hits, want zero allocations and six hits", allocations, hits)
	}
}

func TestPHPStringLookupAllocatesNothing(t *testing.T) {
	names := []string{"trim", "number_format", "strip_whitespace", "TRIM", "trimmed", ""}
	found := 0
	allocations := testing.AllocsPerRun(1000, func() {
		found = 0
		for _, name := range names {
			if _, ok := PHPStringTransforms.Get(name); ok {
				found++
			}
		}
	})
	if allocations != 0 || found != 3 {
		t.Fatalf("got %g allocations and %d hits, want zero allocations and three hits", allocations, found)
	}
}
