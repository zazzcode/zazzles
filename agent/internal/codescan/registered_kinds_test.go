package codescan

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// TestReaderKnowsEveryRegisteredKind: the Agent's reader names the family and
// the claim of every registered kind, and accepts its record with the fact
// object that the kind carries and with no other one. The scanner's
// TestRegisteredKindsFile keeps the list current.
func TestReaderKnowsEveryRegisteredKind(t *testing.T) {
	raw, err := os.ReadFile("testdata/registered-kinds.json")
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]struct{ Family, Facts, Claim string }{}
	if err := json.Unmarshal(raw, &kinds); err != nil || len(kinds) == 0 {
		t.Fatalf("registered kinds: %d, %v", len(kinds), err)
	}
	for kind, want := range kinds {
		if got := judgmentFamily(kind); got != want.Family {
			t.Errorf("kind %s: judgmentFamily gives %q, want %q (wire_judgment.go)", kind, got, want.Family)
		}
		if got := expectedClaim(kind); got != want.Claim {
			t.Errorf("kind %s: expectedClaim gives %q, want %q (wire_protection.go)", kind, got, want.Claim)
		}
		if got := acceptedFacts(kind); !slices.Equal(got, []string{want.Facts}) {
			t.Errorf("kind %s: validClaimEndpoint accepts the facts %q, want %q (empty: a record without a fact object); see wire_evidence.go", kind, got, want.Facts)
		}
	}
	if judgmentFamily("no_such_candidate") != "" || len(acceptedFacts("no_such_candidate")) != 0 {
		t.Fatal("an unknown kind must not be accepted")
	}
}

// acceptedFacts lists the fact objects, by JSON name, with which the reader
// accepts a record of the kind. The empty name stands for a record without one.
func acceptedFacts(kind string) []string {
	var accepted []string
	if validClaimEndpoint(scanUse{Kind: kind}) {
		accepted = append(accepted, "")
	}
	fields := reflect.TypeFor[scanUse]()
	for i := range fields.NumField() {
		name, _, _ := strings.Cut(fields.Field(i).Tag.Get("json"), ",")
		if fields.Field(i).Type.Kind() != reflect.Pointer || notFacts[name] {
			continue
		}
		u := scanUse{Kind: kind}
		reflect.ValueOf(&u).Elem().Field(i).Set(reflect.New(fields.Field(i).Type.Elem()))
		if validClaimEndpoint(u) {
			accepted = append(accepted, name)
		}
	}
	return accepted
}

// notFacts are pointer fields of a record that any kind may carry. A setting
// scope is checked by validateSettingScopes and a function reference by
// validateFunctions; the claim depends on neither.
var notFacts = map[string]bool{"input_facts": true, "analysis_components": true, "stored_origin": true, "api_model": true, "check": true, "completeness": true, "setting_scope": true, "function_id": true}
