package analysis_test

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestSavedReaderKnowsEveryRegisteredKind: the reader of saved reports accepts
// a record of every registered kind with the fact object that the kind carries,
// with no other one, and under its claim. The reader asks this when a record is
// linked to another claim. TestRegisteredKindsFile keeps the list current.
func TestSavedReaderKnowsEveryRegisteredKind(t *testing.T) {
	raw, err := os.ReadFile("../../../agent/internal/codescan/testdata/registered-kinds.json")
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]struct{ Family, Facts, Claim string }{}
	if err := json.Unmarshal(raw, &kinds); err != nil || len(kinds) == 0 {
		t.Fatalf("registered kinds: %d, %v", len(kinds), err)
	}
	for kind, want := range kinds {
		if got := acceptedFacts(kind); !slices.Equal(got, []string{want.Facts}) {
			t.Errorf("kind %s: the saved report reader accepts the facts %q, want %q (empty: a record without a fact object); see savedClaimEndpoint in saved.go", kind, got, want.Facts)
		}
		if got := analysis.SavedCompletenessClaim(kind); got != want.Claim {
			t.Errorf("kind %s: savedCompletenessClaim in saved.go gives %q, want %q", kind, got, want.Claim)
		}
	}
	if got := acceptedFacts("no_such_candidate"); len(got) != 0 {
		t.Fatalf("an unknown kind must not be accepted, got %q", got)
	}
}

// acceptedFacts lists the fact objects, by JSON name, with which the reader
// accepts a record of the kind. The empty name stands for a record without one.
func acceptedFacts(kind string) []string {
	var accepted []string
	if analysis.SavedClaimEndpoint(analysis.CandidateUse{Kind: kind}) {
		accepted = append(accepted, "")
	}
	fields := reflect.TypeFor[analysis.CandidateUse]()
	for i := range fields.NumField() {
		name, _, _ := strings.Cut(fields.Field(i).Tag.Get("json"), ",")
		if fields.Field(i).Type.Kind() != reflect.Pointer || name == "-" || notFacts[name] {
			continue
		}
		u := analysis.CandidateUse{Kind: kind}
		reflect.ValueOf(&u).Elem().Field(i).Set(reflect.New(fields.Field(i).Type.Elem()))
		if analysis.SavedClaimEndpoint(u) {
			accepted = append(accepted, name)
		}
	}
	return accepted
}

// notFacts are pointer fields of a record that any kind may carry. The
// writer puts a setting scope only on a setting; ValidateSettingScopes checks
// that, and the claim does not depend on it.
var notFacts = map[string]bool{"input_facts": true, "analysis_components": true, "stored_origin": true, "api_model": true, "check": true, "completeness": true, "setting_scope": true}
