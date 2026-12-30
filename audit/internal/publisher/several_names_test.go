package publisher

import "testing"

// An entry can list several packages with a range for each, and not say which range is whose. A version
// outside of every range is clear whichever way it is read. One inside a range, or between the end of a
// range and its later fix, stays undecided.
func TestSeveralNamesWithSeveralRanges(t *testing.T) {
	const names = "acme/kernel, acme/kit"
	for _, c := range []struct {
		written, patched string
		want             map[string]State
	}{
		{">= 4.3.0,<4.4.13 || >= 5.1.0,<5.1.5", "4.4.13, 5.1.5", map[string]State{
			"4.2.0": Clear, "4.4.0": Undecided, "4.4.20": Clear, "5.0.9": Clear, "5.1.2": Undecided, "5.1.5": Clear, "6.4.22": Clear, "7.0.0": Clear,
		}},
		// The fix of one of them is above the end of its range.
		{"<1.5.0 || >=2.0.0,<2.0.5", "1.6.0, 2.0.5", map[string]State{
			"1.4.0": Undecided, "1.5.2": Undecided, "1.7.0": Clear, "2.0.4": Undecided, "2.0.5": Clear, "3.0.0": Clear,
		}},
		// Ranges that overlap: only what lies past both is clear.
		{"<2.0.5 || <3.1.0", "2.0.5, 3.1.0", map[string]State{
			"1.0.0": Undecided, "2.0.7": Undecided, "3.1.0": Clear, "4.0.0": Clear,
		}},
		{">=2.0.0 || >=3.0.0", "", map[string]State{"1.0.0": Clear, "2.1.0": Undecided, "4.0.0": Undecided}},
		// A text that is not a range says nothing about any version.
		{"before the fix || <2.0.0", "2.0.0", map[string]State{"1.0.0": Undecided, "3.0.0": Undecided}},
	} {
		line, named := Match("php", "acme/kernel", []Entry{written("composer", names, c.written, c.patched)})
		if !named {
			t.Fatalf("%q does not name the package", c.written)
		}
		for version, want := range c.want {
			if got := line.State(version); got != want {
				t.Errorf("%q, patched %q: %s is %s, want %s", c.written, c.patched, version, got, want)
			}
		}
	}
}

// A doubt that starts at or below the installed version and never ends says nothing against an upgrade.
func TestDoubtWithoutAnEnd(t *testing.T) {
	for _, tc := range []struct {
		affected, patched, version string
		want                       bool
	}{
		{"all", "v1.8.2, v1.7.4, v1.6.2", "2.10.4", true},
		{"all", "v1.8.2, v1.7.4, v1.6.2", "1.5.0", false},
		{"<1.2.0", "1.2.0", "2.0.0", false},
		{"<1.2.0", "", "1.0.0", false},
		{"some versions", "", "1.0.0", true},
	} {
		line, named := Match("python", "p", []Entry{written("pip", "p", tc.affected, tc.patched)})
		if got := line.Endless(tc.version); !named || got != tc.want {
			t.Errorf("%q, %q at %s: %v, state %v", tc.affected, tc.patched, tc.version, got, line.State(tc.version))
		}
	}
}
