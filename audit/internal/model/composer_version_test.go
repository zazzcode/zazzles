package model

import "testing"

// Expected values follow Composer's own order: dev, alpha, beta and RC are below the release, a patch is above it.
func TestMatchComposerAdvisory(t *testing.T) {
	for _, tc := range []struct {
		version, affected string
		match, known      bool
	}{
		{"5.0.0", ">=5.0.0-RC1,<5.11.0", true, true},
		{"4.9.9", ">=5.0.0-RC1,<5.11.0", false, true},
		{"5.11.0", ">=5.0.0-RC1,<5.11.0", false, true},
		{"5.0.0", "<5.0.0-beta.2", false, true},
		{"5.0.0", "<=5.0.0RC1", false, true},
		{"5.4.3", "<=5.4.3-dev", false, true},
		{"5.4.2", "<=5.4.3-dev", true, true},
		{"2.4.8", "<2.4.8-p3", true, true},
		{"2.4.8", ">=2.4.8-p1", false, true},
		{"2.4.8", "=2.4.8-p1", false, true},
		{"2.4.8", "!=2.4.8-patch1", true, true},
		{"2.4.9", "<2.4.7-p1|>=2.4.8-p1,<2.4.8-p4", false, true},
		{"5.0.1", "^5.0.0-RC1", false, false},
		{"5.0.1", "<dev-main", false, false},
		{"5.0.1-RC1", "<5.0.1-RC2", false, false},
	} {
		if match, known := MatchComposerAdvisory(tc.version, tc.affected); match != tc.match || known != tc.known {
			t.Errorf("MatchComposerAdvisory(%q, %q) = %v %v, want %v %v", tc.version, tc.affected, match, known, tc.match, tc.known)
		}
	}
	if _, known := MatchComposerConstraint("5.0.0", ">=5.0.0-RC1"); known {
		t.Error("MatchComposerConstraint reads a suffixed bound; saved recommendations would change")
	}
}
