package schema

import "testing"

// A list with a least number of items refuses a shorter one, and says nothing of another value.
func TestLeastNumberOfItems(t *testing.T) {
	s := mustCompile(t, `{"type":"object","properties":{"list":{"type":"array","minItems":2,"maxItems":3,"items":{"type":"integer"}},
		"any":{"minItems":1},"none":{"type":"array","minItems":0}}}`)
	for document, pointer := range map[string]string{
		`{"list":[]}`: "/list", `{"list":[1]}`: "/list", `{"list":[1,2]}`: "", `{"list":[1,2,3]}`: "", `{"list":[1,2,3,4]}`: "/list",
		`{"any":[]}`: "/any", `{"any":"text"}`: "", `{"none":[]}`: "", `{}`: "",
	} {
		err := s.Validate([]byte(document), Current)
		if e, ok := err.(*Error); (err != nil) != (pointer != "") || ok && e.Pointer != pointer {
			t.Errorf("%s: %v, want pointer %q", document, err, pointer)
		}
	}
	for _, wrong := range []string{`-1`, `1.5`, `"1"`, `null`} {
		if _, err := Compile([]byte(`{"type":"array","minItems":` + wrong + `}`)); err == nil {
			t.Errorf("minItems %s compiled", wrong)
		}
	}
}
