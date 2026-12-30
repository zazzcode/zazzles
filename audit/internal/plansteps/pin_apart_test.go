package plansteps

import (
	"slices"
	"strings"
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

// A package counts as fixed only when no file keeps its version, and once, also with two new versions.
func TestAVersionThatAFileKeeps(t *testing.T) {
	change := func(to string, clear bool) model.PinChange {
		return model.PinChange{Package: "a", From: "1", To: to, Clear: clear}
	}
	kept := model.PinLeftOut{Package: "a", From: "1.0", By: []model.PinBlock{}, At: []model.PinLine{{File: "x", Line: 1}, {File: "x", Line: 4}, {File: "y", Line: 2}}}
	for name, tc := range map[string]struct {
		changes []model.PinChange
		left    []model.PinLeftOut
		clears  []int // of each step
		reason  string
	}{
		"all files change":               {[]model.PinChange{change("2", true)}, nil, []int{1}, ""},
		"two new versions":               {[]model.PinChange{change("2", true), change("3", true)}, nil, []int{1, 0}, ""},
		"one of them is not known":       {[]model.PinChange{change("2", true), change("3", false)}, nil, []int{0, 0}, setNotCompared},
		"one file keeps it":              {[]model.PinChange{change("2", true)}, []model.PinLeftOut{kept}, []int{0}, setKept},
		"another version of the package": {[]model.PinChange{change("2", true)}, []model.PinLeftOut{{Package: "a", From: "1.5"}}, []int{1}, ""},
	} {
		p, b := besideIn(t, withSet(func(s *Source) {
			s.Affected, s.Packages = 1, []FoundPackage{found("a", "1", "high", "A-1")}
			s.PinSet = &model.PinSet{Status: model.PinSetFound, Python: "11", Changes: tc.changes, LeftOut: tc.left}
			s.SameVersion = func(a, b string) bool { return strings.TrimSuffix(a, ".0") == strings.TrimSuffix(b, ".0") }
		}))
		var clears []int
		for _, step := range p.Steps {
			clears = append(clears, *step.Clears.Value)
		}
		if !slices.Equal(clears, tc.clears) {
			t.Errorf("%s: the steps clear %v", name, clears)
		}
		reason := ""
		for _, e := range b.StaysOpen {
			reason += e.Reason.Code
		}
		if reason != tc.reason {
			t.Errorf("%s: %q", name, reason)
		}
		if out := b.Set.LeftOut; tc.reason == setKept && !slices.Equal(out[0].Files, []string{"x", "y"}) {
			t.Errorf("%s: the files %v", name, out[0].Files)
		}
	}
}
