package plansteps

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// Each change of a package in files that are not installed together is a step with a name of its own.
func TestStepsOfFilesApart(t *testing.T) {
	change := func(from, to string) model.PinChange { return model.PinChange{Package: "a", From: from, To: to} }
	for name, tc := range map[string]struct {
		changes []model.PinChange
		want    []string
	}{
		"once":                  {[]model.PinChange{change("1", "2"), {Package: "b", From: "1", To: "2"}}, []string{"pin:a", "pin:b"}},
		"two versions":          {[]model.PinChange{change("1", "3"), change("2", "3")}, []string{"pin:a@1", "pin:a@2"}},
		"one version":           {[]model.PinChange{change("1", "2"), change("1", "3")}, []string{"pin:a@1:2", "pin:a@1:3"}},
		"both, and a third one": {[]model.PinChange{change("1", "2"), change("1", "3"), change("2", "3")}, []string{"pin:a@1:2", "pin:a@1:3", "pin:a@2"}},
	} {
		set := &model.PinSet{Changes: tc.changes}
		var got []string
		for _, c := range tc.changes {
			got = append(got, setStep(set, c))
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: %q", name, got)
		}
	}
}
