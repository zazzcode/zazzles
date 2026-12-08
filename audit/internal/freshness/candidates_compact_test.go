package freshness

import "testing"

func TestDropNullMembers(t *testing.T) {
	for in, want := range map[string]string{
		`{"a":null,"b":1}`:                     `{"b":1}`,
		`{"a":1,"b":null}`:                     `{"a":1}`,
		`{"a":null}`:                           `{}`,
		`{"a":"x\":null","b":null,"c":[null]}`: `{"a":"x\":null","c":[null]}`,
		`{"a":{"b":null,"c":null},"d":[{"e":null,"f":2}]}`: `{"a":{},"d":[{"f":2}]}`,
		`{"a":"\\","b":null}`:                              `{"a":"\\"}`,
	} {
		if got := string(dropNullMembers([]byte(in))); got != want {
			t.Errorf("%s -> %s want %s", in, got, want)
		}
	}
}
