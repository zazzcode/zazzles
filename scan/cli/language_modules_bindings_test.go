package cli

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestLanguageModuleBindings(t *testing.T) {
	names := moduleCaseNames("B")
	c := readModuleCases(t, "B-py", names)[slices.Index(names, "B3a")]
	r := scanModule(t, c, false)
	i := slices.IndexFunc(r.Uses, func(u analysis.CandidateUse) bool {
		return u.Kind == "sql_query_candidate" && moduleCall(u, "app.py:6")
	})
	if i < 0 {
		t.Fatal("missing /one SQL use")
	}
	u := r.Uses[i]
	if errs := moduleBindingErrors(c, u); len(errs) > 0 {
		t.Fatal(errs)
	}
	input, _, _, _ := moduleFlow(u)
	for _, tc := range []struct {
		name string
		line int
	}{
		{"drop outer", 5}, {"drop inner", 3}, {"swap outer", 5}, {"swap inner", 3}, {"reverse bindings", 0}, {"move return", 6},
	} {
		t.Run(tc.name, func(t *testing.T) {
			changed := u
			changed.Dependencies = slices.Clone(u.Dependencies)
			for i := range changed.Dependencies {
				d := &changed.Dependencies[i]
				steps := slices.Clone(d.Transfers)
				d.Transfers = steps
				outer := slices.IndexFunc(steps, func(e analysis.Evidence) bool { return e.Kind == "argument_to_parameter" && e.Span.StartLine == 5 })
				inner := slices.IndexFunc(steps, func(e analysis.Evidence) bool { return e.Kind == "argument_to_parameter" && e.Span.StartLine == 3 })
				if outer < 0 || inner < 0 {
					t.Fatal("missing fixture binding")
				}
				at := outer
				if tc.line == 3 {
					at = inner
				}
				switch tc.name {
				case "drop outer", "drop inner":
					if steps[at].Text == "second" {
						d.Transfers = slices.Delete(steps, at, at+1)
					}
				case "swap outer", "swap inner":
					steps[at].Text = map[string]string{"first": "second", "second": "first"}[steps[at].Text]
				case "reverse bindings":
					steps[outer], steps[inner] = steps[inner], steps[outer]
				case "move return":
					ret := slices.IndexFunc(steps, func(e analysis.Evidence) bool { return e.Kind == "helper_return" })
					steps[ret].Span.StartLine++
				}
			}
			if got, _, _, _ := moduleFlow(changed); got != input {
				t.Fatalf("inputs changed to %s", got)
			}
			if len(moduleBindingErrors(c, changed)) == 0 {
				t.Error("mutation invisible")
			}
		})
	}
}

// Both calls preserve argument order. The returned members change order,
// so each recorded dependency needs its own path through the two signatures.
func moduleBindingErrors(c moduleCase, u analysis.CandidateUse) []string {
	file, _, _ := strings.Cut(c.rows[0].definition, ":")
	helper, ret := 3, 4
	prefix := ""
	switch file {
	case "store.py":
		ret = 6
	case "store.php":
		helper, ret = 2, 7
		prefix = "$"
	}
	params := map[string]string{"front": "first", "upper": "first", "rear": "second", "lower": "second",
		"west": "first", "north": "first", "east": "second", "south": "second"}
	var errs []string
	for _, d := range u.Dependencies {
		input, _, _, _ := moduleFlow(analysis.CandidateUse{Dependencies: []analysis.Dependency{d}})
		param := prefix + params[input]
		want := []string{param + "@" + c.rows[0].definition, fmt.Sprintf("%s@%s:%d", param, file, helper), fmt.Sprintf("return@%s:%d", file, ret)}
		var got []string
		for _, e := range d.Transfers {
			switch e.Kind {
			case "argument_to_parameter", "parameter_binding":
				got = append(got, e.Text+"@"+moduleAt(e.Span))
			case "helper_return", "return_value":
				got = append(got, "return@"+moduleAt(e.Span))
			}
		}
		if params[input] == "" || !slices.Equal(want, got) {
			errs = append(errs, fmt.Sprintf("%s want %q got %q", input, want, got))
		}
	}
	slices.Sort(errs)
	return errs
}
