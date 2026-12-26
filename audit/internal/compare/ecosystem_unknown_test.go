package compare

import "testing"

// An ecosystem without version rules decides nothing: the state of a version that cannot be read.
func TestUnknownEcosystemIsRefused(t *testing.T) {
	ranged, fixed := &Advisory{Affected: "<2.0.0"}, &Advisory{FixVersions: []string{"2.0.0"}}
	for _, ecosystem := range []string{"zz-unknown", ""} {
		t.Run("ecosystem "+ecosystem, func(t *testing.T) {
			if !prerelease(ecosystem, "3.0.0") {
				t.Error("the version was taken for a plain release")
			}
			for _, a := range []*Advisory{ranged, fixed} {
				if affected, supported := evaluate(matcherFor(ecosystem), ecosystem, a, "1.0.0", "3.0.0"); affected || supported {
					t.Errorf("%+v was decided: affected %v, supported %v", a, affected, supported)
				}
			}
			if outside, readable := OutsideRange(ecosystem, "<2.0.0", "3.0.0"); outside || readable {
				t.Errorf("the range was read: outside %v, readable %v", outside, readable)
			}
		})
	}
	for _, ecosystem := range []string{"npm", "pnpm", "yarn", "python", "php"} {
		if prerelease(ecosystem, "3.0.0") {
			t.Errorf("%s: 3.0.0 is a prerelease", ecosystem)
		}
		for _, a := range []*Advisory{ranged, fixed} {
			if affected, supported := evaluate(matcherFor(ecosystem), ecosystem, a, "1.0.0", "3.0.0"); affected || !supported {
				t.Errorf("%s: %+v: affected %v, supported %v", ecosystem, a, affected, supported)
			}
		}
	}
}
