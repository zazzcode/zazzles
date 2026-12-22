package yarnlock

import "testing"

// TestLine is the Yarn line from a lockfile and a packageManager pin, and the format conflict
// the Audit states for a pin beside the other line's lockfile.
func TestLine(t *testing.T) {
	v1 := Lock{Format: V1, Version: 1}
	berry := func(metadata int) Lock { return Lock{Format: Berry, Version: metadata} }
	for _, tc := range []struct {
		name     string
		lock     Lock
		pin      string
		line     int
		major    int
		conflict bool
	}{
		{"v1, no pin", v1, "", 1, 0, false},
		{"metadata 8, no pin", berry(8), "", 4, 0, false},
		{"metadata 9, no pin", berry(9), "", 4, 0, false},
		{"metadata 10, no pin", berry(10), "", 4, 0, false},
		{"metadata 6, no pin", berry(6), "", 0, 0, false},
		// Read refuses metadata 11 today; a later Yarn that writes it gives no line.
		{"metadata 11, no pin", berry(11), "", 0, 0, false},
		{"Yarn 4 pin, metadata 11", berry(11), "yarn@4.19.0", 0, 4, false},
		{"Yarn 1 pin, v1", v1, "yarn@1.22.22", 1, 1, false},
		{"Yarn 4 pin with Corepack's hash, metadata 10", berry(10), "yarn@4.19.0+sha512.0123456789abcdef", 4, 4, false},
		{"Yarn 3 pin, metadata 6", berry(6), "yarn@3.6.4", 3, 3, false},
		{"Yarn 2 pin, metadata 4", berry(4), "yarn@2.4.3", 2, 2, false},
		{"Yarn 4 pin, v1", v1, "yarn@4.19.0", 0, 4, true},
		{"Yarn 1 pin, Berry", berry(10), "yarn@1.22.22", 0, 1, true},
		// A Yarn 1 pin conflicts with any Berry lockfile, metadata 6 included: the format test
		// yarnPackageManager has always made.
		{"Yarn 1 pin, metadata 6", berry(6), "yarn@1.22.22", 0, 1, true},
		{"Yarn 4 pin, metadata 6", berry(6), "yarn@4.19.0", 0, 4, false},
		{"Yarn 5 pin, metadata 10", berry(10), "yarn@5.0.0", 0, 5, false},
		{"major only", berry(10), "yarn@4", 0, 4, false},
		{"a range", berry(10), "yarn@^4.0.0", 0, 0, false},
		{"a URL", berry(10), "yarn@https://example.invalid/yarn-4.19.0.tgz", 0, 0, false},
		{"nothing after yarn@", v1, "yarn@", 0, 0, false},
		{"an npm pin is ignored", v1, "npm@12.2.0", 1, 0, false},
		{"an npm pin is ignored, metadata 10", berry(10), "npm@12.2.0", 4, 0, false},
		{"no lockfile format", Lock{}, "yarn@4.19.0", 0, 4, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := Line(tc.lock, tc.pin); got != tc.line {
				t.Errorf("Line %d, want %d", got, tc.line)
			}
			major, conflict := LineConflict(tc.lock, tc.pin)
			if major != tc.major || conflict != tc.conflict {
				t.Errorf("LineConflict %d %v, want %d %v", major, conflict, tc.major, tc.conflict)
			}
		})
	}
}

func TestPinAndReleaseVersion(t *testing.T) {
	for _, tc := range []struct {
		pin, version string
		ok           bool
	}{
		{"yarn@4.19.0", "4.19.0", true},
		{"yarn@4.19.0+sha512.0123", "4.19.0", true},
		{"yarn@^4", "^4", true},
		{"yarn@", "", false},
		{"pnpm@10.0.0", "", false},
		{"", "", false},
	} {
		if version, ok := PinVersion(tc.pin); version != tc.version || ok != tc.ok {
			t.Errorf("PinVersion(%q) = %q %v", tc.pin, version, ok)
		}
	}
	for _, tc := range []struct {
		path, version string
		ok            bool
	}{
		{".yarn/releases/yarn-4.19.0.cjs", "4.19.0", true},
		{".yarn/releases/yarn-1.22.22.js", "1.22.22", true},
		{"yarn-berry.cjs", "berry", true},
		{".yarn/releases/yarn.cjs", "", false},
		{".yarn/releases/yarn-.cjs", "", false},
		{"", "", false},
	} {
		if version, ok := ReleaseVersion(tc.path); version != tc.version || ok != tc.ok {
			t.Errorf("ReleaseVersion(%q) = %q %v", tc.path, version, ok)
		}
	}
}
