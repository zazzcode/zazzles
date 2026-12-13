package analysis

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestInputDrift(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "source.js")
	r := NewInputRecorder(root)
	if _, err := r.ReadFile(path, "source"); !os.IsNotExist(err) {
		t.Fatalf("expected initially missing input: %v", err)
	}
	writeInputFixture(t, path, "const value = 1;\n")
	if _, err := r.ReadFile(path, "source"); err != nil {
		t.Fatal(err)
	}
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	during := []byte("const value = 2;\n")
	writeInputFixture(t, path, string(during))
	if err := os.Chtimes(path, before.ModTime(), before.ModTime()); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if SameInputFile(before, after) {
		t.Fatal("same-length rewrite with restored mtime escaped metadata check")
	}
	r.ObserveRead(path, "source", during, before, after)
	writeInputFixture(t, path, "const value = 1;\n")
	if _, err := r.ReadFile(path, "source"); err != nil {
		t.Fatal(err)
	}
	r.ObserveDirectory(".", "directory", []InputDirectoryEntry{{Name: "source.js", Type: "file"}})
	r.ObserveDirectory(".", "directory", []InputDirectoryEntry{{Name: "other.js", Type: "file"}})
	s := r.Snapshot()
	if len(s.Inputs) != 3 || !slices.Contains(s.Limits, "input_changed") ||
		!slices.Contains(s.Limits, "input_changed_during_read") || len(s.RootChildren) != 1 || s.RootChildren[0].Name != "source.js" {
		t.Fatalf("drift observations lost: %+v", s)
	}
	for _, v := range s.Inputs {
		if v.Path != "source.js" {
			t.Fatalf("exported path is not target-relative: %q", v.Path)
		}
		if v.State == "missing" && (v.SHA256 != nil || v.Bytes != nil) {
			t.Fatal("missing observation gained byte identity")
		}
	}
}

func TestInputPathCollisionAndAlias(t *testing.T) {
	cwd, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}
	decoy := NewInputRecorder("app")
	decoy.Observe("app/app/file.js", "source", []byte("synthetic"))
	observed := decoy.Snapshot()
	if len(observed.Inputs) != 1 || observed.Inputs[0].Path != "app/app/file.js" {
		t.Fatalf("target-relative path confused with scan-root prefix %q: %+v", filepath.Join(cwd, "app"), observed.Inputs)
	}
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "physical")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "nested"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("physical", filepath.Join(root, "alias")); err != nil {
		t.Fatal(err)
	}
	writeInputFixture(t, filepath.Join(dir, "nested", "x.js"), "synthetic")
	r := NewInputRecorder(root)
	r.ObserveDirectoryAlias("alias/nested")
	if data, err := r.ReadFile(filepath.Join(root, "alias", "nested", "x.js"), "source"); err != nil || string(data) != "synthetic" {
		t.Fatalf("legacy read changed: %q (%v)", data, err)
	}
	set := r.Snapshot()
	if len(set.Inputs) != 1 || set.Inputs[0].Path != "alias/nested/x.js" || set.Inputs[0].State != "changed" ||
		!slices.Contains(set.Limits, "input_path_alias_unverified") {
		t.Fatalf("alias not held: %+v", set)
	}
}

func writeInputFixture(t *testing.T, path, value string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(value), 0600); err != nil {
		t.Fatal(fmt.Errorf("write input fixture: %w", err))
	}
}

func TestInputTypeProbeDriftIsIndependentOfObservationOrder(t *testing.T) {
	const path = "bin"
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	probeDirectory := func(r *InputRecorder) {
		r.ObserveFailure(path, "directory", "partial", "path_type_directory")
	}
	observeUnreadable := func(r *InputRecorder) {
		r.ObserveFailure(path, "source", "unreadable", "input_unreadable")
	}
	probeNonDirectory := func(r *InputRecorder) {
		r.ObserveFailure(path, "directory", "partial", "path_type_nondirectory")
	}
	cases := []struct {
		name  string
		order []func(*InputRecorder)
	}{
		{"directory-unreadable-nondirectory", []func(*InputRecorder){probeDirectory, observeUnreadable, probeNonDirectory}},
		{"directory-nondirectory-unreadable", []func(*InputRecorder){probeDirectory, probeNonDirectory, observeUnreadable}},
		{"unreadable-directory-nondirectory", []func(*InputRecorder){observeUnreadable, probeDirectory, probeNonDirectory}},
		{"unreadable-nondirectory-directory", []func(*InputRecorder){observeUnreadable, probeNonDirectory, probeDirectory}},
		{"nondirectory-directory-unreadable", []func(*InputRecorder){probeNonDirectory, probeDirectory, observeUnreadable}},
		{"nondirectory-unreadable-directory", []func(*InputRecorder){probeNonDirectory, observeUnreadable, probeDirectory}},
	}
	required := []string{"input_changed", "input_partial", "input_unreadable", "path_type_directory", "path_type_nondirectory"}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := NewInputRecorder(root)
			for _, observe := range tc.order {
				observe(r)
			}
			result := r.Snapshot()
			if len(result.Inputs) != 3 || !slices.Equal(result.Limits, required) {
				t.Fatalf("want three observations and limits %v, got %d and %v", required, len(result.Inputs), result.Limits)
			}
		})
	}
}

func TestRunInputReferenceCeiling(t *testing.T) {
	// Five scalar scope references plus one input and one exclusion record.
	const body = `,"target":{"inputs":[{}]},"scope":{"requested":{"check_ids":["q"]},"applied":{"check_ids":["a"],"eligible_entries":["e","s"],"selected_entries":[%s],"exclusions":[{}]}}}`
	for _, tc := range []struct {
		name     string
		data     string
		wireOnly bool
		seed     int
		want     string
	}{
		{"at-cap", `{"schema":"zazzles.scan.run/v1"` + fmt.Sprintf(body, `"e"`), false, savedMaxReferences - 7, ""},
		{"one-over", `{"schema":"zazzles.scan.run/v1"` + fmt.Sprintf(body, `"e","s"`), false, savedMaxReferences - 7, "size_limit"},
		{"early-type-error", `{"schema":2` + fmt.Sprintf(body, `"e","s"`), false, savedMaxReferences - 7, "invalid_schema"},
		{"wire-pass-keeps-accounting", `{"schema":2` + fmt.Sprintf(body, `"e","s"`), true, savedMaxReferences - 7, "size_limit"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if len(tc.data) >= RunManifestMaxBytes {
				t.Fatal("test data exceeds the manifest byte ceiling")
			}
			r := savedWireReader{
				decoder: json.NewDecoder(strings.NewReader(tc.data)), fields: map[reflect.Type]map[string]savedWireField{},
				references: tc.seed, wireOnly: tc.wireOnly,
			}
			r.decoder.UseNumber()
			err := r.value("$", reflect.TypeFor[RunManifest](), 1, true)
			if tc.want == "" {
				if err != nil || r.references != savedMaxReferences {
					t.Fatalf("expected exactly %d accounted references, got %d with error %v", savedMaxReferences, r.references, err)
				}
			} else if err == nil || runTokenFailure(err) != tc.want {
				t.Fatalf("expected %s, got %v", tc.want, err)
			}
		})
	}
}

func TestRunInputReferenceNamesStayOpaqueInStandaloneFindings(t *testing.T) {
	const data = `{"schema_version":4,"presentation_version":7,"uses":[],"check_ids":["q"],"eligible_entries":["e"],"selected_entries":["s"]}`
	r := savedWireReader{
		decoder: json.NewDecoder(strings.NewReader(data)), fields: map[reflect.Type]map[string]savedWireField{},
		references: savedMaxReferences,
	}
	r.decoder.UseNumber()
	if err := r.value("$", savedReportType, 1, true); err != nil || r.references != savedMaxReferences {
		t.Fatalf("standalone extensions consumed references: %d, error %v", r.references, err)
	}
}
