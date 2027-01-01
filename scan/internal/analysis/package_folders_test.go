package analysis_test

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestReadSavedPackageFolders(t *testing.T) {
	const base = `{"schema_version":4,"presentation_version":7,"uses":[]}`
	with := func(field string) []byte {
		return []byte(strings.Replace(base, `"uses":[]`, `"uses":[],"package_folders":`+field, 1))
	}

	for _, tc := range []struct {
		name string
		raw  []byte
		ok   bool
	}{
		{"absent (earlier build)", []byte(base), true},
		{"empty list", with(`[]`), true},
		{"root and subdirs sorted", with(`[".","api","frontend","packages/shared"]`), true},
		{"null", with(`null`), false},
		{"null element", with(`[null]`), false},
		{"unsorted", with(`["frontend","."]`), false},
		{"duplicate", with(`[".","."]`), false},
		{"empty string", with(`[""]`), false},
		{"leading slash", with(`["/frontend"]`), false},
		{"trailing slash", with(`["frontend/"]`), false},
		{"parent traversal", with(`["../outside"]`), false},
		{"dot segment", with(`["./frontend"]`), false},
		{"backslash", with(`["a\\b"]`), false},
		{"colon", with(`["a:b"]`), false},
		{"control char", with(`["a\nb"]`), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rep, err := analysis.ReadSaved(tc.raw)
			if (err == nil) != tc.ok {
				t.Fatalf("ReadSaved(%s): err = %v, want ok=%v", tc.name, err, tc.ok)
			}
			if tc.name == "absent (earlier build)" && rep.PackageFolders != nil {
				t.Fatalf("absent package_folders decoded as %#v, want nil", rep.PackageFolders)
			}
			if tc.name == "empty list" && (rep.PackageFolders == nil || len(rep.PackageFolders) != 0) {
				t.Fatalf("empty package_folders decoded as %#v, want empty non-nil slice", rep.PackageFolders)
			}
		})
	}
}
