package pnpm

import "testing"

// TestOverrideSelector: a > inside a range is not the parent>name delimiter, by pnpm's rule.
func TestOverrideSelector(t *testing.T) {
	for _, tc := range []struct{ selector, parent, target, name string }{
		{"zz-a", "", "zz-a", "zz-a"},
		{"@zz-scope/a", "", "@zz-scope/a", "@zz-scope/a"},
		{"zz-a@1.0.0", "", "zz-a@1.0.0", "zz-a"},
		{"zz-a@>=1.0.0 <1.6.0", "", "zz-a@>=1.0.0 <1.6.0", "zz-a"},
		{"@zz-scope/a@>1 <2 || >3 ||>5", "", "@zz-scope/a@>1 <2 || >3 ||>5", "@zz-scope/a"},
		{"zz-p>zz-a", "zz-p", "zz-a", "zz-a"},
		{"zz-p@>=1 <2>@zz-scope/a@>=1.0.0 <1.6.0", "zz-p@>=1 <2", "@zz-scope/a@>=1.0.0 <1.6.0", "@zz-scope/a"},
		{"zz-p>zz-q>zz-a@>1", "zz-p", "zz-q>zz-a@>1", "zz-a"},
		{">zz-a", "", ">zz-a", ">zz-a"},
		{"zz-p>", "zz-p", "", ""},
		{"", "", "", ""},
	} {
		parent, target := SplitOverride(tc.selector)
		if parent != tc.parent || target != tc.target || OverriddenName(tc.selector) != tc.name {
			t.Errorf("%q: %q %q %q", tc.selector, parent, target, OverriddenName(tc.selector))
		}
	}
}
