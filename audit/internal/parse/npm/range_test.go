package npm

import "testing"

func TestValidRange(t *testing.T) {
	for text, want := range map[string]bool{
		"": true, "*": true, "1.x": true, "^1.2.3-rc.1": true, ">= 1.0.0 <2": true, "1.0 - 2.0 || 3": true, "1 ||": true, "* || ~2.1": true,
		"zz": false, "* || zz": false, "zz || *": false, "0.0.0 || 1 || zz;zz": false, "1 - zz": false, "* || 1 - zz": false, "* || > <1": false,
	} {
		if got := ValidRange(text); got != want {
			t.Errorf("ValidRange(%q) = %v", text, got)
		}
	}
}
