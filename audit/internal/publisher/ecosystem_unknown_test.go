package publisher

import "testing"

// An ecosystem without a feed or a version order leaves every version open.
func TestUnknownEcosystemIsRefused(t *testing.T) {
	entries := []Entry{{Ecosystem: "npm", Package: "left", Range: "<2.0.0", Patched: "2.0.0"}}
	line, named := Match("zz-unknown", "left", entries)
	if !named || !line.Unsettled() || line.State("1.0.0") != Undecided || line.Fix("1.0.0") != "" || line.Blocked("left") != nil {
		t.Errorf("npm's advisory was read: %+v", line)
	}
	if feed := feedName("zz-unknown"); feed != "" {
		t.Errorf("feed %q", feed)
	}
	if o := orderOf("zz-unknown"); o.valid("1.0.0") || o.compare("1.0.0", "2.0.0") != 0 {
		t.Error("versions were ordered")
	}
	for _, ecosystem := range []string{"npm", "pnpm", "yarn", ""} {
		line, named := Match(ecosystem, "left", entries)
		if !named || line.State("1.0.0") != Affected || line.Fix("1.0.0") != "2.0.0" || line.Blocked("left")[0].Ecosystem != "npm" {
			t.Errorf("%q: %+v", ecosystem, line)
		}
	}
	for _, tc := range []struct{ ecosystem, feed, name, osv string }{{"python", "pip", "left", "PyPI"}, {"php", "composer", "acme/left", "Packagist"}} {
		line, _ := Match(tc.ecosystem, tc.name, []Entry{{Ecosystem: tc.feed, Package: tc.name, Range: "<2.0.0", Patched: "2.0.0"}})
		if line.State("1.0.0") != Affected || line.Blocked(tc.name)[0].Ecosystem != tc.osv {
			t.Errorf("%s: %+v", tc.ecosystem, line)
		}
	}
	for ecosystem, want := range map[string]bool{"npm": true, "python": true, "php": true, "pnpm": false, "yarn": false, "composer": false, "jvm": false, "zz-unknown": false, "": false} {
		if got := (Saved{Schema: Schema, Packages: []Package{{Ecosystem: ecosystem, Name: "left", State: NoRepository}}}).valid(); got != want {
			t.Errorf("%q: a saved answer is valid: %v", ecosystem, got)
		}
	}
}
