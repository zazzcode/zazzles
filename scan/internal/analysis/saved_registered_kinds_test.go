package analysis_test

import (
	"reflect"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// TestSavedReaderKnowsEveryRegisteredKind: the reader of saved reports accepts
// a record of every kind that a family registers, with exactly the fact object
// that the kind carries. A forgotten kind makes every saved report that holds
// one unreadable.
func TestSavedReaderKnowsEveryRegisteredKind(t *testing.T) {
	for _, family := range analysispacks.Families() {
		for _, kind := range family.Kinds {
			if got := acceptedShapes(kind); got != 1 {
				t.Errorf("family %s, kind %s: the saved report reader accepts %d record shapes, want 1; add the kind and its facts to savedClaimEndpoint in saved.go", family.Name, kind, got)
			}
		}
	}
	if got := acceptedShapes("no_such_candidate"); got != 0 {
		t.Fatalf("an unknown kind must not be accepted, got %d shapes", got)
	}
}

// acceptedShapes counts the records the reader accepts among the one without
// facts and those with a single fact object.
func acceptedShapes(kind string) int {
	accepted := 0
	if analysis.SavedClaimEndpoint(analysis.CandidateUse{Kind: kind}) {
		accepted++
		return accepted
	}
	fields := reflect.TypeFor[analysis.CandidateUse]()
	for i := range fields.NumField() {
		if fields.Field(i).Type.Kind() != reflect.Pointer {
			continue
		}
		u := analysis.CandidateUse{Kind: kind}
		reflect.ValueOf(&u).Elem().Field(i).Set(reflect.New(fields.Field(i).Type.Elem()))
		if analysis.SavedClaimEndpoint(u) {
			accepted++
		}
	}
	return accepted
}
