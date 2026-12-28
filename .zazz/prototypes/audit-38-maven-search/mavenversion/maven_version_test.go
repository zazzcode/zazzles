package mavenversion

import (
	"math/rand"
	"strings"
	"testing"
)

func TestMavenVersionScheme(t *testing.T) {
	ordered := [][]string{
		{"1.0-alpha-1", "1.0-beta-1", "1.0-milestone-1", "1.0-rc-1", "1.0-SNAPSHOT", "1.0", "1.0-sp-1"},
		{"1.0-RC1", "1.0"}, {"1.9", "1.10"}, {"2.9.10", "2.9.10.8"}, {"32.0-jre", "33.8.0-jre"},
	}
	for _, list := range ordered {
		for i, low := range list {
			for _, high := range list[i+1:] {
				if Compare(low, high) >= 0 || Compare(high, low) <= 0 {
					t.Errorf("%s is not below %s", low, high)
				}
			}
			if !Valid(low) || Compare(low, low) != 0 {
				t.Errorf("%s is not a version equal to itself", low)
			}
		}
	}
	for _, equal := range [][2]string{{"1", "1.0"}, {"1.0", "1.0.0"}, {"1", "1.0.0"}, {"1.0-ga", "1.0"}} {
		if Compare(equal[0], equal[1]) != 0 || Compare(equal[1], equal[0]) != 0 {
			t.Errorf("%s and %s differ", equal[0], equal[1])
		}
	}
	// A number of any length is a number, and a leading zero does not change it.
	const long = "1.20260101123456789012345"
	if Compare(long, "1.99") <= 0 || Compare("1.99", long) >= 0 || Compare(long, long) != 0 || Compare(long, long+"6") >= 0 {
		t.Error("a long number is not ordered as a number")
	}
	if Compare("2.01.0", "2.1.5") >= 0 || Compare("2.01", "2.1") != 0 || Compare("", "0") >= 0 || Compare("", "") != 0 {
		t.Error("a leading zero or no text has no fixed place")
	}

	for version, want := range map[string]bool{"5.3.9.RELEASE": true, "2.0.Final": true, "20190722": true, "": false,
		"[1.0,2.0)": false, "${revision}": false, "1.0 2.0": false, "1.0,2.0": false} {
		if Valid(version) != want {
			t.Errorf("Valid(%q) is not %v", version, want)
		}
	}

	for _, c := range []struct {
		version, rng        string
		matched, understood bool
	}{
		{"2.9.10.7", ">=2.9.0 <2.9.10.8", true, true},
		{"2.9.10.8", ">=2.9.0 <2.9.10.8", false, true},
		{"2.10.0", ">=2.9.0 <2.9.10.8", false, true},
		{"1.0", "<1.5.0 || >=2.0 <2.3", true, true},
		{"1.7", "<1.5.0 || >=2.0 <2.3", false, true},
		{"2.3", ">=2.0 <=2.3", true, true},
		{"2.0", ">2.0", false, true},
		{"1.0.0", "= 1.0", true, true},
		{"1.0.0", ">= 1.0 < 2.0", true, true},
		{"1.0", "*", true, true},
		{"1.0", "", false, false},
		{"1.0", "<2 ||", false, false},
		{"1.0", "[1.0,2.0)", false, false},
		{"1.0", "<>2.0", false, false},
		{"1.0", ">=", false, false},
		{"${revision}", "<2.0", false, false},
	} {
		if matched, understood := MatchRange(c.version, c.rng); matched != c.matched || understood != c.understood {
			t.Errorf("MatchRange(%q, %q) is %v, %v", c.version, c.rng, matched, understood)
		}
	}

	for rng, want := range map[string]string{">=2.9.10.8": "2.9.10.8", ">=5.3.9.RELEASE": "5.3.9.RELEASE", ">= 1.0": "1.0",
		">=1.0 <2.0": "", "<2.0": "", "": "", ">=": "", "1.0": ""} {
		if got := Minimum(rng); got != want {
			t.Errorf("Minimum(%q) is %q, want %q", rng, got, want)
		}
	}

	for _, c := range [][3]string{
		{"1.0", "2.0", "major"}, {"31.0-jre", "31.1-jre", "minor"}, {"2.9.10", "2.9.10.8", "patch"}, {"1", "1.1", "minor"},
		{"1.0-rc1", "1.0", "patch"}, {"5.3.9.RELEASE", "5.3.10.RELEASE", "patch"}, {"r09", "33.0", "unknown"}, {"1.0", "Final", "unknown"},
		{"2.0", "1.0", "unknown"}, {"1.0", "1.0.0", "unknown"}, {"1.0", "[2.0,)", "unknown"},
	} {
		if got := Change(c[0], c[1]); got != c[2] {
			t.Errorf("Change(%q, %q) is %q, want %q", c[0], c[1], got, c[2])
		}
	}
}

// Any text can stand where a version is expected. The order must hold in both directions, and no
// text may end the program.
func TestCompareAnyText(t *testing.T) {
	random := rand.New(rand.NewSource(1))
	pieces := []string{"1", "0", "10", ".", "-", "alpha", "a", "rc", "sp", "final", "x", "_", "+", "é", "∞", "", "99999999999999999999"}
	text := func() string {
		var b strings.Builder
		for range random.Intn(7) {
			b.WriteString(pieces[random.Intn(len(pieces))])
		}
		return b.String()
	}
	wrong := 0
	for range 200000 {
		a, b := text(), text()
		if x, y := Compare(a, b), Compare(b, a); (x > 0) != (y < 0) || (x == 0) != (y == 0) {
			if wrong++; wrong < 8 {
				t.Errorf("Compare(%q, %q) is %d, and %d the other way", a, b, x, y)
			}
		}
	}
}
