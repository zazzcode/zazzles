package codescan

import (
	"slices"
	"testing"
)

func TestSavedPackageFolders(t *testing.T) {
	raw := sharedCodeCapture(t, "js")
	set := func(v any) func(map[string]any) {
		return func(r map[string]any) { r["package_folders"] = v }
	}
	for _, tc := range []struct {
		name string
		edit func(map[string]any)
		ok   bool
		want []string
	}{
		{"report of an earlier build", func(r map[string]any) { delete(r, "package_folders") }, true, nil},
		{"empty list", set([]any{}), true, []string{}},
		{"root and subdirs sorted", set([]any{".", "api", "frontend", "packages/shared"}), true, []string{".", "api", "frontend", "packages/shared"}},
		{"null", set(nil), false, nil},
		{"null element", set([]any{nil}), false, nil},
		{"unsorted", set([]any{"frontend", "."}), false, nil},
		{"duplicate", set([]any{".", "."}), false, nil},
		{"empty string", set([]any{""}), false, nil},
		{"leading slash", set([]any{"/frontend"}), false, nil},
		{"trailing slash", set([]any{"frontend/"}), false, nil},
		{"parent traversal", set([]any{"../outside"}), false, nil},
		{"dot segment", set([]any{"./frontend"}), false, nil},
		{"backslash", set([]any{`a\b`}), false, nil},
		{"colon", set([]any{"a:b"}), false, nil},
		{"control char", set([]any{"a\nb"}), false, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rep, err := readSharedCodeReport(editSharedCode(t, raw, tc.edit))
			if (err == nil) != tc.ok {
				t.Fatalf("readSharedCodeReport(%s): err = %v, want ok=%v", tc.name, err, tc.ok)
			}
			if !tc.ok {
				return
			}
			if tc.want == nil && rep.PackageFolders != nil {
				t.Fatalf("PackageFolders = %#v, want nil", rep.PackageFolders)
			}
			if tc.want != nil && (rep.PackageFolders == nil || !slices.Equal(rep.PackageFolders, tc.want)) {
				t.Fatalf("PackageFolders = %#v, want %#v", rep.PackageFolders, tc.want)
			}
		})
	}
}
