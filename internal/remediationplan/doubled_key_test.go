package remediationplan

import (
	"errors"
	"testing"
)

// TestRefuseDoubledKey: a key that one object has twice is refused at each depth, with the name of the file and the place.
func TestRefuseDoubledKey(t *testing.T) {
	for data, place := range map[string]string{
		`{"a":1,"b":{"a":1},"c":[{"a":1},{"a":1}]}`: "",
		`{"a":1,"A":2}`:                       "",
		`{"a":1e999}`:                         "",
		`{"a":1,"a":1}`:                       "/a",
		`{"a":1,"\u0061":2}`:                  "/a",
		`{"a":{"b":{}},"b":1,"a":{}}`:         "/a",
		`{"a":{"b":1,"c":2,"b":3}}`:           "/a/b",
		`{"a":[{"b":1},{"c":{"d":1,"d":2}}]}`: "/a/1/c/d",
	} {
		err := RefuseDoubledKey("saved.json", []byte(data))
		var doubled *DoubledKeyError
		if place == "" && err != nil {
			t.Errorf("%s: %v", data, err)
		}
		if place != "" && (!errors.As(err, &doubled) || err.Error() != `saved.json: "`+place+`" is given twice`) {
			t.Errorf("%s: %v, want the place %s", data, err, place)
		}
	}
	if RefuseDoubledKey("saved.json", []byte(`{"a":`)) == nil {
		t.Error("a file that ends too early is accepted")
	}
}
