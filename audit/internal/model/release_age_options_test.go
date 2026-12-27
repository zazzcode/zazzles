package model

import "testing"

func TestMinReleaseAgeOptionValidation(t *testing.T) {
	yes, no := true, false
	base := func(floor string, facts *bool) AdvisoryOptions {
		return AdvisoryOptions{Sources: []string{"osv"}, MaxAge: "24h0m0s", RemediationFacts: facts, MinReleaseAge: floor}
	}
	for floor, facts := range map[string]*bool{"": &yes, "24h0m0s": &yes, "0s": &yes} {
		if !base(floor, facts).valid() {
			t.Fatalf("rejected %q", floor)
		}
	}
	// A run of a Maven project has one without remediation facts.
	if !base("24h0m0s", &no).valid() || !base("24h0m0s", nil).valid() {
		t.Fatal("rejected a floor without remediation facts")
	}
	for _, bad := range []struct {
		floor string
		facts *bool
	}{{"-1h0m0s", &yes}, {"24h", &yes}, {"soon", &yes}, {"24h", nil}} {
		if base(bad.floor, bad.facts).valid() {
			t.Fatalf("accepted %q", bad.floor)
		}
	}
	if got := base("24h0m0s", &yes).Arguments(); got[len(got)-1] != "--min-release-age=24h0m0s" {
		t.Fatalf("args %v", got)
	}
}
