package codescan

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

// TestReaderKnowsEveryRegisteredKind: the Agent's reader names the family of
// every kind that the scanner registers and accepts its record with exactly the
// fact object the kind carries. The scanner's TestRegisteredKindsFile keeps the
// list current.
func TestReaderKnowsEveryRegisteredKind(t *testing.T) {
	raw, err := os.ReadFile("testdata/registered-kinds.json")
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]string{}
	if err := json.Unmarshal(raw, &kinds); err != nil || len(kinds) == 0 {
		t.Fatalf("registered kinds: %d, %v", len(kinds), err)
	}
	for kind, family := range kinds {
		if got := judgmentFamily(kind); got != family {
			t.Errorf("kind %s: judgmentFamily gives %q, want %q (wire_judgment.go)", kind, got, family)
		}
		if got := acceptedShapes(kind); got != 1 {
			t.Errorf("kind %s: validClaimEndpoint accepts %d record shapes, want 1 (wire_evidence.go)", kind, got)
		}
	}
	if judgmentFamily("no_such_candidate") != "" || acceptedShapes("no_such_candidate") != 0 {
		t.Fatal("an unknown kind must not be accepted")
	}
}

// acceptedShapes counts the records the reader accepts among the one without
// facts and those with a single fact object.
func acceptedShapes(kind string) int {
	if validClaimEndpoint(scanUse{Kind: kind}) {
		return 1
	}
	accepted := 0
	fields := reflect.TypeFor[scanUse]()
	for i := range fields.NumField() {
		if fields.Field(i).Type.Kind() != reflect.Pointer {
			continue
		}
		u := scanUse{Kind: kind}
		reflect.ValueOf(&u).Elem().Field(i).Set(reflect.New(fields.Field(i).Type.Elem()))
		if validClaimEndpoint(u) {
			accepted++
		}
	}
	return accepted
}
