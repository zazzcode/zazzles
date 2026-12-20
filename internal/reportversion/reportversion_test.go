package reportversion

import (
	"errors"
	"fmt"
	"testing"
)

// TestCheckMessages pins the one text both readers give for a report of
// another version or shared code rule.
func TestCheckMessages(t *testing.T) {
	const rescan = ": rescan the application with this build"
	for _, tc := range []struct {
		name, data, want string
	}{
		{"this build", `{"schema_version":4,"presentation_version":7,"uses":[]}`, ""},
		{"other schema", `{"schema_version":3,"presentation_version":7}`, "this report has schema_version 3; this build reads schema_version 4" + rescan},
		{"no schema", `{"presentation_version":7}`, "this report has no schema_version; this build reads schema_version 4" + rescan},
		{"other presentation", `{"schema_version":4,"presentation_version":6}`, "this report has presentation_version 6; this build reads presentation_version 7" + rescan},
		{"source schema integer", `{"schema_version":4,"presentation_version":7,"source_schema_version":2}`,
			"this report has source_schema_version 2; this build reads reports without source_schema_version" + rescan},
		{"source schema text", `{"schema_version":4,"presentation_version":7,"source_schema_version":"<b>"}`,
			"this report has source_schema_version; this build reads reports without source_schema_version" + rescan},
		{"source schema null", `{"schema_version":4,"presentation_version":7,"source_schema_version":null}`,
			"this report has source_schema_version; this build reads reports without source_schema_version" + rescan},
		{"nested marks are not the header", `{"schema_version":4,"presentation_version":7,"x":{"schema_version":3}}`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, err := ReadHeader([]byte(tc.data))
			if err != nil {
				t.Fatal(err)
			}
			err = Check(h)
			if got := fmt.Sprint(err); tc.want == "" && err != nil || tc.want != "" && got != tc.want {
				t.Fatalf("got %v, want %q", err, tc.want)
			}
			if tc.want != "" && !IsRescan(err) {
				t.Fatal("not a rescan error")
			}
		})
	}
	rule := CheckRule(2)
	if CheckRule(SharedCodeRule) != nil || rule == nil || rule.Error() != "shared code of this report was saved under rule 2; this build reads rule 3"+rescan || !IsRescan(fmt.Errorf("x: %w", rule)) {
		t.Fatalf("rule message %q", rule.Error())
	}
	if IsRescan(errors.New("other")) {
		t.Fatal("a plain error asks for a rescan")
	}
}

// TestReadHeaderRefuses: a repeated mark, a case alias and a non-integer
// schema mark are header errors, not a version.
func TestReadHeaderRefuses(t *testing.T) {
	for _, data := range []string{
		`{"schema_version":4,"schema_version":4,"presentation_version":7}`,
		`{"Schema_version":4,"schema_version":4,"presentation_version":7}`,
		`{"schema_version":"4","presentation_version":7}`,
		`{"schema_version":4,"presentation_version":7`,
	} {
		if _, err := ReadHeader([]byte(data)); err == nil {
			t.Errorf("%s: accepted", data)
		}
	}
}
