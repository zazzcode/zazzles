package compare

import "testing"

func TestExpandedProductionReach(t *testing.T) {
	installed := func(scope string, members ...memberReach) *unit {
		return &unit{scope: scope, members: members, affected: map[string]bool{"advisory": true}}
	}
	for _, tc := range []struct {
		name          string
		before, after *unit
		want          bool
	}{
		{"dev only remains dev only", installed("dev"), installed("dev", memberReach{Dir: "new", Scope: "dev"}), false},
		{"same advisory enters production", installed("dev"), installed("prod"), true},
		{"shared production copy gains a production consumer", installed("prod", memberReach{Dir: "api", Scope: "dev"}),
			installed("prod", memberReach{Dir: "api", Scope: "prod"}), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			meta := &rowMeta{before: []*unit{tc.before}, after: []*unit{tc.after}}
			if got := expandedProductionReach(meta, "advisory"); got != tc.want {
				t.Errorf("expanded production reach = %v, want %v", got, tc.want)
			}
		})
	}
}
