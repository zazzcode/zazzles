package nativecandidate

import (
	"bytes"
	"encoding/json"
	"testing"
	"unicode/utf8"
)

func TestExactDocumentPresence(t *testing.T) {
	req := fixtureRequest()
	res, _ := heldResult(req, PlanAttempts(req), "pin_unqualified")
	data, _ := json.Marshal(res)
	for _, bad := range [][]byte{bytes.Replace(data, []byte(`,"invocations":0`), nil, 1), bytes.Replace(data, []byte(`"invocations":0`), []byte(`"invocations":null`), 1)} {
		var r Result
		if decodeDocument(bytes.NewReader(bad), &r) == nil {
			t.Fatal("missing or null result count accepted")
		}
	}
	raw := []byte{'{', '"', 'x', '"', ':', '"', 0xff, '"', '}'}
	if utf8.Valid(raw) {
		t.Fatal("invalid test data")
	}
	var dst struct {
		X string `json:"x"`
	}
	if decodeDocument(bytes.NewReader(raw), &dst) == nil {
		t.Fatal("invalid UTF-8 accepted")
	}
}
