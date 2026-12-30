package langphp

import (
	"slices"
	"testing"
)

// The startup list, path reader and helper summaries use different subsets.
func TestPHPDeclaredFileCalls(t *testing.T) {
	for _, tc := range []struct {
		name, role  string
		slots       []string
		summaryArgs int
	}{
		{"file_get_contents", "read", []string{"path"}, 1},
		{"fopen", "read", []string{"path", "option"}, 0},
		{"readfile", "read", []string{"path"}, 1},
		{"file", "read", []string{"path"}, 1},
		{"file_put_contents", "write", []string{"path", "content"}, 2},
		{"unlink", "delete", []string{"path"}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if !phpDangerousNames[tc.name] {
				t.Error("missing from function selection")
			}
			if got := phpPathSlots(tc.name); !slices.Equal(got, tc.slots) {
				t.Errorf("slots %q, want %q", got, tc.slots)
			}
			if got := phpPathRole(tc.name); got != tc.role {
				t.Errorf("role %q, want %q", got, tc.role)
			}
			family := ""
			if tc.summaryArgs > 0 {
				family = "path"
			}
			if got := phpWitnessSinkFamily(tc.name); got != family {
				t.Errorf("summary family %q, want %q", got, family)
			}
			if ok, min, max := phpWitnessBuiltin(tc.name); ok != (tc.summaryArgs > 0) || min != tc.summaryArgs || max != tc.summaryArgs {
				t.Errorf("summary %v, arguments %d to %d, want %d", ok, min, max, tc.summaryArgs)
			}
		})
	}
}

func TestPHPDeclaredFileMisses(t *testing.T) {
	for _, name := range []string{"FILE", "\\file", "other\\unlink", "read_file", "files", ""} {
		if phpDangerousNames[name] || phpWitnessSinkFamily(name) != "" {
			t.Errorf("unexpected bare name %q", name)
		}
		if ok, min, max := phpWitnessBuiltin(name); ok || min != 0 || max != 0 {
			t.Errorf("summary of %q, arguments %d to %d", name, min, max)
		}
	}
	// This neighbor remains in the selection list only.
	if !phpDangerousNames["copy"] || phpWitnessSinkFamily("copy") != "" {
		t.Error("changed selection or summary family of copy")
	}
	if ok, _, _ := phpWitnessBuiltin("copy"); ok {
		t.Error("unexpected copy summary")
	}
}

func BenchmarkPHPFileNames(b *testing.B) {
	names := [...]string{"file_get_contents", "fopen", "readfile", "file", "file_put_contents", "unlink", "FILE", "read_file"}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		name := names[i%len(names)]
		_ = phpDangerousNames[name]
		phpWitnessSinkFamily(name)
		phpWitnessBuiltin(name)
	}
}
