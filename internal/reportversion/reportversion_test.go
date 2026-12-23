package reportversion

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"reflect"
	"testing"
	"testing/iotest"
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
		{"this rule", `{"schema_version":4,"presentation_version":7,"shared_code":{"version":5,"places":[]}}`, ""},
		{"rule 4, before the cards of registered functions", `{"schema_version":4,"presentation_version":7,"shared_code":{"version":4,"places":[]}}`,
			"shared code of this report was saved under rule 4; this build reads rule 5" + rescan},
		{"rule 3, before the registered functions", `{"schema_version":4,"presentation_version":7,"shared_code":{"version":3,"places":[]}}`,
			"shared code of this report was saved under rule 3; this build reads rule 5" + rescan},
		{"no shared code", `{"schema_version":4,"presentation_version":7,"shared_code":null}`, ""},
		{"rule 2 with its own count names", `{"schema_version":4,"presentation_version":7,"shared_code":{"places":[{"counts":{"entries":2,"entries_with_finding":1,"findings":1}}],"version":2}}`,
			"shared code of this report was saved under rule 2; this build reads rule 5" + rescan},
		{"rule 6", `{"shared_code": { "version" : 6 }, "schema_version":4,"presentation_version":7}`,
			"shared code of this report was saved under rule 6; this build reads rule 5" + rescan},
		{"no rule number", `{"schema_version":4,"presentation_version":7,"shared_code":{"places":[]}}`,
			"shared code of this report was saved without a rule number; this build reads rule 5" + rescan},
		{"a version below shared_code is not the rule", `{"schema_version":4,"presentation_version":7,"shared_code":{"places":[{"version":2}],"version":5}}`, ""},
		{"the schema comes before the rule", `{"schema_version":3,"presentation_version":7,"shared_code":{"version":2}}`,
			"this report has schema_version 3; this build reads schema_version 4" + rescan},
		{"the presentation comes before the rule", `{"schema_version":4,"presentation_version":6,"shared_code":{"version":2}}`,
			"this report has presentation_version 6; this build reads presentation_version 7" + rescan},
		{"shared code that is no object has no rule", `{"schema_version":4,"presentation_version":7,"shared_code":[{"version":2}]}`, ""},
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
	if CheckRule(SharedCodeRule) != nil || rule == nil || rule.Error() != "shared code of this report was saved under rule 2; this build reads rule 5"+rescan || !IsRescan(fmt.Errorf("x: %w", rule)) {
		t.Fatalf("rule message %q", rule.Error())
	}
	if h, err := ReadHeader([]byte(`{"shared_code":{"version":null}}`)); err == nil || IsRescan(err) || h.SharedCodeRule != nil {
		t.Fatalf("a null rule number: %v", err)
	}
	if IsRescan(errors.New("other")) {
		t.Fatal("a plain error asks for a rescan")
	}
}

// TestReadHeaderRefuses: a repeated mark, a case alias and a non-integer
// schema or shared code mark, null included, are header errors, not a
// version.
func TestReadHeaderRefuses(t *testing.T) {
	for _, data := range []string{
		`{"schema_version":4,"schema_version":4,"presentation_version":7}`,
		`{"Schema_version":4,"schema_version":4,"presentation_version":7}`,
		`{"schema_version":"4","presentation_version":7}`,
		`{"schema_version":4,"presentation_version":7`,
		`{"schema_version":4,"presentation_version":7,"shared_code":{"version":null}}`,
		`{"schema_version":4,"presentation_version":7,"shared_code":{"version":"2"}}`,
		`{"schema_version":4,"presentation_version":7,"shared_code":{"version":2.0}}`,
		`{"schema_version":4,"presentation_version":7,"shared_code":{"version":2,"version":3}}`,
		`{"schema_version":4,"presentation_version":7,"shared_code":{"Version":2,"version":3}}`,
		`{"schema_version":4,"presentation_version":7,"shared_code":{"version":2},"shared_code":{"version":3}}`,
		`{"schema_version":4,"presentation_version":7,"Shared_Code":{"version":2}}`,
	} {
		if _, err := ReadHeader([]byte(data)); err == nil {
			t.Errorf("%s: accepted", data)
		}
	}
}

// TestReadHeaderFromMatchesReadHeader: the stream reader gives what
// ReadHeader gives for the same bytes, the marks and the error, also when
// the bytes arrive one at a time.
func TestReadHeaderFromMatchesReadHeader(t *testing.T) {
	for _, data := range []string{
		`{"schema_version":4,"presentation_version":7,"uses":[]}`,
		`{"schema_version":3,"presentation_version":7}`,
		`{"presentation_version":7}`,
		`{"schema_version":4,"presentation_version":7,"source_schema_version":"<b>"}`,
		`{"schema_version":4,"presentation_version":7,"source_schema_version":2}`,
		`{"schema_version":4,"presentation_version":7,"x":{"schema_version":3}}`,
		`{"schema_version":4,"presentation_version":7,"shared_code":{"version":3,"places":[]}}`,
		`{"schema_version":4,"presentation_version":7,"shared_code":null}`,
		`{"shared_code": { "version" : 4 }, "schema_version":4,"presentation_version":7}`,
		`{"schema_version":4,"presentation_version":7,"shared_code":{"places":[{"version":2}],"version":3}}`,
		`{"schema_version":4,"presentation_version":7,"shared_code":[{"version":2}]}`,
		`{"schema_version":4,"schema_version":4,"presentation_version":7}`,
		`{"Schema_version":4,"schema_version":4,"presentation_version":7}`,
		`{"ſchema_version":4,"presentation_version":7}`,
		`{"schema\u005fversion":4,"presentation_version":7}`,
		`{"\u0053chema_version":4,"presentation_version":7}`,
		`{"schema_version":"4","presentation_version":7}`,
		`{"schema_version":4.0,"presentation_version":7}`,
		`{"schema_version":4,"presentation_version":7`,
		`{"schema_version":4,"presentation_version":7}x`,
		`{"schema_version":4,"presentation_version":7} {}`,
		" \n{\"schema_version\":4,\"presentation_version\":7}\r\n\t",
		`{"Schema_version":4,"presentation_version":7,"uses":[}`,
		`{"schema_version":4,"presentation_version":7,"shared_code":{"version":null}}`,
		`{"schema_version":4,"presentation_version":7,"shared_code":{"version":"2"}}`,
		`{"schema_version":4,"presentation_version":7,"shared_code":{"version":2.0}}`,
		`{"schema_version":4,"presentation_version":7,"shared_code":{"version":2,"version":3}}`,
		`{"schema_version":4,"presentation_version":7,"shared_code":{"Version":2,"version":3}}`,
		`{"schema_version":4,"presentation_version":7,"shared_code":{"version":2},"shared_code":{"version":3}}`,
		`{"schema_version":4,"presentation_version":7,"Shared_Code":{"version":2}}`,
		`{"schema_version":4,"presentation_version":7,"shared_code":{"version":3,"places":[1,}}`,
		"{\"k\xff\":1,\"schema_version\":4,\"presentation_version\":7,\"t\":\"\xff\"}",
		`[{"schema_version":4}]`,
		`"text"`,
		``,
		` `,
		`{}`,
	} {
		want, wantErr := ReadHeader([]byte(data))
		for name, r := range map[string]io.Reader{
			"whole":    bytes.NewReader([]byte(data)),
			"one byte": iotest.OneByteReader(bytes.NewReader([]byte(data))),
		} {
			got, err := ReadHeaderFrom(r)
			if fmt.Sprint(err) != fmt.Sprint(wantErr) || !reflect.DeepEqual(got, want) {
				t.Errorf("%s %q: got %+v, %v; want %+v, %v", name, data, got, err, want, wantErr)
			}
		}
	}
}
